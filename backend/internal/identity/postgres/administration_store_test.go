package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestAdministrationIssuedInvitationActivatesThroughAuthentication(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "issuer@example.com", "issuer-phc")
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &incrementReader{value: 41})
	administration, err := identityapp.NewAdministration(store, codec, []byte("idempotency-key-32-bytes-long!!!"), func() time.Time { return now }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Issuer", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "issue-invitation"}}
	create := identityapp.CreateAdminCommand{Email: "invited@example.com", DisplayName: "Invited", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, IdempotencyKey: "create-invited", Metadata: identityapp.RequestMetadata{RequestID: "create-invited"}}
	grant, err := administration.CreateAdmin(ctx, actor, create)
	if err != nil {
		t.Fatal(err)
	}
	createState := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID)
	replayedGrant, err := administration.CreateAdmin(ctx, actor, create)
	if err != nil {
		t.Fatal(err)
	}
	if grant.Token.Expose() != replayedGrant.Token.Expose() || !grant.ExpiresAt.Equal(replayedGrant.ExpiresAt) {
		t.Fatal("create-admin replay did not return the exact invitation bearer and expiry")
	}
	if replayed := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID); replayed != createState {
		t.Fatalf("create-admin replay changed durable state: first=%+v replay=%+v", createState, replayed)
	}
	parsed, err := secret.ParseOneTimeToken(grant.Token.Expose())
	if err != nil {
		t.Fatal(err)
	}
	authentication, err := identityapp.NewService(store, &managementHasher{}, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &fixedReader{value: 42}, []byte("fingerprint-key-32-bytes-long!!!!"))
	if err != nil {
		t.Fatal(err)
	}
	passwordValue, _ := secret.NewPassword("A strong activation password 42!")
	if err := authentication.Activate(ctx, identityapp.ActivateCommand{Token: parsed, Password: passwordValue, Metadata: authenticationTestMetadata("activate-invited")}); err != nil {
		t.Fatal(err)
	}
	var status, passwordHash string
	if err := pool.QueryRow(ctx, `SELECT a.status,c.password_hash FROM identity.admin_accounts a JOIN identity.admin_password_credentials c ON c.admin_id=a.id WHERE a.id=$1`, grant.Admin.ID).Scan(&status, &passwordHash); err != nil {
		t.Fatal(err)
	}
	if status != "active" || passwordHash != "managed-phc" {
		t.Fatalf("status=%s hash=%s", status, passwordHash)
	}
	reset, err := administration.IssuePasswordReset(ctx, actor, grant.Admin.ID, 2, "reset-invited")
	if err != nil {
		t.Fatal(err)
	}
	resetState := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID)
	replayedReset, err := administration.IssuePasswordReset(ctx, actor, grant.Admin.ID, 2, "reset-invited")
	if err != nil {
		t.Fatal(err)
	}
	if reset.Token.Expose() != replayedReset.Token.Expose() || !reset.ExpiresAt.Equal(replayedReset.ExpiresAt) {
		t.Fatal("password-reset replay did not return the exact bearer and expiry")
	}
	if replayed := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID); replayed != resetState {
		t.Fatalf("password-reset replay changed durable state: first=%+v replay=%+v", resetState, replayed)
	}
	parsedReset, err := secret.ParseOneTimeToken(reset.Token.Expose())
	if err != nil {
		t.Fatal(err)
	}
	if err := authentication.ResetPassword(ctx, identityapp.ResetPasswordCommand{Token: parsedReset, Password: passwordValue, Metadata: authenticationTestMetadata("reset-invited")}); err != nil {
		t.Fatal(err)
	}
}

