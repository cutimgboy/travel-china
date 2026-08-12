package observability

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
)

func TestMetricsExposeOnlyBoundedIdentityDimensions(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics, err := NewMetrics(registry)
	if err != nil {
		t.Fatal(err)
	}
	metrics.ObserveAuthentication(context.Background(), AuthenticationSucceeded, AuthenticationReasonNone, time.Millisecond)
	metrics.ObserveArgon2(context.Background(), password.OperationHash, 2*time.Millisecond, 3*time.Millisecond)
	metrics.ObserveSessions(context.Background(), SessionActive, 3)
	metrics.ObserveAuthorization(context.Background(), ResultDenied, "", domain.PermissionPOIRead, time.Millisecond)
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for _, family := range families {
		_, _ = expfmt.MetricFamilyToText(&output, family)
	}
	text := output.String()
	for _, forbidden := range []string{"email", "admin_id", "session_id", "role", "cookie", "origin", "token", "request_id", "error"} {
		if strings.Contains(strings.ToLower(text), forbidden) {
			t.Fatalf("metrics expose forbidden dimension %q: %s", forbidden, text)
		}
	}
	if !strings.Contains(text, `permission="content.poi.read"`) || !strings.Contains(text, `result="succeeded"`) {
		t.Fatalf("controlled labels missing: %s", text)
	}
}

func TestMetricsFoldInvalidEnumsToUnknown(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics, _ := NewMetrics(registry)
	metrics.ObserveAuthentication(context.Background(), AuthenticationResult("person@example.test"), AuthenticationReason("secret-value"), 0)
	metrics.ObserveAuthorization(context.Background(), Result("admin-id"), Reason("role-name"), domain.PermissionCode("arbitrary.permission"), 0)
	families, _ := registry.Gather()
	var output strings.Builder
	for _, family := range families {
		_, _ = expfmt.MetricFamilyToText(&output, family)
	}
	if strings.Contains(output.String(), "person@example.test") || strings.Contains(output.String(), "secret-value") || strings.Contains(output.String(), "admin-id") || strings.Contains(output.String(), "role-name") || strings.Contains(output.String(), "arbitrary.permission") {
		t.Fatalf("unbounded labels escaped: %s", output.String())
	}
}
