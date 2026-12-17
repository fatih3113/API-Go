
package repositories

import (
	"notes_api/internal/models"

	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *models.Product) error
	FindAll(filter ProductFilter) ([]models.Product, int64, error)
	FindByID(id uint) (*models.Product, error)
	Update(product *models.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create
func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

// Find All
func (r *productRepository) FindAll(
	filter ProductFilter,
) ([]models.Product, int64, error) {

	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{})

	// Filter kategori
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}

	// Filter gender
	if filter.Gender != "" {
		query = query.Where("gender = ?", filter.Gender)
	}

	// Filter harga minimum
	if filter.MinPrice != nil {
		query = query.Where("price >= ?", *filter.MinPrice)
	}

	// Filter harga maksimum
	if filter.MaxPrice != nil {
		query = query.Where("price <= ?", *filter.MaxPrice)
	}

	// Search nama produk
	if filter.Search != "" {
		query = query.Where("name LIKE ?", filter.Search)
	}

	// Hitung total sebelum pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	orderBy := filter.OrderBy
	if orderBy == "" {
		orderBy = "created_at DESC, id DESC"
	}

	// Ambil data
	err := query.
		Preload("Category").
		Order(orderBy).
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&products).Error

	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Find By ID
func (r *productRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product

	if err := r.db.
		Preload("Category").
		First(&product, id).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

// Update
func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

// Delete
func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}
