package grpcserver

import (
	"context"

	"github.com/google/uuid"
	aiv1 "github.com/yourorg/ai-lms/gen/ai/v1"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/ai/rag"
)

type AIServer struct {
	aiv1.UnimplementedAIServiceServer
	prov      provider.Provider
	retriever *rag.Retriever
}

func NewAIServer(p provider.Provider, r *rag.Retriever) *AIServer {
	return &AIServer{prov: p, retriever: r}
}

func (s *AIServer) Chat(ctx context.Context, req *aiv1.ChatRequest) (*aiv1.ChatResponse, error) {
	msgs := make([]provider.ChatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, provider.ChatMessage{Role: m.Role, Content: m.Content})
	}
	resp, err := s.prov.Chat(ctx, provider.ChatRequest{
		Model:       req.Model,
		Messages:    msgs,
		Temperature: float64(req.Temperature),
		MaxTokens:   int(req.MaxTokens),
	})
	if err != nil {
		return nil, err
	}
	return &aiv1.ChatResponse{
		Content:  resp.Content,
		TokensIn: int32(resp.TokensIn),
		TokensOut: int32(resp.TokensOut),
		Model:    resp.Model,
	}, nil
}

func (s *AIServer) Embed(ctx context.Context, req *aiv1.EmbedRequest) (*aiv1.EmbedResponse, error) {
	emb, err := s.prov.Embed(ctx, req.Text)
	if err != nil {
		return nil, err
	}
	return &aiv1.EmbedResponse{Vector: emb.Vector}, nil
}

func (s *AIServer) Retrieve(ctx context.Context, req *aiv1.RetrieveRequest) (*aiv1.RetrieveResponse, error) {
	cid, err := uuid.Parse(req.CourseId)
	if err != nil {
		return nil, err
	}
	chunks, err := s.retriever.Retrieve(ctx, cid, req.Query, int(req.TopK))
	if err != nil {
		return nil, err
	}
	out := make([]*aiv1.RetrievedChunk, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, &aiv1.RetrievedChunk{
			ChunkId:    c.ChunkID.String(),
			DocumentId: c.DocumentID.String(),
			Content:    c.Content,
			PageNumber: int32(c.PageNumber),
			Distance:   c.Distance,
		})
	}
	return &aiv1.RetrieveResponse{Chunks: out}, nil
}