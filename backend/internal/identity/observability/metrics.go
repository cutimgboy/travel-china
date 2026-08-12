package observability

import (
	"context"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	"github.com/prometheus/client_golang/prometheus"
)

type AuthenticationResult string
type AuthenticationReason string
type Argon2Operation string
type SessionState string

const (
	AuthenticationSucceeded         AuthenticationResult = "succeeded"
	AuthenticationFailed            AuthenticationResult = "failed"
	AuthenticationUnexpected        AuthenticationResult = "unexpected"
	AuthenticationReasonNone        AuthenticationReason = "none"
	AuthenticationReasonCredentials AuthenticationReason = "invalid_credentials"
	AuthenticationReasonLocked      AuthenticationReason = "locked"
	AuthenticationReasonInternal    AuthenticationReason = "internal"
	Argon2Hash                      Argon2Operation      = "hash"
	Argon2Verify                    Argon2Operation      = "verify"
	SessionActive                   SessionState         = "active"
	SessionRevoked                  SessionState         = "revoked"
)

type Metrics struct {
	authentication *prometheus.CounterVec
	authLatency    *prometheus.HistogramVec
	argonQueue     *prometheus.HistogramVec
	argonWork      *prometheus.HistogramVec
	sessions       *prometheus.GaugeVec
	denied         *prometheus.CounterVec
}

func NewMetrics(registerer prometheus.Registerer) (*Metrics, error) {
	if registerer == nil {
		registerer = prometheus.DefaultRegisterer
	}
	metrics := &Metrics{
		authentication: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: "travel_china", Subsystem: "identity", Name: "authentication_total", Help: "Administrator authentication attempts by controlled result and reason."}, []string{"result", "reason"}),
		authLatency:    prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: "travel_china", Subsystem: "identity", Name: "authentication_duration_seconds", Help: "Administrator authentication latency.", Buckets: prometheus.DefBuckets}, []string{"result"}),
		argonQueue:     prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: "travel_china", Subsystem: "identity", Name: "argon2_queue_duration_seconds", Help: "Argon2 queue latency.", Buckets: prometheus.DefBuckets}, []string{"operation"}),
		argonWork:      prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: "travel_china", Subsystem: "identity", Name: "argon2_work_duration_seconds", Help: "Argon2 work latency.", Buckets: prometheus.DefBuckets}, []string{"operation"}),
		sessions:       prometheus.NewGaugeVec(prometheus.GaugeOpts{Namespace: "travel_china", Subsystem: "identity", Name: "sessions", Help: "Administrator Session counts at controlled collection points."}, []string{"state"}),
		denied:         prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: "travel_china", Subsystem: "identity", Name: "permission_denied_total", Help: "Administrator permission denials by code-defined permission."}, []string{"result", "reason", "permission"}),
	}
	collectors := []prometheus.Collector{metrics.authentication, metrics.authLatency, metrics.argonQueue, metrics.argonWork, metrics.sessions, metrics.denied}
	for _, collector := range collectors {
		if err := registerer.Register(collector); err != nil {
			return nil, err
		}
	}
	return metrics, nil
}

func (m *Metrics) ObserveAuthentication(_ context.Context, result AuthenticationResult, reason AuthenticationReason, duration time.Duration) {
	if m == nil {
		return
	}
	result = boundedAuthenticationResult(result)
	reason = boundedAuthenticationReason(reason)
	m.authentication.WithLabelValues(string(result), string(reason)).Inc()
	m.authLatency.WithLabelValues(string(result)).Observe(nonnegativeSeconds(duration))
}
func (m *Metrics) ObserveArgon2(_ context.Context, operation password.Operation, queue, work time.Duration) {
	if m == nil {
		return
	}
	bounded := boundedArgon2Operation(Argon2Operation(operation))
	m.argonQueue.WithLabelValues(string(bounded)).Observe(nonnegativeSeconds(queue))
	m.argonWork.WithLabelValues(string(bounded)).Observe(nonnegativeSeconds(work))
}
func (m *Metrics) ObserveSessions(_ context.Context, state SessionState, count float64) {
	if m == nil {
		return
	}
	state = boundedSessionState(state)
	if count < 0 {
		count = 0
	}
	m.sessions.WithLabelValues(string(state)).Set(count)
}
func (m *Metrics) ObserveAuthorization(_ context.Context, result Result, reason Reason, permission domain.PermissionCode, _ time.Duration) {
	if m == nil {
		return
	}
	m.denied.WithLabelValues(string(boundedAuthorizationResult(result)), string(boundedAuthorizationReason(reason)), string(boundedPermission(permission))).Inc()
}
func boundedAuthenticationResult(v AuthenticationResult) AuthenticationResult {
	switch v {
	case AuthenticationSucceeded, AuthenticationFailed, AuthenticationUnexpected:
		return v
	default:
		return "unknown"
	}
}
func boundedAuthenticationReason(v AuthenticationReason) AuthenticationReason {
	switch v {
	case AuthenticationReasonNone, AuthenticationReasonCredentials, AuthenticationReasonLocked, AuthenticationReasonInternal:
		return v
	default:
		return "unknown"
	}
}
func boundedArgon2Operation(v Argon2Operation) Argon2Operation {
	if v == Argon2Hash || v == Argon2Verify {
		return v
	}
	return "unknown"
}
func boundedSessionState(v SessionState) SessionState {
	if v == SessionActive || v == SessionRevoked {
		return v
	}
	return "unknown"
}
func boundedAuthorizationResult(v Result) Result {
	if v == ResultDenied || v == ResultUnexpected {
		return v
	}
	return "unknown"
}
func boundedAuthorizationReason(v Reason) Reason {
	if v == "" || v == ReasonEventFailure {
		return v
	}
	return "unknown"
}
func boundedPermission(v domain.PermissionCode) domain.PermissionCode {
	catalog, err := domain.DefaultPermissionCatalog()
	if err == nil {
		if _, ok := catalog.Lookup(v); ok {
			return v
		}
	}
	return "unknown"
}
func nonnegativeSeconds(v time.Duration) float64 {
	if v < 0 {
		return 0
	}
	return v.Seconds()
}

var _ Observer = (*Metrics)(nil)
