package app

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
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

func TestAuthenticationLockedOutcomeRemainsInvalidCredentialsButIsInternallyClassifiable(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	store := &fakeStore{login: &LoginRecord{AdminID: adminID, DisplayName: "Operator", Status: domain.AccountActive, PasswordHash: "stored-phc", AuthVersion: 1}, loginFailureOutcome: LoginFailureAlreadyLocked}
	service := newTestService(t, store, &fakeHasher{verifyMatch: false}, now)
	wrong, _ := secret.NewPassword("wrong password value")
	_, err := service.Login(context.Background(), LoginCommand{Email: "admin@example.com", Password: wrong, Metadata: RequestMetadata{RequestID: "locked-login"}})
	if !domain.IsCode(err, domain.CodeInvalidCredentials) || !IsAccountLocked(err) {
		t.Fatalf("locked login err=%v invalid=%v locked=%v", err, domain.IsCode(err, domain.CodeInvalidCredentials), IsAccountLocked(err))
	}

	store.loginFailureOutcome = LoginFailureOrdinary
	_, err = service.Login(context.Background(), LoginCommand{Email: "admin@example.com", Password: wrong, Metadata: RequestMetadata{RequestID: "ordinary-login"}})
	if !domain.IsCode(err, domain.CodeInvalidCredentials) || IsAccountLocked(err) {
		t.Fatalf("ordinary login err=%v invalid=%v locked=%v", err, domain.IsCode(err, domain.CodeInvalidCredentials), IsAccountLocked(err))
	}
}

func TestAuthenticationPropagatesLockedOutcomeDiscoveredDuringSuccessfulCommit(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	store := &fakeStore{
		login:          &LoginRecord{AdminID: adminID, DisplayName: "Operator", Status: domain.AccountActive, PasswordHash: "stored-phc", AuthVersion: 1},
		commitLoginErr: NewAccountLockedError(),
	}
	service := newTestService(t, store, &fakeHasher{verifyMatch: true}, now)
	correct, _ := secret.NewPassword("correct password value")
	_, err := service.Login(context.Background(), LoginCommand{Email: "admin@example.com", Password: correct, Metadata: RequestMetadata{RequestID: "locked-during-commit"}})
	if !domain.IsCode(err, domain.CodeInvalidCredentials) || !IsAccountLocked(err) {
		t.Fatalf("commit-time locked login err=%v invalid=%v locked=%v", err, domain.IsCode(err, domain.CodeInvalidCredentials), IsAccountLocked(err))
	}
}

