package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"documind-go/internal/models"

	"github.com/google/uuid"
)

// DocumentService handles document lifecycle operations.
type DocumentService struct {
	docs       models.DocumentRepository
	chunks     models.ChunkRepository
	storage    models.Storage
	embedder   models.EmbeddingService
	chunker    models.Chunker
	summarizer models.Summarizer
}

func NewDocumentService(
	docRepo models.DocumentRepository,
	chunkRepo models.ChunkRepository,
	storage models.Storage,
	embedder models.EmbeddingService,
	chunker models.Chunker,
	summarizer models.Summarizer,
) *DocumentService {
	return &DocumentService{
		docs:       docRepo,
		chunks:     chunkRepo,
		storage:    storage,
		embedder:   embedder,
		chunker:    chunker,
		summarizer: summarizer,
	}
}

// Upload stores a document file and creates the database record.
// The returned document will have status "pending" — call Process separately
// to extract text, generate embeddings, and create a summary.
func (s *DocumentService) Upload(ctx context.Context, filename, contentType string, size int64, reader io.Reader) (*models.Document, error) {
	id := uuid.New().String()
	storagePath := fmt.Sprintf("documents/%s/%s", id, filename)

	doc := &models.Document{
		ID:          id,
		Title:       filename,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
		StoragePath: storagePath,
		Status:      models.StatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("create document record: %w", err)
	}

	if err := s.storage.Upload(ctx, storagePath, reader, size, contentType); err != nil {
		return nil, fmt.Errorf("upload file to storage: %w", err)
	}

	return doc, nil
}

// Process runs the full text-processing pipeline for a document:
// chunking, embedding, and summarization.
func (s *DocumentService) Process(ctx context.Context, id string, textContent string) error {
	if err := s.docs.UpdateStatus(ctx, id, models.StatusProcessing); err != nil {
		return fmt.Errorf("set processing status: %w", err)
	}

	// Run the pipeline, mark as failed on any error.
	if err := s.processPipeline(ctx, id, textContent); err != nil {
		if statusErr := s.docs.UpdateStatus(ctx, id, models.StatusFailed); statusErr != nil {
			slog.Error("failed to set error status", "id", id, "error", statusErr)
		}
		return err
	}

	return nil
}

func (s *DocumentService) processPipeline(ctx context.Context, id string, textContent string) error {
	// Split text into chunks
	parts := s.chunker.Chunk(textContent)
	if len(parts) == 0 {
		return fmt.Errorf("no chunks produced from text")
	}

	// Generate embeddings for all chunks
	embeddings, err := s.embedder.EmbedBatch(ctx, parts)
	if err != nil {
		return fmt.Errorf("generate embeddings: %w", err)
	}

	// Build chunk records
	chunks := make([]*models.Chunk, len(parts))
	for i, content := range parts {
		chunks[i] = &models.Chunk{
			ID:         uuid.New().String(),
			DocumentID: id,
			Content:    content,
			ChunkIndex: i,
			Embedding:  embeddings[i],
			CreatedAt:  time.Now(),
		}
	}

	if err := s.chunks.CreateBatch(ctx, chunks); err != nil {
		return fmt.Errorf("store chunks: %w", err)
	}

	// Generate summary
	summary, err := s.summarizer.Summarize(ctx, textContent)
	if err != nil {
		return fmt.Errorf("generate summary: %w", err)
	}

	// Update the document with extracted content and summary
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch document for update: %w", err)
	}
	doc.TextContent = textContent
	doc.Summary = summary
	doc.Status = models.StatusReady
	doc.UpdatedAt = time.Now()

	if err := s.docs.Update(ctx, doc); err != nil {
		return fmt.Errorf("update document: %w", err)
	}

	slog.Info("document processed", "id", id, "chunks", len(chunks))
	return nil
}

// Get returns a single document by ID.
func (s *DocumentService) Get(ctx context.Context, id string) (*models.Document, error) {
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get document: %w", err)
	}
	return doc, nil
}

// List returns documents with pagination.
func (s *DocumentService) List(ctx context.Context, limit, offset int) ([]*models.Document, error) {
	docs, err := s.docs.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	return docs, nil
}

// Delete removes a document, its chunks, and the stored file.
func (s *DocumentService) Delete(ctx context.Context, id string) error {
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get document for deletion: %w", err)
	}

	if err := s.chunks.DeleteByDocumentID(ctx, id); err != nil {
		return fmt.Errorf("delete chunks: %w", err)
	}

	if err := s.storage.Delete(ctx, doc.StoragePath); err != nil {
		slog.Warn("failed to delete storage file", "path", doc.StoragePath, "error", err)
	}

	if err := s.docs.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete document record: %w", err)
	}

	return nil
}
