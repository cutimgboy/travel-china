package middleware

import (
	"log/slog"
	"net/http"
)

func Recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("http request panicked", "request_id", requestID(r), "panic", recovered)
				ErrorWriter(w, r, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requestID(r *http.Request) string {
	requestID, _ := RequestIDFromContext(r.Context())
	return requestID
}
