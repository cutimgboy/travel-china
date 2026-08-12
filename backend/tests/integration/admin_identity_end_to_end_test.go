package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/bootstrap"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	contentpostgres "github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	identitypostgres "github.com/cutimgboy/travel-china/backend/internal/identity/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const adminOrigin = "http://127.0.0.1:3000"

func TestAdminIdentityEndToEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	info := migratedAndSeededPOIPool(t, ctx)
	adminConfig := adminE2EConfig(t)
	hasher, err := password.NewHasher(password.WithConcurrency(1))
	if err != nil {
		t.Fatal(err)
	}
	bootstrapApplication, err := identityapp.NewBootstrap(identitypostgres.NewStore(info.Pool), hasher, func() time.Time { return time.Now().UTC() }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	initialPassword, _ := secret.NewPassword("Bootstrap password 2026!")
	if _, err := bootstrapApplication.Run(ctx, identityapp.BootstrapCommand{Email: "system@example.test", DisplayName: "System Operator", Password: initialPassword, Metadata: identityapp.RequestMetadata{RequestID: "bootstrap-system"}}); err != nil {
		t.Fatal(err)
	}

	var applicationLogs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&applicationLogs, nil))
	api, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), adminConfig, logger)
	if err != nil {
		t.Fatalf("BuildAPI: %v", err)
	}
	t.Cleanup(func() { _ = api.Close(context.Background()) })
	server := middleware.RequestID(api.Business.Handler)

	login := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"system@example.test","password":"Bootstrap password 2026!"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login=%d %s", login.Code, login.Body.String())
	}
	var session generated.AdminSessionView
	adminE2EDecode(t, login, &session)
	cookie := adminE2ECookiePair(login.Header().Get("Set-Cookie"))
	if cookie == "" || session.CsrfToken == "" {
		t.Fatal("login did not return Cookie and CSRF")
	}
	permissionPageResponse := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/permissions?limit=1", "", map[string]string{"Cookie": cookie})
	if permissionPageResponse.Code != http.StatusOK {
		t.Fatalf("list permissions=%d %s", permissionPageResponse.Code, permissionPageResponse.Body.String())
	}
	var permissionPage generated.PermissionPage
	adminE2EDecode(t, permissionPageResponse, &permissionPage)
	if permissionPage.NextCursor == nil || *permissionPage.NextCursor == "" {
		t.Fatal("list permissions did not return a management cursor")
	}
	tamperedCursor := *permissionPage.NextCursor
	if tamperedCursor[len(tamperedCursor)-1] == 'A' {
		tamperedCursor = tamperedCursor[:len(tamperedCursor)-1] + "B"
	} else {
		tamperedCursor = tamperedCursor[:len(tamperedCursor)-1] + "A"
	}
	badCursor := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/permissions?cursor="+tamperedCursor, "", map[string]string{"Cookie": cookie})
	if badCursor.Code != http.StatusBadRequest {
		t.Fatalf("tampered management cursor=%d %s", badCursor.Code, badCursor.Body.String())
	}

	current := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": cookie, "X-Admin-ID": uuid.NewString()})
	if current.Code != http.StatusOK {
		t.Fatalf("current=%d %s", current.Code, current.Body.String())
	}
	var currentSession generated.AdminSessionView
	adminE2EDecode(t, current, &currentSession)
	if currentSession.Admin.Id != session.Admin.Id {
		t.Fatal("forged identity header changed the authenticated principal")
	}
	createdPOI := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/pois", `{"cityId":"60000000-0000-5000-8000-000000000001","category":"attraction","categoryDetails":{"category":"attraction"},"translations":[{"locale":"en","name":"IAM E2E POI"}]}`, adminE2EHeaders(cookie, session.CsrfToken, "poi-create"))
	if createdPOI.Code != http.StatusCreated {
		t.Fatalf("create POI=%d %s", createdPOI.Code, createdPOI.Body.String())
	}
	var poiDetail struct {
		ID      uuid.UUID `json:"id"`
		Version int64     `json:"version"`
	}
	adminE2EDecode(t, createdPOI, &poiDetail)
	readPOI := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/pois/"+poiDetail.ID.String(), "", map[string]string{"Cookie": cookie})
	if readPOI.Code != http.StatusOK {
		t.Fatalf("read POI=%d %s", readPOI.Code, readPOI.Body.String())
	}
	updatedPOI := adminE2ERequest(server, http.MethodPut, "/api/admin/v1/pois/"+poiDetail.ID.String(), `{"version":1,"sortOrder":8}`, adminE2EHeaders(cookie, session.CsrfToken, "poi-update"))
	if updatedPOI.Code != http.StatusOK {
		t.Fatalf("update POI=%d %s", updatedPOI.Code, updatedPOI.Body.String())
	}
	publishablePOI := adminE2EPublishablePOI(t, ctx, info.Pool, uuid.UUID(session.Admin.Id))
	publish := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/pois/"+publishablePOI.ID.String()+"/publish", `{"version":1}`, adminE2EHeaders(cookie, session.CsrfToken, "poi-publish"))
	if publish.Code != http.StatusOK {
		t.Fatalf("publish POI=%d %s", publish.Code, publish.Body.String())
	}

	role := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"poi_reader","name":"POI Reader","permissionCodes":["content.poi.read"]}`, adminE2EHeaders(cookie, session.CsrfToken, "role-create"))
	if role.Code != http.StatusCreated {
		t.Fatalf("role=%d %s", role.Code, role.Body.String())
	}
	var roleBody generated.Role
	adminE2EDecode(t, role, &roleBody)

	createAdmin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/admins", `{"email":"reader@example.test","displayName":"Reader","roleIds":["`+roleBody.Id.String()+`"]}`, adminE2EHeaders(cookie, session.CsrfToken, "admin-create"))
	if createAdmin.Code != http.StatusCreated {
		t.Fatalf("create admin=%d %s", createAdmin.Code, createAdmin.Body.String())
	}
	var grant generated.AdminWithOneTimeToken
	adminE2EDecode(t, createAdmin, &grant)
	if grant.Activation.Token == nil || *grant.Activation.Token == "" {
		t.Fatal("activation bearer absent from intended success body")
	}

	activate := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/activate", `{"token":`+adminE2EJSON(*grant.Activation.Token)+`,"password":"Reader password 2026!"}`, nil)
	if activate.Code != http.StatusOK || activate.Header().Get("Set-Cookie") != "" {
		t.Fatalf("activate=%d cookie=%q body=%s", activate.Code, activate.Header().Get("Set-Cookie"), activate.Body.String())
	}
	readerLogin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":"Reader password 2026!"}`, nil)
	if readerLogin.Code != http.StatusOK {
		t.Fatalf("reader login=%d %s", readerLogin.Code, readerLogin.Body.String())
	}
	var readerSession generated.AdminSessionView
	adminE2EDecode(t, readerLogin, &readerSession)
	readerCookie := adminE2ECookiePair(readerLogin.Header().Get("Set-Cookie"))
	if allowed := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/pois/"+poiDetail.ID.String(), "", map[string]string{"Cookie": readerCookie}); allowed.Code != http.StatusOK {
		t.Fatalf("reader POI read=%d %s", allowed.Code, allowed.Body.String())
	}
	if denied := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"forbidden","name":"Forbidden","permissionCodes":[]}`, adminE2EHeaders(readerCookie, readerSession.CsrfToken, "denied-role")); denied.Code != http.StatusForbidden {
		t.Fatalf("reader management=%d %s", denied.Code, denied.Body.String())
	}

	replace := adminE2ERequest(server, http.MethodPut, "/api/admin/v1/roles/"+roleBody.Id.String()+"/permissions", `{"version":1,"permissionCodes":["content.poi.read","content.poi.write"]}`, adminE2EHeaders(cookie, session.CsrfToken, "role-replace"))
	if replace.Code != http.StatusOK {
		t.Fatalf("replace permissions=%d %s", replace.Code, replace.Body.String())
	}
	if stale := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": readerCookie}); stale.Code != http.StatusUnauthorized || !strings.Contains(stale.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("stale session=%d cookie=%q", stale.Code, stale.Header().Get("Set-Cookie"))
	}

	readerLogin = adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":"Reader password 2026!"}`, nil)
	if readerLogin.Code != http.StatusOK {
		t.Fatalf("reader re-login=%d %s", readerLogin.Code, readerLogin.Body.String())
	}
	readerCookie = adminE2ECookiePair(readerLogin.Header().Get("Set-Cookie"))
	adminE2EDecode(t, readerLogin, &readerSession)

	adminView := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/admins/"+grant.Admin.Id.String(), "", map[string]string{"Cookie": cookie})
	if adminView.Code != http.StatusOK {
		t.Fatalf("get invited admin=%d %s", adminView.Code, adminView.Body.String())
	}
	var profile generated.AdminProfile
	adminE2EDecode(t, adminView, &profile)
	resetIssue := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/admins/"+grant.Admin.Id.String()+"/password-reset", `{"version":`+adminE2EJSON(profile.Version)+`}`, adminE2EHeaders(cookie, session.CsrfToken, "password-reset-issue"))
	if resetIssue.Code != http.StatusOK {
		t.Fatalf("issue reset=%d %s", resetIssue.Code, resetIssue.Body.String())
	}
	var resetGrant generated.OneTimeTokenResponse
	adminE2EDecode(t, resetIssue, &resetGrant)
	if resetGrant.Token == nil || *resetGrant.Token == "" {
		t.Fatal("reset bearer absent from intended success body")
	}
	resetPassword := "Reader replacement 2026!"
	reset := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/reset-password", `{"token":`+adminE2EJSON(*resetGrant.Token)+`,"password":`+adminE2EJSON(resetPassword)+`}`, nil)
	if reset.Code != http.StatusOK || reset.Header().Get("Set-Cookie") != "" {
		t.Fatalf("reset=%d cookie=%q body=%s", reset.Code, reset.Header().Get("Set-Cookie"), reset.Body.String())
	}
	if stale := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": readerCookie}); stale.Code != http.StatusUnauthorized {
		t.Fatalf("pre-reset session=%d", stale.Code)
	}
	readerLogin = adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":`+adminE2EJSON(resetPassword)+`}`, nil)
	if readerLogin.Code != http.StatusOK {
		t.Fatalf("reader login after reset=%d %s", readerLogin.Code, readerLogin.Body.String())
	}
	readerCookie = adminE2ECookiePair(readerLogin.Header().Get("Set-Cookie"))
	adminE2EDecode(t, readerLogin, &readerSession)
	logout := adminE2ERequest(server, http.MethodDelete, "/api/admin/v1/auth/sessions", "", adminE2EHeaders(readerCookie, readerSession.CsrfToken, ""))
	if logout.Code != http.StatusOK {
		t.Fatalf("logout=%d %s", logout.Code, logout.Body.String())
	}
	if stale := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": readerCookie}); stale.Code != http.StatusUnauthorized {
		t.Fatalf("logged-out session=%d", stale.Code)
	}

	metrics := adminE2ERequest(api.Internal.Handler, http.MethodGet, "/metrics", "", nil)
	if metrics.Code != http.StatusOK {
		t.Fatalf("metrics=%d %s", metrics.Code, metrics.Body.String())
	}
	databaseObservables := adminE2EDatabaseObservables(t, ctx, info.Pool)
	observableCorpus := applicationLogs.String() + metrics.Body.String() + databaseObservables
	for label, sensitive := range map[string]string{
		"bootstrap password":   "Bootstrap password 2026!",
		"activation token":     *grant.Activation.Token,
		"reader password":      "Reader password 2026!",
		"reset token":          *resetGrant.Token,
		"replacement password": resetPassword,
		"session bearer":       strings.TrimPrefix(readerCookie, "admin_session="),
	} {
		if sensitive != "" && strings.Contains(observableCorpus, sensitive) {
			t.Fatalf("%s leaked into persistent/log/metric observables", label)
		}
	}
}

