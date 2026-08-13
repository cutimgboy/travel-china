package httpsecurity

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestSecurityAppliesAnonymousAndProtectedPoliciesInOrder(t *testing.T) {
	t.Parallel()
	fixture := newSecurityFixture(t)
	tests := map[string]struct {
		operation Operation
		method    string
		body      io.Reader
		configure func(*http.Request)
		wantKind  FailureKind
		wantCalls int
	}{
		"anonymous needs exact source":               {operation: Operation{ID: "login", Anonymous: true, AuthenticationJSON: true}, method: http.MethodPost, body: strings.NewReader(`{"email":"admin@example.com"}`), configure: func(r *http.Request) { r.Header.Set("Content-Type", "application/json") }, wantKind: FailureOrigin},
		"anonymous skips Session and CSRF":           {operation: Operation{ID: "login", Anonymous: true, AuthenticationJSON: true}, method: http.MethodPost, body: strings.NewReader(`{"email":"admin@example.com"}`), configure: fixture.validUnsafe},
		"protected resolves safe request":            {operation: Operation{ID: "getAdminSession"}, method: http.MethodGet, configure: fixture.validCookie, wantCalls: 1},
		"protected rejects missing Session":          {operation: Operation{ID: "getAdminSession"}, method: http.MethodGet, wantKind: FailureSession},
		"protected unsafe needs CSRF after resolve":  {operation: Operation{ID: "revokeAllAdminSessions"}, method: http.MethodDelete, configure: func(r *http.Request) { fixture.validUnsafe(r); fixture.validCookie(r) }, wantKind: FailureOrigin, wantCalls: 1},
		"protected unsafe accepts bearer-bound CSRF": {operation: Operation{ID: "revokeAllAdminSessions"}, method: http.MethodDelete, configure: fixture.validProtectedUnsafe, wantCalls: 1},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			fixture.authorization.resolveCalls = 0
			request := httptest.NewRequest(testCase.method, "https://admin.example.com/api/admin/v1/auth", testCase.body)
			request.Host = "admin.example.com"
			if testCase.configure != nil {
				testCase.configure(request)
			}
			err := fixture.security.Secure(request, testCase.operation)
			if testCase.wantKind == "" {
				if err != nil {
					t.Fatalf("Secure error = %v", err)
				}
			} else if !IsFailure(err, testCase.wantKind) {
				t.Fatalf("Secure error = %v, want %s", err, testCase.wantKind)
			}
			if fixture.authorization.resolveCalls != testCase.wantCalls {
				t.Fatalf("Resolve calls = %d, want %d", fixture.authorization.resolveCalls, testCase.wantCalls)
			}
			if testCase.wantCalls > 0 && err == nil {
				if _, ok := FromContext(request.Context()); !ok {
					t.Fatal("private security context missing")
				}
			}
		})
	}
}

func TestSecurityRequiresJSONAndCapsContentLengthAndStreamBeforeDecode(t *testing.T) {
	t.Parallel()
	fixture := newSecurityFixture(t)
	tests := map[string]struct {
		contentType   string
		body          string
		contentLength int64
		wantKind      FailureKind
		readOversize  bool
	}{
		"missing media type":  {body: `{}`, wantKind: FailureRequest},
		"wrong media type":    {contentType: "text/plain", body: `{}`, wantKind: FailureRequest},
		"parameters accepted": {contentType: "application/json; charset=utf-8", body: `{}`},
		"declared oversize":   {contentType: "application/json", body: `{}`, contentLength: AuthenticationJSONLimit + 1, wantKind: FailureRequest},
		"streamed oversize":   {contentType: "application/json", body: strings.Repeat("x", int(AuthenticationJSONLimit+1)), contentLength: -1, readOversize: true},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "https://admin.example.com/api/admin/v1/auth/login", strings.NewReader(testCase.body))
			request.Host = "admin.example.com"
			request.ContentLength = testCase.contentLength
			request.Header.Set("Origin", "https://admin.example.com")
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			if testCase.contentType != "" {
				request.Header.Set("Content-Type", testCase.contentType)
			}
			err := fixture.security.Secure(request, Operation{ID: "login", Anonymous: true, AuthenticationJSON: true})
			if !testCase.readOversize {
				if testCase.wantKind == "" && err != nil || testCase.wantKind != "" && !IsFailure(err, testCase.wantKind) {
					t.Fatalf("Secure error = %v, wantKind=%s", err, testCase.wantKind)
				}
				return
			}
			if err != nil {
				t.Fatalf("Secure pre-read error = %v", err)
			}
			if _, err := io.ReadAll(request.Body); err == nil {
				t.Fatal("streamed oversized body was readable without a limit error")
			}
		})
	}
}

