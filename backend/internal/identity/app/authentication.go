package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"io"
	"net/mail"
	"strings"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

const (
	IdleLifetime     = 30 * time.Minute
	AbsoluteLifetime = 8 * time.Hour
	TouchInterval    = 5 * time.Minute
)

type PasswordHasher interface {
	Verify(value, encoded string) (match, needsRehash bool, err error)
	Hash(value string) (string, error)
	ValidHash(encoded string) bool
}

type LoginRecord struct {
	AdminID      uuid.UUID
	DisplayName  string
	Status       domain.AccountStatus
	PasswordHash string
	AuthVersion  int64
	LockedUntil  *time.Time
}

type LoginFailure struct {
	EmailNormalized    string
	AdminID            uuid.UUID
	Now                time.Time
	Metadata           RequestMetadata
	SubjectFingerprint [sha256.Size]byte
}

type LoginFailureOutcome uint8

const (
	LoginFailureOrdinary LoginFailureOutcome = iota
	LoginFailureNewlyLocked
	LoginFailureAlreadyLocked
)

type accountLockedError struct{ cause error }

func (e *accountLockedError) Error() string { return e.cause.Error() }
func (e *accountLockedError) Unwrap() error { return e.cause }

func NewAccountLockedError() error {
	return &accountLockedError{cause: &domain.Error{Code: domain.CodeInvalidCredentials}}
}

func IsAccountLocked(err error) bool {
	var target *accountLockedError
	return errors.As(err, &target)
}

type CommitLogin struct {
	EmailNormalized      string
	AdminID              uuid.UUID
	ExpectedPasswordHash string
	UpgradedPasswordHash string
	SessionID            uuid.UUID
	TokenDigest          [sha256.Size]byte
	Now                  time.Time
	IdleExpiresAt        time.Time
	AbsoluteExpiresAt    time.Time
	Metadata             RequestMetadata
}

type ResolveSessionInput struct {
	TokenDigest [sha256.Size]byte
	Now         time.Time
	Touch       bool
	Metadata    RequestMetadata
}

type ResolvedSession struct {
	AdminID           uuid.UUID
	DisplayName       string
	SessionID         uuid.UUID
	AuthVersion       int64
	RoleGrants        []domain.RoleGrant
	Catalog           domain.PermissionCatalog
	CreatedAt         time.Time
	LastSeenAt        time.Time
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time
}

type CredentialRecord struct {
	AdminID         uuid.UUID
	PasswordHash    string
	EmailNormalized string
}

type CommitPasswordChange struct {
	Actor                AuthenticatedActor
	ExpectedPasswordHash string
	NewPasswordHash      string
	Now                  time.Time
	RevokeAllSessions    bool
}

type AuthenticatedActor struct {
	Principal domain.AdminPrincipal
	Metadata  RequestMetadata
}

type RevokeSessionInput struct {
	Actor     AuthenticatedActor
	SessionID uuid.UUID
	Now       time.Time
}

type RevokeAllSessionsInput struct {
	Actor AuthenticatedActor
	Now   time.Time
}

type OneTimeTokenRecord struct {
	AdminID         uuid.UUID
	Purpose         domain.TokenPurpose
	TokenID         []byte
	KeyVersion      uint32
	IssuanceContext string
	Status          domain.TokenStatus
	ExpiresAt       time.Time
	EmailNormalized string
}

type ConsumePasswordToken struct {
	AdminID         uuid.UUID
	Purpose         domain.TokenPurpose
	TokenDigest     [sha256.Size]byte
	TokenID         []byte
	KeyVersion      uint32
	IssuanceContext string
	PasswordHash    string
	Now             time.Time
	Metadata        RequestMetadata
}

type DeniedEvent struct {
	AdminID    uuid.UUID
	SessionID  uuid.UUID
	Permission domain.PermissionCode
	Now        time.Time
	Metadata   RequestMetadata
}