func adminE2EPublishablePOI(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actorID uuid.UUID) poi.POI {
	t.Helper()
	service := contentpostgres.NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "prepare-publishable-poi"}
	})
	translations := make([]poi.TranslationInput, 0, len(poi.RequiredLocales)*5)
	mediaTranslations := make([]poi.MediaTranslationInput, 0, len(poi.RequiredLocales))
	for _, locale := range poi.RequiredLocales {
		for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
			translations = append(translations, poi.TranslationInput{Locale: string(locale), FieldCode: field, Content: "IAM E2E " + string(locale) + " " + field, SourceKind: "manual", TranslationStatus: "approved"})
		}
		mediaTranslations = append(mediaTranslations, poi.MediaTranslationInput{Locale: string(locale), AltText: "IAM E2E " + string(locale) + " cover"})
	}
	typeID := uuid.MustParse("1f000000-0000-5000-8000-000000000001")
	created, err := service.CreateDraft(ctx, poi.Actor{ID: actorID, Name: "System Operator"}, poi.CreateDraft{
		CityID: uuid.MustParse("60000000-0000-5000-8000-000000000001"), Category: poi.CategoryAttraction,
		Location: &poi.GeoPoint{Longitude: 114.0579, Latitude: 22.5431}, SubTypeID: &typeID,
		Translations: translations,
		Media:        []poi.MediaInput{{MediaAssetID: uuid.MustParse("70000000-0000-5000-8000-000000000001"), Purpose: "cover", Translations: mediaTranslations}},
		FacilityIDs:  []uuid.UUID{uuid.MustParse("5f000000-0000-5000-8000-000000000001")},
	})
	if err != nil {
		t.Fatalf("prepare publishable POI: %v", err)
	}
	return created
}

