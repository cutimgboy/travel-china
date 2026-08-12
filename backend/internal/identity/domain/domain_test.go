package domain

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPermissionCatalogHasExactApprovedSet(t *testing.T) {
	catalog, err := DefaultPermissionCatalog()
	if err != nil {
		t.Fatalf("default catalog: %v", err)
	}
	want := []PermissionCode{
		PermissionPOIImport, PermissionPOIPublish, PermissionPOIRead, PermissionPOIWrite,
		PermissionAdminManage, PermissionAdminRead, PermissionRBACManage, PermissionRBACRead,
	}
	if got := catalog.ActiveCodes(); !slices.Equal(got, want) {
		t.Fatalf("active codes = %v, want %v", got, want)
	}
	for _, code := range want[:4] {
		if permission, _ := catalog.Lookup(code); permission.DelegationPolicy != DelegationAssignable {
			t.Errorf("%s delegation = %s, want assignable", code, permission.DelegationPolicy)
		}
	}
	for _, code := range want[4:] {
		if permission, _ := catalog.Lookup(code); permission.DelegationPolicy != DelegationSystemOnly {
			t.Errorf("%s delegation = %s, want system_only", code, permission.DelegationPolicy)
		}
	}
}

func TestPermissionCatalogRejectsDuplicatesAndMissingPolicy(t *testing.T) {
	_, err := NewPermissionCatalog([]Permission{
		{Code: PermissionPOIRead, Module: "content", DelegationPolicy: DelegationAssignable, Status: PermissionActive},
		{Code: PermissionPOIRead, Module: "content", DelegationPolicy: DelegationAssignable, Status: PermissionActive},
	})
	assertCode(t, err, CodeRolePermissionInvalid)
	_, err = NewPermissionCatalog([]Permission{{Code: PermissionPOIRead, Module: "content", Status: PermissionActive}})
	assertCode(t, err, CodeRolePermissionInvalid)
}

func TestPrincipalUnionsActiveRolePermissionsDeterministically(t *testing.T) {
	catalog, _ := DefaultPermissionCatalog()
	adminID := uuid.New()
	sessionID := uuid.New()
	principal, err := NewAdminPrincipal(adminID, "Operator", sessionID, 3, []RoleGrant{
		{ID: uuid.New(), Code: "publisher", Status: RoleActive, Permissions: []PermissionCode{PermissionPOIPublish, PermissionPOIRead}},
		{ID: uuid.New(), Code: "editor", Status: RoleActive, Permissions: []PermissionCode{PermissionPOIWrite, PermissionPOIRead, PermissionAdminManage}},
		{ID: uuid.New(), Code: "disabled", Status: RoleDisabled, Permissions: []PermissionCode{PermissionPOIImport}},
	}, catalog)
	if err != nil {
		t.Fatalf("new principal: %v", err)
	}
	if got, want := principal.RoleCodes, []string{"editor", "publisher"}; !slices.Equal(got, want) {
		t.Fatalf("role codes = %v, want %v", got, want)
	}
	if got, want := principal.Permissions, []PermissionCode{PermissionPOIPublish, PermissionPOIRead, PermissionPOIWrite}; !slices.Equal(got, want) {
		t.Fatalf("permissions = %v, want %v", got, want)
	}
	if !principal.Allows(PermissionPOIWrite) || principal.Allows(PermissionAdminManage) || principal.Allows(PermissionPOIImport) {
		t.Fatalf("unexpected permission decisions: %+v", principal.Permissions)
	}
}

func TestPrincipalSystemAdministratorImplicitlyOwnsAllActivePermissions(t *testing.T) {
	catalog, _ := DefaultPermissionCatalog()
	principal, err := NewAdminPrincipal(uuid.New(), "Root", uuid.New(), 1, []RoleGrant{{
		ID: uuid.New(), Code: SystemAdministratorRoleCode, Kind: RoleSystemAdministrator, Status: RoleActive,
	}}, catalog)
	if err != nil {
		t.Fatalf("new system principal: %v", err)
	}
	if !slices.Equal(principal.Permissions, catalog.ActiveCodes()) {
		t.Fatalf("system permissions = %v, want %v", principal.Permissions, catalog.ActiveCodes())
	}
	for _, code := range catalog.ActiveCodes() {
		if !principal.Allows(code) {
			t.Errorf("system principal denied %s", code)
		}
	}
}