func TestSecurityRejectsSecureCookieWithNonHTTPSOrigin(t *testing.T) {
	t.Parallel()
	policy, _ := NewCookiePolicy(EnvironmentProduction, TransportHTTPS)
	csrf, _ := NewCSRF([]byte(strings.Repeat("c", 32)))
	if _, err := New(Config{PublicOrigin: "http://admin.example.com", Cookie: policy, CSRF: csrf, Authorization: &fakeAuthorization{}}); err == nil {
		t.Fatal("secure production Cookie accepted an HTTP public origin")
	}
}

type fakeAuthorization struct {
	principal    domain.AdminPrincipal
	session      app.SessionView
	resolveCalls int
}

func (f *fakeAuthorization) Resolve(context.Context, secret.SessionToken, app.RequestMetadata) (domain.AdminPrincipal, app.SessionView, error) {
	f.resolveCalls++
	return f.principal, f.session, nil
}
func (*fakeAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, app.RequestMetadata) error {
	return nil
}

type securityFixture struct {
	security      *Security
	policy        CookiePolicy
	csrf          *CSRF
	token         secret.SessionToken
	authorization *fakeAuthorization
}

func newSecurityFixture(t *testing.T) securityFixture {
	t.Helper()
	policy, _ := NewCookiePolicy(EnvironmentTest, TransportHTTP)
	csrf, _ := NewCSRF([]byte(strings.Repeat("c", 32)))
	token, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("t", secret.TokenBytes)))
	catalog, _ := domain.DefaultPermissionCatalog()
	principal, _ := domain.NewAdminPrincipal(uuid.MustParse("10000000-0000-0000-0000-000000000001"), "Operator", uuid.MustParse("20000000-0000-0000-0000-000000000001"), 1, []domain.RoleGrant{{ID: uuid.MustParse("30000000-0000-0000-0000-000000000001"), Code: domain.DefaultAdministratorRoleCode, Kind: domain.RoleDefaultAdministrator, Status: domain.RoleActive, Permissions: []domain.PermissionCode{domain.PermissionPOIRead}}}, catalog)
	authorization := &fakeAuthorization{principal: principal, session: app.SessionView{ID: principal.SessionID, IdleExpiresAt: time.Now().Add(time.Hour), AbsoluteExpiresAt: time.Now().Add(2 * time.Hour)}}
	security, err := New(Config{PublicOrigin: "https://admin.example.com", Cookie: policy, CSRF: csrf, Authorization: authorization})
	if err != nil {
		t.Fatal(err)
	}
	return securityFixture{security: security, policy: policy, csrf: csrf, token: token, authorization: authorization}
}

func (f securityFixture) validUnsafe(request *http.Request) {
	request.Header.Set("Origin", "https://admin.example.com")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	request.Header.Set("Content-Type", "application/json")
}
func (f securityFixture) validCookie(request *http.Request) {
	request.Header.Set("Cookie", f.policy.Name()+"="+f.token.Expose())
}
func (f securityFixture) validProtectedUnsafe(request *http.Request) {
	f.validUnsafe(request)
	f.validCookie(request)
	request.Header.Set("X-CSRF-Token", f.csrf.Issue(f.token))
}
