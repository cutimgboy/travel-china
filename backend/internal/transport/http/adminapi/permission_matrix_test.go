package adminapi

import (
	"context"
	"errors"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
)

func TestPOIOperationGroupsUseExactPermissionCodes(t *testing.T) {
	t.Parallel()
	authorizer := &permissionRecordingAuthorizer{actor: poi.Actor{ID: uuid.New(), Name: "operator"}}
	handler := NewHandler(failingApplication{err: &poi.DomainError{Code: poi.CodeReferenceNotFound}}, authorizer, &recordingImportApplication{})
	poiID := uuid.New()
	cases := []struct {
		name string
		want domain.PermissionCode
		call func()
	}{
		{"read detail", domain.PermissionPOIRead, func() {
			_, _ = handler.GetAdminPoi(context.Background(), generated.GetAdminPoiRequestObject{PoiId: poiID})
		}},
		{"read list", domain.PermissionPOIRead, func() { _, _ = handler.ListAdminPois(context.Background(), generated.ListAdminPoisRequestObject{}) }},
		{"write create", domain.PermissionPOIWrite, func() { _, _ = handler.CreatePoi(context.Background(), generated.CreatePoiRequestObject{}) }},
		{"write update", domain.PermissionPOIWrite, func() { _, _ = handler.UpdatePoi(context.Background(), generated.UpdatePoiRequestObject{PoiId: poiID}) }},
		{"publish", domain.PermissionPOIPublish, func() {
			_, _ = handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{PoiId: poiID})
		}},
		{"unpublish", domain.PermissionPOIPublish, func() {
			_, _ = handler.OfflinePoi(context.Background(), generated.OfflinePoiRequestObject{PoiId: poiID})
		}},
		{"import create", domain.PermissionPOIImport, func() { _, _ = handler.CreatePoiImport(context.Background(), generated.CreatePoiImportRequestObject{}) }},
		{"import read", domain.PermissionPOIImport, func() {
			_, _ = handler.GetPoiImport(context.Background(), generated.GetPoiImportRequestObject{BatchId: uuid.New()})
		}},
		{"import review", domain.PermissionPOIImport, func() {
			_, _ = handler.ResolvePoiImportRecord(context.Background(), generated.ResolvePoiImportRecordRequestObject{RecordId: uuid.New()})
		}},
	}
	for _, testCase := range cases {
		authorizer.permissions = nil
		testCase.call()
		if len(authorizer.permissions) != 1 || authorizer.permissions[0] != testCase.want {
			t.Fatalf("%s permissions = %v, want %s", testCase.name, authorizer.permissions, testCase.want)
		}
	}
}

func TestPermissionDenialReturnsForbiddenBeforePOIApplication(t *testing.T) {
	t.Parallel()
	app := &countingPOIApplication{}
	handler := NewHandler(app, &permissionRecordingAuthorizer{err: ErrPermissionDenied})
	response, err := handler.ListAdminPois(context.Background(), generated.ListAdminPoisRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	problem, ok := response.(generated.ListAdminPois403ApplicationProblemPlusJSONResponse)
	if !ok || problem.Code != string(domain.CodePermissionDenied) || app.calls != 0 {
		t.Fatalf("response/calls = %#v/%d", response, app.calls)
	}
}

type permissionRecordingAuthorizer struct {
	actor       poi.Actor
	err         error
	permissions []domain.PermissionCode
}

func (a *permissionRecordingAuthorizer) Authorize(_ context.Context, permission domain.PermissionCode) (poi.Actor, error) {
	a.permissions = append(a.permissions, permission)
	return a.actor, a.err
}

type countingPOIApplication struct{ calls int }

func (a *countingPOIApplication) hit() error { a.calls++; return errors.New("application called") }
func (a *countingPOIApplication) CreateDraft(context.Context, poi.Actor, poi.CreateDraft) (poi.POI, error) {
	return poi.POI{}, a.hit()
}
func (a *countingPOIApplication) GetDraft(context.Context, poi.Actor, uuid.UUID) (poi.POI, error) {
	return poi.POI{}, a.hit()
}
func (a *countingPOIApplication) LoadDraft(context.Context, uuid.UUID) (poi.POI, error) {
	return poi.POI{}, a.hit()
}
func (a *countingPOIApplication) UpdateDraft(context.Context, poi.Actor, uuid.UUID, int64, poi.UpdateDraft) (poi.POI, error) {
	return poi.POI{}, a.hit()
}
func (a *countingPOIApplication) SoftDelete(context.Context, poi.Actor, uuid.UUID, int64) error {
	return a.hit()
}
func (a *countingPOIApplication) Publish(context.Context, poi.Actor, poi.PublishCommand) (poi.Publication, error) {
	return poi.Publication{}, a.hit()
}
func (a *countingPOIApplication) Offline(context.Context, poi.Actor, uuid.UUID, int64, string) (poi.Publication, error) {
	return poi.Publication{}, a.hit()
}
func (a *countingPOIApplication) ListDrafts(context.Context, poi.Actor, poi.AdminListFilter) (poi.POIPage, error) {
	return poi.POIPage{}, a.hit()
}
func (a *countingPOIApplication) ListDictionaries(context.Context, poi.Actor, string, int, *poi.DictionaryCursor) (poi.DictionaryPage, error) {
	return poi.DictionaryPage{}, a.hit()
}
func (a *countingPOIApplication) ListEditorReferences(context.Context, poi.Actor, string, int, *poi.EditorReferenceCursor) (poi.EditorReferencePage, error) {
	return poi.EditorReferencePage{}, a.hit()
}
func (a *countingPOIApplication) ListStatusLog(context.Context, poi.Actor, uuid.UUID, int, *poi.StatusLogCursor) (poi.StatusLogPage, error) {
	return poi.StatusLogPage{}, a.hit()
}
