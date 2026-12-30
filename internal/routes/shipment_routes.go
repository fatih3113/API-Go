package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// authed: group yang dipasangi AuthRequired (user login).
// admin : group yang dipasangi AuthRequired + AdminOnly.
func RegisterShipmentRoutes(authed, admin *gin.RouterGroup, h *handlers.ShipmentHandler) {
	// Customer: melihat pengiriman/resi dari pesanannya sendiri
	authed.GET("/orders/:id/shipment", h.GetByOrderMine)

	// Admin: kelola pengiriman
	admin.POST("/admin/shipments", h.Create)
	admin.GET("/admin/shipments", h.ListAll)
	admin.GET("/admin/shipments/:id", h.GetByID)
	admin.PATCH("/admin/shipments/:id/status", h.UpdateStatus)
}
