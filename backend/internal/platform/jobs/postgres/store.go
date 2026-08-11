package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		result[index] = mapJob(row)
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
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	current, err := queries.LockJobForReplay(ctx, pgUUID(request.JobID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && current.Status != string(jobs.StatusDead)) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	beforeState, err := json.Marshal(map[string]any{"status": current.Status, "attempts": current.Attempts, "lastErrorCode": current.LastErrorCode.String})
	if err != nil {
		return false, err
	}
	afterState, err := json.Marshal(map[string]any{"status": jobs.StatusPending, "attempts": 0, "reason": request.Reason})
	if err != nil {
		return false, err
	}
	if _, err := queries.ReplayDeadJob(ctx, dbgen.ReplayDeadJobParams{Now: pgTime(request.OccurredAt), ID: pgUUID(request.JobID)}); err != nil {
		return false, err
	}
	if err := queries.InsertJobReplayAudit(ctx, dbgen.InsertJobReplayAuditParams{
		ID: pgUUID(uuid.New()), ActorID: pgUUID(request.OperatorID), ActorName: pgText(request.OperatorName), JobID: pgUUID(request.JobID),
		BeforeState: beforeState, AfterState: afterState, RequestID: fmt.Sprintf("jobctl-replay:%s:%s", request.JobID, uuid.New()), OccurredAt: pgTime(request.OccurredAt),
	}); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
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
var _ jobs.Replayer = (*Store)(nil)