func TestAdministrationUnicodeDisplayNamePersistsAndReplaysThroughApplication(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "unicode-issuer@example.com", "issuer-phc")
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &incrementReader{value: 51})
	administration, err := identityapp.NewAdministration(store, codec, []byte("idempotency-key-32-bytes-long!!!"), func() time.Time { return now }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	actor := identityapp.ManagementActor{
		Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Issuer", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}},
		Metadata:  identityapp.RequestMetadata{RequestID: "unicode-create"},
	}
	displayName := strings.Repeat("中", 200)
	command := identityapp.CreateAdminCommand{
		Email:          "unicode-admin@example.com",
		DisplayName:    displayName,
		RoleIDs:        []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")},
		IdempotencyKey: "unicode-create-admin",
		Metadata:       actor.Metadata,
	}
	grant, err := administration.CreateAdmin(ctx, actor, command)
	if err != nil {
		t.Fatal(err)
	}
	var firstRequestDigest []byte
	if err := pool.QueryRow(ctx, `SELECT request_digest FROM identity.management_idempotency WHERE actor_admin_id=$1 AND operation='admin.create'`, actorID).Scan(&firstRequestDigest); err != nil {
		t.Fatal(err)
	}
	firstState := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID)
	replayed, err := administration.CreateAdmin(ctx, actor, command)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(grant.Admin, replayed.Admin) || grant.Token.Expose() != replayed.Token.Expose() || !grant.ExpiresAt.Equal(replayed.ExpiresAt) {
		t.Fatal("200-code-point Unicode create replay did not return the exact durable response")
	}
	if replayedState := readIssuedTokenReplayState(t, ctx, pool, actorID, grant.Admin.ID); replayedState != firstState {
		t.Fatalf("Unicode create replay changed durable state: first=%+v replay=%+v", firstState, replayedState)
	}
	var storedDisplayName string
	var codePoints int
	if err := pool.QueryRow(ctx, `SELECT display_name,char_length(display_name) FROM identity.admin_accounts WHERE id=$1`, grant.Admin.ID).Scan(&storedDisplayName, &codePoints); err != nil {
		t.Fatal(err)
	}
	if storedDisplayName != displayName || codePoints != 200 {
		t.Fatalf("stored display name codePoints=%d exact=%v", codePoints, storedDisplayName == displayName)
	}
	var requestDigest []byte
	if err := pool.QueryRow(ctx, `SELECT request_digest FROM identity.management_idempotency WHERE actor_admin_id=$1 AND operation='admin.create'`, actorID).Scan(&requestDigest); err != nil {
		t.Fatal(err)
	}
	if len(requestDigest) != sha256.Size || !bytes.Equal(requestDigest, firstRequestDigest) {
		t.Fatalf("request digest length=%d want=%d unchanged=%v", len(requestDigest), sha256.Size, bytes.Equal(requestDigest, firstRequestDigest))
	}
}

type issuedTokenReplayState struct {
	status                                      string
	version, authVersion                        int64
	tokens, securityEvents, audits, idempotency int
}

func readIssuedTokenReplayState(t *testing.T, ctx context.Context, pool interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, actorID, adminID uuid.UUID) issuedTokenReplayState {
	t.Helper()
	var state issuedTokenReplayState
	if err := pool.QueryRow(ctx, `SELECT status,version,auth_version FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&state.status, &state.version, &state.authVersion); err != nil {
		t.Fatal(err)
	}
	queries := []struct {
		query string
		out   *int
	}{
		{`SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1`, &state.tokens},
		{`SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, &state.securityEvents},
		{`SELECT count(*) FROM platform.audit_log WHERE module='identity' AND object_id=$1`, &state.audits},
		{`SELECT count(*) FROM identity.management_idempotency WHERE actor_admin_id=$1`, &state.idempotency},
	}
	for i, item := range queries {
		id := adminID
		if i == len(queries)-1 {
			id = actorID
		}
		if err := pool.QueryRow(ctx, item.query, id).Scan(item.out); err != nil {
			t.Fatal(err)
		}
	}
	return state
}

func TestAdministrationTamperedIssuanceContextCannotActivate(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "tamper-issuer@example.com", "issuer-phc")
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &fixedReader{value: 43})
	administration, _ := identityapp.NewAdministration(store, codec, []byte("idempotency-key-32-bytes-long!!!"), func() time.Time { return now }, uuid.New)
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Issuer", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "tamper-invitation"}}
	command := identityapp.CreateAdminCommand{Email: "tampered@example.com", DisplayName: "Tampered", IdempotencyKey: "create-tampered", Metadata: identityapp.RequestMetadata{RequestID: "create-tampered"}}
	grant, err := administration.CreateAdmin(ctx, actor, command)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE identity.admin_one_time_tokens SET issuance_context='changed-after-issuance' WHERE admin_id=$1`, grant.Admin.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = administration.CreateAdmin(ctx, actor, command); !domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
		t.Fatalf("tampered exact replay err=%v", err)
	}
	authentication, _ := identityapp.NewService(store, &managementHasher{}, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &fixedReader{value: 44}, []byte("fingerprint-key-32-bytes-long!!!!"))
	passwordValue, _ := secret.NewPassword("A strong activation password 42!")
	err = authentication.Activate(ctx, identityapp.ActivateCommand{Token: grant.Token, Password: passwordValue})
	if !domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
		t.Fatalf("tampered context err=%v", err)
	}
	var status string
	var credentials int
	var used bool
	_ = pool.QueryRow(ctx, `SELECT status FROM identity.admin_accounts WHERE id=$1`, grant.Admin.ID).Scan(&status)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_password_credentials WHERE admin_id=$1`, grant.Admin.ID).Scan(&credentials)
	_ = pool.QueryRow(ctx, `SELECT used_at IS NOT NULL FROM identity.admin_one_time_tokens WHERE admin_id=$1`, grant.Admin.ID).Scan(&used)
	if status != "invited" || credentials != 0 || used {
		t.Fatalf("status=%s credentials=%d used=%v", status, credentials, used)
	}
}

