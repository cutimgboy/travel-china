package publicapi

import (
	"encoding/json"
	"strings"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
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
	for _, category := range []poi.Category{poi.CategoryAttraction, poi.CategoryRestaurant, poi.CategoryMuseum, poi.CategoryShopping, poi.CategoryExperience, poi.CategoryEmbassy} {
		t.Run(string(category), func(t *testing.T) {
			record := publicTransportRecordForCategory(category)
			detail, _, err := detailFromPublicPOI(record, "en", fakePublicMediaURLResolver{})
			if err != nil {
				t.Fatal(err)
			}
			if detail.PoiCategory != generated.PoiCategory(category) {
				t.Fatalf("poi category = %q", detail.PoiCategory)
			}
			got, err := detail.CategoryDetails.Discriminator()
			if err != nil || got != string(category) {
				t.Fatalf("category discriminator = %q, %v", got, err)
			}
		})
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
