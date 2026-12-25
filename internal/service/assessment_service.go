package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/repository"
)

type AssessmentService struct {
	repo *repository.AssessmentRepository
}

func NewAssessmentService(repo *repository.AssessmentRepository) *AssessmentService {
	return &AssessmentService{repo: repo}
}

func (s *AssessmentService) CreateAssignment(ctx context.Context, courseID uuid.UUID, title, instructions string, dueAt *time.Time) (*domain.Assignment, error) {
	a := &domain.Assignment{
		CourseID:     courseID,
		Title:        title,
		Instructions: instructions,
		DueAt:        dueAt,
		Status:       "published",
	}
	if err := s.repo.CreateAssignment(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *AssessmentService) SubmitAssignment(ctx context.Context, assignmentID, userID uuid.UUID, content, fileURL string) error {
	if _, err := s.repo.FindAssignment(ctx, assignmentID); err != nil {
		return errors.New("assignment not found")
	}
	return s.repo.SubmitAssignment(ctx, &domain.AssignmentSubmission{
		AssignmentID: assignmentID,
		UserID:       userID,
		Content:      content,
		FileURL:      fileURL,
		Status:       "submitted",
	})
}

func (s *AssessmentService) CreateQuiz(ctx context.Context, courseID uuid.UUID, title string, timeLimit int, passScore float64) (*domain.Quiz, error) {
	q := &domain.Quiz{
		CourseID:     courseID,
		Title:        title,
		TimeLimitMin: timeLimit,
		PassScore:    passScore,
		Status:       "published",
	}
	if err := s.repo.CreateQuiz(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *AssessmentService) AddQuestion(ctx context.Context, quizID uuid.UUID, qtype, prompt string, options []string, answer string, points float64) (*domain.QuizQuestion, error) {
	optsJSON, _ := json.Marshal(options)
	q := &domain.QuizQuestion{
		QuizID:  quizID,
		Type:    qtype,
		Prompt:  prompt,
		Options: string(optsJSON),
		Answer:  answer,
		Points:  points,
	}
	if err := s.repo.AddQuestion(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *AssessmentService) StartQuiz(ctx context.Context, quizID, userID uuid.UUID) (*domain.QuizAttempt, error) {
	if _, err := s.repo.FindQuiz(ctx, quizID); err != nil {
		return nil, errors.New("quiz not found")
	}
	attempt := &domain.QuizAttempt{
		QuizID:    quizID,
		UserID:    userID,
		Status:    "in_progress",
		StartedAt: time.Now(),
	}
	if err := s.repo.StartAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

type AnswerInput struct {
	QuestionID uuid.UUID `json:"question_id" binding:"required"`
	Answer     string    `json:"answer"`
}

func (s *AssessmentService) SubmitQuiz(ctx context.Context, attemptID uuid.UUID, answers []AnswerInput) (float64, error) {
	attempt, err := s.repo.FindAttempt(ctx, attemptID)
	if err != nil {
		return 0, errors.New("attempt not found")
	}
	questions, err := s.repo.ListQuestions(ctx, attempt.QuizID)
	if err != nil {
		return 0, err
	}
	qmap := map[uuid.UUID]domain.QuizQuestion{}
	for _, q := range questions {
		qmap[q.ID] = q
	}

	var total float64
	for _, a := range answers {
		q, ok := qmap[a.QuestionID]
		if !ok {
			continue
		}
		correct := strings.EqualFold(strings.TrimSpace(a.Answer), strings.TrimSpace(q.Answer))
		points := 0.0
		if correct {
			points = q.Points
		}
		_ = s.repo.SaveAnswer(ctx, &domain.QuizAnswer{
			AttemptID:  attemptID,
			QuestionID: a.QuestionID,
			Answer:     a.Answer,
			IsCorrect:  &correct,
			Points:     points,
		})
		total += points
	}

	if err := s.repo.SubmitAttempt(ctx, attemptID, total); err != nil {
		return 0, err
	}
	return total, nil
}