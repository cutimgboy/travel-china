package adminapi

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestPublishPoiReturnsTheImmutableWrittenSnapshot(t *testing.T) {
	actor := poi.Actor{ID: uuid.New(), Name: "publisher"}
	working := publicationTransportPOI(t, "snapshot name")
	snapshot, err := poi.NewSnapshotV1(working)
	if err != nil {
		t.Fatal(err)
	}
	working.Translations[0].Content = "later working name"
	app := &publicationApplication{
		failingApplication: failingApplication{},
		publication: poi.Publication{
			ID: uuid.New(), POIID: snapshot.POIID, SourcePOIVersion: 7,
			SchemaVersion: poi.SnapshotSchemaVersion, Status: poi.PublicationOnline,
			Snapshot: snapshot, PublishedAt: time.Unix(200, 0).UTC(),
		},
		working: working,
	}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: actor})

	response, err := handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{
		PoiId: working.ID, Params: generated.PublishPoiParams{IdempotencyKey: "publish-key"},
		Body: &generated.VersionedActionRequest{Version: 7},
	})
	if err != nil {
		t.Fatalf("PublishPoi() error = %v", err)
	}
	body, ok := response.(generated.PublishPoi200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want generated 200", response)
	}
	detail := generated.PoiDetail(body)
	if detail.Status != generated.Online || detail.Version != 8 || detail.Translation.Name != "snapshot name" {
		t.Fatalf("detail status/version/name = %s/%d/%q", detail.Status, detail.Version, detail.Translation.Name)
	}
	if app.loadCalls != 0 {
		t.Fatalf("PublishPoi loaded mutable working state %d times", app.loadCalls)
	}
	if app.publishCommand.POIID != working.ID || app.publishCommand.ExpectedVersion != 7 || app.publishCommand.IdempotencyKey != "publish-key" || app.actor != actor {
		t.Fatalf("publish call = actor %#v command %#v", app.actor, app.publishCommand)
	}
}

func TestOfflinePoiReturnsImmutableOfflineActionWithoutLoadingWorkingState(t *testing.T) {
	actor := poi.Actor{ID: uuid.New(), Name: "publisher"}
	working := publicationTransportPOI(t, "offline snapshot")
	snapshot, err := poi.NewSnapshotV1(working)
	if err != nil {
		t.Fatal(err)
	}
	app := &publicationApplication{failingApplication: failingApplication{}, publication: poi.Publication{
		ID: uuid.New(), POIID: working.ID, SourcePOIVersion: 8, SchemaVersion: poi.SnapshotSchemaVersion,
		Status: poi.PublicationOffline, Snapshot: snapshot, PublishedAt: time.Unix(300, 0).UTC(),
	}}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: actor})

	response, err := handler.OfflinePoi(context.Background(), generated.OfflinePoiRequestObject{
		PoiId: working.ID, Params: generated.OfflinePoiParams{IdempotencyKey: "offline-key"},
		Body: &generated.VersionedActionRequest{Version: 8},
	})
	if err != nil {
		t.Fatalf("OfflinePoi() error = %v", err)
	}
	body, ok := response.(generated.OfflinePoi200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want generated 200", response)
	}
	detail := generated.PoiDetail(body)
	if detail.Status != generated.Offline || detail.Version != 9 || detail.Translation.Name != "offline snapshot" {
		t.Fatalf("detail status/version/name = %s/%d/%q", detail.Status, detail.Version, detail.Translation.Name)
	}
	if app.loadCalls != 0 {
		t.Fatalf("OfflinePoi loaded mutable working state %d times", app.loadCalls)
	}
	if app.offlineID != working.ID || app.offlineVersion != 8 || app.offlineKey != "offline-key" || app.actor != actor {
		t.Fatalf("offline call = actor %#v id/version/key %s/%d/%q", app.actor, app.offlineID, app.offlineVersion, app.offlineKey)
	}
}

func TestPublishPoiMapsStableContractProblems(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want any
	}{
		{name: "not found", err: &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id"}, want: generated.PublishPoi404ApplicationProblemPlusJSONResponse{}},
		{name: "version conflict", err: &poi.DomainError{Code: poi.CodeVersionConflict, Field: "version"}, want: generated.PublishPoi409ApplicationProblemPlusJSONResponse{}},
		{name: "idempotency conflict", err: &poi.DomainError{Code: poi.CodeIdempotencyConflict, Field: "idempotencyKey"}, want: generated.PublishPoi409ApplicationProblemPlusJSONResponse{}},
		{name: "state conflict", err: &poi.DomainError{Code: poi.CodePublicationStateConflict, Field: "status"}, want: generated.PublishPoi409ApplicationProblemPlusJSONResponse{}},
		{name: "validation", err: &poi.PublicationValidationError{Fields: []poi.PublicationFieldError{{Field: "location", Code: "required"}}}, want: generated.PublishPoi422ApplicationProblemPlusJSONResponse{}},
		{name: "unexpected", err: errors.New("secret database error"), want: generated.PublishPoi500ApplicationProblemPlusJSONResponse{}},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			handler := NewHandler(failingApplication{err: testCase.err}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "publisher"}})
			response, err := handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{PoiId: uuid.New(), Params: generated.PublishPoiParams{IdempotencyKey: "key"}, Body: &generated.VersionedActionRequest{Version: 1}})
			if err != nil {
				t.Fatalf("PublishPoi() error = %v", err)
			}
			if reflect.TypeOf(response) != reflect.TypeOf(testCase.want) {
				t.Fatalf("response = %T, want %T", response, testCase.want)
			}
			if validation, ok := response.(generated.PublishPoi422ApplicationProblemPlusJSONResponse); ok {
				if validation.Code != poi.CodePublicationInvalid || len(validation.FieldErrors) != 1 || validation.FieldErrors[0].Field != "location" {
					t.Fatalf("validation problem = %#v", validation)
				}
			}
			if internal, ok := response.(generated.PublishPoi500ApplicationProblemPlusJSONResponse); ok && internal.Code != "INTERNAL_ERROR" {
				t.Fatalf("500 problem = %#v", internal)
			}
		})
	}
}

