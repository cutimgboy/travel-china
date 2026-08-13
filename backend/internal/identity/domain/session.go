package domain

import (
	"time"

	"github.com/google/uuid"
)

type SessionStatus string

const (
	SessionActive  SessionStatus = "active"
	SessionRevoked SessionStatus = "revoked"
)

type Session struct {
	ID                uuid.UUID
	AdminID           uuid.UUID
	IssuedAuthVersion int64
	CreatedAt         time.Time
	LastSeenAt        time.Time
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time
	Status            SessionStatus
	RevokedAt         *time.Time
	RevokedReason     string
}

func NewSession(id, adminID uuid.UUID, authVersion int64, createdAt, lastSeenAt, idleExpiresAt, absoluteExpiresAt time.Time, status SessionStatus) (Session, error) {
	return RehydrateSession(id, adminID, authVersion, createdAt, lastSeenAt, idleExpiresAt, absoluteExpiresAt, status, nil, "")
}

func RehydrateSession(id, adminID uuid.UUID, authVersion int64, createdAt, lastSeenAt, idleExpiresAt, absoluteExpiresAt time.Time, status SessionStatus, revokedAt *time.Time, revokedReason string) (Session, error) {
	if id == uuid.Nil || adminID == uuid.Nil || authVersion <= 0 || lastSeenAt.Before(createdAt) || !idleExpiresAt.After(lastSeenAt) || !absoluteExpiresAt.After(createdAt) || idleExpiresAt.After(absoluteExpiresAt) {
		return Session{}, invalid()
	}
	if status == SessionActive && (revokedAt != nil || revokedReason != "") ||
		status == SessionRevoked && (revokedAt == nil || revokedAt.Before(createdAt) || revokedReason == "") ||
		status != SessionActive && status != SessionRevoked {
		return Session{}, invalid()
	}
	return Session{ID: id, AdminID: adminID, IssuedAuthVersion: authVersion, CreatedAt: createdAt, LastSeenAt: lastSeenAt, IdleExpiresAt: idleExpiresAt, AbsoluteExpiresAt: absoluteExpiresAt, Status: status, RevokedAt: revokedAt, RevokedReason: revokedReason}, nil
}

func (s Session) ValidAt(at time.Time, authVersion int64) bool {
	return s.Status == SessionActive && s.IssuedAuthVersion == authVersion && at.Before(s.IdleExpiresAt) && at.Before(s.AbsoluteExpiresAt)
}

func (s *Session) Revoke(at time.Time, reason string) {
	if s.Status != SessionActive {
		return
	}
	s.Status, s.RevokedAt, s.RevokedReason = SessionRevoked, &at, reason
}
