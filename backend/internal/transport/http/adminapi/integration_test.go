package adminapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	integration "github.com/cutimgboy/travel-china/backend/tests/integration"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	adminCityID     = "60000000-0000-5000-8000-000000000001"
	adminTypeID     = "1f000000-0000-5000-8000-000000000001"
	adminMediaID    = "70000000-0000-5000-8000-000000000001"
	adminFacilityID = "5f000000-0000-5000-8000-000000000001"
)

// This is the Task 5 vertical slice: generated routing, authorization seams,
// transport merge rules, the real service, migrated PostgreSQL, and request
// metadata all participate in every operation.
func TestAdminHTTPVerticalSlice(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedAdminPool(t, ctx)
	fixedTime := time.Date(2026, 8, 10, 8, 0, 0, 0, time.UTC)
	service := postgres.NewPOIService(pool, uuid.New, func() time.Time { return fixedTime }, func(ctx context.Context) poi.RequestMetadata {
		requestID, _ := middleware.RequestIDFromContext(ctx)
		clientIP, _ := middleware.ClientIPFromContext(ctx)
		return poi.RequestMetadata{RequestID: requestID, ClientIP: clientIP}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "integration"}
	server := newAllowedAdminServer(t, service, actor)

	create := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois", `{"cityId":"`+adminCityID+`","category":"attraction","sortOrder":7,"categoryDetails":{"category":"attraction","typeId":"`+adminTypeID+`","recommendedDurationMinutes":90},"openingPeriods":[{"weekday":1,"opensAt":"09:00","closesAt":"17:00","crossesMidnight":false,"validFrom":"2026-08-01","validUntil":"2026-12-31"}],"translations":[{"locale":"en","name":"HTTP POI","address":"Shenzhen","bestTimeToVisit":"Spring","tips":"Book ahead"}]}`, "req-create", true)
	if create.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", create.Code, create.Body.String())
	}
	created := decodeDetail(t, create)
	if created.Phone != nil || created.Version != 1 || created.SortOrder != 7 {
		t.Fatalf("created phone/version/sortOrder = %#v/%d/%d", created.Phone, created.Version, created.SortOrder)
	}
	assertAttractionTranslation(t, created, "Spring", "Book ahead")

	phoneValue := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String(), `{"version":1,"phone":"+1 212 555 0100","sortOrder":9}`, "req-phone-value", true)
	assertDetailPhoneVersion(t, phoneValue, "+1 212 555 0100", 2)
	phoneDetail := decodeDetail(t, phoneValue)
	if phoneDetail.SortOrder != 9 {
		t.Fatalf("updated sortOrder = %d, want 9", phoneDetail.SortOrder)
	}
	assertAttractionTranslation(t, phoneDetail, "Spring", "Book ahead")

	translations := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String()+"/translations", `{"version":2,"translations":[{"locale":"zh","name":"中文名"},{"locale":"en","name":"English name","address":"Preserved merge","bestTimeToVisit":"Autumn","tips":"Reserve online"}]}`, "req-translations", true)
	translated := decodeDetail(t, translations)
	assertResponseRequestID(t, translations, "req-translations")
	if translations.Code != http.StatusOK || translated.Phone == nil || *translated.Phone != "+1 212 555 0100" || translated.Version != 3 || translated.SortOrder != 9 {
		t.Fatalf("translation replace lost omitted phone: status=%d detail=%#v", translations.Code, translated)
	}
	assertApprovedManualTranslations(t, ctx, pool, created.Id, 5)
	assertAttractionTranslation(t, translated, "Autumn", "Reserve online")

	wrongTranslation := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String()+"/translations", `{"version":3,"translations":[{"locale":"en","name":"Wrong museum copy","freePolicy":"Not applicable"}]}`, "req-translations-wrong-type", true)
	assertHTTPProblem(t, wrongTranslation, http.StatusUnprocessableEntity, poi.CodeFieldNotApplicable, "req-translations-wrong-type")

	media := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String()+"/media", `{"version":3,"media":[{"mediaAssetId":"`+adminMediaID+`","purpose":"cover","sortOrder":0,"translations":[{"locale":"zh","altText":"中文替代"},{"locale":"en","title":"Cover","altText":"English alt"}]}]}`, "req-media", true)
	mediaDetail := decodeDetail(t, media)
	if media.Code != http.StatusOK || mediaDetail.Version != 4 || len(mediaDetail.Media) != 1 || mediaDetail.Media[0].Translations[0].Locale != generated.En || mediaDetail.Media[0].Translations[1].Title != nil {
		t.Fatalf("media response=%d %#v", media.Code, mediaDetail.Media)
	}

	facilities := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String()+"/facilities", `{"version":4,"facilityIds":["`+adminFacilityID+`"]}`, "req-facilities", true)
	facilityDetail := decodeDetail(t, facilities)
	if facilities.Code != http.StatusOK || facilityDetail.Version != 5 || len(facilityDetail.FacilityIds) != 1 || facilityDetail.FacilityIds[0].String() != adminFacilityID {
		t.Fatalf("facility response=%d %#v", facilities.Code, facilityDetail)
	}

	phoneNull := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String(), `{"version":5,"phone":null}`, "req-phone-null", true)
	cleared := decodeDetail(t, phoneNull)
	if phoneNull.Code != http.StatusOK || cleared.Phone != nil || cleared.Version != 6 {
		t.Fatalf("phone clear response=%d %#v", phoneNull.Code, cleared)
	}

	get := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+created.Id.String(), "", "req-get", false)
	if get.Code != http.StatusOK {
		t.Fatalf("get=%d %s", get.Code, get.Body.String())
	}
	detail := decodeDetail(t, get)
	categoryDetails, err := detail.CategoryDetails.AsAttractionPoiDetails()
	if err != nil {
		t.Fatal(err)
	}
	if get.Code != http.StatusOK || detail.Phone != nil || detail.SortOrder != 9 || len(detail.Translations) != 2 || len(detail.Media) != 1 || len(detail.FacilityIds) != 1 || len(detail.OpeningPeriods) != 1 || detail.OpeningPeriods[0].ValidFrom == nil || categoryDetails.TypeId == nil || categoryDetails.TypeId.String() != adminTypeID || categoryDetails.RecommendedDurationMinutes == nil || *categoryDetails.RecommendedDurationMinutes != 90 {
		t.Fatalf("get detail=%#v category=%#v", detail, categoryDetails)
	}
	assertAttractionTranslation(t, detail, "Autumn", "Reserve online")

	second := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois", `{"cityId":"`+adminCityID+`","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"Second"}]}`, "req-create-second", true)
	if second.Code != http.StatusCreated {
		t.Fatalf("second create=%d %s", second.Code, second.Body.String())
	}
	secondDetail := decodeDetail(t, second)
	injectLegacyTranslation(t, ctx, pool, secondDetail.Id, "free_policy", "legacy museum copy")
	ordinaryUpdate := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+secondDetail.Id.String(), `{"version":1,"sortOrder":4}`, "req-clean-dirty-update", true)
	if ordinaryUpdate.Code != http.StatusOK {
		t.Fatalf("ordinary update with legacy dirty translation=%d %s", ordinaryUpdate.Code, ordinaryUpdate.Body.String())
	}
	updatedSecond := decodeDetail(t, ordinaryUpdate)
	assertTranslationFieldAbsent(t, updatedSecond, "free_policy")
	assertLegacyTranslationCleaned(t, ctx, pool, secondDetail.Id, "req-clean-dirty-update", "free_policy")

	injectLegacyTranslation(t, ctx, pool, secondDetail.Id, "free_policy", "legacy museum copy again")
	replaceFacilities := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+secondDetail.Id.String()+"/facilities", `{"version":2,"facilityIds":["`+adminFacilityID+`"]}`, "req-clean-dirty-facilities", true)
	if replaceFacilities.Code != http.StatusOK {
		t.Fatalf("facility replacement with legacy dirty translation=%d %s", replaceFacilities.Code, replaceFacilities.Body.String())
	}
	facilitySecond := decodeDetail(t, replaceFacilities)
	assertTranslationFieldAbsent(t, facilitySecond, "free_policy")
	assertLegacyTranslationCleaned(t, ctx, pool, secondDetail.Id, "req-clean-dirty-facilities", "free_policy")

	unfilteredResponse := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois?limit=100", "", "req-list-all", false)
	unfiltered := decodeJSON[generated.PoiSummaryPage](t, unfilteredResponse)
	if unfilteredResponse.Code != http.StatusOK || len(unfiltered.Items) != 2 {
		t.Fatalf("unfiltered list=%d %#v", unfilteredResponse.Code, unfiltered)
	}
	foundCreated := false
	for _, item := range unfiltered.Items {
		if item.Id == created.Id {
			foundCreated = true
			if item.SortOrder != 9 || item.Translation.BestTimeToVisit == nil || *item.Translation.BestTimeToVisit != "Autumn" || item.Translation.Tips == nil || *item.Translation.Tips != "Reserve online" || item.Translation.FreePolicy != nil {
				t.Fatalf("listed created POI lost sort/category translation: %#v", item)
			}
		}
	}
	if !foundCreated {
		t.Fatal("unfiltered list did not contain created POI")
	}

	listPath := "/api/admin/v1/pois?cityId=" + adminCityID + "&category=attraction&status=draft&limit=1"
	firstPageResponse := performAdminRequest(t, server, http.MethodGet, listPath, "", "req-list-1", false)
	firstPage := decodeJSON[generated.PoiSummaryPage](t, firstPageResponse)
	if firstPageResponse.Code != http.StatusOK || len(firstPage.Items) != 1 || firstPage.NextCursor == nil {
		t.Fatalf("first page=%d %#v", firstPageResponse.Code, firstPage)
	}
	secondPageResponse := performAdminRequest(t, server, http.MethodGet, listPath+"&cursor="+*firstPage.NextCursor, "", "req-list-2", false)
	secondPage := decodeJSON[generated.PoiSummaryPage](t, secondPageResponse)
	if secondPageResponse.Code != http.StatusOK || len(secondPage.Items) != 1 || secondPage.Items[0].Id == firstPage.Items[0].Id || (secondPage.Items[0].Id != created.Id && secondPage.Items[0].Id != secondDetail.Id) {
		t.Fatalf("second page=%d %#v", secondPageResponse.Code, secondPage)
	}

	dictionaryResponse := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/poi-dictionaries?locale=en&limit=100", "", "req-dictionaries", false)
	dictionaries := decodeJSON[generated.PoiDictionaryPage](t, dictionaryResponse)
	kinds := map[generated.PoiDictionaryEntryKind]bool{}
	for _, item := range dictionaries.Items {
		kinds[item.Kind] = true
	}
	if dictionaryResponse.Code != http.StatusOK || len(kinds) != 5 {
		t.Fatalf("dictionaries=%d kinds=%v items=%#v", dictionaryResponse.Code, kinds, dictionaries.Items)
	}

	statusResponse := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+created.Id.String()+"/status-log?limit=2", "", "req-status-1", false)
	statusPage := decodeJSON[generated.PoiStatusLogPage](t, statusResponse)
	if statusResponse.Code != http.StatusOK || len(statusPage.Items) != 2 || statusPage.NextCursor == nil || !statusPage.Items[0].OccurredAt.Equal(fixedTime) || statusPage.Items[0].Id == statusPage.Items[1].Id {
		t.Fatalf("status page=%d %#v", statusResponse.Code, statusPage)
	}
	olderStatusResponse := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+created.Id.String()+"/status-log?limit=2&cursor="+*statusPage.NextCursor, "", "req-status-2", false)
	olderStatus := decodeJSON[generated.PoiStatusLogPage](t, olderStatusResponse)
	if olderStatusResponse.Code != http.StatusOK || len(olderStatus.Items) != 2 || olderStatus.Items[0].Id == statusPage.Items[0].Id || olderStatus.Items[0].Id == statusPage.Items[1].Id {
		t.Fatalf("older status=%d %#v", olderStatusResponse.Code, olderStatus)
	}
	assertStoredRequestMetadata(t, ctx, pool, created.Id)
	assertAdminReadAudits(t, ctx, pool, actor, created.Id)

	stale := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.Id.String(), `{"version":1,"phone":"+1 212 555 0199"}`, "req-conflict", true)
	assertHTTPProblem(t, stale, http.StatusConflict, poi.CodeVersionConflict, "req-conflict")
	missing := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+uuid.NewString(), "", "req-missing", false)
	assertHTTPProblem(t, missing, http.StatusNotFound, poi.CodeReferenceNotFound, "req-missing")
	invalidReference := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois", `{"cityId":"`+uuid.NewString()+`","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"Missing city"}]}`, "req-validation", true)
	assertHTTPProblem(t, invalidReference, http.StatusUnprocessableEntity, poi.CodeReferenceNotFound, "req-validation")
	malformed := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/not-a-uuid", "", "req-invalid", false)
	assertHTTPProblem(t, malformed, http.StatusBadRequest, "INVALID_REQUEST", "req-invalid")
	for _, testCase := range []struct {
		path      string
		requestID string
	}{
		{path: "/api/admin/v1/pois?cursor=not-a-cursor", requestID: "req-bad-poi-cursor"},
		{path: "/api/admin/v1/poi-dictionaries?locale=en&cursor=not-a-cursor", requestID: "req-bad-dictionary-cursor"},
		{path: "/api/admin/v1/pois/" + created.Id.String() + "/status-log?cursor=not-a-cursor", requestID: "req-bad-status-cursor"},
	} {
		response := performAdminRequest(t, server, http.MethodGet, testCase.path, "", testCase.requestID, false)
		assertHTTPProblem(t, response, http.StatusBadRequest, poi.CodeFieldInvalid, testCase.requestID)
	}

	deleted := performAdminRequest(t, server, http.MethodDelete, "/api/admin/v1/pois/"+created.Id.String()+"?version=6", "", "req-delete", true)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete=%d %s", deleted.Code, deleted.Body.String())
	}
	deletedGet := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+created.Id.String(), "", "req-deleted-get", false)
	assertHTTPProblem(t, deletedGet, http.StatusNotFound, poi.CodeReferenceDeleted, "req-deleted-get")
	remainingResponse := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois?cityId="+adminCityID+"&limit=100", "", "req-remaining", false)
	remaining := decodeJSON[generated.PoiSummaryPage](t, remainingResponse)
	if remainingResponse.Code != http.StatusOK || len(remaining.Items) != 1 || remaining.Items[0].Id != secondDetail.Id {
		t.Fatalf("remaining=%d %#v", remainingResponse.Code, remaining)
	}
}

