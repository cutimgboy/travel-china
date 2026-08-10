package poi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateDraftAcceptsExactlyTheSixPOICategories(t *testing.T) {
	t.Parallel()

	categories := []Category{
		CategoryAttraction,
		CategoryRestaurant,
		CategoryMuseum,
		CategoryShopping,
		CategoryExperience,
		CategoryEmbassy,
	}
	for _, category := range categories {
		category := category
		t.Run(string(category), func(t *testing.T) {
			t.Parallel()
			tx := newMemoryTx()
			service := newTestService(tx)
			cmd := CreateDraft{
				CityID:    testCityID,
				Category:  category,
				Location:  &GeoPoint{Longitude: 114.0579, Latitude: 22.5431},
				PriceCNY:  money(12880),
				SortOrder: 10,
			}
			switch category {
			case CategoryAttraction:
				cmd.RecommendedDurationMinutes = int32Value(90)
			case CategoryShopping:
				cmd.ShoppingID = id(testShoppingID)
				cmd.RepresentativeBrands = []string{"Local Brand", "Global Brand"}
				cmd.HasDiningArea = boolValue(true)
				cmd.HasParking = boolValue(false)
			case CategoryExperience:
				cmd.ExperienceID = id(testExperienceID)
				cmd.DurationMinutes = int32Value(120)
			}
			created, err := service.CreateDraft(context.Background(), testActor(), cmd)
			if err != nil {
				t.Fatalf("CreateDraft(%q) error = %v", category, err)
			}
			if created.Category != category {
				t.Fatalf("Category = %q, want %q", created.Category, category)
			}
			if created.Status != StatusDraft || created.Version != 1 {
				t.Fatalf("created state = (%q, %d), want (%q, 1)", created.Status, created.Version, StatusDraft)
			}
			if created.RatingTenths != 0 || created.ReviewCount != 0 || created.CashbackBasisPoints != 0 {
				t.Fatalf("derived values = (%d, %d, %d), want zeroes", created.RatingTenths, created.ReviewCount, created.CashbackBasisPoints)
			}
			switch category {
			case CategoryAttraction:
				if created.RecommendedDurationMinutes == nil || *created.RecommendedDurationMinutes != 90 {
					t.Fatalf("RecommendedDurationMinutes = %v, want 90", created.RecommendedDurationMinutes)
				}
			case CategoryShopping:
				if len(created.RepresentativeBrands) != 2 || created.HasDiningArea == nil || !*created.HasDiningArea || created.HasParking == nil || *created.HasParking {
					t.Fatalf("shopping fields = (%v, %v, %v), want both brands/true/false", created.RepresentativeBrands, created.HasDiningArea, created.HasParking)
				}
			case CategoryExperience:
				if created.DurationMinutes == nil || *created.DurationMinutes != 120 {
					t.Fatalf("DurationMinutes = %v, want 120", created.DurationMinutes)
				}
			}
		})
	}
}

func TestCreateAndUpdateDraftRejectLocalizedFieldsFromAnotherCategory(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name      string
		category  Category
		fieldCode string
	}{
		{name: "attraction rejects museum field", category: CategoryAttraction, fieldCode: "free_policy"},
		{name: "museum rejects attraction field", category: CategoryMuseum, fieldCode: "tips"},
		{name: "restaurant rejects attraction field", category: CategoryRestaurant, fieldCode: "best_time_to_visit"},
		{name: "shopping rejects museum field", category: CategoryShopping, fieldCode: "collection_highlights"},
	} {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cmd := CreateDraft{
				CityID:       testCityID,
				Category:     testCase.category,
				Translations: []TranslationInput{{Locale: "en", FieldCode: testCase.fieldCode, Content: "not applicable"}},
			}
			service := newTestService(newMemoryTx())
			_, createErr := service.CreateDraft(context.Background(), testActor(), cmd)
			assertDomainError(t, createErr, CodeFieldNotApplicable, "translations.fieldCode")
			_, updateErr := service.UpdateDraft(context.Background(), testActor(), uuid.New(), 1, UpdateDraft(cmd))
			assertDomainError(t, updateErr, CodeFieldNotApplicable, "translations.fieldCode")
		})
	}
}

