package poi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
)

type IDGenerator func() uuid.UUID
type Clock func() time.Time
type RequestMetadata struct {
	RequestID string
	ClientIP  netip.Addr
}

type RequestMetadataProvider func(context.Context) RequestMetadata

type Service struct {
	store           Store
	newID           IDGenerator
	now             Clock
	requestMetadata RequestMetadataProvider
}

func NewService(store Store, newID IDGenerator, now Clock, requestMetadata RequestMetadataProvider) *Service {
	if newID == nil {
		newID = uuid.New
	}
	if now == nil {
		now = time.Now
	}
	if requestMetadata == nil {
		requestMetadata = func(context.Context) RequestMetadata { return RequestMetadata{RequestID: "unknown"} }
	}
	return &Service{store: store, newID: newID, now: now, requestMetadata: requestMetadata}
}

func (s *Service) GetDraft(ctx context.Context, actor Actor, id uuid.UUID) (POI, error) {
	if err := validateActor(actor); err != nil {
		return POI{}, err
	}
	value, err := s.LoadDraft(ctx, id)
	if err != nil {
		return POI{}, err
	}
	if err := s.appendReadAudit(ctx, actor, "poi.read", "poi", id, map[string]any{"id": id}); err != nil {
		return POI{}, err
	}
	return value, nil
}

// LoadDraft supports mutation transports that need the current representation
// before issuing an optimistic write. User-visible reads must use GetDraft so
// their actor and request metadata are audited.
func (s *Service) LoadDraft(ctx context.Context, id uuid.UUID) (POI, error) {
	value, err := s.store.GetPOI(ctx, id)
	if err != nil {
		return POI{}, err
	}
	if value.DeletedAt != nil {
		return POI{}, domainError(CodeReferenceDeleted, "id", id.String())
	}
	return value, nil
}

