package models

import (
	"context"
	"io"
	"time"
)

// Document represents an uploaded document.
type Document struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	StoragePath string    `json:"-"`
	TextContent string    `json:"-"`
	Summary     string    `json:"summary,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Document status constants.
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusReady      = "ready"
	StatusFailed     = "failed"
)

// Chunk represents a text segment from a document.
type Chunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Content    string    `json:"content"`
	ChunkIndex int       `json:"chunk_index"`
	Embedding  []float32 `json:"-"`
	CreatedAt  time.Time `json:"created_at"`
}

// SearchRequest is the input for semantic search.
type SearchRequest struct {
	Query string `json:"query" validate:"required"`
	Limit int    `json:"limit,omitempty"`
}

// SearchResult holds a single search match.
type SearchResult struct {
	DocumentID string    `json:"document_id"`
	ChunkID    string    `json:"chunk_id"`
	Content    string    `json:"content"`
	Score      float64   `json:"score"`
	Document   *Document `json:"document,omitempty"`
}

// ChatRequest is the input for document Q&A.
type ChatRequest struct {
	DocumentID string `json:"document_id,omitempty"`
	Message    string `json:"message" validate:"required"`
}

// ChatResponse holds the AI-generated answer and sources.
type ChatResponse struct {
	Answer  string         `json:"answer"`
	Sources []SearchResult `json:"sources,omitempty"`
}

// APIResponse is the standard JSON envelope for all endpoints.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// --- Repository interfaces ---

// DocumentRepository defines persistence operations for documents.
type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	GetByID(ctx context.Context, id string) (*Document, error)
	List(ctx context.Context, limit, offset int) ([]*Document, error)
	Update(ctx context.Context, doc *Document) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id, status string) error
}

// ChunkRepository defines persistence operations for document chunks.
type ChunkRepository interface {
	CreateBatch(ctx context.Context, chunks []*Chunk) error
	GetByDocumentID(ctx context.Context, docID string) ([]*Chunk, error)
	DeleteByDocumentID(ctx context.Context, docID string) error
}

// VectorRepository defines similarity-search operations.
type VectorRepository interface {
	SearchSimilar(ctx context.Context, embedding []float32, limit int) ([]*SearchResult, error)
	SearchByDocument(ctx context.Context, docID string, embedding []float32, limit int) ([]*SearchResult, error)
}

// --- Storage interface ---

// Storage defines object-storage operations for document files.
type Storage interface {
	Upload(ctx context.Context, path string, reader io.Reader, size int64, contentType string) error
	Download(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
}

// --- AI interfaces ---

// EmbeddingService converts text into vector embeddings.
type EmbeddingService interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
}

// Summarizer generates a summary from document text.
type Summarizer interface {
	Summarize(ctx context.Context, text string) (string, error)
}

// ChatAI handles conversational Q&A with context.
type ChatAI interface {
	Answer(ctx context.Context, question string, context string) (string, error)
}

// Chunker splits text into smaller pieces for embedding.
type Chunker interface {
	Chunk(text string) []string
}
