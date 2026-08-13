package adminapi

import (
	"context"
	"errors"
	"net/http"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	identitydomain "github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
)

var ErrNotImplemented = errors.New("admin operation belongs to a later vertical slice")

type identityUnavailableError struct{ cause error }

func (e *identityUnavailableError) Error() string             { return "administrator identity unavailable" }
func (e *identityUnavailableError) Unwrap() error             { return e.cause }
func (e *identityUnavailableError) IdentityUnavailable() bool { return true }

func IsIdentityUnavailable(err error) bool {
	var target *identityUnavailableError
	return errors.As(err, &target)
}

func managementUnavailable(err error) error {
	if err == nil || errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrPermissionDenied) {
		return nil
	}
	var domain *identitydomain.Error
	if errors.As(err, &domain) {
		return nil
	}
	return &identityUnavailableError{cause: err}
}

func problem(ctxRequestID string, err error) (int, generated.ErrorResponse) {
	response := generated.ErrorResponse{RequestId: ctxRequestID, Code: "INTERNAL_ERROR", MessageKey: "errors.internalError", FieldErrors: []generated.FieldError{}, Retryable: false}
	if errors.Is(err, ErrUnauthorized) {
		response.Code = "UNAUTHORIZED"
		response.MessageKey = "errors.unauthorized"
		return http.StatusUnauthorized, response
	}
	if errors.Is(err, ErrPermissionDenied) {
		response.Code = string(identitydomain.CodePermissionDenied)
		response.MessageKey = "errors.permissionDenied"
		return http.StatusForbidden, response
	}
	if errors.Is(err, ErrForbidden) {
		response.Code = "FORBIDDEN"
		response.MessageKey = "errors.forbidden"
		return http.StatusForbidden, response
	}
	var importDomain *importing.DomainError
	if errors.As(err, &importDomain) {
		response.Code = string(importDomain.Code)
		switch importDomain.Code {
		case importing.CodeNotFound:
			response.MessageKey = "errors.notFound"
			return http.StatusNotFound, response
		case importing.CodeStateConflict, importing.CodeAlreadyResolved, importing.CodeVersionConflict:
			response.MessageKey = "errors.conflict"
			return http.StatusConflict, response
		case importing.CodeFileInvalid:
			response.MessageKey = "errors.validation"
			return http.StatusUnprocessableEntity, response
		}
	}
	var publicationValidation *poi.PublicationValidationError
	if errors.As(err, &publicationValidation) {
		response.Code = poi.CodePublicationInvalid
		response.MessageKey = "errors.validation"
		response.FieldErrors = make([]generated.FieldError, len(publicationValidation.Fields))
		for index, field := range publicationValidation.Fields {
			response.FieldErrors[index] = generated.FieldError{Field: field.Field, Code: field.Code}
		}
		return http.StatusUnprocessableEntity, response
	}
	var domain *poi.DomainError
	if !errors.As(err, &domain) {
		return http.StatusInternalServerError, response
	}
	status, messageKey, ok := domainErrorResponse(domain.Code)
	if !ok {
		return http.StatusInternalServerError, response
	}
	response.Code = domain.Code
	response.MessageKey = messageKey
	if domain.Field != "" {
		response.FieldErrors = []generated.FieldError{{Field: domain.Field, Code: domain.Code}}
	}
	return status, response
}

func domainErrorResponse(code string) (int, string, bool) {
	switch code {
	case poi.CodeReferenceNotFound, poi.CodeReferenceDeleted:
		return http.StatusNotFound, "errors.notFound", true
	case poi.CodeCategoryLocked, poi.CodeVersionConflict, poi.CodeDictionaryKindMismatch, poi.CodeDictionaryCategoryMismatch, poi.CodeDictionaryInactive, poi.CodeReferenceInUse, poi.CodeIdempotencyConflict, poi.CodePublicationStateConflict:
		return http.StatusConflict, "errors.conflict", true
	case poi.CodeCategoryInvalid, poi.CodeCoordinateInvalid, poi.CodeFieldInvalid, poi.CodeFieldNotApplicable, poi.CodeDerivedFieldReadOnly, poi.CodeActorInvalid:
		return http.StatusUnprocessableEntity, "errors.validation", true
	default:
		return http.StatusInternalServerError, "errors.internalError", false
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
	if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrForbidden) {
		return false
	}
	var domain *poi.DomainError
	if !errors.As(err, &domain) {
		return true
	}
	_, _, known := domainErrorResponse(domain.Code)
	return !known
}

