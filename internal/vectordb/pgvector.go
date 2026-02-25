package vectordb

import (
	"context"
	"fmt"

	"documind-go/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	pgvector "github.com/pgvector/pgvector-go"
)

// PgVector implements models.VectorRepository using pgvector cosine similarity.
type PgVector struct {
	pool *pgxpool.Pool
}

func NewPgVector(pool *pgxpool.Pool) *PgVector {
	return &PgVector{pool: pool}
}

// SearchSimilar finds the most similar chunks across all documents.
func (v *PgVector) SearchSimilar(ctx context.Context, embedding []float32, limit int) ([]*models.SearchResult, error) {
	query := `
		SELECT c.id, c.document_id, c.content,
		       1 - (c.embedding <=> $1) AS score,
		       d.id, d.title, d.filename, d.content_type, d.size,
		       d.storage_path, d.text_content, d.summary, d.status,
		       d.created_at, d.updated_at
		FROM chunks c
		JOIN documents d ON d.id = c.document_id
		WHERE c.embedding IS NOT NULL
		ORDER BY c.embedding <=> $1
		LIMIT $2`

	emb := pgvector.NewVector(embedding)
	rows, err := v.pool.Query(ctx, query, emb, limit)
	if err != nil {
		return nil, fmt.Errorf("searching similar chunks: %w", err)
	}
	defer rows.Close()

	var results []*models.SearchResult
	for rows.Next() {
		r := &models.SearchResult{}
		doc := &models.Document{}

		if err := rows.Scan(
			&r.ChunkID, &r.DocumentID, &r.Content, &r.Score,
			&doc.ID, &doc.Title, &doc.Filename, &doc.ContentType,
			&doc.Size, &doc.StoragePath, &doc.TextContent, &doc.Summary,
			&doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning search result: %w", err)
		}

		r.Document = doc
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating search results: %w", err)
	}

	return results, nil
}

// SearchByDocument finds similar chunks within a specific document.
func (v *PgVector) SearchByDocument(ctx context.Context, docID string, embedding []float32, limit int) ([]*models.SearchResult, error) {
	query := `
		SELECT c.id, c.document_id, c.content,
		       1 - (c.embedding <=> $1) AS score,
		       d.id, d.title, d.filename, d.content_type, d.size,
		       d.storage_path, d.text_content, d.summary, d.status,
		       d.created_at, d.updated_at
		FROM chunks c
		JOIN documents d ON d.id = c.document_id
		WHERE c.document_id = $2 AND c.embedding IS NOT NULL
		ORDER BY c.embedding <=> $1
		LIMIT $3`

	emb := pgvector.NewVector(embedding)
	rows, err := v.pool.Query(ctx, query, emb, docID, limit)
	if err != nil {
		return nil, fmt.Errorf("searching chunks in document %s: %w", docID, err)
	}
	defer rows.Close()

	var results []*models.SearchResult
	for rows.Next() {
		r := &models.SearchResult{}
		doc := &models.Document{}

		if err := rows.Scan(
			&r.ChunkID, &r.DocumentID, &r.Content, &r.Score,
			&doc.ID, &doc.Title, &doc.Filename, &doc.ContentType,
			&doc.Size, &doc.StoragePath, &doc.TextContent, &doc.Summary,
			&doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning search result: %w", err)
		}

		r.Document = doc
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating search results: %w", err)
	}

	return results, nil
}
