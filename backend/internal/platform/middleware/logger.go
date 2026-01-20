package middleware

import (
	"net/http"
	"time"

	"github.com/ayanasamuel8/aether/internal/platform/logger"
)

// LoggerMiddleware logs HTTP requests with timing information.
func LoggerMiddleware(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Log request
			log.Info("Request: %s %s", r.Method, r.URL.Path)

			// Call next handler
			next.ServeHTTP(w, r)

			// Log response time
			duration := time.Since(start)
			log.Info("Completed: %s %s in %v", r.Method, r.URL.Path, duration)
		})
	}
}