func (s *Service) ListDrafts(ctx context.Context, actor Actor, filter AdminListFilter) (POIPage, error) {
	if err := validateActor(actor); err != nil {
		return POIPage{}, err
	}
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	if filter.Sort == "" {
		filter.Sort = AdminSortOrder
	}
	if filter.Sort != AdminSortOrder && filter.Sort != AdminSortUpdatedAt {
		return POIPage{}, domainError(CodeFieldInvalid, "sort", string(filter.Sort))
	}
	if filter.After != nil && filter.After.Sort != filter.Sort {
		return POIPage{}, domainError(CodeFieldInvalid, "cursor", "cursor sort does not match requested sort")
	}
	page, err := s.store.ListDrafts(ctx, filter)
	if err != nil {
		return POIPage{}, err
	}
	state := struct {
		CityID        *uuid.UUID    `json:"cityId,omitempty"`
		Category      *Category     `json:"category,omitempty"`
		Status        *Status       `json:"status,omitempty"`
		Keyword       string        `json:"keyword,omitempty"`
		DictionaryID  *uuid.UUID    `json:"dictionaryId,omitempty"`
		FacilityID    *uuid.UUID    `json:"facilityId,omitempty"`
		Sort          AdminListSort `json:"sort"`
		Limit         int           `json:"limit"`
		CursorPresent bool          `json:"cursorPresent"`
		ResultCount   int           `json:"resultCount"`
	}{filter.CityID, filter.Category, filter.Status, filter.Keyword, filter.DictionaryID, filter.FacilityID, filter.Sort, filter.Limit, filter.After != nil, len(page.Items)}
	action := "poi.listed"
	if filter.CityID != nil || filter.Category != nil || filter.Status != nil || filter.Keyword != "" || filter.DictionaryID != nil || filter.FacilityID != nil {
		action = "poi.searched"
	}
	if err := s.appendReadAudit(ctx, actor, action, "poi_collection", uuid.Nil, state); err != nil {
		return POIPage{}, err
	}
	return page, nil
}
func (s *Service) ListDictionaries(ctx context.Context, actor Actor, locale string, limit int, after *DictionaryCursor) (DictionaryPage, error) {
	if err := validateActor(actor); err != nil {
		return DictionaryPage{}, err
	}
	page, err := s.store.ListDictionaries(ctx, locale, limit, after)
	if err != nil {
		return DictionaryPage{}, err
	}
	state := struct {
		Locale        string `json:"locale"`
		Limit         int    `json:"limit"`
		CursorPresent bool   `json:"cursorPresent"`
		ResultCount   int    `json:"resultCount"`
	}{locale, limit, after != nil, len(page.Items)}
	if err := s.appendReadAudit(ctx, actor, "poi.dictionaries.viewed", "poi_dictionary_collection", uuid.Nil, state); err != nil {
		return DictionaryPage{}, err
	}
	return page, nil
}
func (s *Service) ListEditorReferences(ctx context.Context, actor Actor, locale string, limit int, after *EditorReferenceCursor) (EditorReferencePage, error) {
	if err := validateActor(actor); err != nil {
		return EditorReferencePage{}, err
	}
	page, err := s.store.ListEditorReferences(ctx, locale, limit, after)
	if err != nil {
		return EditorReferencePage{}, err
	}
	state := struct {
		Locale        string `json:"locale"`
		Limit         int    `json:"limit"`
		CursorPresent bool   `json:"cursorPresent"`
		ResultCount   int    `json:"resultCount"`
	}{locale, limit, after != nil, len(page.Items)}
	if err := s.appendReadAudit(ctx, actor, "poi.editor_references.viewed", "poi_editor_reference_collection", uuid.Nil, state); err != nil {
		return EditorReferencePage{}, err
	}
	return page, nil
}
func (s *Service) ListStatusLog(ctx context.Context, actor Actor, id uuid.UUID, limit int, after *StatusLogCursor) (StatusLogPage, error) {
	if err := validateActor(actor); err != nil {
		return StatusLogPage{}, err
	}
	page, err := s.store.ListStatusLog(ctx, id, limit, after)
	if err != nil {
		return StatusLogPage{}, err
	}
	state := struct {
		POIID         uuid.UUID `json:"poiId"`
		Limit         int       `json:"limit"`
		CursorPresent bool      `json:"cursorPresent"`
		ResultCount   int       `json:"resultCount"`
	}{id, limit, after != nil, len(page.Items)}
	if err := s.appendReadAudit(ctx, actor, "poi.status_log.viewed", "poi_status_log", id, state); err != nil {
		return StatusLogPage{}, err
	}
	return page, nil
}

func (s *Service) appendReadAudit(ctx context.Context, actor Actor, action, objectKind string, objectID uuid.UUID, safeState any) error {
	afterState, err := json.Marshal(safeState)
	if err != nil {
		return err
	}
	metadata := s.requestMetadata(ctx)
	if metadata.RequestID == "" {
		metadata.RequestID = "unknown"
	}
	actorID := actor.ID
	return s.store.AppendAudit(ctx, AuditEntry{
		ID: s.newID(), ActorID: &actorID, ActorName: actor.Name,
		Action: action, ObjectKind: objectKind, ObjectID: objectID,
		AfterState: afterState, RequestID: metadata.RequestID, ClientIP: metadata.ClientIP,
		OccurredAt: s.now().UTC(),
	})
}

func (s *Service) CreateDraft(ctx context.Context, actor Actor, cmd CreateDraft) (POI, error) {
	return s.createDraft(ctx, actor, cmd, s.newID())
}

func (s *Service) createDraft(ctx context.Context, actor Actor, cmd CreateDraft, poiID uuid.UUID) (POI, error) {
	if err := validateActor(actor); err != nil {
		return POI{}, err
	}
	cmd, normalizedPhone, err := normalizeAndValidateCreate(cmd)
	if err != nil {
		return POI{}, err
	}
	created := POI{}
	err = s.store.InTx(ctx, func(ctx context.Context, tx TxStore) error {
		if err := validateReferences(ctx, tx, cmd); err != nil {
			return err
		}
		now := s.now().UTC()
		actorID := actor.ID
		created = poiFromCreate(poiID, actorID, now, cmd, cmd.Phone, normalizedPhone)
		if err := tx.CreatePOI(ctx, created); err != nil {
			return err
		}
		if err := s.replaceOwnedRelations(ctx, tx, actorID, now, &created, cmd); err != nil {
			return err
		}
		return s.appendMutation(ctx, tx, actor, nil, created, StatusActionCreated, "poi.created", "content.poi.draft.created")
	})
	if err != nil {
		return POI{}, err
	}
	return created, nil
}