func unexpectedImport(err error) bool {
	if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrForbidden) {
		return false
	}
	var domain *importing.DomainError
	if errors.As(err, &domain) {
		return false
	}
	return unexpected(err)
}

func createImportProblem(ctx context.Context, err error) generated.CreatePoiImportResponseObject {
	status, body := problem(requestIDFromContext(ctx), err)
	switch status {
	case http.StatusUnauthorized:
		return generated.CreatePoiImport401ApplicationProblemPlusJSONResponse(body)
	case http.StatusForbidden:
		return generated.CreatePoiImport403ApplicationProblemPlusJSONResponse(body)
	case http.StatusConflict:
		return generated.CreatePoiImport409ApplicationProblemPlusJSONResponse(body)
	case http.StatusUnprocessableEntity:
		return generated.CreatePoiImport422ApplicationProblemPlusJSONResponse(body)
	case http.StatusBadRequest:
		return generated.CreatePoiImport400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(body)}
	default:
		return generated.CreatePoiImport500ApplicationProblemPlusJSONResponse(body)
	}
}

func getImportProblem(ctx context.Context, err error) generated.GetPoiImportResponseObject {
	status, body := problem(requestIDFromContext(ctx), err)
	if status == http.StatusUnauthorized {
		return generated.GetPoiImport401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(body)}
	}
	if status == http.StatusForbidden {
		return generated.GetPoiImport403ApplicationProblemPlusJSONResponse(body)
	}
	if status == http.StatusNotFound {
		return generated.GetPoiImport404ApplicationProblemPlusJSONResponse(body)
	}
	return generated.GetPoiImport500ApplicationProblemPlusJSONResponse(body)
}

func listImportProblem(ctx context.Context, err error) generated.ListPoiImportRecordsResponseObject {
	status, body := problem(requestIDFromContext(ctx), err)
	if status == http.StatusUnauthorized {
		return generated.ListPoiImportRecords401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(body)}
	}
	if status == http.StatusForbidden {
		return generated.ListPoiImportRecords403ApplicationProblemPlusJSONResponse(body)
	}
	if status == http.StatusNotFound {
		return generated.ListPoiImportRecords404ApplicationProblemPlusJSONResponse(body)
	}
	return generated.ListPoiImportRecords500ApplicationProblemPlusJSONResponse(body)
}

func resolveImportProblem(ctx context.Context, err error) generated.ResolvePoiImportRecordResponseObject {
	status, body := problem(requestIDFromContext(ctx), err)
	switch status {
	case http.StatusUnauthorized:
		return generated.ResolvePoiImportRecord401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(body)}
	case http.StatusForbidden:
		return generated.ResolvePoiImportRecord403ApplicationProblemPlusJSONResponse(body)
	case http.StatusNotFound:
		return generated.ResolvePoiImportRecord404ApplicationProblemPlusJSONResponse(body)
	case http.StatusConflict:
		return generated.ResolvePoiImportRecord409ApplicationProblemPlusJSONResponse(body)
	case http.StatusUnprocessableEntity:
		return generated.ResolvePoiImportRecord422ApplicationProblemPlusJSONResponse(body)
	default:
		return generated.ResolvePoiImportRecord500ApplicationProblemPlusJSONResponse(body)
	}
}

func publishProblem(ctx context.Context, err error) generated.PublishPoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case http.StatusUnauthorized:
		return generated.PublishPoi401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case http.StatusForbidden:
		return generated.PublishPoi403ApplicationProblemPlusJSONResponse(p)
	case http.StatusNotFound:
		return generated.PublishPoi404ApplicationProblemPlusJSONResponse(p)
	case http.StatusConflict:
		return generated.PublishPoi409ApplicationProblemPlusJSONResponse(p)
	case http.StatusUnprocessableEntity:
		return generated.PublishPoi422ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.PublishPoi500ApplicationProblemPlusJSONResponse(p)
	}
}

