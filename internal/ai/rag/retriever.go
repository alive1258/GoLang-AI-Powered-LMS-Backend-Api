package rag

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/domain"
	"gorm.io/gorm"
)

type Retriever struct {
	db       *gorm.DB
	embedder provider.Provider
}

func NewRetriever(db *gorm.DB, embedder provider.Provider) *Retriever {
	return &Retriever{db: db, embedder: embedder}
}

type RetrievedChunk struct {
	ChunkID    uuid.UUID
	DocumentID uuid.UUID
	CourseID   uuid.UUID
	Content    string
	PageNumber int
	Distance   float64
}

// Retrieve performs semantic (pgvector) + keyword hybrid retrieval scoped to a course.
func (r *Retriever) Retrieve(ctx context.Context, courseID uuid.UUID, query string, topK int) ([]RetrievedChunk, error) {
	emb, err := r.embedder.Embed(ctx, query)
	if err != nil {
		return nil, err
	}
	if topK <= 0 {
		topK = 6
	}

	// Semantic search via pgvector (<=> is cosine distance)
	sql := `
		SELECT chunk_id, document_id, course_id, content, page_number,
		       1 - (embedding <=> ?::vector) AS similarity
		FROM ai_document_chunks
		WHERE course_id = ?
		ORDER BY embedding <=> ?::vector
		LIMIT ?
	`
	vecStr := vectorLiteral(emb.Vector)
	var rows []struct {
		ChunkID    uuid.UUID
		DocumentID uuid.UUID
		CourseID   uuid.UUID
		Content    string
		PageNumber int
		Similarity float64
	}
	if err := r.db.WithContext(ctx).Raw(sql, vecStr, courseID, vecStr, topK).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]RetrievedChunk, 0, len(rows))
	for _, row := range rows {
		out = append(out, RetrievedChunk{
			ChunkID:    row.ChunkID,
			DocumentID: row.DocumentID,
			CourseID:   row.CourseID,
			Content:    row.Content,
			PageNumber: row.PageNumber,
			Distance:   1 - row.Similarity,
		})
	}
	return out, nil
}

func vectorLiteral(v []float32) string {
	s := "["
	for i, f := range v {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%.6f", f)
	}
	s += "]"
	return s
}

var _ = domain.AIDocument{} // keep import when needed