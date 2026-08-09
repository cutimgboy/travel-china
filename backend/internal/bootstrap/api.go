package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
)

type API struct {
	Business *http.Server
	Internal *http.Server
	DB       *pgxpool.Pool

	shutdownTimeout time.Duration
}

type httpServer interface {
	ListenAndServe() error
	Shutdown(context.Context) error
}

func BuildAPI(ctx context.Context, cfg Config, logger *slog.Logger) (*API, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	business := chi.NewRouter()
	business.Use(middleware.CaptureRoutePattern)
	business.NotFound(middleware.NotFound)
	business.MethodNotAllowed(middleware.MethodNotAllowed)
	internal := newInternalRouter(pool.Ping)
	internal.Handle("/metrics", promhttp.Handler())
	chain := middleware.Chain(logger, otel.GetTracerProvider(), otel.GetMeterProvider().Meter("travel-china/http"), cfg.TrustedProxyCIDRs, cfg.RequestTimeout)
	return &API{
		Business:        &http.Server{Addr: cfg.APIAddr, Handler: chain(business)},
		Internal:        &http.Server{Addr: cfg.InternalAddr, Handler: chain(internal)},
		DB:              pool,
		shutdownTimeout: cfg.ShutdownTimeout,
	}, nil
}

func (a *API) Run(ctx context.Context) error {
	return runHTTPServers(ctx, a.shutdownTimeout, a.Business, a.Internal, a.DB.Close)
}

func runHTTPServers(ctx context.Context, shutdownTimeout time.Duration, business, internal httpServer, closePool func()) error {
	errs := make(chan error, 2)
	go func() { errs <- business.ListenAndServe() }()
	go func() { errs <- internal.ListenAndServe() }()
	select {
	case <-ctx.Done():
		return shutdownHTTPServers(shutdownTimeout, business, internal, closePool)
	case err := <-errs:
		shutdownErr := shutdownHTTPServers(shutdownTimeout, business, internal, closePool)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return errors.Join(err, shutdownErr)
		}
		return shutdownErr
	}
}

func (a *API) Close(ctx context.Context) error {
	defer a.DB.Close()
	return errors.Join(a.Business.Shutdown(ctx), a.Internal.Shutdown(ctx))
}

func shutdownHTTPServers(timeout time.Duration, business, internal httpServer, closePool func()) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	defer closePool()
	return errors.Join(business.Shutdown(ctx), internal.Shutdown(ctx))
}

func newInternalRouter(ready func(context.Context) error) chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.CaptureRoutePattern)
	router.NotFound(middleware.NotFound)
	router.MethodNotAllowed(middleware.MethodNotAllowed)
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := ready(r.Context()); err != nil {
			middleware.ErrorWriter(w, r, http.StatusServiceUnavailable, "database_unavailable", "database unavailable")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return router
}