func adminE2EDatabaseObservables(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()
	var observables strings.Builder
	for _, table := range []string{
		"identity.admin_accounts",
		"identity.admin_password_credentials",
		"identity.admin_sessions",
		"identity.admin_one_time_tokens",
		"identity.management_idempotency",
		"identity.security_events",
		"platform.audit_log",
	} {
		var value string
		query := `SELECT coalesce(string_agg(to_jsonb(rows)::text, E'\n'), '') FROM (SELECT * FROM ` + table + `) rows`
		if err := pool.QueryRow(ctx, query).Scan(&value); err != nil {
			t.Fatalf("read persistent observables from %s: %v", table, err)
		}
		observables.WriteString(value)
		observables.WriteByte('\n')
	}
	return observables.String()
}

func TestAdminIdentitySecurity(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	info := migratedAndSeededPOIPool(t, ctx)
	cfg := adminE2EConfig(t)
	hasher, _ := password.NewHasher(password.WithConcurrency(1))
	bootstrapApp, _ := identityapp.NewBootstrap(identitypostgres.NewStore(info.Pool), hasher, time.Now, uuid.New)
	pw, _ := secret.NewPassword("Security password 2026!")
	if _, err := bootstrapApp.Run(ctx, identityapp.BootstrapCommand{Email: "security@example.test", DisplayName: "Security", Password: pw, Metadata: identityapp.RequestMetadata{RequestID: "bootstrap-security"}}); err != nil {
		t.Fatal(err)
	}
	api, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close(context.Background()) })
	server := middleware.RequestID(api.Business.Handler)
	login := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security@example.test","password":"Security password 2026!"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatal(login.Body.String())
	}
	var session generated.AdminSessionView
	adminE2EDecode(t, login, &session)
	cookie := adminE2ECookiePair(login.Header().Get("Set-Cookie"))
	for name, headers := range map[string]map[string]string{
		"wrong origin":  {"Cookie": cookie, "Origin": "http://evil.test", "X-CSRF-Token": session.CsrfToken, "Content-Type": "application/json", "Idempotency-Key": "security-wrong-origin"},
		"missing csrf":  {"Cookie": cookie, "Content-Type": "application/json", "Idempotency-Key": "security-no-csrf"},
		"quoted cookie": {"Cookie": strings.Replace(cookie, "=", "=\"", 1) + "\""},
	} {
		t.Run(name, func(t *testing.T) {
			response := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"no_effect","name":"No Effect","permissionCodes":[]}`, headers)
			if response.Code != http.StatusForbidden && response.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
		})
	}
	var count int
	if err := info.Pool.QueryRow(ctx, `SELECT count(*) FROM identity.roles WHERE code='no_effect'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected request side effect count=%d err=%v", count, err)
	}
}

