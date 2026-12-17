
package services

import (
	"errors"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var ErrProductNotFound = errors.New("produk tidak ditemukan")

// ProductInput untuk create dan update
type ProductInput struct {
	CategoryID  uint   `json:"category_id" binding:"required"`
	Name        string `json:"name" binding:"required,max=150"`
	Price       int64  `json:"price" binding:"gte=0"`
	Stock       int    `json:"stock" binding:"gte=0"`
	Gender      string `json:"gender" binding:"max=20"`
	SizeCM      int    `json:"size_cm" binding:"gte=0"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url" binding:"max=255"`
	IsActive    *bool  `json:"is_active"`
}

// Product Service Interface
type ProductService interface {
	Create(input ProductInput) (*models.Product, error)
	GetAll(query ProductQuery) (*PaginatedProducts, error)
	GetByID(id uint) (*models.Product, error)
	Update(id uint, input ProductInput) (*models.Product, error)
	Delete(id uint) error
}

// Product Service
type productService struct {
	repo         repositories.ProductRepository
	categoryRepo repositories.CategoryRepository
}

// Constructor
func NewProductService(
	repo repositories.ProductRepository,
	categoryRepo repositories.CategoryRepository,
) ProductService {

	return &productService{
		repo:         repo,
		categoryRepo: categoryRepo,
	}
}

// Memastikan kategori tersedia
func (s *productService) ensureCategoryExists(
	categoryID uint,
) error {

	_, err := s.categoryRepo.FindByID(categoryID)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}

		return err
	}

	return nil
}

// Create Product
func (s *productService) Create(
	input ProductInput,
) (*models.Product, error) {

	if err := s.ensureCategoryExists(input.CategoryID); err != nil {
		return nil, err
	}

	isActive := true

	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	product := &models.Product{
		CategoryID:  input.CategoryID,
		Name:        input.Name,
		Price:       input.Price,
		Stock:       input.Stock,
		Gender:      input.Gender,
		SizeCM:      input.SizeCM,
		Description: input.Description,
		ImageURL:    input.ImageURL,
		IsActive:    isActive,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	return s.GetByID(product.ID)
}

// Get Product By ID
func (s *productService) GetByID(
	id uint,
) (*models.Product, error) {

	product, err := s.repo.FindByID(id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}

		return nil, err
	}

	return product, nil
}

// Update Product
func (s *productService) Update(
	id uint,
	input ProductInput,
) (*models.Product, error) {

	product, err := s.GetByID(id)

	if err != nil {
		return nil, err
	}

	if err := s.ensureCategoryExists(input.CategoryID); err != nil {
		return nil, err
	}

	product.CategoryID = input.CategoryID
	product.Category = nil
	product.Name = input.Name
	product.Price = input.Price
	product.Stock = input.Stock
	product.Gender = input.Gender
	product.SizeCM = input.SizeCM
	product.Description = input.Description
	product.ImageURL = input.ImageURL

	if input.IsActive != nil {
		product.IsActive = *input.IsActive
	}

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

// Delete Product
func (s *productService) Delete(id uint) error {

	if _, err := s.GetByID(id); err != nil {
		return err
	}

	return s.repo.Delete(id)
}
