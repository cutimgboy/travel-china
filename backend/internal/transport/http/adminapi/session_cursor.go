package adminapi

import (
	"encoding/json"
	"errors"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/google/uuid"
)

const sessionCursorVersion = 1

var errSessionCursor = errors.New("invalid administrator Session cursor")

const sessionCursorDomain = "travel-china/admin-session-cursor/v1\x00"

type SessionCursorCodec struct{ envelope *signedCursorEnvelope }

type sessionCursorPayload struct {
	Version    int    `json:"v"`
	AdminID    string `json:"a"`
	LastSeenAt string `json:"t"`
	SessionID  string `json:"s"`
}

type sessionCursor struct {
	LastSeenAt time.Time
	SessionID  uuid.UUID
}

func NewSessionCursorCodec(key []byte) (*SessionCursorCodec, error) {
	if len(key) < 32 {
		return nil, errors.New("administrator Session cursor key requires at least 32 bytes")
	}
	envelope, err := newSignedCursorEnvelope(key, sessionCursorDomain)
	if err != nil {
		return nil, errors.New("administrator Session cursor key requires at least 32 bytes")
	}
	return &SessionCursorCodec{envelope: envelope}, nil
}

func (c *SessionCursorCodec) Encode(adminID uuid.UUID, session identityapp.SessionView) string {
	if c == nil || adminID == uuid.Nil || session.ID == uuid.Nil || session.LastSeenAt.IsZero() {
		return ""
	}
	payload, _ := json.Marshal(sessionCursorPayload{Version: sessionCursorVersion, AdminID: adminID.String(), LastSeenAt: session.LastSeenAt.UTC().Format(time.RFC3339Nano), SessionID: session.ID.String()})
	return c.envelope.Encode(payload)
}

func (c *SessionCursorCodec) Decode(value string, adminID uuid.UUID) (sessionCursor, error) {
	if c == nil || adminID == uuid.Nil {
		return sessionCursor{}, errSessionCursor
	}
	raw, err := c.envelope.Decode(value)
	if err != nil {
		return sessionCursor{}, errSessionCursor
	}
	var payload sessionCursorPayload
	if err := json.Unmarshal(raw, &payload); err != nil || payload.Version != sessionCursorVersion || payload.AdminID != adminID.String() {
		return sessionCursor{}, errSessionCursor
	}
	lastSeenAt, err := time.Parse(time.RFC3339Nano, payload.LastSeenAt)
	if err != nil || lastSeenAt.IsZero() || lastSeenAt.UTC().Format(time.RFC3339Nano) != payload.LastSeenAt {
		return sessionCursor{}, errSessionCursor
	}
	sessionID, err := uuid.Parse(payload.SessionID)
	if err != nil || sessionID == uuid.Nil || sessionID.String() != payload.SessionID {
		return sessionCursor{}, errSessionCursor
	}
	return sessionCursor{LastSeenAt: lastSeenAt.UTC(), SessionID: sessionID}, nil
}
