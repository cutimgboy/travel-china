package adminapi

import (
	"context"
	"errors"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestGetAdminPoiAuthorizationUsesGenerated401Variant(t *testing.T) {
	handler := NewHandler(failingApplication{}, DenyAllAdminAuthorizer{})

	response, err := handler.GetAdminPoi(context.Background(), generated.GetAdminPoiRequestObject{PoiId: uuid.New()})

	if err != nil {
		t.Fatalf("GetAdminPoi: %v", err)
	}
	if _, ok := response.(generated.GetAdminPoi401ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("response = %T, want generated 401", response)
	}
}

func TestGetAdminPoiAuthorizationUsesGenerated403Variant(t *testing.T) {
	handler := NewHandler(failingApplication{}, forbiddenAdminAuthorizer{})

	response, err := handler.GetAdminPoi(context.Background(), generated.GetAdminPoiRequestObject{PoiId: uuid.New()})

	if err != nil {
		t.Fatalf("GetAdminPoi: %v", err)
	}
	problem, ok := response.(generated.GetAdminPoi403ApplicationProblemPlusJSONResponse)
	if !ok {
		t.Fatalf("response = %T, want generated 403", response)
	}
	if problem.Code != "FORBIDDEN" || problem.MessageKey != "errors.forbidden" {
		t.Fatalf("problem = %#v", problem)
	}
}

type forbiddenAdminAuthorizer struct{}

func (forbiddenAdminAuthorizer) Authorize(context.Context, AdminAction) (poi.Actor, error) {
	return poi.Actor{}, ErrForbidden
}

func TestStatusLogMapsMissingPOIToGenerated404Variant(t *testing.T) {
	handler := NewHandler(failingApplication{err: &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id"}}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})

	response, err := handler.ListPoiStatusLog(context.Background(), generated.ListPoiStatusLogRequestObject{PoiId: uuid.New()})

	if err != nil {
		t.Fatalf("ListPoiStatusLog: %v", err)
	}
	if _, ok := response.(generated.ListPoiStatusLog404ApplicationProblemPlusJSONResponse); !ok {
		t.Fatalf("response = %T, want generated 404", response)
	}
}

func TestUpdateMapsCategoryAndVersionConflictsToGenerated409Variant(t *testing.T) {
	for _, code := range []string{poi.CodeCategoryLocked, poi.CodeVersionConflict} {
		t.Run(code, func(t *testing.T) {
			handler := NewHandler(failingApplication{err: &poi.DomainError{Code: code, Field: "version"}}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})
			response, err := handler.UpdatePoi(context.Background(), generated.UpdatePoiRequestObject{PoiId: uuid.New(), Body: &generated.UpdatePoiRequest{Version: 1}})
			if err != nil {
				t.Fatalf("UpdatePoi: %v", err)
			}
			if _, ok := response.(generated.UpdatePoi409ApplicationProblemPlusJSONResponse); !ok {
				t.Fatalf("response = %T, want generated 409", response)
			}
		})
	}
}

func TestMutationHandlersPropagateUnexpectedApplicationErrors(t *testing.T) {
	storageErr := errors.New("database password must not be exposed")
	handler := NewHandler(failingApplication{err: storageErr}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})

	tests := []struct {
		name string
		call func() error
	}{
		{name: "delete", call: func() error {
			_, err := handler.DeletePoi(context.Background(), generated.DeletePoiRequestObject{PoiId: uuid.New(), Params: generated.DeletePoiParams{Version: 1}})
			return err
		}},
		{name: "replace translations", call: func() error {
			_, err := handler.ReplacePoiTranslations(context.Background(), generated.ReplacePoiTranslationsRequestObject{PoiId: uuid.New(), Body: &generated.ReplaceTranslationsRequest{Version: 1, Translations: []generated.PoiTranslation{{Locale: generated.En, Name: "name"}}}})
			return err
		}},
		{name: "replace media", call: func() error {
			_, err := handler.ReplacePoiMedia(context.Background(), generated.ReplacePoiMediaRequestObject{PoiId: uuid.New(), Body: &generated.ReplaceMediaRequest{Version: 1, Media: []generated.PoiMedia{}}})
			return err
		}},
		{name: "replace facilities", call: func() error {
			_, err := handler.ReplacePoiFacilities(context.Background(), generated.ReplacePoiFacilitiesRequestObject{PoiId: uuid.New(), Body: &generated.ReplaceFacilitiesRequest{Version: 1, FacilityIds: []uuid.UUID{}}})
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, storageErr) {
				t.Fatalf("error = %v, want original storage error", err)
			}
		})
	}
}

func TestOutOfScopeOperationsReturnExplicitTransportErrors(t *testing.T) {
	handler := NewHandler(failingApplication{}, AllowAllAdminAuthorizer{Actor: poi.Actor{ID: uuid.New(), Name: "test"}})

	if response, err := handler.CreatePoiImport(context.Background(), generated.CreatePoiImportRequestObject{}); response != nil || !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("import response=%T err=%v", response, err)
	}
}
