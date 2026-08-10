package poi

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var testPublicationMediaID = uuid.MustParse("70000000-0000-5000-8000-000000000001")

func TestRequiredLocalesAreTheExactPublicationSet(t *testing.T) {
	t.Parallel()

	want := []Locale{"en", "zh", "zh-TW", "ja", "ko", "vi", "th", "ms", "fr", "it", "id", "ru", "pt"}
	if got := RequiredLocales[:]; !reflect.DeepEqual(got, want) {
		t.Fatalf("RequiredLocales = %#v, want %#v", got, want)
	}
}

func TestPublicationIdempotencyKeyLimitCountsUnicodeCharacters(t *testing.T) {
	if err := validatePublicationActionInput(uuid.New(), 1, strings.Repeat("界", 200)); err != nil {
		t.Fatalf("200-character Unicode key error = %v", err)
	}
	err := validatePublicationActionInput(uuid.New(), 1, strings.Repeat("界", 201))
	assertDomainError(t, err, CodeFieldInvalid, "idempotencyKey")
}

func TestPublishReturnsEveryMissingFieldInStablePolicyOrder(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	tx.city = ReferenceState{}
	tx.pois[testPOIID] = POI{
		ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant,
		Status: StatusDraft, Version: 1,
	}
	service := newPublicationTestService(tx)

	_, err := service.Publish(context.Background(), testActor(), PublishCommand{
		POIID: testPOIID, ExpectedVersion: 1, IdempotencyKey: "publish-missing-fields",
	})
	var validationErr *PublicationValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Publish() error = %v, want *PublicationValidationError", err)
	}

	want := []PublicationFieldError{
		{Field: "cityId", Code: "reference_invalid"},
		{Field: "location", Code: "required"},
		{Field: "translations.en.name", Code: "required"},
		{Field: "translations.en.description", Code: "required"},
		{Field: "translations.en.address", Code: "required"},
		{Field: "translations.en.seoTitle", Code: "required"},
		{Field: "translations.en.seoDescription", Code: "required"},
		{Field: "translations.zh.name", Code: "required"},
		{Field: "translations.zh.description", Code: "required"},
		{Field: "translations.zh.address", Code: "required"},
		{Field: "translations.zh.seoTitle", Code: "required"},
		{Field: "translations.zh.seoDescription", Code: "required"},
		{Field: "translations.zh-TW.name", Code: "required"},
		{Field: "translations.zh-TW.description", Code: "required"},
		{Field: "translations.zh-TW.address", Code: "required"},
		{Field: "translations.zh-TW.seoTitle", Code: "required"},
		{Field: "translations.zh-TW.seoDescription", Code: "required"},
		{Field: "translations.ja.name", Code: "required"},
		{Field: "translations.ja.description", Code: "required"},
		{Field: "translations.ja.address", Code: "required"},
		{Field: "translations.ja.seoTitle", Code: "required"},
		{Field: "translations.ja.seoDescription", Code: "required"},
		{Field: "translations.ko.name", Code: "required"},
		{Field: "translations.ko.description", Code: "required"},
		{Field: "translations.ko.address", Code: "required"},
		{Field: "translations.ko.seoTitle", Code: "required"},
		{Field: "translations.ko.seoDescription", Code: "required"},
		{Field: "translations.vi.name", Code: "required"},
		{Field: "translations.vi.description", Code: "required"},
		{Field: "translations.vi.address", Code: "required"},
		{Field: "translations.vi.seoTitle", Code: "required"},
		{Field: "translations.vi.seoDescription", Code: "required"},
		{Field: "translations.th.name", Code: "required"},
		{Field: "translations.th.description", Code: "required"},
		{Field: "translations.th.address", Code: "required"},
		{Field: "translations.th.seoTitle", Code: "required"},
		{Field: "translations.th.seoDescription", Code: "required"},
		{Field: "translations.ms.name", Code: "required"},
		{Field: "translations.ms.description", Code: "required"},
		{Field: "translations.ms.address", Code: "required"},
		{Field: "translations.ms.seoTitle", Code: "required"},
		{Field: "translations.ms.seoDescription", Code: "required"},
		{Field: "translations.fr.name", Code: "required"},
		{Field: "translations.fr.description", Code: "required"},
		{Field: "translations.fr.address", Code: "required"},
		{Field: "translations.fr.seoTitle", Code: "required"},
		{Field: "translations.fr.seoDescription", Code: "required"},
		{Field: "translations.it.name", Code: "required"},
		{Field: "translations.it.description", Code: "required"},
		{Field: "translations.it.address", Code: "required"},
		{Field: "translations.it.seoTitle", Code: "required"},
		{Field: "translations.it.seoDescription", Code: "required"},
		{Field: "translations.id.name", Code: "required"},
		{Field: "translations.id.description", Code: "required"},
		{Field: "translations.id.address", Code: "required"},
		{Field: "translations.id.seoTitle", Code: "required"},
		{Field: "translations.id.seoDescription", Code: "required"},
		{Field: "translations.ru.name", Code: "required"},
		{Field: "translations.ru.description", Code: "required"},
		{Field: "translations.ru.address", Code: "required"},
		{Field: "translations.ru.seoTitle", Code: "required"},
		{Field: "translations.ru.seoDescription", Code: "required"},
		{Field: "translations.pt.name", Code: "required"},
		{Field: "translations.pt.description", Code: "required"},
		{Field: "translations.pt.address", Code: "required"},
		{Field: "translations.pt.seoTitle", Code: "required"},
		{Field: "translations.pt.seoDescription", Code: "required"},
		{Field: "media.cover", Code: "required"},
		{Field: "cuisineId", Code: "required"},
	}
	if !reflect.DeepEqual(validationErr.Fields, want) {
		gotJSON, _ := json.MarshalIndent(validationErr.Fields, "", "  ")
		wantJSON, _ := json.MarshalIndent(want, "", "  ")
		t.Fatalf("field errors are not complete/stable\ngot:  %s\nwant: %s", gotJSON, wantJSON)
	}
	if len(tx.publications) != 0 || len(tx.statusLogs) != 0 || len(tx.audits) != 0 || len(tx.outbox) != 0 {
		t.Fatalf("rejected publication changed state: publications=%d status=%d audit=%d outbox=%d", len(tx.publications), len(tx.statusLogs), len(tx.audits), len(tx.outbox))
	}
}

