package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"documind-go/internal/models"
	"documind-go/internal/service"
)

// ChatHandler handles HTTP requests for document Q&A.
type ChatHandler struct {
	svc *service.ChatService
}

func NewChatHandler(svc *service.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

// Chat processes a question and returns an AI-generated answer with sources.
func (h *ChatHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var req models.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Message == "" {
		Error(w, http.StatusBadRequest, "message is required")
		return
	}

	resp, err := h.svc.Chat(r.Context(), req)
	if err != nil {
		slog.Error("chat failed", "error", err)
		Error(w, http.StatusInternalServerError, "failed to generate response")
		return
	}

	JSON(w, http.StatusOK, resp)
}
