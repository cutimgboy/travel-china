package publicapi

import (
	"context"
	"math"
	"strings"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

type LocaleFallbackEvent struct {
	POIID     uuid.UUID
	Requested poi.Locale
	Actual    poi.Locale
}

type LocaleFallbackObserver interface {
	ObserveLocaleFallback(context.Context, LocaleFallbackEvent)
}

type noopLocaleFallbackObserver struct{}

func (noopLocaleFallbackObserver) ObserveLocaleFallback(context.Context, LocaleFallbackEvent) {}

type Handler struct {
	store    poi.PublicPOIStore
	resolver PublicMediaURLResolver
	observer LocaleFallbackObserver
}

func NewHandler(store poi.PublicPOIStore, resolver PublicMediaURLResolver, observer LocaleFallbackObserver) *Handler {
	if observer == nil {
		observer = noopLocaleFallbackObserver{}
	}
	return &Handler{store: store, resolver: resolver, observer: observer}
}

var _ generated.StrictServerInterface = (*Handler)(nil)

func (h *Handler) ListPois(ctx context.Context, request generated.ListPoisRequestObject) (generated.ListPoisResponseObject, error) {
	filter, locale, err := publicListFilter(request.Params)
	if err != nil {
		return listProblem(ctx, err), nil
	}
	page, err := h.store.List(ctx, filter)
	if err != nil {
		return listProblem(ctx, err), nil
	}
	items := make([]generated.PublicPoiSummary, 0, len(page.Items))
	actualLocales := make([]poi.Locale, 0, len(page.Items))
	for _, value := range page.Items {
		item, actual, err := summaryFromPublicPOI(value, locale, h.resolver)
		if err != nil {
			return listProblem(ctx, err), nil
		}
		h.observeFallback(ctx, value.POIID, locale, actual)
		items = append(items, item)
		actualLocales = append(actualLocales, actual)
	}
	response := generated.PublicPoiSummaryPage{Items: items, Limit: filter.Limit}
	if encoded := encodePublicPOICursor(page.Next); encoded != "" {
		response.NextCursor = &encoded
	}
	return generated.ListPois200JSONResponse{
		Body:    response,
		Headers: generated.ListPois200ResponseHeaders{ContentLanguage: listContentLanguage(actualLocales, locale)},
	}, nil
}

func (h *Handler) GetPoi(ctx context.Context, request generated.GetPoiRequestObject) (generated.GetPoiResponseObject, error) {
	if !request.Params.Locale.Valid() {
		return getProblem(ctx, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "locale"}), nil
	}
	value, err := h.store.Get(ctx, uuid.UUID(request.PoiId))
	if err != nil {
		return getProblem(ctx, err), nil
	}
	requested := poi.Locale(request.Params.Locale)
	detail, actual, err := detailFromPublicPOI(value, requested, h.resolver)
	if err != nil {
		return getProblem(ctx, err), nil
	}
	h.observeFallback(ctx, value.POIID, requested, actual)
	return generated.GetPoi200JSONResponse{
		Body:    detail,
		Headers: generated.GetPoi200ResponseHeaders{ContentLanguage: generated.Locale(actual)},
	}, nil
}

func listContentLanguage(actualLocales []poi.Locale, requested poi.Locale) string {
	if len(actualLocales) == 0 {
		return string(requested)
	}
	seen := make(map[poi.Locale]struct{}, len(actualLocales))
	ordered := make([]string, 0, len(actualLocales))
	for _, locale := range actualLocales {
		if _, exists := seen[locale]; exists {
			continue
		}
		seen[locale] = struct{}{}
		ordered = append(ordered, string(locale))
	}
	return strings.Join(ordered, ", ")
}

func (h *Handler) observeFallback(ctx context.Context, id uuid.UUID, requested, actual poi.Locale) {
	if requested == actual {
		return
	}
	h.observer.ObserveLocaleFallback(ctx, LocaleFallbackEvent{POIID: id, Requested: requested, Actual: actual})
}

func publicListFilter(params generated.ListPoisParams) (poi.PublicPOIFilter, poi.Locale, error) {
	if !params.Locale.Valid() {
		return poi.PublicPOIFilter{}, "", &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "locale"}
	}
	limit := 20
	if params.Limit != nil {
		limit = int(*params.Limit)
		if limit < 1 || limit > 100 {
			return poi.PublicPOIFilter{}, "", &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "limit"}
		}
	}
	after := (*poi.PublicPOICursor)(nil)
	if params.Cursor != nil {
		decoded, err := decodePublicPOICursor(string(*params.Cursor))
		if err != nil {
			return poi.PublicPOIFilter{}, "", err
		}
		after = decoded
	}
	geo, err := publicGeoRadius(params.Latitude, params.Longitude, params.RadiusMeters)
	if err != nil {
		return poi.PublicPOIFilter{}, "", err
	}
	filter := poi.PublicPOIFilter{Limit: limit, After: after, GeoRadius: geo}
	if params.CityId != nil {
		id := uuid.UUID(*params.CityId)
		filter.CityID = &id
	}
	if params.Category != nil {
		if !params.Category.Valid() {
			return poi.PublicPOIFilter{}, "", &poi.DomainError{Code: poi.CodeCategoryInvalid, Field: "category"}
		}
		category := poi.Category(*params.Category)
		filter.Category = &category
	}
	if params.CuisineId != nil {
		id := uuid.UUID(*params.CuisineId)
		filter.CuisineID = &id
	}
	if params.FacilityId != nil {
		id := uuid.UUID(*params.FacilityId)
		filter.FacilityID = &id
	}
	return filter, poi.Locale(params.Locale), nil
}

func publicGeoRadius(latitude, longitude *float64, radius *int) (*poi.PublicGeoRadius, error) {
	count := 0
	if latitude != nil {
		count++
	}
	if longitude != nil {
		count++
	}
	if radius != nil {
		count++
	}
	if count == 0 {
		return nil, nil
	}
	if count != 3 {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "geoRadius"}
	}
	if math.IsNaN(*latitude) || math.IsInf(*latitude, 0) || *latitude < -90 || *latitude > 90 {
		return nil, &poi.DomainError{Code: poi.CodeCoordinateInvalid, Field: "latitude"}
	}
	if math.IsNaN(*longitude) || math.IsInf(*longitude, 0) || *longitude < -180 || *longitude > 180 {
		return nil, &poi.DomainError{Code: poi.CodeCoordinateInvalid, Field: "longitude"}
	}
	if *radius < 1 || *radius > 50000 {
		return nil, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "radiusMeters"}
	}
	return &poi.PublicGeoRadius{Latitude: *latitude, Longitude: *longitude, RadiusMeters: *radius}, nil
}
