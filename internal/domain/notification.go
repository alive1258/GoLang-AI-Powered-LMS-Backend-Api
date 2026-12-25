package domain

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Type      string    `gorm:"index" json:"type"` // enrollment|assignment|quiz|live_class|announcement
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	DataJSON  string    `gorm:"type:jsonb" json:"data"`
	Read      bool      `gorm:"default:false" json:"read"`
	CreatedAt time.Time `json:"created_at"`
}