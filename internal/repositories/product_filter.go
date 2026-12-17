
package repositories

type ProductFilter struct {
	CategoryID uint
	Gender     string
	MinPrice   *int64
	MaxPrice   *int64
	Search     string
	OrderBy    string
	Limit      int
	Offset     int
}