func TestCreateAndUpdateDraftRejectNegativeSortOrder(t *testing.T) {
	t.Parallel()

	cmd := CreateDraft{CityID: testCityID, Category: CategoryAttraction, SortOrder: -1}
	service := newTestService(newMemoryTx())
	_, createErr := service.CreateDraft(context.Background(), testActor(), cmd)
	assertDomainError(t, createErr, CodeFieldInvalid, "sortOrder")
	_, updateErr := service.UpdateDraft(context.Background(), testActor(), uuid.New(), 1, UpdateDraft(cmd))
	assertDomainError(t, updateErr, CodeFieldInvalid, "sortOrder")
}

func TestNormalizePhone(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name        string
		input       *string
		wantDisplay *string
		wantNorm    *string
		invalid     bool
	}{
		{name: "separators", input: stringPointer("+86 (755) 1234-5678"), wantDisplay: stringPointer("+86 (755) 1234-5678"), wantNorm: stringPointer("+8675512345678")},
		{name: "trims outer ASCII whitespace", input: stringPointer("\t\n\r\v\f +1 212 555 0100 \t\n\r\v\f"), wantDisplay: stringPointer("+1 212 555 0100"), wantNorm: stringPointer("+12125550100")},
		{name: "nil", input: nil},
		{name: "empty", input: stringPointer(""), invalid: true},
		{name: "ASCII whitespace only", input: stringPointer(" \t\n\r\v\f "), invalid: true},
		{name: "non-breaking space outer whitespace", input: stringPointer("\u00a0+1 212 555 0100\u00a0"), invalid: true},
		{name: "em space outer whitespace", input: stringPointer("\u2003+1 212 555 0100\u2003"), invalid: true},
		{name: "Unicode dash", input: stringPointer("+86 755 1234‑5678"), invalid: true},
		{name: "missing international prefix", input: stringPointer("0755-12345678"), invalid: true},
		{name: "zero country code", input: stringPointer("+012345678"), invalid: true},
		{name: "repeated plus", input: stringPointer("++12125550100"), invalid: true},
		{name: "seven digits", input: stringPointer("+1234567"), invalid: true},
		{name: "sixteen digits", input: stringPointer("+1234567890123456"), invalid: true},
		{name: "letters", input: stringPointer("+86 abc"), invalid: true},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			display, normalized, err := normalizePhone(tt.input)
			if tt.invalid {
				assertDomainError(t, err, CodeFieldInvalid, "phone")
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !sameStringPointer(display, tt.wantDisplay) || !sameStringPointer(normalized, tt.wantNorm) {
				t.Fatalf("normalizePhone(%v) = (%v, %v), want (%v, %v)", tt.input, display, normalized, tt.wantDisplay, tt.wantNorm)
			}
		})
	}
}

func stringPointer(value string) *string { return &value }

func sameStringPointer(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func TestCreateDraftRejectsInvalidOpeningPeriods(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		input OpeningPeriodInput
		field string
	}{
		{name: "weekday below range", input: OpeningPeriodInput{Weekday: 0, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0)}, field: "openingPeriods.weekday"},
		{name: "weekday above range", input: OpeningPeriodInput{Weekday: 8, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0)}, field: "openingPeriods.weekday"},
		{name: "equal times", input: OpeningPeriodInput{Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(9, 0)}, field: "openingPeriods.closesAt"},
		{name: "same-day period closes earlier", input: OpeningPeriodInput{Weekday: 1, OpensAt: testTimeOfDay(20, 0), ClosesAt: testTimeOfDay(2, 0)}, field: "openingPeriods.crossesMidnight"},
		{name: "cross-midnight period closes later", input: OpeningPeriodInput{Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0), CrossesMidnight: true}, field: "openingPeriods.crossesMidnight"},
		{name: "valid until precedes valid from", input: OpeningPeriodInput{Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0), ValidFrom: timePointer(time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC)), ValidUntil: timePointer(time.Date(2026, time.August, 9, 0, 0, 0, 0, time.UTC))}, field: "openingPeriods.validUntil"},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID: testCityID, Category: CategoryRestaurant, OpeningPeriods: []OpeningPeriodInput{tt.input},
			})
			assertDomainError(t, err, CodeFieldInvalid, tt.field)
		})
	}
}

