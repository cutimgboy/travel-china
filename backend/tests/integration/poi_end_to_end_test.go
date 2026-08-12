package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	generatedadmin "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	generatedpublic "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/adapters/objectstore"
	"github.com/cutimgboy/travel-china/backend/internal/bootstrap"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	contentpostgres "github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	identitydomain "github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	admintransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/adminapi"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	publictransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/publicapi"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	e2eCityID    = "60000000-0000-5000-8000-000000000001"
	e2eMediaID   = "70000000-0000-5000-8000-000000000001"
	e2eCuisineID = "2f000000-0000-5000-8000-000000000001"
)

func TestPOIEndToEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	info := migratedAndSeededPOIPool(t, ctx)
	objects := objectstore.NewMemoryStore()
	actor := poi.Actor{ID: uuid.New(), Name: "synthetic e2e operator"}
	metadata := func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "synthetic-e2e"} }
	poiService := contentpostgres.NewPOIService(info.Pool, uuid.New, time.Now, metadata)
	importService := importing.NewService(contentpostgres.NewImportStore(info.Pool), objects, importing.NewWorkbookParser(), poiService, uuid.New, time.Now, importing.WithRequestMetadataProvider(metadata))
	server := newPOIE2EServer(t, info.Pool, poiService, importService, actor)
	matchingPhone := "+8675512345678"
	existingCandidate, err := poiService.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: uuid.MustParse(e2eCityID), Category: poi.CategoryRestaurant, Phone: &matchingPhone,
		Translations: []poi.TranslationInput{
			{Locale: "zh", FieldCode: "name", Content: "合成海鲜店02"},
			{Locale: "zh", FieldCode: "address", Content: "合成路2号"},
		},
	})
	if err != nil {
		t.Fatalf("create existing import candidate: %v", err)
	}

	referenceObserver := newE2EReferenceObserver()
	worker, err := bootstrap.NewWorker(info.Pool, objects, 30*time.Second, time.Second, slog.Default(), bootstrap.WithReferenceObserver(referenceObserver))
	if err != nil {
		t.Fatal(err)
	}
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan error, 1)
	go func() { workerDone <- worker.Run(workerCtx) }()
	t.Cleanup(func() {
		stopWorker()
		if err := <-workerDone; err != nil {
			t.Errorf("worker shutdown: %v", err)
		}
	})
	normalReferenceObservation := referenceObserver.Wait(t, ctx)
	normalReferences := normalReferenceObservation.Report
	if normalReferences.Total != 0 || len(normalReferences.Families) != 0 {
		t.Fatalf("initial Job-runner reconciliation has reference orphans: %#v", normalReferences)
	}

	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{})
	uploadBody, contentType := e2eImportMultipart(t, workbook)
	upload := e2eRequest(server, http.MethodPost, "/api/admin/v1/poi-imports", uploadBody, map[string]string{
		"Content-Type": contentType, "Idempotency-Key": "synthetic-upload-v1", "X-CSRF-Token": "test-only-generated-contract-fixture",
	})
	if upload.Code != http.StatusAccepted {
		t.Fatalf("upload = %d %s", upload.Code, upload.Body.String())
	}
	batch := e2eDecode[generatedadmin.ImportBatchSummary](t, upload)
	waitForBatchReady(t, server, batch.Id)

	records := e2eRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batch.Id.String()+"/records?limit=100", nil, nil)
	if records.Code != http.StatusOK {
		t.Fatalf("list import records = %d %s", records.Code, records.Body.String())
	}
	page := e2eDecode[generatedadmin.ImportRecordPage](t, records)
	if len(page.Items) != 14 {
		t.Fatalf("import records = %d, want 14", len(page.Items))
	}
	matched := e2eRecordAtRow(t, page.Items, 3)
	if matched.Status != generatedadmin.ImportRecordStatus("suggested_match") || matched.Candidates == nil || len(*matched.Candidates) != 1 {
		t.Fatalf("matched import record = %#v, want one suggested candidate", matched)
	}
	candidate := (*matched.Candidates)[0]
	if candidate.PoiId != existingCandidate.ID || candidate.Score != 1 || strings.Join(candidate.ReasonCodes, ",") != "NAME_EXACT,PHONE_EXACT,ADDRESS_EXACT" {
		t.Fatalf("persisted import candidate = %#v, want exact existing POI with ordered reason codes", candidate)
	}
	unmatched := e2eRecordAtRow(t, page.Items, 2)
	if unmatched.Status != generatedadmin.ImportRecordStatus("unmatched") || (unmatched.Candidates != nil && len(*unmatched.Candidates) != 0) {
		t.Fatalf("unmatched import record = %#v", unmatched)
	}
	resolve := e2eRequest(server, http.MethodPost, "/api/admin/v1/poi-import-records/"+unmatched.Id.String()+"/resolve", strings.NewReader(`{"version":1,"decision":"create_draft"}`), map[string]string{
		"Content-Type": "application/json", "Idempotency-Key": "synthetic-create-draft", "X-CSRF-Token": "test-only-generated-contract-fixture",
	})
	if resolve.Code != http.StatusOK {
		t.Fatalf("resolve = %d %s", resolve.Code, resolve.Body.String())
	}
	var poiID uuid.UUID
	if err := info.Pool.QueryRow(ctx, `SELECT linked_poi_id FROM content.poi_import_records WHERE id=$1`, unmatched.Id).Scan(&poiID); err != nil {
		t.Fatalf("read resolved linked POI: %v", err)
	}
	for _, record := range page.Items {
		if record.Id == unmatched.Id {
			continue
		}
		ignored := e2eRequest(
			server,
			http.MethodPost,
			"/api/admin/v1/poi-import-records/"+record.Id.String()+"/resolve",
			strings.NewReader(fmt.Sprintf(`{"version":%d,"decision":"ignore"}`, record.Version)),
			map[string]string{"Content-Type": "application/json", "Idempotency-Key": fmt.Sprintf("synthetic-ignore-row-%d", record.RowNumber), "X-CSRF-Token": "test-only-generated-contract-fixture"},
		)
		if ignored.Code != http.StatusOK {
			t.Fatalf("ignore row %d = %d %s", record.RowNumber, ignored.Code, ignored.Body.String())
		}
	}
	completedBatch, err := importService.GetBatch(ctx, batch.Id)
	if err != nil {
		t.Fatalf("read completed import batch: %v", err)
	}
	if completedBatch.Status != importing.BatchStatusCompleted || completedBatch.CompletedAt == nil ||
		completedBatch.TotalRecords != 14 || completedBatch.ValidRecords != 14 || completedBatch.PendingReviewRecords != 0 ||
		completedBatch.IgnoredRecords != 13 || completedBatch.FailedRecords != 0 {
		t.Fatalf("completed import lifecycle = %#v", completedBatch)
	}
	blockedPublish := e2eRequest(server, http.MethodPost, "/api/admin/v1/pois/"+poiID.String()+"/publish", strings.NewReader(`{"version":1}`), e2eJSONHeaders("synthetic-blocked-publish"))
	if blockedPublish.Code != http.StatusUnprocessableEntity {
		t.Fatalf("incomplete draft publish = %d, want 422: %s", blockedPublish.Code, blockedPublish.Body.String())
	}
	problem := e2eDecode[generatedadmin.ErrorResponse](t, blockedPublish)
	for _, field := range []string{"location", "translations.en.description", "media.cover"} {
		if !e2eHasFieldError(problem.FieldErrors, field) {
			t.Fatalf("incomplete draft error omitted %s: %#v", field, problem.FieldErrors)
		}
	}
	unchanged := e2eDecode[generatedadmin.PoiDetail](t, e2eRequest(server, http.MethodGet, "/api/admin/v1/pois/"+poiID.String(), nil, nil))
	if unchanged.Version != 1 {
		t.Fatalf("rejected publication advanced draft version to %d", unchanged.Version)
	}

	translations := e2eTranslationsJSON()
	replacedTranslations := e2eRequest(server, http.MethodPut, "/api/admin/v1/pois/"+poiID.String()+"/translations", strings.NewReader(`{"version":1,"translations":`+translations+`}`), e2eJSONHeaders("synthetic-translations"))
	assertE2EStatus(t, replacedTranslations, http.StatusOK, "replace 13 translations")
	replacedMedia := e2eRequest(server, http.MethodPut, "/api/admin/v1/pois/"+poiID.String()+"/media", strings.NewReader(e2eMediaJSON()), e2eJSONHeaders("synthetic-media"))
	assertE2EStatus(t, replacedMedia, http.StatusOK, "replace media")
	located := e2eRequest(server, http.MethodPut, "/api/admin/v1/pois/"+poiID.String(), strings.NewReader(`{"version":3,"location":{"longitude":114.0579,"latitude":22.5431},"categoryDetails":{"category":"restaurant","cuisineId":"`+e2eCuisineID+`"}}`), e2eJSONHeaders("synthetic-location"))
	assertE2EStatus(t, located, http.StatusOK, "set location")
	published := e2eRequest(server, http.MethodPost, "/api/admin/v1/pois/"+poiID.String()+"/publish", strings.NewReader(`{"version":4}`), e2eJSONHeaders("synthetic-publish"))
	assertE2EStatus(t, published, http.StatusOK, "publish")
	if _, err := contentpostgres.NewPublicPOIStore(info.Pool).Get(ctx, poiID); err != nil {
		var facilityType, mediaType string
		_ = info.Pool.QueryRow(ctx, `
			SELECT COALESCE(jsonb_typeof(snapshot->'facilityIds'), 'missing'),
			       COALESCE(jsonb_typeof(snapshot->'media'), 'missing')
			FROM content.poi_publication_versions
			WHERE poi_id = $1 AND publication_status = 'online'`, poiID).Scan(&facilityType, &mediaType)
		t.Fatalf("read published POI through public store: %v (facilityIds=%s media=%s)", err, facilityType, mediaType)
	}

	publicBefore := e2eRequest(server, http.MethodGet, "/api/v1/pois/"+poiID.String()+"?locale=zh", nil, nil)
	assertE2EStatus(t, publicBefore, http.StatusOK, "public get")
	publicDetail := e2eDecode[generatedpublic.PublicPoiDetail](t, publicBefore)
	if publicDetail.Location == nil || publicDetail.Location.Longitude != 114.0579 || publicDetail.Name != "合成名称 zh" || publicDetail.City.Name != "深圳" {
		t.Fatalf("published detail = %#v", publicDetail)
	}

	mutated := e2eRequest(server, http.MethodPut, "/api/admin/v1/pois/"+poiID.String(), strings.NewReader(`{"version":5,"location":{"longitude":113.91,"latitude":22.41}}`), e2eJSONHeaders("synthetic-draft-mutation"))
	assertE2EStatus(t, mutated, http.StatusOK, "mutate working draft")
	publicUnchanged := e2eDecode[generatedpublic.PublicPoiDetail](t, e2eRequest(server, http.MethodGet, "/api/v1/pois/"+poiID.String()+"?locale=zh", nil, nil))
	if publicUnchanged.Location == nil || publicUnchanged.Location.Longitude != 114.0579 {
		t.Fatalf("working mutation leaked into public snapshot: %#v", publicUnchanged.Location)
	}

	offlined := e2eRequest(server, http.MethodPost, "/api/admin/v1/pois/"+poiID.String()+"/offline", strings.NewReader(`{"version":6}`), e2eJSONHeaders("synthetic-offline"))
	assertE2EStatus(t, offlined, http.StatusOK, "offline")
	if missing := e2eRequest(server, http.MethodGet, "/api/v1/pois/"+poiID.String()+"?locale=zh", nil, nil); missing.Code != http.StatusNotFound {
		t.Fatalf("offlined public get = %d %s", missing.Code, missing.Body.String())
	}
	listingResponse := e2eRequest(server, http.MethodGet, "/api/v1/pois?locale=zh&limit=100", nil, nil)
	assertE2EStatus(t, listingResponse, http.StatusOK, "public list after offline")
	listing := e2eDecode[generatedpublic.PublicPoiSummaryPage](t, listingResponse)
	for _, item := range listing.Items {
		if item.Id == poiID {
			t.Fatalf("offlined POI remained in public listing: %s", poiID)
		}
	}

	assertE2EReferenceFamilies(t, ctx, info.Pool, referenceObserver)
}

