package ai

import (
	"context"
	"fmt"

	"documind-go/internal/config"
)

const (
	summarizerPrompt  = "You are a document summarizer. Provide a clear and concise summary of the following text, highlighting the key points and main ideas."
	maxSummarizeInput = 100000
)

// SummarizerImpl generates document summaries using an LLM.
type SummarizerImpl struct {
	endpoint string
	apiKey   string
	model    string
}

func NewSummarizer(cfg config.LLMConfig) *SummarizerImpl {
	return &SummarizerImpl{
		endpoint: cfg.Endpoint,
		apiKey:   cfg.APIKey,
		model:    cfg.Model,
	}
}

func (s *SummarizerImpl) Summarize(ctx context.Context, text string) (string, error) {
	if len(text) > maxSummarizeInput {
		text = text[:maxSummarizeInput]
	}

	summary, err := callLLM(ctx, s.endpoint, s.apiKey, s.model, summarizerPrompt, text)
	if err != nil {
		return "", fmt.Errorf("summarizing document: %w", err)
	}
	return summary, nil
}
