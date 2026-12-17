package services

import (
	"errors"
	"fmt"
	"strings"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var (
	ErrOrderNotFound           = errors.New("pesanan tidak ditemukan")
	ErrInvalidStatus           = errors.New("status tidak valid, pilihan: pending, paid, packed, shipped, completed, cancelled")
	ErrInvalidStatusTransition = errors.New("perubahan status tidak diperbolehkan")

	// Dipakai ulang dari repository supaya handler cukup mengenal package services.
	ErrProductUnavailable = repositories.ErrProductUnavailable
	ErrInsufficientStock  = repositories.ErrInsufficientStock
)

var validOrderStatuses = map[string]bool{
	models.OrderStatusPending:   true,
	models.OrderStatusPaid:      true,
	models.OrderStatusPacked:    true,
	models.OrderStatusShipped:   true,
	models.OrderStatusCompleted: true,
	models.OrderStatusCancelled: true,
}

// Alur status yang diizinkan.
var allowedStatusTransitions = map[string][]string{
	models.OrderStatusPending: {models.OrderStatusPaid, models.OrderStatusCancelled},
	models.OrderStatusPaid:    {models.OrderStatusPacked, models.OrderStatusCancelled},
	models.OrderStatusPacked:  {models.OrderStatusShipped},
	models.OrderStatusShipped: {models.OrderStatusCompleted},
}

func canTransition(from, to string) bool {
	for _, next := range allowedStatusTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gte=1,lte=1000"`
}

type CreateOrderInput struct {
	Items           []OrderItemInput `json:"items" binding:"required,min=1,max=50,dive"`
	ShippingName    string           `json:"shipping_name" binding:"required,max=100"`
	ShippingPhone   string           `json:"shipping_phone" binding:"required,max=20"`
	ShippingAddress string           `json:"shipping_address" binding:"required"`
	ShippingNote    string           `json:"shipping_note"`
}

type UpdateOrderStatusInput struct {
	Status string `json:"status" binding:"required"`
}

type OrderListQuery struct {
	Page   int    `form:"page" binding:"omitempty,gte=1"`
	Limit  int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
	Status string `form:"status"`
}

type PaginatedOrders struct {
	Data []models.Order `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

type OrderService interface {
	// untuk customer (hanya pesanan miliknya)
	Create(userID uint, input CreateOrderInput) (*models.Order, error)
	ListMine(userID uint, q OrderListQuery) (*PaginatedOrders, error)
	GetMine(userID, id uint) (*models.Order, error)
	Cancel(userID, id uint) (*models.Order, error)

	// untuk admin (semua pesanan)
	ListAll(q OrderListQuery) (*PaginatedOrders, error)
	GetByID(id uint) (*models.Order, error)
	UpdateStatus(id uint, status string) (*models.Order, error)
}

type orderService struct {
	repo repositories.OrderRepository
}

func NewOrderService(repo repositories.OrderRepository) OrderService {
	return &orderService{repo: repo}
}

func (s *orderService) Create(userID uint, input CreateOrderInput) (*models.Order, error) {
	// Gabungkan item dengan product_id yang sama, urutan kemunculan dipertahankan.
	qty := make(map[uint]int)
	var order []uint
	for _, it := range input.Items {
		if _, seen := qty[it.ProductID]; !seen {
			order = append(order, it.ProductID)
		}
		qty[it.ProductID] += it.Quantity
	}

	items := make([]models.OrderItem, 0, len(order))
	for _, productID := range order {
		items = append(items, models.OrderItem{ProductID: productID, Quantity: qty[productID]})
	}

	newOrder := &models.Order{
		UserID:          userID,
		ShippingName:    strings.TrimSpace(input.ShippingName),
		ShippingPhone:   strings.TrimSpace(input.ShippingPhone),
		ShippingAddress: strings.TrimSpace(input.ShippingAddress),
		ShippingNote:    strings.TrimSpace(input.ShippingNote),
		Items:           items,
	}
	if err := s.repo.Create(newOrder); err != nil {
		return nil, err
	}
	return newOrder, nil
}

func (s *orderService) list(userID uint, q OrderListQuery) (*PaginatedOrders, error) {
	page := q.Page
	if page < 1 {
		page = defaultListPage
	}
	limit := q.Limit
	if limit < 1 {
		limit = defaultListLimit
	}

	status := strings.ToLower(strings.TrimSpace(q.Status))
	if status != "" && !validOrderStatuses[status] {
		return nil, ErrInvalidStatus
	}

	orders, total, err := s.repo.FindAll(repositories.OrderFilter{
		UserID: userID,
		Status: status,
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedOrders{Data: orders, Meta: newPaginationMeta(page, limit, total)}, nil
}

func (s *orderService) ListMine(userID uint, q OrderListQuery) (*PaginatedOrders, error) {
	return s.list(userID, q)
}

func (s *orderService) ListAll(q OrderListQuery) (*PaginatedOrders, error) {
	return s.list(0, q)
}

func (s *orderService) GetByID(id uint) (*models.Order, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

// GetMine mengembalikan "tidak ditemukan" (bukan "dilarang") kalau pesanan milik orang lain,
// supaya orang tidak bisa menebak ID pesanan user lain.
func (s *orderService) GetMine(userID, id uint) (*models.Order, error) {
	order, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

func (s *orderService) updateStatus(id uint, newStatus string, validate func(current string) error) (*models.Order, error) {
	order, err := s.repo.UpdateStatus(id, newStatus, validate)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

// Cancel: customer hanya boleh membatalkan pesanannya sendiri yang masih pending.
func (s *orderService) Cancel(userID, id uint) (*models.Order, error) {
	if _, err := s.GetMine(userID, id); err != nil {
		return nil, err
	}
	return s.updateStatus(id, models.OrderStatusCancelled, func(current string) error {
		if current != models.OrderStatusPending {
			return fmt.Errorf("%w: hanya pesanan berstatus pending yang bisa dibatalkan", ErrInvalidStatusTransition)
		}
		return nil
	})
}

// UpdateStatus: dipakai admin, mengikuti alur di allowedStatusTransitions.
func (s *orderService) UpdateStatus(id uint, status string) (*models.Order, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if !validOrderStatuses[status] {
		return nil, ErrInvalidStatus
	}
	return s.updateStatus(id, status, func(current string) error {
		if !canTransition(current, status) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, current, status)
		}
		return nil
	})
}