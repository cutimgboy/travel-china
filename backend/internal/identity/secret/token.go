package secret

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

const TokenBytes = 32

const maxPreviousKeyAcceptanceWindow = 30 * time.Minute

var (
	ErrRandom        = errors.New("secret random source failed")
	ErrInvalidToken  = errors.New("invalid secret token")
	ErrSerialization = errors.New("secret serialization requires explicit Expose")
)

type Password struct{ raw string }

func NewPassword(value string) (Password, error) {
	if value == "" {
		return Password{}, ErrInvalidToken
	}
	return Password{raw: value}, nil
}
func (p Password) Expose() string               { return p.raw }
func (Password) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, "[REDACTED]") }
func (Password) MarshalJSON() ([]byte, error)   { return nil, ErrSerialization }
func (Password) MarshalText() ([]byte, error)   { return nil, ErrSerialization }

type SessionToken struct{ raw [TokenBytes]byte }

func GenerateSessionToken(random io.Reader) (SessionToken, error) {
	if random == nil {
		random = rand.Reader
	}
	var token SessionToken
	if _, err := io.ReadFull(random, token.raw[:]); err != nil {
		return SessionToken{}, ErrRandom
	}
	return token, nil
}

func ParseSessionToken(value string) (SessionToken, error) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(raw) != TokenBytes {
		return SessionToken{}, ErrInvalidToken
	}
	var token SessionToken
	copy(token.raw[:], raw)
	return token, nil
}

func (t SessionToken) Expose() string               { return base64.RawURLEncoding.EncodeToString(t.raw[:]) }
func (t SessionToken) Digest() [sha256.Size]byte    { return sha256.Sum256(t.raw[:]) }
func (SessionToken) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, "[REDACTED]") }
func (SessionToken) MarshalJSON() ([]byte, error)   { return nil, ErrSerialization }
func (SessionToken) MarshalText() ([]byte, error)   { return nil, ErrSerialization }

type Key struct {
	version uint32
	value   []byte
}

func NewKey(version uint32, value []byte) (Key, error) {
	key := Key{version: version, value: append([]byte(nil), value...)}
	if !validKey(key) {
		return Key{}, errors.New("one-time token key requires a positive version and at least 32 bytes")
	}
	return key, nil
}

func (k Key) Version() uint32              { return k.version }
func (Key) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, "[REDACTED]") }
func (Key) MarshalJSON() ([]byte, error)   { return nil, ErrSerialization }
func (Key) MarshalText() ([]byte, error)   { return nil, ErrSerialization }

type OneTimeToken struct {
	keyVersion uint32
	tokenID    [TokenBytes]byte
	mac        [sha256.Size]byte
}

type OneTimeTokenCodec struct {
	current                    Key
	previous                   *Key
	previousKeyAcceptanceUntil time.Time
	now                        func() time.Time
	random                     io.Reader
}

type oneTimeTokenCodecOptions struct {
	previousKeyAcceptanceUntil time.Time
	now                        func() time.Time
}

type OneTimeTokenCodecOption func(*oneTimeTokenCodecOptions)

func WithPreviousKeyAcceptanceUntil(deadline time.Time, now func() time.Time) OneTimeTokenCodecOption {
	return func(options *oneTimeTokenCodecOptions) {
		options.previousKeyAcceptanceUntil = deadline
		options.now = now
	}
}

func NewOneTimeTokenCodec(current Key, previous *Key, random io.Reader, optionValues ...OneTimeTokenCodecOption) (*OneTimeTokenCodec, error) {
	if !validKey(current) || previous != nil && (!validKey(*previous) || previous.version == current.version) {
		return nil, errors.New("one-time token keys must have distinct positive versions and at least 32 bytes")
	}
	options := oneTimeTokenCodecOptions{}
	for _, option := range optionValues {
		if option != nil {
			option(&options)
		}
	}
	if previous != nil && (options.previousKeyAcceptanceUntil.IsZero() || options.now == nil) {
		return nil, errors.New("previous one-time token key requires an absolute acceptance deadline and clock")
	}
	if previous == nil && (!options.previousKeyAcceptanceUntil.IsZero() || options.now != nil) {
		return nil, errors.New("previous one-time token deadline requires a previous key")
	}
	if previous != nil && options.previousKeyAcceptanceUntil.After(options.now().Add(maxPreviousKeyAcceptanceWindow)) {
		return nil, errors.New("previous one-time token key acceptance deadline cannot exceed 30 minutes")
	}
	if random == nil {
		random = rand.Reader
	}
	current.value = append([]byte(nil), current.value...)
	var previousCopy *Key
	if previous != nil {
		value := Key{version: previous.version, value: append([]byte(nil), previous.value...)}
		previousCopy = &value
	}
	return &OneTimeTokenCodec{current: current, previous: previousCopy, previousKeyAcceptanceUntil: options.previousKeyAcceptanceUntil, now: options.now, random: random}, nil
}

