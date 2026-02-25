package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter sets up all routes and middleware for the API.
func NewRouter(docHandler *DocumentHandler, searchHandler *SearchHandler, chatHandler *ChatHandler) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(Recoverer)
	r.Use(Logger)
	r.Use(CORS)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Documents
		r.Route("/documents", func(r chi.Router) {
			r.Post("/", docHandler.Upload)
			r.Get("/", docHandler.List)
			r.Get("/{id}", docHandler.Get)
			r.Delete("/{id}", docHandler.Delete)
			r.Post("/{id}/process", docHandler.Process)
			r.Get("/{id}/summary", docHandler.GetSummary)
		})

		// Search
		r.Post("/search", searchHandler.Search)

		// Chat
		r.Post("/chat", chatHandler.Chat)
	})

	return r
}
