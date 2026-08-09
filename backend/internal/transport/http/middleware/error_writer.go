package middleware

import (
	"encoding/json"
	"net/http"
)

type FieldError struct {
	Field      string `json:"field"`
	Code       string `json:"code"`
	MessageKey string `json:"messageKey,omitempty"`
}

type ErrorResponse struct {
	RequestID         string       `json:"requestId"`
	Code              string       `json:"code"`
	MessageKey        string       `json:"messageKey"`
	FieldErrors       []FieldError `json:"fieldErrors"`
	Retryable         bool         `json:"retryable"`
	RetryAfterSeconds *int         `json:"retryAfterSeconds,omitempty"`
}

type responseStarted interface{ Started() bool }

func ErrorWriter(w http.ResponseWriter, r *http.Request, status int, code, messageKey string) {
	if state, ok := w.(responseStarted); ok && state.Started() {
		return
	}
	requestID, _ := RequestIDFromContext(r.Context())
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{
		RequestID:   requestID,
		Code:        code,
		MessageKey:  messageKey,
		FieldErrors: []FieldError{},
		Retryable:   false,
	})
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	ErrorWriter(w, r, http.StatusNotFound, "not_found", "errors.notFound")
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	ErrorWriter(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "errors.methodNotAllowed")
}
