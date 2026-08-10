package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	admintransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/getkin/kin-openapi/openapi3"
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
	if admin, loadErr := buildAdminRouter(pool); loadErr != nil {
		pool.Close()
		return nil, loadErr
	} else {
		business.Mount("/", admin)
		logger.Warn("admin API is mounted with deny-all authorizer until identity integration is configured")
	}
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

func buildAdminRouter(pool *pgxpool.Pool) (http.Handler, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	var document *openapi3.T
	var err error
	for _, candidate := range []string{"../contracts/openapi/admin-v1.yaml", "contracts/openapi/admin-v1.yaml"} {
		if _, statErr := os.Stat(candidate); statErr == nil {
			document, err = loader.LoadFromFile(filepath.Clean(candidate))
			break
		}
	}
	if err != nil {
		return nil, err
	}
	if document == nil {
		return nil, errors.New("admin OpenAPI contract not found")
	}
	service := postgres.NewPOIService(pool, nil, nil, func(request context.Context) poi.RequestMetadata {
		requestID, _ := middleware.RequestIDFromContext(request)
		clientIP, _ := middleware.ClientIPFromContext(request)
		return poi.RequestMetadata{RequestID: requestID, ClientIP: clientIP}
	})
	handler := admintransport.NewHandler(service, admintransport.DenyAllAdminAuthorizer{})
	return transportopenapi.NewAdminRouter(document, handler, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return transportopenapi.ErrUnauthorized }))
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
