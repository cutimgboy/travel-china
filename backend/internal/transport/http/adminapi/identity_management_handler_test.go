package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestIdentityManagementHandlerDenialMakesZeroAdministrationCalls(t *testing.T) {
	application := &managementAppStub{}
	handler, err := NewIdentityManagementHandler(application, DenyAllAdminAuthorizer{}, mustManagementCursor(t))
	if err != nil {
		t.Fatal(err)
	}
	response, err := handler.ListAdmins(context.Background(), generated.ListAdminsRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(generated.ListAdmins401ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("response=%T", response)
	}
	if application.calls != 0 {
		t.Fatalf("application calls=%d", application.calls)
	}
}

func TestManagementCursorRejectsCrossPrincipalAndCollectionReplay(t *testing.T) {
	codec := mustManagementCursor(t)
	first := uuid.New()
	second := uuid.New()
	encoded, err := codec.Encode(first, "admins", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = codec.Decode(encoded, second, "admins"); err == nil {
		t.Fatal("cross-principal cursor accepted")
	}
	if _, err = codec.Decode(encoded, first, "roles"); err == nil {
		t.Fatal("cross-collection cursor accepted")
	}
}

func TestManagementCursorRejectsNoncanonicalSignatureEncoding(t *testing.T) {
	codec := mustManagementCursor(t)
	principal := uuid.New()
	encoded, err := codec.Encode(principal, "permissions", "content.poi.read")
	if err != nil {
		t.Fatal(err)
	}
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
		if decoded, decodeErr := codec.Decode(noncanonical, principal, "permissions"); decodeErr == nil {
			t.Errorf("%s accepted as %q", name, decoded)
		}
	}
	if decoded, err := codec.Decode(encoded, principal, "permissions"); err != nil || decoded != "content.poi.read" {
		t.Fatalf("canonical cursor rejected: decoded=%q err=%v", decoded, err)
	}
}

func TestIdentityManagementHandlerExactPermissionMatrix(t *testing.T) {
	app := &managementAppStub{}
	authorizer := &recordingAuthorizer{}
	handler, err := NewIdentityManagementHandler(app, authorizer, mustManagementCursor(t))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		want domain.PermissionCode
		call func()
	}{
		{"admin list", domain.PermissionAdminRead, func() { _, _ = handler.ListAdmins(context.Background(), generated.ListAdminsRequestObject{}) }},
		{"admin get", domain.PermissionAdminRead, func() { _, _ = handler.GetAdmin(context.Background(), generated.GetAdminRequestObject{}) }},
		{"admin create", domain.PermissionAdminManage, func() { _, _ = handler.CreateAdmin(context.Background(), generated.CreateAdminRequestObject{}) }},
		{"admin update", domain.PermissionAdminManage, func() { _, _ = handler.UpdateAdmin(context.Background(), generated.UpdateAdminRequestObject{}) }},
		{"admin roles", domain.PermissionRBACManage, func() {
			_, _ = handler.ReplaceAdminRoles(context.Background(), generated.ReplaceAdminRolesRequestObject{})
		}},
		{"admin disable", domain.PermissionAdminManage, func() { _, _ = handler.DisableAdmin(context.Background(), generated.DisableAdminRequestObject{}) }},
		{"admin enable", domain.PermissionAdminManage, func() { _, _ = handler.EnableAdmin(context.Background(), generated.EnableAdminRequestObject{}) }},
		{"admin invitation", domain.PermissionAdminManage, func() {
			_, _ = handler.CreateAdminInvitation(context.Background(), generated.CreateAdminInvitationRequestObject{})
		}},
		{"admin password reset", domain.PermissionAdminManage, func() {
			_, _ = handler.CreateAdminPasswordReset(context.Background(), generated.CreateAdminPasswordResetRequestObject{})
		}},
		{"permission list", domain.PermissionRBACRead, func() { _, _ = handler.ListPermissions(context.Background(), generated.ListPermissionsRequestObject{}) }},
		{"role list", domain.PermissionRBACRead, func() { _, _ = handler.ListRoles(context.Background(), generated.ListRolesRequestObject{}) }},
		{"role get", domain.PermissionRBACRead, func() { _, _ = handler.GetRole(context.Background(), generated.GetRoleRequestObject{}) }},
		{"role create", domain.PermissionRBACManage, func() { _, _ = handler.CreateRole(context.Background(), generated.CreateRoleRequestObject{}) }},
		{"role update", domain.PermissionRBACManage, func() { _, _ = handler.UpdateRole(context.Background(), generated.UpdateRoleRequestObject{}) }},
		{"role permissions", domain.PermissionRBACManage, func() {
			_, _ = handler.ReplaceRolePermissions(context.Background(), generated.ReplaceRolePermissionsRequestObject{})
		}},
		{"role disable", domain.PermissionRBACManage, func() { _, _ = handler.DisableRole(context.Background(), generated.DisableRoleRequestObject{}) }},
		{"role enable", domain.PermissionRBACManage, func() { _, _ = handler.EnableRole(context.Background(), generated.EnableRoleRequestObject{}) }},
	}
	for _, tc := range cases {
		authorizer.last = ""
		beforeCalls := app.calls
		tc.call()
		if authorizer.last != tc.want {
			t.Fatalf("%s permission=%s want=%s", tc.name, authorizer.last, tc.want)
		}
		if app.calls != beforeCalls {
			t.Fatalf("%s reached application without permission: calls=%d want=%d", tc.name, app.calls, beforeCalls)
		}
	}
}

