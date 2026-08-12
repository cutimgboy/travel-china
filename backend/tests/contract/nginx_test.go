package contract

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"testing"
)

func TestAdminAuthLimiterScopesOnlyAuthenticationEndpoints(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test path")
	}
	path := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "deploy", "nginx", "admin-auth-rate-limit.conf"))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`location = ([^ ]+) \{\s+limit_req zone=admin_auth`).FindAllStringSubmatch(string(raw), -1)
	paths := make([]string, 0, len(matches))
	for _, match := range matches {
		paths = append(paths, match[1])
	}
	sort.Strings(paths)
	want := []string{"/api/admin/v1/auth/activate", "/api/admin/v1/auth/login", "/api/admin/v1/auth/reset-password"}
	if len(paths) != len(want) {
		t.Fatalf("limited paths=%v", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("limited paths=%v want=%v", paths, want)
		}
	}
}
