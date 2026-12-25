package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/repository"
	"gorm.io/gorm"
)

type PaymentService struct {
	repo         *repository.PaymentRepository
	enrollRepo   *repository.EnrollmentRepository
	db           *gorm.DB
}

func NewPaymentService(repo *repository.PaymentRepository, enrollRepo *repository.EnrollmentRepository, db *gorm.DB) *PaymentService {
	return &PaymentService{repo: repo, enrollRepo: enrollRepo, db: db}
}

type CreateCheckoutInput struct {
	CourseID       uuid.UUID `json:"course_id" binding:"required"`
	Provider       string    `json:"provider" binding:"required"`
	Amount         float64   `json:"amount" binding:"required"`
	Currency       string    `json:"currency"`
	IdempotencyKey string    `json:"idempotency_key" binding:"required"`
}

func (s *PaymentService) CreateCheckout(ctx context.Context, userID uuid.UUID, in CreateCheckoutInput) (*domain.PaymentTransaction, error) {
	// Idempotency
	if existing, _ := s.repo.FindByIdempotencyKey(ctx, in.IdempotencyKey); existing != nil {
		return existing, nil
	}

	currency := in.Currency
	if currency == "" {
		currency = "USD"
	}
	t := &domain.PaymentTransaction{
		UserID:         userID,
		CourseID:       &in.CourseID,
		Provider:       in.Provider,
		ProviderRef:    uuid.NewString(),
		Amount:         in.Amount,
		Currency:       currency,
		Status:         "pending",
		IdempotencyKey: in.IdempotencyKey,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	// In real impl: call Stripe SDK here and set ProviderRef to session ID.
	return t, nil
}

// HandleWebhook marks payment paid and activates enrollment (transactional).
func (s *PaymentService) HandleWebhook(ctx context.Context, providerRef string) error {
	t, err := s.repo.FindByProviderRef(ctx, providerRef)
	if err != nil {
		return errors.New("transaction not found")
	}
	if t.Status == "paid" {
		return nil // idempotent
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.PaymentTransaction{}).Where("id = ?", t.ID).Update("status", "paid").Error; err != nil {
			return err
		}
		if t.CourseID == nil {
			return nil
		}
		// Activate pending enrollment
		var e domain.Enrollment
		err := tx.Where("user_id = ? AND course_id = ?", t.UserID, *t.CourseID).First(&e).Error
		if err == nil {
			return tx.Model(&e).Update("status", domain.EnrollActive).Error
		}
		// create enrollment if missing
		return tx.Create(&domain.Enrollment{
			UserID:   t.UserID,
			CourseID: *t.CourseID,
			Status:   domain.EnrollActive,
		}).Error
	})
}