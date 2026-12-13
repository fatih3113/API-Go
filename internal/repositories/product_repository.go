package repositories

import (
	"notes_api/internal/models"

	"gorm.io/gorm"
)


// buat interface
type ProductRepository interface {
	Create(product *models.Product) error
	FindAll() ([]models.Product, error)
	FindByID(id uint) (*models.Product, error)
	Update(product *models.Product) error
	Delete(id uint) error
}


type productRepository struct{

	db *gorm.DB

}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}


//create
func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}


// Get all
func (r *productRepository) FindAll() ([]models.Product, error) {
	var product []models.Product
	err := r.db.Order("id ASC").Find(&product).Error
	return product, err
}

//get ById
func (r *productRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	if err := r.db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}


//update
func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}


// delete
func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}