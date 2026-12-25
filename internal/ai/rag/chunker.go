package rag

import "strings"

type Chunk struct {
	Index   int
	Content string
	Page    int
}

// Simple word-based chunker with overlap — swap for token-aware chunking in production.
func ChunkText(text string, chunkSize, overlap int) []Chunk {
	words := strings.Fields(text)
	var chunks []Chunk
	step := chunkSize - overlap
	if step <= 0 {
		step = chunkSize
	}
	for i := 0; i < len(words); i += step {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}
		chunks = append(chunks, Chunk{
			Index:   len(chunks),
			Content: strings.Join(words[i:end], " "),
		})
		if end == len(words) {
			break
		}
	}
	return chunks
}