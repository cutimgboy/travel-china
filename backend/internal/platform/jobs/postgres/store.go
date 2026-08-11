package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Claim(ctx context.Context, owner string, now time.Time, lease time.Duration) (jobs.Job, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return jobs.Job{}, false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	if err := queries.MarkExpiredMaxAttemptJobsDead(ctx, pgTime(now)); err != nil {
		return jobs.Job{}, false, err
	}
	row, err := queries.ClaimJob(ctx, dbgen.ClaimJobParams{Owner: pgText(owner), LeaseExpiresAt: pgTime(now.Add(lease)), Now: pgTime(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		if err := tx.Commit(ctx); err != nil {
			return jobs.Job{}, false, err
		}
		return jobs.Job{}, false, nil
	}
	if err != nil {
		return jobs.Job{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return jobs.Job{}, false, err
	}
	return mapJob(row), true, nil
}

func (s *Store) Complete(ctx context.Context, id uuid.UUID, owner string, now time.Time) (bool, error) {
	_, err := dbgen.New(s.pool).CompleteJob(ctx, dbgen.CompleteJobParams{Now: pgTime(now), ID: pgUUID(id), Owner: pgText(owner)})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Renew(ctx context.Context, id uuid.UUID, owner string, now time.Time, lease time.Duration) (bool, error) {
	_, err := dbgen.New(s.pool).RenewJobLease(ctx, dbgen.RenewJobLeaseParams{
		LeaseExpiresAt: pgTime(now.Add(lease)), Now: pgTime(now), ID: pgUUID(id), Owner: pgText(owner),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Fail(ctx context.Context, id uuid.UUID, owner string, now, availableAt time.Time, errorCode string, permanent bool) (bool, error) {
	_, err := dbgen.New(s.pool).FailJob(ctx, dbgen.FailJobParams{
		Permanent: permanent, AvailableAt: pgTime(availableAt), ErrorCode: pgText(errorCode), Now: pgTime(now), ID: pgUUID(id), Owner: pgText(owner),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Replay(ctx context.Context, id uuid.UUID, now time.Time) (bool, error) {
	_, err := dbgen.New(s.pool).ReplayDeadJob(ctx, dbgen.ReplayDeadJobParams{Now: pgTime(now), ID: pgUUID(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Enqueue(ctx context.Context, spec jobs.Spec, now time.Time) (bool, error) {
	if spec.Kind == "" || spec.DedupeKey == "" || spec.MaxAttempts < 1 {
		return false, errors.New("invalid enqueued job spec")
	}
	_, err := dbgen.New(s.pool).EnqueueJob(ctx, dbgen.EnqueueJobParams{
		ID: pgUUID(uuid.New()), Kind: spec.Kind, DedupeKey: spec.DedupeKey, Payload: spec.Payload,
		MaxAttempts: int32(spec.MaxAttempts), Now: pgTime(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func mapJob(row dbgen.PlatformJob) jobs.Job {
	job := jobs.Job{
		ID: uuid.UUID(row.ID.Bytes), Kind: row.Kind, DedupeKey: row.DedupeKey, Payload: row.Payload,
		Status: jobs.Status(row.Status), Attempts: int(row.Attempts), MaxAttempts: int(row.MaxAttempts),
		AvailableAt: row.AvailableAt.Time, LeaseOwner: row.LeaseOwner.String, LastErrorCode: row.LastErrorCode.String,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}
	if row.LeaseExpiresAt.Valid {
		value := row.LeaseExpiresAt.Time
		job.LeaseExpiresAt = &value
	}
	if row.CompletedAt.Valid {
		value := row.CompletedAt.Time
		job.CompletedAt = &value
	}
	return job
}

func pgUUID(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: true} }
func pgText(value string) pgtype.Text    { return pgtype.Text{String: value, Valid: true} }
func pgTime(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

var _ jobs.Store = (*Store)(nil)
var _ jobs.Enqueuer = (*Store)(nil)
