package poi

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type PublicationStatus string

const (
	PublicationOnline  PublicationStatus = "online"
	PublicationOffline PublicationStatus = "offline"
)

type PublishCommand struct {
	POIID           uuid.UUID
	ExpectedVersion int64
	IdempotencyKey  string
}

type Publication struct {
	ID                uuid.UUID
	POIID             uuid.UUID
	PublicationNumber int64
	SourcePOIVersion  int64
	SchemaVersion     int
	Status            PublicationStatus
	CityID            uuid.UUID
	Category          Category
	Location          *GeoPoint
	SortOrder         int32
	Snapshot          SnapshotV1
	PublishedByID     uuid.UUID
	RequestID         string
	IdempotencyKey    string
	PublishedAt       time.Time
}

var requiredPublicationTranslationFields = [...]struct {
	code string
	json string
}{
	{code: "name", json: "name"},
	{code: "description", json: "description"},
	{code: "address", json: "address"},
	{code: "seo_title", json: "seoTitle"},
	{code: "seo_description", json: "seoDescription"},
}

func (s *Service) Publish(ctx context.Context, actor Actor, cmd PublishCommand) (Publication, error) {
	if err := validateActor(actor); err != nil {
		return Publication{}, err
	}
	if err := validatePublicationActionInput(cmd.POIID, cmd.ExpectedVersion, cmd.IdempotencyKey); err != nil {
		return Publication{}, err
	}
	var result Publication
	err := s.store.InTx(ctx, func(ctx context.Context, base TxStore) error {
		tx, ok := base.(PublicationTxStore)
		if !ok {
			return fmt.Errorf("POI store does not implement publication transactions")
		}
		if replay, found, err := findPublicationReplay(ctx, tx, cmd.IdempotencyKey, PublicationOnline, cmd.POIID, cmd.ExpectedVersion); err != nil {
			return err
		} else if found {
			result = replay
			return nil
		}
		current, err := tx.LockPOIForPublication(ctx, cmd.POIID)
		if err != nil {
			return err
		}
		if replay, found, err := findPublicationReplay(ctx, tx, cmd.IdempotencyKey, PublicationOnline, cmd.POIID, cmd.ExpectedVersion); err != nil {
			return err
		} else if found {
			result = replay
			return nil
		}
		if current.DeletedAt != nil {
			return domainError(CodeReferenceDeleted, "id", cmd.POIID.String())
		}
		if current.Version != cmd.ExpectedVersion {
			return versionConflict(current.Version)
		}
		if current.Status != StatusDraft && current.Status != StatusOffline && current.Status != StatusOnline {
			return domainError(CodePublicationStateConflict, "status", string(current.Status))
		}
		fieldErrors, err := validatePublicationAggregate(ctx, tx, current)
		if err != nil {
			return err
		}
		if len(fieldErrors) != 0 {
			return &PublicationValidationError{Fields: fieldErrors}
		}
		snapshot, err := NewSnapshotV1(current)
		if err != nil {
			return err
		}
		number, err := tx.NextPublicationNumber(ctx, current.ID)
		if err != nil {
			return err
		}
		now := s.now().UTC()
		metadata := s.requestMetadata(ctx)
		if metadata.RequestID == "" {
			metadata.RequestID = "unknown"
		}
		result = Publication{
			ID: s.newID(), POIID: current.ID, PublicationNumber: number,
			SourcePOIVersion: current.Version, SchemaVersion: SnapshotSchemaVersion,
			Status: PublicationOnline, CityID: current.CityID, Category: current.Category,
			Location: clonePoint(current.Location), SortOrder: current.SortOrder, Snapshot: snapshot,
			PublishedByID: actor.ID, RequestID: metadata.RequestID,
			IdempotencyKey: cmd.IdempotencyKey, PublishedAt: now,
		}
		if err := tx.InsertPublication(ctx, result); err != nil {
			return err
		}
		after := current
		after.Status = StatusOnline
		after.Version++
		after.CurrentPublicationID = &result.ID
		after.UpdatedAt = now
		after.UpdatedByID = &actor.ID
		updated, err := tx.UpdatePOI(ctx, after, current.Version)
		if err != nil {
			return err
		}
		if !updated {
			return versionConflict(current.Version)
		}
		return s.appendPublicationMutation(ctx, tx, actor, current, after, result, StatusActionPublished, "poi.published", "content.poi.published")
	})
	if err != nil {
		return Publication{}, err
	}
	return result, nil
}

