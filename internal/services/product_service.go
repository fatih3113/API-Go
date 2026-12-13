package services

import (
	"errors"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var ErrProductNotFound = errors.New("produk tidak ditemukan")

// ProductInput dipakai untuk request create & update.
type ProductInput struct {
	CategoryID  uint   `json:"category_id" binding:"required"`
	Name        string `json:"name" binding:"required,max=150"`
	Price       int64  `json:"price" binding:"gte=0"`
	Stock       int    `json:"stock" binding:"gte=0"`
	Gender      string `json:"gender" binding:"max=20"`
	SizeCM      int    `json:"size_cm" binding:"gte=0"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url" binding:"max=255"`
	IsActive    *bool  `json:"is_active"` // pointer: kalau tidak dikirim, defaultnya true
}

type ProductService interface {
	Create(input ProductInput) (*models.Product, error)
	GetAll() ([]models.Product, error)
	GetByID(id uint) (*models.Product, error)
	Update(id uint, input ProductInput) (*models.Product, error)
	Delete(id uint) error
}

type productService struct {
	repo         repositories.ProductRepository
	categoryRepo repositories.CategoryRepository
}

func NewProductService(
	repo repositories.ProductRepository,
	categoryRepo repositories.CategoryRepository,
) ProductService {
	return &productService{repo: repo, categoryRepo: categoryRepo}
}

// ensureCategoryExists memastikan category_id yang dikirim benar-benar ada.
func (s *productService) ensureCategoryExists(categoryID uint) error {
	if _, err := s.categoryRepo.FindByID(categoryID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}
	return nil
}

func (s *productService) Create(input ProductInput) (*models.Product, error) {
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

	// ambil ulang supaya data Category ikut terisi di respons
	return s.GetByID(product.ID)
}

func (s *productService) GetAll() ([]models.Product, error) {
	return s.repo.FindAll()
}

func (s *productService) GetByID(id uint) (*models.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) Update(id uint, input ProductInput) (*models.Product, error) {
	product, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCategoryExists(input.CategoryID); err != nil {
		return nil, err
	}

	product.CategoryID = input.CategoryID
	product.Category = nil // kosongkan agar GORM tidak menimpa CategoryID dengan kategori lama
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

func (s *productService) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}