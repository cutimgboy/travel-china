package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	generatedadmin "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	generatedpublic "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/adapters/objectstore"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	admintransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	publictransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/publicapi"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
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
	meter := otel.GetMeterProvider().Meter("travel-china/api")
	metrics, err := newAPIMetrics(meter)
	if err != nil {
		pool.Close()
		return nil, err
	}
	importApplication, err := buildImportApplication(ctx, pool, cfg, objectstore.NewAWSClient, metrics)
	if err != nil {
		pool.Close()
		return nil, err
	}
	admin, err := buildAdminRouter(pool, logger, importApplication)
	if err != nil {
		pool.Close()
		return nil, err
	}
	public, err := buildPublicRouter(pool, logger, cfg.PublicMediaBaseURL)
	if err != nil {
		pool.Close()
		return nil, err
	}
	business := newBusinessRouter(admin, public)
	logger.Warn("admin API is mounted with deny-all authorizer until identity integration is configured")
	internal := newAPIInternalRouter(pool.Ping, prometheus.DefaultGatherer, metrics.registry)
	chain := middleware.Chain(logger, otel.GetTracerProvider(), otel.GetMeterProvider().Meter("travel-china/http"), cfg.TrustedProxyCIDRs, cfg.RequestTimeout)
	return &API{
		Business:        &http.Server{Addr: cfg.APIAddr, Handler: chain(business)},
		Internal:        &http.Server{Addr: cfg.InternalAddr, Handler: chain(internal)},
		DB:              pool,
		shutdownTimeout: cfg.ShutdownTimeout,
	}, nil
}

func newBusinessRouter(admin, public http.Handler) chi.Router {
	business := chi.NewRouter()
	business.Use(middleware.CaptureRoutePattern)
	business.NotFound(middleware.NotFound)
	business.MethodNotAllowed(middleware.MethodNotAllowed)
	business.Handle("/api/admin/v1/*", admin)
	business.Handle("/api/v1/*", public)
	return business
}

func buildAdminRouter(pool *pgxpool.Pool, logger *slog.Logger, imports ...admintransport.ImportApplication) (http.Handler, error) {
	document, err := generatedadmin.GetSwagger()
	if err != nil {
		return nil, err
	}
	service := postgres.NewPOIService(pool, nil, nil, requestMetadata)
	handler := admintransport.NewHandler(service, admintransport.DenyAllAdminAuthorizer{}, imports...)
	return transportopenapi.NewAdminRouter(document, handler, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return transportopenapi.ErrUnauthorized }), transportopenapi.NewSlogErrorReporter(logger))
}

type s3ClientFactory func(context.Context, string, string) (objectstore.S3Client, error)

func buildImportApplication(ctx context.Context, pool *pgxpool.Pool, cfg Config, factory s3ClientFactory, observers ...importing.ResolutionConflictObserver) (admintransport.ImportApplication, error) {
	client, err := factory(ctx, cfg.S3Endpoint, cfg.S3Region)
	if err != nil {
		return nil, err
	}
	poiTarget := postgres.NewPOIService(pool, nil, nil, requestMetadata)
	var conflictObserver importing.ResolutionConflictObserver
	if len(observers) != 0 {
		conflictObserver = observers[0]
	}
	return importing.NewService(
		postgres.NewImportStore(pool), objectstore.NewS3Store(client, cfg.S3Bucket), importing.NewWorkbookParser(), poiTarget, nil, nil,
		importing.WithRequestMetadataProvider(requestMetadata), importing.WithResolutionConflictObserver(conflictObserver),
	), nil
}

func requestMetadata(ctx context.Context) poi.RequestMetadata {
	requestID, _ := middleware.RequestIDFromContext(ctx)
	clientIP, _ := middleware.ClientIPFromContext(ctx)
	return poi.RequestMetadata{RequestID: requestID, ClientIP: clientIP}
}

func buildPublicRouter(pool *pgxpool.Pool, logger *slog.Logger, publicMediaBaseURL string) (http.Handler, error) {
	document, err := generatedpublic.GetSwagger()
	if err != nil {
		return nil, err
	}
	store := postgres.NewPublicPOIStore(pool)
	resolver, err := publictransport.NewBaseURLMediaResolver(publicMediaBaseURL)
	if err != nil {
		return nil, err
	}
	handler := publictransport.NewHandler(store, resolver, slogLocaleFallbackObserver{logger: logger})
	return transportopenapi.NewPublicRouter(document, handler)
}

type slogLocaleFallbackObserver struct {
	logger *slog.Logger
}

func (observer slogLocaleFallbackObserver) ObserveLocaleFallback(ctx context.Context, event publictransport.LocaleFallbackEvent) {
	logger := observer.logger
	if logger == nil {
		logger = slog.Default()
	}
	requestID, _ := middleware.RequestIDFromContext(ctx)
	logger.InfoContext(ctx, "public POI locale fallback",
		"request_id", requestID,
		"poi_id", event.POIID,
		"requested_locale", event.Requested,
		"actual_locale", event.Actual,
	)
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

func newAPIInternalRouter(ready func(context.Context) error, gatherers ...prometheus.Gatherer) chi.Router {
	router := newInternalRouter(ready)
	router.Handle("/metrics", promhttp.HandlerFor(prometheus.Gatherers(gatherers), promhttp.HandlerOpts{}))
	return router
}

func newInternalRouter(ready func(context.Context) error) chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.CaptureRoutePattern)
	router.NotFound(middleware.NotFound)
	router.MethodNotAllowed(middleware.MethodNotAllowed)
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := ready(r.Context()); err != nil {
			middleware.ErrorWriter(w, r, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "database unavailable")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return router
}
