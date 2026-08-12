package bootstrap

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestLoadAdminConfigValidatesOriginIndependentKeysAndRotation(t *testing.T) {
	t.Parallel()
	base := map[string]string{
		"ADMIN_PUBLIC_ORIGIN":                   "https://admin.example.test",
		"ADMIN_CSRF_HMAC_KEY":                   encodedAdminKey(1),
		"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":         encodedAdminKey(2),
		"ADMIN_ONE_TIME_TOKEN_KEY_VERSION":      "2",
		"ADMIN_SECURITY_FINGERPRINT_KEY":        encodedAdminKey(3),
		"ADMIN_PASSWORD_HASH_CONCURRENCY":       "4",
		"ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY":     encodedAdminKey(4),
		"ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION": "1",
		"ADMIN_ONE_TIME_TOKEN_ROTATION_WINDOW":  "30m",
	}
	config, err := LoadAdminConfig("production", mapLookup(base))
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
			env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY"], env["ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION"], env["ADMIN_ONE_TIME_TOKEN_ROTATION_WINDOW"] = encodedAdminKey(4), "2", "31m"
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
