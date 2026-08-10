package adminapi

import (
	"context"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

// Application is the narrow POI write boundary used by this transport.
type Application interface {
	CreateDraft(context.Context, poi.Actor, poi.CreateDraft) (poi.POI, error)
	GetDraft(context.Context, poi.Actor, uuid.UUID) (poi.POI, error)
	LoadDraft(context.Context, uuid.UUID) (poi.POI, error)
	UpdateDraft(context.Context, poi.Actor, uuid.UUID, int64, poi.UpdateDraft) (poi.POI, error)
	SoftDelete(context.Context, poi.Actor, uuid.UUID, int64) error
	ListDrafts(context.Context, poi.Actor, poi.AdminListFilter) (poi.POIPage, error)
	ListDictionaries(context.Context, poi.Actor, string, int, *poi.DictionaryCursor) (poi.DictionaryPage, error)
	ListStatusLog(context.Context, poi.Actor, uuid.UUID, int, *poi.StatusLogCursor) (poi.StatusLogPage, error)
}
type Handler struct {
	app        Application
	authorizer AdminAuthorizer
}

func NewHandler(app Application, authorizer AdminAuthorizer) *Handler {
	if authorizer == nil {
		authorizer = DenyAllAdminAuthorizer{}
	}
	return &Handler{app: app, authorizer: authorizer}
}

var _ generated.StrictServerInterface = (*Handler)(nil)

func (h *Handler) actor(ctx context.Context, action AdminAction) (poi.Actor, error) {
	return h.authorizer.Authorize(ctx, action)
}

func (h *Handler) CreatePoi(ctx context.Context, request generated.CreatePoiRequestObject) (generated.CreatePoiResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return createProblem(ctx, err), nil
	}
	if request.Body == nil {
		return createProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	cmd, err := createCommand(*request.Body)
	if err != nil {
		return createProblem(ctx, err), nil
	}
	operationContext := withIdempotencyKey(ctx, string(request.Params.IdempotencyKey))
	value, err := h.app.CreateDraft(operationContext, actor, cmd)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return createProblem(ctx, err), nil
	}
	return generated.CreatePoi201JSONResponse(detailFromPOI(value)), nil
}
func (h *Handler) GetAdminPoi(ctx context.Context, request generated.GetAdminPoiRequestObject) (generated.GetAdminPoiResponseObject, error) {
	actor, err := h.actor(ctx, ActionRead)
	if err != nil {
		return getProblem(ctx, err), nil
	}
	value, err := h.app.GetDraft(ctx, actor, uuid.UUID(request.PoiId))
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return getProblem(ctx, err), nil
	}
	return generated.GetAdminPoi200JSONResponse(detailFromPOI(value)), nil
}
func (h *Handler) UpdatePoi(ctx context.Context, request generated.UpdatePoiRequestObject) (generated.UpdatePoiResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return updateProblem(ctx, err), nil
	}
	if request.Body == nil {
		return updateProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	id := uuid.UUID(request.PoiId)
	operationContext := withIdempotencyKey(ctx, string(request.Params.IdempotencyKey))
	current, err := h.app.LoadDraft(operationContext, id)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return updateProblem(ctx, err), nil
	}
	cmd := draftFromPOI(current)
	body := request.Body
	if body.CityId != nil {
		cmd.CityID = uuid.UUID(*body.CityId)
	}
	if body.SortOrder != nil {
		cmd.SortOrder = *body.SortOrder
	}
	if body.Location != nil {
		cmd.Location = pointFromAPI(body.Location)
	}
	if body.ReferencePrice != nil {
		price, e := moneyFromAPI(body.ReferencePrice)
		if e != nil {
			return updateProblem(ctx, e), nil
		}
		cmd.PriceCNY = price
	}
	if body.OpeningPeriods != nil {
		periods, e := openingFromAPI(body.OpeningPeriods)
		if e != nil {
			return updateProblem(ctx, e), nil
		}
		cmd.OpeningPeriods = periods
	}
	if body.Phone.IsSpecified() {
		if body.Phone.IsNull() {
			cmd.Phone = nil
		} else {
			value, e := body.Phone.Get()
			if e != nil {
				return updateProblem(ctx, e), nil
			}
			cmd.Phone = &value
		}
	}
	if body.CategoryDetails != nil {
		next := poi.CreateDraft(cmd)
		if e := applyDetails(&next, *body.CategoryDetails); e != nil {
			return updateProblem(ctx, e), nil
		}
		cmd = poi.UpdateDraft(next)
	}
	updated, err := h.app.UpdateDraft(operationContext, actor, id, body.Version, cmd)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return updateProblem(ctx, err), nil
	}
	return generated.UpdatePoi200JSONResponse(detailFromPOI(updated)), nil
}
func (h *Handler) DeletePoi(ctx context.Context, request generated.DeletePoiRequestObject) (generated.DeletePoiResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return deleteProblem(ctx, err), nil
	}
	operationContext := withIdempotencyKey(ctx, string(request.Params.IdempotencyKey))
	if err = h.app.SoftDelete(operationContext, actor, uuid.UUID(request.PoiId), request.Params.Version); err != nil {
		if unexpected(err) {
			return nil, err
		}
		return deleteProblem(ctx, err), nil
	}
	return generated.DeletePoi204Response{}, nil
}

