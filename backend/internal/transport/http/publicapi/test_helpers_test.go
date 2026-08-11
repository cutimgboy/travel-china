package publicapi

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

type fakePublicPOIStore struct {
	record     poi.PublicPOI
	page       poi.PublicPOIPage
	getErr     error
	listErr    error
	getCalls   int
	listCalls  int
	lastGetID  uuid.UUID
	lastFilter poi.PublicPOIFilter
}

func (s *fakePublicPOIStore) Get(_ context.Context, id uuid.UUID) (poi.PublicPOI, error) {
	s.getCalls++
	s.lastGetID = id
	if s.getErr != nil {
		return poi.PublicPOI{}, s.getErr
	}
	return s.record, nil
}

func (s *fakePublicPOIStore) List(_ context.Context, filter poi.PublicPOIFilter) (poi.PublicPOIPage, error) {
	s.listCalls++
	s.lastFilter = filter
	if s.listErr != nil {
		return poi.PublicPOIPage{}, s.listErr
	}
	return s.page, nil
}

type recordingLocaleFallbackObserver struct {
	events []LocaleFallbackEvent
}

type fakePublicMediaURLResolver struct{}

func (fakePublicMediaURLResolver) Resolve(storageKey string) (string, error) {
	return "https://media.example.test/" + storageKey, nil
}

func (o *recordingLocaleFallbackObserver) ObserveLocaleFallback(_ context.Context, event LocaleFallbackEvent) {
	o.events = append(o.events, event)
}

func publicTransportRecord(translations ...poi.SnapshotTranslation) poi.PublicPOI {
	poiID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	publicationID := uuid.MustParse("20000000-0000-4000-8000-000000000001")
	cityID := uuid.MustParse("60000000-0000-5000-8000-000000000001")
	cuisineID := uuid.MustParse("2f000000-0000-5000-8000-000000000001")
	facilityID := uuid.MustParse("5f000000-0000-5000-8000-000000000001")
	mediaID := uuid.MustParse("70000000-0000-5000-8000-000000000001")
	price := poi.MoneyCNY(1288)
	createdAt := time.Date(2026, 8, 10, 1, 2, 3, 0, time.UTC)
	updatedAt := time.Date(2026, 8, 10, 4, 5, 6, 0, time.UTC)
	if len(translations) == 0 {
		translations = append(publicLocaleBundle("en", "English name"), publicLocaleBundle("zh", "中文名称")...)
	}
	return poi.PublicPOI{
		POIID:             poiID,
		PublicationID:     publicationID,
		PublicationNumber: 4,
		Snapshot: poi.SnapshotV1{
			SchemaVersion: poi.SnapshotSchemaVersion,
			POIID:         poiID,
			CityID:        cityID,
			Category:      poi.CategoryRestaurant,
			Version:       7,
			SortOrder:     11,
			Location:      poi.GeoPoint{Longitude: 114.0579, Latitude: 22.5431},
			Phone:         stringPointer("+86 755 1234 5678"),
			PriceCNY:      &price,
			Translations:  translations,
			OpeningPeriods: []poi.SnapshotOpening{
				{Weekday: 1, PeriodOrder: 0, OpensAt: "09:00", ClosesAt: "18:00"},
			},
			Media: []poi.SnapshotMedia{{
				MediaAssetID: mediaID, Purpose: "cover", SortOrder: 0,
				Translations: []poi.SnapshotMediaTranslation{
					{Locale: "en", AltText: "English cover"},
					{Locale: "zh", AltText: "中文封面"},
				},
			}, {
				MediaAssetID: uuid.MustParse("70000000-0000-5000-8000-000000000002"), Purpose: "gallery", SortOrder: 1,
				Translations: []poi.SnapshotMediaTranslation{{Locale: "en", AltText: "English gallery"}, {Locale: "zh", AltText: "中文图库"}},
			}},
			FacilityIDs: []uuid.UUID{facilityID},
			Restaurant:  &poi.SnapshotRestaurant{CuisineID: cuisineID},
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		},
		City:              poi.PublicCityReference{ID: cityID, Names: map[poi.Locale]string{"en": "Shenzhen", "zh": "深圳"}},
		CategoryReference: &poi.PublicNamedReference{ID: cuisineID, Code: "cantonese", Names: map[poi.Locale]string{"en": "English cuisine", "zh": "中文菜系"}},
		Facilities:        []poi.PublicNamedReference{{ID: facilityID, Code: "wifi", Names: map[poi.Locale]string{"en": "English facility", "zh": "中文设施"}}},
		MediaAssets: map[uuid.UUID]poi.PublicMediaAsset{
			mediaID: {ID: mediaID, StorageKey: "poi/cover.webp"},
			uuid.MustParse("70000000-0000-5000-8000-000000000002"): {ID: uuid.MustParse("70000000-0000-5000-8000-000000000002"), StorageKey: "poi/gallery.webp"},
		},
	}
}

