package bootstrap

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"golang.org/x/crypto/hkdf"
)

const (
	adminKeyBytes              = 32
	maxPasswordHashConcurrency = 16
	maxOneTimeRotationWindow   = 30 * time.Minute
)

// AdminConfig is loaded only by cmd/api. Its key material remains private and
// each consumer receives a purpose-specific copy or derived subkey.
type AdminConfig struct {
	PublicOrigin                    string
	Cookie                          httpsecurity.CookiePolicy
	PasswordHashConcurrency         int
	OneTimeTokenCurrent             secret.Key
	OneTimeTokenPrevious            *secret.Key
	OneTimeTokenPreviousAcceptUntil time.Time

	csrfKey        [adminKeyBytes]byte
	fingerprintKey [adminKeyBytes]byte
}

func LoadAdminConfig(environment string, lookup func(string) (string, bool)) (AdminConfig, error) {
	return loadAdminConfigAt(environment, lookup, time.Now().UTC())
}

func loadAdminConfigAt(environment string, lookup func(string) (string, bool), now time.Time) (AdminConfig, error) {
	var config AdminConfig
	origin, err := parseAdminOrigin(environment, adminValue(lookup, "ADMIN_PUBLIC_ORIGIN"))
	if err != nil {
		return config, err
	}
	cookie, err := httpsecurity.NewCookiePolicy(httpsecurity.Environment(environment))
	if err != nil {
		return config, errors.New("ENVIRONMENT is invalid for Admin Cookie policy")
	}
	csrf, err := decodeAdminKey(lookup, "ADMIN_CSRF_HMAC_KEY")
	if err != nil {
		return config, err
	}
	oneTime, err := decodeAdminKey(lookup, "ADMIN_ONE_TIME_TOKEN_HMAC_KEY")
	if err != nil {
		return config, err
	}
	fingerprint, err := decodeAdminKey(lookup, "ADMIN_SECURITY_FINGERPRINT_KEY")
	if err != nil {
		return config, err
	}
	if bytes.Equal(csrf[:], oneTime[:]) || bytes.Equal(csrf[:], fingerprint[:]) || bytes.Equal(oneTime[:], fingerprint[:]) {
		return config, errors.New("ADMIN_CSRF_HMAC_KEY, ADMIN_ONE_TIME_TOKEN_HMAC_KEY, and ADMIN_SECURITY_FINGERPRINT_KEY must differ")
	}
	version, err := positiveAdminVersion(lookup, "ADMIN_ONE_TIME_TOKEN_KEY_VERSION")
	if err != nil {
		return config, err
	}
	current, err := secret.NewKey(version, oneTime[:])
	if err != nil {
		return config, errors.New("ADMIN_ONE_TIME_TOKEN_HMAC_KEY is invalid")
	}
	previous, previousAcceptUntil, err := loadPreviousOneTimeKey(lookup, version, now)
	if err != nil {
		return config, err
	}
	concurrency := password.DefaultConcurrency
	if raw := adminValue(lookup, "ADMIN_PASSWORD_HASH_CONCURRENCY"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 || parsed > maxPasswordHashConcurrency {
			return config, fmt.Errorf("ADMIN_PASSWORD_HASH_CONCURRENCY must be between 1 and %d", maxPasswordHashConcurrency)
		}
		concurrency = parsed
	}
	config.PublicOrigin = origin
	config.Cookie = cookie
	config.PasswordHashConcurrency = concurrency
	config.OneTimeTokenCurrent = current
	config.OneTimeTokenPrevious = previous
	config.OneTimeTokenPreviousAcceptUntil = previousAcceptUntil
	config.csrfKey = csrf
	config.fingerprintKey = fingerprint
	return config, nil
}

