package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/repository"
	"github.com/yourorg/ai-lms/internal/service"
)

func TestEnrollmentFlow(t *testing.T) {
	ctx := context.Background()
	_ = testDB.AutoMigrate(
		&domain.User{}, &domain.Course{}, &domain.CourseSection{}, &domain.CourseLesson{},
		&domain.Enrollment{}, &domain.LessonProgress{},
	)

	// Seed instructor + published course
	instructor := &domain.User{Email: "i@x.com", PasswordHash: "x", Role: "instructor", IsActive: true}
	require.NoError(t, testDB.Create(instructor).Error)

	course := &domain.Course{
		InstructorID: instructor.ID,
		Title:        "Go Basics",
		Slug:         "go-basics-" + uuid.NewString()[:6],
		Status:       domain.CoursePublished,
		Price:        0,
	}
	require.NoError(t, testDB.Create(course).Error)

	// Student
	student := &domain.User{Email: "s@x.com", PasswordHash: "x", Role: "student", IsActive: true}
	require.NoError(t, testDB.Create(student).Error)

	repo := repository.NewEnrollmentRepository(testDB)
	svc := service.NewEnrollmentService(repo, testDB)

	// Enroll
	e, err := svc.Enroll(ctx, student.ID, course.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.EnrollActive, e.Status)

	// Idempotent enroll
	e2, err := svc.Enroll(ctx, student.ID, course.ID)
	require.NoError(t, err)
	assert.Equal(t, e.ID, e2.ID)

	// Lesson completion
	lesson := &domain.CourseLesson{
		CourseID:  course.ID,
		SectionID: uuid.New(),
		Title:     "L1",
	}
	require.NoError(t, testDB.Create(lesson).Error)
	require.NoError(t, svc.MarkLessonComplete(ctx, student.ID, lesson.ID))

	count, err := repo.CountCompletedLessons(ctx, student.ID, course.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}