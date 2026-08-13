package httpsecurity

import (
	"errors"
	"mime"
	"net/http"

	"github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
)

const AuthenticationJSONLimit int64 = 16 << 10

type FailureKind string

const (
	FailureSession  FailureKind = "session"
	FailureOrigin   FailureKind = "origin"
	FailureRequest  FailureKind = "request"
	FailureInternal FailureKind = "internal"
)

type Failure struct {
	Kind  FailureKind
	Cause error
}

func (f *Failure) Error() string { return "admin HTTP security rejected request" }
func (f *Failure) Unwrap() error { return f.Cause }

func IsFailure(err error, kind FailureKind) bool {
	var failure *Failure
	return errors.As(err, &failure) && failure.Kind == kind
}

type Operation struct {
	ID                 string
	Anonymous          bool
	AuthenticationJSON bool
}

type MetadataFunc func(*http.Request) app.RequestMetadata

type Config struct {
	PublicOrigin  string
	Cookie        CookiePolicy
	CSRF          *CSRF
	Authorization app.Authorization
	Metadata      MetadataFunc
}

type Security struct {
	source        SourceValidator
	cookie        CookiePolicy
	csrf          *CSRF
	authorization app.Authorization
	metadata      MetadataFunc
}

func New(config Config) (*Security, error) {
	source, err := NewSourceValidator(config.PublicOrigin)
	if err != nil || config.Cookie.Name() == "" || config.CSRF == nil || config.Authorization == nil || config.Cookie.Secure() && source.Scheme() != "https" {
		return nil, errors.New("invalid admin HTTP security configuration")
	}
	metadata := config.Metadata
	if metadata == nil {
		metadata = func(*http.Request) app.RequestMetadata { return app.RequestMetadata{} }
	}
	return &Security{source: source, cookie: config.Cookie, csrf: config.CSRF, authorization: config.Authorization, metadata: metadata}, nil
}

func (s *Security) ClearCookieHeader() string { return s.cookie.ClearHeader() }

func (s *Security) Secure(request *http.Request, operation Operation) error {
	if err := s.source.Validate(request); err != nil {
		return &Failure{Kind: FailureOrigin}
	}
	if operation.AuthenticationJSON {
		mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" || request.ContentLength > AuthenticationJSONLimit {
			return &Failure{Kind: FailureRequest}
		}
		request.Body = http.MaxBytesReader(nil, request.Body, AuthenticationJSONLimit)
	}
	if operation.Anonymous {
		*request = *request.WithContext(withContext(request.Context(), Context{Metadata: s.metadata(request)}))
		return nil
	}
	bearer, err := s.cookie.Read(request)
	if err != nil {
		return &Failure{Kind: FailureSession}
	}
	metadata := s.metadata(request)
	principal, session, err := s.authorization.Resolve(request.Context(), bearer, metadata)
	if err != nil {
		if domain.IsCode(err, domain.CodeSessionInvalid) {
			return &Failure{Kind: FailureSession}
		}
		return &Failure{Kind: FailureInternal, Cause: err}
	}
	*request = *request.WithContext(withContext(request.Context(), Context{Principal: principal, Session: session, Bearer: bearer, Metadata: metadata}))
	if !safeMethod(request.Method) && !s.csrf.Verify(bearer, request.Header.Get("X-CSRF-Token")) {
		return &Failure{Kind: FailureOrigin}
	}
	return nil
}
