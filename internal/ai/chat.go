package ai

import (
	"context"
	"fmt"

	"documind-go/internal/config"
)

const chatSystemPrompt = "You are a helpful document assistant. Answer the user's question based on the provided document context. If the answer cannot be found in the context, say so honestly. Reference specific parts of the context when possible."

// ChatAIImpl handles document Q&A using an LLM.
type ChatAIImpl struct {
	endpoint string
	apiKey   string
	model    string
}

func NewChatAI(cfg config.LLMConfig) *ChatAIImpl {
	return &ChatAIImpl{
		endpoint: cfg.Endpoint,
		apiKey:   cfg.APIKey,
		model:    cfg.Model,
	}
}

func (c *ChatAIImpl) Answer(ctx context.Context, question string, contextText string) (string, error) {
	userMessage := fmt.Sprintf("Document context:\n%s\n\nQuestion: %s", contextText, question)

	answer, err := callLLM(ctx, c.endpoint, c.apiKey, c.model, chatSystemPrompt, userMessage)
	if err != nil {
		return "", fmt.Errorf("generating chat answer: %w", err)
	}
	return answer, nil
}
