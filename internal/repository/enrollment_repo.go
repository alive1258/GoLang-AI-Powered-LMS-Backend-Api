package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"gorm.io/gorm"
)

type EnrollmentRepository struct {
	db *gorm.DB
}

func NewEnrollmentRepository(db *gorm.DB) *EnrollmentRepository {
	return &EnrollmentRepository{db: db}
}

func (r *EnrollmentRepository) Create(ctx context.Context, e *domain.Enrollment) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *EnrollmentRepository) FindByUserAndCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.Enrollment, error) {
	var e domain.Enrollment
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &e, err
}

func (r *EnrollmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Enrollment, error) {
	var e domain.Enrollment
	if err := r.db.WithContext(ctx).First(&e, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *EnrollmentRepository) ListByUser(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.Enrollment, int64, error) {
	var items []domain.Enrollment
	var total int64
	q := r.db.WithContext(ctx).Model(&domain.Enrollment{}).Where("user_id = ?", userID)
	q.Count(&total)
	err := q.Offset(offset).Limit(limit).Order("created_at DESC").Find(&items).Error
	return items, total, err
}

func (r *EnrollmentRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EnrollmentStatus) error {
	return r.db.WithContext(ctx).Model(&domain.Enrollment{}).
		Where("id = ?", id).Update("status", status).Error
}

func (r *EnrollmentRepository) MarkLessonComplete(ctx context.Context, userID, lessonID, courseID uuid.UUID) error {
	var lp domain.LessonProgress
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND lesson_id = ?", userID, lessonID).
		First(&lp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(&domain.LessonProgress{
			UserID:   userID,
			LessonID: lessonID,
			CourseID: courseID,
			Completed: true,
		}).Error
	}
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&lp).Update("completed", true).Error
}

func (r *EnrollmentRepository) CountCompletedLessons(ctx context.Context, userID, courseID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.LessonProgress{}).
		Where("user_id = ? AND course_id = ? AND completed = true", userID, courseID).
		Count(&n).Error
	return n, err
}