func (s *Service) Offline(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64, key string) (Publication, error) {
	if err := validateActor(actor); err != nil {
		return Publication{}, err
	}
	if err := validatePublicationActionInput(id, expectedVersion, key); err != nil {
		return Publication{}, err
	}
	var result Publication
	err := s.store.InTx(ctx, func(ctx context.Context, base TxStore) error {
		tx, ok := base.(PublicationTxStore)
		if !ok {
			return fmt.Errorf("POI store does not implement publication transactions")
		}
		if replay, found, err := findPublicationReplay(ctx, tx, key, PublicationOffline, id, expectedVersion); err != nil {
			return err
		} else if found {
			result = replay
			return nil
		}
		current, err := tx.LockPOIForPublication(ctx, id)
		if err != nil {
			return err
		}
		if replay, found, err := findPublicationReplay(ctx, tx, key, PublicationOffline, id, expectedVersion); err != nil {
			return err
		} else if found {
			result = replay
			return nil
		}
		if current.DeletedAt != nil {
			return domainError(CodeReferenceDeleted, "id", id.String())
		}
		if current.Version != expectedVersion {
			return versionConflict(current.Version)
		}
		if current.Status != StatusOnline || current.CurrentPublicationID == nil {
			return domainError(CodePublicationStateConflict, "status", string(current.Status))
		}
		previous, err := tx.FindPublicationByID(ctx, *current.CurrentPublicationID)
		if err != nil {
			return err
		}
		if previous.POIID != current.ID || previous.Status != PublicationOnline || previous.SchemaVersion != SnapshotSchemaVersion {
			return domainError(CodePublicationStateConflict, "currentPublicationId", current.CurrentPublicationID.String())
		}
		number, err := tx.NextPublicationNumber(ctx, current.ID)
		if err != nil {
			return err
		}
		now := s.now().UTC()
		metadata := s.requestMetadata(ctx)
		if metadata.RequestID == "" {
			metadata.RequestID = "unknown"
		}
		result = Publication{
			ID: s.newID(), POIID: current.ID, PublicationNumber: number,
			SourcePOIVersion: current.Version, SchemaVersion: previous.SchemaVersion,
			Status: PublicationOffline, CityID: previous.CityID, Category: previous.Category,
			Location: clonePoint(previous.Location), SortOrder: previous.SortOrder, Snapshot: previous.Snapshot,
			PublishedByID: actor.ID, RequestID: metadata.RequestID,
			IdempotencyKey: key, PublishedAt: now,
		}
		if err := tx.InsertPublication(ctx, result); err != nil {
			return err
		}
		after := current
		after.Status = StatusOffline
		after.Version++
		after.CurrentPublicationID = &result.ID
		after.UpdatedAt = now
		after.UpdatedByID = &actor.ID
		updated, err := tx.UpdatePOI(ctx, after, current.Version)
		if err != nil {
			return err
		}
		if !updated {
			return versionConflict(current.Version)
		}
		return s.appendPublicationMutation(ctx, tx, actor, current, after, result, StatusActionOfflined, "poi.offlined", "content.poi.offlined")
	})
	if err != nil {
		return Publication{}, err
	}
	return result, nil
}

func validatePublicationActionInput(id uuid.UUID, expectedVersion int64, key string) error {
	if id == uuid.Nil {
		return domainError(CodeReferenceNotFound, "id", "empty")
	}
	if expectedVersion < 1 {
		return domainError(CodeFieldInvalid, "version", "must be positive")
	}
	if strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 200 {
		return domainError(CodeFieldInvalid, "idempotencyKey", "must contain 1 to 200 characters")
	}
	return nil
}

func publicationActionMatches(publication Publication, status PublicationStatus, id uuid.UUID, expectedVersion int64) bool {
	return publication.Status == status && publication.POIID == id && publication.SourcePOIVersion == expectedVersion
}

func findPublicationReplay(ctx context.Context, tx PublicationTxStore, key string, status PublicationStatus, id uuid.UUID, expectedVersion int64) (Publication, bool, error) {
	replay, found, err := tx.FindPublicationByIdempotencyKey(ctx, key)
	if err != nil || !found {
		return Publication{}, false, err
	}
	if !publicationActionMatches(replay, status, id, expectedVersion) {
		return Publication{}, false, domainError(CodeIdempotencyConflict, "idempotencyKey", key)
	}
	return replay, true, nil
}