func TestAuthenticationMissingOrMalformedCredentialUsesOneVirtualHashAndControlledObservation(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	observer := &recordingObserver{}
	adminID := uuid.New()
	store := &fakeStore{login: &LoginRecord{AdminID: adminID, DisplayName: "Operator", Status: domain.AccountActive, AuthVersion: 1}}
	hasher := &fakeHasher{verifyErrByHash: map[string]error{"malformed-phc": password.ErrInvalidHash}}
	service := newTestServiceWithObserver(t, store, hasher, now, observer)
	value, _ := secret.NewPassword("wrong password value")
	for _, credential := range []string{"", "malformed-phc"} {
		store.login.PasswordHash = credential
		hasher.verifiedHashes = nil
		_, err := service.Login(context.Background(), LoginCommand{Email: "admin@example.com", Password: value})
		if !domain.IsCode(err, domain.CodeInvalidCredentials) {
			t.Fatalf("credential %q err=%v", credential, err)
		}
		if len(hasher.verifiedHashes) != 1 || hasher.verifiedHashes[0] != "virtual-phc" {
			t.Fatalf("credential %q verified=%v", credential, hasher.verifiedHashes)
		}
	}
	if len(observer.events) != 2 || observer.events[0] != UnexpectedCredentialData {
		t.Fatalf("observer=%v", observer.events)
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

func TestAuthenticationDoesNotRewriteCredentialWhenHasherDoesNotRequestUpgrade(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	store := &fakeStore{login: &LoginRecord{AdminID: adminID, DisplayName: "Operator", Status: domain.AccountActive, PasswordHash: "strong-or-incomparable-phc", AuthVersion: 1}}
	hasher := &fakeHasher{verifyMatch: true, needsRehash: false, hashResult: "must-not-be-used"}
	service := newTestService(t, store, hasher, now)
	passwordValue, _ := secret.NewPassword("correct password value")
	if _, err := service.Login(context.Background(), LoginCommand{Email: "admin@example.com", Password: passwordValue}); err != nil {
		t.Fatal(err)
	}
	if hasher.hashCalls != 0 || store.commitLogin.UpgradedPasswordHash != "" {
		t.Fatalf("non-weak credential was rewritten: hash calls=%d commit=%#v", hasher.hashCalls, store.commitLogin)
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
	store := &fakeStore{oneTime: &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenActivation, TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), IssuanceContext: adminID.String(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour)}, credential: &CredentialRecord{AdminID: adminID, PasswordHash: "current-phc"}}
	hasher := &fakeHasher{verifyMatch: true, hashResult: "next-phc"}
	service := newTestServiceWithCodec(t, store, hasher, now, codec)

	new1, _ := secret.NewPassword("new password value 1")
	if err := service.Activate(context.Background(), ActivateCommand{Token: token, Password: new1}); err != nil {
		t.Fatal(err)
	}
	if store.activate.PasswordHash != "next-phc" || store.activate.AdminID != adminID {
		t.Fatalf("activate = %#v", store.activate)
	}

	principal := domain.AdminPrincipal{AdminID: adminID, DisplayName: "Operator", SessionID: sessionID, AuthVersion: 1, RoleCodes: []string{"operator"}}
	current, _ := secret.NewPassword("current password value")
	new2, _ := secret.NewPassword("new password value 2")
	passwordMetadata := RequestMetadata{RequestID: "change-password-request"}
	if err := service.ChangePassword(context.Background(), principal, ChangePasswordCommand{CurrentPassword: current, NewPassword: new2, Metadata: passwordMetadata}); err != nil {
		t.Fatal(err)
	}
	if store.changePassword.ExpectedPasswordHash != "current-phc" || store.changePassword.NewPasswordHash != "next-phc" || !store.changePassword.RevokeAllSessions || store.changePassword.Actor.Principal.SessionID != sessionID || store.changePassword.Actor.Metadata != passwordMetadata {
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
	principal := domain.AdminPrincipal{AdminID: adminID, DisplayName: "Operator", SessionID: sessionID, RoleCodes: []string{"operator"}}
	metadata := RequestMetadata{RequestID: "revoke-session-request"}
	result, err := service.RevokeOwnSession(context.Background(), principal, otherID, metadata)
	if err != nil || !result.Revoked || result.Current || store.revokeSession.Actor.Principal.SessionID != sessionID || store.revokeSession.Actor.Metadata != metadata || store.revokeSession.SessionID != otherID {
		t.Fatalf("own revoke=%#v err=%v", result, err)
	}
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 4})
	token, _ := codec.Issue(string(domain.TokenPasswordReset), adminID.String())
	resetStore := &fakeStore{oneTime: &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenPasswordReset, TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), IssuanceContext: adminID.String(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour), EmailNormalized: "admin@example.com"}}
	resetService := newTestServiceWithCodec(t, resetStore, &fakeHasher{hashResult: "reset-phc"}, now, codec)
	newPassword, _ := secret.NewPassword("reset password value")
	if err := resetService.ResetPassword(context.Background(), ResetPasswordCommand{Token: token, Password: newPassword}); err != nil {
		t.Fatal(err)
	}
	if resetStore.activate.Purpose != domain.TokenPasswordReset {
		t.Fatalf("reset purpose=%s", resetStore.activate.Purpose)
	}
}

func TestAuthenticationTokenConsumeUsesBearerSigningInputs(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 5})
	token, _ := codec.Issue(string(domain.TokenActivation), adminID.String())
	store := &fakeStore{oneTime: &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenActivation, TokenID: bytes.Repeat([]byte{9}, 32), KeyVersion: 99, IssuanceContext: adminID.String(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour)}}
	service := newTestServiceWithCodec(t, store, &fakeHasher{hashResult: "phc"}, now, codec)
	passwordValue, _ := secret.NewPassword("activation password value")
	if err := service.Activate(context.Background(), ActivateCommand{Token: token, Password: passwordValue}); !domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
		t.Fatalf("mismatched activation err=%v", err)
	}
	if store.consumeCalls != 0 {
		t.Fatalf("mismatched activation reached consume %d", store.consumeCalls)
	}
	reset, _ := codec.Issue(string(domain.TokenPasswordReset), adminID.String())
	store.oneTime = &OneTimeTokenRecord{AdminID: adminID, Purpose: domain.TokenPasswordReset, TokenID: reset.TokenID(), KeyVersion: reset.KeyVersion() + 1, IssuanceContext: adminID.String(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour)}
	if err := service.ResetPassword(context.Background(), ResetPasswordCommand{Token: reset, Password: passwordValue}); !domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
		t.Fatalf("mismatched reset err=%v", err)
	}
}