func assertApprovedManualTranslations(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, want int) {
	t.Helper()
	var total, approved int
	if err := pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (
			WHERE source_kind='manual' AND translation_status='approved' AND is_manually_edited
		)
		FROM content.poi_translations WHERE poi_id=$1`, poiID).Scan(&total, &approved); err != nil {
		t.Fatal(err)
	}
	if total != want || approved != want {
		t.Fatalf("manual translation persistence = total:%d approved:%d, want %d approved manual rows", total, approved, want)
	}
}

func TestAdminHTTPUnknownErrorIsSanitized500(t *testing.T) {
	storageErr := errors.New("secret database DSN")
	server := newAllowedAdminServer(t, failingApplication{err: storageErr}, poi.Actor{ID: uuid.New(), Name: "test"})

	response := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois", `{"cityId":"`+adminCityID+`","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"Failure"}]}`, "req-internal", true)

	assertHTTPProblem(t, response, http.StatusInternalServerError, "INTERNAL_ERROR", "req-internal")
	if strings.Contains(response.Body.String(), storageErr.Error()) {
		t.Fatalf("internal error leaked: %s", response.Body.String())
	}
}

func TestEmbeddedAdminRouterRoutesDetailRead(t *testing.T) {
	value := transportTestPOI()
	server := newAllowedAdminServer(t, &idempotencyRecordingApplication{value: value}, poi.Actor{ID: uuid.New(), Name: "test"})
	response := performAdminRequest(t, server, http.MethodGet, "/api/admin/v1/pois/"+value.ID.String(), "", "req-embedded-get", false)
	if response.Code != http.StatusOK || response.Body.Len() == 0 {
		t.Fatalf("embedded detail route=%d headers=%v body=%q", response.Code, response.Header(), response.Body.String())
	}
}

func newAllowedAdminServer(t *testing.T, app Application, actor poi.Actor) http.Handler {
	t.Helper()
	strict := NewHandler(app, AllowAllAdminAuthorizer{Actor: actor})
	document, err := generated.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	router, err := transportopenapi.NewAdminRouter(document, strict, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }), transportopenapi.NewSlogErrorReporter(slog.Default()))
	if err != nil {
		t.Fatal(err)
	}
	trusted := []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
	return middleware.RequestID(middleware.TrustedClientIP(trusted, router))
}

