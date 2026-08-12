package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestAuthenticationUsesUniformFailureAndVirtualHash(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	hasher := &fakeHasher{verifyMatch: false}
	store := &fakeStore{}
	service := newTestService(t, store, hasher, now)

	wrong, _ := secret.NewPassword("wrong password value")
	_, err := service.Login(context.Background(), LoginCommand{Email: "missing@example.com", Password: wrong, Metadata: RequestMetadata{RequestID: "req-login"}})
	if !domain.IsCode(err, domain.CodeInvalidCredentials) || hasher.verifiedHash != "virtual-phc" {
		t.Fatalf("missing login = err:%v hash:%q", err, hasher.verifiedHash)
	}
	store.login = &LoginRecord{AdminID: uuid.New(), Status: domain.AccountDisabled, PasswordHash: "stored-phc", AuthVersion: 1}
	_, err = service.Login(context.Background(), LoginCommand{Email: "DISABLED@EXAMPLE.COM", Password: wrong})
	if !domain.IsCode(err, domain.CodeInvalidCredentials) || hasher.verifiedHash != "virtual-phc" {
		t.Fatalf("disabled login = err:%v hash:%q", err, hasher.verifiedHash)
	}
}

func TestAuthenticationHashesBeforeShortCommitAndCreatesFreshSession(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	store := &fakeStore{login: &LoginRecord{AdminID: adminID, DisplayName: "Operator", Status: domain.AccountActive, PasswordHash: "old-phc", AuthVersion: 4}}
	hasher := &fakeHasher{verifyMatch: true, needsRehash: true, hashResult: "new-phc"}
	service := newTestService(t, store, hasher, now)

	correct, _ := secret.NewPassword("correct password value")
	grant, err := service.Login(context.Background(), LoginCommand{Email: " ADMIN@EXAMPLE.COM ", Password: correct, Metadata: RequestMetadata{RequestID: "req-login"}})
	if err != nil {
		t.Fatal(err)
	}
	if store.commitLogin.EmailNormalized != "admin@example.com" || store.commitLogin.ExpectedPasswordHash != "old-phc" || store.commitLogin.UpgradedPasswordHash != "new-phc" {
		t.Fatalf("commit login = %#v", store.commitLogin)
	}
	if store.commitLogin.Now != now || store.commitLogin.IdleExpiresAt != now.Add(30*time.Minute) || store.commitLogin.AbsoluteExpiresAt != now.Add(8*time.Hour) {
		t.Fatalf("session deadlines = %#v", store.commitLogin)
	}
	if grant.Session.ID == uuid.Nil || grant.Token.Digest() != store.commitLogin.TokenDigest {
		t.Fatal("fresh token/session not propagated")
	}
	if hasher.hashDuringStoreCall {
		t.Fatal("password hashing happened during store transaction")
	}
}

func TestAuthenticationResolveRereadsCurrentAuthorityAndTouchesConservatively(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	token, _ := secret.GenerateSessionToken(&repeatReader{value: 7})
	catalog, _ := domain.DefaultPermissionCatalog()
	roleID, adminID, sessionID := uuid.New(), uuid.New(), uuid.New()
	store := &fakeStore{resolved: &ResolvedSession{AdminID: adminID, DisplayName: "Operator", SessionID: sessionID, AuthVersion: 2, RoleGrants: []domain.RoleGrant{{ID: roleID, Code: "editor", Kind: domain.RoleCustom, Status: domain.RoleActive, Permissions: []domain.PermissionCode{domain.PermissionPOIRead}}}, Catalog: catalog, CreatedAt: now.Add(-time.Hour), LastSeenAt: now.Add(-6 * time.Minute), IdleExpiresAt: now.Add(24 * time.Minute), AbsoluteExpiresAt: now.Add(7 * time.Hour)}}
	service := newTestService(t, store, &fakeHasher{}, now)
	principal, view, err := service.ResolveSession(context.Background(), token, RequestMetadata{RequestID: "req-resolve"})
	if err != nil {
		t.Fatal(err)
	}
	if !principal.Allows(domain.PermissionPOIRead) || principal.Allows(domain.PermissionAdminManage) {
		t.Fatalf("principal = %#v", principal)
	}
	if !store.resolve.Touch || view.ID != sessionID {
		t.Fatalf("resolve input/view = %#v %#v", store.resolve, view)
	}

	store.resolved.LastSeenAt = now.Add(-4 * time.Minute)
	_, _, err = service.ResolveSession(context.Background(), token, RequestMetadata{})
	if err != nil || store.resolve.Touch {
		t.Fatalf("conservative touch = err:%v input:%#v", err, store.resolve)
	}
}