func publicTransportRecordForCategory(category poi.Category) poi.PublicPOI {
	record := publicTransportRecord()
	record.Snapshot.Category = category
	referenceID := uuid.MustParse("2f000000-0000-5000-8000-000000000002")
	record.CategoryReference = &poi.PublicNamedReference{ID: referenceID, Code: string(category) + "-reference", Names: map[poi.Locale]string{"en": "English " + string(category), "zh": "中文" + string(category)}}
	record.Snapshot.Attraction, record.Snapshot.Restaurant, record.Snapshot.Museum, record.Snapshot.Shopping, record.Snapshot.Experience, record.Snapshot.Embassy = nil, nil, nil, nil, nil, nil
	switch category {
	case poi.CategoryAttraction:
		duration := int32(90)
		record.Snapshot.Attraction = &poi.SnapshotAttraction{TypeID: referenceID, RecommendedDurationMinutes: &duration}
	case poi.CategoryRestaurant:
		halal, vegetarian, priceRange := true, false, int16(3)
		record.Snapshot.Restaurant = &poi.SnapshotRestaurant{CuisineID: referenceID, IsHalal: &halal, IsVegetarian: &vegetarian, PriceRange: &priceRange}
	case poi.CategoryMuseum:
		record.Snapshot.Museum = &poi.SnapshotMuseum{TypeID: referenceID, IsFree: true}
	case poi.CategoryShopping:
		hasDining, hasParking := true, false
		record.Snapshot.Shopping = &poi.SnapshotShopping{ShoppingTypeID: referenceID, RepresentativeBrands: []string{"Alpha", "Beta"}, HasDiningArea: &hasDining, HasParking: &hasParking}
	case poi.CategoryExperience:
		duration := int32(120)
		record.Snapshot.Experience = &poi.SnapshotExperience{CategoryID: referenceID, DurationMinutes: &duration}
	case poi.CategoryEmbassy:
		record.CategoryReference = nil
		record.Snapshot.Embassy = &poi.SnapshotEmbassy{CountryCode: "US", MissionType: "consulate", Phone: "+86 20 1234 5678", EmergencyPhone: "+86 20 8765 4321", Website: "https://embassy.example.test", Email: "consular@example.test", ConsularHours: "09:00-12:00", VisaService: true, VisaAppointmentURL: "https://embassy.example.test/appointments"}
	}
	return record
}

func removePublicLocaleBundle(t *testing.T, record *poi.PublicPOI, locale poi.Locale) {
	t.Helper()
	translations := record.Snapshot.Translations[:0]
	for _, translation := range record.Snapshot.Translations {
		if translation.Locale != locale {
			translations = append(translations, translation)
		}
	}
	record.Snapshot.Translations = translations
}

func publicLocaleBundle(locale poi.Locale, name string) []poi.SnapshotTranslation {
	return []poi.SnapshotTranslation{
		{Locale: locale, FieldCode: "name", Content: name},
		{Locale: locale, FieldCode: "description", Content: name + " description"},
		{Locale: locale, FieldCode: "address", Content: name + " address"},
		{Locale: locale, FieldCode: "seo_title", Content: name + " SEO title"},
		{Locale: locale, FieldCode: "seo_description", Content: name + " SEO description"},
	}
}

func setLocalizedBundleField(t *testing.T, record *poi.PublicPOI, locale poi.Locale, field, content string) {
	t.Helper()
	if field == "cover_alt" {
		for mediaIndex := range record.Snapshot.Media {
			if record.Snapshot.Media[mediaIndex].Purpose != "cover" {
				continue
			}
			for translationIndex := range record.Snapshot.Media[mediaIndex].Translations {
				translation := &record.Snapshot.Media[mediaIndex].Translations[translationIndex]
				if translation.Locale == locale {
					translation.AltText = content
					return
				}
			}
		}
		t.Fatalf("cover alt locale %s not found", locale)
	}
	for index := range record.Snapshot.Translations {
		translation := &record.Snapshot.Translations[index]
		if translation.Locale == locale && translation.FieldCode == field {
			translation.Content = content
			return
		}
	}
	t.Fatalf("translation %s/%s not found", locale, field)
}

func assertPublicDomainError(t *testing.T, err error, code, field string) {
	t.Helper()
	var domainErr *poi.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *poi.DomainError", err)
	}
	if domainErr.Code != code || domainErr.Field != field {
		t.Fatalf("domain error = %#v, want code=%s field=%s", domainErr, code, field)
	}
}

func stringPointer(value string) *string { return &value }