func TestPublishRequiresCoverAltTextForEveryLocale(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	value.Media[0].Translations = nil
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)

	_, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "publish-missing-alt"})
	var validationErr *PublicationValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Publish() error = %v, want *PublicationValidationError", err)
	}
	want := []PublicationFieldError{
		{Field: "media.cover.altText.en", Code: "required"},
		{Field: "media.cover.altText.zh", Code: "required"},
		{Field: "media.cover.altText.zh-TW", Code: "required"},
		{Field: "media.cover.altText.ja", Code: "required"},
		{Field: "media.cover.altText.ko", Code: "required"},
		{Field: "media.cover.altText.vi", Code: "required"},
		{Field: "media.cover.altText.th", Code: "required"},
		{Field: "media.cover.altText.ms", Code: "required"},
		{Field: "media.cover.altText.fr", Code: "required"},
		{Field: "media.cover.altText.it", Code: "required"},
		{Field: "media.cover.altText.id", Code: "required"},
		{Field: "media.cover.altText.ru", Code: "required"},
		{Field: "media.cover.altText.pt", Code: "required"},
	}
	if !reflect.DeepEqual(validationErr.Fields, want) {
		t.Fatalf("cover alt errors = %#v, want %#v", validationErr.Fields, want)
	}
}

func TestPublishRejectsExistingButUnpublishableMedia(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state MediaReferenceState
	}{
		{name: "rights pending", state: MediaReferenceState{Exists: true, PublicationStatus: "public", RightsStatus: "pending", ProcessingStatus: "ready"}},
		{name: "asset private", state: MediaReferenceState{Exists: true, PublicationStatus: "private", RightsStatus: "cleared", ProcessingStatus: "ready"}},
		{name: "processing pending", state: MediaReferenceState{Exists: true, PublicationStatus: "public", RightsStatus: "cleared", ProcessingStatus: "pending"}},
		{name: "asset deleted", state: MediaReferenceState{Exists: true, Deleted: true, PublicationStatus: "public", RightsStatus: "cleared", ProcessingStatus: "ready"}},
	}
	for _, testCase := range tests {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			tx := newPublicationMemoryTx()
			value := completeRestaurantPOI()
			tx.pois[value.ID] = value
			tx.media[testPublicationMediaID] = testCase.state
			_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "media-" + testCase.name})
			var validationErr *PublicationValidationError
			if !errors.As(err, &validationErr) || !containsPublicationField(validationErr.Fields, "media.cover", "not_publishable") {
				t.Fatalf("Publish() error = %#v, want media.cover not_publishable", err)
			}
		})
	}
}

