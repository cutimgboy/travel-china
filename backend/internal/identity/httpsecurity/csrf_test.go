package httpsecurity

import (
	"strings"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

func TestCSRFIsCanonicalBearerBoundAndRejectsMalformedValues(t *testing.T) {
	t.Parallel()
	csrf, err := NewCSRF([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	first, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("1", secret.TokenBytes)))
	second, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("2", secret.TokenBytes)))
	value := csrf.Issue(first)
	if value == "" || strings.Contains(value, "=") {
		t.Fatalf("CSRF token is not unpadded canonical base64url: %q", value)
	}
	if !csrf.Verify(first, value) {
		t.Fatal("issued CSRF token did not verify")
	}
	for _, invalid := range []string{"", value + "=", value + "x", "%%%", csrf.Issue(second)} {
		if csrf.Verify(first, invalid) {
			t.Fatalf("accepted invalid CSRF %q", invalid)
		}
	}
}

func TestCSRFRejectsShortKey(t *testing.T) {
	t.Parallel()
	if _, err := NewCSRF([]byte("short")); err == nil {
		t.Fatal("NewCSRF accepted a short key")
	}
}
