package adminapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

var errSignedCursor = errors.New("invalid signed cursor")

type signedCursorEnvelope struct {
	key    []byte
	domain string
}

func newSignedCursorEnvelope(key []byte, domain string) (*signedCursorEnvelope, error) {
	if len(key) < 32 || domain == "" {
		return nil, errSignedCursor
	}
	return &signedCursorEnvelope{key: append([]byte(nil), key...), domain: domain}, nil
}

func (e *signedCursorEnvelope) Encode(payload []byte) string {
	if e == nil {
		return ""
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(e.sign(encoded))
}

func (e *signedCursorEnvelope) Decode(token string) ([]byte, error) {
	if e == nil || strings.Count(token, ".") != 1 {
		return nil, errSignedCursor
	}
	parts := strings.SplitN(token, ".", 2)
	if parts[0] == "" || parts[1] == "" {
		return nil, errSignedCursor
	}
	signature, err := decodeCanonicalRawURL(parts[1])
	if err != nil || len(signature) != sha256.Size || !hmac.Equal(signature, e.sign(parts[0])) {
		return nil, errSignedCursor
	}
	payload, err := decodeCanonicalRawURL(parts[0])
	if err != nil {
		return nil, errSignedCursor
	}
	return payload, nil
}

func (e *signedCursorEnvelope) sign(encodedPayload string) []byte {
	mac := hmac.New(sha256.New, e.key)
	_, _ = mac.Write([]byte(e.domain))
	_, _ = mac.Write([]byte(encodedPayload))
	return mac.Sum(nil)
}

func decodeCanonicalRawURL(value string) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || base64.RawURLEncoding.EncodeToString(decoded) != value {
		return nil, errSignedCursor
	}
	return decoded, nil
}
