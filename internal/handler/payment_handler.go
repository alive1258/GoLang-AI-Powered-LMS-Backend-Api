package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/pkg/response"
	"github.com/yourorg/ai-lms/internal/service"
)

type PaymentHandler struct {
	svc *service.PaymentService
}

func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

func (h *PaymentHandler) Checkout(c *gin.Context) {
	uid := c.MustGet("user_id").(uuid.UUID)
	var in service.CreateCheckoutInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	t, err := h.svc.CreateCheckout(c.Request.Context(), uid, in)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "checkout_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, t)
}

// Webhook is public — verify signature in production.
func (h *PaymentHandler) Webhook(c *gin.Context) {
	var payload struct {
		ProviderRef string `json:"provider_ref" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if err := h.svc.HandleWebhook(c.Request.Context(), payload.ProviderRef); err != nil {
		response.Error(c, http.StatusBadRequest, "webhook_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"received": true})
}