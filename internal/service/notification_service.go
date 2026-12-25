package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"github.com/yourorg/ai-lms/internal/repository"
)

type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) Notify(ctx context.Context, userID uuid.UUID, ntype, title, body, data string) error {
	return s.repo.Create(ctx, &domain.Notification{
		UserID:   userID,
		Type:     ntype,
		Title:    title,
		Body:     body,
		DataJSON: data,
	})
}

func (s *NotificationService) List(ctx context.Context, userID uuid.UUID, p pagination.Params) ([]domain.Notification, int64, error) {
	return s.repo.ListByUser(ctx, userID, p.Offset, p.PageSize)
}

func (s *NotificationService) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.MarkRead(ctx, id, userID)
}