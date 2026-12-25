package domain

import (
	"time"

	"github.com/google/uuid"
)

type Assignment struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CourseID    uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Title       string    `json:"title"`
	Instructions string   `json:"instructions"`
	DueAt       *time.Time `json:"due_at,omitempty"`
	MaxScore    float64   `gorm:"default:100" json:"max_score"`
	Status      string    `gorm:"default:draft" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type AssignmentSubmission struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	AssignmentID uuid.UUID `gorm:"type:uuid;index;not null" json:"assignment_id"`
	UserID       uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Content      string    `json:"content"`
	FileURL      string    `json:"file_url"`
	Status       string    `gorm:"default:submitted" json:"status"` // submitted|under_review|graded|returned
	Score        *float64  `json:"score,omitempty"`
	Feedback     string    `json:"feedback"`
	SubmittedAt  time.Time `gorm:"autoCreateTime" json:"submitted_at"`
	GradedAt     *time.Time `json:"graded_at,omitempty"`
}

type Quiz struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CourseID     uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Title        string    `json:"title"`
	TimeLimitMin int       `gorm:"default:30" json:"time_limit_min"`
	PassScore    float64   `gorm:"default:60" json:"pass_score"`
	MaxAttempts  int       `gorm:"default:3" json:"max_attempts"`
	Status       string    `gorm:"default:draft" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type QuizQuestion struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	QuizID  uuid.UUID `gorm:"type:uuid;index;not null" json:"quiz_id"`
	Type    string    `gorm:"default:mcq" json:"type"` // mcq|true_false|short_answer
	Prompt  string    `json:"prompt"`
	Options string    `gorm:"type:jsonb" json:"options"` // JSON array for MCQ
	Answer  string    `json:"answer"`
	Points  float64   `gorm:"default:1" json:"points"`
}

type QuizAttempt struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	QuizID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"quiz_id"`
	UserID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	Status     string     `gorm:"default:in_progress" json:"status"` // in_progress|submitted|graded
	Score      *float64   `json:"score,omitempty"`
	StartedAt  time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}

type QuizAnswer struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	AttemptID uuid.UUID `gorm:"type:uuid;index;not null" json:"attempt_id"`
	QuestionID uuid.UUID `gorm:"type:uuid;index;not null" json:"question_id"`
	Answer    string    `json:"answer"`
	IsCorrect *bool     `json:"is_correct,omitempty"`
	Points    float64   `gorm:"default:0" json:"points"`
}