type Store interface {
	FindLogin(context.Context, string) (*LoginRecord, error)
	RecordLoginFailure(context.Context, LoginFailure) (LoginFailureOutcome, error)
	CommitSuccessfulLogin(context.Context, CommitLogin) (SessionView, error)
	Resolve(context.Context, ResolveSessionInput) (*ResolvedSession, error)
	ListOwnSessions(context.Context, uuid.UUID, time.Time) ([]SessionView, error)
	RevokeOwnSession(context.Context, RevokeSessionInput) (bool, error)
	RevokeAllOwnSessions(context.Context, RevokeAllSessionsInput) error
	FindCredential(context.Context, uuid.UUID) (*CredentialRecord, error)
	CommitPasswordChange(context.Context, CommitPasswordChange) error
	FindOneTimeToken(context.Context, [sha256.Size]byte) (*OneTimeTokenRecord, error)
	ConsumePasswordToken(context.Context, ConsumePasswordToken) error
	RecordDenied(context.Context, DeniedEvent) error
}

type Clock func() time.Time
type IDGenerator func() uuid.UUID

type Service struct {
	store          Store
	hasher         PasswordHasher
	virtualHash    string
	codec          *secret.OneTimeTokenCodec
	now            Clock
	newID          IDGenerator
	random         io.Reader
	fingerprintKey []byte
	observer       UnexpectedObserver
}

func NewService(store Store, hasher PasswordHasher, virtualHash string, codec *secret.OneTimeTokenCodec, now Clock, newID IDGenerator, random io.Reader, fingerprintKey []byte, observers ...UnexpectedObserver) (*Service, error) {
	if store == nil || hasher == nil || virtualHash == "" || codec == nil || now == nil || newID == nil || random == nil || len(fingerprintKey) < 32 {
		return nil, errors.New("invalid identity application dependency")
	}
	service := &Service{store: store, hasher: hasher, virtualHash: virtualHash, codec: codec, now: now, newID: newID, random: random, fingerprintKey: append([]byte(nil), fingerprintKey...)}
	if len(observers) != 0 {
		service.observer = observers[0]
	}
	return service, nil
}

type LoginCommand struct {
	Email    string
	Password secret.Password
	Metadata RequestMetadata
}
type SessionGrant struct {
	Token   secret.SessionToken
	Session SessionView
}
type SessionView struct {
	ID                                                      uuid.UUID
	CreatedAt, LastSeenAt, IdleExpiresAt, AbsoluteExpiresAt time.Time
	Current                                                 bool
}

func normalizeEmail(value string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(normalized)
	return normalized, err == nil && address.Address == normalized && len(normalized) <= 320
}

func (s *Service) Login(ctx context.Context, command LoginCommand) (SessionGrant, error) {
	normalized, valid := normalizeEmail(command.Email)
	record, err := s.store.FindLogin(ctx, normalized)
	if err != nil {
		return SessionGrant{}, err
	}
	hash := s.virtualHash
	credentialValid := record != nil && s.hasher.ValidHash(record.PasswordHash)
	eligible := valid && record != nil && record.Status == domain.AccountActive && credentialValid && (record.LockedUntil == nil || !s.now().Before(*record.LockedUntil))
	if record != nil && record.Status == domain.AccountActive && !credentialValid && s.observer != nil {
		s.observer.ObserveUnexpected(context.Background(), UnexpectedCredentialData)
	}
	if eligible {
		hash = record.PasswordHash
	}
	match, rehash, verifyErr := s.hasher.Verify(command.Password.Expose(), hash)
	if verifyErr != nil {
		return SessionGrant{}, verifyErr
	}
	if !eligible || !match {
		failure := LoginFailure{EmailNormalized: normalized, Now: s.now(), Metadata: command.Metadata, SubjectFingerprint: s.fingerprint(normalized)}
		if record != nil {
			failure.AdminID = record.AdminID
		}
		outcome, err := s.store.RecordLoginFailure(ctx, failure)
		if err != nil {
			return SessionGrant{}, err
		}
		if outcome == LoginFailureNewlyLocked || outcome == LoginFailureAlreadyLocked {
			return SessionGrant{}, NewAccountLockedError()
		}
		return SessionGrant{}, &domain.Error{Code: domain.CodeInvalidCredentials}
	}
	var upgraded string
	if rehash {
		upgraded, err = s.hasher.Hash(command.Password.Expose())
		if err != nil {
			return SessionGrant{}, err
		}
	}
	token, err := secret.GenerateSessionToken(s.random)
	if err != nil {
		return SessionGrant{}, err
	}
	now := s.now()
	sessionID := s.newID()
	view, err := s.store.CommitSuccessfulLogin(ctx, CommitLogin{EmailNormalized: normalized, AdminID: record.AdminID, ExpectedPasswordHash: record.PasswordHash, UpgradedPasswordHash: upgraded, SessionID: sessionID, TokenDigest: token.Digest(), Now: now, IdleExpiresAt: now.Add(IdleLifetime), AbsoluteExpiresAt: now.Add(AbsoluteLifetime), Metadata: command.Metadata})
	if err != nil {
		return SessionGrant{}, err
	}
	return SessionGrant{Token: token, Session: view}, nil
}

