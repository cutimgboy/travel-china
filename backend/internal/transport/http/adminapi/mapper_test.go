package adminapi

import (
	"errors"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestOpeningFromAPIAcceptsOmittedValidityDates(t *testing.T) {
	values := []generated.PoiOpeningPeriod{{Weekday: 1, OpensAt: "09:00", ClosesAt: "17:00"}}

	periods, err := openingFromAPI(&values)

	if err != nil {
		t.Fatalf("openingFromAPI: %v", err)
	}
	if len(periods) != 1 || periods[0].ValidFrom != nil || periods[0].ValidUntil != nil {
		t.Fatalf("periods = %#v", periods)
	}
}

func TestTranslationsFromAPIRecordsAuthenticatedManualInputAsApproved(t *testing.T) {
	description := "publishable description"
	values, err := translationsFromAPI([]generated.PoiTranslation{{Locale: generated.En, Name: "publishable name", Description: &description}})
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 {
		t.Fatalf("translations = %#v", values)
	}
	for _, value := range values {
		if value.SourceKind != "manual" || value.TranslationStatus != "approved" || !value.IsManuallyEdited {
			t.Fatalf("manual translation metadata = %#v", value)
		}
	}
}

func TestMoneyFromAPIPreservesNegativeFractionSign(t *testing.T) {
	value, err := moneyFromAPI(&generated.MoneyCNY{Amount: "-0.50", Currency: generated.CNY})

	if err != nil {
		t.Fatalf("moneyFromAPI: %v", err)
	}
	if value == nil || *value != poi.MoneyCNY(-50) {
		t.Fatalf("money = %v, want -50 fen", value)
	}
}

func TestMoneyToAPIPreservesNegativeSign(t *testing.T) {
	for _, testCase := range []struct {
		value poi.MoneyCNY
		want  string
	}{
		{value: -50, want: "-0.50"},
		{value: -999_999_999_999, want: "-9999999999.99"},
	} {
		value := testCase.value
		if got := moneyToAPI(&value); got == nil || got.Amount != testCase.want {
			t.Fatalf("moneyToAPI(%d) = %#v, want %q", testCase.value, got, testCase.want)
		}
	}
}

func TestMoneyFromAPIChecksNumericTwelveTwoBounds(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		amount string
		want   poi.MoneyCNY
		ok     bool
	}{
		{name: "maximum", amount: "9999999999.99", want: 999_999_999_999, ok: true},
		{name: "one fen", amount: "0.01", want: 1, ok: true},
		{name: "too many integer digits", amount: "10000000000.00"},
		{name: "too many fraction digits", amount: "1.001"},
		{name: "long integer never overflows", amount: "999999999999999999999999999999999999999999"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			value, err := moneyFromAPI(&generated.MoneyCNY{Amount: testCase.amount, Currency: generated.CNY})
			if testCase.ok {
				if err != nil || value == nil || *value != testCase.want {
					t.Fatalf("moneyFromAPI(%q) = %v, %v; want %d", testCase.amount, value, err, testCase.want)
				}
				return
			}
			assertAdminDomainError(t, err, poi.CodeFieldInvalid, "referencePrice.amount")
		})
	}
}

func TestCreateCommandRejectsCategoryDetailsDiscriminatorMismatch(t *testing.T) {
	var details generated.PoiCategoryDetails
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{Category: generated.AttractionPoiDetailsCategoryAttraction}); err != nil {
		t.Fatal(err)
	}

	_, err := createCommand(generated.CreatePoiRequest{
		CityId:          uuid.New(),
		Category:        generated.PoiCategoryRestaurant,
		Translations:    []generated.PoiTranslation{{Locale: generated.En, Name: "Mismatch"}},
		CategoryDetails: details,
	})

	assertAdminDomainError(t, err, poi.CodeFieldInvalid, "categoryDetails.category")
}

