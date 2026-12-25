package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/ai/provider"
)

type Tutor struct {
	retriever *Retriever
	provider  provider.Provider
}

func NewTutor(retriever *Retriever, p provider.Provider) *Tutor {
	return &Tutor{retriever: retriever, provider: p}
}

type TutorAnswer struct {
	Answer  string              `json:"answer"`
	Sources []RetrievedChunk    `json:"sources"`
	Grounded bool               `json:"grounded"`
}

func (t *Tutor) Ask(ctx context.Context, courseID uuid.UUID, history []provider.ChatMessage, question string) (*TutorAnswer, error) {
	chunks, err := t.retriever.Retrieve(ctx, courseID, question, 6)
	if err != nil {
		return nil, err
	}

	var ctxBuilder strings.Builder
	for i, ch := range chunks {
		ctxBuilder.WriteString(fmt.Sprintf("\n[Source %d | page %d]\n%s\n", i+1, ch.PageNumber, ch.Content))
	}

	system := `You are an AI tutor for an online course.
Answer using the provided COURSE CONTEXT when relevant.
If the answer is not in the context, say so and clearly label it as general knowledge.
Always cite source numbers like [Source 1] when using course content.
Be clear, step-by-step and concise.`

	userMsg := fmt.Sprintf("COURSE CONTEXT:\n%s\n\nSTUDENT QUESTION:\n%s", ctxBuilder.String(), question)

	messages := []provider.ChatMessage{{Role: "system", Content: system}}
	messages = append(messages, history...)
	messages = append(messages, provider.ChatMessage{Role: "user", Content: userMsg})

	resp, err := t.provider.Chat(ctx, provider.ChatRequest{
		Messages:    messages,
		Temperature: 0.2,
		MaxTokens:   800,
	})
	if err != nil {
		return nil, err
	}

	return &TutorAnswer{
		Answer:   resp.Content,
		Sources:  chunks,
		Grounded: len(chunks) > 0,
	}, nil
}