func TestPublishPoiMapsCorruptWrittenSnapshotToSanitized500(t *testing.T) {
	id := uuid.New()
	app := &publicationApplication{publication: poi.Publication{
		POIID: id, SourcePOIVersion: 1, SchemaVersion: poi.SnapshotSchemaVersion, Status: poi.PublicationOnline,
		Snapshot: poi.SnapshotV1{SchemaVersion: poi.SnapshotSchemaVersion, POIID: id, Category: poi.CategoryAttraction},
	}}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "publisher"}})

	response, err := handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{
		PoiId: id, Params: generated.PublishPoiParams{IdempotencyKey: "corrupt-snapshot"}, Body: &generated.VersionedActionRequest{Version: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	problem, ok := response.(generated.PublishPoi500ApplicationProblemPlusJSONResponse)
	if !ok || problem.Code != "INTERNAL_ERROR" {
		t.Fatalf("response = %T %#v, want sanitized 500", response, response)
	}
}

func TestPublicationHandlersAuthorizeBeforeCallingApplication(t *testing.T) {
	app := &publicationApplication{failingApplication: failingApplication{}}
	handler := NewHandler(app, DenyAllAdminAuthorizer{})
	publish, err := handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := publish.(generated.PublishPoi401ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("publish response = %T, want 401", publish)
	}
	offline, err := handler.OfflinePoi(context.Background(), generated.OfflinePoiRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := offline.(generated.OfflinePoi401ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("offline response = %T, want 401", offline)
	}
	if app.publishCalls != 0 || app.offlineCalls != 0 {
		t.Fatalf("application calls = publish:%d offline:%d", app.publishCalls, app.offlineCalls)
	}
}

func TestPublicationHandlersValidateVersionAndIdempotencyKeyBeforeApplication(t *testing.T) {
	app := &publicationApplication{failingApplication: failingApplication{}}
	handler := NewHandler(app, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "publisher"}})

	publish, err := handler.PublishPoi(context.Background(), generated.PublishPoiRequestObject{
		PoiId: uuid.New(), Params: generated.PublishPoiParams{IdempotencyKey: "   "}, Body: &generated.VersionedActionRequest{Version: 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := publish.(generated.PublishPoi422ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("publish response = %T, want 422", publish)
	}
	offline, err := handler.OfflinePoi(context.Background(), generated.OfflinePoiRequestObject{
		PoiId: uuid.New(), Params: generated.OfflinePoiParams{IdempotencyKey: ""}, Body: &generated.VersionedActionRequest{Version: 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := offline.(generated.OfflinePoi409ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("offline response = %T, want 409", offline)
	}
	if app.publishCalls != 0 || app.offlineCalls != 0 {
		t.Fatalf("invalid input reached application: publish=%d offline=%d", app.publishCalls, app.offlineCalls)
	}
}

func TestPublicationHandlerIdempotencyKeyLimitCountsUnicodeCharacters(t *testing.T) {
	if err := publicationActionInputError(uuid.New(), 1, strings.Repeat("界", 200)); err != nil {
		t.Fatalf("200-character Unicode key error = %v", err)
	}
	err := publicationActionInputError(uuid.New(), 1, strings.Repeat("界", 201))
	var domainErr *poi.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != poi.CodeFieldInvalid || domainErr.Field != "idempotencyKey" {
		t.Fatalf("201-character Unicode key error = %v, want idempotencyKey field error", err)
	}
}

type publicationApplication struct {
	failingApplication
	publication                poi.Publication
	working                    poi.POI
	actor                      poi.Actor
	publishCommand             poi.PublishCommand
	publishCalls, offlineCalls int
	loadCalls                  int
	offlineID                  uuid.UUID
	offlineVersion             int64
	offlineKey                 string
}

func (a *publicationApplication) Publish(_ context.Context, actor poi.Actor, command poi.PublishCommand) (poi.Publication, error) {
	a.publishCalls++
	a.actor, a.publishCommand = actor, command
	return a.publication, a.err
}

func (a *publicationApplication) Offline(_ context.Context, actor poi.Actor, id uuid.UUID, version int64, key string) (poi.Publication, error) {
	a.offlineCalls++
	a.actor, a.offlineID, a.offlineVersion, a.offlineKey = actor, id, version, key
	return a.publication, a.err
}

func (a *publicationApplication) LoadDraft(context.Context, uuid.UUID) (poi.POI, error) {
	a.loadCalls++
	return a.working, a.err
}

func publicationTransportPOI(t *testing.T, name string) poi.POI {
	t.Helper()
	value := transportTestPOI()
	value.Status = poi.StatusDraft
	value.Version = 7
	value.Location = &poi.GeoPoint{Longitude: 114.05, Latitude: 22.54}
	typeID := uuid.New()
	value.SubTypeID = &typeID
	value.Translations = []poi.Translation{{POIID: value.ID, Locale: "en", FieldCode: "name", Content: name, TranslationStatus: "approved"}}
	return value
}
