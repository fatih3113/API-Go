package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// public: group tanpa login. admin: group yang dipasangi AuthRequired + AdminOnly.
func RegisterProductRoutes(public, admin *gin.RouterGroup, h *handlers.ProductHandler) {
	// Siapa pun boleh melihat katalog
	public.GET("/products", h.GetAll)
	public.GET("/products/:id", h.GetByID)

	// Hanya admin yang boleh mengubah
	admin.POST("/products", h.Create)
	admin.PUT("/products/:id", h.Update)
	admin.DELETE("/products/:id", h.Delete)
}