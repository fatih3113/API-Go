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
	ErrPaymentNotFound      = errors.New("pembayaran tidak ditemukan")
	ErrInvalidPaymentMethod = errors.New("metode pembayaran tidak valid, pilihan: bank_transfer, ewallet, qris, cod")
	ErrInvalidPaymentStatus = errors.New("status pembayaran tidak valid, pilihan: pending, paid, failed, expired, refunded")
	ErrOrderCannotBePaid    = errors.New("pesanan tidak dapat dibayar")
)

var validPaymentMethods = map[string]bool{
	"bank_transfer": true,
	"ewallet":       true,
	"qris":          true,
	"cod":           true,
}

var validPaymentStatuses = map[string]bool{
	models.PaymentStatusPending:  true,
	models.PaymentStatusPaid:     true,
	models.PaymentStatusFailed:   true,
	models.PaymentStatusExpired:  true,
	models.PaymentStatusRefunded: true,
}

var allowedPaymentTransitions = map[string][]string{
	models.PaymentStatusPending: {models.PaymentStatusPaid, models.PaymentStatusFailed, models.PaymentStatusExpired},
	models.PaymentStatusPaid:    {models.PaymentStatusRefunded},
}

func canTransitionPayment(from, to string) bool {
	for _, next := range allowedPaymentTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

type CreatePaymentInput struct {
	OrderID     uint   `json:"order_id" binding:"required"`
	Method      string `json:"method" binding:"required"`
	ReferenceID string `json:"reference_id" binding:"omitempty,max=100"`
}

type UpdatePaymentStatusInput struct {
	Status string `json:"status" binding:"required"`
}

type PaymentListQuery struct {
	Page    int    `form:"page" binding:"omitempty,gte=1"`
	Limit   int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
	OrderID uint   `form:"order_id" binding:"omitempty,gte=1"`
	Status  string `form:"status"`
}

type PaginatedPayments struct {
	Data []models.Payment `json:"data"`
	Meta PaginationMeta   `json:"meta"`
}

type PaymentService interface {
	// Customer
	Create(userID uint, input CreatePaymentInput) (*models.Payment, error)
	ListMine(userID uint, q PaymentListQuery) (*PaginatedPayments, error)
	GetMine(userID, id uint) (*models.Payment, error)

	// Admin
	ListAll(q PaymentListQuery) (*PaginatedPayments, error)
	GetByID(id uint) (*models.Payment, error)
	UpdateStatus(id uint, status string) (*models.Payment, error)
}

type paymentService struct {
	paymentRepo repositories.PaymentRepository
	orderRepo   repositories.OrderRepository
}

func NewPaymentService(
	paymentRepo repositories.PaymentRepository,
	orderRepo repositories.OrderRepository,
) PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
	}
}

func (s *paymentService) Create(userID uint, input CreatePaymentInput) (*models.Payment, error) {
	method := strings.ToLower(strings.TrimSpace(input.Method))
	if !validPaymentMethods[method] {
		return nil, ErrInvalidPaymentMethod
	}

	order, err := s.orderRepo.FindByID(input.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}
	if order.Status != models.OrderStatusPending {
		return nil, fmt.Errorf("%w: status pesanan sudah %s", ErrOrderCannotBePaid, order.Status)
	}

	existing, err := s.paymentRepo.FindByOrderID(order.ID)
	if err != nil {
		return nil, err
	}
	for _, p := range existing {
		if p.Status == models.PaymentStatusPending || p.Status == models.PaymentStatusPaid {
			return nil, fmt.Errorf("%w: sudah ada pembayaran berstatus %s", ErrOrderCannotBePaid, p.Status)
		}
	}

	payment := &models.Payment{
		OrderID:     order.ID,
		UserID:      userID,
		Method:      method,
		Amount:      order.TotalPrice,
		Status:      models.PaymentStatusPending,
		ReferenceID: strings.TrimSpace(input.ReferenceID),
	}
	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *paymentService) list(userID uint, q PaymentListQuery) (*PaginatedPayments, error) {
	page := q.Page
	if page < 1 {
		page = defaultListPage
	}
	limit := q.Limit
	if limit < 1 {
		limit = defaultListLimit
	}

	status := strings.ToLower(strings.TrimSpace(q.Status))
	if status != "" && !validPaymentStatuses[status] {
		return nil, ErrInvalidPaymentStatus
	}

	payments, total, err := s.paymentRepo.FindAll(repositories.PaymentFilter{
		UserID:  userID,
		OrderID: q.OrderID,
		Status:  status,
		Limit:   limit,
		Offset:  (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedPayments{Data: payments, Meta: newPaginationMeta(page, limit, total)}, nil
}

func (s *paymentService) ListMine(userID uint, q PaymentListQuery) (*PaginatedPayments, error) {
	return s.list(userID, q)
}

func (s *paymentService) ListAll(q PaymentListQuery) (*PaginatedPayments, error) {
	return s.list(0, q)
}

func (s *paymentService) GetByID(id uint) (*models.Payment, error) {
	payment, err := s.paymentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (s *paymentService) GetMine(userID, id uint) (*models.Payment, error) {
	payment, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if payment.UserID != userID {
		return nil, ErrPaymentNotFound
	}
	return payment, nil
}

func (s *paymentService) UpdateStatus(id uint, status string) (*models.Payment, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if !validPaymentStatuses[status] {
		return nil, ErrInvalidPaymentStatus
	}

	var paidAt *time.Time
	if status == models.PaymentStatusPaid {
		now := time.Now()
		paidAt = &now
	}

	payment, err := s.paymentRepo.UpdateStatus(id, status, paidAt, func(current string) error {
		if !canTransitionPayment(current, status) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, current, status)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return payment, nil
}
