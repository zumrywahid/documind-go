package service

import (
	"context"
	"fmt"

	"documind-go/internal/models"
)

// SearchService handles semantic search over documents.
type SearchService struct {
	vectors  models.VectorRepository
	docs     models.DocumentRepository
	embedder models.EmbeddingService
}

func NewSearchService(
	vectorRepo models.VectorRepository,
	docRepo models.DocumentRepository,
	embedder models.EmbeddingService,
) *SearchService {
	return &SearchService{
		vectors:  vectorRepo,
		docs:     docRepo,
		embedder: embedder,
	}
}

// Search finds document chunks that are semantically similar to the query.
func (s *SearchService) Search(ctx context.Context, req models.SearchRequest) ([]models.SearchResult, error) {
	embedding, err := s.embedder.Embed(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("embed search query: %w", err)
	}

	results, err := s.vectors.SearchSimilar(ctx, embedding, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}

	// Convert pointer slice to value slice
	out := make([]models.SearchResult, len(results))
	for i, r := range results {
		out[i] = *r
	}
	return out, nil
}