func TestCreateDraftValidatesEmbassyDetailsAndCategory(t *testing.T) {
	t.Parallel()

	valid := &EmbassyInput{CountryCode: "US", MissionType: "embassy", Email: "consular@example.com", Website: "https://example.com"}
	service := newTestService(newMemoryTx())
	_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{CityID: testCityID, Category: CategoryAttraction, Embassy: valid})
	assertDomainError(t, err, CodeFieldNotApplicable, "embassy")

	for _, tt := range []struct {
		name  string
		input EmbassyInput
		field string
	}{
		{name: "invalid country", input: EmbassyInput{CountryCode: "usa", MissionType: "embassy"}, field: "embassy.countryCode"},
		{name: "invalid mission", input: EmbassyInput{CountryCode: "US", MissionType: "office"}, field: "embassy.missionType"},
		{name: "invalid email", input: EmbassyInput{CountryCode: "US", MissionType: "embassy", Email: "not-an-email"}, field: "embassy.email"},
		{name: "invalid website", input: EmbassyInput{CountryCode: "US", MissionType: "embassy", Website: "://bad"}, field: "embassy.website"},
		{name: "invalid phone", input: EmbassyInput{CountryCode: "US", MissionType: "embassy", Phone: "755-1234"}, field: "embassy.phone"},
		{name: "invalid emergency phone", input: EmbassyInput{CountryCode: "US", MissionType: "embassy", EmergencyPhone: "+01234567"}, field: "embassy.emergencyPhone"},
		{name: "invalid visa appointment URL", input: EmbassyInput{CountryCode: "US", MissionType: "embassy", VisaAppointmentURL: "ftp://example.com"}, field: "embassy.visaAppointmentUrl"},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{CityID: testCityID, Category: CategoryEmbassy, Embassy: &tt.input})
			assertDomainError(t, err, CodeFieldInvalid, tt.field)
		})
	}
}

func TestCreateDraftValidatesLocalizedMediaText(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name         string
		translations []MediaTranslationInput
		field        string
	}{
		{name: "invalid locale", translations: []MediaTranslationInput{{Locale: "es", AltText: "cover"}}, field: "media.translations.locale"},
		{name: "blank alt text", translations: []MediaTranslationInput{{Locale: "en"}}, field: "media.translations.altText"},
		{name: "long title", translations: []MediaTranslationInput{{Locale: "en", Title: strings.Repeat("a", 301), AltText: "cover"}}, field: "media.translations.title"},
		{name: "long alt text", translations: []MediaTranslationInput{{Locale: "en", AltText: strings.Repeat("a", 501)}}, field: "media.translations.altText"},
		{name: "duplicate locale", translations: []MediaTranslationInput{{Locale: "en", AltText: "cover"}, {Locale: "en", AltText: "second"}}, field: "media.translations"},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID: testCityID, Category: CategoryShopping,
				Media: []MediaInput{{MediaAssetID: uuid.New(), Purpose: "cover", Translations: tt.translations}},
			})
			assertDomainError(t, err, CodeFieldInvalid, tt.field)
		})
	}
}

func TestCreateDraftRejectsNonPOICategories(t *testing.T) {
	t.Parallel()

	for _, category := range []Category{"hotel", "transport", "food", ""} {
		category := category
		t.Run(string(category), func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID:   testCityID,
				Category: category,
			})
			assertDomainError(t, err, CodeCategoryInvalid, "category")
		})
	}
}

