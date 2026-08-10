package poi

import (
	"bytes"
	"encoding/json"
	"reflect"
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

func TestAuditStateCanonicalizesEveryOwnedCollectionAndRetainsFullState(t *testing.T) {
	id := func(value string) uuid.UUID { return uuid.MustParse(value) }
	from := time.Date(2026, time.August, 10, 23, 0, 0, 0, time.FixedZone("CST", 8*3600))
	until := time.Date(2026, time.August, 20, 1, 0, 0, 0, time.UTC)
	price := MoneyCNY(12345)
	priceRange := int16(4)
	halal, vegetarian, dining, parking := true, false, true, false
	duration := int32(90)
	experienceDuration := int32(120)
	cropX, cropY := 0.2, 0.8
	v := POI{ID: id("00000000-0000-4000-8000-000000000001"), CityID: id("00000000-0000-4000-8000-000000000002"), Category: CategoryRestaurant, Status: StatusOffline, Version: 7, Location: &GeoPoint{Longitude: 114.1, Latitude: 22.5}, PriceCNY: &price, PriceRange: &priceRange, RatingTenths: 47, ReviewCount: 12, CashbackBasisPoints: 35, SortOrder: 9, SubTypeID: ptrUUID(id("00000000-0000-4000-8000-000000000003")), CuisineID: ptrUUID(id("00000000-0000-4000-8000-000000000004")), IsHalal: &halal, IsVegetarian: &vegetarian, RecommendedDurationMinutes: &duration, RepresentativeBrands: []string{"B", "A"}, HasDiningArea: &dining, HasParking: &parking, DurationMinutes: &experienceDuration, CurrentPublicationID: ptrUUID(id("00000000-0000-4000-8000-000000000005")), CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000006")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000007")), DeletedByID: ptrUUID(id("00000000-0000-4000-8000-000000000008")), CreatedAt: testNow, UpdatedAt: testNow.Add(time.Hour), DeletedAt: timePointer(testNow.Add(2 * time.Hour)),
		Translations: []Translation{{ID: id("00000000-0000-4000-8000-000000000010"), Locale: "zh", FieldCode: "name"}, {ID: id("00000000-0000-4000-8000-000000000011"), Locale: "en", FieldCode: "name"}}, OpeningPeriods: []OpeningPeriod{{ID: id("00000000-0000-4000-8000-000000000012"), Weekday: 2, PeriodOrder: 1, OpensAt: testTimeOfDay(10, 0), ClosesAt: testTimeOfDay(18, 0)}, {ID: id("00000000-0000-4000-8000-000000000013"), Weekday: 1, PeriodOrder: 0, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0), ValidFrom: &from, ValidUntil: &until}}, Media: []MediaLink{{ID: id("00000000-0000-4000-8000-000000000014"), Purpose: "gallery", SortOrder: 1, CropFocusX: &cropX, CropFocusY: &cropY, Translations: []MediaTranslation{{ID: id("00000000-0000-4000-8000-000000000015"), Locale: "zh"}, {ID: id("00000000-0000-4000-8000-000000000016"), Locale: "en"}}}, {ID: id("00000000-0000-4000-8000-000000000017"), Purpose: "cover", SortOrder: 0, Translations: []MediaTranslation{{ID: id("00000000-0000-4000-8000-000000000018"), Locale: "zh"}, {ID: id("00000000-0000-4000-8000-000000000019"), Locale: "en"}}}}, Facilities: []FacilityLink{{ID: id("00000000-0000-4000-8000-000000000020"), FacilityID: id("00000000-0000-4000-8000-000000000021"), SortOrder: 1}, {ID: id("00000000-0000-4000-8000-000000000022"), FacilityID: id("00000000-0000-4000-8000-000000000023"), SortOrder: 0}}, Embassy: &Embassy{ID: id("00000000-0000-4000-8000-000000000024"), CountryCode: "US", MissionType: "embassy", Phone: "+1", EmergencyPhone: "+2", Website: "https://e", Email: "e@example.com", ConsularHours: "9", VisaService: true, VisaAppointmentURL: "https://e/v"}}
	w := v
	w.Translations = append([]Translation(nil), v.Translations...)
	w.OpeningPeriods = append([]OpeningPeriod(nil), v.OpeningPeriods...)
	w.Media = append([]MediaLink(nil), v.Media...)
	w.Facilities = append([]FacilityLink(nil), v.Facilities...)
	for i := range w.Media {
		w.Media[i].Translations = append([]MediaTranslation(nil), w.Media[i].Translations...)
	}
	w.Translations[0], w.Translations[1] = w.Translations[1], w.Translations[0]
	w.OpeningPeriods[0], w.OpeningPeriods[1] = w.OpeningPeriods[1], w.OpeningPeriods[0]
	w.Media[0], w.Media[1] = w.Media[1], w.Media[0]
	for i := range w.Media {
		w.Media[i].Translations[0], w.Media[i].Translations[1] = w.Media[i].Translations[1], w.Media[i].Translations[0]
	}
	w.Facilities[0], w.Facilities[1] = w.Facilities[1], w.Facilities[0]
	a, err := auditState(&v)
	if err != nil {
		t.Fatal(err)
	}
	b, err := auditState(&w)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("unordered equivalent snapshots differ\n%s\n%s", a, b)
	}
	var decoded auditSnapshot
	if err := json.Unmarshal(a, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Location == nil || decoded.PriceCNY == nil || decoded.CurrentPublicationID == nil || decoded.DeletedAt == nil || decoded.DeletedByID == nil || decoded.IsHalal == nil || decoded.HasParking == nil || len(decoded.Translations) != 2 || len(decoded.OpeningPeriods) != 2 || len(decoded.Media) != 2 || len(decoded.Facilities) != 2 || decoded.Embassy == nil || decoded.Media[1].CropFocusX == nil {
		t.Fatalf("incomplete snapshot: %#v", decoded)
	}
	if decoded.OpeningPeriods[0].OpensAt != "09:00:00" || decoded.OpeningPeriods[0].ClosesAt != "17:00:00" || decoded.OpeningPeriods[0].ValidFrom == nil || *decoded.OpeningPeriods[0].ValidFrom != "2026-08-10" || decoded.OpeningPeriods[1].ValidFrom != nil {
		t.Fatalf("opening canonicalization: %#v", decoded.OpeningPeriods)
	}
	var expected auditSnapshot
	if err := json.Unmarshal(b, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, expected) {
		t.Fatalf("full canonical DTO mismatch\nwant=%#v\ngot=%#v", expected, decoded)
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
