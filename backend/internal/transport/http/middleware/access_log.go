package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/metric"
)

func AccessLogAndMetrics(logger *slog.Logger, meter metric.Meter, next http.Handler) http.Handler {
	metrics := newHTTPMetrics(meter)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(response, r)
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		elapsed := float64(time.Since(started)) / float64(time.Millisecond)
		metrics.record(r, route, elapsed)
		logger.Info("http request complete", "request_id", requestID(r), "method", r.Method, "route", route, "status", response.status, "duration_ms", elapsed)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	started bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.started {
		w.status = status
		w.started = true
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(body []byte) (int, error) {
	if !w.started {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
func (w *statusWriter) Started() bool { return w.started }