func TestCreateDraftRejectsCoordinatesOutsideWGS84(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		point GeoPoint
		field string
	}{
		{name: "longitude below minimum", point: GeoPoint{Longitude: -180.0001, Latitude: 22}, field: "location.longitude"},
		{name: "longitude above maximum", point: GeoPoint{Longitude: 180.0001, Latitude: 22}, field: "location.longitude"},
		{name: "latitude below minimum", point: GeoPoint{Longitude: 114, Latitude: -90.0001}, field: "location.latitude"},
		{name: "latitude above maximum", point: GeoPoint{Longitude: 114, Latitude: 90.0001}, field: "location.latitude"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID:   testCityID,
				Category: CategoryAttraction,
				Location: &tt.point,
			})
			assertDomainError(t, err, CodeCoordinateInvalid, tt.field)
		})
	}
}

func TestCreateDraftRejectsFieldsThatDoNotApplyToTheCategory(t *testing.T) {
	t.Parallel()

	trueValue := true
	priceRange := int16(3)
	minutes := int32(60)
	tests := []struct {
		name  string
		cmd   CreateDraft
		field string
	}{
		{name: "restaurant price range on attraction", cmd: CreateDraft{Category: CategoryAttraction, PriceRange: &priceRange}, field: "priceRange"},
		{name: "halal on museum", cmd: CreateDraft{Category: CategoryMuseum, IsHalal: &trueValue}, field: "isHalal"},
		{name: "vegetarian on shopping", cmd: CreateDraft{Category: CategoryShopping, IsVegetarian: &trueValue}, field: "isVegetarian"},
		{name: "cuisine on experience", cmd: CreateDraft{Category: CategoryExperience, CuisineID: id(testCuisineID)}, field: "cuisineId"},
		{name: "shopping type on restaurant", cmd: CreateDraft{Category: CategoryRestaurant, ShoppingID: id(testShoppingID)}, field: "shoppingTypeId"},
		{name: "experience category on embassy", cmd: CreateDraft{Category: CategoryEmbassy, ExperienceID: id(testExperienceID)}, field: "experienceCategoryId"},
		{name: "sub type on restaurant", cmd: CreateDraft{Category: CategoryRestaurant, SubTypeID: id(testTypeID)}, field: "subTypeId"},
		{name: "recommended duration on museum", cmd: CreateDraft{Category: CategoryMuseum, RecommendedDurationMinutes: &minutes}, field: "recommendedDurationMinutes"},
		{name: "representative brands on attraction", cmd: CreateDraft{Category: CategoryAttraction, RepresentativeBrands: []string{"Brand"}}, field: "representativeBrands"},
		{name: "dining area on restaurant", cmd: CreateDraft{Category: CategoryRestaurant, HasDiningArea: &trueValue}, field: "hasDiningArea"},
		{name: "parking on experience", cmd: CreateDraft{Category: CategoryExperience, HasParking: &trueValue}, field: "hasParking"},
		{name: "experience duration on shopping", cmd: CreateDraft{Category: CategoryShopping, DurationMinutes: &minutes}, field: "durationMinutes"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.cmd.CityID = testCityID
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), tt.cmd)
			assertDomainError(t, err, CodeFieldNotApplicable, tt.field)
		})
	}
}

func TestCreateDraftRejectsNonPositiveDurations(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		cmd   CreateDraft
		field string
	}{
		{name: "zero recommended duration", cmd: CreateDraft{Category: CategoryAttraction, RecommendedDurationMinutes: int32Value(0)}, field: "recommendedDurationMinutes"},
		{name: "negative recommended duration", cmd: CreateDraft{Category: CategoryAttraction, RecommendedDurationMinutes: int32Value(-1)}, field: "recommendedDurationMinutes"},
		{name: "zero experience duration", cmd: CreateDraft{Category: CategoryExperience, DurationMinutes: int32Value(0)}, field: "durationMinutes"},
		{name: "negative experience duration", cmd: CreateDraft{Category: CategoryExperience, DurationMinutes: int32Value(-1)}, field: "durationMinutes"},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.cmd.CityID = testCityID
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), tt.cmd)
			assertDomainError(t, err, CodeFieldInvalid, tt.field)
		})
	}
}

