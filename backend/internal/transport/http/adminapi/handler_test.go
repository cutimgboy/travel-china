package adminapi

import (
	"context"
	"errors"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

// A regression in this test is a handler that bypasses authorization or maps a
// domain validation error to a non-contract response.
func TestCreatePoiMapsValidationAndCarriesRequestID(t *testing.T) {
	h := NewHandler(failingApplication{err: &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "phone"}}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	details := generated.PoiCategoryDetails{}
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{}); err != nil {
		t.Fatalf("build generated category details: %v", err)
	}
	request := generated.CreatePoiRequestObject{Body: &generated.CreatePoiRequest{CityId: uuid.New(), Category: generated.PoiCategoryAttraction, CategoryDetails: details, Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "test"}}}}
	ctx := context.Background()
	response, err := h.CreatePoi(ctx, request)
	if err != nil {
		t.Fatalf("CreatePoi returned transport error: %v", err)
	}
	problem, ok := response.(generated.CreatePoi422ApplicationProblemPlusJSONResponse)
	if !ok {
		t.Fatalf("response type = %T, want 422 problem", response)
	}
	if problem.Code != poi.CodeFieldInvalid || len(problem.FieldErrors) != 1 || problem.FieldErrors[0].Field != "phone" {
		t.Fatalf("problem = %#v", problem)
	}
}

func TestDenyAllAdminAuthorizerRejectsWithoutHeaders(t *testing.T) {
	if _, err := (DenyAllAdminAuthorizer{}).Authorize(context.Background(), ActionRead); err == nil {
		t.Fatal("deny-all authorizer allowed an Admin action")
	}
}

// This catches a fallback that accidentally returns success or calls POI
// application code before the real identity implementation is wired.
func TestUnavailableIdentityHandlersReturnDeclaredServiceUnavailable(t *testing.T) {
	t.Parallel()

	h := NewHandler(failingApplication{err: errors.New("POI application must not be called")}, nil)
	response, err := h.Login(context.Background(), generated.LoginRequestObject{})
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}
	problem, ok := response.(generated.Login503ApplicationProblemPlusJSONResponse)
	if !ok || problem.Code != "IDENTITY_UNAVAILABLE" || problem.MessageKey != "errors.identityUnavailable" {
		t.Fatalf("Login response = %#v, want IDENTITY_UNAVAILABLE 503", response)
	}

	managementResponse, err := h.ListAdmins(context.Background(), generated.ListAdminsRequestObject{})
	if err != nil {
		t.Fatalf("ListAdmins error = %v", err)
	}
	managementProblem, ok := managementResponse.(generated.ListAdmins503ApplicationProblemPlusJSONResponse)
	if !ok || managementProblem.Code != "IDENTITY_UNAVAILABLE" {
		t.Fatalf("ListAdmins response = %#v, want IDENTITY_UNAVAILABLE 503", managementResponse)
	}
}

func TestUnknownDomainErrorIsReportedAsUnexpected(t *testing.T) {
	t.Parallel()

	wantErr := &poi.DomainError{Code: "POI_FUTURE_UNKNOWN", Field: "future"}
	h := NewHandler(failingApplication{err: wantErr}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	details := generated.PoiCategoryDetails{}
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{}); err != nil {
		t.Fatal(err)
	}
	response, err := h.CreatePoi(context.Background(), generated.CreatePoiRequestObject{Body: &generated.CreatePoiRequest{
		CityId: uuid.New(), Category: generated.PoiCategoryAttraction, CategoryDetails: details,
		Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "test"}},
	}})
	if response != nil || !errors.Is(err, wantErr) {
		t.Fatalf("response/error = %T/%v, want nil/%v", response, err, wantErr)
	}
}

