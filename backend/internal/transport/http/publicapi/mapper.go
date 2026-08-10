package publicapi

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func summaryFromPublicPOI(value poi.PublicPOI, requested poi.Locale) (generated.PoiSummary, poi.Locale, error) {
	translation, actual, err := localizedTranslation(value.Snapshot, requested)
	if err != nil {
		return generated.PoiSummary{}, "", err
	}
	snapshot := value.Snapshot
	return generated.PoiSummary{
		Id: snapshot.POIID, CityId: snapshot.CityID, Category: generated.PoiCategory(snapshot.Category),
		Status: generated.Online, Version: snapshot.Version, SortOrder: snapshot.SortOrder,
		ObjectKind: generated.PoiSummaryObjectKindPoi, Translation: translation,
		Location:       &generated.GeoPoint{Latitude: snapshot.Location.Latitude, Longitude: snapshot.Location.Longitude},
		ReferencePrice: publicMoney(snapshot.PriceCNY), CreatedAt: snapshot.CreatedAt, UpdatedAt: snapshot.UpdatedAt,
	}, actual, nil
}

func detailFromPublicPOI(value poi.PublicPOI, requested poi.Locale) (generated.PoiDetail, poi.Locale, error) {
	translation, actual, err := localizedTranslation(value.Snapshot, requested)
	if err != nil {
		return generated.PoiDetail{}, "", err
	}
	snapshot := value.Snapshot
	opening, err := publicOpening(snapshot.OpeningPeriods)
	if err != nil {
		return generated.PoiDetail{}, "", err
	}
	detail := generated.PoiDetail{
		Id: snapshot.POIID, CityId: snapshot.CityID, Category: generated.PoiCategory(snapshot.Category),
		Status: generated.Online, Version: snapshot.Version, SortOrder: snapshot.SortOrder,
		ObjectKind: generated.PoiDetailObjectKindPoi, Translation: translation,
		Translations: []generated.PoiTranslation{translation},
		Location:     &generated.GeoPoint{Latitude: snapshot.Location.Latitude, Longitude: snapshot.Location.Longitude},
		Phone:        snapshot.Phone, ReferencePrice: publicMoney(snapshot.PriceCNY),
		OpeningPeriods: opening, Media: publicMedia(snapshot.Media, actual),
		FacilityIds: append([]uuid.UUID{}, snapshot.FacilityIDs...),
		CreatedAt:   snapshot.CreatedAt, UpdatedAt: snapshot.UpdatedAt,
	}
	if err := publicCategoryDetails(&detail, snapshot); err != nil {
		return generated.PoiDetail{}, "", err
	}
	return detail, actual, nil
}

func localizedTranslation(snapshot poi.SnapshotV1, requested poi.Locale) (generated.PoiTranslation, poi.Locale, error) {
	actual := requested
	if !snapshotHasLocalizedBundle(snapshot, requested) {
		actual = poi.Locale("en")
		if !snapshotHasLocalizedBundle(snapshot, actual) {
			return generated.PoiTranslation{}, "", fmt.Errorf("public POI snapshot has neither requested nor English locale")
		}
	}
	translation := generated.PoiTranslation{Locale: generated.Locale(actual)}
	for _, field := range snapshot.Translations {
		if field.Locale != actual {
			continue
		}
		content := field.Content
		switch field.FieldCode {
		case "name":
			translation.Name = content
		case "address":
			translation.Address = &content
		case "summary":
			translation.Summary = &content
		case "description":
			translation.Description = &content
		case "opening_notes":
			translation.OpeningNotes = &content
		case "seo_title":
			translation.SeoTitle = &content
		case "seo_description":
			translation.SeoDescription = &content
		case "best_time_to_visit":
			translation.BestTimeToVisit = &content
		case "tips":
			translation.Tips = &content
		case "free_policy":
			translation.FreePolicy = &content
		case "collection_highlights":
			translation.CollectionHighlights = &content
		}
	}
	return translation, actual, nil
}