func adminE2EConfig(t *testing.T) bootstrap.AdminConfig {
	t.Helper()
	values := map[string]string{"ADMIN_PUBLIC_ORIGIN": adminOrigin, "ADMIN_CSRF_HMAC_KEY": adminE2EKey(1), "ADMIN_ONE_TIME_TOKEN_HMAC_KEY": adminE2EKey(2), "ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "1", "ADMIN_SECURITY_FINGERPRINT_KEY": adminE2EKey(3), "ADMIN_PASSWORD_HASH_CONCURRENCY": "1"}
	cfg, err := bootstrap.LoadAdminConfig("test", func(k string) (string, bool) { v, ok := values[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
func adminE2EKey(value byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{value}, 32))
}
func adminE2EBaseConfig(dsn string) bootstrap.Config {
	return bootstrap.Config{APIAddr: ":0", InternalAddr: ":1", WorkerInternalAddr: ":2", DatabaseURL: dsn, MigrationDir: "unused", S3Endpoint: "http://127.0.0.1:1", S3Region: "test", S3Bucket: "test", PublicMediaBaseURL: "http://127.0.0.1/media/", ShutdownTimeout: time.Second, RequestTimeout: time.Minute, JobTimeout: time.Minute, Environment: "test"}
}
func adminE2EHeaders(cookie, csrf, idempotency string) map[string]string {
	headers := map[string]string{"Cookie": cookie, "X-CSRF-Token": csrf, "Content-Type": "application/json"}
	if idempotency != "" {
		headers["Idempotency-Key"] = idempotency
	}
	return headers
}
func adminE2ERequest(handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	request.Host = "127.0.0.1:3000"
	request.Header.Set("Origin", adminOrigin)
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		request.Header.Set(k, v)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
func adminE2EDecode(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}
func adminE2EJSON(value any) string { raw, _ := json.Marshal(value); return string(raw) }
func adminE2ECookiePair(value string) string {
	if index := strings.IndexByte(value, ';'); index >= 0 {
		return value[:index]
	}
	return value
}
