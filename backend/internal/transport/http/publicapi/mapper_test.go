package publicapi

import (
	"encoding/json"
	"strings"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestPublicMapperDeliversOneCoherentLocalizedBundle(t *testing.T) {
	record := publicTransportRecord()
	summary, actual, err := summaryFromPublicPOI(record, "zh", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	if actual != "zh" || summary.Locale != generated.Zh || summary.Name != "中文名称" || summary.City.Name != "深圳" || summary.Cover == nil || summary.Cover.Url != "https://media.example.test/poi/cover.webp" {
		t.Fatalf("summary = %#v, actual=%q", summary, actual)
	}
	detail, actual, err := detailFromPublicPOI(record, "zh", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	if actual != "zh" || detail.Locale != generated.Zh || detail.City.Name != "深圳" || len(detail.Facilities) != 1 || detail.Facilities[0].Name != "中文设施" || len(detail.Media) != 2 {
		t.Fatalf("detail = %#v, actual=%q", detail, actual)
	}
	if detail.Media[0].Url != "https://media.example.test/poi/cover.webp" || detail.Media[1].Url != "https://media.example.test/poi/gallery.webp" || detail.Media[1].AltText != "中文图库" {
		t.Fatalf("media = %#v", detail.Media)
	}
	restaurant, err := detail.CategoryDetails.AsPublicRestaurantPoiDetails()
	if err != nil || restaurant.Cuisine.Name != "中文菜系" {
		t.Fatalf("restaurant = %#v, err=%v", restaurant, err)
	}
}

func TestPublicMapperFallsBackEveryDeliveredNameToEnglish(t *testing.T) {
	record := publicTransportRecord()
	delete(record.City.Names, "zh")
	// The POI itself has Chinese content, but missing supporting published copy
	// makes it corrupt rather than allowing a mixed-language response.
	if _, _, err := detailFromPublicPOI(record, "zh", fakePublicMediaURLResolver{}); err == nil {
		t.Fatal("mixed locale supporting copy mapped successfully")
	}

	record = publicTransportRecord()
	for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
		setLocalizedBundleField(t, &record, "zh", field, " ")
	}
	detail, actual, err := detailFromPublicPOI(record, "zh", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	if actual != "en" || detail.Locale != generated.En || detail.Name != "English name" || detail.City.Name != "Shenzhen" || detail.Facilities[0].Name != "English facility" {
		t.Fatalf("fallback detail = %#v actual=%q", detail, actual)
	}
	restaurant, err := detail.CategoryDetails.AsPublicRestaurantPoiDetails()
	if err != nil || restaurant.Cuisine.Name != "English cuisine" {
		t.Fatalf("fallback cuisine = %#v, %v", restaurant, err)
	}
}

func TestPublicMapperOmitsUnavailableMediaWithoutDroppingText(t *testing.T) {
	record := publicTransportRecord()
	delete(record.MediaAssets, record.Snapshot.Media[0].MediaAssetID)
	record.Snapshot.Media[1].Translations = nil
	detail, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Cover != nil || len(detail.Media) != 0 || detail.Name != "English name" {
		t.Fatalf("detail = %#v", detail)
	}
}

func TestPublicMapperDeliversEveryCategoryVariant(t *testing.T) {
	for _, test := range []struct {
		category poi.Category
		assert   func(*testing.T, generated.PublicPoiDetail, uuid.UUID)
	}{
		{poi.CategoryAttraction, assertPublicAttractionDetails},
		{poi.CategoryRestaurant, assertPublicRestaurantDetails},
		{poi.CategoryMuseum, assertPublicMuseumDetails},
		{poi.CategoryShopping, assertPublicShoppingDetails},
		{poi.CategoryExperience, assertPublicExperienceDetails},
		{poi.CategoryEmbassy, assertPublicEmbassyDetails},
	} {
		t.Run(string(test.category), func(t *testing.T) {
			record := publicTransportRecordForCategory(test.category)
			detail, _, err := detailFromPublicPOI(record, "zh", fakePublicMediaURLResolver{})
			if err != nil {
				t.Fatal(err)
			}
			if detail.PoiCategory != generated.PoiCategory(test.category) {
				t.Fatalf("poi category = %q", detail.PoiCategory)
			}
			got, err := detail.CategoryDetails.Discriminator()
			if err != nil || got != string(test.category) {
				t.Fatalf("category discriminator = %q, %v", got, err)
			}
			referenceID := uuid.Nil
			if record.CategoryReference != nil {
				referenceID = record.CategoryReference.ID
			}
			test.assert(t, detail, referenceID)
		})
	}
}

func TestPublicMapperRejectsMismatchedEnrichedIdentities(t *testing.T) {
	t.Run("city", func(t *testing.T) {
		record := publicTransportRecord()
		record.City.ID = uuid.MustParse("60000000-0000-5000-8000-000000000099")
		if _, _, err := summaryFromPublicPOI(record, "en", fakePublicMediaURLResolver{}); err == nil {
			t.Fatal("mismatched city identity mapped successfully in summary")
		}
		if _, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{}); err == nil {
			t.Fatal("mismatched city identity mapped successfully in detail")
		}
	})

	for _, category := range []poi.Category{poi.CategoryAttraction, poi.CategoryRestaurant, poi.CategoryMuseum, poi.CategoryShopping, poi.CategoryExperience} {
		t.Run(string(category)+" reference", func(t *testing.T) {
			record := publicTransportRecordForCategory(category)
			record.CategoryReference.ID = uuid.MustParse("2f000000-0000-5000-8000-000000000099")
			if _, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{}); err == nil {
				t.Fatal("mismatched category reference identity mapped successfully")
			}
		})
	}

	t.Run("media map value", func(t *testing.T) {
		record := publicTransportRecord()
		key := record.Snapshot.Media[0].MediaAssetID
		asset := record.MediaAssets[key]
		asset.ID = uuid.MustParse("70000000-0000-5000-8000-000000000099")
		record.MediaAssets[key] = asset
		if _, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{}); err == nil {
			t.Fatal("mismatched media asset identity mapped successfully")
		}
	})
}