func performAdminRequest(t *testing.T, server http.Handler, method, target, body, requestID string, idempotent bool) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	request.RemoteAddr = "127.0.0.1:43210"
	request.Header.Set("X-Request-ID", requestID)
	request.Header.Set("X-Forwarded-For", "203.0.113.7")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if idempotent {
		request.Header.Set("Idempotency-Key", requestID)
	}
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete {
		request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

func decodeDetail(t *testing.T, response *httptest.ResponseRecorder) generated.PoiDetail {
	t.Helper()
	return decodeJSON[generated.PoiDetail](t, response)
}

func decodeJSON[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode status=%d body=%s: %v", response.Code, response.Body.String(), err)
	}
	return value
}

func assertDetailPhoneVersion(t *testing.T, response *httptest.ResponseRecorder, phone string, version int64) {
	t.Helper()
	detail := decodeDetail(t, response)
	if response.Code != http.StatusOK || detail.Phone == nil || *detail.Phone != phone || detail.Version != version {
		t.Fatalf("detail response=%d %#v", response.Code, detail)
	}
}

func assertAttractionTranslation(t *testing.T, detail generated.PoiDetail, bestTime, tips string) {
	t.Helper()
	for _, translation := range detail.Translations {
		if translation.Locale != generated.En {
			continue
		}
		if translation.BestTimeToVisit == nil || *translation.BestTimeToVisit != bestTime || translation.Tips == nil || *translation.Tips != tips || translation.FreePolicy != nil || translation.CollectionHighlights != nil {
			t.Fatalf("attraction translation = %#v, want bestTime=%q tips=%q and no museum fields", translation, bestTime, tips)
		}
		return
	}
	t.Fatal("English attraction translation not found")
}

