package main

import (
	"log"
	"net"

	aiv1 "github.com/yourorg/ai-lms/gen/ai/v1"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/ai/rag"
	"github.com/yourorg/ai-lms/internal/config"
	"github.com/yourorg/ai-lms/internal/database"
	grpcserver "github.com/yourorg/ai-lms/internal/grpc"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	db := database.NewPostgres(cfg)
	prov := provider.NewOpenAI(cfg.OpenAIKey, cfg.OpenAIModel, cfg.EmbeddingModel)
	retr := rag.NewRetriever(db, prov)

	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	s := grpc.NewServer()
	aiv1.RegisterAIServiceServer(s, grpcserver.NewAIServer(prov, retr))
	log.Println("gRPC AI service on :9090")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}