func TestPublicMapperResolvesFacilitiesBySnapshotIdentityAndOrder(t *testing.T) {
	record := publicTransportRecord()
	first := record.Facilities[0]
	secondID := uuid.MustParse("5f000000-0000-5000-8000-000000000002")
	second := poi.PublicNamedReference{ID: secondID, Code: "parking", Names: map[poi.Locale]string{"en": "English parking", "zh": "中文停车"}}
	record.Facilities = []poi.PublicNamedReference{first, second}
	record.Snapshot.FacilityIDs = []uuid.UUID{secondID, first.ID}

	detail, _, err := detailFromPublicPOI(record, "zh", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Facilities) != 2 || detail.Facilities[0].Id != secondID || detail.Facilities[0].Name != "中文停车" || detail.Facilities[1].Id != first.ID || detail.Facilities[1].Name != "中文设施" {
		t.Fatalf("facilities = %#v", detail.Facilities)
	}
}

func TestPublicMapperRejectsIncompleteOrAmbiguousFacilities(t *testing.T) {
	extraID := uuid.MustParse("5f000000-0000-5000-8000-000000000099")
	for _, test := range []struct {
		name   string
		mutate func(*poi.PublicPOI)
	}{
		{"missing", func(record *poi.PublicPOI) { record.Facilities = nil }},
		{"duplicate", func(record *poi.PublicPOI) { record.Facilities = append(record.Facilities, record.Facilities[0]) }},
		{"extra", func(record *poi.PublicPOI) {
			record.Facilities = append(record.Facilities, poi.PublicNamedReference{ID: extraID, Code: "extra", Names: map[poi.Locale]string{"en": "Extra"}})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := publicTransportRecord()
			test.mutate(&record)
			if _, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{}); err == nil {
				t.Fatalf("%s facilities mapped successfully", test.name)
			}
		})
	}
}