func injectLegacyTranslation(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, fieldCode, content string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO content.poi_translations (
			id, poi_id, locale, field_code, content, source_kind,
			translation_status, is_manually_edited, version, created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, 'en', $2, $3, 'import',
			'draft', false, 1, now(), now()
		)`, poiID, fieldCode, content); err != nil {
		t.Fatalf("inject legacy translation %s: %v", fieldCode, err)
	}
}

func assertTranslationFieldAbsent(t *testing.T, detail generated.PoiDetail, fieldCode string) {
	t.Helper()
	for _, translation := range detail.Translations {
		var present bool
		switch fieldCode {
		case "free_policy":
			present = translation.FreePolicy != nil
		case "collection_highlights":
			present = translation.CollectionHighlights != nil
		case "best_time_to_visit":
			present = translation.BestTimeToVisit != nil
		case "tips":
			present = translation.Tips != nil
		default:
			t.Fatalf("unsupported test field %q", fieldCode)
		}
		if present {
			t.Fatalf("response leaked legacy field %q in %#v", fieldCode, translation)
		}
	}
}

func assertLegacyTranslationCleaned(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, requestID, fieldCode string) {
	t.Helper()
	var remaining int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM content.poi_translations
		WHERE poi_id = $1 AND field_code = $2`, poiID, fieldCode).Scan(&remaining); err != nil {
		t.Fatalf("count legacy translation after %s: %v", requestID, err)
	}
	if remaining != 0 {
		t.Fatalf("legacy translation count after %s = %d, want 0", requestID, remaining)
	}
	var beforeState, afterState []byte
	if err := pool.QueryRow(ctx, `
		SELECT before_state, after_state FROM content.poi_status_log
		WHERE poi_id = $1 AND request_id = $2`, poiID, requestID).Scan(&beforeState, &afterState); err != nil {
		t.Fatalf("read cleanup audit %s: %v", requestID, err)
	}
	if !snapshotHasTranslationField(t, beforeState, fieldCode) || snapshotHasTranslationField(t, afterState, fieldCode) {
		t.Fatalf("cleanup audit %s before=%s after=%s, want %q only before", requestID, beforeState, afterState, fieldCode)
	}
}