func (s *Service) UpdateDraft(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64, update UpdateDraft) (POI, error) {
	if err := validateActor(actor); err != nil {
		return POI{}, err
	}
	cmd, normalizedPhone, err := normalizeAndValidateCreate(CreateDraft(update))
	if err != nil {
		return POI{}, err
	}
	updated := POI{}
	err = s.store.InTx(ctx, func(ctx context.Context, tx TxStore) error {
		current, err := tx.GetPOI(ctx, id)
		if err != nil {
			return err
		}
		if current.DeletedAt != nil {
			return domainError(CodeReferenceDeleted, "id", id.String())
		}
		if current.Version != expectedVersion {
			return versionConflict(current.Version)
		}
		if current.Category != cmd.Category {
			return domainError(CodeCategoryLocked, "category", fmt.Sprintf("current=%s requested=%s", current.Category, cmd.Category))
		}
		if err := validateReferences(ctx, tx, cmd); err != nil {
			return err
		}
		now := s.now().UTC()
		actorID := actor.ID
		updated = poiFromCreate(current.ID, actorID, now, cmd, cmd.Phone, normalizedPhone)
		updated.Status = current.Status
		updated.Version = current.Version + 1
		updated.RatingTenths = current.RatingTenths
		updated.ReviewCount = current.ReviewCount
		updated.CashbackBasisPoints = current.CashbackBasisPoints
		updated.CurrentPublicationID = current.CurrentPublicationID
		updated.CreatedByID = current.CreatedByID
		updated.CreatedAt = current.CreatedAt
		ok, err := tx.UpdatePOI(ctx, updated, expectedVersion)
		if err != nil {
			return err
		}
		if !ok {
			latest, readErr := tx.GetPOI(ctx, id)
			if readErr != nil {
				return readErr
			}
			return versionConflict(latest.Version)
		}
		if err := s.replaceOwnedRelations(ctx, tx, actorID, now, &updated, cmd); err != nil {
			return err
		}
		return s.appendMutation(ctx, tx, actor, &current, updated, StatusActionUpdated, "poi.updated", "content.poi.draft.updated")
	})
	if err != nil {
		return POI{}, err
	}
	return updated, nil
}

func (s *Service) SoftDelete(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64) error {
	if err := validateActor(actor); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(ctx context.Context, tx TxStore) error {
		current, err := tx.GetPOI(ctx, id)
		if err != nil {
			return err
		}
		if current.DeletedAt != nil {
			return domainError(CodeReferenceDeleted, "id", id.String())
		}
		if current.Version != expectedVersion {
			return versionConflict(current.Version)
		}
		now := s.now().UTC()
		actorID := actor.ID
		deleted := current
		deleted.Status = StatusOffline
		deleted.Version++
		deleted.UpdatedAt = now
		deleted.UpdatedByID = &actorID
		deleted.DeletedAt = &now
		deleted.DeletedByID = &actorID
		ok, err := tx.UpdatePOI(ctx, deleted, expectedVersion)
		if err != nil {
			return err
		}
		if !ok {
			latest, readErr := tx.GetPOI(ctx, id)
			if readErr != nil {
				return readErr
			}
			return versionConflict(latest.Version)
		}
		return s.appendMutation(ctx, tx, actor, &current, deleted, StatusActionDeleted, "poi.deleted", "content.poi.deleted")
	})
}

