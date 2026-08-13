package adminapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
)

func statusFromState(value json.RawMessage) *generated.PoiStatus {
	if len(value) == 0 {
		return nil
	}
	var state struct {
		Status poi.Status `json:"status"`
	}
	if err := json.Unmarshal(value, &state); err != nil || state.Status == "" {
		return nil
	}
	status := generated.PoiStatus(state.Status)
	return &status
}

func requiredStatusFromState(value json.RawMessage) (generated.PoiStatus, error) {
	status := statusFromState(value)
	if status == nil {
		return "", fmt.Errorf("status log after state is missing a valid status")
	}
	return *status, nil
}

// Application is the narrow POI write boundary used by this transport.
type Application interface {
	CreateDraft(context.Context, poi.Actor, poi.CreateDraft) (poi.POI, error)
	GetDraft(context.Context, poi.Actor, uuid.UUID) (poi.POI, error)
	LoadDraft(context.Context, uuid.UUID) (poi.POI, error)
	UpdateDraft(context.Context, poi.Actor, uuid.UUID, int64, poi.UpdateDraft) (poi.POI, error)
	SoftDelete(context.Context, poi.Actor, uuid.UUID, int64) error
	Publish(context.Context, poi.Actor, poi.PublishCommand) (poi.Publication, error)
	Offline(context.Context, poi.Actor, uuid.UUID, int64, string) (poi.Publication, error)
	ListDrafts(context.Context, poi.Actor, poi.AdminListFilter) (poi.POIPage, error)
	ListDictionaries(context.Context, poi.Actor, string, int, *poi.DictionaryCursor) (poi.DictionaryPage, error)
	ListEditorReferences(context.Context, poi.Actor, string, int, *poi.EditorReferenceCursor) (poi.EditorReferencePage, error)
	ListStatusLog(context.Context, poi.Actor, uuid.UUID, int, *poi.StatusLogCursor) (poi.StatusLogPage, error)
}
type Handler struct {
	IdentityAuthStrictHandler
	IdentityManagementStrictHandler
	app        Application
	imports    ImportApplication
	authorizer AdminAuthorizer
}

func NewHandler(app Application, authorizer AdminAuthorizer, imports ...ImportApplication) *Handler {
	return newHandler(app, authorizer, unavailableIdentityAuth{}, imports...)
}

// NewHandlerWithIdentityAuth enables the real authentication/session strict
// handler while deliberately leaving management operations unavailable until
// Ticket 07. Production bootstrap wiring remains owned by Ticket 08.
func NewHandlerWithIdentityAuth(app Application, authorizer AdminAuthorizer, authentication IdentityAuthStrictHandler, imports ...ImportApplication) *Handler {
	if authentication == nil {
		authentication = unavailableIdentityAuth{}
	}
	return newHandler(app, authorizer, authentication, imports...)
}

// NewHandlerWithIdentity enables explicit identity injection while production
// composition remains fail-closed until Ticket 08.
func NewHandlerWithIdentity(app Application, authorizer AdminAuthorizer, authentication IdentityAuthStrictHandler, management IdentityManagementStrictHandler, imports ...ImportApplication) *Handler {
	handler := NewHandlerWithIdentityAuth(app, authorizer, authentication, imports...)
	if management != nil {
		handler.IdentityManagementStrictHandler = management
	}
	return handler
}

func newHandler(app Application, authorizer AdminAuthorizer, authentication IdentityAuthStrictHandler, imports ...ImportApplication) *Handler {
	if authorizer == nil {
		authorizer = DenyAllAdminAuthorizer{}
	}
	var importApplication ImportApplication
	if len(imports) != 0 {
		importApplication = imports[0]
	}
	return &Handler{
		IdentityAuthStrictHandler:       authentication,
		IdentityManagementStrictHandler: unavailableIdentityManagement{},
		app:                             app,
		imports:                         importApplication,
		authorizer:                      authorizer,
	}
}

var _ generated.StrictServerInterface = (*Handler)(nil)

func (h *Handler) actor(ctx context.Context, action domain.PermissionCode) (poi.Actor, error) {
	return h.authorizer.Authorize(ctx, action)
}

