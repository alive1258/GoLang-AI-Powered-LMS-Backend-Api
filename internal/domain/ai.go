package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type AIDocument struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CourseID       uuid.UUID `gorm:"type:uuid;index;not null"`
	OrganizationID *uuid.UUID `gorm:"type:uuid;index"`
	LessonID       *uuid.UUID `gorm:"type:uuid;index"`
	Title          string
	SourceURL      string
	Status         string `gorm:"default:pending"` // pending|processing|ready|failed
	Version        int    `gorm:"default:1"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type AIDocumentChunk struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DocumentID uuid.UUID `gorm:"type:uuid;index;not null"`
	CourseID   uuid.UUID `gorm:"type:uuid;index;not null"`
	ChunkIndex int
	Content    string
	PageNumber int
	Embedding  pgvector.Vector `gorm:"type:vector(1536)"`
	CreatedAt  time.Time
}

type AIConversation struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;index;not null"`
	CourseID  *uuid.UUID `gorm:"type:uuid;index"`
	Title     string
	CreatedAt time.Time
}

type AIMessage struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConversationID uuid.UUID `gorm:"type:uuid;index;not null"`
	Role           string    // user|assistant|system
	Content        string
	SourcesJSON    string    `gorm:"type:jsonb"`
	TokensUsed     int
	CreatedAt      time.Time
}

type AIUsageLog struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;index"`
	Provider  string
	Model     string
	Operation string
	TokensIn  int
	TokensOut int
	CostUSD   float64
	LatencyMS int
	CreatedAt time.Time
}