// internal/ws/ai_stream.go
package ws

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/ai/rag"
)

type AIStreamer struct {
	hub   *Hub
	tutor *rag.Tutor
}

func NewAIStreamer(h *Hub, t *rag.Tutor) *AIStreamer {
	return &AIStreamer{hub: h, tutor: t}
}

func (s *AIStreamer) StreamTutorAnswer(ctx context.Context, userID uuid.UUID, courseID uuid.UUID, question string) error {
	// For streaming token-by-token, extend provider.Chat with Stream=true.
	// Here we compute the answer then push as chunks over the user's room.
	ans, err := s.tutor.Ask(ctx, courseID, nil, question)
	if err != nil {
		return err
	}
	room := "user:" + userID.String()
	// naive chunking (in production use provider streaming)
	for i := 0; i < len(ans.Answer); i += 24 {
		end := i + 24
		if end > len(ans.Answer) {
			end = len(ans.Answer)
		}
		_ = s.hub.Publish(ctx, Message{
			Channel: room,
			Type:    "ai_stream",
			Payload: map[string]any{"chunk": ans.Answer[i:end], "done": end == len(ans.Answer)},
		})
	}
	return nil
}