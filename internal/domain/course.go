package domain

import (
	"time"

	"github.com/google/uuid"
)

type CourseStatus string

const (
	CourseDraft      CourseStatus = "draft"
	CourseUnderReview CourseStatus = "under_review"
	CourseApproved   CourseStatus = "approved"
	CoursePublished  CourseStatus = "published"
	CourseArchived   CourseStatus = "archived"
)

type Course struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InstructorID uuid.UUID    `gorm:"type:uuid;index;not null" json:"instructor_id"`
	OrganizationID *uuid.UUID `gorm:"type:uuid;index" json:"organization_id,omitempty"`
	Title        string       `gorm:"not null" json:"title"`
	Slug         string       `gorm:"uniqueIndex;not null" json:"slug"`
	Description  string       `json:"description"`
	Price        float64      `gorm:"default:0" json:"price"`
	Currency     string       `gorm:"default:USD" json:"currency"`
	Status       CourseStatus `gorm:"index;default:draft" json:"status"`
	Difficulty   string       `gorm:"default:beginner" json:"difficulty"`
	ThumbnailURL string       `json:"thumbnail_url"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type CourseSection struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CourseID uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Title    string    `gorm:"not null" json:"title"`
	Position int       `json:"position"`
}

type CourseLesson struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SectionID   uuid.UUID `gorm:"type:uuid;index;not null" json:"section_id"`
	CourseID    uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Title       string    `gorm:"not null" json:"title"`
	ContentType string    `gorm:"default:text" json:"content_type"` // text|video|pdf
	ContentURL  string    `json:"content_url"`
	Body        string    `json:"body"`
	Position    int       `json:"position"`
	IsPreview   bool      `gorm:"default:false" json:"is_preview"`
}

type Enrollment struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	CourseID  uuid.UUID `gorm:"type:uuid;index;not null" json:"course_id"`
	Status    string    `gorm:"index;default:active" json:"status"` // pending|active|completed|expired|cancelled
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}