func snapshotHasTranslationField(t *testing.T, state []byte, fieldCode string) bool {
	t.Helper()
	var snapshot struct {
		Translations []struct {
			FieldCode string `json:"fieldCode"`
		} `json:"translations"`
	}
	if err := json.Unmarshal(state, &snapshot); err != nil {
		t.Fatalf("decode audit snapshot %s: %v", state, err)
	}
	for _, translation := range snapshot.Translations {
		if translation.FieldCode == fieldCode {
			return true
		}
	}
	return false
}

func assertHTTPProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code, requestID string) {
	t.Helper()
	problem := decodeJSON[generated.ErrorResponse](t, response)
	if response.Code != status || problem.Code != code || problem.RequestId != requestID || response.Header().Get("X-Request-ID") != requestID || problem.FieldErrors == nil {
		t.Fatalf("problem status=%d header=%q body=%#v", response.Code, response.Header().Get("X-Request-ID"), problem)
	}
}

func assertResponseRequestID(t *testing.T, response *httptest.ResponseRecorder, requestID string) {
	t.Helper()
	if response.Header().Get("X-Request-ID") != requestID {
		t.Fatalf("X-Request-ID=%q want %q", response.Header().Get("X-Request-ID"), requestID)
	}
}

func assertStoredRequestMetadata(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID) {
	t.Helper()
	var requestID, clientIP string
	if err := pool.QueryRow(ctx, `SELECT request_id, host(client_ip) FROM content.poi_status_log WHERE poi_id=$1 AND request_id='req-create'`, poiID).Scan(&requestID, &clientIP); err != nil {
		t.Fatalf("status metadata: %v", err)
	}
	if requestID != "req-create" || clientIP != "203.0.113.7" {
		t.Fatalf("status metadata requestID=%q clientIP=%q", requestID, clientIP)
	}
}

