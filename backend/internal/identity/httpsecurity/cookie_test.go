package httpsecurity

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

func TestCookiePolicyUsesExactEnvironmentAttributes(t *testing.T) {
	t.Parallel()
	token, err := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("s", secret.TokenBytes)))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		environment Environment
		transport   Transport
		want        string
	}{
		"production HTTPS":  {EnvironmentProduction, TransportHTTPS, "__Host-travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; Secure; SameSite=Strict"},
		"staging HTTPS":     {EnvironmentStaging, TransportHTTPS, "__Host-travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; Secure; SameSite=Strict"},
		"development HTTPS": {EnvironmentDevelopment, TransportHTTPS, "__Host-travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; Secure; SameSite=Strict"},
		"test HTTPS":        {EnvironmentTest, TransportHTTPS, "__Host-travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; Secure; SameSite=Strict"},
		"development HTTP":  {EnvironmentDevelopment, TransportHTTP, "travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; SameSite=Strict"},
		"test HTTP":         {EnvironmentTest, TransportHTTP, "travel_china_admin_session=" + token.Expose() + "; Path=/; HttpOnly; SameSite=Strict"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			policy, err := NewCookiePolicy(testCase.environment, testCase.transport)
			if err != nil {
				t.Fatal(err)
			}
			if got := policy.SetHeader(token); got != testCase.want {
				t.Fatalf("Set-Cookie = %q, want %q", got, testCase.want)
			}
			clear := policy.ClearHeader()
			if !strings.Contains(clear, policy.Name()+"=;") || !strings.Contains(clear, "Path=/") || !strings.Contains(clear, "HttpOnly") || !strings.Contains(clear, "SameSite=Strict") || !strings.Contains(clear, "Max-Age=0") {
				t.Fatalf("clear header = %q", clear)
			}
			if policy.Secure() != (testCase.transport == TransportHTTPS) {
				t.Fatalf("Secure = %v", policy.Secure())
			}
		})
	}
}

func TestCookiePolicyRejectsMissingDuplicateMalformedAndNonCanonicalBearer(t *testing.T) {
	t.Parallel()
	policy, err := NewCookiePolicy(EnvironmentTest, TransportHTTP)
	if err != nil {
		t.Fatal(err)
	}
	valid, _ := secret.GenerateSessionToken(strings.NewReader(strings.Repeat("v", secret.TokenBytes)))
	cases := map[string][]string{
		"missing":                    nil,
		"empty":                      {policy.Name() + "="},
		"malformed":                  {policy.Name() + "=not_base64"},
		"padded":                     {policy.Name() + "=" + valid.Expose() + "="},
		"duplicate line":             {policy.Name() + "=" + valid.Expose(), policy.Name() + "=" + valid.Expose()},
		"duplicate pair":             {policy.Name() + "=" + valid.Expose() + "; " + policy.Name() + "=" + valid.Expose()},
		"wrong name":                 {"__Host-travel_china_admin_session=" + valid.Expose()},
		"quoted":                     {policy.Name() + "=\"" + valid.Expose() + "\""},
		"escaped":                    {policy.Name() + "=" + valid.Expose() + "\\"},
		"control octet":              {policy.Name() + "=" + valid.Expose() + "\x01"},
		"malformed before target":    {"broken; " + policy.Name() + "=" + valid.Expose()},
		"empty unrelated value":      {"theme=; " + policy.Name() + "=" + valid.Expose()},
		"target before malformed":    {policy.Name() + "=" + valid.Expose() + "; broken"},
		"duplicate around malformed": {policy.Name() + "=" + valid.Expose() + "; broken; " + policy.Name() + "=" + valid.Expose()},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "http://admin.test/api/admin/v1/auth/session", nil)
			for _, header := range headers {
				request.Header.Add("Cookie", header)
			}
			if _, err := policy.Read(request); err == nil {
				t.Fatal("Read accepted invalid Session cookie")
			}
		})
	}
	request := httptest.NewRequest("GET", "http://admin.test/api/admin/v1/auth/session", nil)
	request.Header.Set("Cookie", "theme=dark; "+policy.Name()+"="+valid.Expose())
	parsed, err := policy.Read(request)
	if err != nil || parsed.Expose() != valid.Expose() {
		t.Fatalf("valid cookie: token=%v err=%v", parsed, err)
	}
}

func TestCookiePolicyRejectsEnvironmentTransportCombinationsOutsideDeploymentPolicy(t *testing.T) {
	t.Parallel()
	for name, input := range map[string]struct {
		environment Environment
		transport   Transport
	}{
		"production HTTP":     {EnvironmentProduction, TransportHTTP},
		"staging HTTP":        {EnvironmentStaging, TransportHTTP},
		"unknown transport":   {EnvironmentTest, Transport("ftp")},
		"unknown environment": {Environment("preview"), TransportHTTPS},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewCookiePolicy(input.environment, input.transport); err == nil {
				t.Fatal("NewCookiePolicy accepted invalid environment/transport pair")
			}
		})
	}
}
