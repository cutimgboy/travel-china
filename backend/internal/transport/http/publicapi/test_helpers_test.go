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
			}},
			FacilityIDs: []uuid.UUID{facilityID},
			Restaurant:  &poi.SnapshotRestaurant{CuisineID: cuisineID},
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		},
	}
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