func TestAdministrationMissingWriteTargetsReturnNotFound(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "missing-writes@example.com", "issuer-phc")
	key, _ := secret.NewKey(1, []byte("01234567890123456789012345678901"))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &incrementReader{value: 61})
	administration, err := identityapp.NewAdministration(store, codec, []byte("idempotency-key-32-bytes-long!!!"), func() time.Time { return now }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Issuer", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}}
	missing := uuid.New()
	roleID := uuid.MustParse("10000000-0000-4000-8000-000000000002")
	cases := []struct {
		name string
		call func() error
	}{
		{"update admin", func() error {
			_, e := administration.UpdateAdmin(ctx, actor, missing, 1, "Missing", "zh-CN", "", "missing-update-admin")
			return e
		}},
		{"replace admin roles", func() error {
			_, e := administration.ReplaceAdminRoles(ctx, actor, missing, 1, []uuid.UUID{roleID}, "missing-admin-roles")
			return e
		}},
		{"disable admin", func() error {
			_, e := administration.DisableAdmin(ctx, actor, missing, 1, "missing-disable-admin")
			return e
		}},
		{"enable admin", func() error {
			_, e := administration.EnableAdmin(ctx, actor, missing, 1, "missing-enable-admin")
			return e
		}},
		{"invitation", func() error {
			_, e := administration.IssueInvitation(ctx, actor, missing, 1, "missing-invitation")
			return e
		}},
		{"password reset", func() error {
			_, e := administration.IssuePasswordReset(ctx, actor, missing, 1, "missing-password-reset")
			return e
		}},
		{"update role", func() error {
			_, e := administration.UpdateRole(ctx, actor, missing, 1, "Missing", "", "missing-update-role")
			return e
		}},
		{"replace role permissions", func() error {
			_, e := administration.ReplaceRolePermissions(ctx, actor, missing, 1, []domain.PermissionCode{domain.PermissionPOIRead}, "missing-role-permissions")
			return e
		}},
		{"disable role", func() error {
			_, e := administration.DisableRole(ctx, actor, missing, 1, "missing-disable-role")
			return e
		}},
		{"enable role", func() error {
			_, e := administration.EnableRole(ctx, actor, missing, 1, "missing-enable-role")
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !domain.IsCode(err, domain.CodeNotFound) {
				t.Fatalf("err=%v, want %s", err, domain.CodeNotFound)
			}
		})
	}
}

type managementHasher struct{}

func (*managementHasher) Verify(string, string) (bool, bool, error) { return true, false, nil }
func (*managementHasher) Hash(string) (string, error)               { return "managed-phc", nil }
func (*managementHasher) ValidHash(string) bool                     { return true }

type incrementReader struct{ value byte }

func (r *incrementReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.value
	}
	r.value++
	return len(p), nil
}

func TestAdministrationCreateAdminDurableReplayAndMismatch(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "actor@example.com", "phc")
	input := identityapp.CreateAdminInput{Actor: actorID, ActorName: "Actor", ActorSessionID: uuid.New(), ActorRoleCodes: []string{"system_administrator"}, AdminID: uuid.New(), Email: "new@example.com", EmailNormalized: "new@example.com", DisplayName: "New", Locale: "zh-CN", Note: "", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, Token: identityapp.IssuedToken{TokenID: bytesOf(11), KeyVersion: 1, Purpose: domain.TokenActivation, Context: "safe-context", ExpiresAt: now.Add(30 * time.Minute)}, TokenDigest: sha256.Sum256([]byte("bearer")), IdempotencyDigest: sha256.Sum256([]byte("idem")), RequestDigest: sha256.Sum256([]byte("request")), Now: now, Metadata: identityapp.RequestMetadata{RequestID: "request-1"}}
	first, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Admin.ID != second.Admin.ID || string(first.Token.TokenID) != string(second.Token.TokenID) {
		t.Fatalf("replay first=%#v second=%#v", first, second)
	}
	var admins, tokens, events, audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts WHERE email_normalized='new@example.com'`).Scan(&admins)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1`, input.AdminID).Scan(&tokens)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`, input.AdminID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1`, input.AdminID).Scan(&audits)
	if admins != 1 || tokens != 1 || events != 1 || audits != 1 {
		t.Fatalf("side effects admins=%d tokens=%d events=%d audits=%d", admins, tokens, events, audits)
	}
	input.RequestDigest = sha256.Sum256([]byte("different"))
	if _, err := store.CreateAdmin(ctx, input); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("mismatch err=%v", err)
	}
}

