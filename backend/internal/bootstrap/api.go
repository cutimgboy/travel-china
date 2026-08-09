package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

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
	business.NotFound(middleware.NotFound)
	business.MethodNotAllowed(middleware.MethodNotAllowed)
	internal := chi.NewRouter()
	internal.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	internal.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			middleware.ErrorWriter(w, r, http.StatusServiceUnavailable, "database_unavailable", "database unavailable")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	internal.Handle("/metrics", promhttp.Handler())
	chain := middleware.Chain(logger, otel.GetTracerProvider(), otel.GetMeterProvider().Meter("travel-china/http"), cfg.TrustedProxyCIDRs, cfg.RequestTimeout)
	return &API{
		Business: &http.Server{Addr: cfg.APIAddr, Handler: chain(business)},
		Internal: &http.Server{Addr: cfg.InternalAddr, Handler: chain(internal)},
		DB:       pool,
	}, nil
}

func (a *API) Run(ctx context.Context) error {
	errs := make(chan error, 2)
	go func() { errs <- a.Business.ListenAndServe() }()
	go func() { errs <- a.Internal.ListenAndServe() }()
	select {
	case <-ctx.Done():
		return a.Close(context.Background())
	case err := <-errs:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return a.Close(context.Background())
	}
}

func (a *API) Close(ctx context.Context) error {
	defer a.DB.Close()
	return errors.Join(a.Business.Shutdown(ctx), a.Internal.Shutdown(ctx))
}