func TestPublishRejectsUnapprovedOptionalTranslationThatWouldEnterSnapshot(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	value.Translations = append(value.Translations, Translation{POIID: value.ID, Locale: "en", FieldCode: "summary", Content: "draft summary", TranslationStatus: "draft"})
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()

	_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "unapproved-optional-translation"})
	var validationErr *PublicationValidationError
	if !errors.As(err, &validationErr) || !containsPublicationField(validationErr.Fields, "translations.en.summary", "not_approved") {
		t.Fatalf("Publish() error = %#v, want translations.en.summary not_approved", err)
	}
}

func TestPublishRevalidatesDictionaryStateAndTranslations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ref  DictionaryRef
		code string
	}{
		{name: "missing", ref: DictionaryRef{}, code: "reference_invalid"},
		{name: "inactive", ref: DictionaryRef{ID: testCuisineID, Kind: DictionaryCuisine, Active: false, PublicationReady: true}, code: "inactive"},
		{name: "wrong kind", ref: DictionaryRef{ID: testCuisineID, Kind: DictionaryShoppingType, Active: true, PublicationReady: true}, code: "reference_invalid"},
		{name: "translations incomplete", ref: DictionaryRef{ID: testCuisineID, Kind: DictionaryCuisine, Active: true, PublicationReady: false}, code: "translations_incomplete"},
	}
	for _, testCase := range tests {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			tx := newPublicationMemoryTx()
			value := completeRestaurantPOI()
			tx.pois[value.ID] = value
			tx.media[testPublicationMediaID] = publishableReference()
			tx.dictionaries[testCuisineID] = testCase.ref
			_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "dictionary-" + testCase.name})
			var validationErr *PublicationValidationError
			if !errors.As(err, &validationErr) || !containsPublicationField(validationErr.Fields, "cuisineId", testCase.code) {
				t.Fatalf("Publish() error = %#v, want cuisineId %s", err, testCase.code)
			}
		})
	}
}

func TestPublishRejectsHistoricInvalidCoordinatesAndUnapprovedTranslation(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	value.Location = &GeoPoint{Longitude: 181, Latitude: -91}
	value.Translations[0].TranslationStatus = "draft"
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()

	_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "historic-invalid"})
	var validationErr *PublicationValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Publish() error = %v, want *PublicationValidationError", err)
	}
	want := []PublicationFieldError{
		{Field: "location.longitude", Code: "invalid"},
		{Field: "location.latitude", Code: "invalid"},
		{Field: "translations.en.name", Code: "not_approved"},
	}
	if !reflect.DeepEqual(validationErr.Fields, want) {
		t.Fatalf("field errors = %#v, want %#v", validationErr.Fields, want)
	}
}

