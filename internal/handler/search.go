package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"documind-go/internal/models"
	"documind-go/internal/service"
)

// SearchHandler handles HTTP requests for semantic search.
type SearchHandler struct {
	svc *service.SearchService
}

func NewSearchHandler(svc *service.SearchService) *SearchHandler {
	return &SearchHandler{svc: svc}
}

// Search performs semantic search across all documents.
func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	var req models.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Query == "" {
		Error(w, http.StatusBadRequest, "query is required")
		return
	}

	if req.Limit <= 0 {
		req.Limit = 10
	}

	results, err := h.svc.Search(r.Context(), req)
	if err != nil {
		slog.Error("search failed", "error", err)
		Error(w, http.StatusInternalServerError, "search failed")
		return
	}

	JSON(w, http.StatusOK, results)
}
