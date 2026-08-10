package adminapi

import (
	"context"
	"errors"
	"net/http"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
)

func problem(ctxRequestID string, err error) (int, generated.ErrorResponse) {
	response := generated.ErrorResponse{RequestId: ctxRequestID, Code: "INTERNAL_ERROR", MessageKey: "errors.internalError", FieldErrors: []generated.FieldError{}, Retryable: false}
	if errors.Is(err, ErrUnauthorized) {
		response.Code = "UNAUTHORIZED"
		response.MessageKey = "errors.unauthorized"
		return http.StatusUnauthorized, response
	}
	var domain *poi.DomainError
	if !errors.As(err, &domain) {
		return http.StatusInternalServerError, response
	}
	response.Code = domain.Code
	if domain.Field != "" {
		response.FieldErrors = []generated.FieldError{{Field: domain.Field, Code: domain.Code}}
	}
	switch domain.Code {
	case poi.CodeReferenceNotFound, poi.CodeReferenceDeleted:
		response.MessageKey = "errors.notFound"
		return http.StatusNotFound, response
	case poi.CodeCategoryLocked, poi.CodeVersionConflict, poi.CodeDictionaryKindMismatch, poi.CodeDictionaryCategoryMismatch, poi.CodeDictionaryInactive, poi.CodeReferenceInUse:
		response.MessageKey = "errors.conflict"
		return http.StatusConflict, response
	default:
		response.MessageKey = "errors.validation"
		return http.StatusUnprocessableEntity, response
	}
}

func requestIDFromContext(ctx context.Context) string {
	if id, ok := middleware.RequestIDFromContext(ctx); ok {
		return id
	}
	return ""
}
func problemBody(ctx context.Context, err error) generated.ErrorResponse {
	_, body := problem(requestIDFromContext(ctx), err)
	return body
}
func unexpected(err error) bool {
	if errors.Is(err, ErrUnauthorized) {
		return false
	}
	var domain *poi.DomainError
	return !errors.As(err, &domain)
}

func createProblem(ctx context.Context, err error) generated.CreatePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.CreatePoi401ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.CreatePoi409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.CreatePoi422ApplicationProblemPlusJSONResponse(p)
	}
}
func getProblem(ctx context.Context, err error) generated.GetAdminPoiResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.GetAdminPoi404ApplicationProblemPlusJSONResponse(p)
}
func updateProblem(ctx context.Context, err error) generated.UpdatePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.UpdatePoi401ApplicationProblemPlusJSONResponse(p)
	case 404:
		return generated.UpdatePoi404ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.UpdatePoi409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.UpdatePoi422ApplicationProblemPlusJSONResponse(p)
	}
}
func deleteProblem(ctx context.Context, err error) generated.DeletePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.DeletePoi401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case 404:
		return generated.DeletePoi404ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.DeletePoi409ApplicationProblemPlusJSONResponse(p)
	}
}
func replaceTranslationsProblem(ctx context.Context, err error) generated.ReplacePoiTranslationsResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.ReplacePoiTranslations401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case 404:
		return generated.ReplacePoiTranslations404ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.ReplacePoiTranslations409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.ReplacePoiTranslations422ApplicationProblemPlusJSONResponse(p)
	}
}
func replaceMediaProblem(ctx context.Context, err error) generated.ReplacePoiMediaResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.ReplacePoiMedia401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case 404:
		return generated.ReplacePoiMedia404ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.ReplacePoiMedia409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.ReplacePoiMedia422ApplicationProblemPlusJSONResponse(p)
	}
}
func replaceFacilitiesProblem(ctx context.Context, err error) generated.ReplacePoiFacilitiesResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.ReplacePoiFacilities401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case 404:
		return generated.ReplacePoiFacilities404ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.ReplacePoiFacilities409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.ReplacePoiFacilities422ApplicationProblemPlusJSONResponse(p)
	}
}
func publishProblem(ctx context.Context, err error) generated.PublishPoiResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.PublishPoi409ApplicationProblemPlusJSONResponse(p)
}
func offlineProblem(ctx context.Context, err error) generated.OfflinePoiResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.OfflinePoi409ApplicationProblemPlusJSONResponse(p)
}
func createImportProblem(ctx context.Context, err error) generated.CreatePoiImportResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.CreatePoiImport422ApplicationProblemPlusJSONResponse(p)
}
func getImportProblem(ctx context.Context, err error) generated.GetPoiImportResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.GetPoiImport404ApplicationProblemPlusJSONResponse(p)
}
func listImportProblem(ctx context.Context, err error) generated.ListPoiImportRecordsResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.ListPoiImportRecords404ApplicationProblemPlusJSONResponse(p)
}
func resolveImportProblem(ctx context.Context, err error) generated.ResolvePoiImportRecordResponseObject {
	_, p := problem(requestIDFromContext(ctx), err)
	return generated.ResolvePoiImportRecord422ApplicationProblemPlusJSONResponse(p)
}