func (h *Handler) ReplacePoiTranslations(ctx context.Context, r generated.ReplacePoiTranslationsRequestObject) (generated.ReplacePoiTranslationsResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return replaceTranslationsProblem(ctx, err), nil
	}
	if r.Body == nil {
		return replaceTranslationsProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	id := uuid.UUID(r.PoiId)
	operationContext := withIdempotencyKey(ctx, string(r.Params.IdempotencyKey))
	current, err := h.app.LoadDraft(operationContext, id)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceTranslationsProblem(ctx, err), nil
	}
	values, err := translationsFromAPI(r.Body.Translations)
	if err != nil {
		return replaceTranslationsProblem(ctx, err), nil
	}
	cmd := draftFromPOI(current)
	cmd.Translations = values
	value, err := h.app.UpdateDraft(operationContext, actor, id, r.Body.Version, cmd)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceTranslationsProblem(ctx, err), nil
	}
	return generated.ReplacePoiTranslations200JSONResponse(detailFromPOI(value)), nil
}
func (h *Handler) ReplacePoiMedia(ctx context.Context, r generated.ReplacePoiMediaRequestObject) (generated.ReplacePoiMediaResponseObject, error) {
	return h.replaceMedia(ctx, r)
}
func (h *Handler) replaceMedia(ctx context.Context, r generated.ReplacePoiMediaRequestObject) (generated.ReplacePoiMediaResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return replaceMediaProblem(ctx, err), nil
	}
	if r.Body == nil {
		return replaceMediaProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	id := uuid.UUID(r.PoiId)
	operationContext := withIdempotencyKey(ctx, string(r.Params.IdempotencyKey))
	current, err := h.app.LoadDraft(operationContext, id)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceMediaProblem(ctx, err), nil
	}
	cmd := draftFromPOI(current)
	cmd.Media = mediaFromAPI(r.Body.Media)
	value, err := h.app.UpdateDraft(operationContext, actor, id, r.Body.Version, cmd)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceMediaProblem(ctx, err), nil
	}
	return generated.ReplacePoiMedia200JSONResponse(detailFromPOI(value)), nil
}
func (h *Handler) ReplacePoiFacilities(ctx context.Context, r generated.ReplacePoiFacilitiesRequestObject) (generated.ReplacePoiFacilitiesResponseObject, error) {
	actor, err := h.actor(ctx, ActionWrite)
	if err != nil {
		return replaceFacilitiesProblem(ctx, err), nil
	}
	if r.Body == nil {
		return replaceFacilitiesProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	id := uuid.UUID(r.PoiId)
	operationContext := withIdempotencyKey(ctx, string(r.Params.IdempotencyKey))
	current, err := h.app.LoadDraft(operationContext, id)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceFacilitiesProblem(ctx, err), nil
	}
	cmd := draftFromPOI(current)
	cmd.FacilityIDs = make([]uuid.UUID, len(r.Body.FacilityIds))
	for i, v := range r.Body.FacilityIds {
		cmd.FacilityIDs[i] = uuid.UUID(v)
	}
	value, err := h.app.UpdateDraft(operationContext, actor, id, r.Body.Version, cmd)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return replaceFacilitiesProblem(ctx, err), nil
	}
	return generated.ReplacePoiFacilities200JSONResponse(detailFromPOI(value)), nil
}

