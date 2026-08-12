package adminapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/google/uuid"
)

const sessionCursorVersion = 1

var errSessionCursor = errors.New("invalid administrator Session cursor")

type SessionCursorCodec struct{ key []byte }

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
	return &SessionCursorCodec{key: append([]byte(nil), key...)}, nil
}

func (c *SessionCursorCodec) Encode(adminID uuid.UUID, session identityapp.SessionView) string {
	if c == nil || adminID == uuid.Nil || session.ID == uuid.Nil || session.LastSeenAt.IsZero() {
		return ""
	}
	payload, _ := json.Marshal(sessionCursorPayload{Version: sessionCursorVersion, AdminID: adminID.String(), LastSeenAt: session.LastSeenAt.UTC().Format(time.RFC3339Nano), SessionID: session.ID.String()})
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	signature := c.sign(encoded)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func (c *SessionCursorCodec) Decode(value string, adminID uuid.UUID) (sessionCursor, error) {
	if c == nil || adminID == uuid.Nil || strings.Count(value, ".") != 1 {
		return sessionCursor{}, errSessionCursor
	}
	parts := strings.SplitN(value, ".", 2)
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(signature) != sha256.Size || base64.RawURLEncoding.EncodeToString(signature) != parts[1] || !hmac.Equal(signature, c.sign(parts[0])) {
		return sessionCursor{}, errSessionCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != parts[0] {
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

func (c *SessionCursorCodec) sign(encoded string) []byte {
	mac := hmac.New(sha256.New, c.key)
	_, _ = mac.Write([]byte("travel-china/admin-session-cursor/v1\x00"))
	_, _ = mac.Write([]byte(encoded))
	return mac.Sum(nil)
}
