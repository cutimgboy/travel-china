package bootstrap

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestLoadAdminConfigValidatesOriginIndependentKeysAndRotation(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 13, 4, 0, 0, 0, time.UTC)
	base := map[string]string{
		"ADMIN_PUBLIC_ORIGIN":                        "https://admin.example.test",
		"ADMIN_CSRF_HMAC_KEY":                        encodedAdminKey(1),
		"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":              encodedAdminKey(2),
		"ADMIN_ONE_TIME_TOKEN_KEY_VERSION":           "2",
		"ADMIN_SECURITY_FINGERPRINT_KEY":             encodedAdminKey(3),
		"ADMIN_PASSWORD_HASH_CONCURRENCY":            "4",
		"ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY":          encodedAdminKey(4),
		"ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION":      "1",
		"ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL": now.Add(30 * time.Minute).Format(time.RFC3339),
	}
	config, err := loadAdminConfigAt("production", mapLookup(base), now)
	if err != nil {
		t.Fatalf("LoadAdminConfig: %v", err)
	}
	if config.PublicOrigin != base["ADMIN_PUBLIC_ORIGIN"] || config.PasswordHashConcurrency != 4 {
		t.Fatalf("config = %#v", config)
	}
	if config.Cookie.Name() != "__Host-travel_china_admin_session" || !config.Cookie.Secure() {
		t.Fatalf("production Cookie = %q secure=%v", config.Cookie.Name(), config.Cookie.Secure())
	}
	if config.OneTimeTokenPrevious == nil || config.OneTimeTokenPrevious.Version() != 1 || config.OneTimeTokenCurrent.Version() != 2 {
		t.Fatal("one-time token rotation keys were not retained")
	}
	if !config.OneTimeTokenPreviousAcceptUntil.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("previous-key deadline = %v", config.OneTimeTokenPreviousAcceptUntil)
	}
	session, management := config.CursorKeys()
	againSession, againManagement := config.CursorKeys()
	if len(session) != 32 || len(management) != 32 || bytes.Equal(session, management) || !bytes.Equal(session, againSession) || !bytes.Equal(management, againManagement) {
		t.Fatal("cursor subkeys must be deterministic, 32-byte and domain-distinct")
	}
	if bytes.Equal(session, bytes.Repeat([]byte{1}, 32)) || bytes.Equal(management, bytes.Repeat([]byte{1}, 32)) {
		t.Fatal("cursor subkeys must not expose the raw CSRF master")
	}
}

func TestLoadAdminConfigRejectsUnsafeInputsWithoutEchoingSecrets(t *testing.T) {
	t.Parallel()
	valid := map[string]string{
		"ADMIN_PUBLIC_ORIGIN":              "https://admin.example.test",
		"ADMIN_CSRF_HMAC_KEY":              encodedAdminKey(1),
		"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":    encodedAdminKey(2),
		"ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "1",
		"ADMIN_SECURITY_FINGERPRINT_KEY":   encodedAdminKey(3),
	}
	tests := map[string]func(map[string]string){
		"missing key":             func(env map[string]string) { delete(env, "ADMIN_CSRF_HMAC_KEY") },
		"missing current version": func(env map[string]string) { delete(env, "ADMIN_ONE_TIME_TOKEN_KEY_VERSION") },
		"short key": func(env map[string]string) {
			env["ADMIN_CSRF_HMAC_KEY"] = base64.StdEncoding.EncodeToString([]byte("short"))
		},
		"reused key":       func(env map[string]string) { env["ADMIN_SECURITY_FINGERPRINT_KEY"] = env["ADMIN_CSRF_HMAC_KEY"] },
		"http production":  func(env map[string]string) { env["ADMIN_PUBLIC_ORIGIN"] = "http://admin.example.test" },
		"path":             func(env map[string]string) { env["ADMIN_PUBLIC_ORIGIN"] += "/admin" },
		"query":            func(env map[string]string) { env["ADMIN_PUBLIC_ORIGIN"] += "?secret=yes" },
		"userinfo":         func(env map[string]string) { env["ADMIN_PUBLIC_ORIGIN"] = "https://user:pass@admin.example.test" },
		"wildcard":         func(env map[string]string) { env["ADMIN_PUBLIC_ORIGIN"] = "https://*.example.test" },
		"partial rotation": func(env map[string]string) { env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY"] = encodedAdminKey(4) },
		"long rotation": func(env map[string]string) {
			now := time.Now().UTC()
			env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY"], env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION"], env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL"] = encodedAdminKey(4), "2", now.Add(31*time.Minute).Format(time.RFC3339Nano)
		},
		"zero concurrency": func(env map[string]string) { env["ADMIN_PASSWORD_HASH_CONCURRENCY"] = "0" },
		"huge concurrency": func(env map[string]string) { env["ADMIN_PASSWORD_HASH_CONCURRENCY"] = "17" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			env := cloneAdminEnv(valid)
			mutate(env)
			_, err := LoadAdminConfig("production", mapLookup(env))
			if err == nil {
				t.Fatal("LoadAdminConfig accepted unsafe input")
			}
			for _, value := range env {
				if len(value) > 20 && strings.Contains(err.Error(), value) {
					t.Fatalf("error echoed configured value")
				}
			}
		})
	}
}