func TestCreateCommandMapsOptionalGeneratedRelations(t *testing.T) {
	details := generated.PoiCategoryDetails{}
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{}); err != nil {
		t.Fatal(err)
	}
	mediaID := uuid.New()
	facilityID := uuid.New()
	media := []generated.PoiMedia{{MediaAssetId: mediaID, Purpose: generated.Cover, SortOrder: 0}}
	facilities := []uuid.UUID{facilityID}

	command, err := createCommand(generated.CreatePoiRequest{
		Category: generated.PoiCategoryAttraction, CategoryDetails: details,
		CityId: uuid.New(), Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "name"}},
		Media: &media, FacilityIds: &facilities,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(command.Media) != 1 || command.Media[0].MediaAssetID != mediaID || len(command.FacilityIDs) != 1 || command.FacilityIDs[0] != facilityID {
		t.Fatalf("mapped relations = media:%#v facilities:%#v", command.Media, command.FacilityIDs)
	}

	withoutRelations, err := createCommand(generated.CreatePoiRequest{
		Category: generated.PoiCategoryAttraction, CategoryDetails: details,
		CityId: uuid.New(), Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "name"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if withoutRelations.Media != nil || withoutRelations.FacilityIDs != nil {
		t.Fatalf("absent optional relations = media:%#v facilities:%#v", withoutRelations.Media, withoutRelations.FacilityIDs)
	}
}

func TestTranslationMapperRoundTripsLocalizedCategoryCopy(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		category    poi.Category
		translation generated.PoiTranslation
		assert      func(t *testing.T, output generated.PoiTranslation)
	}{
		{
			name:     "attraction",
			category: poi.CategoryAttraction,
			translation: generated.PoiTranslation{Locale: generated.En, Name: "Localized",
				BestTimeToVisit: stringPointer("Spring"), Tips: stringPointer("Book ahead")},
			assert: func(t *testing.T, output generated.PoiTranslation) {
				if output.BestTimeToVisit == nil || *output.BestTimeToVisit != "Spring" || output.Tips == nil || *output.Tips != "Book ahead" {
					t.Fatalf("attraction translation = %#v", output)
				}
			},
		},
		{
			name:     "museum",
			category: poi.CategoryMuseum,
			translation: generated.PoiTranslation{Locale: generated.En, Name: "Localized",
				FreePolicy: stringPointer("Free on Mondays"), CollectionHighlights: stringPointer("Bronze collection")},
			assert: func(t *testing.T, output generated.PoiTranslation) {
				if output.FreePolicy == nil || *output.FreePolicy != "Free on Mondays" || output.CollectionHighlights == nil || *output.CollectionHighlights != "Bronze collection" {
					t.Fatalf("museum translation = %#v", output)
				}
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mapped, err := translationsFromAPI([]generated.PoiTranslation{testCase.translation})
			if err != nil {
				t.Fatal(err)
			}
			stored := make([]poi.Translation, len(mapped))
			for index, value := range mapped {
				stored[index] = poi.Translation{Locale: value.Locale, FieldCode: value.FieldCode, Content: value.Content}
			}
			output := translationsToAPI(poi.POI{Category: testCase.category, Translations: stored}.ApplicableTranslations())
			if len(output) != 1 {
				t.Fatalf("localized translation count = %d, want 1", len(output))
			}
			testCase.assert(t, output[0])
		})
	}
}

func TestDetailFromPOIFiltersLegacyLocalizedFieldsByCategory(t *testing.T) {
	value := poi.POI{
		ID: uuid.New(), CityID: uuid.New(), Category: poi.CategoryAttraction, Status: poi.StatusDraft, Version: 1,
		Translations: []poi.Translation{
			{Locale: "en", FieldCode: "name", Content: "Attraction"},
			{Locale: "en", FieldCode: "best_time_to_visit", Content: "Spring"},
			{Locale: "en", FieldCode: "free_policy", Content: "legacy dirty value"},
		},
	}

	detail := detailFromPOI(value)

	if len(detail.Translations) != 1 || detail.Translations[0].BestTimeToVisit == nil || detail.Translations[0].FreePolicy != nil {
		t.Fatalf("filtered attraction translations = %#v", detail.Translations)
	}
}

func stringPointer(value string) *string { return &value }

func TestDetailFromPOIIncludesSortOrder(t *testing.T) {
	value := poi.POI{ID: uuid.New(), CityID: uuid.New(), Category: poi.CategoryAttraction, Status: poi.StatusDraft, Version: 1, SortOrder: 17, Translations: []poi.Translation{{Locale: "en", FieldCode: "name", Content: "Sorted"}}}

	detail := detailFromPOI(value)

	if detail.SortOrder != 17 {
		t.Fatalf("detail.SortOrder = %d, want 17", detail.SortOrder)
	}
}

