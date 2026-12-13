package repositories

import (
	"notes_api/internal/models"

	"gorm.io/gorm"
)


// buat interfacenya terlebih dahulu
type CategoryRepository interface {
	Create(category *models.Category) error
	FindAll() ([]models.Category, error)
	FindByID(id uint) (*models.Category, error)
	Update(category *models.Category) error
	Delete(id uint) error
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}


//create
func (r *categoryRepository) Create(category *models.Category) error {
	return r.db.Create(category).Error
}


//get al
func (r *categoryRepository) FindAll() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Order("id ASC").Find(&categories).Error
	return categories, err
}


//Get ById
func (r *categoryRepository) FindByID(id uint) (*models.Category, error) {
	var category models.Category
	if err := r.db.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}


//update
func (r *categoryRepository) Update(category *models.Category) error {
	return r.db.Save(category).Error
}


//delete
func (r *categoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}