func TestPublishRequiresTheActiveCategoryDictionaryOrEmbassyContact(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		category Category
		mutate   func(*POI)
		field    string
	}{
		{name: "attraction subtype", category: CategoryAttraction, mutate: func(value *POI) { value.SubTypeID = nil }, field: "subTypeId"},
		{name: "restaurant cuisine", category: CategoryRestaurant, mutate: func(value *POI) { value.CuisineID = nil }, field: "cuisineId"},
		{name: "museum subtype", category: CategoryMuseum, mutate: func(value *POI) { value.SubTypeID = nil }, field: "subTypeId"},
		{name: "shopping type", category: CategoryShopping, mutate: func(value *POI) { value.ShoppingID = nil }, field: "shoppingTypeId"},
		{name: "experience category", category: CategoryExperience, mutate: func(value *POI) { value.ExperienceID = nil }, field: "experienceCategoryId"},
		{name: "embassy extension", category: CategoryEmbassy, mutate: func(value *POI) { value.Embassy = nil }, field: "embassy"},
		{name: "embassy contact", category: CategoryEmbassy, mutate: func(value *POI) {
			value.Embassy.Phone, value.Embassy.EmergencyPhone, value.Embassy.Website, value.Embassy.Email = "", "", "", ""
		}, field: "embassy.contact"},
	}

	for _, testCase := range tests {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			tx := newPublicationMemoryTx()
			value := completePOIForCategory(testCase.category)
			testCase.mutate(&value)
			tx.pois[value.ID] = value
			tx.media[testPublicationMediaID] = publishableReference()
			_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "publish-category-" + testCase.name})
			var validationErr *PublicationValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("Publish() error = %v, want *PublicationValidationError", err)
			}
			if !containsPublicationField(validationErr.Fields, testCase.field, "required") {
				t.Fatalf("field errors = %#v, want required %q", validationErr.Fields, testCase.field)
			}
		})
	}
}

func TestPublishAggregatesHistoricInvalidEmbassyDetailsInStableOrder(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completePOIForCategory(CategoryEmbassy)
	value.Embassy.CountryCode = "usa"
	value.Embassy.MissionType = "office"
	value.Embassy.Phone = "755-1234"
	value.Embassy.EmergencyPhone = "+01234567"
	value.Embassy.Email = "not-an-email"
	value.Embassy.Website = "ftp://example.com"
	value.Embassy.VisaAppointmentURL = "://bad"
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()

	_, err := newPublicationTestService(tx).Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "historic-invalid-embassy"})
	var validationErr *PublicationValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Publish() error = %v, want *PublicationValidationError", err)
	}
	want := []PublicationFieldError{
		{Field: "embassy.countryCode", Code: "invalid"},
		{Field: "embassy.missionType", Code: "invalid"},
		{Field: "embassy.phone", Code: "invalid"},
		{Field: "embassy.emergencyPhone", Code: "invalid"},
		{Field: "embassy.email", Code: "invalid"},
		{Field: "embassy.website", Code: "invalid"},
		{Field: "embassy.visaAppointmentUrl", Code: "invalid"},
		{Field: "embassy.contact", Code: "required"},
	}
	if !reflect.DeepEqual(validationErr.Fields, want) {
		t.Fatalf("embassy publication errors = %#v, want %#v", validationErr.Fields, want)
	}
	assertPublicationSideEffectCounts(t, tx, 0)
}

