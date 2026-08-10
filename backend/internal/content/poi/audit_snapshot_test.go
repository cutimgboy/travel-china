package poi

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAuditStateNil(t *testing.T) {
	got, err := auditState(nil)
	if err != nil || got != nil {
		t.Fatalf("auditState(nil) = %q, %v", got, err)
	}
}

func TestAuditStateIsDeterministicAndCapturesAggregate(t *testing.T) {
	periodDate := time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC)
	value := POI{ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant, Status: StatusDraft, Version: 2, PriceCNY: money(1234), CuisineID: id(testCuisineID),
		Translations:   []Translation{{ID: uuid.New(), Locale: "zh", FieldCode: "name", Content: "名称"}, {ID: uuid.New(), Locale: "en", FieldCode: "name", Content: "Name"}},
		OpeningPeriods: []OpeningPeriod{{ID: uuid.New(), Weekday: 1, PeriodOrder: 0, ValidFrom: &periodDate}},
		Media:          []MediaLink{{ID: uuid.New(), Purpose: "cover", SortOrder: 0, Translations: []MediaTranslation{{ID: uuid.New(), Locale: "en", AltText: "cover"}}}},
		Facilities:     []FacilityLink{{ID: uuid.New(), FacilityID: uuid.New(), SortOrder: 0}}, Embassy: &Embassy{CountryCode: "US", MissionType: "embassy"}}
	first, err := auditState(&value)
	if err != nil {
		t.Fatal(err)
	}
	value.Translations[0], value.Translations[1] = value.Translations[1], value.Translations[0]
	second, err := auditState(&value)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("snapshot order changed:\n%s\n%s", first, second)
	}
	var decoded map[string]any
	if err := json.Unmarshal(first, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["snapshotVersion"] != float64(1) || decoded["category"] != "restaurant" {
		t.Fatalf("snapshot = %s", first)
	}
}
