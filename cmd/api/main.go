package main

import (
	"log"

	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/ai/rag"
	"github.com/yourorg/ai-lms/internal/config"
	"github.com/yourorg/ai-lms/internal/database"
	"github.com/yourorg/ai-lms/internal/domain"
	"github.com/yourorg/ai-lms/internal/handler"
	"github.com/yourorg/ai-lms/internal/server"
	"github.com/yourorg/ai-lms/internal/service"
)

func main() {
	cfg := config.Load()

	db := database.NewPostgres(cfg)
	_ = database.NewRedis(cfg)

	// Auto-migrate (for dev; use SQL migrations in production)
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.RefreshToken{},
		&domain.Course{},
		&domain.CourseSection{},
		&domain.CourseLesson{},
		&domain.Enrollment{},
		&domain.AIDocument{},
		&domain.AIDocumentChunk{},
		&domain.AIConversation{},
		&domain.AIMessage{},
		&domain.AIUsageLog{},
	); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// AI provider
	var aiProv provider.Provider
	switch cfg.AIProvider {
	case "openai":
		aiProv = provider.NewOpenAI(cfg.OpenAIKey, cfg.OpenAIModel, cfg.EmbeddingModel)
	default:
		aiProv = provider.NewOpenAI(cfg.OpenAIKey, cfg.OpenAIModel, cfg.EmbeddingModel)
	}

	// Services
	authSvc := service.NewAuthService(db, cfg)
	courseSvc := service.NewCourseService(db)

	// RAG
	retriever := rag.NewRetriever(db, aiProv)
	tutor := rag.NewTutor(retriever, aiProv)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	courseH := handler.NewCourseHandler(courseSvc)
	aiH := handler.NewAIHandler(tutor)

	// Server
	srv := server.New(cfg, authH, courseH, aiH)

	log.Printf("API listening on :%s", cfg.Port)
	if err := srv.Engine().Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}