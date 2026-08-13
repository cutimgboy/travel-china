package adminapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/textproto"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/google/uuid"
)

func TestAdminImportHTTPImplementsUploadReadListAndResolve(t *testing.T) {
	actor := poi.Actor{ID: uuid.New(), Name: "import operator"}
	batchID, recordID, candidateID := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 11, 5, 0, 0, 0, time.UTC)
	imports := &recordingImportApplication{
		batch: importing.Batch{ID: batchID, Status: importing.BatchStatusUploaded, Version: 1, TotalRecords: 1, ValidRecords: 1, CreatedAt: now, UpdatedAt: now},
		page: importing.RecordPage{Limit: 1, Items: []importing.Record{{
			ID: recordID, BatchID: batchID, RowNumber: 7, Status: importing.RecordStatusSuggestedMatch, Version: 3,
			QualityCodes: []string{"missing_coordinates"},
			Matches:      []importing.Match{{POIID: candidateID, Score: .85, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}},
		}}},
	}
	imports.resolved = imports.page.Items[0]
	imports.resolved.Status = importing.RecordStatusIgnored
	imports.resolved.FinalDecision = importing.DecisionIgnore
	authorizer := &recordingImportAuthorizer{actor: actor}
	server := newImportHTTPServer(t, imports, authorizer)

	body, contentType := importMultipart(t, []importPart{
		{name: "file", filename: "sample.xlsx", contentType: importing.XLSXContentType, value: []byte("synthetic workbook")},
		{name: "scope", value: []byte("Shenzhen/food/seafood")},
		{name: "parserVersion", value: []byte("parser-v2")},
	})
	response := serveImportRequest(server, http.MethodPost, "/api/admin/v1/poi-imports", body, map[string]string{"Content-Type": contentType, "Idempotency-Key": "upload-key"})
	if response.Code != http.StatusAccepted {
		t.Fatalf("upload status = %d, want 202: %s", response.Code, response.Body.String())
	}
	if imports.createCalls != 1 || imports.createCommand.ParserVersion != "parser-v2" || imports.createCommand.Scope != "Shenzhen/food/seafood" || imports.createCommand.Size != int64(len("synthetic workbook")) || string(imports.uploaded) != "synthetic workbook" {
		t.Fatalf("upload command/calls = %#v/%d body=%q", imports.createCommand, imports.createCalls, imports.uploaded)
	}
	if imports.createCommand.MaxFileBytes != 32<<20 || imports.createCommand.ParserOptions.SchemaVersion != "parser-v2" || imports.createCommand.ParserOptions.MaxRows != 10_000 || imports.createCommand.ParserOptions.MaxUnzippedBytes != 64<<20 || imports.createCommand.ParserOptions.Timezone == nil || imports.createCommand.ParserOptions.Timezone.String() != "Asia/Shanghai" {
		t.Fatalf("upload limits = %#v", imports.createCommand)
	}

	response = serveImportRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batchID.String(), nil, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("get status = %d: %s", response.Code, response.Body.String())
	}
	response = serveImportRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batchID.String()+"/records?limit=1&status=suggested_match", nil, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("list status = %d: %s", response.Code, response.Body.String())
	}
	var page generated.ImportRecordPage
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || len(page.Items[0].QualityCodes) != 1 || page.Items[0].Candidates == nil || len(*page.Items[0].Candidates) != 1 || (*page.Items[0].Candidates)[0].PoiId != candidateID {
		t.Fatalf("record page = %#v", page)
	}
	imports.page.Next = &recordID
	cursorValue := encodeImportRecordCursor(&recordID)
	response = serveImportRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batchID.String()+"/records?limit=1&cursor="+cursorValue, nil, nil)
	if response.Code != http.StatusOK || imports.listQuery.After == nil || *imports.listQuery.After != recordID {
		t.Fatalf("cursor list = status %d query %#v: %s", response.Code, imports.listQuery, response.Body.String())
	}

	resolveBody := strings.NewReader(`{"version":3,"decision":"ignore"}`)
	response = serveImportRequest(server, http.MethodPost, "/api/admin/v1/poi-import-records/"+recordID.String()+"/resolve", resolveBody, map[string]string{"Content-Type": "application/json", "Idempotency-Key": "resolve-key"})
	if response.Code != http.StatusOK {
		t.Fatalf("resolve status = %d: %s", response.Code, response.Body.String())
	}
	if imports.resolveCommand.RecordID != recordID || imports.resolveCommand.ExpectedVersion != 3 || imports.resolveCommand.Decision != importing.DecisionIgnore || imports.resolveCommand.IdempotencyKey != "resolve-key" {
		t.Fatalf("resolve command = %#v", imports.resolveCommand)
	}
	if got := authorizer.actions; fmt.Sprint(got) != fmt.Sprint([]AdminAction{domain.PermissionPOIImport, domain.PermissionPOIImport, domain.PermissionPOIImport, domain.PermissionPOIImport, domain.PermissionPOIImport}) {
		t.Fatalf("authorization actions = %v", got)
	}
}