func (s *Service) appendMutation(ctx context.Context, tx TxStore, actor Actor, before *POI, after POI, statusAction StatusAction, auditAction, eventKind string) error {
	now := s.now().UTC()
	actorID := actor.ID
	metadata := s.requestMetadata(ctx)
	if metadata.RequestID == "" {
		metadata.RequestID = "unknown"
	}
	beforeState, err := auditState(before)
	if err != nil {
		return err
	}
	afterState, err := auditState(&after)
	if err != nil {
		return err
	}
	beforeVersion := int64(0)
	if before != nil {
		beforeVersion = before.Version
	}
	if err := tx.AppendStatusLog(ctx, StatusLog{
		ID: s.newID(), POIID: after.ID, ActorID: &actorID, ActorName: actor.Name,
		Action: statusAction, BeforeVersion: beforeVersion, AfterVersion: after.Version, BeforeState: beforeState, AfterState: afterState,
		RequestID: metadata.RequestID, ClientIP: metadata.ClientIP, OccurredAt: now,
	}); err != nil {
		return err
	}
	if err := tx.AppendAudit(ctx, AuditEntry{
		ID: s.newID(), ActorID: &actorID, ActorName: actor.Name, Action: auditAction,
		ObjectKind: "poi", ObjectID: after.ID, BeforeVersion: beforeVersion, AfterVersion: after.Version, BeforeState: beforeState, AfterState: afterState,
		RequestID: metadata.RequestID, ClientIP: metadata.ClientIP, OccurredAt: now,
	}); err != nil {
		return err
	}
	return tx.EnqueueOutbox(ctx, OutboxEvent{
		ID: s.newID(), Kind: eventKind, AggregateID: after.ID, Version: after.Version, OccurredAt: now,
	})
}

func poiFromCreate(id, actorID uuid.UUID, now time.Time, cmd CreateDraft, displayPhone, normalizedPhone *string) POI {
	return POI{
		ID: id, CityID: cmd.CityID, Category: cmd.Category, Status: StatusDraft, Version: 1,
		Location: clonePoint(cmd.Location), Phone: cloneString(displayPhone), PhoneNormalized: cloneString(normalizedPhone), PriceCNY: cloneMoney(cmd.PriceCNY), PriceRange: cloneInt16(cmd.PriceRange),
		SortOrder: cmd.SortOrder, SubTypeID: cloneUUID(cmd.SubTypeID), CuisineID: cloneUUID(cmd.CuisineID),
		ShoppingID: cloneUUID(cmd.ShoppingID), ExperienceID: cloneUUID(cmd.ExperienceID),
		IsHalal: cloneBool(cmd.IsHalal), IsVegetarian: cloneBool(cmd.IsVegetarian),
		RecommendedDurationMinutes: cloneInt32(cmd.RecommendedDurationMinutes),
		RepresentativeBrands:       append([]string(nil), cmd.RepresentativeBrands...),
		HasDiningArea:              cloneBool(cmd.HasDiningArea), HasParking: cloneBool(cmd.HasParking),
		DurationMinutes: cloneInt32(cmd.DurationMinutes),
		CreatedByID:     &actorID, UpdatedByID: &actorID, CreatedAt: now, UpdatedAt: now,
	}
}

