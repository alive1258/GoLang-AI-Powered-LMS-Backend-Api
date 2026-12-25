package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"gorm.io/gorm"
)

type AssessmentRepository struct {
	db *gorm.DB
}

func NewAssessmentRepository(db *gorm.DB) *AssessmentRepository {
	return &AssessmentRepository{db: db}
}

// Assignments
func (r *AssessmentRepository) CreateAssignment(ctx context.Context, a *domain.Assignment) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *AssessmentRepository) FindAssignment(ctx context.Context, id uuid.UUID) (*domain.Assignment, error) {
	var a domain.Assignment
	if err := r.db.WithContext(ctx).First(&a, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AssessmentRepository) ListAssignmentsByCourse(ctx context.Context, courseID uuid.UUID) ([]domain.Assignment, error) {
	var items []domain.Assignment
	err := r.db.WithContext(ctx).Where("course_id = ?", courseID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *AssessmentRepository) SubmitAssignment(ctx context.Context, s *domain.AssignmentSubmission) error {
	// upsert: one submission per user per assignment (latest wins)
	var existing domain.AssignmentSubmission
	err := r.db.WithContext(ctx).
		Where("assignment_id = ? AND user_id = ?", s.AssignmentID, s.UserID).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(s).Error
	}
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
		"content":     s.Content,
		"file_url":    s.FileURL,
		"status":      "submitted",
		"submitted_at": time.Now(),
	}).Error
}

func (r *AssessmentRepository) GradeSubmission(ctx context.Context, id uuid.UUID, score float64, feedback string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&domain.AssignmentSubmission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"score":     score,
			"feedback":  feedback,
			"status":    "graded",
			"graded_at": now,
		}).Error
}

// Quizzes
func (r *AssessmentRepository) CreateQuiz(ctx context.Context, q *domain.Quiz) error {
	return r.db.WithContext(ctx).Create(q).Error
}

func (r *AssessmentRepository) FindQuiz(ctx context.Context, id uuid.UUID) (*domain.Quiz, error) {
	var q domain.Quiz
	if err := r.db.WithContext(ctx).First(&q, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &q, nil
}

func (r *AssessmentRepository) AddQuestion(ctx context.Context, q *domain.QuizQuestion) error {
	return r.db.WithContext(ctx).Create(q).Error
}

func (r *AssessmentRepository) ListQuestions(ctx context.Context, quizID uuid.UUID) ([]domain.QuizQuestion, error) {
	var items []domain.QuizQuestion
	err := r.db.WithContext(ctx).Where("quiz_id = ?", quizID).Find(&items).Error
	return items, err
}

func (r *AssessmentRepository) StartAttempt(ctx context.Context, a *domain.QuizAttempt) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *AssessmentRepository) FindAttempt(ctx context.Context, id uuid.UUID) (*domain.QuizAttempt, error) {
	var a domain.QuizAttempt
	if err := r.db.WithContext(ctx).First(&a, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AssessmentRepository) SaveAnswer(ctx context.Context, ans *domain.QuizAnswer) error {
	return r.db.WithContext(ctx).Create(ans).Error
}

func (r *AssessmentRepository) SubmitAttempt(ctx context.Context, attemptID uuid.UUID, score float64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&domain.QuizAttempt{}).
		Where("id = ?", attemptID).
		Updates(map[string]interface{}{
			"status":       "graded",
			"score":        score,
			"submitted_at": now,
		}).Error
}