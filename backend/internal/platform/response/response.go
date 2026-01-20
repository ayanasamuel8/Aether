package response

import (
	"encoding/json"
	"net/http"
)

// Envelope is the standardized JSON response wrapper using Go Generics.
// Uses pointer-based data to distinguish between null and empty values.
type Envelope[T any] struct {
	Success bool   `json:"success"`
	Data    *T     `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JSON writes a generic JSON response with the given status code and envelope.
func JSON[T any](w http.ResponseWriter, statusCode int, envelope Envelope[T]) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(envelope)
}

// Success writes a successful JSON response (200 OK) with pointer-based data.
func Success[T any](w http.ResponseWriter, data *T) error {
	return JSON(w, http.StatusOK, Envelope[T]{
		Success: true,
		Data:    data,
	})
}

// Created writes a successful creation response (201 Created) with pointer-based data.
func Created[T any](w http.ResponseWriter, data *T) error {
	return JSON(w, http.StatusCreated, Envelope[T]{
		Success: true,
		Data:    data,
	})
}

// Error writes an error JSON response with the given status code.
func Error(w http.ResponseWriter, statusCode int, message string) error {
	// Error responses don't need a data type parameter
	type EmptyData struct{}
	return JSON(w, statusCode, Envelope[EmptyData]{
		Success: false,
		Error:   message,
	})
}

// BadRequest writes a 400 Bad Request error response.
func BadRequest(w http.ResponseWriter, message string) error {
	return Error(w, http.StatusBadRequest, message)
}

// Unauthorized writes a 401 Unauthorized error response.
func Unauthorized(w http.ResponseWriter, message string) error {
	return Error(w, http.StatusUnauthorized, message)
}

// Forbidden writes a 403 Forbidden error response.
func Forbidden(w http.ResponseWriter, message string) error {
	return Error(w, http.StatusForbidden, message)
}

// NotFound writes a 404 Not Found error response.
func NotFound(w http.ResponseWriter, message string) error {
	return Error(w, http.StatusNotFound, message)
}

// InternalServerError writes a 500 Internal Server Error response.
func InternalServerError(w http.ResponseWriter, message string) error {
	return Error(w, http.StatusInternalServerError, message)
}
