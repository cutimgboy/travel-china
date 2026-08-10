// Package openapi mounts generated HTTP routers behind validation, authorization, and shared errors.
package openapi

import (
	"context"
	"errors"
	"net/http"

	adminapi "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	publicapi "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	legacyrouter "github.com/getkin/kin-openapi/routers/legacy"
)

var ErrUnauthorized = errors.New("admin authorization required")

type requestContextKey struct{}

// AdminAuthorizer is a replaceable identity seam. It intentionally does not
// prescribe session parsing, identity storage, or roles before those exist.
type AdminAuthorizer interface {
	AuthorizeAdmin(context.Context, *http.Request) error
}

type AdminAuthorizerFunc func(context.Context, *http.Request) error

func (f AdminAuthorizerFunc) AuthorizeAdmin(ctx context.Context, request *http.Request) error {
	return f(ctx, request)
}

// NewAdminRouter mounts the generated Admin strict router behind a default-deny
// authorization seam and kin-openapi request validation.
func NewAdminRouter(doc *openapi3.T, handler adminapi.StrictServerInterface, authorizer AdminAuthorizer) (http.Handler, error) {
	strictHandler := adminapi.NewStrictHandlerWithOptions(handler, nil, adminapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeInvalidRequest,
		ResponseErrorHandlerFunc: writeInternalError,
	})
	generatedRouter := adminapi.HandlerWithOptions(strictHandler, adminapi.ChiServerOptions{
		ErrorHandlerFunc: writeInvalidRequest,
	})
	validatedRouter, err := newRequestValidator(doc, generatedRouter)
	if err != nil {
		return nil, err
	}
	return requireAdmin(authorizer, validatedRouter), nil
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
	})
	return newRequestValidator(doc, generatedRouter)
}

func requireAdmin(authorizer AdminAuthorizer, next http.Handler) http.Handler {
	if authorizer == nil {
		authorizer = AdminAuthorizerFunc(func(context.Context, *http.Request) error { return ErrUnauthorized })
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if err := authorizer.AuthorizeAdmin(request.Context(), request); err != nil {
			middleware.ErrorWriter(writer, request, http.StatusUnauthorized, "unauthorized", "errors.unauthorized")
			return
		}
		next.ServeHTTP(writer, request)
	})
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
		if err == nil && route.Operation != nil && route.Operation.RequestBody == nil && request.ContentLength > 0 {
			middleware.ErrorWriter(writer, request, http.StatusBadRequest, "invalid_request", "errors.invalidRequest")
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
	middleware.ErrorWriter(writer, request, http.StatusBadRequest, "invalid_request", "errors.invalidRequest")
}

func writeInvalidRequest(writer http.ResponseWriter, request *http.Request, _ error) {
	middleware.ErrorWriter(writer, request, http.StatusBadRequest, "invalid_request", "errors.invalidRequest")
}

func writeInternalError(writer http.ResponseWriter, request *http.Request, _ error) {
	middleware.ErrorWriter(writer, request, http.StatusInternalServerError, "internal_error", "errors.internalError")
}
