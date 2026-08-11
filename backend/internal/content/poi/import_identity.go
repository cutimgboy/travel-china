package poi

import (
	"errors"

	"github.com/google/uuid"
)

const importPOIIdentityPrefix = "travel-china:poi-import:"

func importPOIID(importRecordID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(importPOIIdentityPrefix+importRecordID.String()))
}

func isNotFound(err error) bool {
	var domainErr *DomainError
	return errors.As(err, &domainErr) && domainErr.Code == CodeReferenceNotFound
}

func compatibleImportPOI(existing POI, cmd ImportDraft) bool {
	return existing.CityID == cmd.CityID && existing.Category == cmd.Category
}

func ComparableFieldsFromPOI(value POI) ComparableFields {
	result := ComparableFields{
		ID: value.ID, CityID: value.CityID, Category: value.Category, Version: value.Version,
		Location: clonePoint(value.Location), PriceCNY: cloneMoney(value.PriceCNY), PriceRange: cloneInt16(value.PriceRange), Phone: cloneString(value.Phone),
		OpeningPeriods: append([]OpeningPeriod(nil), value.OpeningPeriods...), SubTypeID: cloneUUID(value.SubTypeID), CuisineID: cloneUUID(value.CuisineID),
		ShoppingID: cloneUUID(value.ShoppingID), ExperienceID: cloneUUID(value.ExperienceID), IsHalal: cloneBool(value.IsHalal), IsVegetarian: cloneBool(value.IsVegetarian),
		DurationMinutes: cloneInt32(value.DurationMinutes), RecommendedMinutes: cloneInt32(value.RecommendedDurationMinutes),
		RepresentativeBrands: append([]string(nil), value.RepresentativeBrands...), HasDiningArea: cloneBool(value.HasDiningArea), HasParking: cloneBool(value.HasParking),
	}
	for _, translation := range value.Translations {
		if translation.Locale != "zh" {
			continue
		}
		switch translation.FieldCode {
		case "name":
			result.ChineseName = translation.Content
		case "address":
			result.ChineseAddress = translation.Content
		case "summary":
			result.ChineseSummary = translation.Content
		}
	}
	return result
}
