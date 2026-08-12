package bootstrap

import (
	"context"
	"crypto/rand"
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
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	identityobservability "github.com/cutimgboy/travel-china/backend/internal/identity/observability"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	identitypostgres "github.com/cutimgboy/travel-china/backend/internal/identity/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	admintransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	publictransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/publicapi"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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

func BuildAPI(ctx context.Context, cfg Config, adminConfig AdminConfig, logger *slog.Logger) (*API, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	if err := validateIdentityReadiness(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	meter := otel.GetMeterProvider().Meter("travel-china/api")
	metrics, err := newAPIMetrics(meter)
	if err != nil {
		pool.Close()
		return nil, err
	}
	identityMetrics, err := identityobservability.NewMetrics(metrics.registry)
	if err != nil {
		pool.Close()
		return nil, err
	}
	importApplication, err := buildImportApplication(ctx, pool, cfg, objectstore.NewAWSClient, metrics)
	if err != nil {
		pool.Close()
		return nil, err
	}
	admin, err := buildAdminRouter(pool, logger, adminConfig, identityMetrics, importApplication)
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
	ready := func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		return validateIdentityReadiness(ctx, pool)
	}
	internal := newAPIInternalRouter(ready, prometheus.DefaultGatherer, metrics.registry)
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

func buildAdminRouter(pool *pgxpool.Pool, logger *slog.Logger, config AdminConfig, identityObserver identityobservability.Observer, imports ...admintransport.ImportApplication) (http.Handler, error) {
	if pool == nil {
		return nil, errors.New("administrator identity database is required")
	}
	document, err := generatedadmin.GetSwagger()
	if err != nil {
		return nil, err
	}
	csrf, err := config.CSRF()
	if err != nil {
		return nil, errors.New("administrator CSRF configuration is invalid")
	}
	tokenOptions := []secret.OneTimeTokenCodecOption(nil)
	if config.OneTimeTokenPrevious != nil {
		tokenOptions = append(tokenOptions, secret.WithPreviousKeyAcceptanceUntil(config.OneTimeTokenPreviousAcceptUntil, func() time.Time { return time.Now().UTC() }))
	}
	tokenCodec, err := secret.NewOneTimeTokenCodec(config.OneTimeTokenCurrent, config.OneTimeTokenPrevious, rand.Reader, tokenOptions...)
	if err != nil {
		return nil, errors.New("administrator one-time token configuration is invalid")
	}
	metrics, ok := identityObserver.(*identityobservability.Metrics)
	if !ok {
		return nil, errors.New("administrator identity observability initialization failed")
	}
	hasher, err := password.NewHasher(password.WithConcurrency(config.PasswordHashConcurrency), password.WithObserver(metrics))
	if err != nil {
		return nil, errors.New("administrator password hashing configuration is invalid")
	}
	virtualHash, err := hasher.VirtualHash()
	if err != nil {
		return nil, errors.New("administrator password hashing initialization failed")
	}
	store := identitypostgres.NewStore(pool, slogIdentityUnexpectedObserver{logger: logger})
	authentication, err := identityapp.NewService(store, hasher, virtualHash, tokenCodec, func() time.Time { return time.Now().UTC() }, uuid.New, rand.Reader, config.FingerprintKey(), slogIdentityUnexpectedObserver{logger: logger})
	if err != nil {
		return nil, errors.New("administrator authentication initialization failed")
	}
	authorization := authentication.Authorization(slogIdentityUnexpectedObserver{logger: logger})
	principalAuthorizer, err := admintransport.NewPrincipalAuthorizer(authorization, identityObserver)
	if err != nil {
		return nil, errors.New("administrator authorization initialization failed")
	}
	sessionKey, managementKey := config.CursorKeys()
	sessionCursor, err := admintransport.NewSessionCursorCodec(sessionKey)
	if err != nil {
		return nil, errors.New("administrator Session cursor initialization failed")
	}
	managementCursor, err := admintransport.NewManagementCursorCodec(managementKey)
	if err != nil {
		return nil, errors.New("administrator management cursor initialization failed")
	}
	observedAuthentication := &identityAuthenticationMetrics{Authentication: authentication, metrics: metrics, sessions: store, now: func() time.Time { return time.Now().UTC() }}
	authHandler, err := admintransport.NewIdentityAuthHandler(observedAuthentication, config.Cookie, csrf, sessionCursor)
	if err != nil {
		return nil, errors.New("administrator authentication handler initialization failed")
	}
	administration, err := identityapp.NewAdministration(store, tokenCodec, config.IdempotencyKey(), func() time.Time { return time.Now().UTC() }, uuid.New)
	if err != nil {
		return nil, errors.New("administrator management initialization failed")
	}
	managementHandler, err := admintransport.NewIdentityManagementHandler(administration, principalAuthorizer, managementCursor)
	if err != nil {
		return nil, errors.New("administrator management handler initialization failed")
	}
	security, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: config.PublicOrigin, Cookie: config.Cookie, CSRF: csrf, Authorization: authorization, Metadata: admintransport.RequestMetadata})
	if err != nil {
		return nil, errors.New("administrator HTTP security initialization failed")
	}
	service := postgres.NewPOIService(pool, nil, nil, requestMetadata)
	handler := admintransport.NewHandlerWithIdentity(service, principalAuthorizer, authHandler, managementHandler, imports...)
	return transportopenapi.NewAdminRouter(document, handler, security, transportopenapi.NewSlogErrorReporter(logger))
}