func TestSnapshotV1ContainsOnlyTheActiveCategoryProjection(t *testing.T) {
	t.Parallel()

	value := completeRestaurantPOI()
	value.OpeningPeriods = []OpeningPeriod{{Weekday: 1, OpensAt: testTimeOfDay(9, 5), ClosesAt: testTimeOfDay(17, 45)}}
	snapshot, err := NewSnapshotV1(value)
	if err != nil {
		t.Fatalf("NewSnapshotV1() error = %v", err)
	}
	if snapshot.SchemaVersion != 1 || snapshot.POIID != value.ID || snapshot.Category != CategoryRestaurant {
		t.Fatalf("snapshot identity = %#v", snapshot)
	}
	if snapshot.Restaurant == nil || snapshot.Restaurant.CuisineID != testCuisineID {
		t.Fatalf("restaurant projection = %#v", snapshot.Restaurant)
	}
	if len(snapshot.OpeningPeriods) != 1 || snapshot.OpeningPeriods[0].OpensAt != "09:05" || snapshot.OpeningPeriods[0].ClosesAt != "17:45" {
		t.Fatalf("snapshot opening format = %#v, want Public HH:MM", snapshot.OpeningPeriods)
	}

	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &object); err != nil {
		t.Fatal(err)
	}
	for _, absent := range []string{"attraction", "museum", "shopping", "experience", "embassy"} {
		if _, exists := object[absent]; exists {
			t.Fatalf("inactive category key %q leaked into snapshot: %s", absent, encoded)
		}
	}
	if _, exists := object["restaurant"]; !exists {
		t.Fatalf("active restaurant projection missing: %s", encoded)
	}
	if _, exists := object["phoneNormalized"]; exists {
		t.Fatalf("private normalized phone leaked into snapshot: %s", encoded)
	}
}

func TestValidateSnapshotV1RejectsMetadataAndProjectionCorruption(t *testing.T) {
	value := completePOIForCategory(CategoryRestaurant)
	snapshot, err := NewSnapshotV1(value)
	if err != nil {
		t.Fatalf("NewSnapshotV1() error = %v", err)
	}
	metadata := SnapshotV1Metadata{
		POIID: value.ID, SourcePOIVersion: value.Version, CityID: value.CityID,
		Category: value.Category, Location: value.Location, SortOrder: value.SortOrder,
	}
	if err := ValidateSnapshotV1(snapshot, metadata); err != nil {
		t.Fatalf("ValidateSnapshotV1(valid) error = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*SnapshotV1)
	}{
		{name: "schema", mutate: func(value *SnapshotV1) { value.SchemaVersion++ }},
		{name: "poi identity", mutate: func(value *SnapshotV1) { value.POIID = uuid.New() }},
		{name: "city", mutate: func(value *SnapshotV1) { value.CityID = uuid.New() }},
		{name: "category", mutate: func(value *SnapshotV1) { value.Category = CategoryAttraction }},
		{name: "version", mutate: func(value *SnapshotV1) { value.Version++ }},
		{name: "longitude", mutate: func(value *SnapshotV1) { value.Location.Longitude-- }},
		{name: "latitude", mutate: func(value *SnapshotV1) { value.Location.Latitude-- }},
		{name: "sort order", mutate: func(value *SnapshotV1) { value.SortOrder++ }},
		{name: "multiple projections", mutate: func(value *SnapshotV1) { value.Attraction = &SnapshotAttraction{TypeID: uuid.New()} }},
		{name: "missing projection", mutate: func(value *SnapshotV1) { value.Restaurant = nil }},
		{name: "missing projection dictionary id", mutate: func(value *SnapshotV1) { value.Restaurant = &SnapshotRestaurant{} }},
		{name: "invalid projection structure", mutate: func(value *SnapshotV1) {
			invalid := int16(9)
			value.Restaurant.PriceRange = &invalid
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			corrupt := snapshot
			if snapshot.Restaurant != nil {
				restaurant := *snapshot.Restaurant
				corrupt.Restaurant = &restaurant
			}
			test.mutate(&corrupt)
			if err := ValidateSnapshotV1(corrupt, metadata); err == nil {
				t.Fatal("ValidateSnapshotV1(corrupt) error = nil")
			}
		})
	}
}

func TestPublishAndOfflineReplayTheSameActionWithoutDuplicateSideEffects(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)
	command := PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "publish-replay"}

	first, err := service.Publish(context.Background(), testActor(), command)
	if err != nil {
		t.Fatalf("first Publish() error = %v", err)
	}
	replayed, err := service.Publish(context.Background(), testActor(), command)
	if err != nil {
		t.Fatalf("replayed Publish() error = %v", err)
	}
	if first.ID != replayed.ID || first.PublicationNumber != 1 || first.Status != PublicationOnline || first.SourcePOIVersion != 1 {
		t.Fatalf("publish results = first %#v, replay %#v", first, replayed)
	}
	publishedPOI := tx.pois[value.ID]
	if publishedPOI.Status != StatusOnline || publishedPOI.Version != 2 || publishedPOI.CurrentPublicationID == nil || *publishedPOI.CurrentPublicationID != first.ID {
		t.Fatalf("published POI = %#v", publishedPOI)
	}
	assertPublicationSideEffectCounts(t, tx, 1)

	firstOffline, err := service.Offline(context.Background(), testActor(), value.ID, 2, "offline-replay")
	if err != nil {
		t.Fatalf("first Offline() error = %v", err)
	}
	replayedOffline, err := service.Offline(context.Background(), testActor(), value.ID, 2, "offline-replay")
	if err != nil {
		t.Fatalf("replayed Offline() error = %v", err)
	}
	if !reflect.DeepEqual(firstOffline, replayedOffline) {
		t.Fatalf("offline replay result differs\nfirst:  %#v\nreplay: %#v", firstOffline, replayedOffline)
	}
	if len(tx.publications) != 2 {
		t.Fatalf("publications = %d, want online plus immutable offline version", len(tx.publications))
	}
	offline := tx.publications[1]
	if offline.PublicationNumber != 2 || offline.Status != PublicationOffline || offline.SourcePOIVersion != 2 {
		t.Fatalf("offline publication = %#v", offline)
	}
	offlinePOI := tx.pois[value.ID]
	if offlinePOI.Status != StatusOffline || offlinePOI.Version != 3 || offlinePOI.CurrentPublicationID == nil || *offlinePOI.CurrentPublicationID != offline.ID {
		t.Fatalf("offline POI = %#v", offlinePOI)
	}
	assertPublicationSideEffectCounts(t, tx, 2)
	if tx.statusLogs[0].Action != StatusActionPublished || tx.statusLogs[1].Action != StatusActionOfflined {
		t.Fatalf("status actions = %#v", tx.statusLogs)
	}
	if tx.outbox[0].Kind != "content.poi.published" || tx.outbox[1].Kind != "content.poi.offlined" {
		t.Fatalf("outbox events = %#v", tx.outbox)
	}
}

