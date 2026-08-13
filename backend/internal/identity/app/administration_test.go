package app

import (
	"context"
	"crypto/sha256"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestAdministrationCreateAdminReconstructsExactBearerOnStoreReplay(t *testing.T) {
	now := time.Date(2026, 8, 12, 15, 0, 0, 0, time.UTC)
	tokenID := make([]byte, secret.TokenBytes)
	for i := range tokenID {
		tokenID[i] = 7
	}
	store := &administrationStoreStub{createResult: CreateAdminResult{
		Admin: AdminView{ID: uuid.MustParse("20000000-0000-4000-8000-000000000001"), Email: "invite@example.com", DisplayName: "Invite", Status: domain.AccountInvited, Version: 1},
		Token: IssuedToken{TokenID: tokenID, KeyVersion: 1, Purpose: domain.TokenActivation, Context: "activation-context", ExpiresAt: now.Add(30 * time.Minute)},
	}}
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, nil)
	service, err := NewAdministration(store, codec, []byte("idempotency-key-material-32-byte"), func() time.Time { return now }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	actor := managementActor()
	command := CreateAdminCommand{Email: " INVITE@EXAMPLE.COM ", DisplayName: "Invite", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, IdempotencyKey: "request-key", Metadata: RequestMetadata{RequestID: "req-1"}}

	first, err := service.CreateAdmin(context.Background(), actor, command)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateAdmin(context.Background(), actor, command)
	if err != nil {
		t.Fatal(err)
	}
	if first.Token.Expose() != second.Token.Expose() {
		t.Fatal("idempotent replay changed bearer")
	}
	if store.lastCreate.EmailNormalized != "invite@example.com" || store.lastCreate.IdempotencyDigest == ([sha256.Size]byte{}) || store.lastCreate.RequestDigest == ([sha256.Size]byte{}) {
		t.Fatalf("normalized/digested input = %#v", store.lastCreate)
	}
	if store.lastCreate.IdempotencyKey != "" {
		t.Fatal("raw idempotency key crossed the store boundary")
	}
}

func TestAdministrationRejectsDuplicateAndSystemOnlyRolePermissionsBeforeStore(t *testing.T) {
	store := &administrationStoreStub{}
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, nil)
	service, _ := NewAdministration(store, codec, []byte("idempotency-key-material-32-byte"), time.Now, uuid.New)
	actor := managementActor()
	for _, codes := range [][]domain.PermissionCode{{domain.PermissionPOIRead, domain.PermissionPOIRead}, {domain.PermissionAdminManage}} {
		_, err := service.CreateRole(context.Background(), actor, CreateRoleCommand{Code: "content_editor", DisplayName: "Editor", PermissionCodes: codes, IdempotencyKey: "key"})
		if !domain.IsCode(err, domain.CodeRolePermissionInvalid) {
			t.Fatalf("codes %v err=%v", codes, err)
		}
	}
	if store.createRoleCalls != 0 {
		t.Fatalf("store calls=%d", store.createRoleCalls)
	}
}

func TestAdministrationNormalizesAndValidatesCompleteAdminAndRoleWrites(t *testing.T) {
	now := time.Date(2026, 8, 12, 15, 0, 0, 0, time.UTC)
	tokenID := make([]byte, secret.TokenBytes)
	store := &administrationStoreStub{createResult: CreateAdminResult{Admin: AdminView{ID: uuid.New()}, Token: IssuedToken{TokenID: tokenID, KeyVersion: 1, Purpose: domain.TokenActivation, Context: "context", ExpiresAt: now.Add(time.Minute)}}}
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, nil)
	service, _ := NewAdministration(store, codec, []byte("idempotency-key-material-32-byte"), func() time.Time { return now }, uuid.New)
	actor := managementActor()

	if _, err := service.CreateAdmin(context.Background(), actor, CreateAdminCommand{Email: "admin@example.com", DisplayName: " Admin ", Note: " note ", IdempotencyKey: "create"}); err != nil {
		t.Fatal(err)
	}
	if store.lastCreate.DisplayName != "Admin" || store.lastCreate.Locale != "zh-CN" || store.lastCreate.Note != " note " {
		t.Fatalf("create normalization=%#v", store.lastCreate)
	}
	if _, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, " Updated ", " zh_Hans ", " note ", "update"); err != nil {
		t.Fatal(err)
	}
	if store.lastAdminMutation.DisplayName != "Updated" || store.lastAdminMutation.Locale != "zh_Hans" || store.lastAdminMutation.Note != " note " {
		t.Fatalf("update normalization=%#v", store.lastAdminMutation)
	}
	for name, call := range map[string]func() error{
		"invalid locale": func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", "?", "", "bad-locale")
			return err
		},
		"long admin note": func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", "zh-CN", strings.Repeat("n", 2001), "bad-note")
			return err
		},
		"long role description": func() error {
			_, err := service.CreateRole(context.Background(), actor, CreateRoleCommand{Code: "long_description", DisplayName: "Role", Description: strings.Repeat("d", 1001), IdempotencyKey: "bad-role"})
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func managementActor() ManagementActor {
	return ManagementActor{Principal: domain.AdminPrincipal{AdminID: uuid.MustParse("30000000-0000-4000-8000-000000000001"), DisplayName: "System", SessionID: uuid.MustParse("30000000-0000-4000-8000-000000000002"), AuthVersion: 1, RoleCodes: []string{"system_administrator"}}}
}

type administrationStoreStub struct {
	createResult      CreateAdminResult
	lastCreate        CreateAdminInput
	lastAdminMutation AdminMutationInput
	createRoleCalls   int
}

func (s *administrationStoreStub) ListAdmins(context.Context, ListInput, ManagementActor) (AdminPage, error) {
	return AdminPage{}, nil
}
func (s *administrationStoreStub) GetAdmin(context.Context, uuid.UUID, ManagementActor) (AdminView, error) {
	return AdminView{}, nil
}
func (s *administrationStoreStub) ListPermissions(context.Context, ListInput, ManagementActor) (PermissionPage, error) {
	return PermissionPage{}, nil
}
func (s *administrationStoreStub) ListRoles(context.Context, ListInput, ManagementActor) (RolePage, error) {
	return RolePage{}, nil
}
func (s *administrationStoreStub) GetRole(context.Context, uuid.UUID, ManagementActor) (RoleView, error) {
	return RoleView{}, nil
}
func (s *administrationStoreStub) CreateAdmin(_ context.Context, in CreateAdminInput) (CreateAdminResult, error) {
	s.lastCreate = in
	return s.createResult, nil
}
func (s *administrationStoreStub) MutateAdmin(_ context.Context, in AdminMutationInput) (AdminView, error) {
	s.lastAdminMutation = in
	return AdminView{}, nil
}
func (s *administrationStoreStub) IssueAdminToken(context.Context, IssueAdminTokenInput) (IssuedToken, error) {
	return IssuedToken{}, nil
}
func (s *administrationStoreStub) CreateRole(context.Context, CreateRoleInput) (RoleView, error) {
	s.createRoleCalls++
	return RoleView{}, nil
}
func (s *administrationStoreStub) MutateRole(context.Context, RoleMutationInput) (RoleView, error) {
	return RoleView{}, nil
}
