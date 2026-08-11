package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
)

const (
	maintenanceInterval      = 5 * time.Minute
	referenceReconcileWindow = time.Hour
)

type maintenanceLoop struct {
	enqueuer       jobs.Enqueuer
	backlog        outbox.BacklogCounter
	logger         *slog.Logger
	interval       time.Duration
	now            func() time.Time
	ticks          <-chan time.Time
	observeBacklog func(map[string]int64)
}

func newMaintenanceLoop(enqueuer jobs.Enqueuer, backlog outbox.BacklogCounter, logger *slog.Logger) *maintenanceLoop {
	if logger == nil {
		logger = slog.Default()
	}
	return &maintenanceLoop{enqueuer: enqueuer, backlog: backlog, logger: logger, interval: maintenanceInterval, now: time.Now}
}

func (m *maintenanceLoop) Run(ctx context.Context) error {
	if m.enqueuer == nil || m.backlog == nil {
		return errors.New("maintenance enqueuer and backlog counter are required")
	}
	if m.logger == nil {
		m.logger = slog.Default()
	}
	if m.now == nil {
		m.now = time.Now
	}
	if err := m.RunOnce(ctx, m.now().UTC()); err != nil {
		return err
	}
	if m.ticks != nil {
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case tick, ok := <-m.ticks:
				if !ok {
					return nil
				}
				if err := m.RunOnce(ctx, tick.UTC()); err != nil {
					return err
				}
			}
		}
	}
	interval := m.interval
	if interval <= 0 {
		interval = maintenanceInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case tick := <-ticker.C:
			if err := m.RunOnce(ctx, tick.UTC()); err != nil {
				return err
			}
		}
	}
}

func (m *maintenanceLoop) RunOnce(ctx context.Context, now time.Time) error {
	if m.enqueuer == nil || m.backlog == nil {
		return errors.New("maintenance enqueuer and backlog counter are required")
	}
	if m.logger == nil {
		m.logger = slog.Default()
	}
	window := now.UTC().Truncate(referenceReconcileWindow)
	_, err := m.enqueuer.Enqueue(ctx, jobs.Spec{
		Kind: "reference.reconcile", DedupeKey: "reference.reconcile:" + window.Format(time.RFC3339),
		Payload: json.RawMessage(`{}`), MaxAttempts: 3,
	}, now.UTC())
	if err != nil {
		return err
	}
	counts, err := m.backlog.CountUndispatched(ctx)
	if err != nil {
		return err
	}
	if m.observeBacklog != nil {
		m.observeBacklog(counts)
	}
	kinds := make([]string, 0, len(counts))
	for kind := range counts {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		m.logger.InfoContext(ctx, "outbox undispatched backlog", "event_kind", kind, "undispatched_count", counts[kind])
	}
	return nil
}

var _ workerLoop = (*maintenanceLoop)(nil)
