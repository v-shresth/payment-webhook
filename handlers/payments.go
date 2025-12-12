package handlers

import (
	_ "crypto/hmac"
	_ "crypto/sha256"
	_ "encoding/hex"
	"errors"
	"net/http"
	"webhook-service/config"
	"webhook-service/handlers/validators"
	"webhook-service/service"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	service service.PaymentService
	cfg     *config.Config
}

func NewPaymentHandler(service service.PaymentService, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{service: service, cfg: cfg}
}

// POST /webhook/payments
func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	var req validators.HandleWebhookRequest

	// Check if the request data is valid (headers + json body)
	if err := req.Validate(c, h.cfg.SecretKey); err != nil {
		// Check for specific signature errors (return 403 Forbidden)
		if errors.Is(err, validators.ErrMissingSignature) || errors.Is(err, validators.ErrInvalidSignature) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}

		// Return 400 if the JSON is messed up
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Try to process and save the webhook data
	err := h.service.ProcessWebhook(req.Payload)
	if err != nil {
		// If we get an error here, it's likely a duplicate event.
		// We return 200 OK anyway so the provider stops retrying.
		c.JSON(http.StatusOK, gin.H{"status": "processed", "note": "idempotent"})
		return
	}

	// Everything went fine
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// GET /payments/:payment_id/events
func (h *PaymentHandler) GetEvents(c *gin.Context) {
	paymentID := c.Param("payment_id")
	events, err := h.service.GetPaymentHistory(paymentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}
	c.JSON(http.StatusOK, events)
}
