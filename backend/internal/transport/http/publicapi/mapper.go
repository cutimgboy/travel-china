package publicapi

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func localizedName(names map[poi.Locale]string, actual poi.Locale) (string, error) {
	name := strings.TrimSpace(names[actual])
	if name == "" {
		return "", fmt.Errorf("published localized name is missing for locale %q", actual)
	}
	return name, nil
}

func publicCity(value poi.PublicCityReference, actual poi.Locale) (generated.PublicCityReference, error) {
	name, err := localizedName(value.Names, actual)
	if err != nil {
		return generated.PublicCityReference{}, fmt.Errorf("published city: %w", err)
	}
	return generated.PublicCityReference{Id: value.ID, Name: name}, nil
}

func publicNamedReference(value poi.PublicNamedReference, actual poi.Locale) (generated.PublicNamedReference, error) {
	name, err := localizedName(value.Names, actual)
	if err != nil {
		return generated.PublicNamedReference{}, fmt.Errorf("published reference %q: %w", value.Code, err)
	}
	if value.Code == "" {
		return generated.PublicNamedReference{}, fmt.Errorf("published reference code is missing")
	}
	return generated.PublicNamedReference{Id: value.ID, Code: value.Code, Name: name}, nil
}

func publicMedia(value poi.PublicPOI, actual poi.Locale, resolver PublicMediaURLResolver) ([]generated.PublicPoiMedia, error) {
	for key, asset := range value.MediaAssets {
		if asset.ID != key {
			return nil, fmt.Errorf("published media asset identity mismatch: map key %s has value %s", key, asset.ID)
		}
	}
	result := make([]generated.PublicPoiMedia, 0, len(value.Snapshot.Media))
	for _, link := range value.Snapshot.Media {
		if link.Purpose != "cover" && link.Purpose != "gallery" {
			continue
		}
		asset, exists := value.MediaAssets[link.MediaAssetID]
		if !exists || asset.StorageKey == "" {
			continue
		}
		altText := ""
		for _, translation := range link.Translations {
			if translation.Locale == actual {
				altText = strings.TrimSpace(translation.AltText)
				break
			}
		}
		if altText == "" {
			continue
		}
		url, err := resolver.Resolve(asset.StorageKey)
		if err != nil {
			return nil, fmt.Errorf("resolve public media %s: %w", asset.ID, err)
		}
		item := generated.PublicPoiMedia{MediaAssetId: asset.ID, Purpose: generated.PublicPoiMediaPurpose(link.Purpose), SortOrder: link.SortOrder, Url: url, AltText: altText}
		item.Width, item.Height = publicInt32(asset.Width), publicInt32(asset.Height)
		result = append(result, item)
	}
	return result, nil
}

func summaryFromPublicPOI(value poi.PublicPOI, requested poi.Locale, resolver PublicMediaURLResolver) (generated.PublicPoiSummary, poi.Locale, error) {
	content, actual, err := localizedPublicContent(value.Snapshot, requested)
	if err != nil {
		return generated.PublicPoiSummary{}, "", err
	}
	city, err := publicCityForSnapshot(value.City, value.Snapshot.CityID, actual)
	if err != nil {
		return generated.PublicPoiSummary{}, "", err
	}
	media, err := publicMedia(value, actual, resolver)
	if err != nil {
		return generated.PublicPoiSummary{}, "", err
	}
	summary := generated.PublicPoiSummary{Id: value.Snapshot.POIID, ObjectKind: generated.PublicPoiSummaryObjectKindPoi, PoiCategory: generated.PoiCategory(value.Snapshot.Category), Locale: generated.Locale(actual), Name: content.name, City: city, SortOrder: value.Snapshot.SortOrder, UpdatedAt: value.Snapshot.UpdatedAt, Address: optionalString(content.address), Summary: optionalString(content.summary), Location: publicLocation(value.Snapshot), ReferencePrice: publicMoney(value.Snapshot.PriceCNY)}
	for index := range media {
		if media[index].Purpose == generated.PublicPoiMediaPurposeCover {
			summary.Cover = &media[index]
			break
		}
	}
	return summary, actual, nil
}