func TestAdministrationCompleteAdminAndRoleViewsRoundTripThroughReplayAuditAndEffectivePermissions(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "complete-actor@example.com", "phc")
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Actor", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "complete-fields"}}
	assignableRole := uuid.New()
	disabledRole := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,description,kind,status,protected) VALUES($1,'complete_role','Complete Role','Complete description','custom','active',false)`, assignableRole); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,description,kind,status,protected,disabled_at) VALUES($1,'disabled_role','Disabled Role','Disabled description','custom','disabled',false,now())`, disabledRole); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.role_permissions(role_id,permission_code) VALUES($1,'content.poi.read'),($1,'content.poi.write'),($1,'identity.admin.manage'),($2,'content.poi.publish')`, assignableRole, disabledRole); err != nil {
		t.Fatal(err)
	}
	adminID := uuid.New()
	input := identityapp.CreateAdminInput{Actor: actorID, ActorName: "Actor", ActorSessionID: actor.Principal.SessionID, ActorRoleCodes: actor.Principal.RoleCodes, AdminID: adminID, Email: "complete@example.com", EmailNormalized: "complete@example.com", DisplayName: "Complete", Locale: "en-US", Note: "Initial note", RoleIDs: []uuid.UUID{assignableRole}, Token: identityapp.IssuedToken{TokenID: bytesOf(131), KeyVersion: 1, Purpose: domain.TokenActivation, Context: "complete-context", ExpiresAt: now.Add(time.Hour)}, TokenDigest: sha256.Sum256([]byte("complete-token")), IdempotencyDigest: sha256.Sum256([]byte("complete-create-idem")), RequestDigest: sha256.Sum256([]byte("complete-create-request")), Now: now, Metadata: actor.Metadata}
	first, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := store.CreateAdmin(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	wantPermissions := []domain.PermissionCode{domain.PermissionPOIRead, domain.PermissionPOIWrite}
	if first.Admin.Locale != "en-US" || first.Admin.Note != "Initial note" || !slices.Equal(first.Admin.EffectivePermissions, wantPermissions) || !reflect.DeepEqual(first.Admin, replay.Admin) {
		t.Fatalf("create/replay first=%#v replay=%#v", first.Admin, replay.Admin)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$3)`, adminID, disabledRole, actorID); err != nil {
		t.Fatal(err)
	}
	withDisabledRole, err := store.GetAdmin(ctx, adminID, actor)
	if err != nil || !slices.Equal(withDisabledRole.EffectivePermissions, wantPermissions) {
		t.Fatalf("disabled role affected permissions=%v err=%v", withDisabledRole.EffectivePermissions, err)
	}
	deduplicatingRole := uuid.New()
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO identity.roles(id,code,display_name,kind,status,protected) VALUES($1,'deduplicating_role','Deduplicating Role','custom','active',false)`, []any{deduplicatingRole}},
		{`INSERT INTO identity.role_permissions(role_id,permission_code) VALUES($1,'content.poi.read')`, []any{deduplicatingRole}},
		{`INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,$2,$3)`, []any{adminID, deduplicatingRole, actorID}},
	} {
		if _, err := pool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	deduplicated, err := store.GetAdmin(ctx, adminID, actor)
	if err != nil || !slices.Equal(deduplicated.EffectivePermissions, wantPermissions) {
		t.Fatalf("multi-role permissions not deduplicated=%v err=%v", deduplicated.EffectivePermissions, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE identity.permissions SET status='retired',retired_at=now() WHERE code='content.poi.write'`); err != nil {
		t.Fatal(err)
	}
	retiredFiltered, err := store.GetAdmin(ctx, adminID, actor)
	if err != nil || !slices.Equal(retiredFiltered.EffectivePermissions, []domain.PermissionCode{domain.PermissionPOIRead}) {
		t.Fatalf("retired permission remained effective=%v err=%v", retiredFiltered.EffectivePermissions, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE identity.permissions SET status='active',retired_at=NULL WHERE code='content.poi.write'`); err != nil {
		t.Fatal(err)
	}
	conflict := input
	conflict.Locale, conflict.Note, conflict.RequestDigest = "zh-CN", "Changed", sha256.Sum256([]byte("complete-create-changed"))
	if _, err := store.CreateAdmin(ctx, conflict); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("create idempotency mismatch=%v", err)
	}
	afterCreateConflict, err := store.GetAdmin(ctx, adminID, actor)
	if err != nil || afterCreateConflict.Locale != "en-US" || afterCreateConflict.Note != "Initial note" || afterCreateConflict.Version != 1 {
		t.Fatalf("create conflict changed state=%#v err=%v", afterCreateConflict, err)
	}

	mutation := identityapp.AdminMutationInput{Actor: actor, Operation: identityapp.AdminUpdateProfile, AdminID: adminID, ExpectedVersion: 1, DisplayName: "Updated", Locale: "zh-TW", Note: "Updated note", IdempotencyDigest: sha256.Sum256([]byte("complete-update-idem")), RequestDigest: sha256.Sum256([]byte("complete-update-request")), Now: now.Add(time.Minute)}
	updated, err := store.MutateAdmin(ctx, mutation)
	if err != nil {
		t.Fatal(err)
	}
	updatedReplay, err := store.MutateAdmin(ctx, mutation)
	if err != nil || updated.Locale != "zh-TW" || updated.Note != "Updated note" || !reflect.DeepEqual(updated, updatedReplay) {
		t.Fatalf("update/replay updated=%#v replay=%#v err=%v", updated, updatedReplay, err)
	}
	changedMutation := mutation
	changedMutation.Note, changedMutation.RequestDigest = "Different note", sha256.Sum256([]byte("complete-update-changed"))
	if _, err := store.MutateAdmin(ctx, changedMutation); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("update idempotency mismatch=%v", err)
	}
	afterUpdateConflict, err := store.GetAdmin(ctx, adminID, actor)
	if err != nil || afterUpdateConflict.Locale != "zh-TW" || afterUpdateConflict.Note != "Updated note" || afterUpdateConflict.Version != 2 {
		t.Fatalf("update conflict changed state=%#v err=%v", afterUpdateConflict, err)
	}
	var before, after []byte
	if err := pool.QueryRow(ctx, `SELECT before_state,after_state FROM platform.audit_log WHERE action='identity.admin.update_profile' AND object_id=$1`, adminID).Scan(&before, &after); err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{before, after} {
		if !bytes.Contains(raw, []byte(`"Locale"`)) || !bytes.Contains(raw, []byte(`"Note"`)) || bytes.Contains(bytes.ToLower(raw), []byte("authversion")) || bytes.Contains(bytes.ToLower(raw), []byte("password")) {
			t.Fatalf("audit snapshot missing safe fields or exposes private fields: %s", raw)
		}
	}

	loginAt := now.Add(2 * time.Minute)
	login, err := store.CommitSuccessfulLogin(ctx, identityapp.CommitLogin{EmailNormalized: "complete-actor@example.com", AdminID: actorID, ExpectedPasswordHash: "phc", SessionID: uuid.New(), TokenDigest: sha256.Sum256([]byte("complete-login-session")), Now: loginAt, IdleExpiresAt: loginAt.Add(identityapp.IdleLifetime), AbsoluteExpiresAt: loginAt.Add(identityapp.AbsoluteLifetime), Metadata: identityapp.RequestMetadata{RequestID: "complete-login"}})
	if err != nil || login.ID == uuid.Nil {
		t.Fatalf("successful login=%#v err=%v", login, err)
	}
	got, err := store.GetAdmin(ctx, actorID, actor)
	if err != nil || got.LastLoginAt == nil || !got.LastLoginAt.Equal(loginAt) {
		t.Fatalf("last login=%v err=%v", got.LastLoginAt, err)
	}

	systemID := seedAdmin(t, ctx, pool, domain.AccountActive, "complete-system@example.com", "phc")
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id) VALUES($1,'10000000-0000-4000-8000-000000000001',$2)`, systemID, actorID)
	systemView, err := store.GetAdmin(ctx, systemID, actor)
	catalog, _ := domain.DefaultPermissionCatalog()
	if err != nil || !slices.Equal(systemView.EffectivePermissions, catalog.ActiveCodes()) {
		t.Fatalf("system effective permissions=%v err=%v", systemView.EffectivePermissions, err)
	}

	roleInput := identityapp.CreateRoleInput{Actor: actor, RoleID: uuid.New(), Code: "roundtrip_role", DisplayName: "Roundtrip", Description: "Created description", PermissionCodes: []domain.PermissionCode{domain.PermissionPOIRead}, IdempotencyDigest: sha256.Sum256([]byte("role-roundtrip-idem")), RequestDigest: sha256.Sum256([]byte("role-roundtrip-request")), Now: now}
	createdRole, err := store.CreateRole(ctx, roleInput)
	if err != nil {
		t.Fatal(err)
	}
	roleReplay, err := store.CreateRole(ctx, roleInput)
	if err != nil || createdRole.Description != "Created description" || createdRole.Kind != domain.RoleCustom || createdRole.Status != domain.RoleActive || createdRole.Protected || !reflect.DeepEqual(createdRole, roleReplay) {
		t.Fatalf("role create/replay created=%#v replay=%#v err=%v", createdRole, roleReplay, err)
	}
	changedRoleCreate := roleInput
	changedRoleCreate.Description, changedRoleCreate.RequestDigest = "Different description", sha256.Sum256([]byte("role-roundtrip-changed"))
	if _, err := store.CreateRole(ctx, changedRoleCreate); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("role create idempotency mismatch=%v", err)
	}
	afterRoleCreateConflict, err := store.GetRole(ctx, roleInput.RoleID, actor)
	if err != nil || afterRoleCreateConflict.Description != "Created description" || afterRoleCreateConflict.Version != 1 {
		t.Fatalf("role create conflict changed state=%#v err=%v", afterRoleCreateConflict, err)
	}
	roleMutation := identityapp.RoleMutationInput{Actor: actor, Operation: identityapp.RoleUpdateProfile, RoleID: roleInput.RoleID, ExpectedVersion: 1, DisplayName: "Roundtrip Updated", Description: "Updated description", IdempotencyDigest: sha256.Sum256([]byte("role-update-idem")), RequestDigest: sha256.Sum256([]byte("role-update-request")), Now: now.Add(time.Minute)}
	updatedRole, err := store.MutateRole(ctx, roleMutation)
	if err != nil || updatedRole.Description != "Updated description" {
		t.Fatalf("role update=%#v err=%v", updatedRole, err)
	}
	roleMutationReplay, err := store.MutateRole(ctx, roleMutation)
	if err != nil || !reflect.DeepEqual(updatedRole, roleMutationReplay) {
		t.Fatalf("role update replay=%#v err=%v", roleMutationReplay, err)
	}
	changedRoleUpdate := roleMutation
	changedRoleUpdate.Description, changedRoleUpdate.RequestDigest = "Different update", sha256.Sum256([]byte("role-update-changed"))
	if _, err := store.MutateRole(ctx, changedRoleUpdate); !domain.IsCode(err, domain.CodeVersionConflict) {
		t.Fatalf("role update idempotency mismatch=%v", err)
	}
	afterRoleUpdateConflict, err := store.GetRole(ctx, roleInput.RoleID, actor)
	if err != nil || afterRoleUpdateConflict.Description != "Updated description" || afterRoleUpdateConflict.Version != 2 {
		t.Fatalf("role update conflict changed state=%#v err=%v", afterRoleUpdateConflict, err)
	}
	builtIn, err := store.GetRole(ctx, uuid.MustParse("10000000-0000-4000-8000-000000000001"), actor)
	if err != nil || builtIn.Kind != domain.RoleSystemAdministrator || builtIn.Status != domain.RoleActive || !builtIn.Protected {
		t.Fatalf("built-in role=%#v err=%v", builtIn, err)
	}
}