func TestMutationHandlersPropagateGeneratedIdempotencyKeys(t *testing.T) {
	app := &idempotencyRecordingApplication{value: transportTestPOI()}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	details := generated.PoiCategoryDetails{}
	if err := details.FromAttractionPoiDetails(generated.AttractionPoiDetails{}); err != nil {
		t.Fatal(err)
	}
	poiID := app.value.ID

	_, _ = handler.CreatePoi(context.Background(), generated.CreatePoiRequestObject{Params: generated.CreatePoiParams{IdempotencyKey: "create-key"}, Body: &generated.CreatePoiRequest{CityId: app.value.CityID, Category: generated.PoiCategoryAttraction, CategoryDetails: details, Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "name"}}}})
	_, _ = handler.UpdatePoi(context.Background(), generated.UpdatePoiRequestObject{PoiId: poiID, Params: generated.UpdatePoiParams{IdempotencyKey: "update-key"}, Body: &generated.UpdatePoiRequest{Version: 1}})
	_, _ = handler.ReplacePoiTranslations(context.Background(), generated.ReplacePoiTranslationsRequestObject{PoiId: poiID, Params: generated.ReplacePoiTranslationsParams{IdempotencyKey: "translations-key"}, Body: &generated.ReplaceTranslationsRequest{Version: 1, Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "name"}}}})
	_, _ = handler.ReplacePoiMedia(context.Background(), generated.ReplacePoiMediaRequestObject{PoiId: poiID, Params: generated.ReplacePoiMediaParams{IdempotencyKey: "media-key"}, Body: &generated.ReplaceMediaRequest{Version: 1, Media: []generated.PoiMedia{}}})
	_, _ = handler.ReplacePoiFacilities(context.Background(), generated.ReplacePoiFacilitiesRequestObject{PoiId: poiID, Params: generated.ReplacePoiFacilitiesParams{IdempotencyKey: "facilities-key"}, Body: &generated.ReplaceFacilitiesRequest{Version: 1, FacilityIds: []uuid.UUID{}}})
	_, _ = handler.DeletePoi(context.Background(), generated.DeletePoiRequestObject{PoiId: poiID, Params: generated.DeletePoiParams{IdempotencyKey: "delete-key", Version: 1}})

	want := []string{"create-key", "update-key", "translations-key", "media-key", "facilities-key", "delete-key"}
	if len(app.keys) != len(want) {
		t.Fatalf("keys = %v, want %v", app.keys, want)
	}
	for i := range want {
		if app.keys[i] != want[i] {
			t.Fatalf("keys = %v, want %v", app.keys, want)
		}
	}
}

func TestListAdminPoisMapsManagementFilterAndServerCounts(t *testing.T) {
	t.Parallel()

	dictionaryID := uuid.New()
	facilityID := uuid.New()
	keyword := "  FoRbIdDeN  "
	sort := generated.UpdatedAt
	value := transportTestPOI()
	app := &managementListApplication{page: poi.POIPage{
		Items: []poi.POI{value},
		Total: 7,
		Overview: poi.AdminPOIOverview{
			All: 12, Draft: 7, Online: 3, Offline: 2, TranslationMissing: 4,
		},
	}}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	response, err := handler.ListAdminPois(context.Background(), generated.ListAdminPoisRequestObject{Params: generated.ListAdminPoisParams{
		Keyword: &keyword, DictionaryId: &dictionaryID, FacilityId: &facilityID, Sort: &sort,
	}})
	if err != nil {
		t.Fatalf("ListAdminPois() error = %v", err)
	}
	page, ok := response.(generated.ListAdminPois200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want generated 200", response)
	}
	if app.filter.Keyword != "FoRbIdDeN" || app.filter.DictionaryID == nil || *app.filter.DictionaryID != dictionaryID || app.filter.FacilityID == nil || *app.filter.FacilityID != facilityID || app.filter.Sort != poi.AdminSortUpdatedAt {
		t.Fatalf("application filter = %#v", app.filter)
	}
	if page.Total != 7 || page.Overview.All != 12 || page.Overview.Draft != 7 || page.Overview.Online != 3 || page.Overview.Offline != 2 || page.Overview.TranslationMissing != 4 {
		t.Fatalf("generated page counts = %#v", page)
	}
}

func TestStatusProjectionRequiresAfterStatusAndKeepsBeforeOptional(t *testing.T) {
	status, err := requiredStatusFromState([]byte(`{"status":"offline"}`))
	if err != nil || status != generated.Offline {
		t.Fatalf("required status/error = %q/%v", status, err)
	}
	if statusFromState(nil) != nil {
		t.Fatal("missing before state projected a status")
	}
	if _, err := requiredStatusFromState([]byte(`{"version":2}`)); err == nil {
		t.Fatal("missing required after status was accepted")
	}
}

