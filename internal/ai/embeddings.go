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

const openAIEmbeddingsURL = "https://api.openai.com/v1/embeddings"

// EmbeddingServiceImpl generates vector embeddings via the OpenAI API.
type EmbeddingServiceImpl struct {
	apiKey string
	model  string
}

// NewEmbeddingService creates a new embedding service with the given config.
func NewEmbeddingService(cfg config.EmbeddingConfig) *EmbeddingServiceImpl {
	return &EmbeddingServiceImpl{
		apiKey: cfg.APIKey,
		model:  cfg.Model,
	}
}

// OpenAI embeddings API request/response types.

type embeddingRequest struct {
	Input interface{} `json:"input"`
	Model string      `json:"model"`
}

type embeddingResponse struct {
	Data  []embeddingData  `json:"data"`
	Error *embeddingError  `json:"error,omitempty"`
}

type embeddingData struct {
	Embedding []float32 `json:"embedding"`
	Index     int       `json:"index"`
}

type embeddingError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

// Embed generates an embedding vector for a single text.
func (s *EmbeddingServiceImpl) Embed(ctx context.Context, text string) ([]float32, error) {
	vectors, err := s.callEmbeddings(ctx, text)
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
	return s.callEmbeddings(ctx, texts)
}

// callEmbeddings handles the actual HTTP call to the OpenAI embeddings endpoint.
// input can be a string or []string.
func (s *EmbeddingServiceImpl) callEmbeddings(ctx context.Context, input interface{}) ([][]float32, error) {
	reqBody := embeddingRequest{
		Input: input,
		Model: s.model,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIEmbeddingsURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("creating embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling openai embeddings api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading embeddings response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai api returned status %d: %s", resp.StatusCode, string(body))
	}

	var result embeddingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing embeddings response: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("openai api error: %s", result.Error.Message)
	}

	// Sort results by index to maintain input order.
	vectors := make([][]float32, len(result.Data))
	for _, d := range result.Data {
		if d.Index < len(vectors) {
			vectors[d.Index] = d.Embedding
		}
	}
	return vectors, nil
}
