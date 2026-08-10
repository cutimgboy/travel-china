package adminapi

import (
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

func TestMoneyFromAPIPreservesNegativeFractionSign(t *testing.T) {
	value, err := moneyFromAPI(&generated.MoneyCNY{Amount: "-0.50", Currency: generated.CNY})

	if err != nil {
		t.Fatalf("moneyFromAPI: %v", err)
	}
	if value == nil || *value != poi.MoneyCNY(-50) {
		t.Fatalf("money = %v, want -50 fen", value)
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
