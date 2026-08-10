package poi

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/google/uuid"
)

// auditState is deliberately private: audit JSON is a persistence fact, not a
// public API contract. Its explicit DTO keeps field names and ordering stable.
func auditState(value *POI) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	translations := append([]Translation(nil), value.Translations...)
	sort.Slice(translations, func(i, j int) bool {
		if translations[i].Locale != translations[j].Locale {
			return translations[i].Locale < translations[j].Locale
		}
		if translations[i].FieldCode != translations[j].FieldCode {
			return translations[i].FieldCode < translations[j].FieldCode
		}
		return translations[i].ID.String() < translations[j].ID.String()
	})
	openings := append([]OpeningPeriod(nil), value.OpeningPeriods...)
	sort.Slice(openings, func(i, j int) bool {
		if openings[i].Weekday != openings[j].Weekday {
			return openings[i].Weekday < openings[j].Weekday
		}
		if openings[i].PeriodOrder != openings[j].PeriodOrder {
			return openings[i].PeriodOrder < openings[j].PeriodOrder
		}
		if dateText(openings[i].ValidFrom) != dateText(openings[j].ValidFrom) {
			return dateText(openings[i].ValidFrom) < dateText(openings[j].ValidFrom)
		}
		return openings[i].ID.String() < openings[j].ID.String()
	})
	media := append([]MediaLink(nil), value.Media...)
	for i := range media {
		media[i].Translations = append([]MediaTranslation(nil), media[i].Translations...)
		sort.Slice(media[i].Translations, func(a, b int) bool {
			if media[i].Translations[a].Locale != media[i].Translations[b].Locale {
				return media[i].Translations[a].Locale < media[i].Translations[b].Locale
			}
			return media[i].Translations[a].ID.String() < media[i].Translations[b].ID.String()
		})
	}
	sort.Slice(media, func(i, j int) bool {
		if media[i].Purpose != media[j].Purpose {
			return media[i].Purpose < media[j].Purpose
		}
		if media[i].SortOrder != media[j].SortOrder {
			return media[i].SortOrder < media[j].SortOrder
		}
		return media[i].ID.String() < media[j].ID.String()
	})
	facilities := append([]FacilityLink(nil), value.Facilities...)
	sort.Slice(facilities, func(i, j int) bool {
		if facilities[i].SortOrder != facilities[j].SortOrder {
			return facilities[i].SortOrder < facilities[j].SortOrder
		}
		return facilities[i].FacilityID.String() < facilities[j].FacilityID.String()
	})
	translationState := make([]map[string]any, len(translations))
	for i, item := range translations {
		translationState[i] = map[string]any{"id": item.ID.String(), "locale": item.Locale, "fieldCode": item.FieldCode, "content": item.Content, "sourceKind": item.SourceKind, "translationStatus": item.TranslationStatus, "isManuallyEdited": item.IsManuallyEdited}
	}
	openingState := make([]map[string]any, len(openings))
	for i, item := range openings {
		openingState[i] = map[string]any{"id": item.ID.String(), "weekday": item.Weekday, "periodOrder": item.PeriodOrder, "opensAt": item.OpensAt.Format("15:04:05"), "closesAt": item.ClosesAt.Format("15:04:05"), "crossesMidnight": item.CrossesMidnight, "validFrom": dateText(item.ValidFrom), "validUntil": dateText(item.ValidUntil)}
	}
	mediaState := make([]map[string]any, len(media))
	for i, item := range media {
		mt := make([]map[string]any, len(item.Translations))
		for j, translation := range item.Translations {
			mt[j] = map[string]any{"id": translation.ID.String(), "locale": translation.Locale, "title": translation.Title, "altText": translation.AltText}
		}
		mediaState[i] = map[string]any{"id": item.ID.String(), "mediaAssetId": item.MediaAssetID.String(), "purpose": item.Purpose, "sortOrder": item.SortOrder, "translations": mt}
	}
	facilityState := make([]map[string]any, len(facilities))
	for i, item := range facilities {
		facilityState[i] = map[string]any{"id": item.ID.String(), "facilityId": item.FacilityID.String(), "sortOrder": item.SortOrder}
	}
	state := map[string]any{"snapshotVersion": 1, "id": value.ID.String(), "cityId": value.CityID.String(), "category": value.Category, "status": value.Status, "version": value.Version, "priceCny": value.PriceCNY, "priceRange": value.PriceRange, "subTypeId": uuidText(value.SubTypeID), "cuisineId": uuidText(value.CuisineID), "shoppingId": uuidText(value.ShoppingID), "experienceId": uuidText(value.ExperienceID), "translations": translationState, "openingPeriods": openingState, "media": mediaState, "facilities": facilityState}
	if value.Embassy != nil {
		state["embassy"] = map[string]any{"id": value.Embassy.ID.String(), "countryCode": value.Embassy.CountryCode, "missionType": value.Embassy.MissionType, "phone": value.Embassy.Phone, "emergencyPhone": value.Embassy.EmergencyPhone, "website": value.Embassy.Website, "email": value.Embassy.Email, "consularHours": value.Embassy.ConsularHours, "visaService": value.Embassy.VisaService, "visaAppointmentUrl": value.Embassy.VisaAppointmentURL}
	}
	return json.Marshal(state)
}

func dateText(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}

func uuidText(value *uuid.UUID) string {
	if value == nil {
		return ""
	}
	return value.String()
}