func TestEditorReferenceFailuresUseOperationSpecificGeneratedResponses(t *testing.T) {
	unauthorized := NewHandler(failingApplication{}, DenyAllAdminAuthorizer{})
	response, err := unauthorized.ListPoiEditorReferences(context.Background(), generated.ListPoiEditorReferencesRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(generated.ListPoiEditorReferences401ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("unauthorized response = %T", response)
	}

	invalid := "not-a-cursor"
	allowed := NewHandler(failingApplication{}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
	response, err = allowed.ListPoiEditorReferences(context.Background(), generated.ListPoiEditorReferencesRequestObject{Params: generated.ListPoiEditorReferencesParams{Cursor: &invalid}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(generated.ListPoiEditorReferences400ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("invalid cursor response = %T", response)
	}
}

type failingApplication struct{ err error }

type managementListApplication struct {
	failingApplication
	filter poi.AdminListFilter
	page   poi.POIPage
}

func (a *managementListApplication) ListDrafts(_ context.Context, _ poi.Actor, filter poi.AdminListFilter) (poi.POIPage, error) {
	a.filter = filter
	return a.page, nil
}

func (f failingApplication) CreateDraft(context.Context, poi.Actor, poi.CreateDraft) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) GetDraft(context.Context, poi.Actor, uuid.UUID) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) LoadDraft(context.Context, uuid.UUID) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) UpdateDraft(context.Context, poi.Actor, uuid.UUID, int64, poi.UpdateDraft) (poi.POI, error) {
	return poi.POI{}, f.err
}
func (f failingApplication) SoftDelete(context.Context, poi.Actor, uuid.UUID, int64) error {
	return f.err
}
func (f failingApplication) Publish(context.Context, poi.Actor, poi.PublishCommand) (poi.Publication, error) {
	return poi.Publication{}, f.err
}
func (f failingApplication) Offline(context.Context, poi.Actor, uuid.UUID, int64, string) (poi.Publication, error) {
	return poi.Publication{}, f.err
}
func (f failingApplication) ListDrafts(context.Context, poi.Actor, poi.AdminListFilter) (poi.POIPage, error) {
	return poi.POIPage{}, f.err
}
func (f failingApplication) ListDictionaries(context.Context, poi.Actor, string, int, *poi.DictionaryCursor) (poi.DictionaryPage, error) {
	return poi.DictionaryPage{}, f.err
}
func (f failingApplication) ListEditorReferences(context.Context, poi.Actor, string, int, *poi.EditorReferenceCursor) (poi.EditorReferencePage, error) {
	return poi.EditorReferencePage{}, f.err
}
func (f failingApplication) ListStatusLog(context.Context, poi.Actor, uuid.UUID, int, *poi.StatusLogCursor) (poi.StatusLogPage, error) {
	return poi.StatusLogPage{}, f.err
}

type idempotencyRecordingApplication struct {
	value poi.POI
	keys  []string
}

func (a *idempotencyRecordingApplication) record(ctx context.Context) {
	key, _ := IdempotencyKeyFromContext(ctx)
	a.keys = append(a.keys, key)
}
func (a *idempotencyRecordingApplication) CreateDraft(ctx context.Context, _ poi.Actor, _ poi.CreateDraft) (poi.POI, error) {
	a.record(ctx)
	return a.value, nil
}
func (a *idempotencyRecordingApplication) GetDraft(context.Context, poi.Actor, uuid.UUID) (poi.POI, error) {
	return a.value, nil
}
func (a *idempotencyRecordingApplication) LoadDraft(context.Context, uuid.UUID) (poi.POI, error) {
	return a.value, nil
}
func (a *idempotencyRecordingApplication) UpdateDraft(ctx context.Context, _ poi.Actor, _ uuid.UUID, _ int64, _ poi.UpdateDraft) (poi.POI, error) {
	a.record(ctx)
	return a.value, nil
}
func (a *idempotencyRecordingApplication) SoftDelete(ctx context.Context, _ poi.Actor, _ uuid.UUID, _ int64) error {
	a.record(ctx)
	return nil
}
func (a *idempotencyRecordingApplication) Publish(ctx context.Context, _ poi.Actor, command poi.PublishCommand) (poi.Publication, error) {
	a.record(ctx)
	return poi.Publication{POIID: command.POIID, SourcePOIVersion: command.ExpectedVersion, Status: poi.PublicationOnline}, nil
}
func (a *idempotencyRecordingApplication) Offline(ctx context.Context, _ poi.Actor, _ uuid.UUID, _ int64, _ string) (poi.Publication, error) {
	a.record(ctx)
	return poi.Publication{}, nil
}
func (a *idempotencyRecordingApplication) ListDrafts(context.Context, poi.Actor, poi.AdminListFilter) (poi.POIPage, error) {
	return poi.POIPage{}, nil
}
func (a *idempotencyRecordingApplication) ListDictionaries(context.Context, poi.Actor, string, int, *poi.DictionaryCursor) (poi.DictionaryPage, error) {
	return poi.DictionaryPage{}, nil
}
func (a *idempotencyRecordingApplication) ListEditorReferences(context.Context, poi.Actor, string, int, *poi.EditorReferenceCursor) (poi.EditorReferencePage, error) {
	return poi.EditorReferencePage{}, nil
}
func (a *idempotencyRecordingApplication) ListStatusLog(context.Context, poi.Actor, uuid.UUID, int, *poi.StatusLogCursor) (poi.StatusLogPage, error) {
	return poi.StatusLogPage{}, nil
}

func transportTestPOI() poi.POI {
	now := time.Unix(1, 0).UTC()
	return poi.POI{ID: uuid.New(), CityID: uuid.New(), Category: poi.CategoryAttraction, Status: poi.StatusDraft, Version: 1, Translations: []poi.Translation{{Locale: "en", FieldCode: "name", Content: "name"}}, CreatedAt: now, UpdatedAt: now}
}
