// Package openapi mounts generated HTTP routers behind validation, authorization, and shared errors.
package openapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	adminapi "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	publicapi "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	legacyrouter "github.com/getkin/kin-openapi/routers/legacy"
	"github.com/go-chi/chi/v5"
)

var ErrUnauthorized = errors.New("admin authorization required")
var ErrForbidden = errors.New("admin action forbidden")

const maxAdminImportRequestBytes int64 = 33 << 20

type requestContextKey struct{}

// AdminAuthorizer is retained as a compatibility adapter for existing POI
// callers. New identity wiring should use AdminSecurity.
type AdminAuthorizer interface {
	AuthorizeAdmin(context.Context, *http.Request) error
}

type AdminAuthorizerFunc func(context.Context, *http.Request) error

func (f AdminAuthorizerFunc) AuthorizeAdmin(ctx context.Context, request *http.Request) error {
	return f(ctx, request)
}

type AdminOperation struct {
	ID                 string
	Anonymous          bool
	AuthenticationJSON bool
}

type AdminHTTPBoundary interface {
	Secure(*http.Request, httpsecurity.Operation) error
	ClearCookieHeader() string
}

// AdminSecurity receives every recognized operation. Its operation metadata is
// derived from the loaded OpenAPI document, not from an HTTP path allowlist.
type AdminSecurity interface {
	AuthorizeAdmin(context.Context, *http.Request, AdminOperation) error
}

type AdminSecurityFunc func(context.Context, *http.Request, AdminOperation) error

func (f AdminSecurityFunc) AuthorizeAdmin(ctx context.Context, request *http.Request, operation AdminOperation) error {
	return f(ctx, request, operation)
}

// DenyProtectedSecurity is the fail-closed default. Only an explicit
// operation-level security: [] reaches its strict handler.
type DenyProtectedSecurity struct{}

func (DenyProtectedSecurity) AuthorizeAdmin(_ context.Context, _ *http.Request, operation AdminOperation) error {
	if operation.Anonymous {
		return nil
	}
	return ErrUnauthorized
}

// ErrorReporter receives unexpected application failures before the transport
// returns a sanitized problem response.
type ErrorReporter interface {
	ReportUnexpected(context.Context, string, error)
}

type slogErrorReporter struct{ logger *slog.Logger }

func NewSlogErrorReporter(logger *slog.Logger) ErrorReporter {
	if logger == nil {
		logger = slog.Default()
	}
	return slogErrorReporter{logger: logger}
}

func (reporter slogErrorReporter) ReportUnexpected(ctx context.Context, operation string, err error) {
	requestID, _ := middleware.RequestIDFromContext(ctx)
	reporter.logger.ErrorContext(ctx, "unexpected admin API error", "request_id", requestID, "operation", operation, "error_class", "unexpected")
}

// NewAdminRouter mounts the generated Admin strict router behind OpenAPI-derived
// authorization and kin-openapi request validation. security accepts either
// AdminSecurity or the legacy AdminAuthorizer adapter.
func NewAdminRouter(doc *openapi3.T, handler adminapi.StrictServerInterface, security any, reporter ErrorReporter) (http.Handler, error) {
	responseError := func(writer http.ResponseWriter, request *http.Request, err error) {
		if reporter != nil {
			reporter.ReportUnexpected(request.Context(), requestOperation(request), err)
		}
		if isIdentityUnavailable(err) {
			middleware.ErrorWriter(writer, request, http.StatusServiceUnavailable, "IDENTITY_UNAVAILABLE", "errors.identityUnavailable")
			return
		}
		writeInternalError(writer, request, err)
	}
	strictHandler := adminapi.NewStrictHandlerWithOptions(handler, nil, adminapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeInvalidRequest,
		ResponseErrorHandlerFunc: responseError,
	})
	generatedRouter := adminapi.HandlerWithOptions(strictHandler, adminapi.ChiServerOptions{
		ErrorHandlerFunc: writeInvalidRequest,
		Middlewares:      []adminapi.MiddlewareFunc{middleware.CaptureRoutePatternBefore},
	})
	validatedRouter, err := newRequestValidator(doc, generatedRouter)
	if err != nil {
		return nil, err
	}
	isolatedRouter := isolateChiRouteContext(middleware.CaptureRoutePattern(validatedRouter))
	operationRouter, err := legacyrouter.NewRouter(doc)
	if err != nil {
		return nil, err
	}
	return requireAdminSecurity(doc, operationRouter, normalizeAdminSecurity(security), reporter, capAdminImportRequestBody(isolatedRouter)), nil
}

