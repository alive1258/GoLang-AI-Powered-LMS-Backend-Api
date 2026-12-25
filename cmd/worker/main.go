package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/ai/rag"
	"github.com/yourorg/ai-lms/internal/config"
	"github.com/yourorg/ai-lms/internal/database"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/queue"
)

type DocumentUploadedEvent struct {
	DocumentID uuid.UUID `json:"document_id"`
	CourseID   uuid.UUID `json:"course_id"`
	Text       string    `json:"text"` // pre-extracted by API or fetched from storage
}

func main() {
	cfg := config.Load()
	db := database.NewPostgres(cfg)

	rmq, err := queue.NewRabbitMQ(cfg.RabbitURL)
	queue.MustLog(err, "rabbitmq")
	defer rmq.Close()

	aiProv := provider.NewOpenAI(cfg.OpenAIKey, cfg.OpenAIModel, cfg.EmbeddingModel)
	ingestor := rag.NewIngestor(db, aiProv)

	msgs, err := rmq.Consume("ai.document.ingest", "document.uploaded")
	queue.MustLog(err, "consume")

	log.Println("worker: listening on document.uploaded")
	for d := range msgs {
		var ev DocumentUploadedEvent
		if err := json.Unmarshal(d.Body, &ev); err != nil {
			log.Printf("bad event: %v", err)
			_ = d.Nack(false, false)
			continue
		}

		// Mark processing
		_ = db.Model(&domain.AIDocument{}).Where("id = ?", ev.DocumentID).
			Update("status", "processing").Error

		ctx := context.Background()
		if err := ingestor.Ingest(ctx, ev.DocumentID, ev.CourseID, ev.Text); err != nil {
			log.Printf("ingest failed doc=%s: %v", ev.DocumentID, err)
			_ = db.Model(&domain.AIDocument{}).Where("id = ?", ev.DocumentID).
				Update("status", "failed").Error
			_ = d.Nack(false, false) // to DLQ
			continue
		}
		log.Printf("ingested doc=%s chunks ok", ev.DocumentID)
		_ = d.Ack(false)
	}
}