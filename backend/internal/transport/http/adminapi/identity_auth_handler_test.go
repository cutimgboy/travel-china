package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestIdentityAuthHandlerLoginSetsCookieAndReturnsPrivatePrincipalCSRF(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	password := "correct horse battery staple"
	response, err := fixture.handler.Login(context.Background(), generated.LoginRequestObject{Body: &generated.LoginRequest{Email: "admin@example.com", Password: &password}})
	if err != nil {
		t.Fatal(err)
	}
	success, ok := response.(generated.Login200JSONResponse)
	if !ok {
		t.Fatalf("response = %T", response)
	}
	if success.Headers.SetCookie == nil || *success.Headers.SetCookie != fixture.cookie.SetHeader(fixture.token) {
		t.Fatalf("Set-Cookie = %#v", success.Headers.SetCookie)
	}
	if success.Body.Admin.Id != fixture.principal.AdminID || success.Body.Admin.DisplayName != fixture.principal.DisplayName || success.Body.Admin.AuthVersion != fixture.principal.AuthVersion || success.Body.CsrfToken != fixture.csrf.Issue(fixture.token) {
		t.Fatalf("session body = %#v", success.Body)
	}
	if fixture.authentication.loginCommand.Password.Expose() != password || fixture.authentication.loginCommand.Email != "admin@example.com" {
		t.Fatalf("login command = %#v", fixture.authentication.loginCommand)
	}
}