func (h *Handler) CreatePoi(ctx context.Context, request generated.CreatePoiRequestObject) (generated.CreatePoiResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	actor, err := h.actor(ctx, domain.PermissionPOIRead)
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
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	cmd := current.MutationDraft()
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
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	cmd := current.MutationDraft()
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
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	cmd := current.MutationDraft()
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
	actor, err := h.actor(ctx, domain.PermissionPOIWrite)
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
	cmd := current.MutationDraft()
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

// Import operations are owned by a later slice. They remain explicit contract
// responses rather than silently succeeding.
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
	actor, err := h.actor(ctx, domain.PermissionPOIRead)
	if err != nil {
		return listAdminProblem(ctx, err), nil
	}
	listSort := poi.AdminSortOrder
	if r.Params.Sort != nil {
		listSort = poi.AdminListSort(*r.Params.Sort)
	}
	after, err := decodeAdminPOICursorForSort(cursor(r.Params.Cursor), listSort)
	if err != nil {
		return listAdminProblem(ctx, err), nil
	}
	filter := poi.AdminListFilter{Sort: listSort, Limit: limit(r.Params.Limit), After: after}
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
	if r.Params.Keyword != nil {
		filter.Keyword = strings.TrimSpace(*r.Params.Keyword)
	}
	if r.Params.DictionaryId != nil {
		id := uuid.UUID(*r.Params.DictionaryId)
		filter.DictionaryID = &id
	}
	if r.Params.FacilityId != nil {
		id := uuid.UUID(*r.Params.FacilityId)
		filter.FacilityID = &id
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
	response := generated.AdminPoiSummaryPage{
		Limit: filter.Limit,
		Total: page.Total,
		Overview: generated.AdminPoiListOverview{
			All: page.Overview.All, Draft: page.Overview.Draft, Online: page.Overview.Online, Offline: page.Overview.Offline, TranslationMissing: page.Overview.TranslationMissing,
		},
		Items: items,
	}
	if next != "" {
		response.NextCursor = &next
	}
	return generated.ListAdminPois200JSONResponse(response), nil
}
func (h *Handler) ListPoiDictionaries(ctx context.Context, r generated.ListPoiDictionariesRequestObject) (generated.ListPoiDictionariesResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIRead)
	if err != nil {
		return listDictionariesProblem(ctx, err), nil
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
		categories := make([]generated.PoiCategory, len(v.ApplicableCategories))
		for j, category := range v.ApplicableCategories {
			categories[j] = generated.PoiCategory(category)
		}
		items[i] = generated.PoiDictionaryEntry{Id: v.ID, Kind: generated.PoiDictionaryEntryKind(v.Kind), Code: v.Code, Name: v.Name, Active: v.Active, ApplicableCategories: categories}
	}
	response := generated.PoiDictionaryPage{Limit: limit(r.Params.Limit), Items: items}
	if next := encodeDictionaryCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiDictionaries200JSONResponse(response), nil
}
func (h *Handler) ListPoiStatusLog(ctx context.Context, r generated.ListPoiStatusLogRequestObject) (generated.ListPoiStatusLogResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIRead)
	if err != nil {
		return statusLogProblem(ctx, err), nil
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
		afterStatus, err := requiredStatusFromState(v.AfterState)
		if err != nil {
			return nil, err
		}
		items[i] = generated.PoiStatusLogEntry{Id: v.ID, PoiId: v.POIID, ActorName: v.ActorName, Action: string(v.Action), BeforeVersion: v.BeforeVersion, AfterVersion: v.AfterVersion, BeforeStatus: statusFromState(v.BeforeState), AfterStatus: afterStatus, RequestId: v.RequestID, OccurredAt: v.OccurredAt}
	}
	response := generated.PoiStatusLogPage{Limit: limit(r.Params.Limit), Items: items}
	if next := encodeStatusLogCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiStatusLog200JSONResponse(response), nil
}

func (h *Handler) ListPoiEditorReferences(ctx context.Context, r generated.ListPoiEditorReferencesRequestObject) (generated.ListPoiEditorReferencesResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIRead)
	if err != nil {
		return editorReferencesProblem(ctx, err), nil
	}
	after, err := decodeEditorReferenceCursor(cursor(r.Params.Cursor))
	if err != nil {
		return editorReferencesProblem(ctx, err), nil
	}
	page, err := h.app.ListEditorReferences(ctx, actor, string(r.Params.Locale), limit(r.Params.Limit), after)
	if err != nil {
		if unexpected(err) {
			return nil, err
		}
		return editorReferencesProblem(ctx, err), nil
	}
	items := make([]generated.PoiEditorReference, len(page.Items))
	for i, value := range page.Items {
		items[i] = generated.PoiEditorReference{Id: value.ID, Kind: generated.PoiEditorReferenceKind(value.Kind), Name: value.Name}
	}
	response := generated.PoiEditorReferencePage{Limit: limit(r.Params.Limit), Items: items}
	if next := encodeEditorReferenceCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiEditorReferences200JSONResponse(response), nil
}
func (h *Handler) PublishPoi(ctx context.Context, r generated.PublishPoiRequestObject) (generated.PublishPoiResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIPublish)
	if err != nil {
		return publishProblem(ctx, err), nil
	}
	if r.Body == nil {
		return publishProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	command := poi.PublishCommand{
		POIID:           uuid.UUID(r.PoiId),
		ExpectedVersion: r.Body.Version,
		IdempotencyKey:  string(r.Params.IdempotencyKey),
	}
	if err := publicationActionInputError(command.POIID, command.ExpectedVersion, command.IdempotencyKey); err != nil {
		return publishProblem(ctx, err), nil
	}
	operationContext := withIdempotencyKey(ctx, command.IdempotencyKey)
	publication, err := h.app.Publish(operationContext, actor, command)
	if err != nil {
		return publishProblem(ctx, err), nil
	}
	detail, err := detailFromPublication(publication)
	if err != nil {
		return publishProblem(ctx, err), nil
	}
	return generated.PublishPoi200JSONResponse(detail), nil
}
func (h *Handler) OfflinePoi(ctx context.Context, r generated.OfflinePoiRequestObject) (generated.OfflinePoiResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionPOIPublish)
	if err != nil {
		return offlineProblem(ctx, err), nil
	}
	if r.Body == nil {
		return offlineProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "body"}), nil
	}
	id := uuid.UUID(r.PoiId)
	key := string(r.Params.IdempotencyKey)
	if err := publicationActionInputError(id, r.Body.Version, key); err != nil {
		return offlineProblem(ctx, err), nil
	}
	operationContext := withIdempotencyKey(ctx, key)
	publication, err := h.app.Offline(operationContext, actor, id, r.Body.Version, key)
	if err != nil {
		return offlineProblem(ctx, err), nil
	}
	detail, err := detailFromPublication(publication)
	if err != nil {
		return offlineProblem(ctx, err), nil
	}
	return generated.OfflinePoi200JSONResponse(detail), nil
}

func publicationActionInputError(id uuid.UUID, version int64, key string) error {
	if id == uuid.Nil {
		return &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id"}
	}
	if version < 1 {
		return &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "version"}
	}
	if strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 200 {
		return &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "idempotencyKey"}
	}
	return nil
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
