package poi

import (
	"context"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxMoneyCNYFen MoneyCNY = 999_999_999_999

func normalizeAndValidateCreate(cmd CreateDraft) (CreateDraft, *string, error) {
	displayPhone, normalizedPhone, err := normalizePhone(cmd.Phone)
	if err != nil {
		return cmd, nil, err
	}
	cmd.Phone = displayPhone
	validated, err := validateCreate(cmd)
	return validated, normalizedPhone, err
}

func validateCreate(cmd CreateDraft) (CreateDraft, error) {
	if !cmd.Category.valid() {
		return cmd, domainError(CodeCategoryInvalid, "category", string(cmd.Category))
	}
	if cmd.CityID == uuid.Nil {
		return cmd, domainError(CodeReferenceNotFound, "cityId", "empty")
	}
	if cmd.SortOrder < 0 {
		return cmd, domainError(CodeFieldInvalid, "sortOrder", "must be greater than or equal to zero")
	}
	if cmd.Location != nil {
		if math.IsNaN(cmd.Location.Longitude) || math.IsInf(cmd.Location.Longitude, 0) || cmd.Location.Longitude < -180 || cmd.Location.Longitude > 180 {
			return cmd, domainError(CodeCoordinateInvalid, "location.longitude", "must be within [-180,180]")
		}
		if math.IsNaN(cmd.Location.Latitude) || math.IsInf(cmd.Location.Latitude, 0) || cmd.Location.Latitude < -90 || cmd.Location.Latitude > 90 {
			return cmd, domainError(CodeCoordinateInvalid, "location.latitude", "must be within [-90,90]")
		}
	}
	if cmd.PriceCNY != nil && (*cmd.PriceCNY < 0 || *cmd.PriceCNY > maxMoneyCNYFen) {
		return cmd, domainError(CodeFieldInvalid, "priceCny", "outside numeric(12,2) range")
	}
	if cmd.PriceRange != nil && (*cmd.PriceRange < 1 || *cmd.PriceRange > 5) {
		return cmd, domainError(CodeFieldInvalid, "priceRange", "must be within [1,5]")
	}
	if cmd.RatingTenths != nil {
		return cmd, domainError(CodeDerivedFieldReadOnly, "rating", "derived")
	}
	if cmd.ReviewCount != nil {
		return cmd, domainError(CodeDerivedFieldReadOnly, "reviewCount", "derived")
	}
	if cmd.CashbackBasisPoints != nil {
		return cmd, domainError(CodeDerivedFieldReadOnly, "cashbackRate", "global read-only value")
	}
	if err := validateCategoryFields(cmd); err != nil {
		return cmd, err
	}
	brands, err := normalizeBrands(cmd.RepresentativeBrands)
	if err != nil {
		return cmd, err
	}
	cmd.RepresentativeBrands = brands
	if err := validateTranslations(cmd.Category, cmd.Translations); err != nil {
		return cmd, err
	}
	if err := validateOpeningPeriods(cmd.OpeningPeriods); err != nil {
		return cmd, err
	}
	if err := validateMedia(cmd.Media); err != nil {
		return cmd, err
	}
	if err := validateFacilities(cmd.FacilityIDs); err != nil {
		return cmd, err
	}
	if err := validateEmbassy(cmd.Category, cmd.Embassy); err != nil {
		return cmd, err
	}
	return cmd, nil
}

func normalizePhone(value *string) (display *string, normalized *string, err error) {
	if value == nil {
		return nil, nil, nil
	}
	trimmed := strings.Trim(*value, " \t\n\r\v\f")
	if trimmed == "" || len(trimmed) > 50 {
		return nil, nil, domainError(CodeFieldInvalid, "phone", "must be a valid international phone")
	}
	var digits strings.Builder
	for index := 0; index < len(trimmed); index++ {
		character := trimmed[index]
		if index == 0 {
			if character != '+' {
				return nil, nil, domainError(CodeFieldInvalid, "phone", "must start with +")
			}
			continue
		}
		if character >= '0' && character <= '9' {
			digits.WriteByte(character)
			continue
		}
		switch character {
		case ' ', '\t', '\n', '\r', '\v', '\f', '-', '.', '(', ')':
			continue
		default:
			return nil, nil, domainError(CodeFieldInvalid, "phone", "contains unsupported characters")
		}
	}
	if digits.Len() < 8 || digits.Len() > 15 || digits.String()[0] == '0' {
		return nil, nil, domainError(CodeFieldInvalid, "phone", "must contain a valid E.164 country code and subscriber number")
	}
	displayCopy, normalizedCopy := trimmed, "+"+digits.String()
	return &displayCopy, &normalizedCopy, nil
}

func validateCategoryFields(cmd CreateDraft) error {
	if cmd.SubTypeID != nil && cmd.Category != CategoryAttraction && cmd.Category != CategoryMuseum {
		return domainError(CodeFieldNotApplicable, "subTypeId", string(cmd.Category))
	}
	if cmd.CuisineID != nil && cmd.Category != CategoryRestaurant {
		return domainError(CodeFieldNotApplicable, "cuisineId", string(cmd.Category))
	}
	if cmd.ShoppingID != nil && cmd.Category != CategoryShopping {
		return domainError(CodeFieldNotApplicable, "shoppingTypeId", string(cmd.Category))
	}
	if cmd.ExperienceID != nil && cmd.Category != CategoryExperience {
		return domainError(CodeFieldNotApplicable, "experienceCategoryId", string(cmd.Category))
	}
	if cmd.Category != CategoryRestaurant {
		if cmd.PriceRange != nil {
			return domainError(CodeFieldNotApplicable, "priceRange", string(cmd.Category))
		}
		if cmd.IsHalal != nil {
			return domainError(CodeFieldNotApplicable, "isHalal", string(cmd.Category))
		}
		if cmd.IsVegetarian != nil {
			return domainError(CodeFieldNotApplicable, "isVegetarian", string(cmd.Category))
		}
	}
	if cmd.RecommendedDurationMinutes != nil {
		if cmd.Category != CategoryAttraction {
			return domainError(CodeFieldNotApplicable, "recommendedDurationMinutes", string(cmd.Category))
		}
		if *cmd.RecommendedDurationMinutes <= 0 {
			return domainError(CodeFieldInvalid, "recommendedDurationMinutes", "must be positive")
		}
	}
	if cmd.Category != CategoryShopping {
		if cmd.RepresentativeBrands != nil {
			return domainError(CodeFieldNotApplicable, "representativeBrands", string(cmd.Category))
		}
		if cmd.HasDiningArea != nil {
			return domainError(CodeFieldNotApplicable, "hasDiningArea", string(cmd.Category))
		}
		if cmd.HasParking != nil {
			return domainError(CodeFieldNotApplicable, "hasParking", string(cmd.Category))
		}
	}
	if cmd.DurationMinutes != nil {
		if cmd.Category != CategoryExperience {
			return domainError(CodeFieldNotApplicable, "durationMinutes", string(cmd.Category))
		}
		if *cmd.DurationMinutes <= 0 {
			return domainError(CodeFieldInvalid, "durationMinutes", "must be positive")
		}
	}
	return nil
}

func normalizeBrands(values []string) ([]string, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]string, len(values))
	seen := make(map[string]struct{}, len(values))
	for index, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || len([]rune(value)) > 300 {
			return nil, domainError(CodeFieldInvalid, "representativeBrands", fmt.Sprintf("item %d is empty or too long", index))
		}
		if _, exists := seen[value]; exists {
			return nil, domainError(CodeFieldInvalid, "representativeBrands", fmt.Sprintf("item %d is duplicated", index))
		}
		seen[value] = struct{}{}
		result[index] = value
	}
	return result, nil
}

