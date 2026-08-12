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
	ListEditorReferences(ctx context.Context, locale string, limit int, after *EditorReferenceCursor) (EditorReferencePage, error)
	ListStatusLog(ctx context.Context, poiID uuid.UUID, limit int, after *StatusLogCursor) (StatusLogPage, error)
}

// PublicPOIStore is the read-only seam used by the unauthenticated transport.
// Its adapter must return only immutable current publication snapshots.
type PublicPOIStore interface {
	Get(ctx context.Context, id uuid.UUID) (PublicPOI, error)
	List(ctx context.Context, filter PublicPOIFilter) (PublicPOIPage, error)
}

type TxStore interface {
	platformaudit.Writer
	LockCity(ctx context.Context, id uuid.UUID) (ReferenceState, error)
	LockDictionary(ctx context.Context, kind DictionaryKind, id uuid.UUID) (DictionaryRef, error)
	LockMedia(ctx context.Context, id uuid.UUID) (MediaReferenceState, error)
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

// PublicationTxStore is the narrower transactional capability needed by
// Publish and Offline. Keeping it separate avoids making import/admin draft
// stores depend on publication persistence details.
type PublicationTxStore interface {
	TxStore
	LockPOIForPublication(ctx context.Context, id uuid.UUID) (POI, error)
	FindPublicationByID(ctx context.Context, id uuid.UUID) (Publication, error)
	FindPublicationByIdempotencyKey(ctx context.Context, key string) (Publication, bool, error)
	NextPublicationNumber(ctx context.Context, poiID uuid.UUID) (int64, error)
	InsertPublication(ctx context.Context, publication Publication) error
}