func TestAdministrationConcurrentDisablePreservesLastSystemAdministrator(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	roleID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	first := seedAdmin(t, ctx, pool, domain.AccountActive, "first-root@example.com", "phc")
	second := seedAdmin(t, ctx, pool, domain.AccountActive, "second-root@example.com", "phc")
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id)VALUES($1,$3,$1),($2,$3,$2)`, first, second, roleID)
	errs := make(chan error, 2)
	for i, id := range []uuid.UUID{first, second} {
		go func(i int, id uuid.UUID) {
			_, err := store.MutateAdmin(ctx, identityapp.AdminMutationInput{Actor: identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: id, DisplayName: "Root", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "disable-concurrent"}}, Operation: identityapp.AdminDisable, AdminID: id, ExpectedVersion: 1, IdempotencyDigest: sha256.Sum256([]byte{byte(i + 1)}), RequestDigest: sha256.Sum256([]byte{byte(i + 3)}), Now: now})
			errs <- err
		}(i, id)
	}
	e1, e2 := <-errs, <-errs
	if (e1 == nil) == (e2 == nil) {
		t.Fatalf("errors=%v,%v", e1, e2)
	}
	if !(domain.IsCode(e1, domain.CodeLastSystemAdminRequired) || domain.IsCode(e2, domain.CodeLastSystemAdminRequired)) {
		t.Fatalf("missing final-holder error: %v,%v", e1, e2)
	}
	var holders int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.status='active' AND r.kind='system_administrator' AND r.status='active'`).Scan(&holders)
	if holders != 1 {
		t.Fatalf("holders=%d", holders)
	}
}

