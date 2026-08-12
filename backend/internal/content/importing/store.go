package importing

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

const XLSXContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type IDGenerator func() uuid.UUID
type Clock func() time.Time

type ObjectInfo struct {
	Key         string
	Size        int64
	ContentType string
	Private     bool
}

type ObjectStore interface {
	PutPrivate(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	OpenPrivate(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
}

type Store interface {
	UpsertBatch(ctx context.Context, batch Batch, event ProcessRequested) (Batch, bool, error)
	GetBatch(ctx context.Context, id uuid.UUID) (Batch, error)
	ListRecords(ctx context.Context, query RecordQuery) (RecordPage, error)
	GetRecord(ctx context.Context, id uuid.UUID) (Record, error)
	ReplaceMatches(ctx context.Context, recordID uuid.UUID, matcherVersion string, matches []Match) error
	Resolve(ctx context.Context, request ResolutionRequest, work ResolutionWork) (Record, error)
}

// OperationalSnapshot is rebuilt from durable import tables by the Worker's
// low-frequency maintenance loop. Map keys are bounded by the adapter before
// they reach metric labels.
type OperationalSnapshot struct {
	BatchStatuses    map[string]int64
	RecordStatuses   map[string]int64
	QualityIssues    map[string]int64
	FlowCounts       map[string]int64
	FailureStages    map[string]int64
	OldestPendingAge time.Duration
}

type OperationalSnapshotReader interface {
	Snapshot(context.Context, time.Time) (OperationalSnapshot, error)
}

type BatchStatus string

const (
	BatchStatusUploaded       BatchStatus = "uploaded"
	BatchStatusProcessing     BatchStatus = "processing"
	BatchStatusReadyForReview BatchStatus = "ready_for_review"
	BatchStatusApplying       BatchStatus = "applying"
	BatchStatusCompleted      BatchStatus = "completed"
	BatchStatusFailed         BatchStatus = "failed"
)

type Batch struct {
	ID                   uuid.UUID
	SourceBatchID        *uuid.UUID
	StorageKey           string
	FileSHA256           string
	Filename             string
	ContentType          string
	Size                 int64
	ParserVersion        string
	NormalizerVersion    string
	MatcherVersion       string
	Scope                string
	SourceTimezone       string
	Status               BatchStatus
	Version              int64
	TotalRecords         int
	ValidRecords         int
	PendingReviewRecords int
	IgnoredRecords       int
	FailedRecords        int
	ErrorCode            *string
	UploadedBy           poi.Actor
	CreatedAt            time.Time
	UpdatedAt            time.Time
	CompletedAt          *time.Time
}

type ProcessRequested struct {
	BatchID    uuid.UUID
	Kind       string
	OccurredAt time.Time
}

type RecordStatus string

const (
	RecordStatusUnmatched      RecordStatus = "unmatched"
	RecordStatusSuggestedMatch RecordStatus = "suggested_match"
	RecordStatusCreateDraft    RecordStatus = "create_draft"
	RecordStatusLinkExisting   RecordStatus = "link_existing"
	RecordStatusIgnored        RecordStatus = "ignored"
	RecordStatusInvalid        RecordStatus = "invalid"
)

type Decision string

const (
	DecisionCreateDraft  Decision = "create_draft"
	DecisionLinkExisting Decision = "link_existing"
	DecisionIgnore       Decision = "ignore"
)

type ReviewedFields struct {
	CityID            uuid.UUID
	Category          poi.Category
	Name              string
	NormalizedName    string
	Address           string
	NormalizedAddress string
	Phone             *string
	PriceCNY          *poi.MoneyCNY
	Location          *poi.GeoPoint
	OpeningPeriods    []poi.OpeningPeriodInput
}
type PrivateEvidence struct {
	ExternalRating, ExternalRanking, ExternalReviewCount string
	CommentReferenceCount                                int
}
type Record struct {
	ID              uuid.UUID
	BatchID         uuid.UUID
	RowNumber       int
	Status          RecordStatus
	Version         int64
	Canonical       ReviewedFields
	PrivateEvidence PrivateEvidence
	QualityCodes    []string
	Matches         []Match
	FinalDecision   Decision
	LinkedPOIID     *uuid.UUID
	DecidedBy       *uuid.UUID
	DecidedAt       *time.Time
}
type RecordQuery struct {
	BatchID uuid.UUID
	Status  *RecordStatus
	Limit   int
	After   *uuid.UUID
}
type RecordPage struct {
	Items []Record
	Limit int
	Next  *uuid.UUID
}
type ResolveRecord struct {
	RecordID        uuid.UUID
	ExpectedVersion int64
	Decision        Decision
	TargetPOIID     *uuid.UUID
	IdempotencyKey  string
}
type FieldChangeDecision string

const FieldChangePending FieldChangeDecision = "pending"

type FieldCode string

const (
	FieldName           FieldCode = "name"
	FieldAddress        FieldCode = "address"
	FieldPhone          FieldCode = "phone"
	FieldPriceCNY       FieldCode = "price_cny"
	FieldOpeningPeriods FieldCode = "opening_periods"
	FieldRating         FieldCode = "rating"
	FieldRanking        FieldCode = "ranking"
	FieldReviews        FieldCode = "reviews"
)

type FieldChange struct {
	ID                uuid.UUID
	RecordID          uuid.UUID
	POIID             uuid.UUID
	FieldCode         FieldCode
	CurrentValue      json.RawMessage
	SuggestedValue    json.RawMessage
	SuggestionVersion int32
	SourcePOIVersion  int64
	Decision          FieldChangeDecision
}
type ResolutionCommit struct {
	Record          Record
	ExpectedVersion int64
	FieldChanges    []FieldChange
	Audit           platformaudit.Entry
}

type ResolutionRequest struct {
	Command   ResolveRecord
	Actor     poi.Actor
	ClaimedAt time.Time
}

type ResolutionClaim struct {
	Record    Record
	ClaimedAt time.Time
}

type ResolutionWork func(context.Context, ResolutionClaim) (ResolutionCommit, error)
