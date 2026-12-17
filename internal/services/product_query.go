
package services

import (
	"errors"
	"strings"

	"notes_api/internal/models"
	"notes_api/internal/repositories"
)

var (
	ErrInvalidSort = errors.New(
		"sort tidak valid, pilihan: newest, oldest, price_asc, price_desc, name_asc, name_desc",
	)

	ErrInvalidPriceRange = errors.New(
		"min_price tidak boleh lebih besar dari max_price",
	)
)

const (
	defaultListPage  = 1
	defaultListLimit = 10
)

// Whitelist sorting
var productSortOptions = map[string]string{
	"newest":     "created_at DESC, id DESC",
	"oldest":     "created_at ASC, id ASC",
	"price_asc":  "price ASC, id ASC",
	"price_desc": "price DESC, id DESC",
	"name_asc":   "name ASC, id ASC",
	"name_desc":  "name DESC, id DESC",
}

// ProductQuery
type ProductQuery struct {
	Page       int    `form:"page" binding:"omitempty,gte=1"`
	Limit      int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
	Search     string `form:"search"`
	CategoryID uint   `form:"category_id"`
	Gender     string `form:"gender"`
	MinPrice   *int64 `form:"min_price" binding:"omitempty,gte=0"`
	MaxPrice   *int64 `form:"max_price" binding:"omitempty,gte=0"`
	Sort       string `form:"sort"`
}

// Pagination metadata
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Paginated Products
type PaginatedProducts struct {
	Data []models.Product `json:"data"`
	Meta PaginationMeta   `json:"meta"`
}

// Membuat pagination metadata
func newPaginationMeta(page, limit int, total int64) PaginationMeta {
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	}
}

// Escape karakter khusus LIKE
func escapeLike(s string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	).Replace(s)
}

// Get All Products
func (s *productService) GetAll(
	q ProductQuery,
) (*PaginatedProducts, error) {

	page := q.Page
	if page < 1 {
		page = defaultListPage
	}

	limit := q.Limit
	if limit < 1 {
		limit = defaultListLimit
	}

	sortKey := q.Sort
	if sortKey == "" {
		sortKey = "newest"
	}

	orderBy, ok := productSortOptions[sortKey]
	if !ok {
		return nil, ErrInvalidSort
	}

	// Validasi rentang harga
	if q.MinPrice != nil &&
		q.MaxPrice != nil &&
		*q.MinPrice > *q.MaxPrice {
		return nil, ErrInvalidPriceRange
	}

	// Membuat filter
	filter := repositories.ProductFilter{
		CategoryID: q.CategoryID,
		Gender:     strings.TrimSpace(q.Gender),
		MinPrice:   q.MinPrice,
		MaxPrice:   q.MaxPrice,
		OrderBy:    orderBy,
		Limit:      limit,
		Offset:     (page - 1) * limit,
	}

	// Search
	if search := strings.TrimSpace(q.Search); search != "" {
		filter.Search = "%" + escapeLike(search) + "%"
	}

	// Ambil data dari repository
	products, total, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, err
	}

	// Response
	return &PaginatedProducts{
		Data: products,
		Meta: newPaginationMeta(page, limit, total),
	}, nil
}
