package middleware

import (
	"net/http"

	"go.opentelemetry.io/otel/trace"
)

func Trace(provider trace.TracerProvider, next http.Handler) http.Handler {
	tracer := provider.Tracer("travel-china/http")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "http.request")
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