func TestAuthenticationTokenAndPasswordActionsDelegateAtomicTransitions(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID, sessionID := uuid.New(), uuid.New()
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 3})
	token, _ := codec.Issue(string(domain.TokenActivation), adminID.String())
	store := &fakeStore{oneTime: &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenActivation, TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour)}, credential: &CredentialRecord{AdminID: adminID, PasswordHash: "current-phc"}}
	hasher := &fakeHasher{verifyMatch: true, hashResult: "next-phc"}
	service := newTestServiceWithCodec(t, store, hasher, now, codec)

	new1, _ := secret.NewPassword("new password value 1")
	if err := service.Activate(context.Background(), ActivateCommand{Token: token, Password: new1}); err != nil {
		t.Fatal(err)
	}
	if store.activate.PasswordHash != "next-phc" || store.activate.AdminID != adminID {
		t.Fatalf("activate = %#v", store.activate)
	}

	principal := domain.AdminPrincipal{AdminID: adminID, SessionID: sessionID, AuthVersion: 1}
	current, _ := secret.NewPassword("current password value")
	new2, _ := secret.NewPassword("new password value 2")
	if err := service.ChangePassword(context.Background(), principal, ChangePasswordCommand{CurrentPassword: current, NewPassword: new2}); err != nil {
		t.Fatal(err)
	}
	if store.changePassword.ExpectedPasswordHash != "current-phc" || store.changePassword.NewPasswordHash != "next-phc" || !store.changePassword.RevokeAllSessions {
		t.Fatalf("change password = %#v", store.changePassword)
	}
}

func TestAuthorizationRecordDeniedKeepsDecisionAndReportsControlledFailure(t *testing.T) {
	store := &fakeStore{deniedErr: errors.New("database detail")}
	observer := &recordingObserver{}
	service := newTestService(t, store, &fakeHasher{}, time.Now()).Authorization(observer)
	principal := domain.AdminPrincipal{AdminID: uuid.New(), SessionID: uuid.New()}
	if err := service.RecordDenied(context.Background(), principal, domain.PermissionPOIWrite, RequestMetadata{RequestID: "attacker-controlled"}); err != nil {
		t.Fatalf("denied decision changed: %v", err)
	}
	if len(observer.events) != 1 || observer.events[0] != UnexpectedSecurityEventWrite {
		t.Fatalf("observer events = %#v", observer.events)
	}
}

func TestAuthenticationOwnSessionBoundaryAndResetPurpose(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID, otherID, sessionID := uuid.New(), uuid.New(), uuid.New()
	store := &fakeStore{}
	service := newTestService(t, store, &fakeHasher{}, now)
	principal := domain.AdminPrincipal{AdminID: adminID, SessionID: sessionID}
	result, err := service.RevokeOwnSession(context.Background(), principal, otherID)
	if err != nil || !result.Revoked || result.Current || store.revokedAdmin != adminID || store.revokedSession != otherID {
		t.Fatalf("own revoke=%#v err=%v", result, err)
	}
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 4})
	token, _ := codec.Issue(string(domain.TokenPasswordReset), adminID.String())
	resetStore := &fakeStore{oneTime: &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenPasswordReset, TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour), EmailNormalized: "admin@example.com"}}
	resetService := newTestServiceWithCodec(t, resetStore, &fakeHasher{hashResult: "reset-phc"}, now, codec)
	newPassword, _ := secret.NewPassword("reset password value")
	if err := resetService.ResetPassword(context.Background(), ResetPasswordCommand{Token: token, Password: newPassword}); err != nil {
		t.Fatal(err)
	}
	if resetStore.activate.Purpose != domain.TokenPasswordReset {
		t.Fatalf("reset purpose=%s", resetStore.activate.Purpose)
	}
}

