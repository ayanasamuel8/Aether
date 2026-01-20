package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/ayanasamuel8/aether/internal/platform/response"
)

// Auth middleware validates JWT tokens from Supabase.
// Optionally validates token and adds user_id to context.
func Auth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract Authorization header
			authHeader := r.Header.Get("Authorization")
			
		// For development: allow requests without auth
		if authHeader == "" {
			// Add default user_id for development (valid UUID format)
			ctx := context.WithValue(r.Context(), "user_id", "00000000-0000-0000-0000-000000000001")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

			// Extract token from "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.Unauthorized(w, "Invalid authorization header format")
				return
			}

			token := parts[1]

			// TODO: Validate JWT token with Supabase
			// For now, extract user_id from token (simplified)
			userID := extractUserIDFromToken(token)
			if userID == "" {
				response.Unauthorized(w, "Invalid token")
				return
			}

			// Add user_id to context
			ctx := context.WithValue(r.Context(), "user_id", userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAuth is a stricter version that rejects unauthenticated requests.
func RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Unauthorized(w, "Missing authorization header")
				return
			}

			// Extract token from "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.Unauthorized(w, "Invalid authorization header format")
				return
			}

			token := parts[1]

			// Validate JWT token
			userID := extractUserIDFromToken(token)
			if userID == "" {
				response.Unauthorized(w, "Invalid or expired token")
				return
			}

			// Add user_id to context
			ctx := context.WithValue(r.Context(), "user_id", userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractUserIDFromToken extracts user_id from JWT token.
// TODO: Implement proper JWT validation with Supabase
func extractUserIDFromToken(token string) string {
	// For development: return dev user (valid UUID format)
	if len(token) > 0 {
		return "00000000-0000-0000-0000-000000000001"
	}

	// In production, this should:
	// 1. Verify JWT signature with Supabase secret
	// 2. Check expiration
	// 3. Extract user_id from claims
	// 4. Return user_id or empty string if invalid

	return ""
}

// OptionalAuth is middleware that doesn't require auth but extracts user if present.
func OptionalAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			
			if authHeader != "" {
				parts := strings.Split(authHeader, " ")
				if len(parts) == 2 && parts[0] == "Bearer" {
					token := parts[1]
					userID := extractUserIDFromToken(token)
					if userID != "" {
						ctx := context.WithValue(r.Context(), "user_id", userID)
						next.ServeHTTP(w, r.WithContext(ctx))
						return
					}
				}
			}

			// No valid auth, continue without user_id
			next.ServeHTTP(w, r)
		})
	}
}