func e2eRecordAtRow(t *testing.T, records []generatedadmin.ImportRecordSummary, rowNumber int) generatedadmin.ImportRecordSummary {
	t.Helper()
	for _, record := range records {
		if record.RowNumber == rowNumber {
			return record
		}
	}
	t.Fatalf("import record row %d not found", rowNumber)
	return generatedadmin.ImportRecordSummary{}
}

func migratedAndSeededPOIPool(t *testing.T, ctx context.Context) PoolInfo {
	t.Helper()
	info := StartPostgres(ctx, t)
	db, err := sql.Open("pgx", info.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	applyMigrations(t, ctx, db)
	seed, err := os.ReadFile(filepath.Join(filepath.Dir(migrationDir(t)), "seeds", "dev", "00001_shenzhen_and_media.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := info.Pool.Exec(ctx, string(seed)); err != nil {
		t.Fatal(err)
	}
	return info
}

func newPOIE2EServer(t *testing.T, pool *pgxpool.Pool, poiService *poi.Service, importService *importing.Service, actor poi.Actor) http.Handler {
	t.Helper()
	adminDocument, err := generatedadmin.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	admin, err := transportopenapi.NewAdminRouter(adminDocument, admintransport.NewHandler(poiService, e2eAdminAuthorizer{actor: actor}, importService), transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }), nil)
	if err != nil {
		t.Fatal(err)
	}
	publicDocument, err := generatedpublic.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	mediaResolver, err := publictransport.NewBaseURLMediaResolver("https://media.example.test/public/")
	if err != nil {
		t.Fatal(err)
	}
	public, err := transportopenapi.NewPublicRouter(publicDocument, publictransport.NewHandler(contentpostgres.NewPublicPOIStore(pool), mediaResolver, nil))
	if err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasPrefix(request.URL.Path, "/api/admin/v1/") {
			admin.ServeHTTP(writer, request)
			return
		}
		public.ServeHTTP(writer, request)
	})
}