func validatePublicationAggregate(ctx context.Context, tx PublicationTxStore, value POI) ([]PublicationFieldError, error) {
	fields := make([]PublicationFieldError, 0)
	city, err := tx.LockCity(ctx, value.CityID)
	if err != nil {
		return nil, err
	}
	if !city.Exists || city.Deleted || city.Status != "online" {
		fields = append(fields, PublicationFieldError{Field: "cityId", Code: "reference_invalid"})
	}
	if value.Location == nil {
		fields = append(fields, PublicationFieldError{Field: "location", Code: "required"})
	} else {
		if math.IsNaN(value.Location.Longitude) || math.IsInf(value.Location.Longitude, 0) || value.Location.Longitude < -180 || value.Location.Longitude > 180 {
			fields = append(fields, PublicationFieldError{Field: "location.longitude", Code: "invalid"})
		}
		if math.IsNaN(value.Location.Latitude) || math.IsInf(value.Location.Latitude, 0) || value.Location.Latitude < -90 || value.Location.Latitude > 90 {
			fields = append(fields, PublicationFieldError{Field: "location.latitude", Code: "invalid"})
		}
	}

	translations := make(map[string]Translation, len(value.Translations))
	for _, translation := range value.ApplicableTranslations() {
		translations[translation.Locale+"\x00"+translation.FieldCode] = translation
	}
	for _, locale := range RequiredLocales {
		for _, required := range requiredPublicationTranslationFields {
			translation, exists := translations[string(locale)+"\x00"+required.code]
			field := "translations." + string(locale) + "." + required.json
			if !exists || strings.TrimSpace(translation.Content) == "" {
				fields = append(fields, PublicationFieldError{Field: field, Code: "required"})
			} else if translation.TranslationStatus != "approved" {
				fields = append(fields, PublicationFieldError{Field: field, Code: "not_approved"})
			}
		}
	}
	optionalTranslations := value.ApplicableTranslations()
	sort.Slice(optionalTranslations, func(i, j int) bool {
		leftLocale, rightLocale := Locale(optionalTranslations[i].Locale), Locale(optionalTranslations[j].Locale)
		if leftLocale != rightLocale {
			return localeIndex(leftLocale) < localeIndex(rightLocale)
		}
		return optionalTranslations[i].FieldCode < optionalTranslations[j].FieldCode
	})
	for _, translation := range optionalTranslations {
		if isRequiredPublicationTranslation(translation.FieldCode) || translation.TranslationStatus == "approved" {
			continue
		}
		fields = append(fields, PublicationFieldError{
			Field: "translations." + translation.Locale + "." + publicationJSONField(translation.FieldCode), Code: "not_approved",
		})
	}

	media := append([]MediaLink(nil), value.Media...)
	sort.Slice(media, func(i, j int) bool {
		if media[i].Purpose != media[j].Purpose {
			return media[i].Purpose < media[j].Purpose
		}
		if media[i].SortOrder != media[j].SortOrder {
			return media[i].SortOrder < media[j].SortOrder
		}
		return media[i].MediaAssetID.String() < media[j].MediaAssetID.String()
	})
	var cover *MediaLink
	for index := range media {
		link := &media[index]
		ref, err := tx.LockMedia(ctx, link.MediaAssetID)
		if err != nil {
			return nil, err
		}
		field := fmt.Sprintf("media.%d", index)
		if link.Purpose == "cover" {
			field = "media.cover"
			if cover == nil {
				cover = link
			}
		}
		if !publishableMedia(ref) {
			fields = append(fields, PublicationFieldError{Field: field, Code: "not_publishable"})
		}
	}
	if cover == nil {
		fields = append(fields, PublicationFieldError{Field: "media.cover", Code: "required"})
	} else {
		altByLocale := make(map[string]string, len(cover.Translations))
		for _, translation := range cover.Translations {
			altByLocale[translation.Locale] = translation.AltText
		}
		for _, locale := range RequiredLocales {
			if strings.TrimSpace(altByLocale[string(locale)]) == "" {
				fields = append(fields, PublicationFieldError{Field: "media.cover.altText." + string(locale), Code: "required"})
			}
		}
	}

	if err := validatePublicationCategory(ctx, tx, value, &fields); err != nil {
		return nil, err
	}
	for index, facility := range value.Facilities {
		ref, err := tx.LockDictionary(ctx, DictionaryFacility, facility.FacilityID)
		if err != nil {
			return nil, err
		}
		appendDictionaryPublicationError(&fields, fmt.Sprintf("facilityIds.%d", index), DictionaryFacility, value.Category, ref, false)
	}
	return fields, nil
}

func isRequiredPublicationTranslation(field string) bool {
	for _, required := range requiredPublicationTranslationFields {
		if field == required.code {
			return true
		}
	}
	return false
}

func publicationJSONField(field string) string {
	parts := strings.Split(field, "_")
	for index := 1; index < len(parts); index++ {
		if parts[index] != "" {
			parts[index] = strings.ToUpper(parts[index][:1]) + parts[index][1:]
		}
	}
	return strings.Join(parts, "")
}