// These operations are owned by later publication/import slices. They remain
// explicit contract responses rather than silently succeeding.
func limit(value *int) int {
	if value == nil {
		return 20
	}
	return *value
}
func cursor(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func (h *Handler) ListAdminPois(ctx context.Context, r generated.ListAdminPoisRequestObject) (generated.ListAdminPoisResponseObject, error) {
	actor, err := h.actor(ctx, ActionRead)
	if err != nil {
		return generated.ListAdminPois401ApplicationProblemPlusJSONResponse(problemBody(ctx, err)), nil
	}
	after, err := decodeAdminPOICursor(cursor(r.Params.Cursor))
	if err != nil {
		return listAdminProblem(ctx, err), nil
	}
	filter := poi.AdminListFilter{Limit: limit(r.Params.Limit), After: after}
	if r.Params.CityId != nil {
		id := uuid.UUID(*r.Params.CityId)
		filter.CityID = &id
	}
	if r.Params.Category != nil {
		x := poi.Category(*r.Params.Category)
		filter.Category = &x
	}
	if r.Params.Status != nil {
		x := poi.Status(*r.Params.Status)
		filter.Status = &x
	}
	page, err := h.app.ListDrafts(ctx, actor, filter)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return listAdminProblem(ctx, err), nil
	}
	items := make([]generated.PoiSummary, len(page.Items))
	for i, v := range page.Items {
		detail := detailFromPOI(v)
		items[i] = generated.PoiSummary{Id: detail.Id, CityId: detail.CityId, Category: detail.Category, Status: detail.Status, Version: detail.Version, SortOrder: detail.SortOrder, ObjectKind: generated.PoiSummaryObjectKindPoi, Translation: detail.Translation, Location: detail.Location, ReferencePrice: detail.ReferencePrice, CreatedAt: detail.CreatedAt, UpdatedAt: detail.UpdatedAt}
	}
	next := encodeAdminPOICursor(page.Next)
	response := generated.PoiSummaryPage{Limit: filter.Limit, Items: items}
	if next != "" {
		response.NextCursor = &next
	}
	return generated.ListAdminPois200JSONResponse(response), nil
}
func (h *Handler) ListPoiDictionaries(ctx context.Context, r generated.ListPoiDictionariesRequestObject) (generated.ListPoiDictionariesResponseObject, error) {
	actor, err := h.actor(ctx, ActionRead)
	if err != nil {
		return generated.ListPoiDictionaries401ApplicationProblemPlusJSONResponse(problemBody(ctx, err)), nil
	}
	after, err := decodeDictionaryCursor(cursor(r.Params.Cursor))
	if err != nil {
		return listDictionariesProblem(ctx, err), nil
	}
	page, err := h.app.ListDictionaries(ctx, actor, string(r.Params.Locale), limit(r.Params.Limit), after)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return listDictionariesProblem(ctx, err), nil
	}
	items := make([]generated.PoiDictionaryEntry, len(page.Items))
	for i, v := range page.Items {
		items[i] = generated.PoiDictionaryEntry{Id: v.ID, Kind: generated.PoiDictionaryEntryKind(v.Kind), Code: v.Code, Name: v.Name, Active: v.Active}
	}
	response := generated.PoiDictionaryPage{Limit: limit(r.Params.Limit), Items: items}
	if next := encodeDictionaryCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiDictionaries200JSONResponse(response), nil
}
func (h *Handler) ListPoiStatusLog(ctx context.Context, r generated.ListPoiStatusLogRequestObject) (generated.ListPoiStatusLogResponseObject, error) {
	actor, err := h.actor(ctx, ActionRead)
	if err != nil {
		return generated.ListPoiStatusLog401ApplicationProblemPlusJSONResponse(problemBody(ctx, err)), nil
	}
	after, err := decodeStatusLogCursor(cursor(r.Params.Cursor))
	if err != nil {
		return statusLogProblem(ctx, err), nil
	}
	page, err := h.app.ListStatusLog(ctx, actor, uuid.UUID(r.PoiId), limit(r.Params.Limit), after)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return statusLogProblem(ctx, err), nil
	}
	items := make([]generated.PoiStatusLogEntry, len(page.Items))
	for i, v := range page.Items {
		items[i] = generated.PoiStatusLogEntry{Id: v.ID, PoiId: v.POIID, Action: string(v.Action), RequestId: v.RequestID, OccurredAt: v.OccurredAt}
	}
	response := generated.PoiStatusLogPage{Limit: limit(r.Params.Limit), Items: items}
	if next := encodeStatusLogCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiStatusLog200JSONResponse(response), nil
}
func (h *Handler) PublishPoi(ctx context.Context, r generated.PublishPoiRequestObject) (generated.PublishPoiResponseObject, error) {
	return nil, ErrNotImplemented
}
func (h *Handler) OfflinePoi(ctx context.Context, r generated.OfflinePoiRequestObject) (generated.OfflinePoiResponseObject, error) {
	return nil, ErrNotImplemented
}
func (h *Handler) CreatePoiImport(ctx context.Context, r generated.CreatePoiImportRequestObject) (generated.CreatePoiImportResponseObject, error) {
	return nil, ErrNotImplemented
}
func (h *Handler) GetPoiImport(ctx context.Context, r generated.GetPoiImportRequestObject) (generated.GetPoiImportResponseObject, error) {
	return nil, ErrNotImplemented
}
func (h *Handler) ListPoiImportRecords(ctx context.Context, r generated.ListPoiImportRecordsRequestObject) (generated.ListPoiImportRecordsResponseObject, error) {
	return nil, ErrNotImplemented
}
func (h *Handler) ResolvePoiImportRecord(ctx context.Context, r generated.ResolvePoiImportRecordRequestObject) (generated.ResolvePoiImportRecordResponseObject, error) {
	return nil, ErrNotImplemented
}