func validateTranslations(category Category, values []TranslationInput) error {
	seen := make(map[string]struct{}, len(values))
	for index, value := range values {
		if !validLocale(value.Locale) {
			return domainError(CodeFieldInvalid, "translations.locale", fmt.Sprintf("item %d", index))
		}
		if !validTranslationField(value.FieldCode) {
			return domainError(CodeFieldInvalid, "translations.fieldCode", fmt.Sprintf("item %d", index))
		}
		if !translationFieldAppliesToCategory(category, value.FieldCode) {
			return domainError(CodeFieldNotApplicable, "translations.fieldCode", fmt.Sprintf("item %d field %s does not apply to %s", index, value.FieldCode, category))
		}
		if strings.TrimSpace(value.Content) == "" {
			return domainError(CodeFieldInvalid, "translations.content", fmt.Sprintf("item %d", index))
		}
		key := value.Locale + "\x00" + value.FieldCode
		if _, exists := seen[key]; exists {
			return domainError(CodeFieldInvalid, "translations", fmt.Sprintf("duplicate item %d", index))
		}
		seen[key] = struct{}{}
	}
	return nil
}

func translationFieldAppliesToCategory(category Category, fieldCode string) bool {
	switch fieldCode {
	case "best_time_to_visit", "tips":
		return category == CategoryAttraction
	case "free_policy", "collection_highlights":
		return category == CategoryMuseum
	default:
		return true
	}
}

