package models

import "time"

const (
	ShipmentStatusPending   = "pending"   // menunggu pengiriman
	ShipmentStatusShipped   = "shipped"   // sedang dikirim
	ShipmentStatusDelivered = "delivered" // sudah diterima
	ShipmentStatusReturned  = "returned"  // dikembalikan
)

// Shipment menyimpan informasi kurir, ongkos kirim, dan nomor resi untuk suatu Order.
type Shipment struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	OrderID        uint       `gorm:"not null;uniqueIndex" json:"order_id"`
	Order          *Order     `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Courier        string     `gorm:"size:50;not null" json:"courier"`
	Service        string     `gorm:"size:50" json:"service,omitempty"`
	TrackingNumber string     `gorm:"size:100;index" json:"tracking_number,omitempty"`
	ShippingCost   int64      `gorm:"not null;default:0" json:"shipping_cost"`
	Status         string     `gorm:"size:20;not null;default:pending;index" json:"status"`
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
