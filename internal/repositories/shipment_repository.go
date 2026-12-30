package repositories

import (
	"time"

	"notes_api/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ShipmentFilter struct {
	OrderID uint // 0 = semua order
	Status  string
	Limit   int
	Offset  int
}

type ShipmentRepository interface {
	Create(shipment *models.Shipment) error
	FindByID(id uint) (*models.Shipment, error)
	FindByOrderID(orderID uint) (*models.Shipment, error)
	FindAll(filter ShipmentFilter) ([]models.Shipment, int64, error)
	UpdateStatus(
		id uint,
		newStatus string,
		trackingNumber string,
		shippedAt, deliveredAt *time.Time,
		validate func(current string) error,
	) (*models.Shipment, error)
}

type shipmentRepository struct {
	db *gorm.DB
}

func NewShipmentRepository(db *gorm.DB) ShipmentRepository {
	return &shipmentRepository{db: db}
}

func (r *shipmentRepository) Create(shipment *models.Shipment) error {
	return r.db.Create(shipment).Error
}

func (r *shipmentRepository) FindByID(id uint) (*models.Shipment, error) {
	var shipment models.Shipment
	if err := r.db.Preload("Order").First(&shipment, id).Error; err != nil {
		return nil, err
	}
	return &shipment, nil
}

func (r *shipmentRepository) FindByOrderID(orderID uint) (*models.Shipment, error) {
	var shipment models.Shipment
	if err := r.db.Preload("Order").Where("order_id = ?", orderID).First(&shipment).Error; err != nil {
		return nil, err
	}
	return &shipment, nil
}

func (r *shipmentRepository) FindAll(f ShipmentFilter) ([]models.Shipment, int64, error) {
	base := r.db.Model(&models.Shipment{})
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

	shipments := make([]models.Shipment, 0)
	err := base.Session(&gorm.Session{}).
		Preload("Order").
		Order("created_at DESC, id DESC").
		Limit(f.Limit).
		Offset(f.Offset).
		Find(&shipments).Error
	return shipments, total, err
}

// UpdateStatus mengubah status pengiriman dalam satu transaksi.
// Jika status baru "shipped", status Order terkait ikut diubah ke "shipped".
// Jika status baru "delivered", status Order terkait ikut diubah ke "completed".
func (r *shipmentRepository) UpdateStatus(
	id uint,
	newStatus string,
	trackingNumber string,
	shippedAt, deliveredAt *time.Time,
	validate func(current string) error,
) (*models.Shipment, error) {
	var shipment models.Shipment
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&shipment, id).Error; err != nil {
			return err
		}
		if err := validate(shipment.Status); err != nil {
			return err
		}

		updates := map[string]any{"status": newStatus}
		if trackingNumber != "" {
			updates["tracking_number"] = trackingNumber
			shipment.TrackingNumber = trackingNumber
		}
		if shippedAt != nil {
			updates["shipped_at"] = shippedAt
			shipment.ShippedAt = shippedAt
		}
		if deliveredAt != nil {
			updates["delivered_at"] = deliveredAt
			shipment.DeliveredAt = deliveredAt
		}

		if err := tx.Model(&shipment).Updates(updates).Error; err != nil {
			return err
		}
		shipment.Status = newStatus

		switch newStatus {
		case models.ShipmentStatusShipped:
			if err := tx.Model(&models.Order{}).
				Where("id = ? AND status IN ?", shipment.OrderID, []string{models.OrderStatusPaid, models.OrderStatusPacked}).
				Update("status", models.OrderStatusShipped).Error; err != nil {
				return err
			}
		case models.ShipmentStatusDelivered:
			if err := tx.Model(&models.Order{}).
				Where("id = ? AND status = ?", shipment.OrderID, models.OrderStatusShipped).
				Update("status", models.OrderStatusCompleted).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return &shipment, nil
}
