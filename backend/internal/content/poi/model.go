package poi

import (
	"encoding/json"
	"net/netip"
	"time"

	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

type Category string

type Locale string

var RequiredLocales = [...]Locale{
	"en", "zh", "zh-TW", "ja", "ko", "vi", "th", "ms", "fr", "it", "id", "ru", "pt",
}

const (
	CategoryAttraction Category = "attraction"
	CategoryRestaurant Category = "restaurant"
	CategoryMuseum     Category = "museum"
	CategoryShopping   Category = "shopping"
	CategoryExperience Category = "experience"
	CategoryEmbassy    Category = "embassy"
)

type Status string

const (
	StatusDraft   Status = "draft"
	StatusOnline  Status = "online"
	StatusOffline Status = "offline"
)

type Actor struct {
	ID   uuid.UUID
	Name string
}

type GeoPoint struct {
	Longitude float64
	Latitude  float64
}

// MoneyCNY is an amount in integer fen. It is never a floating-point value.
type MoneyCNY int64

type POI struct {
	ID                         uuid.UUID
	CityID                     uuid.UUID
	Category                   Category
	Status                     Status
	Version                    int64
	Location                   *GeoPoint
	Phone                      *string
	PhoneNormalized            *string
	PriceCNY                   *MoneyCNY
	PriceRange                 *int16
	RatingTenths               int16
	ReviewCount                int64
	CashbackBasisPoints        int32
	SortOrder                  int32
	SubTypeID                  *uuid.UUID
	CuisineID                  *uuid.UUID
	ShoppingID                 *uuid.UUID
	ExperienceID               *uuid.UUID
	IsHalal                    *bool
	IsVegetarian               *bool
	RecommendedDurationMinutes *int32
	RepresentativeBrands       []string
	HasDiningArea              *bool
	HasParking                 *bool
	DurationMinutes            *int32
	CurrentPublicationID       *uuid.UUID
	CreatedByID                *uuid.UUID
	UpdatedByID                *uuid.UUID
	DeletedByID                *uuid.UUID
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	DeletedAt                  *time.Time
	Translations               []Translation
	OpeningPeriods             []OpeningPeriod
	Media                      []MediaLink
	Facilities                 []FacilityLink
	Embassy                    *Embassy
}

type DictionaryKind string

const (
	DictionaryType               DictionaryKind = "type"
	DictionaryCuisine            DictionaryKind = "cuisine"
	DictionaryShoppingType       DictionaryKind = "shopping_type"
	DictionaryExperienceCategory DictionaryKind = "experience_category"
	DictionaryFacility           DictionaryKind = "facility"
)

type ReferenceState struct {
	Exists  bool
	Deleted bool
	Status  string
}

// MediaReferenceState carries the publication governance facts owned by the
// media module. It is separate from city/reference state so rights and
// processing rules cannot accidentally be applied to another object kind.
type MediaReferenceState struct {
	Exists            bool
	Deleted           bool
	RightsStatus      string
	PublicationStatus string
	ProcessingStatus  string
}

type DictionaryRef struct {
	ID               uuid.UUID
	Kind             DictionaryKind
	Category         Category
	Active           bool
	PublicationReady bool
}

// AdminListFilter and the page types deliberately belong to the POI module so
// transport does not acquire SQL or database row knowledge.
type AdminListSort string

const (
	AdminSortOrder     AdminListSort = "sortOrder"
	AdminSortUpdatedAt AdminListSort = "updatedAt"
)

type AdminListFilter struct {
	CityID       *uuid.UUID
	Category     *Category
	Status       *Status
	Keyword      string
	DictionaryID *uuid.UUID
	FacilityID   *uuid.UUID
	Sort         AdminListSort
	Limit        int
	After        *AdminPOICursor
}

type AdminPOICursor struct {
	Sort      AdminListSort
	SortOrder int32
	UpdatedAt time.Time
	ID        uuid.UUID
}

type AdminPOIOverview struct {
	All                int64
	Draft              int64
	Online             int64
	Offline            int64
	TranslationMissing int64
}

type POIPage struct {
	Items    []POI
	Next     *AdminPOICursor
	Total    int64
	Overview AdminPOIOverview
}

// PublicPOI is the immutable publication fact returned by the public-read
// seam. Mutable working data and governance metadata deliberately cannot cross
// this interface.
type PublicCityReference struct {
	ID    uuid.UUID
	Names map[Locale]string
}

type PublicNamedReference struct {
	ID    uuid.UUID
	Code  string
	Names map[Locale]string
}

type PublicMediaAsset struct {
	ID         uuid.UUID
	StorageKey string
	MIMEType   string
	Width      *int32
	Height     *int32
}

type PublicPOI struct {
	POIID             uuid.UUID
	PublicationID     uuid.UUID
	PublicationNumber int64
	Snapshot          SnapshotV1
	City              PublicCityReference
	CategoryReference *PublicNamedReference
	Facilities        []PublicNamedReference
	MediaAssets       map[uuid.UUID]PublicMediaAsset
}

type PublicPOIFilter struct {
	CityID     *uuid.UUID
	Category   *Category
	CuisineID  *uuid.UUID
	FacilityID *uuid.UUID
	GeoRadius  *PublicGeoRadius
	Limit      int
	After      *PublicPOICursor
}

type PublicGeoRadius struct {
	Latitude     float64
	Longitude    float64
	RadiusMeters int
}

type PublicPOICursor struct {
	SortOrder int32
	POIID     uuid.UUID
}

type PublicPOIPage struct {
	Items []PublicPOI
	Next  *PublicPOICursor
}

type DictionaryEntry struct {
	ID                   uuid.UUID
	Kind                 DictionaryKind
	Code, Name           string
	Active               bool
	ApplicableCategories []Category
}
type DictionaryPage struct {
	Items []DictionaryEntry
	Next  *DictionaryCursor
}
type DictionaryCursor struct {
	Kind DictionaryKind
	ID   uuid.UUID
}
type EditorReferenceKind string

const (
	EditorReferenceCity       EditorReferenceKind = "city"
	EditorReferenceMediaAsset EditorReferenceKind = "media_asset"
)

type EditorReference struct {
	ID   uuid.UUID
	Kind EditorReferenceKind
	Name string
}
type EditorReferencePage struct {
	Items []EditorReference
	Next  *EditorReferenceCursor
}
type EditorReferenceCursor struct {
	Kind EditorReferenceKind
	ID   uuid.UUID
}
type StatusLogPage struct {
	Items []StatusLog
	Next  *StatusLogCursor
}
type StatusLogCursor struct {
	OccurredAt time.Time
	ID         uuid.UUID
}

type StatusAction string

const (
	StatusActionCreated   StatusAction = "created"
	StatusActionUpdated   StatusAction = "updated"
	StatusActionDeleted   StatusAction = "deleted"
	StatusActionPublished StatusAction = "published"
	StatusActionOfflined  StatusAction = "offlined"
)

type StatusLog struct {
	ID            uuid.UUID
	POIID         uuid.UUID
	ActorID       *uuid.UUID
	ActorName     string
	Action        StatusAction
	BeforeVersion int64
	AfterVersion  int64
	BeforeState   json.RawMessage
	AfterState    json.RawMessage
	Note          string
	RequestID     string
	ClientIP      netip.Addr
	OccurredAt    time.Time
}

type AuditEntry = platformaudit.Entry

type OutboxEvent struct {
	ID                uuid.UUID
	Kind              string
	AggregateID       uuid.UUID
	Version           int64
	PublicationID     *uuid.UUID
	PublicationNumber *int64
	PublicationStatus *PublicationStatus
	SchemaVersion     *int
	SourcePOIVersion  *int64
	OccurredAt        time.Time
}

type Translation struct {
	ID                uuid.UUID
	POIID             uuid.UUID
	Locale            string
	FieldCode         string
	Content           string
	SourceKind        string
	TranslationStatus string
	IsManuallyEdited  bool
	Version           int64
	CreatedByID       *uuid.UUID
	UpdatedByID       *uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type OpeningPeriod struct {
	ID              uuid.UUID
	POIID           uuid.UUID
	Weekday         int16
	PeriodOrder     int16
	OpensAt         time.Time
	ClosesAt        time.Time
	CrossesMidnight bool
	ValidFrom       *time.Time
	ValidUntil      *time.Time
	CreatedByID     *uuid.UUID
	UpdatedByID     *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type MediaLink struct {
	ID           uuid.UUID
	POIID        uuid.UUID
	MediaAssetID uuid.UUID
	Purpose      string
	SortOrder    int32
	CropFocusX   *float64
	CropFocusY   *float64
	CreatedByID  *uuid.UUID
	CreatedAt    time.Time
	Translations []MediaTranslation
}

type MediaTranslation struct {
	ID          uuid.UUID
	POIMediaID  uuid.UUID
	Locale      string
	Title       string
	AltText     string
	Version     int64
	CreatedByID *uuid.UUID
	UpdatedByID *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type FacilityLink struct {
	ID          uuid.UUID
	POIID       uuid.UUID
	FacilityID  uuid.UUID
	SortOrder   int32
	CreatedByID *uuid.UUID
	CreatedAt   time.Time
}

type Embassy struct {
	ID                 uuid.UUID
	POIID              uuid.UUID
	CountryCode        string
	MissionType        string
	Phone              string
	EmergencyPhone     string
	Website            string
	Email              string
	ConsularHours      string
	VisaService        bool
	VisaAppointmentURL string
	CreatedByID        *uuid.UUID
	UpdatedByID        *uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
