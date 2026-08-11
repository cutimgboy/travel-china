package publicapi

import (
	"encoding/json"
	"strings"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestPublicMapperSelectsRequestedLocaleAndReturnsActualLocale(t *testing.T) {
	record := publicTransportRecord()

	summary, summaryLocale, err := summaryFromPublicPOI(record, poi.Locale("zh"))
	if err != nil {
		t.Fatalf("summaryFromPublicPOI: %v", err)
	}
	if summaryLocale != poi.Locale("zh") || summary.Translation.Locale != generated.Zh || summary.Translation.Name != "中文名称" {
		t.Fatalf("localized summary/locale = %#v/%q", summary, summaryLocale)
	}
	detail, detailLocale, err := detailFromPublicPOI(record, poi.Locale("zh"))
	if err != nil {
		t.Fatalf("detailFromPublicPOI: %v", err)
	}
	if detailLocale != poi.Locale("zh") || detail.Translation.Locale != generated.Zh || detail.Translation.Name != "中文名称" || len(detail.Translations) != 1 || detail.Translations[0].Locale != generated.Zh {
		t.Fatalf("localized detail/locale = %#v/%q", detail, detailLocale)
	}
	if len(detail.Media) != 1 || len(detail.Media[0].Translations) != 1 || detail.Media[0].Translations[0].Locale != generated.Zh {
		t.Fatalf("detail media translations are not restricted to actual locale: %#v", detail.Media)
	}
	restaurant, err := detail.CategoryDetails.AsRestaurantPoiDetails()
	if err != nil || restaurant.CuisineId == nil || uuid.UUID(*restaurant.CuisineId) != record.Snapshot.Restaurant.CuisineID {
		t.Fatalf("restaurant projection = %#v, %v", restaurant, err)
	}
}

func TestPublicMapperFallsBackOnlyToEnglishForHistoricCorruption(t *testing.T) {
	translations := append(publicLocaleBundle("en", "English fallback"), poi.SnapshotTranslation{Locale: "zh", FieldCode: "name", Content: "Incomplete Chinese"})
	record := publicTransportRecord(translations...)

	summary, actual, err := summaryFromPublicPOI(record, poi.Locale("zh"))
	if err != nil {
		t.Fatalf("summary fallback: %v", err)
	}
	if actual != poi.Locale("en") || summary.Translation.Locale != generated.En || summary.Translation.Name != "English fallback" {
		t.Fatalf("summary fallback/locale = %#v/%q", summary, actual)
	}

	corruptWithoutEnglish := publicTransportRecord(
		poi.SnapshotTranslation{Locale: "fr", FieldCode: "name", Content: "Nom seulement"},
	)
	if _, _, err := detailFromPublicPOI(corruptWithoutEnglish, poi.Locale("zh")); err == nil {
		t.Fatal("corrupt snapshot without requested locale or English mapped successfully")
	}
}

func TestPublicMapperRequiresCompleteTextAndCoverBundleForLocaleHit(t *testing.T) {
	textCorrupt := publicTransportRecord(append(
		publicLocaleBundle("en", "Complete English"),
		poi.SnapshotTranslation{Locale: "zh", FieldCode: "name", Content: "Only Chinese name"},
	)...)
	_, actual, err := detailFromPublicPOI(textCorrupt, poi.Locale("zh"))
	if err != nil || actual != poi.Locale("en") {
		t.Fatalf("incomplete text bundle fallback = %q, %v; want en", actual, err)
	}

	coverCorrupt := publicTransportRecord()
	coverCorrupt.Snapshot.Media[0].Translations = []poi.SnapshotMediaTranslation{{Locale: "en", AltText: "English cover"}}
	detail, actual, err := detailFromPublicPOI(coverCorrupt, poi.Locale("zh"))
	if err != nil || actual != poi.Locale("en") || detail.Translation.Locale != generated.En || len(detail.Media[0].Translations) != 1 || detail.Media[0].Translations[0].Locale != generated.En {
		t.Fatalf("missing target cover fallback = detail:%#v actual:%q err:%v", detail, actual, err)
	}
}

func TestPublicMapperTreatsWhitespaceAsMissingAcrossTheWholeLocalizedBundle(t *testing.T) {
	for _, field := range []string{"name", "description", "address", "seo_title", "seo_description", "cover_alt"} {
		t.Run(field+" falls back as a whole bundle", func(t *testing.T) {
			record := publicTransportRecord()
			setLocalizedBundleField(t, &record, "zh", field, " \t\n ")

			detail, actual, err := detailFromPublicPOI(record, poi.Locale("zh"))
			if err != nil {
				t.Fatalf("detailFromPublicPOI: %v", err)
			}
			if actual != poi.Locale("en") || detail.Translation.Locale != generated.En || detail.Translation.Name != "English name" {
				t.Fatalf("whitespace %s mapped locale/detail = %q/%#v, want complete English bundle", field, actual, detail)
			}
			if len(detail.Media) != 1 || len(detail.Media[0].Translations) != 1 || detail.Media[0].Translations[0].Locale != generated.En {
				t.Fatalf("whitespace %s mixed media locales: %#v", field, detail.Media)
			}
		})

		t.Run(field+" rejects whitespace English fallback", func(t *testing.T) {
			record := publicTransportRecord()
			setLocalizedBundleField(t, &record, "zh", field, " \t\n ")
			setLocalizedBundleField(t, &record, "en", field, " \t\n ")

			if _, _, err := detailFromPublicPOI(record, poi.Locale("zh")); err == nil {
				t.Fatalf("whitespace English %s mapped successfully", field)
			}
		})
	}
}

func TestPublicMapperReturnsOnlyPublishedPublicFields(t *testing.T) {
	record := publicTransportRecord()
	summary, _, err := summaryFromPublicPOI(record, poi.Locale("en"))
	if err != nil {
		t.Fatal(err)
	}
	detail, _, err := detailFromPublicPOI(record, poi.Locale("en"))
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != generated.Online || detail.Status != generated.Online || summary.ObjectKind != generated.PoiSummaryObjectKindPoi || detail.ObjectKind != generated.PoiDetailObjectKindPoi {
		t.Fatalf("public status/object kind summary=%#v detail=%#v", summary, detail)
	}
	for name, value := range map[string]any{"summary": summary, "detail": detail} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		jsonText := string(raw)
		for _, forbidden := range []string{
			`"draft"`, `"currentPublicationId"`, `"publicationId"`, `"publicationNumber"`,
			`"createdById"`, `"updatedById"`, `"deletedById"`, `"deletedAt"`,
			`"phoneNormalized"`, `"sourceKind"`, `"translationStatus"`, `"idempotencyKey"`,
		} {
			if strings.Contains(jsonText, forbidden) {
				t.Fatalf("%s leaked governance field/value %s: %s", name, forbidden, jsonText)
			}
		}
	}
}

func TestPublicMapperKeepsRequiredEmptyCollectionsAsJSONArrays(t *testing.T) {
	record := publicTransportRecord()
	record.Snapshot.FacilityIDs = nil

	detail, _, err := detailFromPublicPOI(record, poi.Locale("en"))
	if err != nil {
		t.Fatal(err)
	}
	if detail.FacilityIds == nil {
		t.Fatal("facilityIds is nil, want an empty required JSON array")
	}
}