func (s *Service) fingerprint(normalized string) [sha256.Size]byte {
	mac := hmac.New(sha256.New, s.fingerprintKey)
	_, _ = mac.Write([]byte(normalized))
	var out [sha256.Size]byte
	copy(out[:], mac.Sum(nil))
	return out
}

func (s *Service) ResolveSession(ctx context.Context, token secret.SessionToken, metadata RequestMetadata) (domain.AdminPrincipal, SessionView, error) {
	now := s.now()
	resolved, err := s.store.Resolve(ctx, ResolveSessionInput{TokenDigest: token.Digest(), Now: now, Metadata: metadata})
	if err != nil || resolved == nil {
		if err == nil {
			err = &domain.Error{Code: domain.CodeSessionInvalid}
		}
		return domain.AdminPrincipal{}, SessionView{}, err
	}
	touch := !now.Before(resolved.LastSeenAt.Add(TouchInterval))
	if touch {
		resolved, err = s.store.Resolve(ctx, ResolveSessionInput{TokenDigest: token.Digest(), Now: now, Touch: true, Metadata: metadata})
		if err != nil || resolved == nil {
			if err == nil {
				err = &domain.Error{Code: domain.CodeSessionInvalid}
			}
			return domain.AdminPrincipal{}, SessionView{}, err
		}
	}
	principal, err := domain.NewAdminPrincipal(resolved.AdminID, resolved.DisplayName, resolved.SessionID, resolved.AuthVersion, resolved.RoleGrants, resolved.Catalog)
	if err != nil {
		return domain.AdminPrincipal{}, SessionView{}, err
	}
	return principal, SessionView{ID: resolved.SessionID, CreatedAt: resolved.CreatedAt, LastSeenAt: resolved.LastSeenAt, IdleExpiresAt: resolved.IdleExpiresAt, AbsoluteExpiresAt: resolved.AbsoluteExpiresAt, Current: true}, nil
}

func (s *Service) CurrentSession(ctx context.Context, principal domain.AdminPrincipal) (SessionView, error) {
	views, err := s.ListOwnSessions(ctx, principal)
	if err != nil {
		return SessionView{}, err
	}
	for _, view := range views {
		if view.ID == principal.SessionID {
			view.Current = true
			return view, nil
		}
	}
	return SessionView{}, &domain.Error{Code: domain.CodeSessionInvalid}
}
func (s *Service) ListOwnSessions(ctx context.Context, principal domain.AdminPrincipal) ([]SessionView, error) {
	views, err := s.store.ListOwnSessions(ctx, principal.AdminID, s.now())
	if err != nil {
		return nil, err
	}
	for i := range views {
		views[i].Current = views[i].ID == principal.SessionID
	}
	return views, nil
}

type RevokeResult struct{ Revoked, Current bool }

