package provider

import "context"

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string
	Messages    []ChatMessage
	Temperature float64
	MaxTokens   int
	Stream      bool
}

type ChatResponse struct {
	Content      string
	TokensIn     int
	TokensOut    int
	Model        string
}

type EmbeddingResponse struct {
	Vector []float32
}

type Provider interface {
	Name() string
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	Embed(ctx context.Context, text string) (*EmbeddingResponse, error)
}