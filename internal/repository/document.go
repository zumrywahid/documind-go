package repository

import (
	"context"
	"fmt"

	"documind-go/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DocumentRepo implements models.DocumentRepository using PostgreSQL.
type DocumentRepo struct {
	pool *pgxpool.Pool
}

func NewDocumentRepository(pool *pgxpool.Pool) *DocumentRepo {
	return &DocumentRepo{pool: pool}
}

func (r *DocumentRepo) Create(ctx context.Context, doc *models.Document) error {
	doc.ID = uuid.New().String()

	query := `
		INSERT INTO documents (id, title, filename, content_type, size, storage_path, text_content, summary, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		doc.ID, doc.Title, doc.Filename, doc.ContentType,
		doc.Size, doc.StoragePath, doc.TextContent, doc.Summary, doc.Status,
	).Scan(&doc.CreatedAt, &doc.UpdatedAt)
	if err != nil {
		return fmt.Errorf("inserting document: %w", err)
	}

	return nil
}

func (r *DocumentRepo) GetByID(ctx context.Context, id string) (*models.Document, error) {
	query := `
		SELECT id, title, filename, content_type, size, storage_path,
		       text_content, summary, status, created_at, updated_at
		FROM documents WHERE id = $1`

	doc := &models.Document{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&doc.ID, &doc.Title, &doc.Filename, &doc.ContentType,
		&doc.Size, &doc.StoragePath, &doc.TextContent, &doc.Summary,
		&doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("getting document %s: %w", id, err)
	}

	return doc, nil
}

func (r *DocumentRepo) List(ctx context.Context, limit, offset int) ([]*models.Document, error) {
	query := `
		SELECT id, title, filename, content_type, size, storage_path,
		       text_content, summary, status, created_at, updated_at
		FROM documents
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing documents: %w", err)
	}
	defer rows.Close()

	var docs []*models.Document
	for rows.Next() {
		doc := &models.Document{}
		if err := rows.Scan(
			&doc.ID, &doc.Title, &doc.Filename, &doc.ContentType,
			&doc.Size, &doc.StoragePath, &doc.TextContent, &doc.Summary,
			&doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning document row: %w", err)
		}
		docs = append(docs, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating document rows: %w", err)
	}

	return docs, nil
}

func (r *DocumentRepo) Update(ctx context.Context, doc *models.Document) error {
	query := `
		UPDATE documents
		SET title = $2, text_content = $3, summary = $4, status = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`

	err := r.pool.QueryRow(ctx, query,
		doc.ID, doc.Title, doc.TextContent, doc.Summary, doc.Status,
	).Scan(&doc.UpdatedAt)
	if err != nil {
		return fmt.Errorf("updating document %s: %w", doc.ID, err)
	}

	return nil
}

func (r *DocumentRepo) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM documents WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting document %s: %w", id, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("document %s not found", id)
	}

	return nil
}

func (r *DocumentRepo) UpdateStatus(ctx context.Context, id, status string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE documents SET status = $2, updated_at = NOW() WHERE id = $1",
		id, status,
	)
	if err != nil {
		return fmt.Errorf("updating status for document %s: %w", id, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("document %s not found", id)
	}

	return nil
}