func (s *Service) RevokeOwnSession(ctx context.Context, principal domain.AdminPrincipal, id uuid.UUID, metadata RequestMetadata) (RevokeResult, error) {
	revoked, err := s.store.RevokeOwnSession(ctx, RevokeSessionInput{Actor: AuthenticatedActor{Principal: principal, Metadata: metadata}, SessionID: id, Now: s.now()})
	return RevokeResult{Revoked: revoked, Current: id == principal.SessionID}, err
}
func (s *Service) RevokeAllOwnSessions(ctx context.Context, principal domain.AdminPrincipal, metadata RequestMetadata) error {
	return s.store.RevokeAllOwnSessions(ctx, RevokeAllSessionsInput{Actor: AuthenticatedActor{Principal: principal, Metadata: metadata}, Now: s.now()})
}

type ChangePasswordCommand struct {
	CurrentPassword, NewPassword secret.Password
	Metadata                     RequestMetadata
}

func (s *Service) ChangePassword(ctx context.Context, principal domain.AdminPrincipal, command ChangePasswordCommand) error {
	record, err := s.store.FindCredential(ctx, principal.AdminID)
	if err != nil || record == nil {
		if err != nil {
			return err
		}
		return &domain.Error{Code: domain.CodeInvalidCredentials}
	}
	match, _, err := s.hasher.Verify(command.CurrentPassword.Expose(), record.PasswordHash)
	if err != nil {
		return err
	}
	if !match {
		return &domain.Error{Code: domain.CodeInvalidCredentials}
	}
	if err := password.Validate(command.NewPassword.Expose(), record.EmailNormalized); err != nil {
		return err
	}
	encoded, err := s.hasher.Hash(command.NewPassword.Expose())
	if err != nil {
		return err
	}
	return s.store.CommitPasswordChange(ctx, CommitPasswordChange{Actor: AuthenticatedActor{Principal: principal, Metadata: command.Metadata}, ExpectedPasswordHash: record.PasswordHash, NewPasswordHash: encoded, Now: s.now(), RevokeAllSessions: true})
}

type ActivateCommand struct {
	Token    secret.OneTimeToken
	Password secret.Password
	Metadata RequestMetadata
}
type ResetPasswordCommand = ActivateCommand

func (s *Service) Activate(ctx context.Context, command ActivateCommand) error {
	return s.consumePasswordToken(ctx, command, domain.TokenActivation)
}
func (s *Service) ResetPassword(ctx context.Context, command ResetPasswordCommand) error {
	return s.consumePasswordToken(ctx, command, domain.TokenPasswordReset)
}
func (s *Service) consumePasswordToken(ctx context.Context, command ActivateCommand, purpose domain.TokenPurpose) error {
	record, err := s.store.FindOneTimeToken(ctx, command.Token.Digest())
	if err != nil || record == nil {
		if err != nil {
			return err
		}
		return &domain.Error{Code: domain.CodeOneTimeTokenInvalid}
	}
	now := s.now()
	if record.Purpose != purpose || record.Status != domain.TokenIssued || !now.Before(record.ExpiresAt) || record.KeyVersion != command.Token.KeyVersion() || !hmac.Equal(record.TokenID, command.Token.TokenID()) || record.IssuanceContext == "" || !s.codec.Verify(command.Token, string(purpose), record.IssuanceContext) {
		return &domain.Error{Code: domain.CodeOneTimeTokenInvalid}
	}
	if err := password.Validate(command.Password.Expose(), record.EmailNormalized); err != nil {
		return err
	}
	encoded, err := s.hasher.Hash(command.Password.Expose())
	if err != nil {
		return err
	}
	return s.store.ConsumePasswordToken(ctx, ConsumePasswordToken{AdminID: record.AdminID, Purpose: purpose, TokenDigest: command.Token.Digest(), TokenID: command.Token.TokenID(), KeyVersion: command.Token.KeyVersion(), IssuanceContext: record.IssuanceContext, PasswordHash: encoded, Now: now, Metadata: command.Metadata})
}
