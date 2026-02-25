package ai

import (
	"context"
	"fmt"

	"documind-go/internal/config"
)

const (
	summarizerPrompt   = "You are a document summarizer. Provide a clear and concise summary of the following text, highlighting the key points and main ideas."
	maxSummarizeInput  = 100000 // truncate input to stay within token limits
)

// SummarizerImpl generates document summaries using the Claude API.
type SummarizerImpl struct {
	apiKey string
	model  string
}

// NewSummarizer creates a new summarizer with the given Claude config.
func NewSummarizer(cfg config.ClaudeConfig) *SummarizerImpl {
	return &SummarizerImpl{
		apiKey: cfg.APIKey,
		model:  cfg.Model,
	}
}

// Summarize sends the text to Claude and returns a concise summary.
func (s *SummarizerImpl) Summarize(ctx context.Context, text string) (string, error) {
	if len(text) > maxSummarizeInput {
		text = text[:maxSummarizeInput]
	}

	summary, err := callClaude(ctx, s.apiKey, s.model, summarizerPrompt, text)
	if err != nil {
		return "", fmt.Errorf("summarizing document: %w", err)
	}
	return summary, nil
}
