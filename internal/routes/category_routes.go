package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// public: group tanpa login. admin: group yang dipasangi AuthRequired + AdminOnly.
func RegisterCategoryRoutes(public, admin *gin.RouterGroup, h *handlers.CategoryHandler) {
	// Siapa pun boleh melihat kategori
	public.GET("/categories", h.GetAll)
	public.GET("/categories/:id", h.GetByID)

	// Hanya admin yang boleh mengubah
	admin.POST("/categories", h.Create)
	admin.PUT("/categories/:id", h.Update)
	admin.DELETE("/categories/:id", h.Delete)
}