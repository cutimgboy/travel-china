package adminapi

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func createCommand(value generated.CreatePoiRequest) (poi.CreateDraft, error) {
	translations, err := translationsFromAPI(value.Translations)
	if err != nil {
		return poi.CreateDraft{}, err
	}
	opening, err := openingFromAPI(value.OpeningPeriods)
	if err != nil {
		return poi.CreateDraft{}, err
	}
	price, err := moneyFromAPI(value.ReferencePrice)
	if err != nil {
		return poi.CreateDraft{}, err
	}
	command := poi.CreateDraft{CityID: uuid.UUID(value.CityId), Category: poi.Category(value.Category), Location: pointFromAPI(value.Location), Phone: value.Phone, PriceCNY: price, Translations: translations, OpeningPeriods: opening}
	if value.Media != nil {
		command.Media = mediaFromAPI(*value.Media)
	}
	if value.FacilityIds != nil {
		command.FacilityIDs = make([]uuid.UUID, len(*value.FacilityIds))
		for i, id := range *value.FacilityIds {
			command.FacilityIDs[i] = uuid.UUID(id)
		}
	}
	if value.SortOrder != nil {
		command.SortOrder = *value.SortOrder
	}
	if err := applyDetails(&command, value.CategoryDetails); err != nil {
		return poi.CreateDraft{}, err
	}
	return command, nil
}

func translationsFromAPI(values []generated.PoiTranslation) ([]poi.TranslationInput, error) {
	result := make([]poi.TranslationInput, 0, len(values)*11)
	for _, value := range values {
		if value.Name == "" {
			return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "translations.name"}
		}
		add := func(field string, content *string) {
			if content != nil {
				result = append(result, approvedManualTranslation(value.Locale, field, *content))
			}
		}
		result = append(result, approvedManualTranslation(value.Locale, "name", value.Name))
		add("address", value.Address)
		add("summary", value.Summary)
		add("description", value.Description)
		add("opening_notes", value.OpeningNotes)
		add("seo_title", value.SeoTitle)
		add("seo_description", value.SeoDescription)
		add("best_time_to_visit", value.BestTimeToVisit)
		add("tips", value.Tips)
		add("free_policy", value.FreePolicy)
		add("collection_highlights", value.CollectionHighlights)
	}
	return result, nil
}

