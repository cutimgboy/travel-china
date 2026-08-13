package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/observability"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestPrincipalAuthorizerUsesPrivatePrincipalAndFourPermissionCodes(t *testing.T) {
	t.Parallel()
	for _, permission := range []domain.PermissionCode{domain.PermissionPOIRead, domain.PermissionPOIWrite, domain.PermissionPOIPublish, domain.PermissionPOIImport} {
		t.Run(string(permission), func(t *testing.T) {
			fixture := permissionFixture(t, permission)
			actor, err := fixture.authorizer.Authorize(fixture.ctx, permission)
			if err != nil || actor.ID != fixture.principal.AdminID || actor.Name != fixture.principal.DisplayName {
				t.Fatalf("actor/error = %#v/%v", actor, err)
			}
			for _, denied := range []domain.PermissionCode{domain.PermissionPOIRead, domain.PermissionPOIWrite, domain.PermissionPOIPublish, domain.PermissionPOIImport} {
				if denied == permission {
					continue
				}
				if _, err := fixture.authorizer.Authorize(fixture.ctx, denied); !errors.Is(err, ErrPermissionDenied) {
					t.Fatalf("permission %s error = %v", denied, err)
				}
			}
			if fixture.authorization.deniedCalls != 3 {
				t.Fatalf("RecordDenied calls = %d", fixture.authorization.deniedCalls)
			}
		})
	}
}

func TestPrincipalAuthorizerRejectsForgedContextAndEventFailureKeepsDenied(t *testing.T) {
	t.Parallel()
	fixture := permissionFixture(t, domain.PermissionPOIRead)
	if _, err := fixture.authorizer.Authorize(context.Background(), domain.PermissionPOIRead); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("forged/empty context error = %v", err)
	}
	fixture.authorization.deniedErr = errors.New("event store unavailable")
	fixture.authorizer.observer = &authorizationObserver{}
	if _, err := fixture.authorizer.Authorize(fixture.ctx, domain.PermissionPOIWrite); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("event failure changed decision: %v", err)
	}
	observer := fixture.authorizer.observer.(*authorizationObserver)
	if len(observer.results) != 2 || observer.results[0] != observability.ResultUnexpected || observer.reasons[0] != observability.ReasonEventFailure || observer.results[1] != observability.ResultDenied {
		t.Fatalf("observer result/reasons = %v/%v", observer.results, observer.reasons)
	}
}

type authorizationObserver struct {
	results []observability.Result
	reasons []observability.Reason
}

func (o *authorizationObserver) ObserveAuthorization(_ context.Context, result observability.Result, reason observability.Reason, _ domain.PermissionCode, _ time.Duration) {
	o.results = append(o.results, result)
	o.reasons = append(o.reasons, reason)
}

type permissionAuthorization struct {
	deniedCalls int
	deniedErr   error
}

func (*permissionAuthorization) Resolve(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	panic("not called")
}
func (a *permissionAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, identityapp.RequestMetadata) error {
	a.deniedCalls++
	return a.deniedErr
}

type permissionAuthorizerFixture struct {
	authorizer    *PrincipalAuthorizer
	authorization *permissionAuthorization
	principal     domain.AdminPrincipal
	ctx           context.Context
}

func permissionFixture(t *testing.T, permission domain.PermissionCode) permissionAuthorizerFixture {
	t.Helper()
	catalog, _ := domain.DefaultPermissionCatalog()
	principal, _ := domain.NewAdminPrincipal(uuid.MustParse("10000000-0000-0000-0000-000000000001"), "Operator", uuid.MustParse("20000000-0000-0000-0000-000000000001"), 1, []domain.RoleGrant{{ID: uuid.MustParse("30000000-0000-0000-0000-000000000001"), Code: "custom", Kind: domain.RoleCustom, Status: domain.RoleActive, Permissions: []domain.PermissionCode{permission}}}, catalog)
	authorization := &permissionAuthorization{}
	authorizer, err := NewPrincipalAuthorizer(authorization, nil)
	if err != nil {
		t.Fatal(err)
	}
	policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte("cccccccccccccccccccccccccccccccc"))
	token, _ := secret.GenerateSessionToken(&repeatReader{value: 's'})
	boundary, _ := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: staticAuthorization{principal: principal}, Metadata: func(*http.Request) identityapp.RequestMetadata { return identityapp.RequestMetadata{RequestID: "req"} }})
	request := httptest.NewRequest(http.MethodGet, "http://admin.test/api/admin/v1/pois", nil)
	request.Host = "admin.test"
	request.Header.Set("Cookie", policy.Name()+"="+token.Expose())
	if err := boundary.Secure(request, httpsecurity.Operation{ID: "listAdminPois"}); err != nil {
		t.Fatal(err)
	}
	return permissionAuthorizerFixture{authorizer: authorizer, authorization: authorization, principal: principal, ctx: request.Context()}
}

type staticAuthorization struct{ principal domain.AdminPrincipal }

func (a staticAuthorization) Resolve(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	return a.principal, identityapp.SessionView{ID: a.principal.SessionID, IdleExpiresAt: time.Now().Add(time.Hour), AbsoluteExpiresAt: time.Now().Add(2 * time.Hour)}, nil
}
func (staticAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, identityapp.RequestMetadata) error {
	return nil
}

type repeatReader struct{ value byte }

func (r *repeatReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.value
	}
	return len(p), nil
}