func TestAdministrationConcurrentRoleMutationAllowsOneExpectedVersion(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "role-actor@example.com", "phc")
	roleID := uuid.New()
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	_, err := pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,kind,status,protected,version) VALUES($1,'concurrent_role','Concurrent','custom','active',false,1)`, roleID)
	if err != nil {
		t.Fatal(err)
	}
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Actor", SessionID: uuid.New(), RoleCodes: []string{"role_operator"}}, Metadata: identityapp.RequestMetadata{RequestID: "concurrent-role"}}
	errs := make(chan error, 2)
	for i, name := range []string{"First", "Second"} {
		go func(i int, name string) {
			_, err := store.MutateRole(ctx, identityapp.RoleMutationInput{Actor: actor, Operation: identityapp.RoleUpdateProfile, RoleID: roleID, ExpectedVersion: 1, DisplayName: name, IdempotencyDigest: sha256.Sum256([]byte{byte(i + 81)}), RequestDigest: sha256.Sum256([]byte{byte(i + 91)}), Now: now})
			errs <- err
		}(i, name)
	}
	first, second := <-errs, <-errs
	if (first == nil) == (second == nil) {
		t.Fatalf("role mutation errors=%v,%v", first, second)
	}
	if !domain.IsCode(first, domain.CodeVersionConflict) && !domain.IsCode(second, domain.CodeVersionConflict) {
		t.Fatalf("missing version conflict errors=%v,%v", first, second)
	}
	var version int64
	_ = pool.QueryRow(ctx, `SELECT version FROM identity.roles WHERE id=$1`, roleID).Scan(&version)
	if version != 2 {
		t.Fatalf("version=%d", version)
	}
}

func TestAdministrationCreateRollsBackAllEffectsWhenAuditFails(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "rollback-actor@example.com", "phc")
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	adminID := uuid.New()
	input := identityapp.CreateAdminInput{Actor: actorID, ActorName: "Actor", ActorSessionID: uuid.New(), ActorRoleCodes: []string{"system_administrator"}, AdminID: adminID, Email: "rollback-target@example.com", EmailNormalized: "rollback-target@example.com", DisplayName: "Target", Locale: "zh-CN", Note: "", RoleIDs: []uuid.UUID{uuid.MustParse("10000000-0000-4000-8000-000000000002")}, Token: identityapp.IssuedToken{TokenID: bytesOf(31), KeyVersion: 1, Purpose: domain.TokenActivation, Context: "rollback-context", ExpiresAt: now.Add(30 * time.Minute)}, TokenDigest: sha256.Sum256([]byte("rollback-bearer")), IdempotencyDigest: sha256.Sum256([]byte("rollback-idem")), RequestDigest: sha256.Sum256([]byte("rollback-request")), Now: now, Metadata: identityapp.RequestMetadata{RequestID: string(make([]byte, 201))}}
	if _, err := store.CreateAdmin(ctx, input); err == nil {
		t.Fatal("invalid audit metadata accepted")
	}
	for _, query := range []string{`SELECT count(*) FROM identity.admin_accounts WHERE id=$1`, `SELECT count(*) FROM identity.admin_role_assignments WHERE admin_id=$1`, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1`, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1`} {
		var count int
		if err := pool.QueryRow(ctx, query, adminID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("partial side effect query=%s count=%d", query, count)
		}
	}
	var idempotency int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM identity.management_idempotency WHERE actor_admin_id=$1`, actorID).Scan(&idempotency); err != nil || idempotency != 0 {
		t.Fatalf("idempotency=%d err=%v", idempotency, err)
	}
}