func isIdentityUnavailable(err error) bool {
	var target interface{ IdentityUnavailable() bool }
	return errors.As(err, &target) && target.IdentityUnavailable()
}

func capAdminImportRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost && request.URL.Path == "/api/admin/v1/poi-imports" {
			if request.ContentLength > maxAdminImportRequestBytes {
				middleware.ErrorWriter(writer, request, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
				return
			}
			request.Body = http.MaxBytesReader(writer, request.Body, maxAdminImportRequestBytes)
		}
		next.ServeHTTP(writer, request)
	})
}

func isolateChiRouteContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		innerRouteContext := chi.NewRouteContext()
		ctx := context.WithValue(request.Context(), chi.RouteCtxKey, innerRouteContext)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func requestOperation(request *http.Request) string {
	path := chi.RouteContext(request.Context()).RoutePattern()
	if path == "" {
		path = request.URL.Path
	}
	return request.Method + " " + path
}

// NewPublicRouter mounts the generated Public strict router behind kin-openapi
// request validation. It deliberately has no authorization wrapper.
func NewPublicRouter(doc *openapi3.T, handler publicapi.StrictServerInterface) (http.Handler, error) {
	strictHandler := publicapi.NewStrictHandlerWithOptions(handler, nil, publicapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeInvalidRequest,
		ResponseErrorHandlerFunc: writeInternalError,
	})
	generatedRouter := publicapi.HandlerWithOptions(strictHandler, publicapi.ChiServerOptions{
		ErrorHandlerFunc: writeInvalidRequest,
		Middlewares:      []publicapi.MiddlewareFunc{middleware.CaptureRoutePatternBefore},
	})
	validatedRouter, err := newRequestValidator(doc, generatedRouter)
	if err != nil {
		return nil, err
	}
	return isolateChiRouteContext(middleware.CaptureRoutePattern(validatedRouter)), nil
}

type normalizedAdminSecurity struct {
	legacy   AdminSecurity
	boundary AdminHTTPBoundary
}

func normalizeAdminSecurity(value any) normalizedAdminSecurity {
	switch security := value.(type) {
	case nil:
		return normalizedAdminSecurity{legacy: DenyProtectedSecurity{}}
	case AdminHTTPBoundary:
		return normalizedAdminSecurity{boundary: security}
	case AdminSecurity:
		return normalizedAdminSecurity{legacy: security}
	case AdminAuthorizer:
		return normalizedAdminSecurity{legacy: AdminSecurityFunc(func(ctx context.Context, request *http.Request, _ AdminOperation) error {
			return security.AuthorizeAdmin(ctx, request)
		})}
	default:
		return normalizedAdminSecurity{legacy: DenyProtectedSecurity{}}
	}
}