func validKey(key Key) bool { return key.version > 0 && len(key.value) >= 32 }

func (c *OneTimeTokenCodec) Issue(purpose, context string) (OneTimeToken, error) {
	if purpose == "" || context == "" {
		return OneTimeToken{}, ErrInvalidToken
	}
	var tokenID [TokenBytes]byte
	if _, err := io.ReadFull(c.random, tokenID[:]); err != nil {
		return OneTimeToken{}, ErrRandom
	}
	return c.Reconstruct(tokenID[:], c.current.version, purpose, context)
}

func (c *OneTimeTokenCodec) Reconstruct(tokenID []byte, keyVersion uint32, purpose, context string) (OneTimeToken, error) {
	if len(tokenID) != TokenBytes || purpose == "" || context == "" {
		return OneTimeToken{}, ErrInvalidToken
	}
	key, ok := c.key(keyVersion)
	if !ok {
		return OneTimeToken{}, ErrInvalidToken
	}
	token := OneTimeToken{keyVersion: keyVersion}
	copy(token.tokenID[:], tokenID)
	token.mac = sign(key, keyVersion, token.tokenID, purpose, context)
	return token, nil
}

func (c *OneTimeTokenCodec) Verify(token OneTimeToken, purpose, context string) bool {
	if purpose == "" || context == "" {
		return false
	}
	key, ok := c.key(token.keyVersion)
	if !ok {
		return false
	}
	expected := sign(key, token.keyVersion, token.tokenID, purpose, context)
	return subtle.ConstantTimeCompare(token.mac[:], expected[:]) == 1
}

func (c *OneTimeTokenCodec) key(version uint32) ([]byte, bool) {
	if version == c.current.version {
		return c.current.value, true
	}
	if c.previous != nil && version == c.previous.version {
		if !c.now().Before(c.previousKeyAcceptanceUntil) {
			return nil, false
		}
		return c.previous.value, true
	}
	return nil, false
}

func sign(key []byte, version uint32, tokenID [TokenBytes]byte, purpose, context string) [sha256.Size]byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("travel-china/admin-one-time-token/v1"))
	var number [4]byte
	binary.BigEndian.PutUint32(number[:], version)
	_, _ = mac.Write(number[:])
	writeBound(mac, tokenID[:])
	writeBound(mac, []byte(purpose))
	writeBound(mac, []byte(context))
	var result [sha256.Size]byte
	copy(result[:], mac.Sum(nil))
	return result
}

func writeBound(writer io.Writer, value []byte) {
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	_, _ = writer.Write(length[:])
	_, _ = writer.Write(value)
}

func ParseOneTimeToken(value string) (OneTimeToken, error) {
	if len(value) > 256 {
		return OneTimeToken{}, ErrInvalidToken
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return OneTimeToken{}, ErrInvalidToken
	}
	version, err := strconv.ParseUint(parts[0], 10, 32)
	if err != nil || version == 0 {
		return OneTimeToken{}, ErrInvalidToken
	}
	tokenIDBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(tokenIDBytes) != TokenBytes {
		return OneTimeToken{}, ErrInvalidToken
	}
	mac, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(mac) != sha256.Size {
		return OneTimeToken{}, ErrInvalidToken
	}
	token := OneTimeToken{keyVersion: uint32(version)}
	copy(token.tokenID[:], tokenIDBytes)
	copy(token.mac[:], mac)
	return token, nil
}

func (t OneTimeToken) Expose() string {
	return strconv.FormatUint(uint64(t.keyVersion), 10) + "." + base64.RawURLEncoding.EncodeToString(t.tokenID[:]) + "." + base64.RawURLEncoding.EncodeToString(t.mac[:])
}

func (t OneTimeToken) TokenID() []byte    { return append([]byte(nil), t.tokenID[:]...) }
func (t OneTimeToken) KeyVersion() uint32 { return t.keyVersion }

func (t OneTimeToken) Digest() [sha256.Size]byte    { return sha256.Sum256([]byte(t.Expose())) }
func (OneTimeToken) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, "[REDACTED]") }
func (OneTimeToken) MarshalJSON() ([]byte, error)   { return nil, ErrSerialization }
func (OneTimeToken) MarshalText() ([]byte, error)   { return nil, ErrSerialization }
