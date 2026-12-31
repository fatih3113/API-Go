package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// public: group terbuka untuk semua.
// authed: group yang dipasangi AuthRequired (user login).
func RegisterReviewRoutes(public, authed *gin.RouterGroup, h *handlers.ReviewHandler) {
	// Publik: lihat ulasan produk
	public.GET("/products/:id/reviews", h.ListByProduct)

	// Customer: buat & hapus ulasan milik sendiri
	authed.POST("/reviews", h.Create)
	authed.DELETE("/reviews/:id", h.DeleteMine)
}