func parseAdminOrigin(environment, raw string) (string, error) {
	if raw == "" {
		return "", errors.New("ADMIN_PUBLIC_ORIGIN is required")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() == false || parsed.Opaque != "" || parsed.User != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.Contains(parsed.Hostname(), "*") {
		return "", errors.New("ADMIN_PUBLIC_ORIGIN must be an exact http(s) origin without userinfo, path, query, fragment, or wildcard")
	}
	hostname := parsed.Hostname()
	port := parsed.Port()
	canonicalHost := hostname
	if strings.Contains(hostname, ":") {
		canonicalHost = "[" + hostname + "]"
	}
	if port != "" {
		numericPort, parseErr := strconv.Atoi(port)
		if parseErr != nil || numericPort < 1 || numericPort > 65535 || strconv.Itoa(numericPort) != port {
			return "", errors.New("ADMIN_PUBLIC_ORIGIN host or port is not canonical")
		}
		canonicalHost = net.JoinHostPort(hostname, port)
	}
	canonical := parsed.Scheme + "://" + canonicalHost
	if hostname != strings.ToLower(hostname) || raw != canonical {
		return "", errors.New("ADMIN_PUBLIC_ORIGIN host or port is not canonical")
	}
	switch environment {
	case "production", "staging":
		if parsed.Scheme != "https" {
			return "", errors.New("ADMIN_PUBLIC_ORIGIN must use HTTPS in staging and production")
		}
	case "development", "test":
		host := hostname
		ip := net.ParseIP(host)
		if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return "", errors.New("ADMIN_PUBLIC_ORIGIN must use localhost or a loopback address in development and test")
		}
	default:
		return "", errors.New("ENVIRONMENT is invalid for ADMIN_PUBLIC_ORIGIN")
	}
	return raw, nil
}

func decodeAdminKey(lookup func(string) (string, bool), name string) ([adminKeyBytes]byte, error) {
	var key [adminKeyBytes]byte
	raw := adminValue(lookup, name)
	decoded, err := base64.StdEncoding.Strict().DecodeString(raw)
	if err != nil || len(decoded) != adminKeyBytes {
		return key, fmt.Errorf("%s must be base64 encoding of exactly 32 bytes", name)
	}
	copy(key[:], decoded)
	return key, nil
}

func loadPreviousOneTimeKey(lookup func(string) (string, bool), currentVersion uint32, now time.Time) (*secret.Key, time.Time, error) {
	rawKey := adminValue(lookup, "ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY")
	rawVersion := adminValue(lookup, "ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION")
	rawDeadline := adminValue(lookup, "ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL")
	count := 0
	for _, value := range []string{rawKey, rawVersion, rawDeadline} {
		if value != "" {
			count++
		}
	}
	if count == 0 {
		return nil, time.Time{}, nil
	}
	if count != 3 {
		return nil, time.Time{}, errors.New("ADMIN one-time-token previous key, version, and absolute acceptance deadline must be configured together")
	}
	previousBytes, err := decodeAdminKey(lookup, "ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY")
	if err != nil {
		return nil, time.Time{}, err
	}
	version64, parseErr := strconv.ParseUint(rawVersion, 10, 32)
	if parseErr != nil || version64 == 0 || uint32(version64) == currentVersion {
		return nil, time.Time{}, errors.New("ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION must be positive and differ from current version")
	}
	deadline, parseErr := time.Parse(time.RFC3339Nano, rawDeadline)
	if parseErr != nil || deadline.Location() != time.UTC || deadline.After(now.Add(maxOneTimeRotationWindow)) {
		return nil, time.Time{}, errors.New("ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL must be an absolute UTC timestamp no more than 30m in the future")
	}
	previous, err := secret.NewKey(uint32(version64), previousBytes[:])
	if err != nil {
		return nil, time.Time{}, errors.New("ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY is invalid")
	}
	return &previous, deadline, nil
}

func positiveAdminVersion(lookup func(string) (string, bool), name string) (uint32, error) {
	raw := adminValue(lookup, name)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}
	value, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || value == 0 {
		return 0, fmt.Errorf("%s must be a positive 32-bit integer", name)
	}
	return uint32(value), nil
}

func adminValue(lookup func(string) (string, bool), name string) string {
	if lookup == nil {
		return ""
	}
	value, ok := lookup(name)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func (c AdminConfig) CursorKeys() (session, management []byte) {
	return deriveAdminKey(c.csrfKey[:], "session-cursor"), deriveAdminKey(c.csrfKey[:], "management-cursor")
}

func (c AdminConfig) IdempotencyKey() []byte {
	return deriveAdminKey(c.csrfKey[:], "management-idempotency")
}
func (c AdminConfig) FingerprintKey() []byte            { return append([]byte(nil), c.fingerprintKey[:]...) }
func (c AdminConfig) CSRF() (*httpsecurity.CSRF, error) { return httpsecurity.NewCSRF(c.csrfKey[:]) }

func deriveAdminKey(master []byte, purpose string) []byte {
	reader := hkdf.New(sha256.New, master, nil, []byte("travel-china/admin/"+purpose+"/v1"))
	key := make([]byte, adminKeyBytes)
	_, _ = reader.Read(key)
	return key
}
