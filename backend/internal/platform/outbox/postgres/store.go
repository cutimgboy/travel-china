package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox"
	"github.com/cutimgboy/travel-china/backend/internal/platform/outbox/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool     *pgxpool.Pool
	observer outbox.DispatchFailureObserver
}

const (
	dispatchRetryBase = time.Second
	dispatchRetryMax  = 15 * time.Minute
)

func NewStore(pool *pgxpool.Pool, observers ...outbox.DispatchFailureObserver) *Store {
	store := &Store{pool: pool}
	if len(observers) != 0 {
		store.observer = observers[0]
	}
	return store
}

func (s *Store) Handoff(ctx context.Context, owner string, now time.Time, lease time.Duration, mappers map[string]outbox.Mapper) (bool, error) {
	kinds := make([]string, 0, len(mappers))
	for kind := range mappers {
		kinds = append(kinds, kind)
	}
	if len(kinds) == 0 {
		return false, nil
	}
	sort.Strings(kinds)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	row, err := queries.ClaimOutboxEvent(ctx, dbgen.ClaimOutboxEventParams{
		Owner: pgText(owner), LeaseExpiresAt: pgTime(now.Add(lease)), RegisteredKinds: kinds, Now: pgTime(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	event := mapEvent(row)
	mapper := mappers[event.Kind]
	if mapper == nil {
		return s.recordDispatchFailure(ctx, tx, queries, row, owner, now, outbox.CodeMapperFailed)
	}
	spec, err := mapper.Map(event)
	if err != nil {
		return s.recordDispatchFailure(ctx, tx, queries, row, owner, now, outbox.CodeMapperFailed)
	}
	if spec.Kind == "" || spec.DedupeKey == "" || spec.MaxAttempts < 1 {
		return s.recordDispatchFailure(ctx, tx, queries, row, owner, now, outbox.CodeInvalidJobSpec)
	}
	if err := queries.InsertHandoffJob(ctx, dbgen.InsertHandoffJobParams{
		ID: pgUUID(uuid.New()), Kind: spec.Kind, DedupeKey: spec.DedupeKey, Payload: spec.Payload,
		MaxAttempts: int32(spec.MaxAttempts), Now: pgTime(now),
	}); err != nil {
		return true, err
	}
	if _, err := queries.MarkOutboxDispatched(ctx, dbgen.MarkOutboxDispatchedParams{Now: pgTime(now), ID: row.ID, Owner: pgText(owner)}); err != nil {
		return true, err
	}
	if err := tx.Commit(ctx); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Store) recordDispatchFailure(ctx context.Context, tx pgx.Tx, queries *dbgen.Queries, row dbgen.PlatformOutboxEvent, owner string, now time.Time, code string) (bool, error) {
	nextAttemptAt := now.Add(dispatchRetryDelay(int(row.DispatchAttempts)))
	if _, err := queries.RecordOutboxDispatchFailure(ctx, dbgen.RecordOutboxDispatchFailureParams{
		NextAttemptAt: pgTime(nextAttemptAt), ErrorCode: pgText(code), ID: row.ID, Owner: pgText(owner),
	}); err != nil {
		return true, fmt.Errorf("record outbox dispatch failure: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return true, err
	}
	if s.observer != nil {
		s.observer.ObserveOutboxDispatchFailure(ctx, outbox.DispatchFailure{
			EventID: uuid.UUID(row.ID.Bytes), EventKind: row.EventKind, Attempts: int(row.DispatchAttempts),
			ErrorCode: code, NextAttemptAt: nextAttemptAt,
		})
	}
	return true, nil
}

func dispatchRetryDelay(attempt int) time.Duration {
	delay := dispatchRetryBase
	for current := 1; current < attempt && delay < dispatchRetryMax; current++ {
		delay *= 2
		if delay > dispatchRetryMax {
			return dispatchRetryMax
		}
	}
	return delay
}

func (s *Store) CountUndispatched(ctx context.Context) (map[string]int64, error) {
	rows, err := dbgen.New(s.pool).CountUndispatchedByKind(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.EventKind] = row.EventCount
	}
	return counts, nil
}

func mapEvent(row dbgen.PlatformOutboxEvent) outbox.Event {
	event := outbox.Event{
		ID: uuid.UUID(row.ID.Bytes), Kind: row.EventKind, AggregateKind: row.AggregateKind,
		AggregateID: uuid.UUID(row.AggregateID.Bytes), Payload: row.Payload, OccurredAt: row.OccurredAt.Time,
		DispatchAttempts: int(row.DispatchAttempts), DispatchOwner: row.DispatchOwner.String, LastErrorCode: row.LastErrorCode.String,
	}
	if row.DispatchedAt.Valid {
		value := row.DispatchedAt.Time
		event.DispatchedAt = &value
	}
	if row.NextAttemptAt.Valid {
		value := row.NextAttemptAt.Time
		event.NextAttemptAt = &value
	}
	if row.DispatchLeaseExpiresAt.Valid {
		value := row.DispatchLeaseExpiresAt.Time
		event.DispatchLeaseExpiresAt = &value
	}
	return event
}

func pgUUID(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: true} }
func pgText(value string) pgtype.Text    { return pgtype.Text{String: value, Valid: true} }
func pgTime(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

var _ outbox.Store = (*Store)(nil)
