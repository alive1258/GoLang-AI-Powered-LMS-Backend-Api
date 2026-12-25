package domain

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentStatus string

const (
	EnrollPending   EnrollmentStatus = "pending"
	EnrollActive    EnrollmentStatus = "active"
	EnrollCompleted EnrollmentStatus = "completed"
	EnrollExpired   EnrollmentStatus = "expired"
	EnrollCancelled EnrollmentStatus = "cancelled"
	EnrollSuspended EnrollmentStatus = "suspended"
)

type Enrollment struct {
	ID        uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID        `gorm:"type:uuid;index;not null" json:"user_id"`
	CourseID  uuid.UUID        `gorm:"type:uuid;index;not null" json:"course_id"`
	Status    EnrollmentStatus `gorm:"index;default:pending" json:"status"`
	ExpiresAt *time.Time       `json:"expires_at,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type LessonProgress struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	LessonID    uuid.UUID `gorm:"type:uuid;index;not null" json:"lesson_id"`
	CourseID    uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Completed   bool      `gorm:"default:false" json:"completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}