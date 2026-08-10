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

func TestAuditStateCanonicalizesEveryOwnedCollectionAndRetainsFullState(t *testing.T) {
	id := func(value string) uuid.UUID { return uuid.MustParse(value) }
	from := time.Date(2026, time.August, 10, 23, 0, 0, 0, time.FixedZone("CST", 8*3600))
	until := time.Date(2026, time.August, 20, 1, 0, 0, 0, time.UTC)
	price := MoneyCNY(12345)
	priceRange := int16(4)
	halal, vegetarian, dining, parking := true, true, true, true
	duration := int32(90)
	experienceDuration := int32(120)
	galleryCropX, galleryCropY := 0.2, 0.8
	coverCropX, coverCropY := 0.3, 0.7
	v := POI{
		ID:                         id("00000000-0000-4000-8000-000000000001"),
		CityID:                     id("00000000-0000-4000-8000-000000000002"),
		Category:                   CategoryRestaurant,
		Status:                     StatusOffline,
		Version:                    7,
		Location:                   &GeoPoint{Longitude: 114.1, Latitude: 22.5},
		Phone:                      stringPointer("+86 755 1234 5678"),
		PriceCNY:                   &price,
		PriceRange:                 &priceRange,
		RatingTenths:               47,
		ReviewCount:                12,
		CashbackBasisPoints:        35,
		SortOrder:                  9,
		SubTypeID:                  ptrUUID(id("00000000-0000-4000-8000-000000000003")),
		CuisineID:                  ptrUUID(id("00000000-0000-4000-8000-000000000004")),
		ShoppingID:                 ptrUUID(id("00000000-0000-4000-8000-000000000005")),
		ExperienceID:               ptrUUID(id("00000000-0000-4000-8000-000000000006")),
		IsHalal:                    &halal,
		IsVegetarian:               &vegetarian,
		RecommendedDurationMinutes: &duration,
		RepresentativeBrands:       []string{"B", "A"},
		HasDiningArea:              &dining,
		HasParking:                 &parking,
		DurationMinutes:            &experienceDuration,
		CurrentPublicationID:       ptrUUID(id("00000000-0000-4000-8000-000000000007")),
		CreatedByID:                ptrUUID(id("00000000-0000-4000-8000-000000000008")),
		UpdatedByID:                ptrUUID(id("00000000-0000-4000-8000-000000000009")),
		DeletedByID:                ptrUUID(id("00000000-0000-4000-8000-000000000010")),
		CreatedAt:                  testNow,
		UpdatedAt:                  testNow.Add(time.Hour),
		DeletedAt:                  timePointer(testNow.Add(2 * time.Hour)),
		Translations: []Translation{
			{ID: id("00000000-0000-4000-8000-000000000021"), POIID: id("00000000-0000-4000-8000-000000000001"), Locale: "zh", FieldCode: "name", Content: "名称", SourceKind: "manual", TranslationStatus: "reviewed", IsManuallyEdited: true, Version: 3, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000022")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000023")), CreatedAt: testNow.Add(3 * time.Hour), UpdatedAt: testNow.Add(4 * time.Hour)},
			{ID: id("00000000-0000-4000-8000-000000000020"), POIID: id("00000000-0000-4000-8000-000000000001"), Locale: "en", FieldCode: "name", Content: "Name", SourceKind: "import", TranslationStatus: "approved", IsManuallyEdited: true, Version: 2, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000024")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000025")), CreatedAt: testNow.Add(5 * time.Hour), UpdatedAt: testNow.Add(6 * time.Hour)},
		},
		OpeningPeriods: []OpeningPeriod{
			{ID: id("00000000-0000-4000-8000-000000000041"), POIID: id("00000000-0000-4000-8000-000000000001"), Weekday: 2, PeriodOrder: 2, OpensAt: testTimeOfDay(10, 15), ClosesAt: testTimeOfDay(18, 30), CrossesMidnight: true, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000042")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000043")), CreatedAt: testNow.Add(7 * time.Hour), UpdatedAt: testNow.Add(8 * time.Hour)},
			{ID: id("00000000-0000-4000-8000-000000000040"), POIID: id("00000000-0000-4000-8000-000000000001"), Weekday: 1, PeriodOrder: 1, OpensAt: testTimeOfDay(9, 5), ClosesAt: testTimeOfDay(17, 45), CrossesMidnight: true, ValidFrom: &from, ValidUntil: &until, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000044")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000045")), CreatedAt: testNow.Add(9 * time.Hour), UpdatedAt: testNow.Add(10 * time.Hour)},
		},
		Media: []MediaLink{
			{ID: id("00000000-0000-4000-8000-000000000070"), POIID: id("00000000-0000-4000-8000-000000000001"), MediaAssetID: id("00000000-0000-4000-8000-000000000071"), Purpose: "gallery", SortOrder: 3, CropFocusX: &galleryCropX, CropFocusY: &galleryCropY, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000074")), CreatedAt: testNow.Add(11 * time.Hour), Translations: []MediaTranslation{
				{ID: id("00000000-0000-4000-8000-000000000073"), POIMediaID: id("00000000-0000-4000-8000-000000000070"), Locale: "zh", Title: "图库标题", AltText: "图库替代文本", Version: 5, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000075")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000076")), CreatedAt: testNow.Add(12 * time.Hour), UpdatedAt: testNow.Add(13 * time.Hour)},
				{ID: id("00000000-0000-4000-8000-000000000072"), POIMediaID: id("00000000-0000-4000-8000-000000000070"), Locale: "en", Title: "Gallery title", AltText: "Gallery alt", Version: 4, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000077")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000078")), CreatedAt: testNow.Add(14 * time.Hour), UpdatedAt: testNow.Add(15 * time.Hour)},
			}},
			{ID: id("00000000-0000-4000-8000-000000000060"), POIID: id("00000000-0000-4000-8000-000000000001"), MediaAssetID: id("00000000-0000-4000-8000-000000000061"), Purpose: "cover", SortOrder: 2, CropFocusX: &coverCropX, CropFocusY: &coverCropY, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000064")), CreatedAt: testNow.Add(16 * time.Hour), Translations: []MediaTranslation{
				{ID: id("00000000-0000-4000-8000-000000000063"), POIMediaID: id("00000000-0000-4000-8000-000000000060"), Locale: "zh", Title: "封面标题", AltText: "封面替代文本", Version: 7, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000065")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000066")), CreatedAt: testNow.Add(17 * time.Hour), UpdatedAt: testNow.Add(18 * time.Hour)},
				{ID: id("00000000-0000-4000-8000-000000000062"), POIMediaID: id("00000000-0000-4000-8000-000000000060"), Locale: "en", Title: "Cover title", AltText: "Cover alt", Version: 6, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000067")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000068")), CreatedAt: testNow.Add(19 * time.Hour), UpdatedAt: testNow.Add(20 * time.Hour)},
			}},
		},
		Facilities: []FacilityLink{
			{ID: id("00000000-0000-4000-8000-000000000080"), POIID: id("00000000-0000-4000-8000-000000000001"), FacilityID: id("00000000-0000-4000-8000-000000000081"), SortOrder: 2, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000082")), CreatedAt: testNow.Add(21 * time.Hour)},
			{ID: id("00000000-0000-4000-8000-000000000083"), POIID: id("00000000-0000-4000-8000-000000000001"), FacilityID: id("00000000-0000-4000-8000-000000000084"), SortOrder: 1, CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000085")), CreatedAt: testNow.Add(22 * time.Hour)},
		},
		Embassy: &Embassy{ID: id("00000000-0000-4000-8000-000000000090"), POIID: id("00000000-0000-4000-8000-000000000001"), CountryCode: "US", MissionType: "embassy", Phone: "+1 202 555 0100", EmergencyPhone: "+1 202 555 0199", Website: "https://embassy.example", Email: "consular@example.com", ConsularHours: "09:00-12:00", VisaService: true, VisaAppointmentURL: "https://embassy.example/visa", CreatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000091")), UpdatedByID: ptrUUID(id("00000000-0000-4000-8000-000000000092")), CreatedAt: testNow.Add(23 * time.Hour), UpdatedAt: testNow.Add(24 * time.Hour)},
	}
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
	const golden = `{
		"snapshotVersion": 1,
		"id": "00000000-0000-4000-8000-000000000001",
		"cityId": "00000000-0000-4000-8000-000000000002",
		"category": "restaurant",
		"status": "offline",
		"version": 7,
		"location": {"Longitude": 114.1, "Latitude": 22.5},
		"phone": "+86 755 1234 5678",
		"priceCny": 12345,
		"priceRange": 4,
		"ratingTenths": 47,
		"reviewCount": 12,
		"cashbackBasisPoints": 35,
		"sortOrder": 9,
		"subTypeId": "00000000-0000-4000-8000-000000000003",
		"cuisineId": "00000000-0000-4000-8000-000000000004",
		"shoppingId": "00000000-0000-4000-8000-000000000005",
		"experienceId": "00000000-0000-4000-8000-000000000006",
		"isHalal": true,
		"isVegetarian": true,
		"recommendedDurationMinutes": 90,
		"representativeBrands": ["B", "A"],
		"hasDiningArea": true,
		"hasParking": true,
		"durationMinutes": 120,
		"currentPublicationId": "00000000-0000-4000-8000-000000000007",
		"createdById": "00000000-0000-4000-8000-000000000008",
		"updatedById": "00000000-0000-4000-8000-000000000009",
		"deletedById": "00000000-0000-4000-8000-000000000010",
		"createdAt": "2026-08-10T06:30:00Z",
		"updatedAt": "2026-08-10T07:30:00Z",
		"deletedAt": "2026-08-10T08:30:00Z",
		"translations": [
			{
				"id": "00000000-0000-4000-8000-000000000020",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"locale": "en",
				"fieldCode": "name",
				"content": "Name",
				"sourceKind": "import",
				"translationStatus": "approved",
				"isManuallyEdited": true,
				"version": 2,
				"createdById": "00000000-0000-4000-8000-000000000024",
				"updatedById": "00000000-0000-4000-8000-000000000025",
				"createdAt": "2026-08-10T11:30:00Z",
				"updatedAt": "2026-08-10T12:30:00Z"
			},
			{
				"id": "00000000-0000-4000-8000-000000000021",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"locale": "zh",
				"fieldCode": "name",
				"content": "名称",
				"sourceKind": "manual",
				"translationStatus": "reviewed",
				"isManuallyEdited": true,
				"version": 3,
				"createdById": "00000000-0000-4000-8000-000000000022",
				"updatedById": "00000000-0000-4000-8000-000000000023",
				"createdAt": "2026-08-10T09:30:00Z",
				"updatedAt": "2026-08-10T10:30:00Z"
			}
		],
		"openingPeriods": [
			{
				"id": "00000000-0000-4000-8000-000000000040",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"weekday": 1,
				"periodOrder": 1,
				"opensAt": "09:05:00",
				"closesAt": "17:45:00",
				"crossesMidnight": true,
				"validFrom": "2026-08-10",
				"validUntil": "2026-08-20",
				"createdById": "00000000-0000-4000-8000-000000000044",
				"updatedById": "00000000-0000-4000-8000-000000000045",
				"createdAt": "2026-08-10T15:30:00Z",
				"updatedAt": "2026-08-10T16:30:00Z"
			},
			{
				"id": "00000000-0000-4000-8000-000000000041",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"weekday": 2,
				"periodOrder": 2,
				"opensAt": "10:15:00",
				"closesAt": "18:30:00",
				"crossesMidnight": true,
				"validFrom": null,
				"validUntil": null,
				"createdById": "00000000-0000-4000-8000-000000000042",
				"updatedById": "00000000-0000-4000-8000-000000000043",
				"createdAt": "2026-08-10T13:30:00Z",
				"updatedAt": "2026-08-10T14:30:00Z"
			}
		],
		"media": [
			{
				"id": "00000000-0000-4000-8000-000000000060",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"mediaAssetId": "00000000-0000-4000-8000-000000000061",
				"purpose": "cover",
				"sortOrder": 2,
				"cropFocusX": 0.3,
				"cropFocusY": 0.7,
				"createdById": "00000000-0000-4000-8000-000000000064",
				"createdAt": "2026-08-10T22:30:00Z",
				"translations": [
					{
						"id": "00000000-0000-4000-8000-000000000062",
						"poiMediaId": "00000000-0000-4000-8000-000000000060",
						"locale": "en",
						"title": "Cover title",
						"altText": "Cover alt",
						"version": 6,
						"createdById": "00000000-0000-4000-8000-000000000067",
						"updatedById": "00000000-0000-4000-8000-000000000068",
						"createdAt": "2026-08-11T01:30:00Z",
						"updatedAt": "2026-08-11T02:30:00Z"
					},
					{
						"id": "00000000-0000-4000-8000-000000000063",
						"poiMediaId": "00000000-0000-4000-8000-000000000060",
						"locale": "zh",
						"title": "封面标题",
						"altText": "封面替代文本",
						"version": 7,
						"createdById": "00000000-0000-4000-8000-000000000065",
						"updatedById": "00000000-0000-4000-8000-000000000066",
						"createdAt": "2026-08-10T23:30:00Z",
						"updatedAt": "2026-08-11T00:30:00Z"
					}
				]
			},
			{
				"id": "00000000-0000-4000-8000-000000000070",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"mediaAssetId": "00000000-0000-4000-8000-000000000071",
				"purpose": "gallery",
				"sortOrder": 3,
				"cropFocusX": 0.2,
				"cropFocusY": 0.8,
				"createdById": "00000000-0000-4000-8000-000000000074",
				"createdAt": "2026-08-10T17:30:00Z",
				"translations": [
					{
						"id": "00000000-0000-4000-8000-000000000072",
						"poiMediaId": "00000000-0000-4000-8000-000000000070",
						"locale": "en",
						"title": "Gallery title",
						"altText": "Gallery alt",
						"version": 4,
						"createdById": "00000000-0000-4000-8000-000000000077",
						"updatedById": "00000000-0000-4000-8000-000000000078",
						"createdAt": "2026-08-10T20:30:00Z",
						"updatedAt": "2026-08-10T21:30:00Z"
					},
					{
						"id": "00000000-0000-4000-8000-000000000073",
						"poiMediaId": "00000000-0000-4000-8000-000000000070",
						"locale": "zh",
						"title": "图库标题",
						"altText": "图库替代文本",
						"version": 5,
						"createdById": "00000000-0000-4000-8000-000000000075",
						"updatedById": "00000000-0000-4000-8000-000000000076",
						"createdAt": "2026-08-10T18:30:00Z",
						"updatedAt": "2026-08-10T19:30:00Z"
					}
				]
			}
		],
		"facilities": [
			{
				"id": "00000000-0000-4000-8000-000000000083",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"facilityId": "00000000-0000-4000-8000-000000000084",
				"sortOrder": 1,
				"createdById": "00000000-0000-4000-8000-000000000085",
				"createdAt": "2026-08-11T04:30:00Z"
			},
			{
				"id": "00000000-0000-4000-8000-000000000080",
				"poiId": "00000000-0000-4000-8000-000000000001",
				"facilityId": "00000000-0000-4000-8000-000000000081",
				"sortOrder": 2,
				"createdById": "00000000-0000-4000-8000-000000000082",
				"createdAt": "2026-08-11T03:30:00Z"
			}
		],
		"embassy": {
			"id": "00000000-0000-4000-8000-000000000090",
			"poiId": "00000000-0000-4000-8000-000000000001",
			"countryCode": "US",
			"missionType": "embassy",
			"phone": "+1 202 555 0100",
			"emergencyPhone": "+1 202 555 0199",
			"website": "https://embassy.example",
			"email": "consular@example.com",
			"consularHours": "09:00-12:00",
			"visaService": true,
			"visaAppointmentUrl": "https://embassy.example/visa",
			"createdById": "00000000-0000-4000-8000-000000000091",
			"updatedById": "00000000-0000-4000-8000-000000000092",
			"createdAt": "2026-08-11T05:30:00Z",
			"updatedAt": "2026-08-11T06:30:00Z"
		}
	}`
	var compactGolden bytes.Buffer
	if err := json.Compact(&compactGolden, []byte(golden)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, compactGolden.Bytes()) {
		t.Fatalf("snapshot differs from independent golden\nwant=%s\ngot=%s", compactGolden.Bytes(), a)
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