func TestIdentityManagementUnknownErrorsReturnCausePreservingUnavailableForAllOperations(t *testing.T) {
	cause := errors.New("private database failure")
	fixture := managementPermissionFixture(t)
	app := &managementAppStub{err: cause}
	handler, err := NewIdentityManagementHandler(app, fixture.authorizer, mustManagementCursor(t))
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	cases := []struct {
		name string
		call func() error
	}{
		{"list admins", func() error { _, e := handler.ListAdmins(fixture.ctx, generated.ListAdminsRequestObject{}); return e }},
		{"get admin", func() error {
			_, e := handler.GetAdmin(fixture.ctx, generated.GetAdminRequestObject{AdminId: id})
			return e
		}},
		{"create admin", func() error {
			_, e := handler.CreateAdmin(fixture.ctx, generated.CreateAdminRequestObject{Body: &generated.CreateAdminRequest{Email: "new@example.test", DisplayName: "New", RoleIds: []uuid.UUID{}}})
			return e
		}},
		{"update admin", func() error {
			_, e := handler.UpdateAdmin(fixture.ctx, generated.UpdateAdminRequestObject{AdminId: id, Body: &generated.UpdateAdminRequest{DisplayName: "New", Locale: "zh-CN", Note: "", Version: 1}})
			return e
		}},
		{"replace admin roles", func() error {
			_, e := handler.ReplaceAdminRoles(fixture.ctx, generated.ReplaceAdminRolesRequestObject{AdminId: id, Body: &generated.ReplaceAdminRolesRequest{RoleIds: []uuid.UUID{}, Version: 1}})
			return e
		}},
		{"disable admin", func() error {
			_, e := handler.DisableAdmin(fixture.ctx, generated.DisableAdminRequestObject{AdminId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
		{"enable admin", func() error {
			_, e := handler.EnableAdmin(fixture.ctx, generated.EnableAdminRequestObject{AdminId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
		{"invitation", func() error {
			_, e := handler.CreateAdminInvitation(fixture.ctx, generated.CreateAdminInvitationRequestObject{AdminId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
		{"password reset", func() error {
			_, e := handler.CreateAdminPasswordReset(fixture.ctx, generated.CreateAdminPasswordResetRequestObject{AdminId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
		{"list permissions", func() error {
			_, e := handler.ListPermissions(fixture.ctx, generated.ListPermissionsRequestObject{})
			return e
		}},
		{"list roles", func() error { _, e := handler.ListRoles(fixture.ctx, generated.ListRolesRequestObject{}); return e }},
		{"get role", func() error {
			_, e := handler.GetRole(fixture.ctx, generated.GetRoleRequestObject{RoleId: id})
			return e
		}},
		{"create role", func() error {
			_, e := handler.CreateRole(fixture.ctx, generated.CreateRoleRequestObject{Body: &generated.CreateRoleRequest{Code: "new_role", Name: "New", Description: "New", PermissionCodes: []string{}}})
			return e
		}},
		{"update role", func() error {
			_, e := handler.UpdateRole(fixture.ctx, generated.UpdateRoleRequestObject{RoleId: id, Body: &generated.UpdateRoleRequest{Name: "New", Description: "New", Version: 1}})
			return e
		}},
		{"replace role permissions", func() error {
			_, e := handler.ReplaceRolePermissions(fixture.ctx, generated.ReplaceRolePermissionsRequestObject{RoleId: id, Body: &generated.ReplaceRolePermissionsRequest{PermissionCodes: []string{}, Version: 1}})
			return e
		}},
		{"disable role", func() error {
			_, e := handler.DisableRole(fixture.ctx, generated.DisableRoleRequestObject{RoleId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
		{"enable role", func() error {
			_, e := handler.EnableRole(fixture.ctx, generated.EnableRoleRequestObject{RoleId: id, Body: &generated.VersionedActionRequest{Version: 1}})
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !IsIdentityUnavailable(err) || !errors.Is(err, cause) || strings.Contains(err.Error(), cause.Error()) {
				t.Fatalf("err=%v unavailable=%v preservesCause=%v", err, IsIdentityUnavailable(err), errors.Is(err, cause))
			}
		})
	}
}

func TestIdentityManagementProblemMapsCursorAndMissingResources(t *testing.T) {
	status, body := managementProblem(context.Background(), &domain.Error{Code: domain.CodeCursorInvalid, Field: "cursor"})
	if status != 400 || len(body.FieldErrors) != 1 || body.FieldErrors[0].Field != "cursor" {
		t.Fatalf("cursor status=%d body=%#v", status, body)
	}
	status, body = managementProblem(context.Background(), &domain.Error{Code: domain.CodeNotFound})
	if status != 404 || body.Code != string(domain.CodeNotFound) {
		t.Fatalf("not found status=%d body=%#v", status, body)
	}
}

func TestIdentityManagementMapsCompleteAdminAndRoleDTOs(t *testing.T) {
	lastLogin := time.Date(2026, 8, 13, 8, 0, 0, 0, time.UTC)
	role := identityapp.RoleView{ID: uuid.New(), Code: "complete_role", DisplayName: "Complete", Description: "Complete description", Kind: domain.RoleCustom, Status: domain.RoleDisabled, Protected: false, PermissionCodes: []domain.PermissionCode{domain.PermissionPOIRead}, Version: 4}
	admin := identityapp.AdminView{ID: uuid.New(), Email: "admin@example.com", DisplayName: "Admin", Status: domain.AccountActive, Locale: "zh-TW", Note: "Admin note", Roles: []identityapp.RoleView{role}, EffectivePermissions: []domain.PermissionCode{domain.PermissionPOIRead, domain.PermissionPOIWrite}, LastLoginAt: &lastLogin, Version: 3}
	gotAdmin := adminProfile(admin)
	if gotAdmin.Status != generated.AdminProfileStatusActive || gotAdmin.Locale != "zh-TW" || gotAdmin.Note != "Admin note" || gotAdmin.LastLoginAt == nil || !gotAdmin.LastLoginAt.Equal(lastLogin) || !slices.Equal(gotAdmin.EffectivePermissions, []string{"content.poi.read", "content.poi.write"}) {
		t.Fatalf("admin DTO=%#v", gotAdmin)
	}
	gotRole := roleProfile(role)
	if gotRole.Description != "Complete description" || gotRole.Kind != generated.Custom || gotRole.Status != generated.RoleStatusDisabled || gotRole.Protected || !slices.Equal(gotRole.Permissions, []string{"content.poi.read"}) {
		t.Fatalf("role DTO=%#v", gotRole)
	}
}

func TestIdentityManagementProblemMapsRepresentativeDomainStatuses(t *testing.T) {
	for _, tc := range []struct {
		code domain.ErrorCode
		want int
	}{
		{domain.CodeVersionConflict, 409},
		{domain.CodeLastSystemAdminRequired, 409},
		{domain.CodeRolePermissionInvalid, 422},
		{domain.CodeRoleProtected, 422},
		{domain.CodeIdentityInvalid, 422},
	} {
		status, body := managementProblem(context.Background(), &domain.Error{Code: tc.code})
		if status != tc.want || body.Code != string(tc.code) {
			t.Fatalf("code=%s status=%d body=%#v", tc.code, status, body)
		}
	}
}

func TestIdentityManagementListHandlersRejectInvalidCursorAsFieldBadRequest(t *testing.T) {
	cursor := generated.Cursor("tampered")
	for _, tc := range []struct {
		name       string
		permission domain.PermissionCode
		visit      func(IdentityManagementStrictHandler, context.Context, http.ResponseWriter) error
	}{
		{name: "admins", permission: domain.PermissionAdminRead, visit: func(h IdentityManagementStrictHandler, ctx context.Context, w http.ResponseWriter) error {
			response, err := h.ListAdmins(ctx, generated.ListAdminsRequestObject{Params: generated.ListAdminsParams{Cursor: &cursor}})
			if err != nil {
				return err
			}
			return response.VisitListAdminsResponse(w)
		}},
		{name: "permissions", permission: domain.PermissionRBACRead, visit: func(h IdentityManagementStrictHandler, ctx context.Context, w http.ResponseWriter) error {
			response, err := h.ListPermissions(ctx, generated.ListPermissionsRequestObject{Params: generated.ListPermissionsParams{Cursor: &cursor}})
			if err != nil {
				return err
			}
			return response.VisitListPermissionsResponse(w)
		}},
		{name: "roles", permission: domain.PermissionRBACRead, visit: func(h IdentityManagementStrictHandler, ctx context.Context, w http.ResponseWriter) error {
			response, err := h.ListRoles(ctx, generated.ListRolesRequestObject{Params: generated.ListRolesParams{Cursor: &cursor}})
			if err != nil {
				return err
			}
			return response.VisitListRolesResponse(w)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := managementPermissionFixture(t)
			app := &managementAppStub{}
			handler, _ := NewIdentityManagementHandler(app, fixture.authorizer, mustManagementCursor(t))
			recorder := httptest.NewRecorder()
			if err := tc.visit(handler, fixture.ctx, recorder); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), `"field":"cursor"`) || !strings.Contains(recorder.Body.String(), `"code":"CURSOR_INVALID"`) {
				t.Fatalf("response=%d %s", recorder.Code, recorder.Body.String())
			}
			if app.calls != 0 {
				t.Fatalf("application calls=%d", app.calls)
			}
		})
	}
}

func TestIdentityManagementGetHandlersMapAbsentResourcesToNotFound(t *testing.T) {
	for _, tc := range []struct {
		name       string
		permission domain.PermissionCode
		visit      func(IdentityManagementStrictHandler, context.Context, http.ResponseWriter) error
	}{
		{name: "admin", permission: domain.PermissionAdminRead, visit: func(h IdentityManagementStrictHandler, ctx context.Context, w http.ResponseWriter) error {
			response, err := h.GetAdmin(ctx, generated.GetAdminRequestObject{AdminId: uuid.New()})
			if err != nil {
				return err
			}
			return response.VisitGetAdminResponse(w)
		}},
		{name: "role", permission: domain.PermissionRBACRead, visit: func(h IdentityManagementStrictHandler, ctx context.Context, w http.ResponseWriter) error {
			response, err := h.GetRole(ctx, generated.GetRoleRequestObject{RoleId: uuid.New()})
			if err != nil {
				return err
			}
			return response.VisitGetRoleResponse(w)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := managementPermissionFixture(t)
			app := &managementAppStub{err: &domain.Error{Code: domain.CodeNotFound}}
			handler, _ := NewIdentityManagementHandler(app, fixture.authorizer, mustManagementCursor(t))
			recorder := httptest.NewRecorder()
			if err := tc.visit(handler, fixture.ctx, recorder); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), `"code":"IDENTITY_NOT_FOUND"`) {
				t.Fatalf("response=%d %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestIdentityManagementWriteProblemsVisitNotFoundAs404(t *testing.T) {
	notFound := &domain.Error{Code: domain.CodeNotFound}
	cases := []struct {
		name  string
		visit func(context.Context, http.ResponseWriter) error
	}{
		{"update admin", func(ctx context.Context, w http.ResponseWriter) error {
			return managementUpdateAdminProblem(ctx, notFound).VisitUpdateAdminResponse(w)
		}},
		{"replace admin roles", func(ctx context.Context, w http.ResponseWriter) error {
			return managementReplaceAdminRolesProblem(ctx, notFound).VisitReplaceAdminRolesResponse(w)
		}},
		{"disable admin", func(ctx context.Context, w http.ResponseWriter) error {
			return managementDisableAdminProblem(ctx, notFound).VisitDisableAdminResponse(w)
		}},
		{"enable admin", func(ctx context.Context, w http.ResponseWriter) error {
			return managementEnableAdminProblem(ctx, notFound).VisitEnableAdminResponse(w)
		}},
		{"invitation", func(ctx context.Context, w http.ResponseWriter) error {
			return managementInvitationProblem(ctx, notFound).VisitCreateAdminInvitationResponse(w)
		}},
		{"password reset", func(ctx context.Context, w http.ResponseWriter) error {
			return managementPasswordResetProblem(ctx, notFound).VisitCreateAdminPasswordResetResponse(w)
		}},
		{"update role", func(ctx context.Context, w http.ResponseWriter) error {
			return managementUpdateRoleProblem(ctx, notFound).VisitUpdateRoleResponse(w)
		}},
		{"replace role permissions", func(ctx context.Context, w http.ResponseWriter) error {
			return managementReplaceRolePermissionsProblem(ctx, notFound).VisitReplaceRolePermissionsResponse(w)
		}},
		{"disable role", func(ctx context.Context, w http.ResponseWriter) error {
			return managementDisableRoleProblem(ctx, notFound).VisitDisableRoleResponse(w)
		}},
		{"enable role", func(ctx context.Context, w http.ResponseWriter) error {
			return managementEnableRoleProblem(ctx, notFound).VisitEnableRoleResponse(w)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			if err := tc.visit(context.Background(), recorder); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), `"code":"IDENTITY_NOT_FOUND"`) {
				t.Fatalf("response=%d %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func managementPermissionFixture(t *testing.T) permissionAuthorizerFixture {
	t.Helper()
	catalog, _ := domain.DefaultPermissionCatalog()
	principal, err := domain.NewAdminPrincipal(uuid.New(), "System", uuid.New(), 1, []domain.RoleGrant{{ID: uuid.New(), Code: "system_administrator", Kind: domain.RoleSystemAdministrator, Status: domain.RoleActive}}, catalog)
	if err != nil {
		t.Fatal(err)
	}
	authorization := &permissionAuthorization{}
	authorizer, _ := NewPrincipalAuthorizer(authorization, nil)
	policy, _ := httpsecurity.NewCookiePolicy(httpsecurity.EnvironmentTest, httpsecurity.TransportHTTP)
	csrf, _ := httpsecurity.NewCSRF([]byte("management-context-key-32-bytes!!"))
	token, _ := secret.GenerateSessionToken(&repeatReader{value: 'm'})
	boundary, _ := httpsecurity.New(httpsecurity.Config{PublicOrigin: "http://admin.test", Cookie: policy, CSRF: csrf, Authorization: staticAuthorization{principal: principal}})
	request := httptest.NewRequest(http.MethodGet, "http://admin.test/api/admin/v1/admins", nil)
	request.Host = "admin.test"
	request.Header.Set("Cookie", policy.Name()+"="+token.Expose())
	if err := boundary.Secure(request, httpsecurity.Operation{ID: "listAdmins"}); err != nil {
		t.Fatal(err)
	}
	return permissionAuthorizerFixture{authorizer: authorizer, authorization: authorization, principal: principal, ctx: request.Context()}
}

type recordingAuthorizer struct{ last domain.PermissionCode }

func (a *recordingAuthorizer) Authorize(_ context.Context, permission domain.PermissionCode) (poi.Actor, error) {
	a.last = permission
	return poi.Actor{}, ErrUnauthorized
}

func mustManagementCursor(t *testing.T) *ManagementCursorCodec {
	t.Helper()
	codec, err := NewManagementCursorCodec([]byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	return codec
}

type managementAppStub struct {
	calls int
	err   error
}

func (s *managementAppStub) ListAdmins(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.AdminPage, error) {
	s.calls++
	return identityapp.AdminPage{}, s.err
}
func (s *managementAppStub) GetAdmin(context.Context, identityapp.ManagementActor, uuid.UUID) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, s.err
}
func (s *managementAppStub) CreateAdmin(context.Context, identityapp.ManagementActor, identityapp.CreateAdminCommand) (identityapp.AdminGrant, error) {
	s.calls++
	return identityapp.AdminGrant{}, s.err
}
func (s *managementAppStub) UpdateAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string, string, string, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, s.err
}
func (s *managementAppStub) ReplaceAdminRoles(context.Context, identityapp.ManagementActor, uuid.UUID, int64, []uuid.UUID, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, s.err
}
func (s *managementAppStub) DisableAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, s.err
}
func (s *managementAppStub) EnableAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, s.err
}
func (s *managementAppStub) IssueInvitation(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.OneTimeGrant, error) {
	s.calls++
	return identityapp.OneTimeGrant{}, s.err
}
func (s *managementAppStub) IssuePasswordReset(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.OneTimeGrant, error) {
	s.calls++
	return identityapp.OneTimeGrant{}, s.err
}
func (s *managementAppStub) ListPermissions(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.PermissionPage, error) {
	s.calls++
	return identityapp.PermissionPage{}, s.err
}
func (s *managementAppStub) ListRoles(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.RolePage, error) {
	s.calls++
	return identityapp.RolePage{}, s.err
}
func (s *managementAppStub) GetRole(context.Context, identityapp.ManagementActor, uuid.UUID) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}
func (s *managementAppStub) CreateRole(context.Context, identityapp.ManagementActor, identityapp.CreateRoleCommand) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}
func (s *managementAppStub) UpdateRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string, string, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}
func (s *managementAppStub) ReplaceRolePermissions(context.Context, identityapp.ManagementActor, uuid.UUID, int64, []domain.PermissionCode, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}
func (s *managementAppStub) DisableRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}
func (s *managementAppStub) EnableRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, s.err
}

var _ identityapp.Administration = (*managementAppStub)(nil)