func (s *Service) replaceOwnedRelations(ctx context.Context, tx TxStore, actorID uuid.UUID, now time.Time, value *POI, cmd CreateDraft) error {
	translations := make([]Translation, len(cmd.Translations))
	for index, input := range cmd.Translations {
		sourceKind := input.SourceKind
		if sourceKind == "" {
			sourceKind = "manual"
		}
		translationStatus := input.TranslationStatus
		if translationStatus == "" {
			translationStatus = "draft"
		}
		translations[index] = Translation{
			ID: s.newID(), POIID: value.ID, Locale: input.Locale, FieldCode: input.FieldCode,
			Content: input.Content, SourceKind: sourceKind, TranslationStatus: translationStatus,
			IsManuallyEdited: input.IsManuallyEdited, Version: 1,
			CreatedByID: &actorID, UpdatedByID: &actorID, CreatedAt: now, UpdatedAt: now,
		}
	}
	media := make([]MediaLink, len(cmd.Media))
	for index, input := range cmd.Media {
		mediaID := s.newID()
		mediaTranslations := make([]MediaTranslation, len(input.Translations))
		for translationIndex, translation := range input.Translations {
			mediaTranslations[translationIndex] = MediaTranslation{
				ID: s.newID(), POIMediaID: mediaID, Locale: translation.Locale,
				Title: translation.Title, AltText: translation.AltText, Version: 1,
				CreatedByID: &actorID, UpdatedByID: &actorID, CreatedAt: now, UpdatedAt: now,
			}
		}
		media[index] = MediaLink{
			ID: mediaID, POIID: value.ID, MediaAssetID: input.MediaAssetID,
			Purpose: input.Purpose, SortOrder: input.SortOrder,
			CropFocusX: cloneFloat64(input.CropFocusX), CropFocusY: cloneFloat64(input.CropFocusY),
			CreatedByID: &actorID, CreatedAt: now, Translations: mediaTranslations,
		}
	}
	periodOrders := make(map[int16]int16)
	openingPeriods := make([]OpeningPeriod, len(cmd.OpeningPeriods))
	for index, input := range cmd.OpeningPeriods {
		openingPeriods[index] = OpeningPeriod{
			ID: s.newID(), POIID: value.ID, Weekday: input.Weekday, PeriodOrder: periodOrders[input.Weekday],
			OpensAt: input.OpensAt, ClosesAt: input.ClosesAt, CrossesMidnight: input.CrossesMidnight,
			ValidFrom: cloneTime(input.ValidFrom), ValidUntil: cloneTime(input.ValidUntil),
			CreatedByID: &actorID, UpdatedByID: &actorID, CreatedAt: now, UpdatedAt: now,
		}
		periodOrders[input.Weekday]++
	}
	facilities := make([]FacilityLink, len(cmd.FacilityIDs))
	for index, facilityID := range cmd.FacilityIDs {
		facilities[index] = FacilityLink{
			ID: s.newID(), POIID: value.ID, FacilityID: facilityID,
			SortOrder: int32(index), CreatedByID: &actorID, CreatedAt: now,
		}
	}
	var embassy *Embassy
	if cmd.Embassy != nil {
		embassy = &Embassy{
			ID: s.newID(), POIID: value.ID, CountryCode: cmd.Embassy.CountryCode,
			MissionType: cmd.Embassy.MissionType, Phone: cmd.Embassy.Phone,
			EmergencyPhone: cmd.Embassy.EmergencyPhone, Website: cmd.Embassy.Website,
			Email: cmd.Embassy.Email, ConsularHours: cmd.Embassy.ConsularHours,
			VisaService: cmd.Embassy.VisaService, VisaAppointmentURL: cmd.Embassy.VisaAppointmentURL,
			CreatedByID: &actorID, UpdatedByID: &actorID, CreatedAt: now, UpdatedAt: now,
		}
	}
	if err := tx.ReplaceTranslations(ctx, value.ID, translations); err != nil {
		return err
	}
	if err := tx.ReplaceOpeningPeriods(ctx, value.ID, openingPeriods); err != nil {
		return err
	}
	if err := tx.ReplaceMedia(ctx, value.ID, media); err != nil {
		return err
	}
	if err := tx.ReplaceFacilities(ctx, value.ID, facilities); err != nil {
		return err
	}
	if err := tx.ReplaceEmbassy(ctx, value.ID, embassy); err != nil {
		return err
	}
	value.Translations = translations
	value.OpeningPeriods = openingPeriods
	value.Media = media
	value.Facilities = facilities
	value.Embassy = embassy
	return nil
}

func versionConflict(current int64) error {
	return domainError(CodeVersionConflict, "version", fmt.Sprintf("current_version=%d", current))
}

func clonePoint(value *GeoPoint) *GeoPoint {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneMoney(value *MoneyCNY) *MoneyCNY {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneInt16(value *int16) *int16 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneInt32(value *int32) *int32 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneUUID(value *uuid.UUID) *uuid.UUID {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneFloat64(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
