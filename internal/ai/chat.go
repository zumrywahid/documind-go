package ai

import (
	"context"
	"fmt"

	"documind-go/internal/config"
)

const chatSystemPrompt = "You are a helpful document assistant. Answer the user's question based on the provided document context. If the answer cannot be found in the context, say so honestly. Reference specific parts of the context when possible."

// ChatAIImpl handles document Q&A using the Claude API.
type ChatAIImpl struct {
	apiKey string
	model  string
}

// NewChatAI creates a new chat AI with the given Claude config.
func NewChatAI(cfg config.ClaudeConfig) *ChatAIImpl {
	return &ChatAIImpl{
		apiKey: cfg.APIKey,
		model:  cfg.Model,
	}
}

// Answer generates a response to the user's question using the provided document context.
func (c *ChatAIImpl) Answer(ctx context.Context, question string, contextText string) (string, error) {
	userMessage := fmt.Sprintf("Document context:\n%s\n\nQuestion: %s", contextText, question)

	answer, err := callClaude(ctx, c.apiKey, c.model, chatSystemPrompt, userMessage)
	if err != nil {
		return "", fmt.Errorf("generating chat answer: %w", err)
	}
	return answer, nil
}
