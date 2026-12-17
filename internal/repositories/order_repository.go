package repositories

import (
	"errors"
	"fmt"
	"sort"

	"notes_api/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrProductUnavailable = errors.New("produk tidak tersedia")
	ErrInsufficientStock  = errors.New("stok tidak mencukupi")
)

type OrderFilter struct {
	UserID uint // 0 = semua user
	Status string
	Limit  int
	Offset int
}

type OrderRepository interface {
	Create(order *models.Order) error
	FindByID(id uint) (*models.Order, error)
	FindAll(filter OrderFilter) ([]models.Order, int64, error)
	UpdateStatus(id uint, newStatus string, validate func(current string) error) (*models.Order, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create membuat pesanan, menyalin harga produk, dan mengurangi stok
// dalam SATU transaksi: kalau satu langkah gagal, semuanya dibatalkan.
func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Urutkan berdasarkan ProductID supaya dua checkout bersamaan
		// mengunci baris dengan urutan sama (mencegah deadlock).
		sort.Slice(order.Items, func(i, j int) bool {
			return order.Items[i].ProductID < order.Items[j].ProductID
		})

		var total int64
		for i := range order.Items {
			item := &order.Items[i]

			// FOR UPDATE: kunci baris produk agar stok tidak diserobot checkout lain.
			var product models.Product
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, item.ProductID).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("%w: id %d", ErrProductUnavailable, item.ProductID)
				}
				return err
			}
			if !product.IsActive {
				return fmt.Errorf("%w: %s", ErrProductUnavailable, product.Name)
			}
			if product.Stock < item.Quantity {
				return fmt.Errorf("%w: %s (tersisa %d)", ErrInsufficientStock, product.Name, product.Stock)
			}

			if err := tx.Model(&product).Update("stock", gorm.Expr("stock - ?", item.Quantity)).Error; err != nil {
				return err
			}

			item.ProductName = product.Name
			item.Price = product.Price
			item.Subtotal = product.Price * int64(item.Quantity)
			total += item.Subtotal
		}

		order.TotalPrice = total
		order.Status = models.OrderStatusPending
		return tx.Create(order).Error // item ikut tersimpan otomatis
	})
}

func (r *orderRepository) FindByID(id uint) (*models.Order, error) {
	var order models.Order
	if err := r.db.Preload("Items").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindAll(f OrderFilter) ([]models.Order, int64, error) {
	base := r.db.Model(&models.Order{})
	if f.UserID != 0 {
		base = base.Where("user_id = ?", f.UserID)
	}
	if f.Status != "" {
		base = base.Where("status = ?", f.Status)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orders := make([]models.Order, 0)
	err := base.Session(&gorm.Session{}).
		Preload("Items").
		Order("created_at DESC, id DESC").
		Limit(f.Limit).
		Offset(f.Offset).
		Find(&orders).Error
	return orders, total, err
}

// UpdateStatus mengubah status pesanan dalam transaksi.
// validate dipanggil dengan status saat ini; kembalikan error untuk menolak perubahan.
// Kalau status baru "cancelled", stok semua item dikembalikan.
func (r *orderRepository) UpdateStatus(id uint, newStatus string, validate func(current string) error) (*models.Order, error) {
	var order models.Order
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, id).Error; err != nil {
			return err
		}
		if err := validate(order.Status); err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", order.ID).Find(&order.Items).Error; err != nil {
			return err
		}

		if newStatus == models.OrderStatusCancelled {
			sort.Slice(order.Items, func(i, j int) bool {
				return order.Items[i].ProductID < order.Items[j].ProductID
			})
			for _, item := range order.Items {
				err := tx.Model(&models.Product{}).
					Where("id = ?", item.ProductID).
					Update("stock", gorm.Expr("stock + ?", item.Quantity)).Error
				if err != nil {
					return err
				}
			}
		}

		if err := tx.Model(&order).Update("status", newStatus).Error; err != nil {
			return err
		}
		order.Status = newStatus
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &order, nil
}