func TestAdministrationReadAuditIsFailClosedAndWhitelisted(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-reader@example.com", "phc")
	targetID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-target@example.com", "phc")
	actor := identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Reader", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "read-request"}}
	if _, err := store.GetAdmin(ctx, targetID, actor); err != nil {
		t.Fatal(err)
	}
	var summary []byte
	if err := pool.QueryRow(ctx, `SELECT query_summary FROM platform.audit_log WHERE action='identity.admin.viewed' AND object_id=$1`, targetID).Scan(&summary); err != nil {
		t.Fatal(err)
	}
	if string(summary) != `{"count": 1, "limit": 0}` && string(summary) != `{"limit": 0, "count": 1}` {
		t.Fatalf("query summary=%s", summary)
	}
	_, _ = pool.Exec(ctx, `CREATE FUNCTION pg_temp.reject_identity_read_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='identity.admin.viewed' THEN RAISE EXCEPTION 'audit unavailable'; END IF; RETURN NEW; END $$`)
	_, _ = pool.Exec(ctx, `CREATE TRIGGER reject_identity_read_audit BEFORE INSERT ON platform.audit_log FOR EACH ROW EXECUTE FUNCTION pg_temp.reject_identity_read_audit()`)
	if _, err := store.GetAdmin(ctx, targetID, actor); err == nil {
		t.Fatal("sensitive read succeeded without durable access audit")
	}
}

func TestAdministrationRolePermissionChangeFansOutAuthVersionAndSessionRevocationOnce(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "fanout-actor@example.com", "phc")
	roleID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO identity.roles(id,code,display_name,kind,status,protected,version)VALUES($1,'fanout_role','Fanout','custom','active',false,1)`, roleID)
	adminIDs := []uuid.UUID{seedAdmin(t, ctx, pool, domain.AccountActive, "fanout-one@example.com", "phc"), seedAdmin(t, ctx, pool, domain.AccountActive, "fanout-two@example.com", "phc")}
	for i, adminID := range adminIDs {
		_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id)VALUES($1,$2,$3)`, adminID, roleID, actorID)
		digest := sha256.Sum256([]byte{byte(120 + i)})
		_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), adminID, digest[:], now, now.Add(time.Hour), now.Add(2*time.Hour))
	}
	input := identityapp.RoleMutationInput{Actor: identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Actor", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "fanout-role"}}, Operation: identityapp.RoleReplacePermissions, RoleID: roleID, ExpectedVersion: 1, PermissionCodes: []domain.PermissionCode{domain.PermissionPOIRead}, IdempotencyDigest: sha256.Sum256([]byte("fanout-idem")), RequestDigest: sha256.Sum256([]byte("fanout-request")), Now: now}
	first, err := store.MutateRole(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.MutateRole(ctx, input)
	if err != nil || first.Version != second.Version {
		t.Fatalf("replay first=%#v second=%#v err=%v", first, second, err)
	}
	for _, adminID := range adminIDs {
		var authVersion int64
		var activeSessions int
		_ = pool.QueryRow(ctx, `SELECT auth_version FROM identity.admin_accounts WHERE id=$1`, adminID).Scan(&authVersion)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1 AND revoked_at IS NULL`, adminID).Scan(&activeSessions)
		if authVersion != 2 || activeSessions != 0 {
			t.Fatalf("admin=%s auth=%d active_sessions=%d", adminID, authVersion, activeSessions)
		}
	}
	var events, audits, idempotency int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE event_kind='identity.role.replace_permissions'`).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE action='identity.role.replace_permissions' AND object_id=$1`, roleID).Scan(&audits)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.management_idempotency WHERE operation='role.replace_permissions' AND key_digest=$1`, input.IdempotencyDigest[:]).Scan(&idempotency)
	if events != 1 || audits != 1 || idempotency != 1 {
		t.Fatalf("events=%d audits=%d idempotency=%d", events, audits, idempotency)
	}
}

