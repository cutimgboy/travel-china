package poi

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

const SnapshotSchemaVersion = 1

// SnapshotV1 is the immutable, versioned public POI fact. It deliberately
// excludes draft governance, normalized phone and import/audit data.
type SnapshotV1 struct {
	SchemaVersion  int                   `json:"schemaVersion"`
	POIID          uuid.UUID             `json:"poiId"`
	CityID         uuid.UUID             `json:"cityId"`
	Category       Category              `json:"category"`
	Version        int64                 `json:"version"`
	SortOrder      int32                 `json:"sortOrder"`
	Location       GeoPoint              `json:"location"`
	Phone          *string               `json:"phone,omitempty"`
	PriceCNY       *MoneyCNY             `json:"priceCny,omitempty"`
	RatingTenths   int16                 `json:"ratingTenths"`
	ReviewCount    int64                 `json:"reviewCount"`
	Translations   []SnapshotTranslation `json:"translations"`
	OpeningPeriods []SnapshotOpening     `json:"openingPeriods"`
	Media          []SnapshotMedia       `json:"media"`
	FacilityIDs    []uuid.UUID           `json:"facilityIds"`
	Attraction     *SnapshotAttraction   `json:"attraction,omitempty"`
	Restaurant     *SnapshotRestaurant   `json:"restaurant,omitempty"`
	Museum         *SnapshotMuseum       `json:"museum,omitempty"`
	Shopping       *SnapshotShopping     `json:"shopping,omitempty"`
	Experience     *SnapshotExperience   `json:"experience,omitempty"`
	Embassy        *SnapshotEmbassy      `json:"embassy,omitempty"`
	CreatedAt      time.Time             `json:"createdAt"`
	UpdatedAt      time.Time             `json:"updatedAt"`
}

type SnapshotTranslation struct {
	Locale    Locale `json:"locale"`
	FieldCode string `json:"fieldCode"`
	Content   string `json:"content"`
}

type SnapshotOpening struct {
	Weekday         int16   `json:"weekday"`
	PeriodOrder     int16   `json:"periodOrder"`
	OpensAt         string  `json:"opensAt"`
	ClosesAt        string  `json:"closesAt"`
	CrossesMidnight bool    `json:"crossesMidnight"`
	ValidFrom       *string `json:"validFrom,omitempty"`
	ValidUntil      *string `json:"validUntil,omitempty"`
}

type SnapshotMedia struct {
	MediaAssetID uuid.UUID                  `json:"mediaAssetId"`
	Purpose      string                     `json:"purpose"`
	SortOrder    int32                      `json:"sortOrder"`
	CropFocusX   *float64                   `json:"cropFocusX,omitempty"`
	CropFocusY   *float64                   `json:"cropFocusY,omitempty"`
	Translations []SnapshotMediaTranslation `json:"translations"`
}

type SnapshotMediaTranslation struct {
	Locale  Locale `json:"locale"`
	Title   string `json:"title,omitempty"`
	AltText string `json:"altText"`
}

type SnapshotAttraction struct {
	TypeID                     uuid.UUID `json:"typeId"`
	RecommendedDurationMinutes *int32    `json:"recommendedDurationMinutes,omitempty"`
}

type SnapshotRestaurant struct {
	CuisineID    uuid.UUID `json:"cuisineId"`
	IsHalal      *bool     `json:"isHalal,omitempty"`
	IsVegetarian *bool     `json:"isVegetarian,omitempty"`
	PriceRange   *int16    `json:"priceRange,omitempty"`
}

type SnapshotMuseum struct {
	TypeID uuid.UUID `json:"typeId"`
	IsFree bool      `json:"isFree"`
}

type SnapshotShopping struct {
	ShoppingTypeID       uuid.UUID `json:"shoppingTypeId"`
	RepresentativeBrands []string  `json:"representativeBrands"`
	HasDiningArea        *bool     `json:"hasDiningArea,omitempty"`
	HasParking           *bool     `json:"hasParking,omitempty"`
}

type SnapshotExperience struct {
	CategoryID      uuid.UUID `json:"categoryId"`
	DurationMinutes *int32    `json:"durationMinutes,omitempty"`
}

