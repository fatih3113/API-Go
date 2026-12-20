package repositories

import (
	"errors"

	"notes_api/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CartRepository interface {
	GetOrCreateByUserID(userID uint) (*models.Cart, error)
	FindItem(cartID, productID uint) (*models.CartItem, error)
	AddItem(cartID, productID uint, quantity int) error
	UpdateItemQuantity(cartID, productID uint, quantity int) error
	RemoveItem(cartID, productID uint) error
	ClearCart(cartID uint) error
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db: db}
}

// GetOrCreateByUserID mengambil keranjang milik user beserta item & produknya,
// atau membuatkan keranjang baru kalau user belum punya.
func (r *cartRepository) GetOrCreateByUserID(userID uint) (*models.Cart, error) {
	cart := models.Cart{UserID: userID}
	err := r.db.
		Where(models.Cart{UserID: userID}).
		FirstOrCreate(&cart).Error
	if err != nil {
		return nil, err
	}

	if err := r.db.Preload("Items.Product").First(&cart, cart.ID).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepository) FindItem(cartID, productID uint) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.
		Where("cart_id = ? AND product_id = ?", cartID, productID).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// AddItem menambahkan produk ke keranjang; kalau sudah ada, quantity dijumlahkan.
func (r *cartRepository) AddItem(cartID, productID uint, quantity int) error {
	item := models.CartItem{
		CartID:    cartID,
		ProductID: productID,
		Quantity:  quantity,
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_id"}, {Name: "product_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"quantity": gorm.Expr("cart_items.quantity + ?", quantity),
		}),
	}).Create(&item).Error
}

func (r *cartRepository) UpdateItemQuantity(cartID, productID uint, quantity int) error {
	res := r.db.Model(&models.CartItem{}).
		Where("cart_id = ? AND product_id = ?", cartID, productID).
		Update("quantity", quantity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *cartRepository) RemoveItem(cartID, productID uint) error {
	res := r.db.
		Where("cart_id = ? AND product_id = ?", cartID, productID).
		Delete(&models.CartItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *cartRepository) ClearCart(cartID uint) error {
	err := r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}
