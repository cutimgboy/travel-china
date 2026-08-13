package observability

import (
	"context"
	"errors"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type SessionSnapshotter interface {
	SessionMetricSnapshot(context.Context, time.Time) (active, revoked int64, err error)
}

type sessionCollector struct {
	snapshotter SessionSnapshotter
	now         func() time.Time
	timeout     time.Duration
	description *prometheus.Desc
}

func NewSessionCollector(snapshotter SessionSnapshotter, now func() time.Time, timeout time.Duration) (prometheus.Collector, error) {
	if snapshotter == nil || now == nil || timeout <= 0 {
		return nil, errors.New("invalid Session collector dependency")
	}
	return &sessionCollector{
		snapshotter: snapshotter,
		now:         now,
		timeout:     timeout,
		description: prometheus.NewDesc(
			"travel_china_identity_sessions",
			"Administrator Session counts from a fresh bounded PostgreSQL snapshot.",
			[]string{"state"},
			nil,
		),
	}, nil
}

func (c *sessionCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.description
}

func (c *sessionCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	active, revoked, err := c.snapshotter.SessionMetricSnapshot(ctx, c.now())
	if err != nil {
		return
	}
	ch <- prometheus.MustNewConstMetric(c.description, prometheus.GaugeValue, nonnegativeCount(active), string(SessionActive))
	ch <- prometheus.MustNewConstMetric(c.description, prometheus.GaugeValue, nonnegativeCount(revoked), string(SessionRevoked))
}

func nonnegativeCount(value int64) float64 {
	if value < 0 {
		return 0
	}
	return float64(value)
}

var _ prometheus.Collector = (*sessionCollector)(nil)