func TestDetailFromPOIPreservesCategoryDetailsAndOrdersRelations(t *testing.T) {
	cuisineID := uuid.MustParse("2f000000-0000-5000-8000-000000000001")
	firstMediaID := uuid.MustParse("70000000-0000-5000-8000-000000000001")
	secondMediaID := uuid.MustParse("70000000-0000-5000-8000-000000000002")
	firstFacilityID := uuid.MustParse("5f000000-0000-5000-8000-000000000001")
	secondFacilityID := uuid.MustParse("5f000000-0000-5000-8000-000000000002")
	priceRange := int16(3)
	isHalal := true
	isVegetarian := false
	value := poi.POI{
		ID:           uuid.New(),
		CityID:       uuid.New(),
		Category:     poi.CategoryRestaurant,
		Status:       poi.StatusDraft,
		Version:      1,
		CuisineID:    &cuisineID,
		PriceRange:   &priceRange,
		IsHalal:      &isHalal,
		IsVegetarian: &isVegetarian,
		Translations: []poi.Translation{
			{Locale: "zh", FieldCode: "name", Content: "中文"},
			{Locale: "en", FieldCode: "name", Content: "English"},
		},
		OpeningPeriods: []poi.OpeningPeriod{
			{Weekday: 2, PeriodOrder: 1, OpensAt: clockTime(10, 0), ClosesAt: clockTime(18, 0)},
			{Weekday: 1, PeriodOrder: 1, OpensAt: clockTime(9, 0), ClosesAt: clockTime(17, 0)},
		},
		Media: []poi.MediaLink{
			{MediaAssetID: secondMediaID, Purpose: "gallery", SortOrder: 2, Translations: []poi.MediaTranslation{{Locale: "zh", AltText: "中文"}, {Locale: "en", AltText: "English"}}},
			{MediaAssetID: firstMediaID, Purpose: "cover", SortOrder: 1},
		},
		Facilities: []poi.FacilityLink{
			{FacilityID: secondFacilityID, SortOrder: 2},
			{FacilityID: firstFacilityID, SortOrder: 1},
		},
		CreatedAt: time.Unix(1, 0).UTC(),
		UpdatedAt: time.Unix(2, 0).UTC(),
	}

	detail := detailFromPOI(value)

	details, err := detail.CategoryDetails.AsRestaurantPoiDetails()
	if err != nil {
		t.Fatalf("restaurant details: %v", err)
	}
	if details.CuisineId == nil || uuid.UUID(*details.CuisineId) != cuisineID || details.PriceRange == nil || *details.PriceRange != 3 || details.IsHalal == nil || !*details.IsHalal || details.IsVegetarian == nil || *details.IsVegetarian {
		t.Fatalf("details = %#v", details)
	}
	if got := []generated.Locale{detail.Translations[0].Locale, detail.Translations[1].Locale}; got[0] != generated.En || got[1] != generated.Zh {
		t.Fatalf("translation order = %v", got)
	}
	if detail.OpeningPeriods[0].Weekday != 1 || detail.Media[0].MediaAssetId != firstMediaID || detail.FacilityIds[0] != firstFacilityID {
		t.Fatalf("relation order opening=%#v media=%#v facilities=%#v", detail.OpeningPeriods, detail.Media, detail.FacilityIds)
	}
	if got := detail.Media[1].Translations; got[0].Locale != generated.En || got[1].Locale != generated.Zh {
		t.Fatalf("media translation order = %#v", got)
	}
}

func clockTime(hour, minute int) time.Time {
	return time.Date(2000, 1, 1, hour, minute, 0, 0, time.UTC)
}

func assertAdminDomainError(t *testing.T, err error, code, field string) {
	t.Helper()
	var domainErr *poi.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want DomainError", err)
	}
	if domainErr.Code != code || domainErr.Field != field {
		t.Fatalf("DomainError = (%q, %q), want (%q, %q)", domainErr.Code, domainErr.Field, code, field)
	}
}
