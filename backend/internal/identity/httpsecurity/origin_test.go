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