func TestIdentityAuthHandlerCurrentAndListSessionsUsePrivateContext(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	ctx := fixture.securityContext()
	current, err := fixture.handler.GetAdminSession(ctx, generated.GetAdminSessionRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	view, ok := current.(generated.GetAdminSession200JSONResponse)
	if !ok || view.SessionId != fixture.principal.SessionID || view.CsrfToken != fixture.csrf.Issue(fixture.token) {
		t.Fatalf("current Session = %#v", current)
	}
	listed, err := fixture.handler.ListAdminSessions(ctx, generated.ListAdminSessionsRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	page, ok := listed.(generated.ListAdminSessions200JSONResponse)
	if !ok || len(page.Items) != 2 || !page.Items[0].Current || page.Items[1].Current {
		t.Fatalf("Session page = %#v", listed)
	}
}

// This catches ListAdminSessions returning every Session, repeating page
// boundaries, or accepting forged/cross-administrator cursors.
func TestIdentityAuthHandlerPaginatesOwnSessionsWithBoundSignedCursor(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	third := identityapp.SessionView{ID: uuid.MustParse("20000000-0000-0000-0000-000000000003"), LastSeenAt: fixture.sessions[1].LastSeenAt.Add(-time.Minute), IdleExpiresAt: fixture.sessions[1].IdleExpiresAt, AbsoluteExpiresAt: fixture.sessions[1].AbsoluteExpiresAt}
	fixture.authentication.sessions = append(fixture.authentication.sessions, third)
	limit := generated.Limit(1)

	firstResponse, err := fixture.handler.ListAdminSessions(fixture.securityContext(), generated.ListAdminSessionsRequestObject{Params: generated.ListAdminSessionsParams{Limit: &limit}})
	if err != nil {
		t.Fatal(err)
	}
	first := firstResponse.(generated.ListAdminSessions200JSONResponse)
	if len(first.Items) != 1 || first.NextCursor == nil || first.Limit != 1 {
		t.Fatalf("first page = %#v", first)
	}
	// The cursor keyset must remain usable if its boundary Session is revoked
	// between requests; it must not depend on finding that row again.
	fixture.authentication.sessions = fixture.authentication.sessions[1:]
	cursor := generated.Cursor(*first.NextCursor)
	secondResponse, err := fixture.handler.ListAdminSessions(fixture.securityContext(), generated.ListAdminSessionsRequestObject{Params: generated.ListAdminSessionsParams{Limit: &limit, Cursor: &cursor}})
	if err != nil {
		t.Fatal(err)
	}
	second := secondResponse.(generated.ListAdminSessions200JSONResponse)
	if len(second.Items) != 1 || second.Items[0].Id == first.Items[0].Id || second.NextCursor == nil {
		t.Fatalf("second page = %#v after %#v", second, first)
	}
	secondCursor := generated.Cursor(*second.NextCursor)
	thirdResponse, err := fixture.handler.ListAdminSessions(fixture.securityContext(), generated.ListAdminSessionsRequestObject{Params: generated.ListAdminSessionsParams{Limit: &limit, Cursor: &secondCursor}})
	if err != nil {
		t.Fatal(err)
	}
	thirdPage := thirdResponse.(generated.ListAdminSessions200JSONResponse)
	if len(thirdPage.Items) != 1 || thirdPage.Items[0].Id == first.Items[0].Id || thirdPage.Items[0].Id == second.Items[0].Id || thirdPage.NextCursor != nil {
		t.Fatalf("third page = %#v", thirdPage)
	}

	for name, value := range map[string]string{
		"tampered":            *first.NextCursor + "x",
		"other administrator": fixture.cursor.Encode(uuid.MustParse("10000000-0000-0000-0000-000000000099"), fixture.sessions[0]),
	} {
		t.Run(name, func(t *testing.T) {
			cursor := generated.Cursor(value)
			response, err := fixture.handler.ListAdminSessions(fixture.securityContext(), generated.ListAdminSessionsRequestObject{Params: generated.ListAdminSessionsParams{Limit: &limit, Cursor: &cursor}})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			if err := response.VisitListAdminSessionsResponse(recorder); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), `"field":"cursor"`) {
				t.Fatalf("invalid cursor response = %d %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestSessionCursorRejectsNoncanonicalEncodings(t *testing.T) {
	codec, err := NewSessionCursorCodec([]byte(strings.Repeat("s", 32)))
	if err != nil {
		t.Fatal(err)
	}
	adminID := uuid.New()
	encoded := codec.Encode(adminID, identityapp.SessionView{ID: uuid.New(), LastSeenAt: time.Now().UTC()})
	parts := strings.SplitN(encoded, ".", 2)
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	last := strings.IndexByte(alphabet, parts[1][len(parts[1])-1])
	if last < 0 || last%4 != 0 {
		t.Fatalf("canonical 32-byte signature ended with unexpected base64 character %q", parts[1][len(parts[1])-1])
	}
	for name, noncanonical := range map[string]string{
		"signature alias":    parts[0] + "." + parts[1][:len(parts[1])-1] + string(alphabet[last+1]),
		"signature padding":  encoded + "=",
		"additional segment": encoded + ".extra",
	} {
		if _, decodeErr := codec.Decode(noncanonical, adminID); decodeErr == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := codec.Decode(encoded, adminID); err != nil {
		t.Fatalf("canonical Session cursor rejected: %v", err)
	}
}

func TestIdentityAuthHandlerClearsOnlyCurrentRevocationAndGlobalCredentialChanges(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	ctx := fixture.securityContext()
	other := fixture.authentication.sessions[1].ID
	otherResponse, _ := fixture.handler.RevokeAdminSession(ctx, generated.RevokeAdminSessionRequestObject{SessionId: other})
	otherSuccess := otherResponse.(generated.RevokeAdminSession200Response)
	if otherSuccess.Headers.SetCookie != nil {
		t.Fatal("revoking another Session cleared current Cookie")
	}
	currentResponse, _ := fixture.handler.RevokeAdminSession(ctx, generated.RevokeAdminSessionRequestObject{SessionId: fixture.principal.SessionID})
	assertClearCookie(t, currentResponse.(generated.RevokeAdminSession200Response).Headers.SetCookie, fixture.cookie.ClearHeader())
	allResponse, _ := fixture.handler.RevokeAllAdminSessions(ctx, generated.RevokeAllAdminSessionsRequestObject{})
	assertClearCookie(t, allResponse.(generated.RevokeAllAdminSessions200Response).Headers.SetCookie, fixture.cookie.ClearHeader())
	currentPassword, newPassword := "current password value", "a new password value"
	changed, _ := fixture.handler.ChangeAdminPassword(ctx, generated.ChangeAdminPasswordRequestObject{Body: &generated.ChangePasswordRequest{CurrentPassword: &currentPassword, NewPassword: &newPassword}})
	assertClearCookie(t, changed.(generated.ChangeAdminPassword200Response).Headers.SetCookie, fixture.cookie.ClearHeader())
}

func TestIdentityAuthHandlerActivationAndResetNeverSetSession(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	token := fixture.oneTime.Expose()
	password := "a sufficiently long password"
	activated, err := fixture.handler.Activate(context.Background(), generated.ActivateRequestObject{Body: &generated.ActivateRequest{Token: &token, Password: &password}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := activated.(generated.Activate200Response); !ok {
		t.Fatalf("Activate response = %T", activated)
	}
	reset, err := fixture.handler.ResetPassword(context.Background(), generated.ResetPasswordRequestObject{Body: &generated.ResetPasswordRequest{Token: &token, Password: &password}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reset.(generated.ResetPassword200Response); !ok {
		t.Fatalf("Reset response = %T", reset)
	}
	if fixture.authentication.activateCommand.Token.Expose() != token || fixture.authentication.resetCommand.Token.Expose() != token {
		t.Fatal("one-time bearer did not reach authentication application")
	}
}

func TestIdentityAuthHandlerMapsStableErrorsAndReportsUnexpectedWithoutSecret(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	password := "never leak this password"
	fixture.authentication.loginErr = &domain.Error{Code: domain.CodeInvalidCredentials}
	response, err := fixture.handler.Login(context.Background(), generated.LoginRequestObject{Body: &generated.LoginRequest{Email: "missing@example.com", Password: &password}})
	if err != nil {
		t.Fatal(err)
	}
	problem := response.(generated.Login401ApplicationProblemPlusJSONResponse)
	if problem.Code != string(domain.CodeInvalidCredentials) || strings.Contains(problem.Code+problem.MessageKey, password) {
		t.Fatalf("problem = %#v", problem)
	}
	fixture.authentication.loginErr = errors.New("database unavailable for secret marker")
	response, err = fixture.handler.Login(context.Background(), generated.LoginRequestObject{Body: &generated.LoginRequest{Email: "missing@example.com", Password: &password}})
	if response != nil || err == nil {
		t.Fatalf("unexpected response/error = %T/%v", response, err)
	}
}

// This catches revocation/expiry between the HTTP boundary Resolve and the
// protected strict operation being surfaced as a 500 without deleting Cookie.
func TestIdentityAuthHandlerMapsProtectedSessionRaceToClearing401Visitors(t *testing.T) {
	t.Parallel()
	for name, invoke := range map[string]func(identityAuthFixture) (int, string, string, error){
		"current": func(f identityAuthFixture) (int, string, string, error) {
			f.authentication.currentErr = &domain.Error{Code: domain.CodeSessionInvalid}
			response, err := f.handler.GetAdminSession(f.securityContext(), generated.GetAdminSessionRequestObject{})
			if err != nil {
				return 0, "", "", err
			}
			recorder := httptest.NewRecorder()
			err = response.VisitGetAdminSessionResponse(recorder)
			return recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String(), err
		},
		"list": func(f identityAuthFixture) (int, string, string, error) {
			f.authentication.listErr = &domain.Error{Code: domain.CodeSessionInvalid}
			response, err := f.handler.ListAdminSessions(f.securityContext(), generated.ListAdminSessionsRequestObject{})
			if err != nil {
				return 0, "", "", err
			}
			recorder := httptest.NewRecorder()
			err = response.VisitListAdminSessionsResponse(recorder)
			return recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String(), err
		},
		"revoke": func(f identityAuthFixture) (int, string, string, error) {
			f.authentication.revokeErr = &domain.Error{Code: domain.CodeSessionInvalid}
			response, err := f.handler.RevokeAdminSession(f.securityContext(), generated.RevokeAdminSessionRequestObject{SessionId: f.sessions[1].ID})
			if err != nil {
				return 0, "", "", err
			}
			recorder := httptest.NewRecorder()
			err = response.VisitRevokeAdminSessionResponse(recorder)
			return recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String(), err
		},
		"revoke all": func(f identityAuthFixture) (int, string, string, error) {
			f.authentication.revokeAllErr = &domain.Error{Code: domain.CodeSessionInvalid}
			response, err := f.handler.RevokeAllAdminSessions(f.securityContext(), generated.RevokeAllAdminSessionsRequestObject{})
			if err != nil {
				return 0, "", "", err
			}
			recorder := httptest.NewRecorder()
			err = response.VisitRevokeAllAdminSessionsResponse(recorder)
			return recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String(), err
		},
		"change password": func(f identityAuthFixture) (int, string, string, error) {
			f.authentication.changeErr = &domain.Error{Code: domain.CodeSessionInvalid}
			current, next := "current password value", "a new password value"
			response, err := f.handler.ChangeAdminPassword(f.securityContext(), generated.ChangeAdminPasswordRequestObject{Body: &generated.ChangePasswordRequest{CurrentPassword: &current, NewPassword: &next}})
			if err != nil {
				return 0, "", "", err
			}
			recorder := httptest.NewRecorder()
			err = response.VisitChangeAdminPasswordResponse(recorder)
			return recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String(), err
		},
	} {
		t.Run(name, func(t *testing.T) {
			fixture := newIdentityAuthFixture(t)
			status, cookie, body, err := invoke(fixture)
			if err != nil {
				t.Fatalf("strict response visitor: %v", err)
			}
			if status != http.StatusUnauthorized || cookie != fixture.cookie.ClearHeader() {
				t.Fatalf("status/Cookie = %d/%q, want 401/%q; body=%s", status, cookie, fixture.cookie.ClearHeader(), body)
			}
			if !strings.Contains(body, `"code":"SESSION_INVALID"`) {
				t.Fatalf("problem body = %s", body)
			}
		})
	}
}

func TestRequestMetadataUsesTrustedContextAndBoundsUserAgent(t *testing.T) {
	t.Parallel()
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/auth/login", nil)
	request.Header.Set("User-Agent", strings.Repeat("u", 1000))
	request.Header.Set("X-Forwarded-For", "203.0.113.99")
	metadata := RequestMetadata(request)
	if metadata.UserAgent == "" || len(metadata.UserAgent) > 512 || metadata.ClientIP.IsValid() || metadata.RequestID != "" {
		t.Fatalf("metadata = %#v", metadata)
	}
}

func TestHandlerCanInstallRealAuthWhileManagementRemainsUnavailable(t *testing.T) {
	t.Parallel()
	fixture := newIdentityAuthFixture(t)
	handler := NewHandlerWithIdentityAuth(failingApplication{}, nil, fixture.handler)
	password := "correct horse battery staple"
	response, err := handler.Login(context.Background(), generated.LoginRequestObject{Body: &generated.LoginRequest{Email: "admin@example.com", Password: &password}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(generated.Login200JSONResponse); !ok {
		t.Fatalf("Login response = %T", response)
	}
	management, err := handler.ListAdmins(context.Background(), generated.ListAdminsRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	problem, ok := management.(generated.ListAdmins503ApplicationProblemPlusJSONResponse)
	if !ok || problem.Code != "IDENTITY_UNAVAILABLE" {
		t.Fatalf("management response = %#v", management)
	}
}

func assertClearCookie(t *testing.T, value *string, want string) {
	t.Helper()
	if value == nil || *value != want {
		t.Fatalf("clear Cookie = %#v, want %q", value, want)
	}
}

type fakeAuthentication struct {
	grant           identityapp.SessionGrant
	principal       domain.AdminPrincipal
	sessions        []identityapp.SessionView
	loginErr        error
	currentErr      error
	listErr         error
	revokeErr       error
	revokeAllErr    error
	changeErr       error
	loginCommand    identityapp.LoginCommand
	activateCommand identityapp.ActivateCommand
	resetCommand    identityapp.ResetPasswordCommand
}

func (f *fakeAuthentication) Login(_ context.Context, command identityapp.LoginCommand) (identityapp.SessionGrant, error) {
	f.loginCommand = command
	return f.grant, f.loginErr
}
func (f *fakeAuthentication) ResolveSession(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	return f.principal, f.sessions[0], nil
}
func (f *fakeAuthentication) CurrentSession(context.Context, domain.AdminPrincipal) (identityapp.SessionView, error) {
	return f.sessions[0], f.currentErr
}
func (f *fakeAuthentication) ListOwnSessions(context.Context, domain.AdminPrincipal) ([]identityapp.SessionView, error) {
	return append([]identityapp.SessionView(nil), f.sessions...), f.listErr
}
func (f *fakeAuthentication) RevokeOwnSession(_ context.Context, principal domain.AdminPrincipal, id uuid.UUID, _ identityapp.RequestMetadata) (identityapp.RevokeResult, error) {
	return identityapp.RevokeResult{Revoked: true, Current: principal.SessionID == id}, f.revokeErr
}
func (f *fakeAuthentication) RevokeAllOwnSessions(context.Context, domain.AdminPrincipal, identityapp.RequestMetadata) error {
	return f.revokeAllErr
}
func (f *fakeAuthentication) ChangePassword(context.Context, domain.AdminPrincipal, identityapp.ChangePasswordCommand) error {
	return f.changeErr
}
func (f *fakeAuthentication) Activate(_ context.Context, command identityapp.ActivateCommand) error {
	f.activateCommand = command
	return nil
}
func (f *fakeAuthentication) ResetPassword(_ context.Context, command identityapp.ResetPasswordCommand) error {
	f.resetCommand = command
	return nil
}

type identityAuthFixture struct {
	handler        *IdentityAuthHandler
	authentication *fakeAuthentication
	security       *httpsecurity.Security
	cookie         httpsecurity.CookiePolicy
	csrf           *httpsecurity.CSRF
	cursor         *SessionCursorCodec
	token          secret.SessionToken
	oneTime        secret.OneTimeToken
	principal      domain.AdminPrincipal
	sessions       []identityapp.SessionView
}

func newIdentityAuthFixture(t *testing.T) identityAuthFixture {
	t.Helper()
	cookie, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte(strings.Repeat("c", 32)))
	token, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("s", secret.TokenBytes)))
	key, _ := secret.NewKey(1, []byte(strings.Repeat("o", 32)))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, strings.NewReader(strings.Repeat("t", secret.TokenBytes)))
	oneTime, _ := codec.Issue("activation", "admin")
	catalog, _ := domain.DefaultPermissionCatalog()
	principal, _ := domain.NewAdminPrincipal(uuid.MustParse("10000000-0000-0000-0000-000000000001"), "Operator", uuid.MustParse("20000000-0000-0000-0000-000000000001"), 7, []domain.RoleGrant{{ID: uuid.MustParse("30000000-0000-0000-0000-000000000001"), Code: "content_editor", Kind: domain.RoleCustom, Status: domain.RoleActive, Permissions: []domain.PermissionCode{domain.PermissionPOIRead, domain.PermissionPOIWrite}}}, catalog)
	now := time.Unix(1000, 0).UTC()
	sessions := []identityapp.SessionView{{ID: principal.SessionID, Current: true, CreatedAt: now, LastSeenAt: now.Add(2 * time.Minute), IdleExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(2 * time.Hour)}, {ID: uuid.MustParse("20000000-0000-0000-0000-000000000002"), CreatedAt: now, LastSeenAt: now.Add(time.Minute), IdleExpiresAt: now.Add(time.Hour), AbsoluteExpiresAt: now.Add(2 * time.Hour)}}
	authentication := &fakeAuthentication{grant: identityapp.SessionGrant{Token: token, Session: sessions[0]}, principal: principal, sessions: sessions}
	cursorCodec, err := NewSessionCursorCodec([]byte(strings.Repeat("p", 32)))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewIdentityAuthHandler(authentication, cookie, csrf, cursorCodec)
	if err != nil {
		t.Fatal(err)
	}
	security, err := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: cookie, CSRF: csrf, Authorization: fixtureAuthorization{principal: principal, session: sessions[0]}})
	if err != nil {
		t.Fatal(err)
	}
	return identityAuthFixture{handler: handler, authentication: authentication, security: security, cookie: cookie, csrf: csrf, cursor: cursorCodec, token: token, oneTime: oneTime, principal: principal, sessions: sessions}
}

func (f identityAuthFixture) securityContext() context.Context {
	request := httptest.NewRequest(http.MethodGet, "http://admin.test/api/admin/v1/auth/session", nil)
	request.Host = "admin.test"
	request.Header.Set("Cookie", f.cookie.Name()+"="+f.token.Expose())
	if err := f.security.Secure(request, httpsecurity.Operation{ID: "getAdminSession"}); err != nil {
		panic(err)
	}
	return request.Context()
}

type fixtureAuthorization struct {
	principal domain.AdminPrincipal
	session   identityapp.SessionView
}

func (f fixtureAuthorization) Resolve(context.Context, secret.SessionToken, identityapp.RequestMetadata) (domain.AdminPrincipal, identityapp.SessionView, error) {
	return f.principal, f.session, nil
}
func (fixtureAuthorization) RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, identityapp.RequestMetadata) error {
	return nil
}
