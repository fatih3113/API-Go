package services

import (
	"errors"
	"strings"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"gorm.io/gorm"
)

var (
	ErrReviewNotFound      = errors.New("ulasan tidak ditemukan")
	ErrReviewAlreadyExists = errors.New("anda sudah memberi ulasan untuk produk ini")
	ErrReviewNotAllowed    = errors.New("hanya pesanan berstatus completed yang memuat produk ini yang dapat diulas")
)

type CreateReviewInput struct {
	OrderID   uint   `json:"order_id" binding:"required"`
	ProductID uint   `json:"product_id" binding:"required"`
	Rating    int    `json:"rating" binding:"required,gte=1,lte=5"`
	Comment   string `json:"comment" binding:"omitempty,max=1000"`
}

type ReviewListQuery struct {
	Page  int `form:"page" binding:"omitempty,gte=1"`
	Limit int `form:"limit" binding:"omitempty,gte=1,lte=100"`
}

type PaginatedReviews struct {
	Data []models.Review `json:"data"`
	Meta PaginationMeta  `json:"meta"`
}

type ReviewService interface {
	Create(userID uint, input CreateReviewInput) (*models.Review, error)
	ListByProduct(productID uint, q ReviewListQuery) (*PaginatedReviews, error)
	DeleteMine(userID, id uint) error
}

type reviewService struct {
	reviewRepo repositories.ReviewRepository
	orderRepo  repositories.OrderRepository
}

func NewReviewService(
	reviewRepo repositories.ReviewRepository,
	orderRepo repositories.OrderRepository,
) ReviewService {
	return &reviewService{
		reviewRepo: reviewRepo,
		orderRepo:  orderRepo,
	}
}

func (s *reviewService) Create(userID uint, input CreateReviewInput) (*models.Review, error) {
	order, err := s.orderRepo.FindByID(input.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}
	if order.Status != models.OrderStatusCompleted {
		return nil, ErrReviewNotAllowed
	}

	hasProduct := false
	for _, item := range order.Items {
		if item.ProductID == input.ProductID {
			hasProduct = true
			break
		}
	}
	if !hasProduct {
		return nil, ErrReviewNotAllowed
	}

	if _, err := s.reviewRepo.FindByUserAndProduct(userID, input.ProductID); err == nil {
		return nil, ErrReviewAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	review := &models.Review{
		UserID:    userID,
		ProductID: input.ProductID,
		OrderID:   input.OrderID,
		Rating:    input.Rating,
		Comment:   strings.TrimSpace(input.Comment),
	}
	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *reviewService) ListByProduct(productID uint, q ReviewListQuery) (*PaginatedReviews, error) {
	page := q.Page
	if page < 1 {
		page = defaultListPage
	}
	limit := q.Limit
	if limit < 1 {
		limit = defaultListLimit
	}

	reviews, total, err := s.reviewRepo.FindByProductID(productID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return &PaginatedReviews{Data: reviews, Meta: newPaginationMeta(page, limit, total)}, nil
}

func (s *reviewService) DeleteMine(userID, id uint) error {
	review, err := s.reviewRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrReviewNotFound
		}
		return err
	}
	if review.UserID != userID {
		return ErrReviewNotFound
	}
	if err := s.reviewRepo.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrReviewNotFound
		}
		return err
	}
	return nil
}
