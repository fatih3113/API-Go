package repositories

import (
	"time"

	"notes_api/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentFilter struct {
	UserID  uint // 0 = semua user
	OrderID uint // 0 = semua order
	Status  string
	Limit   int
	Offset  int
}

type PaymentRepository interface {
	Create(payment *models.Payment) error
	FindByID(id uint) (*models.Payment, error)
	FindByOrderID(orderID uint) ([]models.Payment, error)
	FindAll(filter PaymentFilter) ([]models.Payment, int64, error)
	UpdateStatus(id uint, newStatus string, paidAt *time.Time, validate func(current string) error) (*models.Payment, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

func (r *paymentRepository) FindByID(id uint) (*models.Payment, error) {
	var payment models.Payment
	if err := r.db.Preload("Order").First(&payment, id).Error; err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) FindByOrderID(orderID uint) ([]models.Payment, error) {
	var payments []models.Payment
	err := r.db.
		Where("order_id = ?", orderID).
		Order("created_at DESC, id DESC").
		Find(&payments).Error
	return payments, err
}

func (r *paymentRepository) FindAll(f PaymentFilter) ([]models.Payment, int64, error) {
	base := r.db.Model(&models.Payment{})
	if f.UserID != 0 {
		base = base.Where("user_id = ?", f.UserID)
	}
	if f.OrderID != 0 {
		base = base.Where("order_id = ?", f.OrderID)
	}
	if f.Status != "" {
		base = base.Where("status = ?", f.Status)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	payments := make([]models.Payment, 0)
	err := base.Session(&gorm.Session{}).
		Order("created_at DESC, id DESC").
		Limit(f.Limit).
		Offset(f.Offset).
		Find(&payments).Error
	return payments, total, err
}

// UpdateStatus mengubah status pembayaran dalam satu transaksi.
// Jika status baru "paid", status Order terkait ikut diubah menjadi "paid" (jika masih pending).
func (r *paymentRepository) UpdateStatus(
	id uint,
	newStatus string,
	paidAt *time.Time,
	validate func(current string) error,
) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&payment, id).Error; err != nil {
			return err
		}
		if err := validate(payment.Status); err != nil {
			return err
		}

		updates := map[string]any{"status": newStatus}
		if paidAt != nil {
			updates["paid_at"] = paidAt
		}
		if err := tx.Model(&payment).Updates(updates).Error; err != nil {
			return err
		}
		payment.Status = newStatus
		if paidAt != nil {
			payment.PaidAt = paidAt
		}

		if newStatus == models.PaymentStatusPaid {
			if err := tx.Model(&models.Order{}).
				Where("id = ? AND status = ?", payment.OrderID, models.OrderStatusPending).
				Update("status", models.OrderStatusPaid).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
