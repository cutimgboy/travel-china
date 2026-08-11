package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"
)

func Timeout(timeout time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		writer := &timeoutWriter{ResponseWriter: w}
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() {
				if recover() != nil {
					ErrorWriter(writer, r.WithContext(ctx), http.StatusInternalServerError, "INTERNAL_ERROR", "errors.internalError")
				}
			}()
			next.ServeHTTP(writer, r.WithContext(ctx))
		}()
		select {
		case <-done:
		case <-ctx.Done():
			ErrorWriter(writer, r.WithContext(ctx), http.StatusGatewayTimeout, "REQUEST_TIMEOUT", "errors.requestTimeout")
			writer.timeout()
		}
	})
}

type timeoutWriter struct {
	http.ResponseWriter
	mu       sync.Mutex
	started  bool
	timedOut bool
}

func (w *timeoutWriter) Header() http.Header { return w.ResponseWriter.Header() }
func (w *timeoutWriter) WriteHeader(status int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.timedOut {
		w.started = true
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *timeoutWriter) Write(body []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timedOut {
		return 0, http.ErrHandlerTimeout
	}
	w.started = true
	return w.ResponseWriter.Write(body)
}
func (w *timeoutWriter) Started() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.started }
func (w *timeoutWriter) timeout()      { w.mu.Lock(); defer w.mu.Unlock(); w.timedOut = true }

func (w *timeoutWriter) SetRoutePattern(route string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timedOut {
		return
	}
	if routeWriter, ok := w.ResponseWriter.(interface{ SetRoutePattern(string) }); ok {
		routeWriter.SetRoutePattern(route)
	}
}