type repeatReader struct{ value byte }

func (r *repeatReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.value
	}
	return len(p), nil
}

type fakeHasher struct {
	verifyMatch, needsRehash bool
	hashResult, verifiedHash string
	hashDuringStoreCall      bool
}

func (h *fakeHasher) Verify(_ string, encoded string) (bool, bool, error) {
	h.verifiedHash = encoded
	return h.verifyMatch, h.needsRehash, nil
}
func (h *fakeHasher) Hash(string) (string, error) { return h.hashResult, nil }

type fakeStore struct {
	login                        *LoginRecord
	resolved                     *ResolvedSession
	oneTime                      *OneTimeTokenRecord
	credential                   *CredentialRecord
	commitLogin                  CommitLogin
	resolve                      ResolveSessionInput
	activate                     ConsumePasswordToken
	changePassword               CommitPasswordChange
	deniedErr                    error
	revokedAdmin, revokedSession uuid.UUID
}

func (s *fakeStore) FindLogin(context.Context, string) (*LoginRecord, error) { return s.login, nil }
func (s *fakeStore) RecordLoginFailure(context.Context, LoginFailure) error  { return nil }
func (s *fakeStore) CommitSuccessfulLogin(_ context.Context, in CommitLogin) (SessionView, error) {
	s.commitLogin = in
	return SessionView{ID: in.SessionID, CreatedAt: in.Now, LastSeenAt: in.Now, IdleExpiresAt: in.IdleExpiresAt, AbsoluteExpiresAt: in.AbsoluteExpiresAt, Current: true}, nil
}
func (s *fakeStore) Resolve(_ context.Context, in ResolveSessionInput) (*ResolvedSession, error) {
	s.resolve = in
	return s.resolved, nil
}
func (s *fakeStore) ListOwnSessions(context.Context, uuid.UUID, time.Time) ([]SessionView, error) {
	return nil, nil
}
func (s *fakeStore) RevokeOwnSession(_ context.Context, adminID uuid.UUID, sessionID uuid.UUID, _ time.Time) (bool, error) {
	s.revokedAdmin, s.revokedSession = adminID, sessionID
	return true, nil
}
func (s *fakeStore) RevokeAllOwnSessions(context.Context, uuid.UUID, time.Time) error { return nil }
func (s *fakeStore) FindCredential(context.Context, uuid.UUID) (*CredentialRecord, error) {
	return s.credential, nil
}
func (s *fakeStore) CommitPasswordChange(_ context.Context, in CommitPasswordChange) error {
	s.changePassword = in
	return nil
}
func (s *fakeStore) FindOneTimeToken(context.Context, [32]byte) (*OneTimeTokenRecord, error) {
	return s.oneTime, nil
}
func (s *fakeStore) ConsumePasswordToken(_ context.Context, in ConsumePasswordToken) error {
	s.activate = in
	return nil
}
func (s *fakeStore) RecordDenied(context.Context, DeniedEvent) error { return s.deniedErr }

type recordingObserver struct{ events []UnexpectedCode }

func (o *recordingObserver) ObserveUnexpected(_ context.Context, code UnexpectedCode) {
	o.events = append(o.events, code)
}

func newTestService(t *testing.T, store Store, hasher PasswordHasher, now time.Time) *Service {
	t.Helper()
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 3})
	return newTestServiceWithCodec(t, store, hasher, now, codec)
}
func newTestServiceWithCodec(t *testing.T, store Store, hasher PasswordHasher, now time.Time, codec *secret.OneTimeTokenCodec) *Service {
	t.Helper()
	service, err := NewService(store, hasher, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &repeatReader{value: 9}, []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	return service
}