func draftFromPOI(v poi.POI) poi.UpdateDraft {
	return poi.UpdateDraft{CityID: v.CityID, Category: v.Category, Location: v.Location, Phone: v.Phone, PriceCNY: v.PriceCNY, PriceRange: v.PriceRange, SubTypeID: v.SubTypeID, CuisineID: v.CuisineID, ShoppingID: v.ShoppingID, ExperienceID: v.ExperienceID, IsHalal: v.IsHalal, IsVegetarian: v.IsVegetarian, SortOrder: v.SortOrder, RecommendedDurationMinutes: v.RecommendedDurationMinutes, RepresentativeBrands: append([]string(nil), v.RepresentativeBrands...), HasDiningArea: v.HasDiningArea, HasParking: v.HasParking, DurationMinutes: v.DurationMinutes, Translations: translationInputs(v.Translations), OpeningPeriods: openingInputs(v.OpeningPeriods), Media: mediaInputs(v.Media), FacilityIDs: facilityIDs(v.Facilities), Embassy: embassyInput(v.Embassy)}
}
func translationInputs(v []poi.Translation) []poi.TranslationInput {
	r := make([]poi.TranslationInput, len(v))
	for i, x := range v {
		r[i] = poi.TranslationInput{Locale: x.Locale, FieldCode: x.FieldCode, Content: x.Content, SourceKind: x.SourceKind, TranslationStatus: x.TranslationStatus, IsManuallyEdited: x.IsManuallyEdited}
	}
	return r
}
func openingInputs(v []poi.OpeningPeriod) []poi.OpeningPeriodInput {
	r := make([]poi.OpeningPeriodInput, len(v))
	for i, x := range v {
		r[i] = poi.OpeningPeriodInput{Weekday: x.Weekday, OpensAt: x.OpensAt, ClosesAt: x.ClosesAt, CrossesMidnight: x.CrossesMidnight, ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil}
	}
	return r
}
func mediaInputs(v []poi.MediaLink) []poi.MediaInput {
	r := make([]poi.MediaInput, len(v))
	for i, x := range v {
		r[i] = poi.MediaInput{MediaAssetID: x.MediaAssetID, Purpose: x.Purpose, SortOrder: x.SortOrder, CropFocusX: x.CropFocusX, CropFocusY: x.CropFocusY}
		for _, t := range x.Translations {
			r[i].Translations = append(r[i].Translations, poi.MediaTranslationInput{Locale: t.Locale, Title: t.Title, AltText: t.AltText})
		}
	}
	return r
}
func mediaFromAPI(v []generated.PoiMedia) []poi.MediaInput {
	r := make([]poi.MediaInput, len(v))
	for i, x := range v {
		r[i] = poi.MediaInput{MediaAssetID: uuid.UUID(x.MediaAssetId), Purpose: string(x.Purpose), SortOrder: int32(x.SortOrder), CropFocusX: x.CropFocusX, CropFocusY: x.CropFocusY}
		for _, t := range x.Translations {
			title := ""
			if t.Title != nil {
				title = *t.Title
			}
			r[i].Translations = append(r[i].Translations, poi.MediaTranslationInput{Locale: string(t.Locale), Title: title, AltText: t.AltText})
		}
	}
	return r
}
func embassyInput(v *poi.Embassy) *poi.EmbassyInput {
	if v == nil {
		return nil
	}
	return &poi.EmbassyInput{CountryCode: v.CountryCode, MissionType: v.MissionType, Phone: v.Phone, EmergencyPhone: v.EmergencyPhone, Website: v.Website, Email: v.Email, ConsularHours: v.ConsularHours, VisaService: v.VisaService, VisaAppointmentURL: v.VisaAppointmentURL}
}
