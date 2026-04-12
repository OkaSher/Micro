package http

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"

	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	useCase          usecase.OrderUseCase
	idempotencyCache sync.Map
}

func NewOrderHandler(useCase usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{
		useCase: useCase,
	}
}

func (h *OrderHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/orders", h.CreateOrder)
	router.GET("/orders", h.ListOrders)
	router.GET("/orders/:id", h.GetOrder)
	router.PATCH("/orders/:id/cancel", h.CancelOrder)
}

type CreateOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	ItemName   string `json:"item_name" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	idempotencyKey := c.GetHeader("Idempotency-Key")

	if idempotencyKey != "" {
		if val, ok := h.idempotencyCache.Load(idempotencyKey); ok {
			c.JSON(http.StatusOK, val)
			return
		}
	}

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.useCase.CreateOrder(c.Request.Context(), req.CustomerID, req.ItemName, req.Amount)
	if err != nil {
		log.Printf("error creating order: %v", err)
		if errors.Is(err, usecase.ErrPaymentServiceUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Payment service unavailable", "order": order})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if idempotencyKey != "" {
		h.idempotencyCache.Store(idempotencyKey, order)
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	order, err := h.useCase.GetOrder(id)
	if err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		log.Printf("error getting order: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get order"})
		return
	}

	c.JSON(http.StatusOK, order)
}
func (h *OrderHandler) ListOrders(c *gin.Context) {
	minAmountStr := c.Query("min_amount")
	maxAmountStr := c.Query("max_amount")

	minAmount, err := strconv.ParseInt(minAmountStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "min_amount is required and must be a valid integer"})
		return
	}

	maxAmount, err := strconv.ParseInt(maxAmountStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "max_amount is required and must be a valid integer"})
		return
	}

	if minAmount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "min_amount must be greater than 0"})
		return
	}

	if maxAmount > 100000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "max_amount must not exceed 100000"})
		return
	}

	if minAmount > maxAmount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "min_amount cannot be greater than max_amount"})
		return
	}

	orders, err := h.useCase.ListOrdersByAmountRange(minAmount, maxAmount)
	if err != nil {
		log.Printf("error listing orders: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	err := h.useCase.CancelOrder(id)
	if err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		if err.Error() == "cannot cancel a paid order" || err.Error() == "only pending orders can be cancelled" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("error cancelling order: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order cancelled successfully"})
}