func approvedManualTranslation(locale generated.Locale, field, content string) poi.TranslationInput {
	return poi.TranslationInput{
		Locale: string(locale), FieldCode: field, Content: content,
		SourceKind: "manual", TranslationStatus: "approved", IsManuallyEdited: true,
	}
}
func openingFromAPI(values *[]generated.PoiOpeningPeriod) ([]poi.OpeningPeriodInput, error) {
	if values == nil {
		return nil, nil
	}
	r := make([]poi.OpeningPeriodInput, 0, len(*values))
	for _, v := range *values {
		open, e := time.Parse("15:04", v.OpensAt)
		if e != nil {
			return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "openingPeriods.opensAt"}
		}
		close, e := time.Parse("15:04", v.ClosesAt)
		if e != nil {
			return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "openingPeriods.closesAt"}
		}
		validFrom, e := dateFromAPI(v.ValidFrom, "openingPeriods.validFrom")
		if e != nil {
			return nil, e
		}
		validUntil, e := dateFromAPI(v.ValidUntil, "openingPeriods.validUntil")
		if e != nil {
			return nil, e
		}
		r = append(r, poi.OpeningPeriodInput{Weekday: int16(v.Weekday), OpensAt: open, ClosesAt: close, CrossesMidnight: v.CrossesMidnight, ValidFrom: validFrom, ValidUntil: validUntil})
	}
	return r, nil
}
func dateFromAPI(value *openapi_types.Date, field string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	if value.Time.IsZero() {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: field}
	}
	date := time.Date(value.Time.Year(), value.Time.Month(), value.Time.Day(), 0, 0, 0, 0, time.UTC)
	return &date, nil
}
func pointFromAPI(value *generated.GeoPoint) *poi.GeoPoint {
	if value == nil {
		return nil
	}
	return &poi.GeoPoint{Latitude: value.Latitude, Longitude: value.Longitude}
}
func moneyFromAPI(value *generated.MoneyCNY) (*poi.MoneyCNY, error) {
	if value == nil {
		return nil, nil
	}
	if value.Currency != generated.CNY {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.currency"}
	}
	negative := strings.HasPrefix(value.Amount, "-")
	absAmount := strings.TrimPrefix(value.Amount, "-")
	parts := strings.Split(absAmount, ".")
	if len(parts) > 2 || len(parts[0]) == 0 || (len(parts) == 2 && (len(parts[1]) == 0 || len(parts[1]) > 2)) || !decimalDigits(parts[0]) || (len(parts) == 2 && !decimalDigits(parts[1])) {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.amount"}
	}
	if len(parts[0]) > 1 && parts[0][0] == '0' {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.amount"}
	}
	fraction := "00"
	if len(parts) == 2 {
		fraction = (parts[1] + "00")[:2]
	}
	fen, ok := new(big.Int).SetString(parts[0]+fraction, 10)
	maximum := big.NewInt(999_999_999_999)
	if !ok || fen.Cmp(maximum) > 0 {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.amount"}
	}
	if negative {
		fen.Neg(fen)
	}
	result := poi.MoneyCNY(fen.Int64())
	return &result, nil
}
func decimalDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}
func applyDetails(command *poi.CreateDraft, details generated.PoiCategoryDetails) error {
	discriminator, err := details.Discriminator()
	if err != nil || poi.Category(discriminator) != command.Category {
		return &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "categoryDetails.category"}
	}
	switch command.Category {
	case poi.CategoryRestaurant:
		v, e := details.AsRestaurantPoiDetails()
		if e != nil {
			return e
		}
		if v.CuisineId != nil {
			id := uuid.UUID(*v.CuisineId)
			command.CuisineID = &id
		}
		if v.PriceRange != nil {
			x := int16(*v.PriceRange)
			command.PriceRange = &x
		}
		if v.IsHalal != nil {
			command.IsHalal = v.IsHalal
		}
		if v.IsVegetarian != nil {
			command.IsVegetarian = v.IsVegetarian
		}
	case poi.CategoryAttraction:
		v, e := details.AsAttractionPoiDetails()
		if e != nil {
			return e
		}
		if v.TypeId != nil {
			id := uuid.UUID(*v.TypeId)
			command.SubTypeID = &id
		}
		if v.RecommendedDurationMinutes != nil {
			x := int32(*v.RecommendedDurationMinutes)
			command.RecommendedDurationMinutes = &x
		}
	case poi.CategoryMuseum:
		v, e := details.AsMuseumPoiDetails()
		if e != nil {
			return e
		}
		if v.TypeId != nil {
			id := uuid.UUID(*v.TypeId)
			command.SubTypeID = &id
		}
	case poi.CategoryShopping:
		v, e := details.AsShoppingPoiDetails()
		if e != nil {
			return e
		}
		if v.ShoppingTypeId != nil {
			id := uuid.UUID(*v.ShoppingTypeId)
			command.ShoppingID = &id
		}
		if v.HasDiningArea != nil {
			command.HasDiningArea = v.HasDiningArea
		}
		if v.HasParking != nil {
			command.HasParking = v.HasParking
		}
		if v.RepresentativeBrands != nil {
			command.RepresentativeBrands = append([]string(nil), (*v.RepresentativeBrands)...)
		}
	case poi.CategoryExperience:
		v, e := details.AsExperiencePoiDetails()
		if e != nil {
			return e
		}
		if v.CategoryId != nil {
			id := uuid.UUID(*v.CategoryId)
			command.ExperienceID = &id
		}
		if v.DurationMinutes != nil {
			x := int32(*v.DurationMinutes)
			command.DurationMinutes = &x
		}
	case poi.CategoryEmbassy:
		v, e := details.AsEmbassyPoiDetails()
		if e != nil {
			return e
		}
		if command.Embassy == nil {
			command.Embassy = &poi.EmbassyInput{}
		}
		if v.CountryCode != nil {
			command.Embassy.CountryCode = *v.CountryCode
		}
		if v.MissionType != nil {
			command.Embassy.MissionType = string(*v.MissionType)
		}
		if v.Phone != nil {
			command.Embassy.Phone = *v.Phone
		}
		if v.EmergencyPhone != nil {
			command.Embassy.EmergencyPhone = *v.EmergencyPhone
		}
		if v.Website != nil {
			command.Embassy.Website = *v.Website
		}
		if v.Email != nil {
			command.Embassy.Email = string(*v.Email)
		}
		if v.ConsularHours != nil {
			command.Embassy.ConsularHours = *v.ConsularHours
		}
		if v.VisaService != nil {
			command.Embassy.VisaService = *v.VisaService
		}
		if v.VisaAppointmentUrl != nil {
			command.Embassy.VisaAppointmentURL = *v.VisaAppointmentUrl
		}
	default:
		return fmt.Errorf("unknown category %s", command.Category)
	}
	return nil
}

