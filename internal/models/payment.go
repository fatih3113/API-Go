package models

import "time"

const (
	PaymentStatusPending  = "pending"
	PaymentStatusPaid     = "paid"
	PaymentStatusFailed   = "failed"
	PaymentStatusExpired  = "expired"
	PaymentStatusRefunded = "refunded"
)

// Payment menyimpan catatan pembayaran untuk suatu Order.
type Payment struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	OrderID     uint       `gorm:"not null;index" json:"order_id"`
	Order       *Order     `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	UserID      uint       `gorm:"not null;index" json:"user_id"`
	Method      string     `gorm:"size:50;not null" json:"method"`
	Amount      int64      `gorm:"not null" json:"amount"`
	Status      string     `gorm:"size:20;not null;default:pending;index" json:"status"`
	ReferenceID string     `gorm:"size:100;index" json:"reference_id,omitempty"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
