package postgres

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type referenceStore struct{ queries *dbgen.Queries }

func NewReferenceStore(pool *pgxpool.Pool) poi.ReferenceStore {
	return &referenceStore{queries: dbgen.New(pool)}
}

func (s *referenceStore) FindOrphans(ctx context.Context, sampleLimit int) ([]poi.OrphanFinding, error) {
	rows, err := s.queries.FindReferenceOrphans(ctx, int32(sampleLimit))
	if err != nil {
		return nil, err
	}
	findings := make([]poi.OrphanFinding, len(rows))
	for index, row := range rows {
		samples := make([]uuid.UUID, 0, len(row.SampleIds))
		for _, id := range row.SampleIds {
			if id.Valid {
				samples = append(samples, uuid.UUID(id.Bytes))
			}
		}
		findings[index] = poi.OrphanFinding{Family: poi.OrphanFamily(row.Family), Count: row.TotalCount, SampleIDs: samples}
	}
	return findings, nil
}

var _ poi.ReferenceStore = (*referenceStore)(nil)