func validateMedia(values []MediaInput) error {
	assets := make(map[uuid.UUID]struct{}, len(values))
	positions := make(map[string]struct{}, len(values))
	coverCount := 0
	for index, value := range values {
		if value.MediaAssetID == uuid.Nil {
			return domainError(CodeReferenceNotFound, "media.mediaAssetId", fmt.Sprintf("item %d", index))
		}
		if value.Purpose != "cover" && value.Purpose != "gallery" {
			return domainError(CodeFieldInvalid, "media.purpose", fmt.Sprintf("item %d", index))
		}
		if value.SortOrder < 0 {
			return domainError(CodeFieldInvalid, "media.sortOrder", fmt.Sprintf("item %d", index))
		}
		if value.CropFocusX != nil && (*value.CropFocusX < 0 || *value.CropFocusX > 1) {
			return domainError(CodeFieldInvalid, "media.cropFocusX", fmt.Sprintf("item %d", index))
		}
		if value.CropFocusY != nil && (*value.CropFocusY < 0 || *value.CropFocusY > 1) {
			return domainError(CodeFieldInvalid, "media.cropFocusY", fmt.Sprintf("item %d", index))
		}
		locales := make(map[string]struct{}, len(value.Translations))
		for translationIndex, translation := range value.Translations {
			if !validLocale(translation.Locale) {
				return domainError(CodeFieldInvalid, "media.translations.locale", fmt.Sprintf("item %d translation %d", index, translationIndex))
			}
			if len([]rune(translation.Title)) > 300 {
				return domainError(CodeFieldInvalid, "media.translations.title", fmt.Sprintf("item %d translation %d", index, translationIndex))
			}
			altTextLength := len([]rune(translation.AltText))
			if strings.TrimSpace(translation.AltText) == "" || altTextLength > 500 {
				return domainError(CodeFieldInvalid, "media.translations.altText", fmt.Sprintf("item %d translation %d", index, translationIndex))
			}
			if _, exists := locales[translation.Locale]; exists {
				return domainError(CodeFieldInvalid, "media.translations", fmt.Sprintf("duplicate locale at item %d translation %d", index, translationIndex))
			}
			locales[translation.Locale] = struct{}{}
		}
		if _, exists := assets[value.MediaAssetID]; exists {
			return domainError(CodeFieldInvalid, "media", fmt.Sprintf("duplicate asset at item %d", index))
		}
		assets[value.MediaAssetID] = struct{}{}
		position := fmt.Sprintf("%s\x00%d", value.Purpose, value.SortOrder)
		if _, exists := positions[position]; exists {
			return domainError(CodeFieldInvalid, "media", fmt.Sprintf("duplicate position at item %d", index))
		}
		positions[position] = struct{}{}
		if value.Purpose == "cover" {
			coverCount++
		}
	}
	if coverCount > 1 {
		return domainError(CodeFieldInvalid, "media", "only one cover is allowed")
	}
	return nil
}

func validateOpeningPeriods(values []OpeningPeriodInput) error {
	for index, value := range values {
		if value.Weekday < 1 || value.Weekday > 7 {
			return domainError(CodeFieldInvalid, "openingPeriods.weekday", fmt.Sprintf("item %d", index))
		}
		opensAt := timeOfDay(value.OpensAt)
		closesAt := timeOfDay(value.ClosesAt)
		if opensAt == closesAt {
			return domainError(CodeFieldInvalid, "openingPeriods.closesAt", fmt.Sprintf("item %d equals opensAt", index))
		}
		if (!value.CrossesMidnight && closesAt < opensAt) || (value.CrossesMidnight && closesAt > opensAt) {
			return domainError(CodeFieldInvalid, "openingPeriods.crossesMidnight", fmt.Sprintf("item %d is inconsistent with its times", index))
		}
		if value.ValidFrom != nil && value.ValidUntil != nil {
			fromYear, fromMonth, fromDay := value.ValidFrom.Date()
			untilYear, untilMonth, untilDay := value.ValidUntil.Date()
			from := time.Date(fromYear, fromMonth, fromDay, 0, 0, 0, 0, time.UTC)
			until := time.Date(untilYear, untilMonth, untilDay, 0, 0, 0, 0, time.UTC)
			if until.Before(from) {
				return domainError(CodeFieldInvalid, "openingPeriods.validUntil", fmt.Sprintf("item %d precedes validFrom", index))
			}
		}
	}
	return nil
}