type e2eAdminAuthorizer struct{ actor poi.Actor }

func (a e2eAdminAuthorizer) Authorize(context.Context, identitydomain.PermissionCode) (poi.Actor, error) {
	return a.actor, nil
}

func e2eImportMultipart(t *testing.T, workbook []byte) (*bytes.Reader, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="synthetic.xlsx"`)
	header.Set("Content-Type", importing.XLSXContentType)
	file, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write(workbook)
	for name, value := range map[string]string{"parserVersion": importing.SchemaVersionV1, "scope": "shenzhen/food/seafood"} {
		field, err := writer.CreateFormField(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = field.Write([]byte(value))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(body.Bytes()), writer.FormDataContentType()
}

func e2eRequest(server http.Handler, method, target string, body interface{ Read([]byte) (int, error) }, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, body)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

func e2eJSONHeaders(key string) map[string]string {
	return map[string]string{"Content-Type": "application/json", "Idempotency-Key": key, "X-CSRF-Token": "test-only-generated-contract-fixture"}
}

func e2eDecode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode status %d body %q: %v", response.Code, response.Body.String(), err)
	}
	return value
}

func assertE2EStatus(t *testing.T, response *httptest.ResponseRecorder, want int, action string) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("%s = %d, want %d: %s", action, response.Code, want, response.Body.String())
	}
}

func e2eHasFieldError(values []generatedadmin.FieldError, field string) bool {
	for _, value := range values {
		if value.Field == field {
			return true
		}
	}
	return false
}

func waitForBatchReady(t *testing.T, server http.Handler, batchID uuid.UUID) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		response := e2eRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batchID.String(), nil, nil)
		if response.Code == http.StatusOK {
			batch := e2eDecode[generatedadmin.ImportBatchSummary](t, response)
			if string(batch.Status) == string(importing.BatchStatusReadyForReview) {
				return
			}
			if string(batch.Status) == string(importing.BatchStatusFailed) {
				code := ""
				if batch.ErrorCode != nil {
					code = *batch.ErrorCode
				}
				t.Fatalf("batch processing failed with %s: %#v", code, batch)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("batch %s was not ready before deadline", batchID)
}

func e2eTranslationsJSON() string {
	locales := e2eLocales()
	values := make([]map[string]string, 0, len(locales))
	for _, locale := range locales {
		values = append(values, map[string]string{
			"locale": locale, "name": "合成名称 " + locale, "address": "合成地址 " + locale,
			"description": "合成描述 " + locale, "seoTitle": "合成标题 " + locale, "seoDescription": "合成搜索描述 " + locale,
		})
	}
	encoded, _ := json.Marshal(values)
	return string(encoded)
}

func e2eMediaJSON() string {
	translations := make([]map[string]string, 0, len(e2eLocales()))
	for _, locale := range e2eLocales() {
		translations = append(translations, map[string]string{"locale": locale, "altText": "合成封面 " + locale})
	}
	body := map[string]any{
		"version": 2,
		"media":   []any{map[string]any{"mediaAssetId": e2eMediaID, "purpose": "cover", "sortOrder": 0, "translations": translations}},
	}
	encoded, _ := json.Marshal(body)
	return string(encoded)
}

func e2eLocales() []string {
	return []string{"en", "fr", "id", "it", "ja", "ko", "ms", "pt", "ru", "th", "vi", "zh", "zh-TW"}
}

func assertE2EReferenceFamilies(t *testing.T, ctx context.Context, pool *pgxpool.Pool, observer *e2eReferenceObserver) {
	t.Helper()
	expected := fixtures.InjectReferenceOrphans(t, ctx, pool, uuid.MustParse(e2eCityID))
	if len(expected) != 29 {
		t.Fatalf("reference fixture families = %d, want 29", len(expected))
	}
	enqueued, err := jobspostgres.NewStore(pool).Enqueue(ctx, jobs.Spec{
		Kind: "reference.reconcile", DedupeKey: "e2e-reference-orphans:" + uuid.NewString(), Payload: []byte(`{}`), MaxAttempts: 3,
	}, time.Now().UTC())
	if err != nil {
		t.Fatalf("enqueue injected reference reconciliation: %v", err)
	}
	if !enqueued {
		t.Fatal("injected reference reconciliation was unexpectedly deduplicated")
	}
	observation := observer.Wait(t, ctx)
	if observation.JobID == uuid.Nil || observation.DedupeKey == "" {
		t.Fatalf("reference observation is not externally dedupable: %#v", observation)
	}
	report := observation.Report
	if report.Total != 35 || len(report.Families) != 29 {
		t.Fatalf("reference report = total:%d families:%d, want 35/29: %#v", report.Total, len(report.Families), report)
	}
	for _, finding := range report.Families {
		want, exists := expected[finding.Family]
		if !exists {
			t.Fatalf("unexpected reference family: %#v", finding)
		}
		if finding.Count != int64(len(want)) || len(finding.SampleIDs) != len(want) {
			t.Fatalf("reference family %s = %#v, want samples %v", finding.Family, finding, want)
		}
		for _, id := range want {
			if !containsE2EUUID(finding.SampleIDs, id) {
				t.Fatalf("reference family %s samples = %v, missing %s", finding.Family, finding.SampleIDs, id)
			}
		}
		delete(expected, finding.Family)
	}
	if len(expected) != 0 {
		t.Fatalf("missing reference families: %#v", expected)
	}
}

func containsE2EUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

type e2eReferenceObserver struct{ reports chan poi.ReferenceObservation }

func newE2EReferenceObserver() *e2eReferenceObserver {
	return &e2eReferenceObserver{reports: make(chan poi.ReferenceObservation, 4)}
}

func (o *e2eReferenceObserver) ObserveReferenceOrphans(ctx context.Context, observation poi.ReferenceObservation) {
	copyReport := poi.OrphanReport{Total: observation.Report.Total, Families: make([]poi.OrphanFinding, len(observation.Report.Families))}
	for index, family := range observation.Report.Families {
		family.SampleIDs = append([]uuid.UUID(nil), family.SampleIDs...)
		copyReport.Families[index] = family
	}
	select {
	case o.reports <- poi.ReferenceObservation{JobID: observation.JobID, DedupeKey: observation.DedupeKey, Report: copyReport}:
	case <-ctx.Done():
	}
}

func (o *e2eReferenceObserver) Wait(t *testing.T, ctx context.Context) poi.ReferenceObservation {
	t.Helper()
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	select {
	case report := <-o.reports:
		return report
	case <-ctx.Done():
		t.Fatalf("wait for reference reconciliation report: %v", ctx.Err())
		return poi.ReferenceObservation{}
	case <-timer.C:
		t.Fatal("wait for reference reconciliation report exceeded 30s")
		return poi.ReferenceObservation{}
	}
}

var _ poi.ReferenceOrphanObserver = (*e2eReferenceObserver)(nil)
