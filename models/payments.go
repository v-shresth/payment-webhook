package models

import (
	"time"
)

// --- Database Model (GORM) ---
// We store the flattened data as required [cite: 41]
type PaymentEvent struct {
	EventID     string    `gorm:"primaryKey;column:event_id" json:"event_id"` // Ensures idempotency [cite: 44]
	PaymentID   string    `gorm:"index;column:payment_id" json:"payment_id"`
	EventType   string    `gorm:"column:event_type" json:"event_type"`
	Status      string    `gorm:"column:status" json:"status"`
	Amount      float64   `gorm:"column:amount" json:"amount"`
	Currency    string    `gorm:"column:currency" json:"currency"`
	ReceivedAt  time.Time `gorm:"column:received_at;autoCreateTime" json:"received_at"`
	FullPayload string    `gorm:"type:text;column:full_payload" json:"-"` // Stores raw JSON
}
