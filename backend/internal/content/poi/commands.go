package poi

import (
	"time"

	"github.com/google/uuid"
)

type CreateDraft struct {
	CityID                     uuid.UUID
	Category                   Category
	Location                   *GeoPoint
	Phone                      *string
	PriceCNY                   *MoneyCNY
	PriceRange                 *int16
	SubTypeID                  *uuid.UUID
	CuisineID                  *uuid.UUID
	ShoppingID                 *uuid.UUID
	ExperienceID               *uuid.UUID
	IsHalal                    *bool
	IsVegetarian               *bool
	SortOrder                  int32
	RecommendedDurationMinutes *int32
	RepresentativeBrands       []string
	HasDiningArea              *bool
	HasParking                 *bool
	DurationMinutes            *int32
	Translations               []TranslationInput
	OpeningPeriods             []OpeningPeriodInput
	Media                      []MediaInput
	FacilityIDs                []uuid.UUID
	Embassy                    *EmbassyInput

	// Derived fields are accepted only so every attempted direct write can be
	// rejected explicitly at the domain boundary.
	RatingTenths        *int16
	ReviewCount         *int64
	CashbackBasisPoints *int32
}

type UpdateDraft CreateDraft

type TranslationInput struct {
	Locale            string
	FieldCode         string
	Content           string
	SourceKind        string
	TranslationStatus string
	IsManuallyEdited  bool
}

type MediaInput struct {
	MediaAssetID uuid.UUID
	Purpose      string
	SortOrder    int32
	CropFocusX   *float64
	CropFocusY   *float64
	Translations []MediaTranslationInput
}

type MediaTranslationInput struct {
	Locale  string
	Title   string
	AltText string
}

type OpeningPeriodInput struct {
	Weekday         int16
	OpensAt         time.Time
	ClosesAt        time.Time
	CrossesMidnight bool
	ValidFrom       *time.Time
	ValidUntil      *time.Time
}

type EmbassyInput struct {
	CountryCode        string
	MissionType        string
	Phone              string
	EmergencyPhone     string
	Website            string
	Email              string
	ConsularHours      string
	VisaService        bool
	VisaAppointmentURL string
}
