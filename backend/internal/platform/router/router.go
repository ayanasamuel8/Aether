package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/ayanasamuel8/aether/internal/platform/logger"
	"github.com/ayanasamuel8/aether/internal/platform/middleware"
	"github.com/ayanasamuel8/aether/internal/platform/response"
)

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// ProjectHandler interface for dependency injection
type ProjectHandler interface {
	Routes() chi.Router
}

// New creates and configures the Chi router with all routes and middleware.
// Dependencies are injected to avoid handler-level initialization.
func New(log *logger.Logger, projectHandler ProjectHandler) http.Handler {
	r := chi.NewRouter()

	// Chi middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.LoggerMiddleware(log))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		healthData := &HealthResponse{
			Status:  "ok",
			Service: "aether-backend",
		}
		response.Success(w, healthData)
	})

	// API routes group with authentication middleware
	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Auth()) // Apply auth middleware to all API routes
		r.Mount("/projects", projectHandler.Routes())
	})

	return r
}
