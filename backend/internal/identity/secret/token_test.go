package secret

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestSessionTokenGenerationExposureAndDigest(t *testing.T) {
	raw := bytes.Repeat([]byte{0x5a}, TokenBytes)
	token, err := GenerateSessionToken(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	want := base64.RawURLEncoding.EncodeToString(raw)
	if got := token.Expose(); got != want || strings.Contains(got, "=") {
		t.Fatalf("Expose = %q, want %q", got, want)
	}
	if got := token.Digest(); got != sha256.Sum256(raw) {
		t.Fatalf("digest = %x", got)
	}
}

func TestSecretFormattingAndSerializationNeverExposeRawValue(t *testing.T) {
	raw := bytes.Repeat([]byte{0x41}, TokenBytes)
	session, _ := GenerateSessionToken(bytes.NewReader(raw))
	key, _ := NewKey(7, bytes.Repeat([]byte{0x31}, 32))
	codec, _ := NewOneTimeTokenCodec(key, nil, bytes.NewReader(raw))
	oneTime, _ := codec.Issue("activation", "admin-id|issued-at")
	for name, secret := range map[string]any{"session": session, "one-time": oneTime} {
		exposed := secret.(interface{ Expose() string }).Expose()
		for _, formatted := range []string{fmt.Sprint(secret), fmt.Sprintf("%v", secret), fmt.Sprintf("%+v", secret), fmt.Sprintf("%#v", secret)} {
			if strings.Contains(formatted, exposed) || strings.Contains(formatted, "65 65 65") {
				t.Fatalf("%s formatted secret leaked: %q", name, formatted)
			}
		}
		if encoded, err := json.Marshal(secret); err == nil || strings.Contains(string(encoded), exposed) {
			t.Fatalf("%s JSON = %q, err = %v", name, encoded, err)
		}
		if text, err := secret.(interface{ MarshalText() ([]byte, error) }).MarshalText(); err == nil || strings.Contains(string(text), exposed) {
			t.Fatalf("%s text = %q, err = %v", name, text, err)
		}
	}
}

func TestPasswordFormattingAndSerializationNeverExposeRawValue(t *testing.T) {
	password, err := NewPassword("application-password-fixture")
	if err != nil {
		t.Fatal(err)
	}
	if password.Expose() != "application-password-fixture" {
		t.Fatal("explicit password exposure changed value")
	}
	for _, formatted := range []string{fmt.Sprint(password), fmt.Sprintf("%v", password), fmt.Sprintf("%+v", password), fmt.Sprintf("%#v", password)} {
		if strings.Contains(formatted, "application-password-fixture") {
			t.Fatalf("password formatting leaked: %q", formatted)
		}
	}
	if encoded, err := json.Marshal(password); err == nil || strings.Contains(string(encoded), "application-password-fixture") {
		t.Fatalf("password JSON=%q err=%v", encoded, err)
	}
	if text, err := password.MarshalText(); err == nil || strings.Contains(string(text), "application-password-fixture") {
		t.Fatalf("password text=%q err=%v", text, err)
	}
}

func TestHMACKeyCannotBeFormattedOrSerialized(t *testing.T) {
	raw := bytes.Repeat([]byte{0x31}, 32)
	key, err := NewKey(7, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, formatted := range []string{fmt.Sprint(key), fmt.Sprintf("%v", key), fmt.Sprintf("%+v", key), fmt.Sprintf("%#v", key)} {
		if strings.Contains(formatted, "49 49 49") || strings.Contains(formatted, base64.RawStdEncoding.EncodeToString(raw)) {
			t.Fatalf("formatted key leaked: %q", formatted)
		}
	}
	if encoded, err := json.Marshal(key); err == nil || bytes.Contains(encoded, raw) {
		t.Fatalf("key JSON = %q, err = %v", encoded, err)
	}
	if text, err := key.MarshalText(); err == nil || bytes.Contains(text, raw) {
		t.Fatalf("key text = %q, err = %v", text, err)
	}
}

func TestOneTimeTokenBindsPurposeContextAndKeyVersion(t *testing.T) {
	current, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	previousValue, _ := NewKey(1, bytes.Repeat([]byte{0x11}, 32))
	previous := &previousValue
	codec, err := NewOneTimeTokenCodec(current, previous, bytes.NewReader(bytes.Repeat([]byte{0x44}, TokenBytes)),
		WithPreviousKeyAcceptanceUntil(time.Unix(1, 0), func() time.Time { return time.Unix(0, 0) }))
	if err != nil {
		t.Fatal(err)
	}
	token, err := codec.Issue("password_reset", "admin-1|2026-08-12T09:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(token.Expose(), "2.") {
		t.Fatalf("token = %q", token.Expose())
	}
	if !codec.Verify(token, "password_reset", "admin-1|2026-08-12T09:00:00Z") {
		t.Fatal("valid token rejected")
	}
	if codec.Verify(token, "activation", "admin-1|2026-08-12T09:00:00Z") {
		t.Fatal("purpose substitution accepted")
	}
	if codec.Verify(token, "password_reset", "admin-2|2026-08-12T09:00:00Z") {
		t.Fatal("context substitution accepted")
	}
	digest := token.Digest()
	if digest == [32]byte{} {
		t.Fatal("empty digest")
	}
}

func TestOneTimeTokenReconstructsDeterministicallyFromPersistedState(t *testing.T) {
	current, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	previous, _ := NewKey(1, bytes.Repeat([]byte{0x11}, 32))
	codec, err := NewOneTimeTokenCodec(current, &previous, nil,
		WithPreviousKeyAcceptanceUntil(time.Unix(1, 0), func() time.Time { return time.Unix(0, 0) }))
	if err != nil {
		t.Fatal(err)
	}
	tokenID := bytes.Repeat([]byte{0x42}, TokenBytes)

	first, err := codec.Reconstruct(tokenID, 2, "password_reset", "admin-1|2026-08-12T09:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := codec.Reconstruct(tokenID, 2, "password_reset", "admin-1|2026-08-12T09:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if first.Expose() != replayed.Expose() || first.Digest() != replayed.Digest() {
		t.Fatalf("same persisted state produced different token: %q != %q", first.Expose(), replayed.Expose())
	}
	if !bytes.Equal(first.TokenID(), tokenID) || len(first.TokenID()) != TokenBytes || first.KeyVersion() != 2 {
		t.Fatalf("reconstructed token ID length = %d, key version = %d", len(first.TokenID()), first.KeyVersion())
	}

	changedPurpose, _ := codec.Reconstruct(tokenID, 2, "activation", "admin-1|2026-08-12T09:00:00Z")
	changedContext, _ := codec.Reconstruct(tokenID, 2, "password_reset", "admin-2|2026-08-12T09:00:00Z")
	changedKey, _ := codec.Reconstruct(tokenID, 1, "password_reset", "admin-1|2026-08-12T09:00:00Z")
	changedTokenID := append([]byte(nil), tokenID...)
	changedTokenID[TokenBytes-1]++
	changedID, _ := codec.Reconstruct(changedTokenID, 2, "password_reset", "admin-1|2026-08-12T09:00:00Z")
	for name, changed := range map[string]OneTimeToken{"purpose": changedPurpose, "context": changedContext, "key": changedKey, "id": changedID} {
		if changed.Expose() == first.Expose() {
			t.Errorf("changed %s produced same token", name)
		}
	}
	if _, err := codec.Reconstruct(tokenID, 99, "password_reset", "admin-1|2026-08-12T09:00:00Z"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("unknown persisted key version error = %v", err)
	}
	if _, err := codec.Reconstruct(tokenID[:TokenBytes-1], 2, "password_reset", "context"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("short persisted token ID error = %v", err)
	}
}

func TestIssuedOneTimeTokenConsumesAndReplaysFullPersistedTokenID(t *testing.T) {
	current, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	randomID := bytes.Repeat([]byte{0x44}, TokenBytes)
	reader := &countingReader{Reader: bytes.NewReader(randomID)}
	codec, _ := NewOneTimeTokenCodec(current, nil, reader)
	issued, err := codec.Issue("activation", "admin-1|issued-at")
	if err != nil {
		t.Fatal(err)
	}
	if reader.read != TokenBytes || !bytes.Equal(issued.TokenID(), randomID) {
		t.Fatalf("Issue consumed %d bytes and token ID has %d bytes, want %d", reader.read, len(issued.TokenID()), TokenBytes)
	}
	replayed, err := codec.Reconstruct(issued.TokenID(), issued.KeyVersion(), "activation", "admin-1|issued-at")
	if err != nil {
		t.Fatal(err)
	}
	if replayed.Expose() != issued.Expose() {
		t.Fatalf("issued token cannot replay from row state: %q != %q", replayed.Expose(), issued.Expose())
	}
}

type countingReader struct {
	*bytes.Reader
	read int
}

func (r *countingReader) Read(value []byte) (int, error) {
	n, err := r.Reader.Read(value)
	r.read += n
	return n, err
}

func TestOneTimeTokenCodecAcceptsPreviousKeyAndRejectsUnknownOrTampered(t *testing.T) {
	oldKey, _ := NewKey(1, bytes.Repeat([]byte{0x11}, 32))
	oldCodec, _ := NewOneTimeTokenCodec(oldKey, nil, bytes.NewReader(bytes.Repeat([]byte{0x33}, TokenBytes)))
	oldToken, _ := oldCodec.Issue("activation", "admin-1")
	newKey, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	rotated, _ := NewOneTimeTokenCodec(newKey, &oldKey, bytes.NewReader(bytes.Repeat([]byte{0x55}, TokenBytes)),
		WithPreviousKeyAcceptanceUntil(time.Unix(1, 0), func() time.Time { return time.Unix(0, 0) }))
	if !rotated.Verify(oldToken, "activation", "admin-1") {
		t.Fatal("previous-key token rejected")
	}
	withoutPrevious, _ := NewOneTimeTokenCodec(newKey, nil, bytes.NewReader(bytes.Repeat([]byte{0x55}, TokenBytes)))
	if withoutPrevious.Verify(oldToken, "activation", "admin-1") {
		t.Fatal("unknown key version accepted")
	}
	parts := strings.Split(oldToken.Expose(), ".")
	parts[2] = strings.Repeat("A", len(parts[2]))
	tampered, err := ParseOneTimeToken(strings.Join(parts, "."))
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Verify(tampered, "activation", "admin-1") {
		t.Fatal("tampered MAC accepted")
	}
}

func TestOneTimeTokenCodecPreviousKeyHasAbsoluteHardDeadline(t *testing.T) {
	currentKey, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	previousKey, _ := NewKey(1, bytes.Repeat([]byte{0x11}, 32))
	oldCodec, _ := NewOneTimeTokenCodec(previousKey, nil, bytes.NewReader(bytes.Repeat([]byte{0x33}, TokenBytes)))
	previousToken, _ := oldCodec.Issue("activation", "admin-1")
	deadline := time.Date(2026, 8, 13, 4, 0, 0, 0, time.UTC)
	now := deadline.Add(-time.Nanosecond)
	codec, err := NewOneTimeTokenCodec(currentKey, &previousKey, bytes.NewReader(bytes.Repeat([]byte{0x44}, TokenBytes)),
		WithPreviousKeyAcceptanceUntil(deadline, func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	currentToken, _ := codec.Issue("activation", "admin-1")
	if !codec.Verify(previousToken, "activation", "admin-1") || !codec.Verify(currentToken, "activation", "admin-1") {
		t.Fatal("valid current or previous token rejected before cutoff")
	}
	now = deadline
	if codec.Verify(previousToken, "activation", "admin-1") {
		t.Fatal("previous token accepted at the absolute cutoff")
	}
	if !codec.Verify(currentToken, "activation", "admin-1") {
		t.Fatal("current token rejected after previous-key cutoff")
	}
	restarted, err := NewOneTimeTokenCodec(currentKey, &previousKey, nil,
		WithPreviousKeyAcceptanceUntil(deadline, func() time.Time { return deadline.Add(time.Minute) }))
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Verify(previousToken, "activation", "admin-1") {
		t.Fatal("restart extended the previous-key acceptance deadline")
	}
}

func TestOneTimeTokenCodecRequiresDeadlineForPreviousKey(t *testing.T) {
	currentKey, _ := NewKey(2, bytes.Repeat([]byte{0x22}, 32))
	previousKey, _ := NewKey(1, bytes.Repeat([]byte{0x11}, 32))
	if _, err := NewOneTimeTokenCodec(currentKey, &previousKey, nil); err == nil {
		t.Fatal("codec accepted a previous key without a hard deadline")
	}
	now := time.Date(2026, 8, 13, 4, 0, 0, 0, time.UTC)
	if _, err := NewOneTimeTokenCodec(currentKey, &previousKey, nil,
		WithPreviousKeyAcceptanceUntil(now.Add(30*time.Minute+time.Nanosecond), func() time.Time { return now })); err == nil {
		t.Fatal("codec accepted a previous-key window longer than 30 minutes")
	}
}

func TestTokenRNGFailuresAreReturned(t *testing.T) {
	if _, err := GenerateSessionToken(failingReader{}); !errors.Is(err, ErrRandom) {
		t.Fatalf("session error = %v", err)
	}
	key, _ := NewKey(1, bytes.Repeat([]byte{1}, 32))
	codec, _ := NewOneTimeTokenCodec(key, nil, failingReader{})
	if _, err := codec.Issue("activation", "context"); !errors.Is(err, ErrRandom) {
		t.Fatalf("one-time error = %v", err)
	}
}

func TestParseOneTimeTokenRejectsMalformedInput(t *testing.T) {
	for _, value := range []string{"", "1.only", "x.a.b", "1.!.b", "1.AA.AA", strings.Repeat("1", 2000)} {
		if _, err := ParseOneTimeToken(value); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("Parse(%q) error = %v", value, err)
		}
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("rng failed") }
