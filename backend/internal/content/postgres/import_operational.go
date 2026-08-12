package postgres

import (
	"context"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/jackc/pgx/v5/pgxpool"
)

type importOperationalStore struct{ queries *dbgen.Queries }

func NewImportOperationalStore(pool *pgxpool.Pool) importing.OperationalSnapshotReader {
	return &importOperationalStore{queries: dbgen.New(pool)}
}

func (s *importOperationalStore) Snapshot(ctx context.Context, now time.Time) (importing.OperationalSnapshot, error) {
	rows, err := s.queries.GetImportOperationalSignals(ctx)
	if err != nil {
		return importing.OperationalSnapshot{}, err
	}
	snapshot := importing.OperationalSnapshot{
		BatchStatuses:  make(map[string]int64),
		RecordStatuses: make(map[string]int64),
		QualityIssues:  make(map[string]int64),
		FlowCounts:     make(map[string]int64),
		FailureStages:  make(map[string]int64),
	}
	for _, row := range rows {
		switch row.SignalGroup {
		case "batch_status":
			snapshot.BatchStatuses[row.SignalCode] += row.TotalCount
		case "record_status":
			snapshot.RecordStatuses[row.SignalCode] += row.TotalCount
		case "quality":
			snapshot.QualityIssues[row.SignalCode] += row.TotalCount
		case "flow":
			snapshot.FlowCounts[row.SignalCode] += row.TotalCount
		case "failure_stage":
			snapshot.FailureStages[row.SignalCode] += row.TotalCount
		case "oldest_pending":
			if row.OldestAt.Valid && now.After(row.OldestAt.Time) {
				snapshot.OldestPendingAge = now.Sub(row.OldestAt.Time)
			}
		}
	}
	return snapshot, nil
}

var _ importing.OperationalSnapshotReader = (*importOperationalStore)(nil)
