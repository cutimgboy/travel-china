package adminapi

import (
	"fmt"
	"sort"
	"strconv"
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
	if err := applyDetails(&command, value.CategoryDetails); err != nil {
		return poi.CreateDraft{}, err
	}
	return command, nil
}

func translationsFromAPI(values []generated.PoiTranslation) ([]poi.TranslationInput, error) {
	result := make([]poi.TranslationInput, 0, len(values)*7)
	for _, value := range values {
		if value.Name == "" {
			return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "translations.name"}
		}
		add := func(field string, content *string) {
			if content != nil {
				result = append(result, poi.TranslationInput{Locale: string(value.Locale), FieldCode: field, Content: *content})
			}
		}
		result = append(result, poi.TranslationInput{Locale: string(value.Locale), FieldCode: "name", Content: value.Name})
		add("address", value.Address)
		add("summary", value.Summary)
		add("description", value.Description)
		add("opening_notes", value.OpeningNotes)
		add("seo_title", value.SeoTitle)
		add("seo_description", value.SeoDescription)
	}
	return result, nil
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
		r = append(r, poi.OpeningPeriodInput{Weekday: int16(v.Weekday), OpensAt: open, ClosesAt: close, CrossesMidnight: v.CrossesMidnight, ValidFrom: dateFromAPI(v.ValidFrom), ValidUntil: dateFromAPI(v.ValidUntil)})
	}
	return r, nil
}
func dateFromAPI(value interface{ String() string }) *time.Time {
	if value == nil {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", value.String())
	if err != nil {
		return nil
	}
	return &parsed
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
	parts := strings.Split(value.Amount, ".")
	yuan, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.amount"}
	}
	fen := yuan * 100
	if len(parts) == 2 {
		fraction := parts[1] + "00"
		n, err := strconv.ParseInt(fraction[:2], 10, 64)
		if err != nil {
			return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "referencePrice.amount"}
		}
		if yuan < 0 {
			fen -= n
		} else {
			fen += n
		}
	}
	result := poi.MoneyCNY(fen)
	return &result, nil
}
func applyDetails(command *poi.CreateDraft, details generated.PoiCategoryDetails) error {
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
		command.IsHalal = v.IsHalal
		command.IsVegetarian = v.IsVegetarian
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
		command.HasDiningArea = v.HasDiningArea
		command.HasParking = v.HasParking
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
		command.Embassy = &poi.EmbassyInput{}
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
	translations := translationsToAPI(value.Translations)
	detail := generated.PoiDetail{Id: value.ID, CityId: value.CityID, Category: generated.PoiCategory(value.Category), Status: generated.PoiStatus(value.Status), Version: value.Version, ObjectKind: generated.PoiDetailObjectKindPoi, Translations: translations, OpeningPeriods: openingToAPI(value.OpeningPeriods), Media: mediaToAPI(value.Media), FacilityIds: facilityIDs(value.Facilities), CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, Location: pointToAPI(value.Location), ReferencePrice: moneyToAPI(value.PriceCNY), Phone: value.Phone}
	if len(translations) > 0 {
		detail.Translation = translations[0]
	}
	_ = detailsToAPI(&detail, value)
	return detail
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
	r := make([]generated.PoiOpeningPeriod, len(v))
	for i, x := range v {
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
	r := make([]generated.PoiMedia, len(v))
	for i, x := range v {
		ts := make([]generated.PoiMediaTranslation, len(x.Translations))
		for j, t := range x.Translations {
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
	r := make([]uuid.UUID, len(v))
	for i, x := range v {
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
	amount := fmt.Sprintf("%d.%02d", int64(*v)/100, abs(int64(*v)%100))
	return &generated.MoneyCNY{Amount: amount, Currency: generated.CNY}
}
func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
func detailsToAPI(detail *generated.PoiDetail, v poi.POI) error {
	switch v.Category {
	case poi.CategoryAttraction:
		return detail.CategoryDetails.FromAttractionPoiDetails(generated.AttractionPoiDetails{})
	case poi.CategoryRestaurant:
		return detail.CategoryDetails.FromRestaurantPoiDetails(generated.RestaurantPoiDetails{})
	case poi.CategoryMuseum:
		return detail.CategoryDetails.FromMuseumPoiDetails(generated.MuseumPoiDetails{})
	case poi.CategoryShopping:
		return detail.CategoryDetails.FromShoppingPoiDetails(generated.ShoppingPoiDetails{})
	case poi.CategoryExperience:
		return detail.CategoryDetails.FromExperiencePoiDetails(generated.ExperiencePoiDetails{})
	case poi.CategoryEmbassy:
		return detail.CategoryDetails.FromEmbassyPoiDetails(generated.EmbassyPoiDetails{})
	}
	return nil
}
