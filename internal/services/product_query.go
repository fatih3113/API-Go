package services

import (
	"errors"
	"strings"

	"notes_api/internal/models"
	"notes_api/internal/repositories"
)

var (
	ErrInvalidSort       = errors.New("sort tidak valid, pilihan: newest, oldest, price_asc, price_desc, name_asc, name_desc")
	ErrInvalidPriceRange = errors.New("min_price tidak boleh lebih besar dari max_price")
)

const (
	defaultListPage  = 1
	defaultListLimit = 10
)

// Whitelist urutan. Hanya nilai di sebelah kanan yang pernah masuk ke SQL,
// jadi input user tidak bisa dipakai untuk SQL injection lewat parameter sort.
// "id" ditambahkan sebagai pembeda supaya urutan antarhalaman stabil.
var productSortOptions = map[string]string{
	"newest":     "created_at DESC, id DESC",
	"oldest":     "created_at ASC, id ASC",
	"price_asc":  "price ASC, id ASC",
	"price_desc": "price DESC, id DESC",
	"name_asc":   "name ASC, id ASC",
	"name_desc":  "name DESC, id DESC",
}

// ProductQuery adalah query string untuk GET /products.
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

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PaginatedProducts struct {
	Data []models.Product `json:"data"`
	Meta PaginationMeta   `json:"meta"`
}

func newPaginationMeta(page, limit int, total int64) PaginationMeta {
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	}
}

// escapeLike menetralkan karakter khusus LIKE (% dan _) di input pencarian.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *productService) GetAll(q ProductQuery) (*PaginatedProducts, error) {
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

	if q.MinPrice != nil && q.MaxPrice != nil && *q.MinPrice > *q.MaxPrice {
		return nil, ErrInvalidPriceRange
	}

	filter := repositories.ProductFilter{
		CategoryID: q.CategoryID,
		Gender:     strings.TrimSpace(q.Gender),
		MinPrice:   q.MinPrice,
		MaxPrice:   q.MaxPrice,
		OrderBy:    orderBy,
		Limit:      limit,
		Offset:     (page - 1) * limit,
	}
	if search := strings.TrimSpace(q.Search); search != "" {
		filter.Search = "%" + escapeLike(search) + "%"
	}

	products, total, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, err
	}

	return &PaginatedProducts{
		Data: products,
		Meta: newPaginationMeta(page, limit, total),
	}, nil
}