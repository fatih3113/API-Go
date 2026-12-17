package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// authed: group yang dipasangi AuthRequired (user login).
// admin : group yang dipasangi AuthRequired + AdminOnly.
func RegisterOrderRoutes(authed, admin *gin.RouterGroup, h *handlers.OrderHandler) {
	// Customer: hanya pesanan miliknya sendiri
	authed.POST("/orders", h.Create)
	authed.GET("/orders", h.ListMine)
	authed.GET("/orders/:id", h.GetMine)
	authed.PATCH("/orders/:id/cancel", h.Cancel)

	// Admin: semua pesanan
	admin.GET("/admin/orders", h.ListAll)
	admin.GET("/admin/orders/:id", h.GetByID)
	admin.PATCH("/admin/orders/:id/status", h.UpdateStatus)
}