func snapshotHasLocalizedBundle(snapshot poi.SnapshotV1, locale poi.Locale) bool {
	required := map[string]bool{
		"name": false, "description": false, "address": false,
		"seo_title": false, "seo_description": false,
	}
	for _, translation := range snapshot.Translations {
		if translation.Locale == locale && strings.TrimSpace(translation.Content) != "" {
			if _, exists := required[translation.FieldCode]; exists {
				required[translation.FieldCode] = true
			}
		}
	}
	for _, present := range required {
		if !present {
			return false
		}
	}
	for _, media := range snapshot.Media {
		if media.Purpose != "cover" {
			continue
		}
		for _, translation := range media.Translations {
			if translation.Locale == locale && strings.TrimSpace(translation.AltText) != "" {
				return true
			}
		}
		return false
	}
	return false
}

func publicOpening(values []poi.SnapshotOpening) ([]generated.PoiOpeningPeriod, error) {
	result := make([]generated.PoiOpeningPeriod, len(values))
	for index, value := range values {
		result[index] = generated.PoiOpeningPeriod{
			Weekday: int(value.Weekday), OpensAt: value.OpensAt, ClosesAt: value.ClosesAt,
			CrossesMidnight: value.CrossesMidnight,
		}
		var err error
		result[index].ValidFrom, err = publicDate(value.ValidFrom)
		if err != nil {
			return nil, err
		}
		result[index].ValidUntil, err = publicDate(value.ValidUntil)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func publicDate(value *string) (*openapi_types.Date, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil, fmt.Errorf("decode public snapshot date: %w", err)
	}
	return &openapi_types.Date{Time: parsed}, nil
}

func publicMedia(values []poi.SnapshotMedia, locale poi.Locale) []generated.PoiMedia {
	result := make([]generated.PoiMedia, len(values))
	for index, value := range values {
		translations := []generated.PoiMediaTranslation{}
		for _, translation := range value.Translations {
			if translation.Locale != locale {
				continue
			}
			var title *string
			if translation.Title != "" {
				copy := translation.Title
				title = &copy
			}
			translations = append(translations, generated.PoiMediaTranslation{
				Locale: generated.Locale(locale), Title: title, AltText: translation.AltText,
			})
		}
		result[index] = generated.PoiMedia{
			MediaAssetId: value.MediaAssetID, Purpose: generated.PoiMediaPurpose(value.Purpose),
			SortOrder: int(value.SortOrder), CropFocusX: value.CropFocusX, CropFocusY: value.CropFocusY,
			Translations: translations,
		}
	}
	return result
}

func publicMoney(value *poi.MoneyCNY) *generated.MoneyCNY {
	if value == nil {
		return nil
	}
	absolute := big.NewInt(int64(*value))
	sign := ""
	if absolute.Sign() < 0 {
		sign = "-"
		absolute.Abs(absolute)
	}
	yuan, fen := new(big.Int), new(big.Int)
	yuan.QuoRem(absolute, big.NewInt(100), fen)
	return &generated.MoneyCNY{Amount: fmt.Sprintf("%s%s.%02d", sign, yuan.String(), fen.Int64()), Currency: generated.CNY}
}

func publicCategoryDetails(detail *generated.PoiDetail, snapshot poi.SnapshotV1) error {
	switch snapshot.Category {
	case poi.CategoryAttraction:
		if snapshot.Attraction == nil {
			return fmt.Errorf("public attraction snapshot is missing category details")
		}
		value := generated.AttractionPoiDetails{Category: generated.AttractionPoiDetailsCategoryAttraction, TypeId: publicUUID(snapshot.Attraction.TypeID), RecommendedDurationMinutes: publicInt32(snapshot.Attraction.RecommendedDurationMinutes)}
		return detail.CategoryDetails.FromAttractionPoiDetails(value)
	case poi.CategoryRestaurant:
		if snapshot.Restaurant == nil {
			return fmt.Errorf("public restaurant snapshot is missing category details")
		}
		value := generated.RestaurantPoiDetails{Category: generated.RestaurantPoiDetailsCategoryRestaurant, CuisineId: publicUUID(snapshot.Restaurant.CuisineID), PriceRange: publicInt16(snapshot.Restaurant.PriceRange), IsHalal: snapshot.Restaurant.IsHalal, IsVegetarian: snapshot.Restaurant.IsVegetarian}
		return detail.CategoryDetails.FromRestaurantPoiDetails(value)
	case poi.CategoryMuseum:
		if snapshot.Museum == nil {
			return fmt.Errorf("public museum snapshot is missing category details")
		}
		isFree := snapshot.Museum.IsFree
		value := generated.MuseumPoiDetails{Category: generated.MuseumPoiDetailsCategoryMuseum, TypeId: publicUUID(snapshot.Museum.TypeID), IsFree: &isFree}
		return detail.CategoryDetails.FromMuseumPoiDetails(value)
	case poi.CategoryShopping:
		if snapshot.Shopping == nil {
			return fmt.Errorf("public shopping snapshot is missing category details")
		}
		brands := append([]string(nil), snapshot.Shopping.RepresentativeBrands...)
		value := generated.ShoppingPoiDetails{Category: generated.ShoppingPoiDetailsCategoryShopping, ShoppingTypeId: publicUUID(snapshot.Shopping.ShoppingTypeID), RepresentativeBrands: &brands, HasDiningArea: snapshot.Shopping.HasDiningArea, HasParking: snapshot.Shopping.HasParking}
		return detail.CategoryDetails.FromShoppingPoiDetails(value)
	case poi.CategoryExperience:
		if snapshot.Experience == nil {
			return fmt.Errorf("public experience snapshot is missing category details")
		}
		value := generated.ExperiencePoiDetails{Category: generated.ExperiencePoiDetailsCategoryExperience, CategoryId: publicUUID(snapshot.Experience.CategoryID), DurationMinutes: publicInt32(snapshot.Experience.DurationMinutes)}
		return detail.CategoryDetails.FromExperiencePoiDetails(value)
	case poi.CategoryEmbassy:
		if snapshot.Embassy == nil {
			return fmt.Errorf("public embassy snapshot is missing category details")
		}
		value := generated.EmbassyPoiDetails{Category: generated.EmbassyPoiDetailsCategoryEmbassy}
		value.CountryCode = publicString(snapshot.Embassy.CountryCode)
		if snapshot.Embassy.MissionType != "" {
			mission := generated.MissionType(snapshot.Embassy.MissionType)
			value.MissionType = &mission
		}
		value.Phone = publicString(snapshot.Embassy.Phone)
		value.EmergencyPhone = publicString(snapshot.Embassy.EmergencyPhone)
		value.Website = publicString(snapshot.Embassy.Website)
		if snapshot.Embassy.Email != "" {
			email := openapi_types.Email(snapshot.Embassy.Email)
			value.Email = &email
		}
		value.ConsularHours = publicString(snapshot.Embassy.ConsularHours)
		visaService := snapshot.Embassy.VisaService
		value.VisaService = &visaService
		value.VisaAppointmentUrl = publicString(snapshot.Embassy.VisaAppointmentURL)
		return detail.CategoryDetails.FromEmbassyPoiDetails(value)
	default:
		return fmt.Errorf("unsupported public POI category %q", snapshot.Category)
	}
}

func publicUUID(value uuid.UUID) *openapi_types.UUID {
	result := openapi_types.UUID(value)
	return &result
}

func publicInt32(value *int32) *int {
	if value == nil {
		return nil
	}
	result := int(*value)
	return &result
}

func publicInt16(value *int16) *int {
	if value == nil {
		return nil
	}
	result := int(*value)
	return &result
}

func publicString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
