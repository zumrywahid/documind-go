package service

import (
	"context"
	"fmt"
	"strings"

	"documind-go/internal/models"
)

// ChatService handles conversational Q&A over documents.
type ChatService struct {
	vectors  models.VectorRepository
	docs     models.DocumentRepository
	embedder models.EmbeddingService
	chatAI   models.ChatAI
}

func NewChatService(
	vectorRepo models.VectorRepository,
	docRepo models.DocumentRepository,
	embedder models.EmbeddingService,
	chatAI models.ChatAI,
) *ChatService {
	return &ChatService{
		vectors:  vectorRepo,
		docs:     docRepo,
		embedder: embedder,
		chatAI:   chatAI,
	}
}

// Chat answers a question using relevant document chunks as context.
func (s *ChatService) Chat(ctx context.Context, req models.ChatRequest) (*models.ChatResponse, error) {
	embedding, err := s.embedder.Embed(ctx, req.Message)
	if err != nil {
		return nil, fmt.Errorf("embed question: %w", err)
	}

	// Find relevant chunks, optionally scoped to a specific document.
	var results []*models.SearchResult
	if req.DocumentID != "" {
		results, err = s.vectors.SearchByDocument(ctx, req.DocumentID, embedding, 5)
	} else {
		results, err = s.vectors.SearchSimilar(ctx, embedding, 5)
	}
	if err != nil {
		return nil, fmt.Errorf("search relevant chunks: %w", err)
	}

	// Build context string from chunk contents
	var parts []string
	for _, r := range results {
		parts = append(parts, r.Content)
	}
	contextStr := strings.Join(parts, "\n\n---\n\n")

	answer, err := s.chatAI.Answer(ctx, req.Message, contextStr)
	if err != nil {
		return nil, fmt.Errorf("generate answer: %w", err)
	}

	// Convert results for the response
	sources := make([]models.SearchResult, len(results))
	for i, r := range results {
		sources[i] = *r
	}

	return &models.ChatResponse{
		Answer:  answer,
		Sources: sources,
	}, nil
}