func timeOfDay(value time.Time) time.Duration {
	return time.Duration(value.Hour())*time.Hour + time.Duration(value.Minute())*time.Minute + time.Duration(value.Second())*time.Second + time.Duration(value.Nanosecond())
}

func validateEmbassy(category Category, value *EmbassyInput) error {
	if value == nil {
		return nil
	}
	if category != CategoryEmbassy {
		return domainError(CodeFieldNotApplicable, "embassy", string(category))
	}
	issues, _ := validateEmbassyDetails(embassyDetails{
		CountryCode:        value.CountryCode,
		MissionType:        value.MissionType,
		Phone:              value.Phone,
		EmergencyPhone:     value.EmergencyPhone,
		Website:            value.Website,
		Email:              value.Email,
		VisaAppointmentURL: value.VisaAppointmentURL,
	})
	if len(issues) != 0 {
		return domainError(CodeFieldInvalid, issues[0].field, issues[0].detail)
	}
	return nil
}

type embassyDetails struct {
	CountryCode        string
	MissionType        string
	Phone              string
	EmergencyPhone     string
	Website            string
	Email              string
	VisaAppointmentURL string
}

type embassyValidationIssue struct {
	field  string
	detail string
}

// validateEmbassyDetails is shared by draft writes and publication-time
// revalidation so historic rows cannot bypass current public contact rules.
// Issues are intentionally returned in contract field order.
func validateEmbassyDetails(value embassyDetails) ([]embassyValidationIssue, bool) {
	issues := make([]embassyValidationIssue, 0, 7)
	if len(value.CountryCode) != 2 || value.CountryCode[0] < 'A' || value.CountryCode[0] > 'Z' || value.CountryCode[1] < 'A' || value.CountryCode[1] > 'Z' {
		issues = append(issues, embassyValidationIssue{"embassy.countryCode", "must be ISO 3166-1 alpha-2 uppercase"})
	}
	if value.MissionType != "embassy" && value.MissionType != "consulate" && value.MissionType != "consulate_general" {
		issues = append(issues, embassyValidationIssue{"embassy.missionType", value.MissionType})
	}

	phoneValid := validateEmbassyPhone(value.Phone)
	if strings.TrimSpace(value.Phone) != "" && !phoneValid {
		issues = append(issues, embassyValidationIssue{"embassy.phone", "must be a valid international phone"})
	}
	emergencyPhoneValid := validateEmbassyPhone(value.EmergencyPhone)
	if strings.TrimSpace(value.EmergencyPhone) != "" && !emergencyPhoneValid {
		issues = append(issues, embassyValidationIssue{"embassy.emergencyPhone", "must be a valid international phone"})
	}

	emailValid := false
	if strings.TrimSpace(value.Email) != "" {
		address, err := mail.ParseAddress(value.Email)
		emailValid = err == nil && address.Address == value.Email && len([]rune(value.Email)) <= 320
		if !emailValid {
			issues = append(issues, embassyValidationIssue{"embassy.email", value.Email})
		}
	}
	websiteValid := strings.TrimSpace(value.Website) != "" && len([]rune(value.Website)) <= 2000 && validHTTPURL(value.Website)
	if strings.TrimSpace(value.Website) != "" && !websiteValid {
		issues = append(issues, embassyValidationIssue{"embassy.website", value.Website})
	}
	if strings.TrimSpace(value.VisaAppointmentURL) != "" && (len([]rune(value.VisaAppointmentURL)) > 2000 || !validHTTPURL(value.VisaAppointmentURL)) {
		issues = append(issues, embassyValidationIssue{"embassy.visaAppointmentUrl", value.VisaAppointmentURL})
	}

	return issues, phoneValid || emergencyPhoneValid || emailValid || websiteValid
}

