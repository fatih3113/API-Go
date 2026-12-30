package handlers

import (
	"errors"
	"net/http"

	"notes_api/internal/services"

	"github.com/gin-gonic/gin"
)

type ShipmentHandler struct {
	service services.ShipmentService
}

func NewShipmentHandler(service services.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{service: service}
}

func (h *ShipmentHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrShipmentNotFound), errors.Is(err, services.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidShipmentStatus):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrShipmentAlreadyExists),
		errors.Is(err, services.ErrOrderCannotBeShipped),
		errors.Is(err, services.ErrInvalidStatusTransition):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan pada server"})
	}
}

// ---------- Customer ----------

// GET /orders/:id/shipment
func (h *ShipmentHandler) GetByOrderMine(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	orderID, ok := parseIDParam(c)
	if !ok {
		return
	}
	shipment, err := h.service.GetByOrderMine(userID, orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, shipment)
}

// ---------- Admin ----------

// POST /admin/shipments
func (h *ShipmentHandler) Create(c *gin.Context) {
	var input services.CreateShipmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	shipment, err := h.service.Create(input)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, shipment)
}

// GET /admin/shipments
func (h *ShipmentHandler) ListAll(c *gin.Context) {
	var q services.ShipmentListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.service.ListAll(q)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GET /admin/shipments/:id
func (h *ShipmentHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	shipment, err := h.service.GetByID(id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, shipment)
}

// PATCH /admin/shipments/:id/status
func (h *ShipmentHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var input services.UpdateShipmentStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	shipment, err := h.service.UpdateStatus(id, input)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, shipment)
}
