package publicapi

import (
	"context"
	"errors"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
)

func publicProblem(ctx context.Context, err error) generated.ErrorResponse {
	requestID, _ := middleware.RequestIDFromContext(ctx)
	response := generated.ErrorResponse{
		RequestId: requestID, Code: "INTERNAL_ERROR", MessageKey: "errors.internalError",
		FieldErrors: []generated.FieldError{}, Retryable: false,
	}
	var domainErr *poi.DomainError
	if !errors.As(err, &domainErr) {
		return response
	}
	switch domainErr.Code {
	case poi.CodeReferenceNotFound, poi.CodeReferenceDeleted:
		response.Code = poi.CodeReferenceNotFound
		response.MessageKey = "errors.notFound"
	case poi.CodeFieldInvalid, poi.CodeCoordinateInvalid, poi.CodeCategoryInvalid:
		response.Code = domainErr.Code
		response.MessageKey = "errors.validation"
		if domainErr.Field != "" {
			response.FieldErrors = []generated.FieldError{{Field: domainErr.Field, Code: domainErr.Code}}
		}
	}
	return response
}

func listProblem(ctx context.Context, err error) generated.ListPoisResponseObject {
	problem := publicProblem(ctx, err)
	var domainErr *poi.DomainError
	if errors.As(err, &domainErr) && (domainErr.Code == poi.CodeFieldInvalid || domainErr.Code == poi.CodeCoordinateInvalid || domainErr.Code == poi.CodeCategoryInvalid) {
		return generated.ListPois400ApplicationProblemPlusJSONResponse{
			ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(problem),
		}
	}
	return generated.ListPois500ApplicationProblemPlusJSONResponse(problem)
}

func getProblem(ctx context.Context, err error) generated.GetPoiResponseObject {
	problem := publicProblem(ctx, err)
	var domainErr *poi.DomainError
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case poi.CodeReferenceNotFound, poi.CodeReferenceDeleted:
			return generated.GetPoi404ApplicationProblemPlusJSONResponse(problem)
		case poi.CodeFieldInvalid, poi.CodeCoordinateInvalid, poi.CodeCategoryInvalid:
			return generated.GetPoi400ApplicationProblemPlusJSONResponse{
				ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(problem),
			}
		}
	}
	return generated.GetPoi500ApplicationProblemPlusJSONResponse(problem)
}
