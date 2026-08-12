package contract

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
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

func TestAdminAPIProxyPreservesOriginalHostForEveryLocation(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Fatal("docker is required for the Nginx proxy semantics test")
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test path")
	}
	productionPath := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "deploy", "nginx", "admin-auth-rate-limit.conf"))
	production, err := os.ReadFile(productionPath)
	if err != nil {
		t.Fatal(err)
	}
	tempDir, err := os.MkdirTemp(filepath.Dir(productionPath), ".nginx-contract-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tempDir) })
	proxyConfig := strings.ReplaceAll(string(production), "proxy_pass http://127.0.0.1:8080;", "proxy_pass http://admin-host-upstream:8080;")
	if err := os.WriteFile(filepath.Join(tempDir, "proxy.conf"), []byte(proxyConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	upstreamConfig := `server { listen 8080; default_type text/plain; return 200 "$http_host\n"; }`
	if err := os.WriteFile(filepath.Join(tempDir, "upstream.conf"), []byte(upstreamConfig), 0o600); err != nil {
		t.Fatal(err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	network := "travel-china-nginx-" + suffix
	upstream := "travel-china-upstream-" + suffix
	proxy := "travel-china-proxy-" + suffix
	runDocker(t, "network", "create", network)
	t.Cleanup(func() { _ = exec.Command("docker", "network", "rm", network).Run() })
	runDocker(t, "run", "-d", "--network", network, "--network-alias", "admin-host-upstream", "--name", upstream,
		"-v", filepath.Join(tempDir, "upstream.conf")+":/etc/nginx/conf.d/default.conf:ro", "nginx:stable-alpine")
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", upstream).Run() })
	runDocker(t, "run", "-d", "--network", network, "--name", proxy,
		"-v", filepath.Join(tempDir, "proxy.conf")+":/etc/nginx/conf.d/default.conf:ro", "nginx:stable-alpine")
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", proxy).Run() })

	paths := []string{
		"/api/admin/v1/auth/login",
		"/api/admin/v1/auth/activate",
		"/api/admin/v1/auth/reset-password",
		"/api/admin/v1/accounts",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			var output []byte
			var requestErr error
			for attempt := 0; attempt < 20; attempt++ {
				output, requestErr = exec.Command("docker", "run", "--rm", "--network", network,
					"nginx:stable-alpine", "wget", "-q", "-O", "-", "--header=Host: admin.example.test:8443", "http://"+proxy+path).CombinedOutput()
				if requestErr == nil && strings.TrimSpace(string(output)) == "admin.example.test:8443" {
					return
				}
				if requestErr == nil {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			proxyLogs, _ := exec.Command("docker", "logs", proxy).CombinedOutput()
			upstreamLogs, _ := exec.Command("docker", "logs", upstream).CombinedOutput()
			t.Fatalf("proxy request failed or changed Host: %v\n%s\nproxy logs:\n%s\nupstream logs:\n%s", requestErr, output, proxyLogs, upstreamLogs)
		})
	}
}

func runDocker(t *testing.T, arguments ...string) {
	t.Helper()
	output, err := exec.Command("docker", arguments...).CombinedOutput()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
}