func assertAdminReadAudits(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actor poi.Actor, poiID uuid.UUID) {
	t.Helper()
	expected := []struct {
		requestID  string
		action     string
		objectKind string
		objectID   uuid.UUID
	}{
		{"req-get", "poi.read", "poi", poiID},
		{"req-list-all", "poi.listed", "poi_collection", uuid.Nil},
		{"req-list-1", "poi.searched", "poi_collection", uuid.Nil},
		{"req-dictionaries", "poi.dictionaries.viewed", "poi_dictionary_collection", uuid.Nil},
		{"req-status-1", "poi.status_log.viewed", "poi_status_log", poiID},
	}
	for _, want := range expected {
		var action, objectKind, actorName, requestID, clientIP string
		var objectID, actorID uuid.UUID
		var afterState []byte
		err := pool.QueryRow(ctx, `
SELECT action, object_kind, object_id, actor_id, actor_name, request_id, host(client_ip), after_state
FROM platform.audit_log
WHERE request_id = $1`, want.requestID).Scan(&action, &objectKind, &objectID, &actorID, &actorName, &requestID, &clientIP, &afterState)
		if err != nil {
			t.Fatalf("read audit %s: %v", want.requestID, err)
		}
		if action != want.action || objectKind != want.objectKind || objectID != want.objectID || actorID != actor.ID || actorName != actor.Name || requestID != want.requestID || clientIP != "203.0.113.7" {
			t.Fatalf("read audit %s = action:%q kind:%q object:%s actor:%s/%q request:%q ip:%q", want.requestID, action, objectKind, objectID, actorID, actorName, requestID, clientIP)
		}
		var safeState map[string]any
		if err := json.Unmarshal(afterState, &safeState); err != nil || len(safeState) == 0 {
			t.Fatalf("read audit %s safe state = %s, err=%v", want.requestID, afterState, err)
		}
		if _, leaked := safeState["cursor"]; leaked {
			t.Fatalf("read audit %s persisted opaque cursor: %s", want.requestID, afterState)
		}
	}
}

func migratedAdminPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	info := integration.StartPostgres(ctx, t)
	db, err := sql.Open("pgx", info.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	root := repositoryRoot(t)
	if err := goose.UpContext(ctx, db, filepath.Join(root, "db/migrations")); err != nil {
		t.Fatal(err)
	}
	seed, err := os.ReadFile(filepath.Join(root, "db/seeds/dev/00001_shenzhen_and_media.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := info.Pool.Exec(ctx, string(seed)); err != nil {
		t.Fatal(err)
	}
	return info.Pool
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", ".."))
}
