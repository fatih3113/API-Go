package models

import "time"

const (
	OrderStatusPending   = "pending"   // menunggu pembayaran
	OrderStatusPaid      = "paid"      // sudah dibayar
	OrderStatusPacked    = "packed"    // sedang dikemas
	OrderStatusShipped   = "shipped"   // sudah dikirim
	OrderStatusCompleted = "completed" // selesai
	OrderStatusCancelled = "cancelled" // dibatalkan
)

type Order struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	UserID          uint        `gorm:"not null;index" json:"user_id"`
	Status          string      `gorm:"size:20;not null;default:pending;index" json:"status"`
	TotalPrice      int64       `gorm:"not null" json:"total_price"`
	ShippingName    string      `gorm:"size:100;not null" json:"shipping_name"`
	ShippingPhone   string      `gorm:"size:20;not null" json:"shipping_phone"`
	ShippingAddress string      `gorm:"type:text;not null" json:"shipping_address"`
	ShippingNote    string      `gorm:"type:text" json:"shipping_note"`
	Items           []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// OrderItem menyimpan SALINAN nama dan harga produk saat checkout,
// supaya riwayat pesanan tidak ikut berubah kalau produknya diedit atau dihapus.
type OrderItem struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	OrderID     uint   `gorm:"not null;index" json:"order_id"`
	ProductID   uint   `gorm:"not null;index" json:"product_id"`
	ProductName string `gorm:"size:150;not null" json:"product_name"`
	Price       int64  `gorm:"not null" json:"price"`
	Quantity    int    `gorm:"not null" json:"quantity"`
	Subtotal    int64  `gorm:"not null" json:"subtotal"`
}