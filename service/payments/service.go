package payments

import (
	"encoding/json"
	"webhook-service/handlers/validators"
	"webhook-service/models"
	"webhook-service/service"
)

type paymentService struct {
	repo PaymentRepository
}

func NewPaymentService(repo PaymentRepository) service.PaymentService {
	return &paymentService{repo: repo}
}

func (s *paymentService) ProcessWebhook(payload validators.WebhookPayload) error {
	// Convert Payload struct back to JSON string for storage
	fullPayloadBytes, _ := json.Marshal(payload)

	// Map Incoming JSON to DB Model
	event := models.PaymentEvent{
		EventID:     payload.ID,
		PaymentID:   payload.Payload.Payment.Entity.ID,
		EventType:   payload.Event,
		Status:      payload.Payload.Payment.Entity.Status,
		Amount:      payload.Payload.Payment.Entity.Amount,
		Currency:    payload.Payload.Payment.Entity.Currency,
		FullPayload: string(fullPayloadBytes),
	}

	return s.repo.createEvent(&event)
}

func (s *paymentService) GetPaymentHistory(paymentID string) ([]models.PaymentEvent, error) {
	return s.repo.getEventsByPaymentID(paymentID)
}
