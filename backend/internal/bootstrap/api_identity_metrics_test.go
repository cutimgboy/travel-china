package bootstrap

import (
	"context"
	"errors"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	identityobservability "github.com/cutimgboy/travel-china/backend/internal/identity/observability"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
)

func TestIdentitySessionMetricSnapshotsUseGlobalCountsAtControlledPoints(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics, err := identityobservability.NewMetrics(registry)
	if err != nil {
		t.Fatal(err)
	}
	snapshots := &sessionSnapshotStub{values: [][2]int64{{5, 2}, {4, 3}, {3, 4}, {1, 6}}}
	authentication := &authenticationMetricsStub{revokeResult: identityapp.RevokeResult{Revoked: true}}
	observed := &identityAuthenticationMetrics{Authentication: authentication, metrics: metrics, sessions: snapshots, now: func() time.Time { return time.Unix(100, 0) }}
	if _, err := observed.Login(context.Background(), identityapp.LoginCommand{}); err != nil {
		t.Fatal(err)
	}
	if _, err := observed.ListOwnSessions(context.Background(), domain.AdminPrincipal{}); err != nil {
		t.Fatal(err)
	}
	if _, err := observed.RevokeOwnSession(context.Background(), domain.AdminPrincipal{}, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := observed.RevokeAllOwnSessions(context.Background(), domain.AdminPrincipal{}); err != nil {
		t.Fatal(err)
	}
	if snapshots.calls != 4 {
		t.Fatalf("snapshot calls = %d", snapshots.calls)
	}
	if got := identitySessionMetric(t, registry, "active"); got != 1 {
		t.Fatalf("active gauge = %v", got)
	}
	if got := identitySessionMetric(t, registry, "revoked"); got != 6 {
		t.Fatalf("revoked gauge = %v", got)
	}
}

func TestIdentitySessionMetricSnapshotFailureDoesNotChangeBusinessResult(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics, _ := identityobservability.NewMetrics(registry)
	snapshots := &sessionSnapshotStub{err: errors.New("metrics database unavailable")}
	observed := &identityAuthenticationMetrics{Authentication: &authenticationMetricsStub{}, metrics: metrics, sessions: snapshots, now: time.Now}
	if _, err := observed.Login(context.Background(), identityapp.LoginCommand{}); err != nil {
		t.Fatalf("metrics failure changed successful Login result: %v", err)
	}
}

type authenticationMetricsStub struct {
	identityapp.Authentication
	revokeResult identityapp.RevokeResult
}

func (*authenticationMetricsStub) Login(context.Context, identityapp.LoginCommand) (identityapp.SessionGrant, error) {
	return identityapp.SessionGrant{}, nil
}
func (*authenticationMetricsStub) ListOwnSessions(context.Context, domain.AdminPrincipal) ([]identityapp.SessionView, error) {
	return []identityapp.SessionView{{}, {}}, nil
}
func (s *authenticationMetricsStub) RevokeOwnSession(context.Context, domain.AdminPrincipal, uuid.UUID) (identityapp.RevokeResult, error) {
	return s.revokeResult, nil
}
func (*authenticationMetricsStub) RevokeAllOwnSessions(context.Context, domain.AdminPrincipal) error {
	return nil
}

type sessionSnapshotStub struct {
	values [][2]int64
	err    error
	calls  int
}

func (s *sessionSnapshotStub) SessionMetricSnapshot(context.Context, time.Time) (int64, int64, error) {
	index := s.calls
	s.calls++
	if s.err != nil {
		return 0, 0, s.err
	}
	return s.values[index][0], s.values[index][1], nil
}

func identitySessionMetric(t *testing.T, registry *prometheus.Registry, state string) float64 {
	t.Helper()
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() != "travel_china_identity_sessions" {
			continue
		}
		for _, metric := range family.Metric {
			for _, label := range metric.Label {
				if label.GetName() == "state" && label.GetValue() == state {
					return metric.GetGauge().GetValue()
				}
			}
		}
	}
	t.Fatalf("identity Session metric %q not found", state)
	return 0
}
