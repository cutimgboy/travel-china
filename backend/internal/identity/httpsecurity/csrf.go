package httpsecurity

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

const csrfPrefix = "v1."

type CSRF struct{ key []byte }

func NewCSRF(key []byte) (*CSRF, error) {
	if len(key) < 32 {
		return nil, errors.New("admin CSRF key requires at least 32 bytes")
	}
	return &CSRF{key: append([]byte(nil), key...)}, nil
}

func (c *CSRF) Issue(token secret.SessionToken) string {
	signature := c.sign(token)
	return csrfPrefix + base64.RawURLEncoding.EncodeToString(signature[:])
}

func (c *CSRF) Verify(token secret.SessionToken, value string) bool {
	if len(value) != len(csrfPrefix)+base64.RawURLEncoding.EncodedLen(sha256.Size) || !strings.HasPrefix(value, csrfPrefix) {
		return false
	}
	encoded := strings.TrimPrefix(value, csrfPrefix)
	provided, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(provided) != sha256.Size || base64.RawURLEncoding.EncodeToString(provided) != encoded {
		return false
	}
	expected := c.sign(token)
	return subtle.ConstantTimeCompare(provided, expected[:]) == 1
}

func (c *CSRF) sign(token secret.SessionToken) [sha256.Size]byte {
	mac := hmac.New(sha256.New, c.key)
	_, _ = mac.Write([]byte("travel-china/admin-csrf/v1"))
	bearer := []byte(token.Expose())
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(bearer)))
	_, _ = mac.Write(length[:])
	_, _ = mac.Write(bearer)
	var result [sha256.Size]byte
	copy(result[:], mac.Sum(nil))
	return result
}
