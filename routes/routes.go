package routes

import (
	"webhook-service/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, paymentHandler *handlers.PaymentHandler) {
	// Webhook endpoint
	r.POST("/webhook/payments", paymentHandler.HandleWebhook)

	// Query endpoint
	r.GET("/payments/:payment_id/events", paymentHandler.GetEvents)
}
