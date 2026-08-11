package importing

import (
	"context"
	"io"
	"time"
)

const (
	SchemaVersionV1     = "v1"
	NormalizerVersionV1 = "v1"

	ProposedPoiCategory        = "restaurant"
	ProposedExploreCategory    = "food"
	ProposedExploreSubcategory = "seafood"
)

type ParserOptions struct {
	SchemaVersion    string
	Timezone         *time.Location
	MaxFileBytes     int64
	MaxRows          int
	MaxUnzippedBytes int64
}

type WorkbookParser interface {
	Parse(ctx context.Context, r io.ReaderAt, size int64, opts ParserOptions) (ParsedWorkbook, error)
}

type ParsedWorkbook struct {
	ParserVersion         string
	NormalizerVersion     string
	Records               []ParsedRecord
	CommentReferenceCount int
	ShopsWithComments     int
}

type ParsedRecord struct {
	RowNumber             int
	Raw                   RawEvidence
	Candidate             Candidate
	QualityCodes          []QualityCode
	CommentReferenceCount int
}

func (r ParsedRecord) HasQualityCode(code QualityCode) bool {
	for _, candidate := range r.QualityCodes {
		if candidate == code {
			return true
		}
	}
	return false
}

// RawEvidence intentionally has no comment username or body fields. Comments remain count-only.
type RawEvidence struct {
	SourceRecordID string
	City           string
	MainCategory   string
	Subcategory    string
	Name           string
	Rating         string
	Rank           string
	Tags           string
	OpeningHours   string
	Price          string
	Phone          string
	Address        string
	Summary        string
	Longitude      string
	Latitude       string
	MediaURL       string
	ReviewCount    string
	CollectedAt    string
}

type Candidate struct {
	Name               string
	NormalizedName     string
	Address            string
	NormalizedAddress  string
	Phone              *string
	AveragePriceCNY    *string
	Location           *GeoPoint
	MediaURL           *string
	CollectedAt        *time.Time
	OpeningPeriods     []OpeningPeriod
	PoiCategory        string
	ExploreCategory    string
	ExploreSubcategory string
}

type GeoPoint struct {
	Longitude float64
	Latitude  float64
}

// OpeningPeriod is a candidate, not a formal POI opening row. WeekdayScope remains explicit
// until a later review/apply step expands it into formal weekday records.
type OpeningPeriod struct {
	WeekdayScope  string
	Start         string
	End           string
	ClosesNextDay bool
	Order         int
}

type QualityCode string

const (
	QualityMissingCoordinates  QualityCode = "missing_coordinates"
	QualityMissingMedia        QualityCode = "missing_media"
	QualityInvalidPhone        QualityCode = "invalid_phone"
	QualityInvalidPrice        QualityCode = "invalid_price"
	QualityInvalidCollectedAt  QualityCode = "invalid_collected_at"
	QualityInvalidOpeningHours QualityCode = "invalid_opening_hours"
	QualityBuildingOnlyAddress QualityCode = "building_only_address"
)
