package rag

import (
	"context"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/domain"
	"gorm.io/gorm"
)

type Ingestor struct {
	db       *gorm.DB
	embedder provider.Provider
}

func NewIngestor(db *gorm.DB, embedder provider.Provider) *Ingestor {
	return &Ingestor{db: db, embedder: embedder}
}

func (i *Ingestor) Ingest(ctx context.Context, docID uuid.UUID, courseID uuid.UUID, text string) error {
	chunks := ChunkText(text, 300, 50)

	return i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, c := range chunks {
			emb, err := i.embedder.Embed(ctx, c.Content)
			if err != nil {
				return err
			}
			chunk := &domain.AIDocumentChunk{
				DocumentID: docID,
				CourseID:   courseID,
				ChunkIndex: c.Index,
				Content:    c.Content,
				PageNumber: c.Page,
				Embedding:  pgvector.NewVector(emb.Vector),
			}
			if err := tx.Create(chunk).Error; err != nil {
				return err
			}
		}
		return tx.Model(&domain.AIDocument{}).Where("id = ?", docID).Update("status", "ready").Error
	})
}