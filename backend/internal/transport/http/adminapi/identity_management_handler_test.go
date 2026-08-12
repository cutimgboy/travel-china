package adminapi

import (
	"context"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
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
		{"admin create", domain.PermissionAdminManage, func() { _, _ = handler.CreateAdmin(context.Background(), generated.CreateAdminRequestObject{}) }},
		{"admin roles", domain.PermissionRBACManage, func() {
			_, _ = handler.ReplaceAdminRoles(context.Background(), generated.ReplaceAdminRolesRequestObject{})
		}},
		{"permission list", domain.PermissionRBACRead, func() { _, _ = handler.ListPermissions(context.Background(), generated.ListPermissionsRequestObject{}) }},
		{"role create", domain.PermissionRBACManage, func() { _, _ = handler.CreateRole(context.Background(), generated.CreateRoleRequestObject{}) }},
	}
	for _, tc := range cases {
		authorizer.last = ""
		tc.call()
		if authorizer.last != tc.want {
			t.Fatalf("%s permission=%s want=%s", tc.name, authorizer.last, tc.want)
		}
	}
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

type managementAppStub struct{ calls int }

func (s *managementAppStub) ListAdmins(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.AdminPage, error) {
	s.calls++
	return identityapp.AdminPage{}, nil
}
func (s *managementAppStub) GetAdmin(context.Context, identityapp.ManagementActor, uuid.UUID) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, nil
}
func (s *managementAppStub) CreateAdmin(context.Context, identityapp.ManagementActor, identityapp.CreateAdminCommand) (identityapp.AdminGrant, error) {
	s.calls++
	return identityapp.AdminGrant{}, nil
}
func (s *managementAppStub) UpdateAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, nil
}
func (s *managementAppStub) ReplaceAdminRoles(context.Context, identityapp.ManagementActor, uuid.UUID, int64, []uuid.UUID, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, nil
}
func (s *managementAppStub) DisableAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, nil
}
func (s *managementAppStub) EnableAdmin(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.AdminView, error) {
	s.calls++
	return identityapp.AdminView{}, nil
}
func (s *managementAppStub) IssueInvitation(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.OneTimeGrant, error) {
	s.calls++
	return identityapp.OneTimeGrant{}, nil
}
func (s *managementAppStub) IssuePasswordReset(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.OneTimeGrant, error) {
	s.calls++
	return identityapp.OneTimeGrant{}, nil
}
func (s *managementAppStub) ListPermissions(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.PermissionPage, error) {
	s.calls++
	return identityapp.PermissionPage{}, nil
}
func (s *managementAppStub) ListRoles(context.Context, identityapp.ManagementActor, identityapp.ListInput) (identityapp.RolePage, error) {
	s.calls++
	return identityapp.RolePage{}, nil
}
func (s *managementAppStub) GetRole(context.Context, identityapp.ManagementActor, uuid.UUID) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}
func (s *managementAppStub) CreateRole(context.Context, identityapp.ManagementActor, identityapp.CreateRoleCommand) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}
func (s *managementAppStub) UpdateRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string, string, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}
func (s *managementAppStub) ReplaceRolePermissions(context.Context, identityapp.ManagementActor, uuid.UUID, int64, []domain.PermissionCode, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}
func (s *managementAppStub) DisableRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}
func (s *managementAppStub) EnableRole(context.Context, identityapp.ManagementActor, uuid.UUID, int64, string) (identityapp.RoleView, error) {
	s.calls++
	return identityapp.RoleView{}, nil
}

var _ identityapp.Administration = (*managementAppStub)(nil)
