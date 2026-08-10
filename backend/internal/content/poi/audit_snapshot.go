package poi

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/google/uuid"
)

// Private, versioned persistence DTO: intentionally independent of OpenAPI.
type auditSnapshot struct {
	SnapshotVersion            int                `json:"snapshotVersion"`
	ID                         uuid.UUID          `json:"id"`
	CityID                     uuid.UUID          `json:"cityId"`
	Category                   Category           `json:"category"`
	Status                     Status             `json:"status"`
	Version                    int64              `json:"version"`
	Location                   *GeoPoint          `json:"location"`
	PriceCNY                   *MoneyCNY          `json:"priceCny"`
	PriceRange                 *int16             `json:"priceRange"`
	RatingTenths               int16              `json:"ratingTenths"`
	ReviewCount                int64              `json:"reviewCount"`
	CashbackBasisPoints        int32              `json:"cashbackBasisPoints"`
	SortOrder                  int32              `json:"sortOrder"`
	SubTypeID                  *uuid.UUID         `json:"subTypeId"`
	CuisineID                  *uuid.UUID         `json:"cuisineId"`
	ShoppingID                 *uuid.UUID         `json:"shoppingId"`
	ExperienceID               *uuid.UUID         `json:"experienceId"`
	IsHalal                    *bool              `json:"isHalal"`
	IsVegetarian               *bool              `json:"isVegetarian"`
	RecommendedDurationMinutes *int32             `json:"recommendedDurationMinutes"`
	RepresentativeBrands       []string           `json:"representativeBrands"`
	HasDiningArea              *bool              `json:"hasDiningArea"`
	HasParking                 *bool              `json:"hasParking"`
	DurationMinutes            *int32             `json:"durationMinutes"`
	CurrentPublicationID       *uuid.UUID         `json:"currentPublicationId"`
	CreatedByID                *uuid.UUID         `json:"createdById"`
	UpdatedByID                *uuid.UUID         `json:"updatedById"`
	DeletedByID                *uuid.UUID         `json:"deletedById"`
	CreatedAt                  time.Time          `json:"createdAt"`
	UpdatedAt                  time.Time          `json:"updatedAt"`
	DeletedAt                  *time.Time         `json:"deletedAt"`
	Translations               []auditTranslation `json:"translations"`
	OpeningPeriods             []auditOpening     `json:"openingPeriods"`
	Media                      []auditMedia       `json:"media"`
	Facilities                 []auditFacility    `json:"facilities"`
	Embassy                    *auditEmbassy      `json:"embassy"`
}
type auditTranslation struct {
	ID                uuid.UUID  `json:"id"`
	POIID             uuid.UUID  `json:"poiId"`
	Locale            string     `json:"locale"`
	FieldCode         string     `json:"fieldCode"`
	Content           string     `json:"content"`
	SourceKind        string     `json:"sourceKind"`
	TranslationStatus string     `json:"translationStatus"`
	IsManuallyEdited  bool       `json:"isManuallyEdited"`
	Version           int64      `json:"version"`
	CreatedByID       *uuid.UUID `json:"createdById"`
	UpdatedByID       *uuid.UUID `json:"updatedById"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}
type auditOpening struct {
	ID              uuid.UUID  `json:"id"`
	POIID           uuid.UUID  `json:"poiId"`
	Weekday         int16      `json:"weekday"`
	PeriodOrder     int16      `json:"periodOrder"`
	OpensAt         string     `json:"opensAt"`
	ClosesAt        string     `json:"closesAt"`
	CrossesMidnight bool       `json:"crossesMidnight"`
	ValidFrom       *string    `json:"validFrom"`
	ValidUntil      *string    `json:"validUntil"`
	CreatedByID     *uuid.UUID `json:"createdById"`
	UpdatedByID     *uuid.UUID `json:"updatedById"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
type auditMedia struct {
	ID           uuid.UUID               `json:"id"`
	POIID        uuid.UUID               `json:"poiId"`
	MediaAssetID uuid.UUID               `json:"mediaAssetId"`
	Purpose      string                  `json:"purpose"`
	SortOrder    int32                   `json:"sortOrder"`
	CropFocusX   *float64                `json:"cropFocusX"`
	CropFocusY   *float64                `json:"cropFocusY"`
	CreatedByID  *uuid.UUID              `json:"createdById"`
	CreatedAt    time.Time               `json:"createdAt"`
	Translations []auditMediaTranslation `json:"translations"`
}
type auditMediaTranslation struct {
	ID          uuid.UUID  `json:"id"`
	POIMediaID  uuid.UUID  `json:"poiMediaId"`
	Locale      string     `json:"locale"`
	Title       string     `json:"title"`
	AltText     string     `json:"altText"`
	Version     int64      `json:"version"`
	CreatedByID *uuid.UUID `json:"createdById"`
	UpdatedByID *uuid.UUID `json:"updatedById"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}
type auditFacility struct {
	ID          uuid.UUID  `json:"id"`
	POIID       uuid.UUID  `json:"poiId"`
	FacilityID  uuid.UUID  `json:"facilityId"`
	SortOrder   int32      `json:"sortOrder"`
	CreatedByID *uuid.UUID `json:"createdById"`
	CreatedAt   time.Time  `json:"createdAt"`
}
type auditEmbassy struct {
	ID                 uuid.UUID  `json:"id"`
	POIID              uuid.UUID  `json:"poiId"`
	CountryCode        string     `json:"countryCode"`
	MissionType        string     `json:"missionType"`
	Phone              string     `json:"phone"`
	EmergencyPhone     string     `json:"emergencyPhone"`
	Website            string     `json:"website"`
	Email              string     `json:"email"`
	ConsularHours      string     `json:"consularHours"`
	VisaService        bool       `json:"visaService"`
	VisaAppointmentURL string     `json:"visaAppointmentUrl"`
	CreatedByID        *uuid.UUID `json:"createdById"`
	UpdatedByID        *uuid.UUID `json:"updatedById"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

func auditState(value *POI) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	s := auditSnapshot{SnapshotVersion: 1, ID: value.ID, CityID: value.CityID, Category: value.Category, Status: value.Status, Version: value.Version, Location: value.Location, PriceCNY: value.PriceCNY, PriceRange: value.PriceRange, RatingTenths: value.RatingTenths, ReviewCount: value.ReviewCount, CashbackBasisPoints: value.CashbackBasisPoints, SortOrder: value.SortOrder, SubTypeID: value.SubTypeID, CuisineID: value.CuisineID, ShoppingID: value.ShoppingID, ExperienceID: value.ExperienceID, IsHalal: value.IsHalal, IsVegetarian: value.IsVegetarian, RecommendedDurationMinutes: value.RecommendedDurationMinutes, RepresentativeBrands: append([]string(nil), value.RepresentativeBrands...), HasDiningArea: value.HasDiningArea, HasParking: value.HasParking, DurationMinutes: value.DurationMinutes, CurrentPublicationID: value.CurrentPublicationID, CreatedByID: value.CreatedByID, UpdatedByID: value.UpdatedByID, DeletedByID: value.DeletedByID, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, DeletedAt: value.DeletedAt}
	for _, x := range value.Translations {
		s.Translations = append(s.Translations, auditTranslation{x.ID, x.POIID, x.Locale, x.FieldCode, x.Content, x.SourceKind, x.TranslationStatus, x.IsManuallyEdited, x.Version, x.CreatedByID, x.UpdatedByID, x.CreatedAt, x.UpdatedAt})
	}
	for _, x := range value.OpeningPeriods {
		s.OpeningPeriods = append(s.OpeningPeriods, auditOpening{x.ID, x.POIID, x.Weekday, x.PeriodOrder, x.OpensAt.Format("15:04:05"), x.ClosesAt.Format("15:04:05"), x.CrossesMidnight, datePointerText(x.ValidFrom), datePointerText(x.ValidUntil), x.CreatedByID, x.UpdatedByID, x.CreatedAt, x.UpdatedAt})
	}
	for _, x := range value.Media {
		m := auditMedia{x.ID, x.POIID, x.MediaAssetID, x.Purpose, x.SortOrder, x.CropFocusX, x.CropFocusY, x.CreatedByID, x.CreatedAt, nil}
		for _, y := range x.Translations {
			m.Translations = append(m.Translations, auditMediaTranslation{y.ID, y.POIMediaID, y.Locale, y.Title, y.AltText, y.Version, y.CreatedByID, y.UpdatedByID, y.CreatedAt, y.UpdatedAt})
		}
		s.Media = append(s.Media, m)
	}
	for _, x := range value.Facilities {
		s.Facilities = append(s.Facilities, auditFacility{x.ID, x.POIID, x.FacilityID, x.SortOrder, x.CreatedByID, x.CreatedAt})
	}
	if x := value.Embassy; x != nil {
		s.Embassy = &auditEmbassy{x.ID, x.POIID, x.CountryCode, x.MissionType, x.Phone, x.EmergencyPhone, x.Website, x.Email, x.ConsularHours, x.VisaService, x.VisaAppointmentURL, x.CreatedByID, x.UpdatedByID, x.CreatedAt, x.UpdatedAt}
	}
	sort.Slice(s.Translations, func(i, j int) bool {
		a, b := s.Translations[i], s.Translations[j]
		if a.Locale != b.Locale {
			return a.Locale < b.Locale
		}
		if a.FieldCode != b.FieldCode {
			return a.FieldCode < b.FieldCode
		}
		return a.ID.String() < b.ID.String()
	})
	sort.Slice(s.OpeningPeriods, func(i, j int) bool {
		a, b := s.OpeningPeriods[i], s.OpeningPeriods[j]
		if a.Weekday != b.Weekday {
			return a.Weekday < b.Weekday
		}
		if a.PeriodOrder != b.PeriodOrder {
			return a.PeriodOrder < b.PeriodOrder
		}
		if stringPointerText(a.ValidFrom) != stringPointerText(b.ValidFrom) {
			return stringPointerText(a.ValidFrom) < stringPointerText(b.ValidFrom)
		}
		return a.ID.String() < b.ID.String()
	})
	for i := range s.Media {
		sort.Slice(s.Media[i].Translations, func(a, b int) bool {
			x, y := s.Media[i].Translations[a], s.Media[i].Translations[b]
			if x.Locale != y.Locale {
				return x.Locale < y.Locale
			}
			return x.ID.String() < y.ID.String()
		})
	}
	sort.Slice(s.Media, func(i, j int) bool {
		a, b := s.Media[i], s.Media[j]
		if a.Purpose != b.Purpose {
			return a.Purpose < b.Purpose
		}
		if a.SortOrder != b.SortOrder {
			return a.SortOrder < b.SortOrder
		}
		return a.ID.String() < b.ID.String()
	})
	sort.Slice(s.Facilities, func(i, j int) bool {
		a, b := s.Facilities[i], s.Facilities[j]
		if a.SortOrder != b.SortOrder {
			return a.SortOrder < b.SortOrder
		}
		return a.FacilityID.String() < b.FacilityID.String()
	})
	return json.Marshal(s)
}
func dateText(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}

func datePointerText(value *time.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Format("2006-01-02")
	return &text
}
func stringPointerText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