func offlineProblem(ctx context.Context, err error) generated.OfflinePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case http.StatusUnauthorized:
		return generated.OfflinePoi401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	case http.StatusForbidden:
		return generated.OfflinePoi403ApplicationProblemPlusJSONResponse(p)
	case http.StatusNotFound:
		return generated.OfflinePoi404ApplicationProblemPlusJSONResponse(p)
	case http.StatusConflict, http.StatusUnprocessableEntity:
		return generated.OfflinePoi409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.OfflinePoi500ApplicationProblemPlusJSONResponse(p)
	}
}

func createProblem(ctx context.Context, err error) generated.CreatePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.CreatePoi401ApplicationProblemPlusJSONResponse(p)
	case 403:
		return generated.CreatePoi403ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.CreatePoi409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.CreatePoi422ApplicationProblemPlusJSONResponse(p)
	}
}
func getProblem(ctx context.Context, err error) generated.GetAdminPoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	if status == http.StatusUnauthorized {
		return generated.GetAdminPoi401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	}
	if status == http.StatusForbidden {
		return generated.GetAdminPoi403ApplicationProblemPlusJSONResponse(p)
	}
	return generated.GetAdminPoi404ApplicationProblemPlusJSONResponse(p)
}
func updateProblem(ctx context.Context, err error) generated.UpdatePoiResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch status {
	case 401:
		return generated.UpdatePoi401ApplicationProblemPlusJSONResponse(p)
	case 403:
		return generated.UpdatePoi403ApplicationProblemPlusJSONResponse(p)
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
	case 403:
		return generated.DeletePoi403ApplicationProblemPlusJSONResponse(p)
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
	case 403:
		return generated.ReplacePoiTranslations403ApplicationProblemPlusJSONResponse(p)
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
	case 403:
		return generated.ReplacePoiMedia403ApplicationProblemPlusJSONResponse(p)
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
	case 403:
		return generated.ReplacePoiFacilities403ApplicationProblemPlusJSONResponse(p)
	case 404:
		return generated.ReplacePoiFacilities404ApplicationProblemPlusJSONResponse(p)
	case 409:
		return generated.ReplacePoiFacilities409ApplicationProblemPlusJSONResponse(p)
	default:
		return generated.ReplacePoiFacilities422ApplicationProblemPlusJSONResponse(p)
	}
}
func statusLogProblem(ctx context.Context, err error) generated.ListPoiStatusLogResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	switch {
	case status == http.StatusUnauthorized:
		return generated.ListPoiStatusLog401ApplicationProblemPlusJSONResponse(p)
	case status == http.StatusForbidden:
		return generated.ListPoiStatusLog403ApplicationProblemPlusJSONResponse(p)
	case cursorDomainError(err):
		return generated.ListPoiStatusLog400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	default:
		return generated.ListPoiStatusLog404ApplicationProblemPlusJSONResponse(p)
	}
}

func listAdminProblem(ctx context.Context, err error) generated.ListAdminPoisResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	if errors.Is(err, ErrUnauthorized) {
		return generated.ListAdminPois401ApplicationProblemPlusJSONResponse(p)
	}
	if status == http.StatusForbidden {
		return generated.ListAdminPois403ApplicationProblemPlusJSONResponse(p)
	}
	return generated.ListAdminPois400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
}

func listDictionariesProblem(ctx context.Context, err error) generated.ListPoiDictionariesResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	if errors.Is(err, ErrUnauthorized) {
		return generated.ListPoiDictionaries401ApplicationProblemPlusJSONResponse(p)
	}
	if status == http.StatusForbidden {
		return generated.ListPoiDictionaries403ApplicationProblemPlusJSONResponse(p)
	}
	return generated.ListPoiDictionaries400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
}

func editorReferencesProblem(ctx context.Context, err error) generated.ListPoiEditorReferencesResponseObject {
	status, p := problem(requestIDFromContext(ctx), err)
	if errors.Is(err, ErrUnauthorized) {
		return generated.ListPoiEditorReferences401ApplicationProblemPlusJSONResponse(p)
	}
	if status == http.StatusForbidden {
		return generated.ListPoiEditorReferences403ApplicationProblemPlusJSONResponse(p)
	}
	if cursorDomainError(err) {
		return generated.ListPoiEditorReferences400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(p)}
	}
	return generated.ListPoiEditorReferences500ApplicationProblemPlusJSONResponse(p)
}

func cursorDomainError(err error) bool {
	var domain *poi.DomainError
	return errors.As(err, &domain) && domain.Code == poi.CodeFieldInvalid && domain.Field == "cursor"
}
