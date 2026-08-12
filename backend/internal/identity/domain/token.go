package domain

import (
	"time"

	"github.com/google/uuid"
)

type TokenPurpose string
type TokenStatus string

const (
	TokenActivation    TokenPurpose = "activation"
	TokenPasswordReset TokenPurpose = "password_reset"
	TokenIssued        TokenStatus  = "issued"
	TokenUsed          TokenStatus  = "used"
	TokenRevoked       TokenStatus  = "revoked"
)

type OneTimeToken struct {
	ID        uuid.UUID
	AdminID   uuid.UUID
	Purpose   TokenPurpose
	IssuedAt  time.Time
	ExpiresAt time.Time
	Status    TokenStatus
	UsedAt    *time.Time
	RevokedAt *time.Time
}

func NewOneTimeToken(id, adminID uuid.UUID, purpose TokenPurpose, issuedAt, expiresAt time.Time, status TokenStatus) (OneTimeToken, error) {
	return RehydrateOneTimeToken(id, adminID, purpose, issuedAt, expiresAt, status, nil, nil)
}

func RehydrateOneTimeToken(id, adminID uuid.UUID, purpose TokenPurpose, issuedAt, expiresAt time.Time, status TokenStatus, usedAt, revokedAt *time.Time) (OneTimeToken, error) {
	if id == uuid.Nil || adminID == uuid.Nil || (purpose != TokenActivation && purpose != TokenPasswordReset) || !expiresAt.After(issuedAt) {
		return OneTimeToken{}, invalid()
	}
	validUsed := usedAt != nil && !usedAt.Before(issuedAt) && !usedAt.After(expiresAt)
	validRevoked := revokedAt != nil && !revokedAt.Before(issuedAt)
	if status == TokenIssued && (usedAt != nil || revokedAt != nil) ||
		status == TokenUsed && (!validUsed || revokedAt != nil) ||
		status == TokenRevoked && (!validRevoked || usedAt != nil) ||
		status != TokenIssued && status != TokenUsed && status != TokenRevoked {
		return OneTimeToken{}, invalid()
	}
	return OneTimeToken{ID: id, AdminID: adminID, Purpose: purpose, IssuedAt: issuedAt, ExpiresAt: expiresAt, Status: status, UsedAt: usedAt, RevokedAt: revokedAt}, nil
}

func (t *OneTimeToken) Use(at time.Time) error {
	if t.Status != TokenIssued || at.Before(t.IssuedAt) || !at.Before(t.ExpiresAt) {
		return &Error{Code: CodeOneTimeTokenInvalid}
	}
	t.Status, t.UsedAt = TokenUsed, &at
	return nil
}

func (t *OneTimeToken) Revoke(at time.Time) error {
	if t.Status != TokenIssued || at.Before(t.IssuedAt) {
		return &Error{Code: CodeOneTimeTokenInvalid}
	}
	t.Status, t.RevokedAt = TokenRevoked, &at
	return nil
}