func TestAdministrationDisableRollsBackAllSecurityStateWhenAuditFails(t *testing.T) {
	ctx := context.Background()
	pool := identityTestPool(t, ctx)
	store := NewStore(pool)
	now := time.Now().UTC().Add(time.Second).Truncate(time.Microsecond)
	actorID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-failure-actor@example.com", "phc")
	targetID := seedAdmin(t, ctx, pool, domain.AccountActive, "audit-failure-target@example.com", "phc")
	sessionDigest := sha256.Sum256([]byte("audit-failure-session"))
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_sessions(id,admin_id,token_digest,issued_auth_version,created_at,last_seen_at,idle_expires_at,absolute_expires_at)VALUES($1,$2,$3,1,$4,$4,$5,$6)`, uuid.New(), targetID, sessionDigest[:], now, now.Add(time.Hour), now.Add(2*time.Hour))
	tokenDigest := sha256.Sum256([]byte("audit-failure-token"))
	idem := sha256.Sum256([]byte("audit-failure-token-idem"))
	_, _ = pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context)VALUES($1,$2,'password_reset',1,$3,$4,$5,$6,$7,'audit-failure-context')`, uuid.New(), targetID, bytesOf(55), tokenDigest[:], idem[:], now, now.Add(time.Hour))
	_, _ = pool.Exec(ctx, `CREATE FUNCTION identity.reject_management_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='identity.admin.disable' THEN RAISE EXCEPTION 'audit unavailable'; END IF; RETURN NEW; END $$`)
	_, _ = pool.Exec(ctx, `CREATE TRIGGER reject_management_audit BEFORE INSERT ON platform.audit_log FOR EACH ROW EXECUTE FUNCTION identity.reject_management_audit()`)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS reject_management_audit ON platform.audit_log; DROP FUNCTION IF EXISTS identity.reject_management_audit()`)
	})
	input := identityapp.AdminMutationInput{Actor: identityapp.ManagementActor{Principal: domain.AdminPrincipal{AdminID: actorID, DisplayName: "Actor", SessionID: uuid.New(), RoleCodes: []string{"system_administrator"}}, Metadata: identityapp.RequestMetadata{RequestID: "audit-failure"}}, Operation: identityapp.AdminDisable, AdminID: targetID, ExpectedVersion: 1, IdempotencyDigest: sha256.Sum256([]byte("disable-idem")), RequestDigest: sha256.Sum256([]byte("disable-request")), Now: now}
	if _, err := store.MutateAdmin(ctx, input); err == nil {
		t.Fatal("audit failure accepted")
	}
	var status string
	var version, authVersion int64
	var activeSessions, activeTokens, events, audits, idempotency int
	_ = pool.QueryRow(ctx, `SELECT status,version,auth_version FROM identity.admin_accounts WHERE id=$1`, targetID).Scan(&status, &version, &authVersion)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_sessions WHERE admin_id=$1 AND revoked_at IS NULL`, targetID).Scan(&activeSessions)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_one_time_tokens WHERE admin_id=$1 AND revoked_at IS NULL`, targetID).Scan(&activeTokens)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.security_events WHERE target_admin_id=$1 AND event_kind='identity.admin.disable'`, targetID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1 AND action='identity.admin.disable'`, targetID).Scan(&audits)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM identity.management_idempotency WHERE operation='admin.disable' AND key_digest=$1`, input.IdempotencyDigest[:]).Scan(&idempotency)
	if status != "active" || version != 1 || authVersion != 1 || activeSessions != 1 || activeTokens != 1 || events != 0 || audits != 0 || idempotency != 0 {
		t.Fatalf("status=%s version=%d auth=%d sessions=%d tokens=%d events=%d audits=%d idem=%d", status, version, authVersion, activeSessions, activeTokens, events, audits, idempotency)
	}
}

func bytesOf(value byte) []byte {
	out := make([]byte, 32)
	for i := range out {
		out[i] = value
	}
	return out
}