type SnapshotEmbassy struct {
	CountryCode        string `json:"countryCode"`
	MissionType        string `json:"missionType"`
	Phone              string `json:"phone,omitempty"`
	EmergencyPhone     string `json:"emergencyPhone,omitempty"`
	Website            string `json:"website,omitempty"`
	Email              string `json:"email,omitempty"`
	ConsularHours      string `json:"consularHours,omitempty"`
	VisaService        bool   `json:"visaService"`
	VisaAppointmentURL string `json:"visaAppointmentUrl,omitempty"`
}

// SnapshotV1Metadata is the typed, immutable publication metadata stored
// outside the JSON snapshot. Public reads validate both representations before
// allowing a historic snapshot to cross the domain boundary.
type SnapshotV1Metadata struct {
	POIID            uuid.UUID
	SourcePOIVersion int64
	CityID           uuid.UUID
	Category         Category
	Location         *GeoPoint
	SortOrder        int32
}

func ValidateSnapshotV1(snapshot SnapshotV1, metadata SnapshotV1Metadata) error {
	if snapshot.SchemaVersion != SnapshotSchemaVersion {
		return fmt.Errorf("snapshot schema version mismatch")
	}
	if metadata.POIID == uuid.Nil || snapshot.POIID != metadata.POIID {
		return fmt.Errorf("snapshot POI identity mismatch")
	}
	if metadata.CityID == uuid.Nil || snapshot.CityID != metadata.CityID {
		return fmt.Errorf("snapshot city identity mismatch")
	}
	if !metadata.Category.valid() || snapshot.Category != metadata.Category {
		return fmt.Errorf("snapshot category mismatch")
	}
	if metadata.SourcePOIVersion < 1 || snapshot.Version != metadata.SourcePOIVersion {
		return fmt.Errorf("snapshot source version mismatch")
	}
	if metadata.Location == nil || !validSnapshotCoordinate(metadata.Location.Longitude, metadata.Location.Latitude) ||
		!validSnapshotCoordinate(snapshot.Location.Longitude, snapshot.Location.Latitude) ||
		snapshot.Location != *metadata.Location {
		return fmt.Errorf("snapshot location mismatch")
	}
	if metadata.SortOrder < 0 || snapshot.SortOrder != metadata.SortOrder {
		return fmt.Errorf("snapshot sort order mismatch")
	}

	projectionCount := 0
	for _, present := range []bool{
		snapshot.Attraction != nil, snapshot.Restaurant != nil, snapshot.Museum != nil,
		snapshot.Shopping != nil, snapshot.Experience != nil, snapshot.Embassy != nil,
	} {
		if present {
			projectionCount++
		}
	}
	if projectionCount != 1 {
		return fmt.Errorf("snapshot must contain exactly one category projection")
	}

	switch snapshot.Category {
	case CategoryAttraction:
		if snapshot.Attraction == nil || snapshot.Attraction.TypeID == uuid.Nil ||
			(snapshot.Attraction.RecommendedDurationMinutes != nil && *snapshot.Attraction.RecommendedDurationMinutes <= 0) {
			return fmt.Errorf("invalid attraction snapshot projection")
		}
	case CategoryRestaurant:
		if snapshot.Restaurant == nil || snapshot.Restaurant.CuisineID == uuid.Nil ||
			(snapshot.Restaurant.PriceRange != nil && (*snapshot.Restaurant.PriceRange < 1 || *snapshot.Restaurant.PriceRange > 5)) {
			return fmt.Errorf("invalid restaurant snapshot projection")
		}
	case CategoryMuseum:
		if snapshot.Museum == nil || snapshot.Museum.TypeID == uuid.Nil {
			return fmt.Errorf("invalid museum snapshot projection")
		}
	case CategoryShopping:
		if snapshot.Shopping == nil || snapshot.Shopping.ShoppingTypeID == uuid.Nil {
			return fmt.Errorf("invalid shopping snapshot projection")
		}
		seenBrands := make(map[string]struct{}, len(snapshot.Shopping.RepresentativeBrands))
		for _, brand := range snapshot.Shopping.RepresentativeBrands {
			if strings.TrimSpace(brand) == "" || len([]rune(brand)) > 300 {
				return fmt.Errorf("invalid shopping snapshot representative brand")
			}
			if _, exists := seenBrands[brand]; exists {
				return fmt.Errorf("duplicate shopping snapshot representative brand")
			}
			seenBrands[brand] = struct{}{}
		}
	case CategoryExperience:
		if snapshot.Experience == nil || snapshot.Experience.CategoryID == uuid.Nil ||
			(snapshot.Experience.DurationMinutes != nil && *snapshot.Experience.DurationMinutes <= 0) {
			return fmt.Errorf("invalid experience snapshot projection")
		}
	case CategoryEmbassy:
		if snapshot.Embassy == nil {
			return fmt.Errorf("missing embassy snapshot projection")
		}
		issues, validContact := validateEmbassyDetails(embassyDetails{
			CountryCode: snapshot.Embassy.CountryCode, MissionType: snapshot.Embassy.MissionType,
			Phone: snapshot.Embassy.Phone, EmergencyPhone: snapshot.Embassy.EmergencyPhone,
			Website: snapshot.Embassy.Website, Email: snapshot.Embassy.Email,
			VisaAppointmentURL: snapshot.Embassy.VisaAppointmentURL,
		})
		if len(issues) != 0 || !validContact || len([]rune(snapshot.Embassy.ConsularHours)) > 2000 {
			return fmt.Errorf("invalid embassy snapshot projection")
		}
	default:
		return fmt.Errorf("unsupported snapshot category")
	}
	return nil
}