func TestLoadAdminConfigDevelopmentRequiresLocalHTTPOrigin(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		"ADMIN_PUBLIC_ORIGIN":              "http://localhost:3000",
		"ADMIN_CSRF_HMAC_KEY":              encodedAdminKey(1),
		"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":    encodedAdminKey(2),
		"ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "1",
		"ADMIN_SECURITY_FINGERPRINT_KEY":   encodedAdminKey(3),
	}
	config, err := LoadAdminConfig("development", mapLookup(env))
	if err != nil || config.Cookie.Secure() || config.PasswordHashConcurrency != 2 {
		t.Fatalf("development config = %#v err=%v", config, err)
	}
	env["ADMIN_PUBLIC_ORIGIN"] = "http://admin.example.test"
	if _, err := LoadAdminConfig("development", mapLookup(env)); err == nil {
		t.Fatal("development accepted non-local HTTP origin")
	}
}

func TestLoadAdminConfigUsesSecureHostCookieForLocalHTTPS(t *testing.T) {
	t.Parallel()
	for _, environment := range []string{"development", "test"} {
		env := map[string]string{
			"ADMIN_PUBLIC_ORIGIN":              "https://127.0.0.1:3443",
			"ADMIN_CSRF_HMAC_KEY":              encodedAdminKey(1),
			"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":    encodedAdminKey(2),
			"ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "1",
			"ADMIN_SECURITY_FINGERPRINT_KEY":   encodedAdminKey(3),
		}
		config, err := LoadAdminConfig(environment, mapLookup(env))
		if err != nil {
			t.Fatal(err)
		}
		if !config.Cookie.Secure() || config.Cookie.Name() != "__Host-travel_china_admin_session" {
			t.Fatalf("%s HTTPS Cookie = %q secure=%v", environment, config.Cookie.Name(), config.Cookie.Secure())
		}
	}
}

func TestParseAdminOriginRejectsNonCanonicalHostAndPort(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		"https://admin.example.test:",
		"https://ADMIN.example.test",
		"https://admin.example.test:0443",
		"https://admin.example.test:443",
		"https://203.0.113.10:443",
		"https://[2001:db8::1]:443",
		"https://[2001:0db8:0000:0000:0000:0000:0001]:8443",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			if _, err := parseAdminOrigin("production", raw); err == nil {
				t.Fatalf("parseAdminOrigin accepted noncanonical origin %q", raw)
			}
		})
	}
}

func TestParseAdminOriginRejectsWHATWGIPv4LikeAliasesAcrossEnvironments(t *testing.T) {
	t.Parallel()
	for _, environment := range []string{"production", "development"} {
		for _, host := range []string{
			"0x7f.0.0.1",
			"0177.0.0.1",
			"127.1",
			"127.0.1",
			"2130706433",
		} {
			origin := "https://" + host
			if environment == "development" {
				origin = "http://" + host
			}
			t.Run(environment+"/"+origin, func(t *testing.T) {
				t.Parallel()
				if _, err := parseAdminOrigin(environment, origin); err == nil {
					t.Fatalf("parseAdminOrigin accepted WHATWG IPv4-like alias %q", origin)
				}
			})
		}
	}
}

func TestParseAdminOriginAcceptsReviewedCanonicalHostsAcrossEnvironments(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		environment string
		origin      string
	}{
		{"production", "https://admin.example.test"},
		{"production", "https://api0x7f.example.com"},
		{"production", "https://admin.example.test:8443"},
		{"production", "https://203.0.113.10"},
		{"production", "https://[2001:db8::1]:8443"},
		{"production", "https://[::ffff:c000:201]:8443"},
		{"development", "http://localhost"},
		{"development", "http://localhost:3000"},
		{"development", "http://127.0.0.1"},
		{"development", "http://127.0.0.1:3000"},
		{"development", "http://[::1]"},
		{"development", "http://[::1]:3000"},
	} {
		t.Run(testCase.environment+"/"+testCase.origin, func(t *testing.T) {
			t.Parallel()
			got, err := parseAdminOrigin(testCase.environment, testCase.origin)
			if err != nil || got != testCase.origin {
				t.Fatalf("parseAdminOrigin(%q, %q) = %q, %v", testCase.environment, testCase.origin, got, err)
			}
		})
	}
}

func TestParseAdminOriginRejectsDevelopmentDefaultPortsAndNoncanonicalIPv6(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		"http://localhost:80",
		"http://127.0.0.1:80",
		"http://[::1]:80",
		"http://[0:0:0:0:0:0:0:1]:3000",
		"http://[0:0:0:0:0:ffff:c000:0201]:3000",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			if _, err := parseAdminOrigin("development", raw); err == nil {
				t.Fatalf("parseAdminOrigin accepted non-browser-canonical origin %q", raw)
			}
		})
	}
}

func encodedAdminKey(value byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{value}, 32))
}
func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) { value, ok := values[key]; return value, ok }
}
func cloneAdminEnv(values map[string]string) map[string]string {
	clone := make(map[string]string, len(values))
	for key, value := range values {
		clone[key] = value
	}
	return clone
}
