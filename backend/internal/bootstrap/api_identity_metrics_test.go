package bootstrap

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	identityobservability "github.com/cutimgboy/travel-china/backend/internal/identity/observability"
	"github.com/prometheus/client_golang/prometheus"
)

func TestIdentitySessionCollectorFailureIsBoundedAndDoesNotAffectAuthentication(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics, err := identityobservability.NewMetrics(registry)
	if err != nil {
		t.Fatal(err)
	}
	snapshots := &blockingSessionSnapshotStub{}
	collector, err := identityobservability.NewSessionCollector(snapshots, time.Now, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(collector); err != nil {
		t.Fatal(err)
	}
	observed := &identityAuthenticationMetrics{Authentication: &authenticationMetricsStub{}, metrics: metrics}

	if _, err := observed.Login(context.Background(), identityapp.LoginCommand{}); err != nil {
		t.Fatalf("metrics dependency changed successful Login result: %v", err)
	}
	if got := snapshots.calls.Load(); got != 0 {
		t.Fatalf("business request performed Session snapshot: calls=%d", got)
	}

	started := time.Now()
	if _, err := registry.Gather(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed >= 200*time.Millisecond {
		t.Fatalf("failed Session snapshot blocked scrape for %s", elapsed)
	}
	if got := snapshots.calls.Load(); got != 1 {
		t.Fatalf("scrape snapshot calls=%d", got)
	}
}

type authenticationMetricsStub struct{ identityapp.Authentication }

func (*authenticationMetricsStub) Login(context.Context, identityapp.LoginCommand) (identityapp.SessionGrant, error) {
	return identityapp.SessionGrant{}, nil
}

type blockingSessionSnapshotStub struct{ calls atomic.Int64 }

func (s *blockingSessionSnapshotStub) SessionMetricSnapshot(ctx context.Context, _ time.Time) (int64, int64, error) {
	s.calls.Add(1)
	<-ctx.Done()
	return 0, 0, errors.New("metrics database unavailable")
}