func assertPublicAttractionDetails(t *testing.T, detail generated.PublicPoiDetail, referenceID uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicAttractionPoiDetails()
	if err != nil || value.Type.Id != referenceID || value.Type.Code != "attraction-reference" || value.Type.Name != "中文attraction" || value.RecommendedDurationMinutes == nil || *value.RecommendedDurationMinutes != 90 {
		t.Fatalf("attraction = %#v, err=%v", value, err)
	}
}

func assertPublicRestaurantDetails(t *testing.T, detail generated.PublicPoiDetail, referenceID uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicRestaurantPoiDetails()
	if err != nil || value.Cuisine.Id != referenceID || value.Cuisine.Code != "restaurant-reference" || value.Cuisine.Name != "中文restaurant" || value.IsHalal == nil || !*value.IsHalal || value.IsVegetarian == nil || *value.IsVegetarian || value.PriceRange == nil || *value.PriceRange != 3 {
		t.Fatalf("restaurant = %#v, err=%v", value, err)
	}
}

func assertPublicMuseumDetails(t *testing.T, detail generated.PublicPoiDetail, referenceID uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicMuseumPoiDetails()
	if err != nil || value.Type.Id != referenceID || value.Type.Code != "museum-reference" || value.Type.Name != "中文museum" || !value.IsFree {
		t.Fatalf("museum = %#v, err=%v", value, err)
	}
}

func assertPublicShoppingDetails(t *testing.T, detail generated.PublicPoiDetail, referenceID uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicShoppingPoiDetails()
	if err != nil || value.ShoppingType.Id != referenceID || value.ShoppingType.Code != "shopping-reference" || value.ShoppingType.Name != "中文shopping" || len(value.RepresentativeBrands) != 2 || value.RepresentativeBrands[0] != "Alpha" || value.RepresentativeBrands[1] != "Beta" || value.HasDiningArea == nil || !*value.HasDiningArea || value.HasParking == nil || *value.HasParking {
		t.Fatalf("shopping = %#v, err=%v", value, err)
	}
}

func assertPublicExperienceDetails(t *testing.T, detail generated.PublicPoiDetail, referenceID uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicExperiencePoiDetails()
	if err != nil || value.ExperienceCategory.Id != referenceID || value.ExperienceCategory.Code != "experience-reference" || value.ExperienceCategory.Name != "中文experience" || value.DurationMinutes == nil || *value.DurationMinutes != 120 {
		t.Fatalf("experience = %#v, err=%v", value, err)
	}
}

func assertPublicEmbassyDetails(t *testing.T, detail generated.PublicPoiDetail, _ uuid.UUID) {
	t.Helper()
	value, err := detail.CategoryDetails.AsPublicEmbassyPoiDetails()
	if err != nil || value.CountryCode != "US" || value.MissionType != generated.MissionTypeConsulate || value.Phone == nil || *value.Phone != "+86 20 1234 5678" || value.EmergencyPhone == nil || *value.EmergencyPhone != "+86 20 8765 4321" || value.Website == nil || *value.Website != "https://embassy.example.test" || value.Email == nil || *value.Email != "consular@example.test" || value.ConsularHours == nil || *value.ConsularHours != "09:00-12:00" || !value.VisaService || value.VisaAppointmentUrl == nil || *value.VisaAppointmentUrl != "https://embassy.example.test/appointments" {
		t.Fatalf("embassy = %#v, err=%v", value, err)
	}
}

func TestPublicMapperNeverLeaksInternalStorageFactsOrTranslations(t *testing.T) {
	detail, _, err := detailFromPublicPOI(publicTransportRecord(), "en", fakePublicMediaURLResolver{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"storageKey", "translations", "status", "publicationId", "publicationNumber"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("delivery JSON leaked %q: %s", forbidden, raw)
		}
	}
}
