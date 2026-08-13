package adminapi

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/google/uuid"
)

func TestSignedCursorEnvelopeAcceptsOnlyCanonicalTwoSegmentTokens(t *testing.T) {
	envelope, err := newSignedCursorEnvelope([]byte(strings.Repeat("k", 32)), "test-domain\x00")
	if err != nil {
		t.Fatal(err)
	}
	canonical := envelope.Encode([]byte{0})
	parts := strings.Split(canonical, ".")
	if len(parts) != 2 {
		t.Fatalf("segments = %d", len(parts))
	}

	paddedPayload := parts[0] + "="
	paddedPayloadToken := paddedPayload + "." + base64.RawURLEncoding.EncodeToString(envelope.sign(paddedPayload))
	aliasedPayload := parts[0][:len(parts[0])-1] + "B"
	aliasedPayloadToken := aliasedPayload + "." + base64.RawURLEncoding.EncodeToString(envelope.sign(aliasedPayload))
	for name, token := range map[string]string{
		"empty":              "",
		"one segment":        parts[0],
		"empty payload":      "." + parts[1],
		"empty signature":    parts[0] + ".",
		"additional segment": canonical + ".extra",
		"signature padding":  canonical + "=",
		"payload padding":    paddedPayloadToken,
		"payload alias":      aliasedPayloadToken,
	} {
		if _, decodeErr := envelope.Decode(token); decodeErr == nil {
			t.Errorf("%s token accepted: %q", name, token)
		}
	}
	if decoded, decodeErr := envelope.Decode(canonical); decodeErr != nil || len(decoded) != 1 || decoded[0] != 0 {
		t.Fatalf("canonical token decoded as %v, %v", decoded, decodeErr)
	}
}

func TestSignedCursorEnvelopeSeparatesDomainsAndRoundTripsLegalPayload(t *testing.T) {
	key := []byte(strings.Repeat("d", 32))
	first, err := newSignedCursorEnvelope(key, "first-domain\x00")
	if err != nil {
		t.Fatal(err)
	}
	second, err := newSignedCursorEnvelope(key, "second-domain\x00")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"v":1,"legal":"payload"}`)
	token := first.Encode(payload)
	if _, err := second.Decode(token); err == nil {
		t.Fatal("token accepted across signing domains")
	}
	decoded, err := first.Decode(token)
	if err != nil || string(decoded) != string(payload) {
		t.Fatalf("round trip = %q, %v", decoded, err)
	}
}

func TestSignedCursorCodecsRejectCrossCodecReplay(t *testing.T) {
	key := []byte(strings.Repeat("x", 32))
	management, err := NewManagementCursorCodec(key)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := NewSessionCursorCodec(key)
	if err != nil {
		t.Fatal(err)
	}
	adminID := uuid.New()
	managementToken, err := management.Encode(adminID, "admins", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	sessionToken := sessions.Encode(adminID, identityapp.SessionView{ID: uuid.New(), LastSeenAt: time.Now().UTC()})
	if _, err := sessions.Decode(managementToken, adminID); err == nil {
		t.Fatal("management cursor accepted as Session cursor")
	}
	if _, err := management.Decode(sessionToken, adminID, "admins"); err == nil {
		t.Fatal("Session cursor accepted as management cursor")
	}
}