func detailFromPOI(value poi.POI) generated.PoiDetail {
	translations := translationsToAPI(value.ApplicableTranslations())
	detail := generated.PoiDetail{Id: value.ID, CityId: value.CityID, Category: generated.PoiCategory(value.Category), Status: generated.PoiStatus(value.Status), Version: value.Version, SortOrder: value.SortOrder, ObjectKind: generated.PoiDetailObjectKindPoi, Translations: translations, OpeningPeriods: openingToAPI(value.OpeningPeriods), Media: mediaToAPI(value.Media), FacilityIds: facilityIDs(value.Facilities), CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, Location: pointToAPI(value.Location), ReferencePrice: moneyToAPI(value.PriceCNY), Phone: value.Phone}
	if len(translations) > 0 {
		detail.Translation = translations[0]
	}
	_ = detailsToAPI(&detail, value)
	return detail
}

// detailFromPublication maps the immutable action result written by Publish or
// Offline. It deliberately does not reload the mutable working aggregate, so a
// concurrent edit cannot change either the first response or an idempotent replay.
func detailFromPublication(publication poi.Publication) (generated.PoiDetail, error) {
	snapshot := publication.Snapshot
	var status poi.Status
	switch publication.Status {
	case poi.PublicationOnline:
		status = poi.StatusOnline
	case poi.PublicationOffline:
		status = poi.StatusOffline
	default:
		return generated.PoiDetail{}, fmt.Errorf("invalid publication action status %q", publication.Status)
	}
	if publication.SchemaVersion != poi.SnapshotSchemaVersion || snapshot.SchemaVersion != poi.SnapshotSchemaVersion || publication.POIID != snapshot.POIID {
		return generated.PoiDetail{}, fmt.Errorf("invalid publication snapshot metadata")
	}
	value := poi.POI{
		ID: snapshot.POIID, CityID: snapshot.CityID, Category: snapshot.Category,
		Status: status, Version: publication.SourcePOIVersion + 1,
		Location: &poi.GeoPoint{Longitude: snapshot.Location.Longitude, Latitude: snapshot.Location.Latitude},
		Phone:    snapshot.Phone, PriceCNY: snapshot.PriceCNY, RatingTenths: snapshot.RatingTenths,
		ReviewCount: snapshot.ReviewCount, SortOrder: snapshot.SortOrder,
		CreatedAt: snapshot.CreatedAt, UpdatedAt: publication.PublishedAt,
	}
	for _, translation := range snapshot.Translations {
		value.Translations = append(value.Translations, poi.Translation{
			POIID: value.ID, Locale: string(translation.Locale), FieldCode: translation.FieldCode,
			Content: translation.Content, TranslationStatus: "approved",
		})
	}
	for _, period := range snapshot.OpeningPeriods {
		opensAt, err := time.Parse("15:04", period.OpensAt)
		if err != nil {
			return generated.PoiDetail{}, fmt.Errorf("decode publication opensAt: %w", err)
		}
		closesAt, err := time.Parse("15:04", period.ClosesAt)
		if err != nil {
			return generated.PoiDetail{}, fmt.Errorf("decode publication closesAt: %w", err)
		}
		validFrom, err := publicationDate(period.ValidFrom)
		if err != nil {
			return generated.PoiDetail{}, err
		}
		validUntil, err := publicationDate(period.ValidUntil)
		if err != nil {
			return generated.PoiDetail{}, err
		}
		value.OpeningPeriods = append(value.OpeningPeriods, poi.OpeningPeriod{
			POIID: value.ID, Weekday: period.Weekday, PeriodOrder: period.PeriodOrder,
			OpensAt: opensAt, ClosesAt: closesAt, CrossesMidnight: period.CrossesMidnight,
			ValidFrom: validFrom, ValidUntil: validUntil,
		})
	}
	for _, media := range snapshot.Media {
		link := poi.MediaLink{POIID: value.ID, MediaAssetID: media.MediaAssetID, Purpose: media.Purpose, SortOrder: media.SortOrder, CropFocusX: media.CropFocusX, CropFocusY: media.CropFocusY}
		for _, translation := range media.Translations {
			link.Translations = append(link.Translations, poi.MediaTranslation{Locale: string(translation.Locale), Title: translation.Title, AltText: translation.AltText})
		}
		value.Media = append(value.Media, link)
	}
	for index, facilityID := range snapshot.FacilityIDs {
		value.Facilities = append(value.Facilities, poi.FacilityLink{POIID: value.ID, FacilityID: facilityID, SortOrder: int32(index)})
	}
	if err := applyPublicationCategory(&value, snapshot); err != nil {
		return generated.PoiDetail{}, err
	}
	return detailFromPOI(value), nil
}

func publicationDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil, fmt.Errorf("decode publication date: %w", err)
	}
	return &parsed, nil
}

func applyPublicationCategory(value *poi.POI, snapshot poi.SnapshotV1) error {
	switch snapshot.Category {
	case poi.CategoryAttraction:
		if snapshot.Attraction == nil {
			return fmt.Errorf("publication snapshot missing attraction projection")
		}
		value.SubTypeID = &snapshot.Attraction.TypeID
		value.RecommendedDurationMinutes = snapshot.Attraction.RecommendedDurationMinutes
	case poi.CategoryRestaurant:
		if snapshot.Restaurant == nil {
			return fmt.Errorf("publication snapshot missing restaurant projection")
		}
		value.CuisineID = &snapshot.Restaurant.CuisineID
		value.IsHalal = snapshot.Restaurant.IsHalal
		value.IsVegetarian = snapshot.Restaurant.IsVegetarian
		value.PriceRange = snapshot.Restaurant.PriceRange
	case poi.CategoryMuseum:
		if snapshot.Museum == nil {
			return fmt.Errorf("publication snapshot missing museum projection")
		}
		value.SubTypeID = &snapshot.Museum.TypeID
		if snapshot.Museum.IsFree {
			free := poi.MoneyCNY(0)
			value.PriceCNY = &free
		}
	case poi.CategoryShopping:
		if snapshot.Shopping == nil {
			return fmt.Errorf("publication snapshot missing shopping projection")
		}
		value.ShoppingID = &snapshot.Shopping.ShoppingTypeID
		value.RepresentativeBrands = append([]string(nil), snapshot.Shopping.RepresentativeBrands...)
		value.HasDiningArea = snapshot.Shopping.HasDiningArea
		value.HasParking = snapshot.Shopping.HasParking
	case poi.CategoryExperience:
		if snapshot.Experience == nil {
			return fmt.Errorf("publication snapshot missing experience projection")
		}
		value.ExperienceID = &snapshot.Experience.CategoryID
		value.DurationMinutes = snapshot.Experience.DurationMinutes
	case poi.CategoryEmbassy:
		if snapshot.Embassy == nil {
			return fmt.Errorf("publication snapshot missing embassy projection")
		}
		value.Embassy = &poi.Embassy{
			POIID: value.ID, CountryCode: snapshot.Embassy.CountryCode, MissionType: snapshot.Embassy.MissionType,
			Phone: snapshot.Embassy.Phone, EmergencyPhone: snapshot.Embassy.EmergencyPhone, Website: snapshot.Embassy.Website,
			Email: snapshot.Embassy.Email, ConsularHours: snapshot.Embassy.ConsularHours, VisaService: snapshot.Embassy.VisaService,
			VisaAppointmentURL: snapshot.Embassy.VisaAppointmentURL,
		}
	default:
		return fmt.Errorf("publication snapshot has unsupported category %q", snapshot.Category)
	}
	return nil
}
func translationsToAPI(values []poi.Translation) []generated.PoiTranslation {
	by := map[string]*generated.PoiTranslation{}
	for _, v := range values {
		x := by[v.Locale]
		if x == nil {
			x = &generated.PoiTranslation{Locale: generated.Locale(v.Locale)}
			by[v.Locale] = x
		}
		p := v.Content
		switch v.FieldCode {
		case "name":
			x.Name = v.Content
		case "address":
			x.Address = &p
		case "summary":
			x.Summary = &p
		case "description":
			x.Description = &p
		case "opening_notes":
			x.OpeningNotes = &p
		case "seo_title":
			x.SeoTitle = &p
		case "seo_description":
			x.SeoDescription = &p
		case "best_time_to_visit":
			x.BestTimeToVisit = &p
		case "tips":
			x.Tips = &p
		case "free_policy":
			x.FreePolicy = &p
		case "collection_highlights":
			x.CollectionHighlights = &p
		}
	}
	keys := make([]string, 0, len(by))
	for key := range by {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	r := make([]generated.PoiTranslation, 0, len(by))
	for _, key := range keys {
		r = append(r, *by[key])
	}
	return r
}

func openingToAPI(v []poi.OpeningPeriod) []generated.PoiOpeningPeriod {
	values := append([]poi.OpeningPeriod(nil), v...)
	sort.SliceStable(values, func(i, j int) bool {
		left, right := values[i], values[j]
		if left.Weekday != right.Weekday {
			return left.Weekday < right.Weekday
		}
		if left.PeriodOrder != right.PeriodOrder {
			return left.PeriodOrder < right.PeriodOrder
		}
		if !left.OpensAt.Equal(right.OpensAt) {
			return left.OpensAt.Before(right.OpensAt)
		}
		if !left.ClosesAt.Equal(right.ClosesAt) {
			return left.ClosesAt.Before(right.ClosesAt)
		}
		return left.ID.String() < right.ID.String()
	})
	r := make([]generated.PoiOpeningPeriod, len(values))
	for i, x := range values {
		r[i] = generated.PoiOpeningPeriod{Weekday: int(x.Weekday), OpensAt: x.OpensAt.Format("15:04"), ClosesAt: x.ClosesAt.Format("15:04"), CrossesMidnight: x.CrossesMidnight}
		if x.ValidFrom != nil {
			r[i].ValidFrom = &openapi_types.Date{Time: *x.ValidFrom}
		}
		if x.ValidUntil != nil {
			r[i].ValidUntil = &openapi_types.Date{Time: *x.ValidUntil}
		}
	}
	return r
}
func mediaToAPI(v []poi.MediaLink) []generated.PoiMedia {
	values := append([]poi.MediaLink(nil), v...)
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].Purpose != values[j].Purpose {
			return values[i].Purpose < values[j].Purpose
		}
		if values[i].SortOrder != values[j].SortOrder {
			return values[i].SortOrder < values[j].SortOrder
		}
		return values[i].MediaAssetID.String() < values[j].MediaAssetID.String()
	})
	r := make([]generated.PoiMedia, len(values))
	for i, x := range values {
		translations := append([]poi.MediaTranslation(nil), x.Translations...)
		sort.SliceStable(translations, func(i, j int) bool {
			if translations[i].Locale != translations[j].Locale {
				return translations[i].Locale < translations[j].Locale
			}
			return translations[i].ID.String() < translations[j].ID.String()
		})
		ts := make([]generated.PoiMediaTranslation, len(translations))
		for j, t := range translations {
			var title *string
			if t.Title != "" {
				copy := t.Title
				title = &copy
			}
			ts[j] = generated.PoiMediaTranslation{Locale: generated.Locale(t.Locale), Title: title, AltText: t.AltText}
		}
		r[i] = generated.PoiMedia{MediaAssetId: x.MediaAssetID, Purpose: generated.PoiMediaPurpose(x.Purpose), SortOrder: int(x.SortOrder), CropFocusX: x.CropFocusX, CropFocusY: x.CropFocusY, Translations: ts}
	}
	return r
}
func facilityIDs(v []poi.FacilityLink) []uuid.UUID {
	values := append([]poi.FacilityLink(nil), v...)
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].SortOrder != values[j].SortOrder {
			return values[i].SortOrder < values[j].SortOrder
		}
		return values[i].FacilityID.String() < values[j].FacilityID.String()
	})
	r := make([]uuid.UUID, len(values))
	for i, x := range values {
		r[i] = x.FacilityID
	}
	return r
}
func pointToAPI(v *poi.GeoPoint) *generated.GeoPoint {
	if v == nil {
		return nil
	}
	return &generated.GeoPoint{Latitude: v.Latitude, Longitude: v.Longitude}
}
func moneyToAPI(v *poi.MoneyCNY) *generated.MoneyCNY {
	if v == nil {
		return nil
	}
	absolute := big.NewInt(int64(*v))
	sign := ""
	if absolute.Sign() < 0 {
		sign = "-"
		absolute.Abs(absolute)
	}
	yuan, fen := new(big.Int), new(big.Int)
	yuan.QuoRem(absolute, big.NewInt(100), fen)
	amount := fmt.Sprintf("%s%s.%02d", sign, yuan.String(), fen.Int64())
	return &generated.MoneyCNY{Amount: amount, Currency: generated.CNY}
}
func detailsToAPI(detail *generated.PoiDetail, v poi.POI) error {
	switch v.Category {
	case poi.CategoryAttraction:
		value := generated.AttractionPoiDetails{Category: generated.AttractionPoiDetailsCategoryAttraction}
		value.TypeId = apiUUIDPointer(v.SubTypeID)
		value.RecommendedDurationMinutes = apiInt32Pointer(v.RecommendedDurationMinutes)
		return detail.CategoryDetails.FromAttractionPoiDetails(value)
	case poi.CategoryRestaurant:
		value := generated.RestaurantPoiDetails{Category: generated.RestaurantPoiDetailsCategoryRestaurant}
		value.CuisineId = apiUUIDPointer(v.CuisineID)
		value.PriceRange = apiInt16Pointer(v.PriceRange)
		value.IsHalal = cloneBoolPointer(v.IsHalal)
		value.IsVegetarian = cloneBoolPointer(v.IsVegetarian)
		return detail.CategoryDetails.FromRestaurantPoiDetails(value)
	case poi.CategoryMuseum:
		value := generated.MuseumPoiDetails{Category: generated.MuseumPoiDetailsCategoryMuseum, TypeId: apiUUIDPointer(v.SubTypeID)}
		if v.PriceCNY != nil {
			isFree := *v.PriceCNY == 0
			value.IsFree = &isFree
		}
		return detail.CategoryDetails.FromMuseumPoiDetails(value)
	case poi.CategoryShopping:
		value := generated.ShoppingPoiDetails{Category: generated.ShoppingPoiDetailsCategoryShopping}
		value.ShoppingTypeId = apiUUIDPointer(v.ShoppingID)
		value.HasDiningArea = cloneBoolPointer(v.HasDiningArea)
		value.HasParking = cloneBoolPointer(v.HasParking)
		if v.RepresentativeBrands != nil {
			brands := append([]string(nil), v.RepresentativeBrands...)
			value.RepresentativeBrands = &brands
		}
		return detail.CategoryDetails.FromShoppingPoiDetails(value)
	case poi.CategoryExperience:
		value := generated.ExperiencePoiDetails{Category: generated.ExperiencePoiDetailsCategoryExperience}
		value.CategoryId = apiUUIDPointer(v.ExperienceID)
		value.DurationMinutes = apiInt32Pointer(v.DurationMinutes)
		return detail.CategoryDetails.FromExperiencePoiDetails(value)
	case poi.CategoryEmbassy:
		value := generated.EmbassyPoiDetails{Category: generated.EmbassyPoiDetailsCategoryEmbassy}
		if v.Embassy != nil {
			value.CountryCode = nonEmptyStringPointer(v.Embassy.CountryCode)
			if v.Embassy.MissionType != "" {
				missionType := generated.MissionType(v.Embassy.MissionType)
				value.MissionType = &missionType
			}
			value.Phone = nonEmptyStringPointer(v.Embassy.Phone)
			value.EmergencyPhone = nonEmptyStringPointer(v.Embassy.EmergencyPhone)
			value.Website = nonEmptyStringPointer(v.Embassy.Website)
			if v.Embassy.Email != "" {
				email := openapi_types.Email(v.Embassy.Email)
				value.Email = &email
			}
			value.ConsularHours = nonEmptyStringPointer(v.Embassy.ConsularHours)
			value.VisaService = cloneBoolPointer(&v.Embassy.VisaService)
			value.VisaAppointmentUrl = nonEmptyStringPointer(v.Embassy.VisaAppointmentURL)
		}
		return detail.CategoryDetails.FromEmbassyPoiDetails(value)
	}
	return nil
}

func apiUUIDPointer(value *uuid.UUID) *openapi_types.UUID {
	if value == nil {
		return nil
	}
	result := openapi_types.UUID(*value)
	return &result
}

func apiInt32Pointer(value *int32) *int {
	if value == nil {
		return nil
	}
	result := int(*value)
	return &result
}

func apiInt16Pointer(value *int16) *int {
	if value == nil {
		return nil
	}
	result := int(*value)
	return &result
}

func cloneBoolPointer(value *bool) *bool {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}

func nonEmptyStringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
