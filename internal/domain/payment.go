package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentTransaction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	CourseID       *uuid.UUID `gorm:"type:uuid;index" json:"course_id,omitempty"`
	Provider       string    `json:"provider"` // stripe|sslcommerz
	ProviderRef    string    `gorm:"index" json:"provider_ref"`
	Amount         float64   `json:"amount"`
	Currency       string    `gorm:"default:USD" json:"currency"`
	Status         string    `gorm:"index;default:pending" json:"status"` // pending|paid|failed|refunded
	IdempotencyKey string    `gorm:"uniqueIndex" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}