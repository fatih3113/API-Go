package routes

import (
	"notes_api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// authed: group yang dipasangi AuthRequired (user login).
func RegisterCartRoutes(authed *gin.RouterGroup, h *handlers.CartHandler) {
	cart := authed.Group("/cart")
	cart.GET("", h.GetCart)
	cart.DELETE("", h.ClearCart)
	cart.POST("/items", h.AddItem)
	cart.PATCH("/items/:id", h.UpdateItem)
	cart.DELETE("/items/:id", h.RemoveItem)
}
