package middleware

import (
	"encoding/json"
	"net/http"
)

type Problem struct {
	Status    int    `json:"status"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

type responseStarted interface{ Started() bool }

func ErrorWriter(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	if state, ok := w.(responseStarted); ok && state.Started() {
		return
	}
	requestID, _ := RequestIDFromContext(r.Context())
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{Status: status, Code: code, Message: message, RequestID: requestID})
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	ErrorWriter(w, r, http.StatusNotFound, "not_found", "resource not found")
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	ErrorWriter(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
}
