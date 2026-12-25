package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"github.com/yourorg/ai-lms/internal/repository"
	"gorm.io/gorm"
)

type EnrollmentService struct {
	repo       *repository.EnrollmentRepository
	courseRepo *gorm.DB
}

func NewEnrollmentService(repo *repository.EnrollmentRepository, db *gorm.DB) *EnrollmentService {
	return &EnrollmentService{repo: repo, courseRepo: db}
}

func (s *EnrollmentService) Enroll(ctx context.Context, userID, courseID uuid.UUID) (*domain.Enrollment, error) {
	// Check course exists & is published
	var course domain.Course
	if err := s.courseRepo.WithContext(ctx).First(&course, "id = ?", courseID).Error; err != nil {
		return nil, errors.New("course not found")
	}
	if course.Status != domain.CoursePublished {
		return nil, errors.New("course is not published")
	}

	existing, err := s.repo.FindByUserAndCourse(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.Status == domain.EnrollActive {
		return existing, nil
	}

	status := domain.EnrollActive
	if course.Price > 0 {
		status = domain.EnrollPending // paid — activate after payment
	}

	e := &domain.Enrollment{
		UserID:   userID,
		CourseID: courseID,
		Status:   status,
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *EnrollmentService) Cancel(ctx context.Context, enrollmentID, userID uuid.UUID) error {
	e, err := s.repo.FindByID(ctx, enrollmentID)
	if err != nil {
		return err
	}
	if e.UserID != userID {
		return errors.New("forbidden")
	}
	return s.repo.UpdateStatus(ctx, enrollmentID, domain.EnrollCancelled)
}

func (s *EnrollmentService) ListByUser(ctx context.Context, userID uuid.UUID, p pagination.Params) ([]domain.Enrollment, int64, error) {
	return s.repo.ListByUser(ctx, userID, p.Offset, p.PageSize)
}

func (s *EnrollmentService) MarkLessonComplete(ctx context.Context, userID, lessonID uuid.UUID) error {
	// verify enrollment & lesson ownership
	var lesson domain.CourseLesson
	if err := s.courseRepo.WithContext(ctx).First(&lesson, "id = ?", lessonID).Error; err != nil {
		return errors.New("lesson not found")
	}
	e, err := s.repo.FindByUserAndCourse(ctx, userID, lesson.CourseID)
	if err != nil || e == nil || (e.Status != domain.EnrollActive && e.Status != domain.EnrollCompleted) {
		return errors.New("not enrolled in this course")
	}
	return s.repo.MarkLessonComplete(ctx, userID, lessonID, lesson.CourseID)
}