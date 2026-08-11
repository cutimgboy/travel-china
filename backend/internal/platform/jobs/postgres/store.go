package postgres

import (
	"context"
	"errors"
	"strings"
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

func (s *Store) SweepExpired(ctx context.Context, now time.Time) ([]jobs.Job, error) {
	rows, err := dbgen.New(s.pool).MarkExpiredMaxAttemptJobsDead(ctx, pgTime(now))
	if err != nil {
		return nil, err
	}
	result := make([]jobs.Job, len(rows))
	for index, row := range rows {
		result[index] = mapExpiredJob(row)
	}
	return result, nil
}

func (s *Store) Claim(ctx context.Context, owner string, now time.Time, lease time.Duration) (jobs.Job, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return jobs.Job{}, false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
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

func (s *Store) Replay(ctx context.Context, request jobs.ReplayRequest) (bool, error) {
	request.OperatorName = strings.TrimSpace(request.OperatorName)
	request.Reason = strings.TrimSpace(request.Reason)
	if request.JobID == uuid.Nil || request.OperatorID == uuid.Nil || request.OperatorName == "" || len(request.OperatorName) > 200 || request.Reason == "" || len(request.Reason) > 1000 || request.OccurredAt.IsZero() {
		return false, errors.New("job replay requires job, operator id/name, reason, and occurrence time")
	}
	return dbgen.New(s.pool).ReplayDeadJobWithAudit(ctx, dbgen.ReplayDeadJobWithAuditParams{
		JobID: pgUUID(request.JobID), OperatorID: pgUUID(request.OperatorID), OperatorName: request.OperatorName,
		Reason: request.Reason, OccurredAt: pgTime(request.OccurredAt),
	})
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
	return mapJobColumns(
		row.ID, row.Kind, row.DedupeKey, row.Payload, row.Status, row.Attempts, row.MaxAttempts,
		row.AvailableAt, row.LeaseOwner, row.LeaseExpiresAt, row.LastErrorCode, row.CreatedAt, row.UpdatedAt, row.CompletedAt,
	)
}

func mapExpiredJob(row dbgen.MarkExpiredMaxAttemptJobsDeadRow) jobs.Job {
	return mapJobColumns(
		row.ID, row.Kind, row.DedupeKey, row.Payload, row.Status, row.Attempts, row.MaxAttempts,
		row.AvailableAt, row.LeaseOwner, row.LeaseExpiresAt, row.LastErrorCode, row.CreatedAt, row.UpdatedAt, row.CompletedAt,
	)
}

func mapJobColumns(id pgtype.UUID, kind, dedupeKey string, payload []byte, status string, attempts, maxAttempts int32, availableAt pgtype.Timestamptz, leaseOwner pgtype.Text, leaseExpiresAt pgtype.Timestamptz, lastErrorCode pgtype.Text, createdAt, updatedAt, completedAt pgtype.Timestamptz) jobs.Job {
	job := jobs.Job{
		ID: uuid.UUID(id.Bytes), Kind: kind, DedupeKey: dedupeKey, Payload: payload,
		Status: jobs.Status(status), Attempts: int(attempts), MaxAttempts: int(maxAttempts),
		AvailableAt: availableAt.Time, LeaseOwner: leaseOwner.String, LastErrorCode: lastErrorCode.String,
		CreatedAt: createdAt.Time, UpdatedAt: updatedAt.Time,
	}
	if leaseExpiresAt.Valid {
		value := leaseExpiresAt.Time
		job.LeaseExpiresAt = &value
	}
	if completedAt.Valid {
		value := completedAt.Time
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
var _ jobs.Replayer = (*Store)(nil)
