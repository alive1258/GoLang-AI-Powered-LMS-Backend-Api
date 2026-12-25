package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/domain"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, t *domain.PaymentTransaction) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *PaymentRepository) FindByIdempotencyKey(ctx context.Context, key string) (*domain.PaymentTransaction, error) {
	var t domain.PaymentTransaction
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}

func (r *PaymentRepository) FindByProviderRef(ctx context.Context, ref string) (*domain.PaymentTransaction, error) {
	var t domain.PaymentTransaction
	if err := r.db.WithContext(ctx).Where("provider_ref = ?", ref).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *PaymentRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&domain.PaymentTransaction{}).
		Where("id = ?", id).Update("status", status).Error
}

func (r *PaymentRepository) ListByUser(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.PaymentTransaction, int64, error) {
	var items []domain.PaymentTransaction
	var total int64
	q := r.db.WithContext(ctx).Model(&domain.PaymentTransaction{}).Where("user_id = ?", userID)
	q.Count(&total)
	err := q.Offset(offset).Limit(limit).Order("created_at DESC").Find(&items).Error
	return items, total, err
}