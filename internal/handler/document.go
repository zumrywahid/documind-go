package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"documind-go/internal/service"

	"github.com/go-chi/chi/v5"
)

// DocumentHandler handles HTTP requests for document operations.
type DocumentHandler struct {
	svc *service.DocumentService
}

func NewDocumentHandler(svc *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: svc}
}

// Upload handles multipart file uploads.
func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Limit request body to 50MB
	const maxUploadSize = 50 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		Error(w, http.StatusBadRequest, "file too large or invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		Error(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	// Use the provided title or fall back to the original filename
	title := r.FormValue("title")
	if title == "" {
		title = header.Filename
	}

	doc, err := h.svc.Upload(r.Context(), header.Filename, header.Header.Get("Content-Type"), header.Size, file)
	if err != nil {
		slog.Error("upload failed", "error", err)
		Error(w, http.StatusInternalServerError, "failed to upload document")
		return
	}

	doc.Title = title

	JSON(w, http.StatusCreated, doc)
}

// List returns paginated documents.
func (h *DocumentHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := parseIntParam(r, "limit", 20)
	offset := parseIntParam(r, "offset", 0)

	docs, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		slog.Error("list documents failed", "error", err)
		Error(w, http.StatusInternalServerError, "failed to list documents")
		return
	}

	JSON(w, http.StatusOK, docs)
}

// Get returns a single document by ID.
func (h *DocumentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	doc, err := h.svc.Get(r.Context(), id)
	if err != nil {
		slog.Error("get document failed", "id", id, "error", err)
		Error(w, http.StatusNotFound, "document not found")
		return
	}

	JSON(w, http.StatusOK, doc)
}

// Delete removes a document and all associated data.
func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		slog.Error("delete document failed", "id", id, "error", err)
		Error(w, http.StatusInternalServerError, "failed to delete document")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"deleted": id})
}

// Process triggers text processing (chunking, embedding, summarization) for a document.
// Expects JSON body with a "text_content" field containing the extracted text.
func (h *DocumentHandler) Process(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		TextContent string `json:"text_content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.TextContent == "" {
		Error(w, http.StatusBadRequest, "text_content is required")
		return
	}

	// Run processing in the background with a detached context
	go func() {
		if err := h.svc.Process(context.Background(), id, body.TextContent); err != nil {
			slog.Error("document processing failed", "id", id, "error", err)
		}
	}()

	JSON(w, http.StatusAccepted, map[string]string{"status": "processing"})
}

// GetSummary returns just the summary for a document.
func (h *DocumentHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	doc, err := h.svc.Get(r.Context(), id)
	if err != nil {
		slog.Error("get summary failed", "id", id, "error", err)
		Error(w, http.StatusNotFound, "document not found")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"summary": doc.Summary})
}

// parseIntParam reads a query parameter as an integer, returning the default if missing or invalid.
func parseIntParam(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 0 {
		return defaultVal
	}
	return n
}