func TestAuthenticationTokenConsumeUsesPersistedIssuanceContext(t *testing.T) {
	now := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	adminID := uuid.New()
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 6})
	issuanceContext := "activation|actor|target|admin.create|idempotency-digest|request-digest"
	token, _ := codec.Issue(string(domain.TokenActivation), issuanceContext)
	store := &fakeStore{oneTime: &OneTimeTokenRecord{
		AdminID: adminID, Purpose: domain.TokenActivation, TokenID: token.TokenID(),
		KeyVersion: token.KeyVersion(), Status: domain.TokenIssued, ExpiresAt: now.Add(time.Hour),
		EmailNormalized: "admin@example.com", IssuanceContext: issuanceContext,
	}}
	service := newTestServiceWithCodec(t, store, &fakeHasher{hashResult: "phc"}, now, codec)
	passwordValue, _ := secret.NewPassword("activation password value")
	if err := service.Activate(context.Background(), ActivateCommand{Token: token, Password: passwordValue}); err != nil {
		t.Fatal(err)
	}
	if store.activate.IssuanceContext != issuanceContext {
		t.Fatalf("consume context=%q", store.activate.IssuanceContext)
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
	hashCalls                int
	verifiedHashes           []string
	verifyErrByHash          map[string]error
}

func (h *fakeHasher) Verify(_ string, encoded string) (bool, bool, error) {
	h.verifiedHash = encoded
	h.verifiedHashes = append(h.verifiedHashes, encoded)
	if err := h.verifyErrByHash[encoded]; err != nil {
		return false, false, err
	}
	return h.verifyMatch, h.needsRehash, nil
}
func (h *fakeHasher) Hash(string) (string, error) { h.hashCalls++; return h.hashResult, nil }
func (h *fakeHasher) ValidHash(encoded string) bool {
	return encoded != "" && encoded != "malformed-phc"
}

type fakeStore struct {
	login               *LoginRecord
	resolved            *ResolvedSession
	oneTime             *OneTimeTokenRecord
	credential          *CredentialRecord
	commitLogin         CommitLogin
	commitLoginErr      error
	resolve             ResolveSessionInput
	activate            ConsumePasswordToken
	changePassword      CommitPasswordChange
	deniedErr           error
	revokeSession       RevokeSessionInput
	revokeAll           RevokeAllSessionsInput
	consumeCalls        int
	loginFailureOutcome LoginFailureOutcome
}

func (s *fakeStore) FindLogin(context.Context, string) (*LoginRecord, error) { return s.login, nil }
func (s *fakeStore) RecordLoginFailure(context.Context, LoginFailure) (LoginFailureOutcome, error) {
	return s.loginFailureOutcome, nil
}
func (s *fakeStore) CommitSuccessfulLogin(_ context.Context, in CommitLogin) (SessionView, error) {
	s.commitLogin = in
	return SessionView{ID: in.SessionID, CreatedAt: in.Now, LastSeenAt: in.Now, IdleExpiresAt: in.IdleExpiresAt, AbsoluteExpiresAt: in.AbsoluteExpiresAt, Current: true}, s.commitLoginErr
}
func (s *fakeStore) Resolve(_ context.Context, in ResolveSessionInput) (*ResolvedSession, error) {
	s.resolve = in
	return s.resolved, nil
}
func (s *fakeStore) ListOwnSessions(context.Context, uuid.UUID, time.Time) ([]SessionView, error) {
	return nil, nil
}
func (s *fakeStore) RevokeOwnSession(_ context.Context, in RevokeSessionInput) (bool, error) {
	s.revokeSession = in
	return true, nil
}
func (s *fakeStore) RevokeAllOwnSessions(_ context.Context, in RevokeAllSessionsInput) error {
	s.revokeAll = in
	return nil
}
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
	s.consumeCalls++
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
	return newTestServiceWithCodecAndObserver(t, store, hasher, now, codec, nil)
}
func newTestServiceWithObserver(t *testing.T, store Store, hasher PasswordHasher, now time.Time, observer UnexpectedObserver) *Service {
	t.Helper()
	key, _ := secret.NewKey(1, make([]byte, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, &repeatReader{value: 3})
	return newTestServiceWithCodecAndObserver(t, store, hasher, now, codec, observer)
}
func newTestServiceWithCodecAndObserver(t *testing.T, store Store, hasher PasswordHasher, now time.Time, codec *secret.OneTimeTokenCodec, observer UnexpectedObserver) *Service {
	t.Helper()
	service, err := NewService(store, hasher, "virtual-phc", codec, func() time.Time { return now }, uuid.New, &repeatReader{value: 9}, []byte("01234567890123456789012345678901"), observer)
	if err != nil {
		t.Fatal(err)
	}
	return service
}