type identityAuthenticationMetrics struct {
	identityapp.Authentication
	metrics  *identityobservability.Metrics
	sessions sessionMetricSnapshotter
	now      func() time.Time
}

type sessionMetricSnapshotter interface {
	SessionMetricSnapshot(context.Context, time.Time) (active, revoked int64, err error)
}

func (a *identityAuthenticationMetrics) Login(ctx context.Context, command identityapp.LoginCommand) (identityapp.SessionGrant, error) {
	started := time.Now()
	grant, err := a.Authentication.Login(ctx, command)
	result := identityobservability.AuthenticationSucceeded
	reason := identityobservability.AuthenticationReasonNone
	if domain.IsCode(err, domain.CodeInvalidCredentials) {
		result, reason = identityobservability.AuthenticationFailed, identityobservability.AuthenticationReasonCredentials
	} else if err != nil {
		result, reason = identityobservability.AuthenticationUnexpected, identityobservability.AuthenticationReasonInternal
	}
	a.metrics.ObserveAuthentication(ctx, result, reason, time.Since(started))
	if err == nil {
		a.observeSessionSnapshot(ctx)
	}
	return grant, err
}

func (a *identityAuthenticationMetrics) ListOwnSessions(ctx context.Context, principal domain.AdminPrincipal) ([]identityapp.SessionView, error) {
	views, err := a.Authentication.ListOwnSessions(ctx, principal)
	if err == nil {
		a.observeSessionSnapshot(ctx)
	}
	return views, err
}

func (a *identityAuthenticationMetrics) RevokeOwnSession(ctx context.Context, principal domain.AdminPrincipal, id uuid.UUID) (identityapp.RevokeResult, error) {
	result, err := a.Authentication.RevokeOwnSession(ctx, principal, id)
	if err == nil && result.Revoked {
		a.observeSessionSnapshot(ctx)
	}
	return result, err
}

func (a *identityAuthenticationMetrics) RevokeAllOwnSessions(ctx context.Context, principal domain.AdminPrincipal) error {
	err := a.Authentication.RevokeAllOwnSessions(ctx, principal)
	if err == nil {
		a.observeSessionSnapshot(ctx)
	}
	return err
}

func (a *identityAuthenticationMetrics) observeSessionSnapshot(ctx context.Context) {
	if a == nil || a.metrics == nil || a.sessions == nil || a.now == nil {
		return
	}
	active, revoked, err := a.sessions.SessionMetricSnapshot(ctx, a.now())
	if err != nil {
		return
	}
	a.metrics.ObserveSessions(ctx, identityobservability.SessionActive, float64(active))
	a.metrics.ObserveSessions(ctx, identityobservability.SessionRevoked, float64(revoked))
}

type slogIdentityUnexpectedObserver struct{ logger *slog.Logger }

func (observer slogIdentityUnexpectedObserver) ObserveUnexpected(ctx context.Context, code identityapp.UnexpectedCode) {
	logger := observer.logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.ErrorContext(ctx, "administrator identity invariant failed", "reason", code)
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
