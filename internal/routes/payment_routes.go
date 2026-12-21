package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// authed: group yang dipasangi AuthRequired (user login).
// admin : group yang dipasangi AuthRequired + AdminOnly.
func RegisterPaymentRoutes(authed, admin *gin.RouterGroup, h *handlers.PaymentHandler) {
	// Customer: hanya pembayaran miliknya sendiri
	authed.POST("/payments", h.Create)
	authed.GET("/payments", h.ListMine)
	authed.GET("/payments/:id", h.GetMine)

	// Admin: semua pembayaran
	admin.GET("/admin/payments", h.ListAll)
	admin.GET("/admin/payments/:id", h.GetByID)
	admin.PATCH("/admin/payments/:id/status", h.UpdateStatus)
}