func requireAdminSecurity(doc *openapi3.T, router routers.Router, security normalizedAdminSecurity, reporter ErrorReporter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		route, _, err := router.FindRoute(request)
		if err != nil || route == nil || route.Operation == nil {
			next.ServeHTTP(writer, request)
			return
		}
		securityRequirements := route.Operation.Security
		if securityRequirements == nil {
			securityRequirements = &doc.Security
		}
		operation := AdminOperation{ID: route.Operation.OperationID, Anonymous: securityRequirements != nil && len(*securityRequirements) == 0, AuthenticationJSON: authenticationJSONOperation(route.Operation.OperationID)}
		if security.boundary != nil {
			err := security.boundary.Secure(request, httpsecurity.Operation{ID: operation.ID, Anonymous: operation.Anonymous, AuthenticationJSON: operation.AuthenticationJSON})
			if err != nil {
				switch {
				case httpsecurity.IsFailure(err, httpsecurity.FailureSession):
					writer.Header().Set("Set-Cookie", security.boundary.ClearCookieHeader())
					middleware.ErrorWriter(writer, request, http.StatusUnauthorized, "SESSION_INVALID", "errors.sessionInvalid")
				case httpsecurity.IsFailure(err, httpsecurity.FailureOrigin):
					middleware.ErrorWriter(writer, request, http.StatusForbidden, "REQUEST_ORIGIN_REJECTED", "errors.requestOriginRejected")
				case httpsecurity.IsFailure(err, httpsecurity.FailureInternal):
					if reporter != nil {
						reporter.ReportUnexpected(request.Context(), requestOperation(request), err)
					}
					writeInternalError(writer, request, err)
				default:
					middleware.ErrorWriter(writer, request, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
				}
				return
			}
		} else if err := security.legacy.AuthorizeAdmin(request.Context(), request, operation); err != nil {
			if errors.Is(err, ErrForbidden) {
				middleware.ErrorWriter(writer, request, http.StatusForbidden, "FORBIDDEN", "errors.forbidden")
				return
			}
			middleware.ErrorWriter(writer, request, http.StatusUnauthorized, "UNAUTHORIZED", "errors.unauthorized")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func authenticationJSONOperation(operationID string) bool {
	switch strings.ToLower(operationID) {
	case "login", "activate", "resetpassword", "changeadminpassword":
		return true
	default:
		return false
	}
}

func newRequestValidator(doc *openapi3.T, next http.Handler) (http.Handler, error) {
	if err := doc.Validate(context.Background()); err != nil {
		return nil, err
	}
	router, err := legacyrouter.NewRouter(doc)
	if err != nil {
		return nil, err
	}
	validator := openapi3filter.NewValidator(
		router,
		openapi3filter.ValidationOptions(openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		}),
		openapi3filter.OnErr(writeValidationError),
	)
	validated := rejectUnexpectedRequestBody(router, validator.Middleware(next))
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		validated.ServeHTTP(writer, request.WithContext(context.WithValue(request.Context(), requestContextKey{}, request)))
	}), nil
}

// rejectUnexpectedRequestBody preserves the contract check that kin-openapi's
// RejectWhenRequestBodyNotSpecified option is intended to provide. Version
// v0.146.0 rejects every non-empty body when that option is enabled, including
// bodies explicitly declared by an operation, so the route-aware check lives
// here until the dependency behavior can be relied on directly.
func rejectUnexpectedRequestBody(router routers.Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		route, _, err := router.FindRoute(request)
		hasBodyFraming := request.ContentLength != 0 || len(request.TransferEncoding) > 0
		if err == nil && route.Operation != nil && route.Operation.RequestBody == nil && hasBodyFraming {
			middleware.ErrorWriter(writer, request, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func writeValidationError(ctx context.Context, writer http.ResponseWriter, status int, _ openapi3filter.ErrCode, err error) {
	request, ok := ctx.Value(requestContextKey{}).(*http.Request)
	if !ok || request == nil {
		return
	}
	var routeError *routers.RouteError
	if status == http.StatusMethodNotAllowed || (errors.As(err, &routeError) && routeError.Reason == routers.ErrMethodNotAllowed.Error()) {
		middleware.MethodNotAllowed(writer, request)
		return
	}
	if status == http.StatusNotFound {
		middleware.NotFound(writer, request)
		return
	}
	middleware.ErrorWriter(writer, request, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
}

func writeInvalidRequest(writer http.ResponseWriter, request *http.Request, _ error) {
	middleware.ErrorWriter(writer, request, http.StatusBadRequest, "INVALID_REQUEST", "errors.invalidRequest")
}

func writeInternalError(writer http.ResponseWriter, request *http.Request, _ error) {
	middleware.ErrorWriter(writer, request, http.StatusInternalServerError, "INTERNAL_ERROR", "errors.internalError")
}