func TestPrincipalWithNoRolesDefaultsToDeny(t *testing.T) {
	catalog, _ := DefaultPermissionCatalog()
	principal, err := NewAdminPrincipal(uuid.New(), "No roles", uuid.New(), 1, nil, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if len(principal.Permissions) != 0 || principal.Allows(PermissionPOIRead) {
		t.Fatalf("zero-role principal authorized: %+v", principal)
	}
}

func TestConstructorsRejectInvalidIdentityState(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	_, err := NewAdminAccount(uuid.Nil, "operator@example.com", "operator@example.com", "Operator", AccountActive, 1, 1)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewAdminAccount(uuid.New(), "operator@example.com", "operator@example.com", "Operator", AccountStatus("locked"), 1, 1)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewRole(uuid.New(), "", "Role", RoleCustom, RoleActive, false, 1)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewRole(uuid.New(), SystemAdministratorRoleCode, "Root", RoleSystemAdministrator, RoleDisabled, true, 1)
	assertCode(t, err, CodeRoleProtected)
	_, err = RehydrateSession(uuid.New(), uuid.New(), 1, now, now, now.Add(30*time.Minute), now.Add(8*time.Hour), SessionRevoked, nil, "password_changed")
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewOneTimeToken(uuid.New(), uuid.New(), TokenPurpose("other"), now, now.Add(time.Hour), TokenIssued)
	assertCode(t, err, CodeIdentityInvalid)
}

func TestRehydrateSessionAcceptsActiveAndRevokedPersistedStates(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	active, err := RehydrateSession(uuid.New(), uuid.New(), 3, now, now.Add(time.Minute), now.Add(30*time.Minute), now.Add(8*time.Hour), SessionActive, nil, "")
	if err != nil || active.Status != SessionActive || active.RevokedAt != nil {
		t.Fatalf("active rehydrate = %+v, err = %v", active, err)
	}
	revokedAt := now.Add(10 * time.Minute)
	revoked, err := RehydrateSession(uuid.New(), uuid.New(), 3, now, now.Add(time.Minute), now.Add(30*time.Minute), now.Add(8*time.Hour), SessionRevoked, &revokedAt, "password_changed")
	if err != nil || revoked.Status != SessionRevoked || revoked.RevokedAt == nil || revoked.RevokedReason != "password_changed" {
		t.Fatalf("revoked rehydrate = %+v, err = %v", revoked, err)
	}
	invalid := []struct {
		status SessionStatus
		at     *time.Time
		reason string
	}{
		{SessionActive, &revokedAt, "password_changed"}, {SessionRevoked, nil, "password_changed"},
		{SessionRevoked, &revokedAt, ""}, {SessionStatus("unknown"), nil, ""},
	}
	for _, value := range invalid {
		_, err := RehydrateSession(uuid.New(), uuid.New(), 3, now, now, now.Add(30*time.Minute), now.Add(8*time.Hour), value.status, value.at, value.reason)
		assertCode(t, err, CodeIdentityInvalid)
	}
	tooEarly := now.Add(-time.Minute)
	_, err = RehydrateSession(uuid.New(), uuid.New(), 3, now, now, now.Add(30*time.Minute), now.Add(8*time.Hour), SessionRevoked, &tooEarly, "reason")
	assertCode(t, err, CodeIdentityInvalid)
}

func TestRehydrateOneTimeTokenAcceptsEveryPersistedState(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	expires := now.Add(time.Hour)
	usedAt := now.Add(10 * time.Minute)
	revokedAt := now.Add(20 * time.Minute)
	issued, err := RehydrateOneTimeToken(uuid.New(), uuid.New(), TokenActivation, now, expires, TokenIssued, nil, nil)
	if err != nil || issued.Status != TokenIssued {
		t.Fatalf("issued rehydrate = %+v, err = %v", issued, err)
	}
	used, err := RehydrateOneTimeToken(uuid.New(), uuid.New(), TokenPasswordReset, now, expires, TokenUsed, &usedAt, nil)
	if err != nil || used.Status != TokenUsed || used.UsedAt == nil {
		t.Fatalf("used rehydrate = %+v, err = %v", used, err)
	}
	revoked, err := RehydrateOneTimeToken(uuid.New(), uuid.New(), TokenActivation, now, expires, TokenRevoked, nil, &revokedAt)
	if err != nil || revoked.Status != TokenRevoked || revoked.RevokedAt == nil {
		t.Fatalf("revoked rehydrate = %+v, err = %v", revoked, err)
	}
	invalid := []struct {
		status        TokenStatus
		used, revoked *time.Time
	}{
		{TokenIssued, &usedAt, nil}, {TokenUsed, nil, nil}, {TokenUsed, &usedAt, &revokedAt},
		{TokenRevoked, nil, nil}, {TokenRevoked, &usedAt, &revokedAt}, {TokenStatus("unknown"), nil, nil},
	}
	for _, value := range invalid {
		_, err := RehydrateOneTimeToken(uuid.New(), uuid.New(), TokenActivation, now, expires, value.status, value.used, value.revoked)
		assertCode(t, err, CodeIdentityInvalid)
	}
	tooLate := expires.Add(time.Minute)
	_, err = RehydrateOneTimeToken(uuid.New(), uuid.New(), TokenActivation, now, expires, TokenUsed, &tooLate, nil)
	assertCode(t, err, CodeIdentityInvalid)
}

func TestAccountConstructorAcceptsPersistedAnonymizedStateWithoutIdentityFields(t *testing.T) {
	account, err := NewAdminAccount(uuid.New(), "", "", "", AccountAnonymized, 3, 4)
	if err != nil {
		t.Fatalf("construct anonymized account: %v", err)
	}
	if account.Status != AccountAnonymized || account.Email != "" || account.DisplayName != "" {
		t.Fatalf("anonymized account = %+v", account)
	}
}

func TestAccountRoleSessionAndTokenStateMachines(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	account, _ := NewAdminAccount(uuid.New(), "operator@example.com", "operator@example.com", "Operator", AccountInvited, 1, 1)
	if err := account.Activate(now); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if account.Status != AccountActive || account.AuthVersion != 2 || account.Version != 2 {
		t.Fatalf("activated account = %+v", account)
	}
	if err := account.Disable(now.Add(time.Minute)); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if err := account.Enable(now.Add(2 * time.Minute)); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if account.Status != AccountActive || account.AuthVersion != 4 || account.Version != 4 {
		t.Fatalf("re-enabled account = %+v", account)
	}

	role, _ := NewRole(uuid.New(), "editor", "Editor", RoleCustom, RoleActive, false, 1)
	if err := role.Disable(now); err != nil {
		t.Fatal(err)
	}
	if role.Status != RoleDisabled || role.Version != 2 {
		t.Fatalf("disabled role = %+v", role)
	}
	protected, _ := NewRole(uuid.New(), DefaultAdministratorRoleCode, "Default", RoleDefaultAdministrator, RoleActive, true, 1)
	assertCode(t, protected.Disable(now), CodeRoleProtected)

	session, _ := NewSession(uuid.New(), account.ID, account.AuthVersion, now, now, now.Add(30*time.Minute), now.Add(8*time.Hour), SessionActive)
	if !session.ValidAt(now.Add(10*time.Minute), account.AuthVersion) {
		t.Fatal("active session invalid")
	}
	session.Revoke(now.Add(time.Minute), "password_changed")
	if session.ValidAt(now.Add(2*time.Minute), account.AuthVersion) {
		t.Fatal("revoked session valid")
	}

	token, _ := NewOneTimeToken(uuid.New(), account.ID, TokenActivation, now, now.Add(time.Hour), TokenIssued)
	if err := token.Use(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	assertCode(t, token.Use(now.Add(2*time.Minute)), CodeOneTimeTokenInvalid)
}

func TestAccountAnonymizationAndInvalidTransitions(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	account, _ := NewAdminAccount(uuid.New(), "operator@example.com", "operator@example.com", "Operator", AccountActive, 1, 1)
	assertCode(t, account.Activate(now), CodeIdentityInvalid)
	if err := account.Anonymize(now); err != nil {
		t.Fatalf("anonymize: %v", err)
	}
	if account.Status != AccountAnonymized || account.Email != "" || account.EmailNormalized != "" || account.DisplayName != "" || account.AuthVersion != 2 || account.Version != 2 {
		t.Fatalf("anonymized account = %+v", account)
	}
	assertCode(t, account.Enable(now), CodeIdentityInvalid)
}

func TestCustomRoleCanBeReenabledButProtectedRoleCannotChangeStatus(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	role, _ := NewRole(uuid.New(), "editor", "Editor", RoleCustom, RoleActive, false, 1)
	if err := role.Disable(now); err != nil {
		t.Fatal(err)
	}
	if err := role.Enable(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if role.Status != RoleActive || role.Version != 3 || role.DisabledAt != nil {
		t.Fatalf("re-enabled role = %+v", role)
	}
	protected, _ := NewRole(uuid.New(), SystemAdministratorRoleCode, "Root", RoleSystemAdministrator, RoleActive, true, 1)
	assertCode(t, protected.Enable(now), CodeRoleProtected)
}

func TestOneTimeTokenRevokeAndExpiryAreFailClosed(t *testing.T) {
	now := time.Date(2026, 8, 12, 9, 0, 0, 0, time.UTC)
	token, _ := NewOneTimeToken(uuid.New(), uuid.New(), TokenPasswordReset, now, now.Add(time.Hour), TokenIssued)
	if err := token.Revoke(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	assertCode(t, token.Use(now.Add(2*time.Minute)), CodeOneTimeTokenInvalid)
	expired, _ := NewOneTimeToken(uuid.New(), uuid.New(), TokenActivation, now, now.Add(time.Hour), TokenIssued)
	assertCode(t, expired.Use(now.Add(time.Hour)), CodeOneTimeTokenInvalid)
}

func TestPrincipalRejectsZeroAndUnsortedDuplicateRoleInput(t *testing.T) {
	catalog, _ := DefaultPermissionCatalog()
	_, err := NewAdminPrincipal(uuid.Nil, "A", uuid.New(), 1, nil, catalog)
	assertCode(t, err, CodeIdentityInvalid)
	id := uuid.New()
	_, err = NewAdminPrincipal(uuid.New(), "A", uuid.New(), 1, []RoleGrant{
		{ID: id, Code: "z", Status: RoleActive}, {ID: id, Code: "z", Status: RoleActive},
	}, catalog)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewAdminPrincipal(uuid.New(), "A", uuid.New(), 1, []RoleGrant{
		{ID: uuid.New(), Code: "z", Status: RoleActive}, {ID: uuid.New(), Code: "z", Status: RoleActive},
	}, catalog)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewAdminPrincipal(uuid.New(), "A", uuid.New(), 1, []RoleGrant{{
		ID: uuid.New(), Code: "z", Status: RoleActive, Permissions: []PermissionCode{PermissionPOIRead, PermissionPOIRead},
	}}, catalog)
	assertCode(t, err, CodeIdentityInvalid)
	_, err = NewAdminPrincipal(uuid.New(), "A", uuid.New(), 1, []RoleGrant{{ID: uuid.New(), Code: "z", Status: RoleStatus("unknown")}}, catalog)
	assertCode(t, err, CodeIdentityInvalid)
}

func assertCode(t testing.TB, err error, code ErrorCode) {
	t.Helper()
	var domainErr *Error
	if !errors.As(err, &domainErr) || domainErr.Code != code {
		t.Fatalf("error = %v, want code %s", err, code)
	}
	if domainErr.Error() != string(code) {
		t.Fatalf("error text = %q, want stable code only", domainErr.Error())
	}
}
