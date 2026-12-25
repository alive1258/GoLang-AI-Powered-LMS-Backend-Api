package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/repository"
	"github.com/yourorg/ai-lms/internal/service"
)

func TestQuizFlow(t *testing.T) {
	ctx := context.Background()
	_ = testDB.AutoMigrate(
		&domain.Quiz{}, &domain.QuizQuestion{}, &domain.QuizAttempt{}, &domain.QuizAnswer{},
	)
	repo := repository.NewAssessmentRepository(testDB)
	svc := service.NewAssessmentService(repo)

	quiz, err := svc.CreateQuiz(ctx, uuid.New(), "Go Quiz", 30, 60)
	require.NoError(t, err)

	q1, err := svc.AddQuestion(ctx, quiz.ID, "mcq", "2+2=?", []string{"3", "4", "5"}, "4", 2)
	require.NoError(t, err)

	attempt, err := svc.StartQuiz(ctx, quiz.ID, uuid.New())
	require.NoError(t, err)

	score, err := svc.SubmitQuiz(ctx, attempt.ID, []service.AnswerInput{
		{QuestionID: q1.ID, Answer: "4"},
	})
	require.NoError(t, err)
	require.Equal(t, 2.0, score)
}