func TestPublicationReplayWinsOverLaterDeletion(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)
	publish := PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "publish-before-delete"}

	first, err := service.Publish(context.Background(), testActor(), publish)
	if err != nil {
		t.Fatalf("first Publish() error = %v", err)
	}
	deleted := tx.pois[value.ID]
	deletedAt := testNow.Add(time.Hour)
	deleted.DeletedAt = &deletedAt
	deleted.Version = 99
	tx.pois[value.ID] = deleted

	replayed, err := service.Publish(context.Background(), testActor(), publish)
	if err != nil {
		t.Fatalf("Publish() replay after deletion error = %v", err)
	}
	if replayed.ID != first.ID {
		t.Fatalf("replayed publication ID = %s, want %s", replayed.ID, first.ID)
	}
	assertPublicationSideEffectCounts(t, tx, 1)
}

func TestOfflineReplayWinsOverLaterDeletion(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)
	if _, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: "publish-for-offline-delete"}); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	first, err := service.Offline(context.Background(), testActor(), value.ID, 2, "offline-before-delete")
	if err != nil {
		t.Fatalf("first Offline() error = %v", err)
	}
	deleted := tx.pois[value.ID]
	deletedAt := testNow.Add(time.Hour)
	deleted.DeletedAt = &deletedAt
	deleted.Version = 99
	tx.pois[value.ID] = deleted

	replayed, err := service.Offline(context.Background(), testActor(), value.ID, 2, "offline-before-delete")
	if err != nil {
		t.Fatalf("Offline() replay after deletion error = %v", err)
	}
	if !reflect.DeepEqual(first, replayed) {
		t.Fatalf("offline replay after deletion differs\nfirst:  %#v\nreplay: %#v", first, replayed)
	}
	assertPublicationSideEffectCounts(t, tx, 2)
}

