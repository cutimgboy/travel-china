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

func TestAdministrationUnicodeDisplayNameLimitsMatchContractAcrossWrites(t *testing.T) {
	now := time.Date(2026, 8, 13, 0, 30, 0, 0, time.UTC)
	tokenID := make([]byte, secret.TokenBytes)
	store := &administrationStoreStub{createResult: CreateAdminResult{Admin: AdminView{ID: uuid.New()}, Token: IssuedToken{TokenID: tokenID, KeyVersion: 1, Purpose: domain.TokenActivation, Context: "context", ExpiresAt: now.Add(time.Minute)}}}
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, nil)
	service, _ := NewAdministration(store, codec, []byte("idempotency-key-material-32-byte"), func() time.Time { return now }, uuid.New)
	actor := managementActor()

	writes := []struct {
		name string
		call func(string) error
	}{
		{"create Admin", func(value string) error {
			_, err := service.CreateAdmin(context.Background(), actor, CreateAdminCommand{Email: "unicode@example.com", DisplayName: value, IdempotencyKey: "unicode-create-admin"})
			return err
		}},
		{"update Admin", func(value string) error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, value, "zh-CN", "", "unicode-update-admin")
			return err
		}},
		{"create Role", func(value string) error {
			_, err := service.CreateRole(context.Background(), actor, CreateRoleCommand{Code: "unicode_role", DisplayName: value, IdempotencyKey: "unicode-create-role"})
			return err
		}},
		{"update Role", func(value string) error {
			_, err := service.UpdateRole(context.Background(), actor, uuid.New(), 1, value, "", "unicode-update-role")
			return err
		}},
	}
	cases := []struct {
		name  string
		value string
		valid bool
	}{
		{"200 Chinese code points", strings.Repeat("中", 200), true},
		{"201 Chinese code points", strings.Repeat("中", 201), false},
		{"200 ASCII code points", strings.Repeat("a", 200), true},
		{"invalid UTF-8", string([]byte{'a', 0xff, 'b'}), false},
	}
	for _, write := range writes {
		for _, testCase := range cases {
			t.Run(write.name+"/"+testCase.name, func(t *testing.T) {
				err := write.call(testCase.value)
				if (err == nil) != testCase.valid {
					t.Fatalf("valid=%v err=%v", testCase.valid, err)
				}
			})
		}
	}
}

func TestAdministrationUnicodeLimitsCoverLocaleNoteAndRoleDescription(t *testing.T) {
	now := time.Date(2026, 8, 13, 0, 30, 0, 0, time.UTC)
	tokenID := make([]byte, secret.TokenBytes)
	store := &administrationStoreStub{createResult: CreateAdminResult{Admin: AdminView{ID: uuid.New()}, Token: IssuedToken{TokenID: tokenID, KeyVersion: 1, Purpose: domain.TokenActivation, Context: "context", ExpiresAt: now.Add(time.Minute)}}}
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, nil)
	service, _ := NewAdministration(store, codec, []byte("idempotency-key-material-32-byte"), func() time.Time { return now }, uuid.New)
	actor := managementActor()

	cases := []struct {
		name  string
		call  func() error
		valid bool
	}{
		{"35-code-point locale", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", strings.Repeat("界", 35), "", "locale-35")
			return err
		}, true},
		{"36-code-point locale", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", strings.Repeat("界", 36), "", "locale-36")
			return err
		}, false},
		{"invalid UTF-8 locale", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", string([]byte{'z', 0xff}), "", "locale-invalid")
			return err
		}, false},
		{"2000-code-point note preserving spaces", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", "zh-CN", " "+strings.Repeat("注", 1998)+" ", "note-2000")
			return err
		}, true},
		{"2001-code-point note", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", "zh-CN", strings.Repeat("注", 2001), "note-2001")
			return err
		}, false},
		{"invalid UTF-8 note", func() error {
			_, err := service.UpdateAdmin(context.Background(), actor, uuid.New(), 1, "Admin", "zh-CN", string([]byte{0xff}), "note-invalid")
			return err
		}, false},
		{"1000-code-point Role description", func() error {
			_, err := service.CreateRole(context.Background(), actor, CreateRoleCommand{Code: "description_1000", DisplayName: "Role", Description: strings.Repeat("述", 1000), IdempotencyKey: "description-1000"})
			return err
		}, true},
		{"1001-code-point Role description", func() error {
			_, err := service.CreateRole(context.Background(), actor, CreateRoleCommand{Code: "description_1001", DisplayName: "Role", Description: strings.Repeat("述", 1001), IdempotencyKey: "description-1001"})
			return err
		}, false},
		{"invalid UTF-8 Role description", func() error {
			_, err := service.UpdateRole(context.Background(), actor, uuid.New(), 1, "Role", string([]byte{0xff}), "description-invalid")
			return err
		}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.call()
			if (err == nil) != testCase.valid {
				t.Fatalf("valid=%v err=%v", testCase.valid, err)
			}
		})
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
