package repository

import (
	"context"
	"fmt"
	"log/slog"

	"documind-go/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgresDB creates a new connection pool to PostgreSQL.
func NewPostgresDB(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parsing db config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	slog.Info("connected to PostgreSQL")
	return pool, nil
}

// RunMigrations reads embedded SQL files and executes them against the database.
func RunMigrations(pool *pgxpool.Pool) error {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return fmt.Errorf("reading migrations: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		sql, err := migrations.FS.ReadFile(entry.Name())
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", entry.Name(), err)
		}

		if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
			return fmt.Errorf("executing migration %s: %w", entry.Name(), err)
		}

		slog.Info("applied migration", "file", entry.Name())
	}

	return nil
}