func TestIdempotencyBindingPrecedesTargetLookup(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)
	key := "binding-before-target-lookup"
	if _, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: key}); err != nil {
		t.Fatal(err)
	}

	missing := uuid.MustParse("90000000-0000-5000-8000-000000000099")
	_, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: missing, ExpectedVersion: 1, IdempotencyKey: key})
	assertDomainError(t, err, CodeIdempotencyConflict, "idempotencyKey")
}

func TestPublicationIdempotencyKeyIsBoundToActionPOIAndExpectedVersion(t *testing.T) {
	t.Parallel()

	tx := newPublicationMemoryTx()
	value := completeRestaurantPOI()
	tx.pois[value.ID] = value
	tx.media[testPublicationMediaID] = publishableReference()
	service := newPublicationTestService(tx)
	key := "publish-payload-binding"
	if _, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 1, IdempotencyKey: key}); err != nil {
		t.Fatalf("initial Publish() error = %v", err)
	}

	for _, testCase := range []struct {
		name string
		run  func() error
	}{
		{name: "different expected version", run: func() error {
			_, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: value.ID, ExpectedVersion: 2, IdempotencyKey: key})
			return err
		}},
		{name: "different action", run: func() error {
			_, err := service.Offline(context.Background(), testActor(), value.ID, 2, key)
			return err
		}},
		{name: "different POI", run: func() error {
			otherID := uuid.MustParse("90000000-0000-5000-8000-000000000002")
			other := completeRestaurantPOI()
			other.ID = otherID
			tx.pois[otherID] = other
			_, err := service.Publish(context.Background(), testActor(), PublishCommand{POIID: otherID, ExpectedVersion: 1, IdempotencyKey: key})
			return err
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.run()
			assertDomainError(t, err, CodeIdempotencyConflict, "idempotencyKey")
		})
	}
	assertPublicationSideEffectCounts(t, tx, 1)
}

func completeRestaurantPOI() POI {
	return completePOIForCategory(CategoryRestaurant)
}

func completePOIForCategory(category Category) POI {
	value := POI{
		ID: testPOIID, CityID: testCityID, Category: category, Status: StatusDraft, Version: 1,
		Location: &GeoPoint{Longitude: 114.0579, Latitude: 22.5431}, SortOrder: 12,
		Translations: completePublicationTranslations(), Media: []MediaLink{{
			ID: uuid.MustParse("71000000-0000-5000-8000-000000000001"), POIID: testPOIID,
			MediaAssetID: testPublicationMediaID, Purpose: "cover", Translations: completeCoverTranslations(),
		}},
	}
	switch category {
	case CategoryAttraction:
		value.SubTypeID = id(testTypeID)
	case CategoryRestaurant:
		value.CuisineID = id(testCuisineID)
	case CategoryMuseum:
		value.SubTypeID = id(testTypeID)
	case CategoryShopping:
		value.ShoppingID = id(testShoppingID)
	case CategoryExperience:
		value.ExperienceID = id(testExperienceID)
	case CategoryEmbassy:
		value.Embassy = &Embassy{POIID: testPOIID, CountryCode: "US", MissionType: "embassy", Email: "consular@example.com"}
	}
	return value
}

