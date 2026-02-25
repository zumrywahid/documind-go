package repository

import (
	"documind-go/internal/models"
	"documind-go/internal/vectordb"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewVectorRepository creates a pgvector-backed vector search repository.
func NewVectorRepository(pool *pgxpool.Pool) models.VectorRepository {
	return vectordb.NewPgVector(pool)
}