func validateEmbassyPhone(value string) bool {
	if strings.TrimSpace(value) == "" || len([]rune(value)) > 100 {
		return false
	}
	_, _, err := normalizePhone(&value)
	return err == nil
}

func validHTTPURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

func validateFacilities(values []uuid.UUID) error {
	seen := make(map[uuid.UUID]struct{}, len(values))
	for index, value := range values {
		if value == uuid.Nil {
			return domainError(CodeReferenceNotFound, "facilityIds", fmt.Sprintf("item %d", index))
		}
		if _, exists := seen[value]; exists {
			return domainError(CodeFieldInvalid, "facilityIds", fmt.Sprintf("duplicate item %d", index))
		}
		seen[value] = struct{}{}
	}
	return nil
}

func validLocale(value string) bool {
	for _, locale := range RequiredLocales {
		if value == string(locale) {
			return true
		}
	}
	return false
}

func validTranslationField(value string) bool {
	switch value {
	case "name", "address", "summary", "description", "opening_notes", "seo_title", "seo_description", "best_time_to_visit", "tips", "free_policy", "collection_highlights", "representative_brand":
		return true
	default:
		return false
	}
}

func (c Category) valid() bool {
	switch c {
	case CategoryAttraction, CategoryRestaurant, CategoryMuseum, CategoryShopping, CategoryExperience, CategoryEmbassy:
		return true
	default:
		return false
	}
}

func validateActor(actor Actor) error {
	if actor.ID == uuid.Nil || strings.TrimSpace(actor.Name) == "" {
		return domainError(CodeActorInvalid, "actor", "id and name are required")
	}
	return nil
}

func validateReferences(ctx context.Context, tx TxStore, cmd CreateDraft) error {
	city, err := tx.LockCity(ctx, cmd.CityID)
	if err != nil {
		return err
	}
	if !city.Exists {
		return domainError(CodeReferenceNotFound, "cityId", cmd.CityID.String())
	}
	if city.Deleted {
		return domainError(CodeReferenceDeleted, "cityId", cmd.CityID.String())
	}
	checks := []struct {
		id       *uuid.UUID
		kind     DictionaryKind
		field    string
		category Category
	}{
		{id: cmd.SubTypeID, kind: DictionaryType, field: "subTypeId", category: cmd.Category},
		{id: cmd.CuisineID, kind: DictionaryCuisine, field: "cuisineId"},
		{id: cmd.ShoppingID, kind: DictionaryShoppingType, field: "shoppingTypeId"},
		{id: cmd.ExperienceID, kind: DictionaryExperienceCategory, field: "experienceCategoryId"},
	}
	for _, check := range checks {
		if check.id == nil {
			continue
		}
		ref, err := tx.LockDictionary(ctx, check.kind, *check.id)
		if err != nil {
			return err
		}
		if ref.ID == uuid.Nil {
			return domainError(CodeReferenceNotFound, check.field, check.id.String())
		}
		if ref.Kind != check.kind {
			return domainError(CodeDictionaryKindMismatch, check.field, string(ref.Kind))
		}
		if !ref.Active {
			return domainError(CodeDictionaryInactive, check.field, check.id.String())
		}
		if check.kind == DictionaryType && ref.Category != check.category {
			return domainError(CodeDictionaryCategoryMismatch, check.field, string(ref.Category))
		}
	}
	for _, media := range cmd.Media {
		ref, err := tx.LockMedia(ctx, media.MediaAssetID)
		if err != nil {
			return err
		}
		if !ref.Exists {
			return domainError(CodeReferenceNotFound, "media.mediaAssetId", media.MediaAssetID.String())
		}
		if ref.Deleted {
			return domainError(CodeReferenceDeleted, "media.mediaAssetId", media.MediaAssetID.String())
		}
	}
	for _, facilityID := range cmd.FacilityIDs {
		ref, err := tx.LockDictionary(ctx, DictionaryFacility, facilityID)
		if err != nil {
			return err
		}
		if ref.ID == uuid.Nil {
			return domainError(CodeReferenceNotFound, "facilityIds", facilityID.String())
		}
		if ref.Kind != DictionaryFacility {
			return domainError(CodeDictionaryKindMismatch, "facilityIds", string(ref.Kind))
		}
		if !ref.Active {
			return domainError(CodeDictionaryInactive, "facilityIds", facilityID.String())
		}
	}
	return nil
}