func TestImportRecordSummarySerializesEmptyQualityCodesAsAnArray(t *testing.T) {
	summary := importRecordSummary(importing.Record{})

	if summary.QualityCodes == nil {
		t.Fatal("empty quality codes must serialize as [] instead of null")
	}
}

func TestAdminImportHTTPRejectsMalformedMultipartCursorAndDecisionWithoutApplicationCalls(t *testing.T) {
	imports := &recordingImportApplication{}
	server := newImportHTTPServer(t, imports, &recordingImportAuthorizer{actor: poi.Actor{ID: uuid.New(), Name: "operator"}})

	duplicateBody, duplicateType := importMultipart(t, []importPart{
		{name: "parserVersion", value: []byte("v1")},
		{name: "scope", value: []byte("scope")},
		{name: "file", filename: "a.xlsx", contentType: importing.XLSXContentType, value: []byte("a")},
		{name: "file", filename: "b.xlsx", contentType: importing.XLSXContentType, value: []byte("b")},
	})
	response := serveImportRequest(server, http.MethodPost, "/api/admin/v1/poi-imports", duplicateBody, map[string]string{"Content-Type": duplicateType, "Idempotency-Key": "upload-key"})
	if response.Code != http.StatusBadRequest && response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate multipart status = %d: %s", response.Code, response.Body.String())
	}

	batchID := uuid.New()
	response = serveImportRequest(server, http.MethodGet, "/api/admin/v1/poi-imports/"+batchID.String()+"/records?cursor=not-opaque", nil, nil)
	if response.Code != http.StatusNotFound {
		t.Fatalf("malformed cursor status = %d, want 404: %s", response.Code, response.Body.String())
	}
	var cursorProblem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &cursorProblem); err != nil || cursorProblem.Code != string(importing.CodeNotFound) {
		t.Fatalf("malformed cursor problem = %#v/%v", cursorProblem, err)
	}

	recordID := uuid.New()
	response = serveImportRequest(server, http.MethodPost, "/api/admin/v1/poi-import-records/"+recordID.String()+"/resolve", strings.NewReader(`{"version":1,"decision":"ignore","targetPoiId":"`+uuid.NewString()+`"}`), map[string]string{"Content-Type": "application/json", "Idempotency-Key": "resolve-key"})
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid decision combination status = %d, want 422: %s", response.Code, response.Body.String())
	}
	if imports.createCalls != 0 || imports.listCalls != 0 || imports.resolveCalls != 0 {
		t.Fatalf("invalid requests reached application: %#v", imports)
	}
}

func TestReadImportMultipartRejectsFileAboveBoundAndUnexpectedParts(t *testing.T) {
	for _, test := range []struct {
		name  string
		parts []importPart
	}{
		{name: "file above bound", parts: []importPart{{name: "file", filename: "a.xlsx", contentType: importing.XLSXContentType, value: []byte("123456789")}, {name: "parserVersion", value: []byte("v1")}, {name: "scope", value: []byte("scope")}}},
		{name: "unexpected part", parts: []importPart{{name: "file", filename: "a.xlsx", contentType: importing.XLSXContentType, value: []byte("a")}, {name: "parserVersion", value: []byte("v1")}, {name: "scope", value: []byte("scope")}, {name: "privateComment", value: []byte("must-not-be-read")}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			body, contentType := importMultipart(t, test.parts)
			request := httptest.NewRequest(http.MethodPost, "/", body)
			request.Header.Set("Content-Type", contentType)
			reader, err := request.MultipartReader()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := readImportMultipart(reader, 8)
			if err == nil {
				parsed.cleanup()
				t.Fatal("readImportMultipart succeeded")
			}
			if strings.Contains(err.Error(), "must-not-be-read") {
				t.Fatalf("multipart error leaked private content: %q", err)
			}
		})
	}
}

func TestResolveImportMapsKnownPOIErrorsToDeclaredResponses(t *testing.T) {
	for _, test := range []struct {
		name string
		code string
		want int
	}{
		{name: "missing", code: poi.CodeReferenceNotFound, want: http.StatusNotFound},
		{name: "deleted", code: poi.CodeReferenceDeleted, want: http.StatusNotFound},
		{name: "idempotency", code: poi.CodeIdempotencyConflict, want: http.StatusConflict},
		{name: "validation", code: poi.CodeFieldInvalid, want: http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			imports := &recordingImportApplication{resolveErr: &poi.DomainError{Code: test.code, Field: "targetPoiId", Detail: "private detail must not leak"}}
			server := newImportHTTPServer(t, imports, &recordingImportAuthorizer{actor: poi.Actor{ID: uuid.New(), Name: "operator"}})
			response := serveImportRequest(server, http.MethodPost, "/api/admin/v1/poi-import-records/"+uuid.NewString()+"/resolve", strings.NewReader(`{"version":1,"decision":"link_existing","targetPoiId":"`+uuid.NewString()+`"}`), map[string]string{"Content-Type": "application/json", "Idempotency-Key": "resolve-key"})
			if response.Code != test.want || strings.Contains(response.Body.String(), "private detail") {
				t.Fatalf("response = %d/%s, want %d without detail", response.Code, response.Body.String(), test.want)
			}
		})
	}
}

