package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"gorm.io/gorm"
)

type CourseService struct {
	db *gorm.DB
}

func NewCourseService(db *gorm.DB) *CourseService { return &CourseService{db: db} }

type CreateCourseInput struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Difficulty  string  `json:"difficulty"`
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func (s *CourseService) Create(ctx context.Context, instructorID uuid.UUID, in CreateCourseInput) (*domain.Course, error) {
	c := &domain.Course{
		InstructorID: instructorID,
		Title:        in.Title,
		Slug:         slugify(in.Title) + "-" + uuid.NewString()[:6],
		Description:  in.Description,
		Price:        in.Price,
		Difficulty:   in.Difficulty,
		Status:       domain.CourseDraft,
	}
	if err := s.db.WithContext(ctx).Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CourseService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	var c domain.Course
	if err := s.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *CourseService) ListPublished(ctx context.Context, p pagination.Params) ([]domain.Course, int64, error) {
	var courses []domain.Course
	var total int64

	q := s.db.WithContext(ctx).Model(&domain.Course{}).Where("status = ?", domain.CoursePublished)
	q.Count(&total)
	if err := q.Offset(p.Offset).Limit(p.PageSize).Order("created_at DESC").Find(&courses).Error; err != nil {
		return nil, 0, err
	}
	return courses, total, nil
}

func (s *CourseService) Update(ctx context.Context, id uuid.UUID, actorID uuid.UUID, actorRole string, updates map[string]interface{}) (*domain.Course, error) {
	var c domain.Course
	if err := s.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	if actorRole != "admin" && c.InstructorID != actorID {
		return nil, errors.New("forbidden")
	}
	if err := s.db.WithContext(ctx).Model(&c).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *CourseService) SubmitForReview(ctx context.Context, id, actorID uuid.UUID) error {
	var c domain.Course
	if err := s.db.WithContext(ctx).First(&c, "id = ? AND instructor_id = ?", id, actorID).Error; err != nil {
		return err
	}
	if c.Status != domain.CourseDraft {
		return errors.New("only draft courses can be submitted")
	}
	return s.db.WithContext(ctx).Model(&c).Update("status", domain.CourseUnderReview).Error
}

func (s *CourseService) Publish(ctx context.Context, id uuid.UUID, approverRole string) error {
	if approverRole != "admin" && approverRole != "super_admin" {
		return errors.New("forbidden")
	}
	return s.db.WithContext(ctx).Model(&domain.Course{}).
		Where("id = ? AND status = ?", id, domain.CourseUnderReview).
		Update("status", domain.CoursePublished).Error
}