func completePublicationTranslations() []Translation {
	fields := []string{"name", "description", "address", "seo_title", "seo_description"}
	values := make([]Translation, 0, len(RequiredLocales)*len(fields))
	for _, locale := range RequiredLocales {
		for _, field := range fields {
			values = append(values, Translation{POIID: testPOIID, Locale: string(locale), FieldCode: field, Content: string(locale) + " " + field, TranslationStatus: "approved"})
		}
	}
	return values
}

func completeCoverTranslations() []MediaTranslation {
	values := make([]MediaTranslation, 0, len(RequiredLocales))
	for _, locale := range RequiredLocales {
		values = append(values, MediaTranslation{Locale: string(locale), AltText: string(locale) + " cover"})
	}
	return values
}

func publishableReference() MediaReferenceState {
	return MediaReferenceState{Exists: true, PublicationStatus: "public", RightsStatus: "cleared", ProcessingStatus: "ready"}
}

func containsPublicationField(values []PublicationFieldError, field, code string) bool {
	for _, value := range values {
		if value.Field == field && value.Code == code {
			return true
		}
	}
	return false
}

func assertPublicationSideEffectCounts(t *testing.T, tx *publicationMemoryTx, want int) {
	t.Helper()
	if len(tx.publications) != want || len(tx.statusLogs) != want || len(tx.audits) != want || len(tx.outbox) != want {
		t.Fatalf("side effects = publications:%d status:%d audit:%d outbox:%d, want %d each", len(tx.publications), len(tx.statusLogs), len(tx.audits), len(tx.outbox), want)
	}
}

func newPublicationTestService(tx *publicationMemoryTx) *Service {
	return NewService(&publicationMemoryStore{memoryStore: &memoryStore{tx: tx.memoryTx}, tx: tx}, func() uuid.UUID {
		return uuid.New()
	}, func() time.Time {
		return testNow
	}, func(context.Context) RequestMetadata {
		return RequestMetadata{RequestID: "req-publication-test"}
	})
}

type publicationMemoryStore struct {
	*memoryStore
	tx *publicationMemoryTx
}

func (s *publicationMemoryStore) InTx(ctx context.Context, fn func(context.Context, TxStore) error) error {
	return fn(ctx, s.tx)
}

type publicationMemoryTx struct {
	*memoryTx
	publications []Publication
}

func newPublicationMemoryTx() *publicationMemoryTx {
	tx := newMemoryTx()
	tx.city.Status = "online"
	for id, ref := range tx.dictionaries {
		ref.PublicationReady = true
		tx.dictionaries[id] = ref
	}
	return &publicationMemoryTx{memoryTx: tx}
}

func (tx *publicationMemoryTx) FindPublicationByID(_ context.Context, id uuid.UUID) (Publication, error) {
	for _, publication := range tx.publications {
		if publication.ID == id {
			return publication, nil
		}
	}
	return Publication{}, &DomainError{Code: CodeReferenceNotFound, Field: "currentPublicationId", Detail: id.String()}
}

func (tx *publicationMemoryTx) LockPOIForPublication(ctx context.Context, id uuid.UUID) (POI, error) {
	return tx.GetPOI(ctx, id)
}

func (tx *publicationMemoryTx) FindPublicationByIdempotencyKey(_ context.Context, key string) (Publication, bool, error) {
	for _, publication := range tx.publications {
		if publication.IdempotencyKey == key {
			return publication, true, nil
		}
	}
	return Publication{}, false, nil
}

func (tx *publicationMemoryTx) NextPublicationNumber(_ context.Context, poiID uuid.UUID) (int64, error) {
	var number int64
	for _, publication := range tx.publications {
		if publication.POIID == poiID && publication.PublicationNumber > number {
			number = publication.PublicationNumber
		}
	}
	return number + 1, nil
}

func (tx *publicationMemoryTx) InsertPublication(_ context.Context, publication Publication) error {
	for _, existing := range tx.publications {
		if existing.IdempotencyKey == publication.IdempotencyKey {
			return errors.New("duplicate idempotency key")
		}
	}
	tx.publications = append(tx.publications, publication)
	return nil
}
