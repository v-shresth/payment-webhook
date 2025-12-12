package service

import (
	"webhook-service/handlers/validators"
	"webhook-service/models"
)

type PaymentService interface {
	ProcessWebhook(payload validators.WebhookPayload) error
	GetPaymentHistory(paymentID string) ([]models.PaymentEvent, error)
}