func validSnapshotCoordinate(longitude, latitude float64) bool {
	return !math.IsNaN(longitude) && !math.IsInf(longitude, 0) && longitude >= -180 && longitude <= 180 &&
		!math.IsNaN(latitude) && !math.IsInf(latitude, 0) && latitude >= -90 && latitude <= 90
}

func NewSnapshotV1(value POI) (SnapshotV1, error) {
	if value.Location == nil {
		return SnapshotV1{}, fmt.Errorf("snapshot requires location")
	}
	snapshot := SnapshotV1{
		SchemaVersion: SnapshotSchemaVersion, POIID: value.ID, CityID: value.CityID,
		Category: value.Category, Version: value.Version, SortOrder: value.SortOrder,
		Location: *clonePoint(value.Location), Phone: cloneString(value.Phone), PriceCNY: cloneMoney(value.PriceCNY),
		RatingTenths: value.RatingTenths, ReviewCount: value.ReviewCount,
		CreatedAt: value.CreatedAt.UTC(), UpdatedAt: value.UpdatedAt.UTC(),
	}
	for _, translation := range value.ApplicableTranslations() {
		if translation.TranslationStatus != "approved" {
			continue
		}
		snapshot.Translations = append(snapshot.Translations, SnapshotTranslation{Locale: Locale(translation.Locale), FieldCode: translation.FieldCode, Content: translation.Content})
	}
	for _, period := range value.OpeningPeriods {
		snapshot.OpeningPeriods = append(snapshot.OpeningPeriods, SnapshotOpening{
			Weekday: period.Weekday, PeriodOrder: period.PeriodOrder,
			OpensAt: period.OpensAt.Format("15:04"), ClosesAt: period.ClosesAt.Format("15:04"),
			CrossesMidnight: period.CrossesMidnight, ValidFrom: datePointerText(period.ValidFrom), ValidUntil: datePointerText(period.ValidUntil),
		})
	}
	for _, link := range value.Media {
		media := SnapshotMedia{MediaAssetID: link.MediaAssetID, Purpose: link.Purpose, SortOrder: link.SortOrder, CropFocusX: cloneFloat64(link.CropFocusX), CropFocusY: cloneFloat64(link.CropFocusY)}
		for _, translation := range link.Translations {
			media.Translations = append(media.Translations, SnapshotMediaTranslation{Locale: Locale(translation.Locale), Title: translation.Title, AltText: translation.AltText})
		}
		sort.Slice(media.Translations, func(i, j int) bool {
			return localeIndex(media.Translations[i].Locale) < localeIndex(media.Translations[j].Locale)
		})
		snapshot.Media = append(snapshot.Media, media)
	}
	sort.Slice(snapshot.Translations, func(i, j int) bool {
		if snapshot.Translations[i].Locale != snapshot.Translations[j].Locale {
			return localeIndex(snapshot.Translations[i].Locale) < localeIndex(snapshot.Translations[j].Locale)
		}
		return translationFieldIndex(snapshot.Translations[i].FieldCode) < translationFieldIndex(snapshot.Translations[j].FieldCode)
	})
	sort.Slice(snapshot.Media, func(i, j int) bool {
		if snapshot.Media[i].Purpose != snapshot.Media[j].Purpose {
			return snapshot.Media[i].Purpose < snapshot.Media[j].Purpose
		}
		if snapshot.Media[i].SortOrder != snapshot.Media[j].SortOrder {
			return snapshot.Media[i].SortOrder < snapshot.Media[j].SortOrder
		}
		return snapshot.Media[i].MediaAssetID.String() < snapshot.Media[j].MediaAssetID.String()
	})
	facilities := append([]FacilityLink(nil), value.Facilities...)
	sort.Slice(facilities, func(i, j int) bool {
		if facilities[i].SortOrder != facilities[j].SortOrder {
			return facilities[i].SortOrder < facilities[j].SortOrder
		}
		return facilities[i].FacilityID.String() < facilities[j].FacilityID.String()
	})
	for _, facility := range facilities {
		snapshot.FacilityIDs = append(snapshot.FacilityIDs, facility.FacilityID)
	}

	switch value.Category {
	case CategoryAttraction:
		snapshot.Attraction = &SnapshotAttraction{TypeID: dereferenceUUID(value.SubTypeID), RecommendedDurationMinutes: cloneInt32(value.RecommendedDurationMinutes)}
	case CategoryRestaurant:
		snapshot.Restaurant = &SnapshotRestaurant{CuisineID: dereferenceUUID(value.CuisineID), IsHalal: cloneBool(value.IsHalal), IsVegetarian: cloneBool(value.IsVegetarian), PriceRange: cloneInt16(value.PriceRange)}
	case CategoryMuseum:
		snapshot.Museum = &SnapshotMuseum{TypeID: dereferenceUUID(value.SubTypeID), IsFree: value.PriceCNY == nil || *value.PriceCNY == 0}
	case CategoryShopping:
		snapshot.Shopping = &SnapshotShopping{ShoppingTypeID: dereferenceUUID(value.ShoppingID), RepresentativeBrands: append([]string(nil), value.RepresentativeBrands...), HasDiningArea: cloneBool(value.HasDiningArea), HasParking: cloneBool(value.HasParking)}
	case CategoryExperience:
		snapshot.Experience = &SnapshotExperience{CategoryID: dereferenceUUID(value.ExperienceID), DurationMinutes: cloneInt32(value.DurationMinutes)}
	case CategoryEmbassy:
		if value.Embassy != nil {
			snapshot.Embassy = &SnapshotEmbassy{CountryCode: value.Embassy.CountryCode, MissionType: value.Embassy.MissionType, Phone: value.Embassy.Phone, EmergencyPhone: value.Embassy.EmergencyPhone, Website: value.Embassy.Website, Email: value.Embassy.Email, ConsularHours: value.Embassy.ConsularHours, VisaService: value.Embassy.VisaService, VisaAppointmentURL: value.Embassy.VisaAppointmentURL}
		}
	default:
		return SnapshotV1{}, fmt.Errorf("unsupported category %q", value.Category)
	}
	return snapshot, nil
}

func localeIndex(locale Locale) int {
	for index, required := range RequiredLocales {
		if locale == required {
			return index
		}
	}
	return len(RequiredLocales)
}

func translationFieldIndex(field string) int {
	for index, required := range requiredPublicationTranslationFields {
		if field == required.code {
			return index
		}
	}
	return len(requiredPublicationTranslationFields)
}

func dereferenceUUID(value *uuid.UUID) uuid.UUID {
	if value == nil {
		return uuid.Nil
	}
	return *value
}
