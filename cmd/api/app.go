package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"documind-go/internal/ai"
	"documind-go/internal/config"
	"documind-go/internal/handler"
	"documind-go/internal/repository"
	"documind-go/internal/service"
	"documind-go/internal/storage"
)

// initApp wires up all dependencies and returns the router.
func initApp(cfg *config.Config) (http.Handler, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Database
	db, err := repository.NewPostgresDB(ctx, cfg.Database.DSN())
	if err != nil {
		return nil, nil, err
	}

	// Run migrations
	if err := repository.RunMigrations(db); err != nil {
		return nil, nil, err
	}
	slog.Info("database migrations completed")

	// Repositories
	docRepo := repository.NewDocumentRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	vectorRepo := repository.NewVectorRepository(db)

	// Object storage
	store, err := storage.NewMinIOStorage(ctx, cfg.MinIO)
	if err != nil {
		return nil, nil, err
	}
	slog.Info("minio storage connected")

	// AI services
	embedder := ai.NewEmbeddingService(cfg.Embedding)
	chunker := ai.NewChunker()
	summarizer := ai.NewSummarizer(cfg.Claude)
	chatAI := ai.NewChatAI(cfg.Claude)

	// Business logic services
	docService := service.NewDocumentService(docRepo, chunkRepo, store, embedder, chunker, summarizer)
	searchService := service.NewSearchService(vectorRepo, docRepo, embedder)
	chatService := service.NewChatService(vectorRepo, docRepo, embedder, chatAI)

	// HTTP handlers
	docHandler := handler.NewDocumentHandler(docService)
	searchHandler := handler.NewSearchHandler(searchService)
	chatHandler := handler.NewChatHandler(chatService)

	// Router
	router := handler.NewRouter(docHandler, searchHandler, chatHandler)

	cleanup := func() {
		db.Close()
		slog.Info("database connection closed")
	}

	return router, cleanup, nil
}
