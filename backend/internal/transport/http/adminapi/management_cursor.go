package adminapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
)

type ManagementCursorCodec struct{ key []byte }
type managementCursorPayload struct {
	Version    int    `json:"v"`
	Principal  string `json:"p"`
	Collection string `json:"c"`
	Value      string `json:"x"`
}

func NewManagementCursorCodec(key []byte) (*ManagementCursorCodec, error) {
	if len(key) < 32 {
		return nil, errors.New("management cursor key requires 32 bytes")
	}
	return &ManagementCursorCodec{append([]byte(nil), key...)}, nil
}
func (c *ManagementCursorCodec) Encode(principal uuid.UUID, collection, value string) (string, error) {
	if c == nil || principal == uuid.Nil || collection == "" || value == "" {
		return "", errors.New("invalid management cursor")
	}
	raw, _ := json.Marshal(managementCursorPayload{1, principal.String(), collection, value})
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(c.sign(encoded)), nil
}
func (c *ManagementCursorCodec) Decode(value string, principal uuid.UUID, collection string) (string, error) {
	if c == nil || principal == uuid.Nil || strings.Count(value, ".") != 1 {
		return "", errors.New("invalid management cursor")
	}
	parts := strings.SplitN(value, ".", 2)
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(signature) != sha256.Size || base64.RawURLEncoding.EncodeToString(signature) != parts[1] || !hmac.Equal(signature, c.sign(parts[0])) {
		return "", errors.New("invalid management cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != parts[0] {
		return "", errors.New("invalid management cursor")
	}
	var p managementCursorPayload
	if json.Unmarshal(raw, &p) != nil || p.Version != 1 || p.Principal != principal.String() || p.Collection != collection || p.Value == "" {
		return "", errors.New("invalid management cursor")
	}
	return p.Value, nil
}
func (c *ManagementCursorCodec) sign(value string) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write([]byte("travel-china/admin-management-cursor/v1\x00"))
	m.Write([]byte(value))
	return m.Sum(nil)
}
