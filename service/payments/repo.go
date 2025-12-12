package payments

import (
	"webhook-service/models"

	"gorm.io/gorm"
)

type PaymentRepository interface {
	createEvent(event *models.PaymentEvent) error
	getEventsByPaymentID(paymentID string) ([]models.PaymentEvent, error)
}

type paymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) createEvent(event *models.PaymentEvent) error {
	// GORM's Create will fail if PrimaryKey (EventID) already exists, handling idempotency
	return r.db.Create(event).Error
}

func (r *paymentRepo) getEventsByPaymentID(paymentID string) ([]models.PaymentEvent, error) {
	var events []models.PaymentEvent
	// Sort by received_at as requested
	err := r.db.Where("payment_id = ?", paymentID).Order("received_at asc").Find(&events).Error
	return events, err
}
