package repository

import (
	"context"
	"fmt"

	"documind-go/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgvector "github.com/pgvector/pgvector-go"
)

// ChunkRepo implements models.ChunkRepository using PostgreSQL with pgvector.
type ChunkRepo struct {
	pool *pgxpool.Pool
}

func NewChunkRepository(pool *pgxpool.Pool) *ChunkRepo {
	return &ChunkRepo{pool: pool}
}

func (r *ChunkRepo) CreateBatch(ctx context.Context, chunks []*models.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	query := `
		INSERT INTO chunks (id, document_id, content, chunk_index, embedding)
		VALUES ($1, $2, $3, $4, $5)`

	for _, c := range chunks {
		c.ID = uuid.New().String()
		var emb *pgvector.Vector
		if len(c.Embedding) > 0 {
			v := pgvector.NewVector(c.Embedding)
			emb = &v
		}
		batch.Queue(query, c.ID, c.DocumentID, c.Content, c.ChunkIndex, emb)
	}

	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()

	for range chunks {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("inserting chunk batch: %w", err)
		}
	}

	return nil
}

func (r *ChunkRepo) GetByDocumentID(ctx context.Context, docID string) ([]*models.Chunk, error) {
	query := `
		SELECT id, document_id, content, chunk_index, embedding, created_at
		FROM chunks
		WHERE document_id = $1
		ORDER BY chunk_index`

	rows, err := r.pool.Query(ctx, query, docID)
	if err != nil {
		return nil, fmt.Errorf("getting chunks for document %s: %w", docID, err)
	}
	defer rows.Close()

	var chunks []*models.Chunk
	for rows.Next() {
		c := &models.Chunk{}
		var emb *pgvector.Vector
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.Content, &c.ChunkIndex, &emb, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning chunk row: %w", err)
		}
		if emb != nil {
			c.Embedding = emb.Slice()
		}
		chunks = append(chunks, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating chunk rows: %w", err)
	}

	return chunks, nil
}

func (r *ChunkRepo) DeleteByDocumentID(ctx context.Context, docID string) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM chunks WHERE document_id = $1", docID)
	if err != nil {
		return fmt.Errorf("deleting chunks for document %s: %w", docID, err)
	}
	return nil
}
