package adminapi

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
)

const managementCursorDomain = "travel-china/admin-management-cursor/v1\x00"

type ManagementCursorCodec struct{ envelope *signedCursorEnvelope }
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
	envelope, err := newSignedCursorEnvelope(key, managementCursorDomain)
	if err != nil {
		return nil, errors.New("management cursor key requires 32 bytes")
	}
	return &ManagementCursorCodec{envelope: envelope}, nil
}
func (c *ManagementCursorCodec) Encode(principal uuid.UUID, collection, value string) (string, error) {
	if c == nil || principal == uuid.Nil || collection == "" || value == "" {
		return "", errors.New("invalid management cursor")
	}
	raw, _ := json.Marshal(managementCursorPayload{1, principal.String(), collection, value})
	return c.envelope.Encode(raw), nil
}
func (c *ManagementCursorCodec) Decode(value string, principal uuid.UUID, collection string) (string, error) {
	if c == nil || principal == uuid.Nil || strings.Count(value, ".") != 1 {
		return "", errors.New("invalid management cursor")
	}
	raw, err := c.envelope.Decode(value)
	if err != nil {
		return "", errors.New("invalid management cursor")
	}
	var p managementCursorPayload
	if json.Unmarshal(raw, &p) != nil || p.Version != 1 || p.Principal != principal.String() || p.Collection != collection || p.Value == "" {
		return "", errors.New("invalid management cursor")
	}
	return p.Value, nil
}
