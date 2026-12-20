package services

import (
	"errors"
	"fmt"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var ErrCartItemNotFound = errors.New("item tidak ditemukan di keranjang")

type AddToCartInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gte=1,lte=1000"`
}

type UpdateCartItemInput struct {
	Quantity int `json:"quantity" binding:"required,gte=1,lte=1000"`
}

type CartService interface {
	GetCart(userID uint) (*models.Cart, error)
	AddItem(userID uint, input AddToCartInput) (*models.Cart, error)
	UpdateItem(userID, productID uint, input UpdateCartItemInput) (*models.Cart, error)
	RemoveItem(userID, productID uint) (*models.Cart, error)
	ClearCart(userID uint) error
}

type cartService struct {
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductRepository
}

func NewCartService(
	cartRepo repositories.CartRepository,
	productRepo repositories.ProductRepository,
) CartService {
	return &cartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *cartService) GetCart(userID uint) (*models.Cart, error) {
	return s.cartRepo.GetOrCreateByUserID(userID)
}

func (s *cartService) AddItem(userID uint, input AddToCartInput) (*models.Cart, error) {
	product, err := s.productRepo.FindByID(input.ProductID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: id %d", ErrProductUnavailable, input.ProductID)
		}
		return nil, err
	}
	if !product.IsActive {
		return nil, fmt.Errorf("%w: %s", ErrProductUnavailable, product.Name)
	}

	cart, err := s.cartRepo.GetOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	desiredQty := input.Quantity
	if existing, err := s.cartRepo.FindItem(cart.ID, input.ProductID); err == nil {
		desiredQty += existing.Quantity
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if product.Stock < desiredQty {
		return nil, fmt.Errorf("%w: %s (tersisa %d)", ErrInsufficientStock, product.Name, product.Stock)
	}

	if err := s.cartRepo.AddItem(cart.ID, input.ProductID, input.Quantity); err != nil {
		return nil, err
	}
	return s.cartRepo.GetOrCreateByUserID(userID)
}

func (s *cartService) UpdateItem(userID, productID uint, input UpdateCartItemInput) (*models.Cart, error) {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: id %d", ErrProductUnavailable, productID)
		}
		return nil, err
	}
	if !product.IsActive {
		return nil, fmt.Errorf("%w: %s", ErrProductUnavailable, product.Name)
	}
	if product.Stock < input.Quantity {
		return nil, fmt.Errorf("%w: %s (tersisa %d)", ErrInsufficientStock, product.Name, product.Stock)
	}

	cart, err := s.cartRepo.GetOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.cartRepo.UpdateItemQuantity(cart.ID, productID, input.Quantity); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCartItemNotFound
		}
		return nil, err
	}
	return s.cartRepo.GetOrCreateByUserID(userID)
}

func (s *cartService) RemoveItem(userID, productID uint) (*models.Cart, error) {
	cart, err := s.cartRepo.GetOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.cartRepo.RemoveItem(cart.ID, productID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCartItemNotFound
		}
		return nil, err
	}
	return s.cartRepo.GetOrCreateByUserID(userID)
}

func (s *cartService) ClearCart(userID uint) error {
	cart, err := s.cartRepo.GetOrCreateByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.ClearCart(cart.ID)
}
