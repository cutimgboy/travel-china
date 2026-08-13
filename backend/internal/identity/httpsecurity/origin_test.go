package httpsecurity

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSourceValidatorEnforcesExactHostOriginRefererAndFetchMetadata(t *testing.T) {
	t.Parallel()
	validator, err := NewSourceValidator("https://admin.example.com:8443")
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		method   string
		host     string
		origin   []string
		referer  string
		fetch    string
		wantFail bool
	}{
		"safe exact host":                         {method: http.MethodGet, host: "admin.example.com:8443"},
		"host mismatch":                           {method: http.MethodGet, host: "admin.example.com", wantFail: true},
		"unsafe exact origin":                     {method: http.MethodPost, host: "admin.example.com:8443", origin: []string{"https://admin.example.com:8443"}, fetch: "same-origin"},
		"origin harmless trailing slash rejected": {method: http.MethodPost, host: "admin.example.com:8443", origin: []string{"https://admin.example.com:8443/"}, wantFail: true},
		"origin null":                             {method: http.MethodDelete, host: "admin.example.com:8443", origin: []string{"null"}, wantFail: true},
		"multiple origin values":                  {method: http.MethodPost, host: "admin.example.com:8443", origin: []string{"https://admin.example.com:8443", "https://admin.example.com:8443"}, wantFail: true},
		"untrusted origin beats referer":          {method: http.MethodPost, host: "admin.example.com:8443", origin: []string{"https://evil.example"}, referer: "https://admin.example.com:8443/path", wantFail: true},
		"referer fallback":                        {method: http.MethodPatch, host: "admin.example.com:8443", referer: "https://admin.example.com:8443/path?q=1"},
		"referer wrong origin":                    {method: http.MethodPost, host: "admin.example.com:8443", referer: "https://admin.example.com.evil/path", wantFail: true},
		"source absent":                           {method: http.MethodPost, host: "admin.example.com:8443", wantFail: true},
		"cross site":                              {method: http.MethodGet, host: "admin.example.com:8443", fetch: "cross-site", wantFail: true},
		"same site exact source":                  {method: http.MethodPost, host: "admin.example.com:8443", origin: []string{"https://admin.example.com:8443"}, fetch: "same-site"},
		"same site absent source":                 {method: http.MethodPost, host: "admin.example.com:8443", fetch: "same-site", wantFail: true},
		"unknown fetch metadata":                  {method: http.MethodGet, host: "admin.example.com:8443", fetch: "future-site", wantFail: true},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(testCase.method, "https://admin.example.com:8443/api/admin/v1/auth/login", nil)
			request.Host = testCase.host
			for _, value := range testCase.origin {
				request.Header.Add("Origin", value)
			}
			if testCase.referer != "" {
				request.Header.Set("Referer", testCase.referer)
			}
			if testCase.fetch != "" {
				request.Header.Set("Sec-Fetch-Site", testCase.fetch)
			}
			err := validator.Validate(request)
			if (err != nil) != testCase.wantFail {
				t.Fatalf("Validate error = %v, wantFail=%v", err, testCase.wantFail)
			}
		})
	}
}

func TestSourceValidatorRequiresReviewedCanonicalConfiguredOrigin(t *testing.T) {
	t.Parallel()
	for _, origin := range []string{
		"https://admin.example.com:443",
		"https://0x7f.0.0.1",
		"https://0177.0.0.1",
		"https://127.1",
		"https://127.0.1",
		"https://2130706433",
		"http://localhost:80",
		"http://127.0.0.1:80",
		"http://[::1]:80",
		"http://[0:0:0:0:0:0:0:1]:3000",
		"http://[0:0:0:0:0:ffff:c000:0201]:3000",
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			if _, err := NewSourceValidator(origin); err == nil {
				t.Fatalf("NewSourceValidator accepted non-browser-canonical origin %q", origin)
			}
		})
	}
}

func TestCanonicalOriginRejectsWHATWGIPv4LikeAliases(t *testing.T) {
	t.Parallel()
	for _, origin := range []string{
		"https://0x7f.0.0.1",
		"https://0177.0.0.1",
		"https://127.1",
		"https://127.0.1",
		"https://2130706433",
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			if _, err := CanonicalOrigin(origin); err == nil {
				t.Fatalf("CanonicalOrigin accepted WHATWG IPv4-like alias %q", origin)
			}
		})
	}
}

func TestCanonicalOriginPreservesDNSAndCanonicalIPControls(t *testing.T) {
	t.Parallel()
	for _, origin := range []string{
		"https://api0x7f.example.com",
		"https://admin7.example.com",
		"https://127.0.0.1",
		"https://[2001:db8::1]",
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			got, err := CanonicalOrigin(origin)
			if err != nil || got != origin {
				t.Fatalf("CanonicalOrigin(%q) = %q, %v", origin, got, err)
			}
		})
	}
}

func TestSourceValidatorAcceptsCanonicalIPv4MappedIPv6Origin(t *testing.T) {
	t.Parallel()
	validator, err := NewSourceValidator("http://[::ffff:c000:201]:3000")
	if err != nil {
		t.Fatalf("canonical IPv4-mapped IPv6 rejected: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "http://[::ffff:c000:201]:3000/api/admin/v1/auth/login", nil)
	request.Host = "[::ffff:c000:201]:3000"
	request.Header.Set("Origin", "http://[::ffff:c000:201]:3000")
	if err := validator.Validate(request); err != nil {
		t.Fatalf("canonical IPv4-mapped IPv6 request rejected: %v", err)
	}
}

func TestSourceValidatorAcceptsCanonicalCompressedIPv6AndComparesExactOrigin(t *testing.T) {
	t.Parallel()
	validator, err := NewSourceValidator("http://[::1]:3000")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "http://[::1]:3000/api/admin/v1/auth/login", nil)
	request.Host = "[::1]:3000"
	request.Header.Set("Origin", "http://[::1]:3000")
	if err := validator.Validate(request); err != nil {
		t.Fatalf("canonical compressed IPv6 rejected: %v", err)
	}
	request.Header.Set("Origin", "http://[0:0:0:0:0:0:0:1]:3000")
	if err := validator.Validate(request); err == nil {
		t.Fatal("noncanonical IPv6 Origin header accepted")
	}
}
