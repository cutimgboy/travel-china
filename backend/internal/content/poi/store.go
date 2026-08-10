package poi

import (
	"context"

	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

type Store interface {
	platformaudit.Writer
	InTx(ctx context.Context, fn func(context.Context, TxStore) error) error
	GetPOI(ctx context.Context, id uuid.UUID) (POI, error)
	FindCandidates(ctx context.Context, query CandidateQuery) ([]CandidateSummary, error)
	CurrentComparableFields(ctx context.Context, id uuid.UUID) (ComparableFields, error)
	ListDrafts(ctx context.Context, filter AdminListFilter) (POIPage, error)
	ListDictionaries(ctx context.Context, locale string, limit int, after *DictionaryCursor) (DictionaryPage, error)
	ListStatusLog(ctx context.Context, poiID uuid.UUID, limit int, after *StatusLogCursor) (StatusLogPage, error)
}

type TxStore interface {
	platformaudit.Writer
	LockCity(ctx context.Context, id uuid.UUID) (ReferenceState, error)
	LockDictionary(ctx context.Context, kind DictionaryKind, id uuid.UUID) (DictionaryRef, error)
	LockMedia(ctx context.Context, id uuid.UUID) (ReferenceState, error)
	GetPOI(ctx context.Context, id uuid.UUID) (POI, error)
	CreatePOI(ctx context.Context, poi POI) error
	UpdatePOI(ctx context.Context, poi POI, expectedVersion int64) (bool, error)
	ReplaceTranslations(ctx context.Context, poiID uuid.UUID, values []Translation) error
	ReplaceOpeningPeriods(ctx context.Context, poiID uuid.UUID, values []OpeningPeriod) error
	ReplaceMedia(ctx context.Context, poiID uuid.UUID, values []MediaLink) error
	ReplaceFacilities(ctx context.Context, poiID uuid.UUID, values []FacilityLink) error
	ReplaceEmbassy(ctx context.Context, poiID uuid.UUID, value *Embassy) error
	AppendStatusLog(ctx context.Context, entry StatusLog) error
	EnqueueOutbox(ctx context.Context, event OutboxEvent) error
}
