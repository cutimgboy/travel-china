package poi

import (
	"sort"

	"github.com/google/uuid"
)

// ApplicableTranslations returns the domain-owned translation projection that
// is safe to carry into mutations and outward-facing representations.
func (p POI) ApplicableTranslations() []Translation {
	translations := make([]Translation, 0, len(p.Translations))
	for _, translation := range p.Translations {
		if validTranslationField(translation.FieldCode) && translationFieldAppliesToCategory(p.Category, translation.FieldCode) {
			translations = append(translations, translation)
		}
	}
	return translations
}

// MutationDraft projects an existing aggregate into a normalized full-draft
// replacement command. Historical fields that violate current category rules
// are intentionally excluded so a successful mutation cleans them up.
func (p POI) MutationDraft() UpdateDraft {
	translations := p.ApplicableTranslations()
	translationInputs := make([]TranslationInput, len(translations))
	for index, translation := range translations {
		translationInputs[index] = TranslationInput{
			Locale: translation.Locale, FieldCode: translation.FieldCode, Content: translation.Content,
			SourceKind: translation.SourceKind, TranslationStatus: translation.TranslationStatus,
			IsManuallyEdited: translation.IsManuallyEdited,
		}
	}
	openingPeriods := make([]OpeningPeriodInput, len(p.OpeningPeriods))
	for index, period := range p.OpeningPeriods {
		openingPeriods[index] = OpeningPeriodInput{
			Weekday: period.Weekday, OpensAt: period.OpensAt, ClosesAt: period.ClosesAt,
			CrossesMidnight: period.CrossesMidnight, ValidFrom: cloneTime(period.ValidFrom), ValidUntil: cloneTime(period.ValidUntil),
		}
	}
	media := make([]MediaInput, len(p.Media))
	for index, link := range p.Media {
		media[index] = MediaInput{
			MediaAssetID: link.MediaAssetID, Purpose: link.Purpose, SortOrder: link.SortOrder,
			CropFocusX: cloneFloat64(link.CropFocusX), CropFocusY: cloneFloat64(link.CropFocusY),
			Translations: make([]MediaTranslationInput, len(link.Translations)),
		}
		for translationIndex, translation := range link.Translations {
			media[index].Translations[translationIndex] = MediaTranslationInput{
				Locale: translation.Locale, Title: translation.Title, AltText: translation.AltText,
			}
		}
	}
	facilities := append([]FacilityLink(nil), p.Facilities...)
	sort.SliceStable(facilities, func(i, j int) bool {
		if facilities[i].SortOrder != facilities[j].SortOrder {
			return facilities[i].SortOrder < facilities[j].SortOrder
		}
		return facilities[i].FacilityID.String() < facilities[j].FacilityID.String()
	})
	facilityIDs := make([]uuid.UUID, len(facilities))
	for index, facility := range facilities {
		facilityIDs[index] = facility.FacilityID
	}

	return UpdateDraft{
		CityID: p.CityID, Category: p.Category, Location: clonePoint(p.Location), Phone: cloneString(p.Phone),
		PriceCNY: cloneMoney(p.PriceCNY), PriceRange: cloneInt16(p.PriceRange), SortOrder: p.SortOrder,
		SubTypeID: cloneUUID(p.SubTypeID), CuisineID: cloneUUID(p.CuisineID), ShoppingID: cloneUUID(p.ShoppingID),
		ExperienceID: cloneUUID(p.ExperienceID), IsHalal: cloneBool(p.IsHalal), IsVegetarian: cloneBool(p.IsVegetarian),
		RecommendedDurationMinutes: cloneInt32(p.RecommendedDurationMinutes),
		RepresentativeBrands:       append([]string(nil), p.RepresentativeBrands...),
		HasDiningArea:              cloneBool(p.HasDiningArea), HasParking: cloneBool(p.HasParking), DurationMinutes: cloneInt32(p.DurationMinutes),
		Translations: translationInputs, OpeningPeriods: openingPeriods, Media: media, FacilityIDs: facilityIDs,
		Embassy: mutationEmbassy(p.Embassy),
	}
}

func mutationEmbassy(value *Embassy) *EmbassyInput {
	if value == nil {
		return nil
	}
	return &EmbassyInput{
		CountryCode: value.CountryCode, MissionType: value.MissionType, Phone: value.Phone,
		EmergencyPhone: value.EmergencyPhone, Website: value.Website, Email: value.Email,
		ConsularHours: value.ConsularHours, VisaService: value.VisaService, VisaAppointmentURL: value.VisaAppointmentURL,
	}
}