func detailFromPublicPOI(value poi.PublicPOI, requested poi.Locale, resolver PublicMediaURLResolver) (generated.PublicPoiDetail, poi.Locale, error) {
	content, actual, err := localizedPublicContent(value.Snapshot, requested)
	if err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	city, err := publicCityForSnapshot(value.City, value.Snapshot.CityID, actual)
	if err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	opening, err := publicOpening(value.Snapshot.OpeningPeriods)
	if err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	media, err := publicMedia(value, actual, resolver)
	if err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	facilities, err := publicFacilities(value.Snapshot.FacilityIDs, value.Facilities, actual)
	if err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	detail := generated.PublicPoiDetail{Id: value.Snapshot.POIID, ObjectKind: generated.PublicPoiDetailObjectKindPoi, PoiCategory: generated.PoiCategory(value.Snapshot.Category), Locale: generated.Locale(actual), Name: content.name, City: city, SortOrder: value.Snapshot.SortOrder, UpdatedAt: value.Snapshot.UpdatedAt, Description: content.description, SeoTitle: content.seoTitle, SeoDescription: content.seoDescription, Address: optionalString(content.address), Summary: optionalString(content.summary), Location: publicLocation(value.Snapshot), ReferencePrice: publicMoney(value.Snapshot.PriceCNY), Phone: value.Snapshot.Phone, OpeningPeriods: opening, Media: media, Facilities: facilities, BestTimeToVisit: optionalString(content.bestTimeToVisit), Tips: optionalString(content.tips), FreePolicy: optionalString(content.freePolicy), CollectionHighlights: optionalString(content.collectionHighlights)}
	for index := range media {
		if media[index].Purpose == generated.PublicPoiMediaPurposeCover {
			detail.Cover = &media[index]
			break
		}
	}
	if err := publicCategoryDetails(&detail, value.Snapshot, value.CategoryReference, actual); err != nil {
		return generated.PublicPoiDetail{}, "", err
	}
	return detail, actual, nil
}

func publicCityForSnapshot(value poi.PublicCityReference, expectedID openapi_types.UUID, actual poi.Locale) (generated.PublicCityReference, error) {
	if value.ID != expectedID {
		return generated.PublicCityReference{}, fmt.Errorf("published city identity mismatch: snapshot %s has enriched city %s", expectedID, value.ID)
	}
	return publicCity(value, actual)
}

