package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var (
	ErrShipmentNotFound      = errors.New("pengiriman tidak ditemukan")
	ErrShipmentAlreadyExists = errors.New("pengiriman untuk pesanan ini sudah ada")
	ErrOrderCannotBeShipped  = errors.New("pesanan belum siap dikirim")
	ErrInvalidShipmentStatus = errors.New("status pengiriman tidak valid, pilihan: pending, shipped, delivered, returned")
)

var validShipmentStatuses = map[string]bool{
	models.ShipmentStatusPending:   true,
	models.ShipmentStatusShipped:   true,
	models.ShipmentStatusDelivered: true,
	models.ShipmentStatusReturned:  true,
}

var allowedShipmentTransitions = map[string][]string{
	models.ShipmentStatusPending: {models.ShipmentStatusShipped},
	models.ShipmentStatusShipped: {models.ShipmentStatusDelivered, models.ShipmentStatusReturned},
}

func canTransitionShipment(from, to string) bool {
	for _, next := range allowedShipmentTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

type CreateShipmentInput struct {
	OrderID        uint   `json:"order_id" binding:"required"`
	Courier        string `json:"courier" binding:"required,max=50"`
	Service        string `json:"service" binding:"omitempty,max=50"`
	TrackingNumber string `json:"tracking_number" binding:"omitempty,max=100"`
	ShippingCost   int64  `json:"shipping_cost" binding:"gte=0"`
}

type UpdateShipmentStatusInput struct {
	Status         string `json:"status" binding:"required"`
	TrackingNumber string `json:"tracking_number" binding:"omitempty,max=100"`
}

type ShipmentListQuery struct {
	Page    int    `form:"page" binding:"omitempty,gte=1"`
	Limit   int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
	OrderID uint   `form:"order_id" binding:"omitempty,gte=1"`
	Status  string `form:"status"`
}

type PaginatedShipments struct {
	Data []models.Shipment `json:"data"`
	Meta PaginationMeta    `json:"meta"`
}

type ShipmentService interface {
	// Customer
	GetByOrderMine(userID, orderID uint) (*models.Shipment, error)

	// Admin
	Create(input CreateShipmentInput) (*models.Shipment, error)
	ListAll(q ShipmentListQuery) (*PaginatedShipments, error)
	GetByID(id uint) (*models.Shipment, error)
	UpdateStatus(id uint, input UpdateShipmentStatusInput) (*models.Shipment, error)
}

type shipmentService struct {
	shipmentRepo repositories.ShipmentRepository
	orderRepo    repositories.OrderRepository
}

func NewShipmentService(
	shipmentRepo repositories.ShipmentRepository,
	orderRepo repositories.OrderRepository,
) ShipmentService {
	return &shipmentService{
		shipmentRepo: shipmentRepo,
		orderRepo:    orderRepo,
	}
}

func (s *shipmentService) GetByOrderMine(userID, orderID uint) (*models.Shipment, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}

	shipment, err := s.shipmentRepo.FindByOrderID(orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, err
	}
	return shipment, nil
}

func (s *shipmentService) Create(input CreateShipmentInput) (*models.Shipment, error) {
	order, err := s.orderRepo.FindByID(input.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.Status != models.OrderStatusPaid && order.Status != models.OrderStatusPacked {
		return nil, fmt.Errorf("%w: status pesanan %s", ErrOrderCannotBeShipped, order.Status)
	}

	if _, err := s.shipmentRepo.FindByOrderID(order.ID); err == nil {
		return nil, ErrShipmentAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	shipment := &models.Shipment{
		OrderID:        order.ID,
		Courier:        strings.TrimSpace(input.Courier),
		Service:        strings.TrimSpace(input.Service),
		TrackingNumber: strings.TrimSpace(input.TrackingNumber),
		ShippingCost:   input.ShippingCost,
		Status:         models.ShipmentStatusPending,
	}
	if err := s.shipmentRepo.Create(shipment); err != nil {
		return nil, err
	}
	return shipment, nil
}

func (s *shipmentService) ListAll(q ShipmentListQuery) (*PaginatedShipments, error) {
	page := q.Page
	if page < 1 {
		page = defaultListPage
	}
	limit := q.Limit
	if limit < 1 {
		limit = defaultListLimit
	}

	status := strings.ToLower(strings.TrimSpace(q.Status))
	if status != "" && !validShipmentStatuses[status] {
		return nil, ErrInvalidShipmentStatus
	}

	shipments, total, err := s.shipmentRepo.FindAll(repositories.ShipmentFilter{
		OrderID: q.OrderID,
		Status:  status,
		Limit:   limit,
		Offset:  (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedShipments{Data: shipments, Meta: newPaginationMeta(page, limit, total)}, nil
}

func (s *shipmentService) GetByID(id uint) (*models.Shipment, error) {
	shipment, err := s.shipmentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, err
	}
	return shipment, nil
}

func (s *shipmentService) UpdateStatus(id uint, input UpdateShipmentStatusInput) (*models.Shipment, error) {
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if !validShipmentStatuses[status] {
		return nil, ErrInvalidShipmentStatus
	}

	var shippedAt, deliveredAt *time.Time
	now := time.Now()
	switch status {
	case models.ShipmentStatusShipped:
		shippedAt = &now
	case models.ShipmentStatusDelivered:
		deliveredAt = &now
	}

	shipment, err := s.shipmentRepo.UpdateStatus(
		id,
		status,
		strings.TrimSpace(input.TrackingNumber),
		shippedAt,
		deliveredAt,
		func(current string) error {
			if !canTransitionShipment(current, status) {
				return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, current, status)
			}
			return nil
		},
	)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrShipmentNotFound
		}
		return nil, err
	}
	return shipment, nil
}