func TestCreateDraftNormalizesRepresentativeBrandsAndRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	t.Run("trims distinct brands", func(t *testing.T) {
		t.Parallel()
		service := newTestService(newMemoryTx())
		created, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
			CityID:               testCityID,
			Category:             CategoryShopping,
			RepresentativeBrands: []string{"  Local Brand ", "Global Brand"},
		})
		if err != nil {
			t.Fatalf("CreateDraft() error = %v", err)
		}
		if got := created.RepresentativeBrands; len(got) != 2 || got[0] != "Local Brand" || got[1] != "Global Brand" {
			t.Fatalf("RepresentativeBrands = %#v, want trimmed values", got)
		}
	})

	for _, tt := range []struct {
		name   string
		brands []string
	}{
		{name: "blank brand", brands: []string{"Brand", " \t "}},
		{name: "duplicate after trimming", brands: []string{"Brand", " Brand "}},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID:               testCityID,
				Category:             CategoryShopping,
				RepresentativeBrands: tt.brands,
			})
			assertDomainError(t, err, CodeFieldInvalid, "representativeBrands")
		})
	}
}

func TestCreateDraftRejectsDirectWritesToDerivedFields(t *testing.T) {
	t.Parallel()

	rating := int16(45)
	reviews := int64(100)
	cashback := int32(500)
	tests := []struct {
		name  string
		cmd   CreateDraft
		field string
	}{
		{name: "rating", cmd: CreateDraft{RatingTenths: &rating}, field: "rating"},
		{name: "review count", cmd: CreateDraft{ReviewCount: &reviews}, field: "reviewCount"},
		{name: "cashback", cmd: CreateDraft{CashbackBasisPoints: &cashback}, field: "cashbackRate"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.cmd.CityID = testCityID
			tt.cmd.Category = CategoryRestaurant
			service := newTestService(newMemoryTx())
			_, err := service.CreateDraft(context.Background(), testActor(), tt.cmd)
			assertDomainError(t, err, CodeDerivedFieldReadOnly, tt.field)
		})
	}
}

func TestCreateDraftRejectsInvalidDictionaryReferences(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ref  DictionaryRef
		code string
	}{
		{
			name: "wrong dictionary kind",
			ref:  DictionaryRef{ID: testCuisineID, Kind: DictionaryFacility, Active: true},
			code: CodeDictionaryKindMismatch,
		},
		{
			name: "inactive dictionary",
			ref:  DictionaryRef{ID: testCuisineID, Kind: DictionaryCuisine, Active: false},
			code: CodeDictionaryInactive,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tx := newMemoryTx()
			tx.dictionaries[testCuisineID] = tt.ref
			service := newTestService(tx)
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID:    testCityID,
				Category:  CategoryRestaurant,
				CuisineID: id(testCuisineID),
			})
			assertDomainError(t, err, tt.code, "cuisineId")
		})
	}
}

func TestCreateDraftRejectsTypeDictionaryForAnotherCategory(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.dictionaries[testTypeID] = DictionaryRef{
		ID:       testTypeID,
		Kind:     DictionaryType,
		Category: CategoryMuseum,
		Active:   true,
	}
	service := newTestService(tx)
	_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
		CityID:    testCityID,
		Category:  CategoryAttraction,
		SubTypeID: id(testTypeID),
	})
	assertDomainError(t, err, CodeDictionaryCategoryMismatch, "subTypeId")
}

func TestCreateDraftRejectsMissingOrDeletedCity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state ReferenceState
		code  string
	}{
		{name: "missing", state: ReferenceState{}, code: CodeReferenceNotFound},
		{name: "deleted", state: ReferenceState{Exists: true, Deleted: true}, code: CodeReferenceDeleted},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tx := newMemoryTx()
			tx.city = tt.state
			service := newTestService(tx)
			_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
				CityID:   testCityID,
				Category: CategoryAttraction,
			})
			assertDomainError(t, err, tt.code, "cityId")
		})
	}
}

func money(fen MoneyCNY) *MoneyCNY { return &fen }

func id(value uuid.UUID) *uuid.UUID { return &value }

func int32Value(value int32) *int32 { return &value }

func testTimeOfDay(hour, minute int) time.Time {
	return time.Date(2000, time.January, 1, hour, minute, 0, 0, time.UTC)
}