func validatePublicationCategory(ctx context.Context, tx PublicationTxStore, value POI, fields *[]PublicationFieldError) error {
	var id *uuid.UUID
	var kind DictionaryKind
	var field string
	var categoryAware bool
	switch value.Category {
	case CategoryAttraction, CategoryMuseum:
		id, kind, field, categoryAware = value.SubTypeID, DictionaryType, "subTypeId", true
	case CategoryRestaurant:
		id, kind, field = value.CuisineID, DictionaryCuisine, "cuisineId"
	case CategoryShopping:
		id, kind, field = value.ShoppingID, DictionaryShoppingType, "shoppingTypeId"
	case CategoryExperience:
		id, kind, field = value.ExperienceID, DictionaryExperienceCategory, "experienceCategoryId"
	case CategoryEmbassy:
		if value.Embassy == nil {
			*fields = append(*fields, PublicationFieldError{Field: "embassy", Code: "required"})
		} else {
			issues, validContact := validateEmbassyDetails(embassyDetails{
				CountryCode:        value.Embassy.CountryCode,
				MissionType:        value.Embassy.MissionType,
				Phone:              value.Embassy.Phone,
				EmergencyPhone:     value.Embassy.EmergencyPhone,
				Website:            value.Embassy.Website,
				Email:              value.Embassy.Email,
				VisaAppointmentURL: value.Embassy.VisaAppointmentURL,
			})
			for _, issue := range issues {
				*fields = append(*fields, PublicationFieldError{Field: issue.field, Code: "invalid"})
			}
			if !validContact {
				*fields = append(*fields, PublicationFieldError{Field: "embassy.contact", Code: "required"})
			}
		}
		return nil
	default:
		*fields = append(*fields, PublicationFieldError{Field: "category", Code: "invalid"})
		return nil
	}
	if id == nil {
		*fields = append(*fields, PublicationFieldError{Field: field, Code: "required"})
		return nil
	}
	ref, err := tx.LockDictionary(ctx, kind, *id)
	if err != nil {
		return err
	}
	appendDictionaryPublicationError(fields, field, kind, value.Category, ref, categoryAware)
	return nil
}

func appendDictionaryPublicationError(fields *[]PublicationFieldError, field string, kind DictionaryKind, category Category, ref DictionaryRef, categoryAware bool) {
	switch {
	case ref.ID == uuid.Nil || ref.Kind != kind || (categoryAware && ref.Category != category):
		*fields = append(*fields, PublicationFieldError{Field: field, Code: "reference_invalid"})
	case !ref.Active:
		*fields = append(*fields, PublicationFieldError{Field: field, Code: "inactive"})
	case !ref.PublicationReady:
		*fields = append(*fields, PublicationFieldError{Field: field, Code: "translations_incomplete"})
	}
}

func publishableMedia(ref MediaReferenceState) bool {
	return ref.Exists && !ref.Deleted && ref.RightsStatus == "cleared" && ref.PublicationStatus == "public" && ref.ProcessingStatus == "ready"
}

func (s *Service) appendPublicationMutation(ctx context.Context, tx TxStore, actor Actor, before, after POI, publication Publication, statusAction StatusAction, auditAction, eventKind string) error {
	now := s.now().UTC()
	metadata := s.requestMetadata(ctx)
	if metadata.RequestID == "" {
		metadata.RequestID = "unknown"
	}
	beforeState, err := auditState(&before)
	if err != nil {
		return err
	}
	afterState, err := auditState(&after)
	if err != nil {
		return err
	}
	actorID := actor.ID
	if err := tx.AppendStatusLog(ctx, StatusLog{
		ID: s.newID(), POIID: after.ID, ActorID: &actorID, ActorName: actor.Name,
		Action: statusAction, BeforeVersion: before.Version, AfterVersion: after.Version,
		BeforeState: beforeState, AfterState: afterState, RequestID: metadata.RequestID,
		ClientIP: metadata.ClientIP, OccurredAt: now,
	}); err != nil {
		return err
	}
	if err := tx.AppendAudit(ctx, AuditEntry{
		ID: s.newID(), ActorID: &actorID, ActorName: actor.Name, Action: auditAction,
		ObjectKind: "poi", ObjectID: after.ID, BeforeVersion: before.Version, AfterVersion: after.Version,
		BeforeState: beforeState, AfterState: afterState, RequestID: metadata.RequestID,
		ClientIP: metadata.ClientIP, OccurredAt: now,
	}); err != nil {
		return err
	}
	publicationNumber := publication.PublicationNumber
	publicationStatus := publication.Status
	schemaVersion := publication.SchemaVersion
	sourcePOIVersion := publication.SourcePOIVersion
	return tx.EnqueueOutbox(ctx, OutboxEvent{
		ID: s.newID(), Kind: eventKind, AggregateID: after.ID, Version: after.Version,
		PublicationID: &publication.ID, PublicationNumber: &publicationNumber,
		PublicationStatus: &publicationStatus, SchemaVersion: &schemaVersion,
		SourcePOIVersion: &sourcePOIVersion, OccurredAt: now,
	})
}

func (p Publication) MarshalSnapshot() ([]byte, error) {
	return json.Marshal(p.Snapshot)
}