func TestAdminImportResolvePropagatesRequestMetadataSeparatelyFromIdempotency(t *testing.T) {
	imports := &recordingImportApplication{}
	server := middleware.RequestID(middleware.TrustedClientIP(nil, newImportHTTPServer(t, imports, &recordingImportAuthorizer{actor: poi.Actor{ID: uuid.New(), Name: "operator"}})))
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/poi-import-records/"+uuid.NewString()+"/resolve", strings.NewReader(`{"version":1,"decision":"ignore"}`))
	request.RemoteAddr = "203.0.113.50:4321"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Request-ID", "request-import-resolution")
	request.Header.Set("Idempotency-Key", "idempotency-import-resolution")
	request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("resolve status = %d: %s", response.Code, response.Body.String())
	}
	if imports.requestID != "request-import-resolution" || imports.clientIP != netip.MustParseAddr("203.0.113.50") || imports.resolveCommand.IdempotencyKey != "idempotency-import-resolution" {
		t.Fatalf("request metadata/idempotency = %q/%v/%q", imports.requestID, imports.clientIP, imports.resolveCommand.IdempotencyKey)
	}
}

func newImportHTTPServer(t *testing.T, imports ImportApplication, authorizer AdminAuthorizer) http.Handler {
	t.Helper()
	document, err := generated.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(failingApplication{}, authorizer, imports)
	server, err := transportopenapi.NewAdminRouter(document, handler, transportopenapi.AdminAuthorizerFunc(func(context.Context, *http.Request) error { return nil }), nil)
	if err != nil {
		t.Fatal(err)
	}
	return server
}

func serveImportRequest(server http.Handler, method, target string, body io.Reader, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, body)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete {
		request.Header.Set("X-CSRF-Token", strings.Repeat("c", 32))
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

type importPart struct {
	name, filename, contentType string
	value                       []byte
}

func importMultipart(t *testing.T, parts []importPart) (*bytes.Reader, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, part := range parts {
		if part.filename == "" {
			field, err := writer.CreateFormField(part.name)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = field.Write(part.value)
			continue
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, part.name, part.filename))
		header.Set("Content-Type", part.contentType)
		field, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = field.Write(part.value)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(body.Bytes()), writer.FormDataContentType()
}

type recordingImportApplication struct {
	batch          importing.Batch
	page           importing.RecordPage
	resolved       importing.Record
	createCommand  importing.CreateBatch
	resolveCommand importing.ResolveRecord
	listQuery      importing.RecordQuery
	uploaded       []byte
	createCalls    int
	listCalls      int
	resolveCalls   int
	resolveErr     error
	requestID      string
	clientIP       netip.Addr
}

func (a *recordingImportApplication) CreateBatch(_ context.Context, _ poi.Actor, command importing.CreateBatch) (importing.Batch, error) {
	a.createCalls++
	a.createCommand = command
	value, err := io.ReadAll(command.Body)
	if err != nil {
		return importing.Batch{}, err
	}
	a.uploaded = value
	return a.batch, nil
}
func (a *recordingImportApplication) GetBatch(context.Context, uuid.UUID) (importing.Batch, error) {
	return a.batch, nil
}
func (a *recordingImportApplication) ListRecords(_ context.Context, query importing.RecordQuery) (importing.RecordPage, error) {
	a.listCalls++
	a.listQuery = query
	a.page.Limit = query.Limit
	return a.page, nil
}
func (a *recordingImportApplication) ResolveRecord(ctx context.Context, _ poi.Actor, command importing.ResolveRecord) (importing.Record, error) {
	a.resolveCalls++
	a.resolveCommand = command
	a.requestID, _ = middleware.RequestIDFromContext(ctx)
	a.clientIP, _ = middleware.ClientIPFromContext(ctx)
	return a.resolved, a.resolveErr
}

type recordingImportAuthorizer struct {
	actor   poi.Actor
	actions []AdminAction
}

func (a *recordingImportAuthorizer) Authorize(_ context.Context, action AdminAction) (poi.Actor, error) {
	a.actions = append(a.actions, action)
	return a.actor, nil
}
