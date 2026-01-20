package middleware

import (
	"net/http"

	"github.com/ayanasamuel8/aether/internal/platform/logger"
	"github.com/ayanasamuel8/aether/internal/platform/response"
)

// Recovery middleware catches panics and returns a 500 error.
func Recovery(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error("panic recovered: %v", err)
					response.InternalServerError(w, "Internal server error")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