func publicFacilities(expectedIDs []openapi_types.UUID, values []poi.PublicNamedReference, actual poi.Locale) ([]generated.PublicNamedReference, error) {
	byID := make(map[openapi_types.UUID]poi.PublicNamedReference, len(values))
	for _, value := range values {
		if _, duplicate := byID[value.ID]; duplicate {
			return nil, fmt.Errorf("published facility %s is duplicated", value.ID)
		}
		byID[value.ID] = value
	}
	result := make([]generated.PublicNamedReference, 0, len(expectedIDs))
	seen := make(map[openapi_types.UUID]struct{}, len(expectedIDs))
	for _, expectedID := range expectedIDs {
		if _, duplicate := seen[expectedID]; duplicate {
			return nil, fmt.Errorf("published snapshot facility %s is duplicated", expectedID)
		}
		seen[expectedID] = struct{}{}
		value, exists := byID[expectedID]
		if !exists {
			return nil, fmt.Errorf("published snapshot facility %s is missing enriched facts", expectedID)
		}
		item, err := publicNamedReference(value, actual)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if len(byID) != len(seen) {
		return nil, fmt.Errorf("published facilities contain facts absent from the snapshot")
	}
	return result, nil
}

type localizedContent struct{ name, description, address, summary, seoTitle, seoDescription, bestTimeToVisit, tips, freePolicy, collectionHighlights string }

func localizedPublicContent(snapshot poi.SnapshotV1, requested poi.Locale) (localizedContent, poi.Locale, error) {
	actual := requested
	if !snapshotHasLocalizedBundle(snapshot, actual) {
		actual = "en"
		if !snapshotHasLocalizedBundle(snapshot, actual) {
			return localizedContent{}, "", fmt.Errorf("public POI snapshot has neither requested nor English locale")
		}
	}
	result := localizedContent{}
	for _, translation := range snapshot.Translations {
		if translation.Locale != actual {
			continue
		}
		switch translation.FieldCode {
		case "name":
			result.name = translation.Content
		case "description":
			result.description = translation.Content
		case "address":
			result.address = translation.Content
		case "summary":
			result.summary = translation.Content
		case "seo_title":
			result.seoTitle = translation.Content
		case "seo_description":
			result.seoDescription = translation.Content
		case "best_time_to_visit":
			result.bestTimeToVisit = translation.Content
		case "tips":
			result.tips = translation.Content
		case "free_policy":
			result.freePolicy = translation.Content
		case "collection_highlights":
			result.collectionHighlights = translation.Content
		}
	}
	return result, actual, nil
}

func snapshotHasLocalizedBundle(snapshot poi.SnapshotV1, locale poi.Locale) bool {
	required := map[string]bool{"name": false, "description": false, "address": false, "seo_title": false, "seo_description": false}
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
	return true
}

func publicCategoryDetails(detail *generated.PublicPoiDetail, snapshot poi.SnapshotV1, reference *poi.PublicNamedReference, actual poi.Locale) error {
	publicReference := func(expectedID openapi_types.UUID) (generated.PublicNamedReference, error) {
		if reference == nil {
			return generated.PublicNamedReference{}, fmt.Errorf("public %s snapshot is missing named reference", snapshot.Category)
		}
		if reference.ID != expectedID {
			return generated.PublicNamedReference{}, fmt.Errorf("public %s reference identity mismatch: snapshot %s has enriched reference %s", snapshot.Category, expectedID, reference.ID)
		}
		return publicNamedReference(*reference, actual)
	}
	switch snapshot.Category {
	case poi.CategoryAttraction:
		if snapshot.Attraction == nil {
			return fmt.Errorf("public attraction snapshot is missing category details")
		}
		ref, err := publicReference(snapshot.Attraction.TypeID)
		if err != nil {
			return err
		}
		return detail.CategoryDetails.FromPublicAttractionPoiDetails(generated.PublicAttractionPoiDetails{Category: generated.Attraction, Type: ref, RecommendedDurationMinutes: publicInt32(snapshot.Attraction.RecommendedDurationMinutes)})
	case poi.CategoryRestaurant:
		if snapshot.Restaurant == nil {
			return fmt.Errorf("public restaurant snapshot is missing category details")
		}
		ref, err := publicReference(snapshot.Restaurant.CuisineID)
		if err != nil {
			return err
		}
		value := generated.PublicRestaurantPoiDetails{Category: generated.Restaurant, Cuisine: ref, IsHalal: snapshot.Restaurant.IsHalal, IsVegetarian: snapshot.Restaurant.IsVegetarian}
		if snapshot.Restaurant.PriceRange != nil {
			priceRange := generated.PriceRange(*snapshot.Restaurant.PriceRange)
			value.PriceRange = &priceRange
		}
		return detail.CategoryDetails.FromPublicRestaurantPoiDetails(value)
	case poi.CategoryMuseum:
		if snapshot.Museum == nil {
			return fmt.Errorf("public museum snapshot is missing category details")
		}
		ref, err := publicReference(snapshot.Museum.TypeID)
		if err != nil {
			return err
		}
		return detail.CategoryDetails.FromPublicMuseumPoiDetails(generated.PublicMuseumPoiDetails{Category: generated.Museum, Type: ref, IsFree: snapshot.Museum.IsFree})
	case poi.CategoryShopping:
		if snapshot.Shopping == nil {
			return fmt.Errorf("public shopping snapshot is missing category details")
		}
		ref, err := publicReference(snapshot.Shopping.ShoppingTypeID)
		if err != nil {
			return err
		}
		return detail.CategoryDetails.FromPublicShoppingPoiDetails(generated.PublicShoppingPoiDetails{Category: generated.Shopping, ShoppingType: ref, RepresentativeBrands: append([]string{}, snapshot.Shopping.RepresentativeBrands...), HasDiningArea: snapshot.Shopping.HasDiningArea, HasParking: snapshot.Shopping.HasParking})
	case poi.CategoryExperience:
		if snapshot.Experience == nil {
			return fmt.Errorf("public experience snapshot is missing category details")
		}
		ref, err := publicReference(snapshot.Experience.CategoryID)
		if err != nil {
			return err
		}
		return detail.CategoryDetails.FromPublicExperiencePoiDetails(generated.PublicExperiencePoiDetails{Category: generated.Experience, ExperienceCategory: ref, DurationMinutes: publicInt32(snapshot.Experience.DurationMinutes)})
	case poi.CategoryEmbassy:
		if snapshot.Embassy == nil {
			return fmt.Errorf("public embassy snapshot is missing category details")
		}
		embassy := snapshot.Embassy
		value := generated.PublicEmbassyPoiDetails{Category: generated.Embassy, CountryCode: embassy.CountryCode, MissionType: generated.MissionType(embassy.MissionType), VisaService: embassy.VisaService, Phone: optionalString(embassy.Phone), EmergencyPhone: optionalString(embassy.EmergencyPhone), Website: optionalString(embassy.Website), ConsularHours: optionalString(embassy.ConsularHours), VisaAppointmentUrl: optionalString(embassy.VisaAppointmentURL)}
		if embassy.Email != "" {
			email := openapi_types.Email(embassy.Email)
			value.Email = &email
		}
		return detail.CategoryDetails.FromPublicEmbassyPoiDetails(value)
	default:
		return fmt.Errorf("unsupported public POI category %q", snapshot.Category)
	}
}

func publicOpening(values []poi.SnapshotOpening) ([]generated.PoiOpeningPeriod, error) {
	result := make([]generated.PoiOpeningPeriod, len(values))
	for index, value := range values {
		result[index] = generated.PoiOpeningPeriod{Weekday: int(value.Weekday), OpensAt: value.OpensAt, ClosesAt: value.ClosesAt, CrossesMidnight: value.CrossesMidnight}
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
func publicInt32(value *int32) *int {
	if value == nil {
		return nil
	}
	result := int(*value)
	return &result
}
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func publicLocation(snapshot poi.SnapshotV1) *generated.GeoPoint {
	return &generated.GeoPoint{Latitude: snapshot.Location.Latitude, Longitude: snapshot.Location.Longitude}
}
