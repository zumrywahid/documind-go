package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"documind-go/internal/config"
)

// EmbeddingServiceImpl generates vector embeddings via the Ollama API.
type EmbeddingServiceImpl struct {
	endpoint string
	model    string
}

// NewEmbeddingService creates a new embedding service with the given config.
func NewEmbeddingService(cfg config.EmbeddingConfig) *EmbeddingServiceImpl {
	return &EmbeddingServiceImpl{
		endpoint: cfg.Endpoint,
		model:    cfg.Model,
	}
}

// Ollama embeddings API request/response types.

type ollamaEmbedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type ollamaEmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

// Embed generates an embedding vector for a single text.
func (s *EmbeddingServiceImpl) Embed(ctx context.Context, text string) ([]float32, error) {
	vectors, err := s.callOllama(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}
	return vectors[0], nil
}

// EmbedBatch generates embedding vectors for multiple texts in a single API call.
func (s *EmbeddingServiceImpl) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	return s.callOllama(ctx, texts)
}

// callOllama handles the actual HTTP call to the Ollama embeddings endpoint.
func (s *EmbeddingServiceImpl) callOllama(ctx context.Context, input []string) ([][]float32, error) {
	reqBody := ollamaEmbedRequest{
		Model: s.model,
		Input: input,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling embedding request: %w", err)
	}

	url := s.endpoint + "/api/embed"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("creating embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling ollama embeddings api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading embeddings response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama api returned status %d: %s", resp.StatusCode, string(body))
	}

	var result ollamaEmbedResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing embeddings response: %w", err)
	}

	return result.Embeddings, nil
}
