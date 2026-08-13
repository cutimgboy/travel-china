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
	"sync"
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

const adminOrigin = "https://127.0.0.1:3000"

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
	previousBearer := adminE2ESeedActivation(t, ctx, info.Pool, "previous@example.test", 1, 4, 'p')
	expiredPreviousBearer := adminE2ESeedActivation(t, ctx, info.Pool, "expired-previous@example.test", 1, 4, 'q')
	currentAfterCutoffBearer := adminE2ESeedActivation(t, ctx, info.Pool, "current-after-cutoff@example.test", 2, 2, 'r')

	var applicationLogs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&applicationLogs, nil))
	api, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), adminConfig, logger)
	if err != nil {
		t.Fatalf("BuildAPI: %v", err)
	}
	t.Cleanup(func() { _ = api.Close(context.Background()) })
	server := middleware.RequestID(api.Business.Handler)
	previousActivation := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/activate", `{"token":`+adminE2EJSON(previousBearer)+`,"password":"Previous key password 2026!"}`, nil)
	if previousActivation.Code != http.StatusOK {
		t.Fatalf("previous-key production activation=%d %s", previousActivation.Code, previousActivation.Body.String())
	}
	expiredAPI, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), adminE2EConfigWithPreviousDeadline(t, time.Now().UTC().Add(-time.Minute)), logger)
	if err != nil {
		t.Fatalf("BuildAPI with expired previous deadline: %v", err)
	}
	expiredServer := middleware.RequestID(expiredAPI.Business.Handler)
	expiredActivation := adminE2ERequest(expiredServer, http.MethodPost, "/api/admin/v1/auth/activate", `{"token":`+adminE2EJSON(expiredPreviousBearer)+`,"password":"Expired previous password 2026!"}`, nil)
	if expiredActivation.Code != http.StatusUnauthorized || adminE2EProblemCode(t, expiredActivation) != "ONE_TIME_TOKEN_INVALID" {
		t.Fatalf("expired previous-key activation=%d %s", expiredActivation.Code, expiredActivation.Body.String())
	}
	currentAfterCutoff := adminE2ERequest(expiredServer, http.MethodPost, "/api/admin/v1/auth/activate", `{"token":`+adminE2EJSON(currentAfterCutoffBearer)+`,"password":"Current after cutoff 2026!"}`, nil)
	_ = expiredAPI.Close(context.Background())
	if currentAfterCutoff.Code != http.StatusOK {
		t.Fatalf("current-key activation after previous cutoff=%d %s", currentAfterCutoff.Code, currentAfterCutoff.Body.String())
	}

	login := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"system@example.test","password":"Bootstrap password 2026!"}`, adminE2EAuditHeaders(nil, "audit-system-login"))
	if login.Code != http.StatusOK {
		t.Fatalf("login=%d %s", login.Code, login.Body.String())
	}
	var session generated.AdminSessionView
	adminE2EDecode(t, login, &session)
	cookie := adminE2ECookiePair(login.Header().Get("Set-Cookie"))
	if cookie == "" || session.CsrfToken == "" || !strings.HasPrefix(login.Header().Get("Set-Cookie"), "__Host-travel_china_admin_session=") || !strings.Contains(login.Header().Get("Set-Cookie"), "; Secure;") {
		t.Fatal("login did not return Cookie and CSRF")
	}
	assertAdminE2EAuthenticationAudit(t, ctx, info.Pool, "identity.login.succeeded", "audit-system-login", uuid.UUID(session.Admin.Id), uuid.UUID(session.SessionId), "admin_account", uuid.UUID(session.Admin.Id))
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
	const base64URLAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	lastCursorCharacter := strings.IndexByte(base64URLAlphabet, tamperedCursor[len(tamperedCursor)-1])
	if lastCursorCharacter < 0 || lastCursorCharacter%4 != 0 {
		t.Fatalf("management cursor had unexpected canonical signature ending %q", tamperedCursor[len(tamperedCursor)-1])
	}
	tamperedCursor = tamperedCursor[:len(tamperedCursor)-1] + string(base64URLAlphabet[lastCursorCharacter+1])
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

	role := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"poi_reader","name":"POI Reader","description":"Reads POIs","permissionCodes":["content.poi.read"]}`, adminE2EHeaders(cookie, session.CsrfToken, "role-create"))
	if role.Code != http.StatusCreated {
		t.Fatalf("role=%d %s", role.Code, role.Body.String())
	}
	var roleBody generated.Role
	adminE2EDecode(t, role, &roleBody)
	if roleBody.Description != "Reads POIs" || roleBody.Kind != generated.Custom || roleBody.Status != generated.RoleStatusActive || roleBody.Protected || len(roleBody.Permissions) != 1 || roleBody.Permissions[0] != "content.poi.read" {
		t.Fatalf("incomplete role DTO: %#v", roleBody)
	}

	createAdmin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/admins", `{"email":"reader@example.test","displayName":"Reader","roleIds":["`+roleBody.Id.String()+`"]}`, adminE2EHeaders(cookie, session.CsrfToken, "admin-create"))
	if createAdmin.Code != http.StatusCreated {
		t.Fatalf("create admin=%d %s", createAdmin.Code, createAdmin.Body.String())
	}
	var grant generated.AdminWithOneTimeToken
	adminE2EDecode(t, createAdmin, &grant)
	if grant.Activation.Token == nil || *grant.Activation.Token == "" {
		t.Fatal("activation bearer absent from intended success body")
	}
	if grant.Admin.Locale != "zh-CN" || grant.Admin.Note != "" || grant.Admin.Status != generated.AdminProfileStatusInvited || len(grant.Admin.Roles) != 1 || len(grant.Admin.EffectivePermissions) != 1 || grant.Admin.EffectivePermissions[0] != "content.poi.read" {
		t.Fatalf("incomplete created Admin DTO: %#v", grant.Admin)
	}
	updateAdmin := adminE2ERequest(server, http.MethodPut, "/api/admin/v1/admins/"+grant.Admin.Id.String(), `{"displayName":"Reader Updated","locale":"en-US","note":"E2E note","version":1}`, adminE2EHeaders(cookie, session.CsrfToken, "admin-update-complete-fields"))
	if updateAdmin.Code != http.StatusOK {
		t.Fatalf("update admin=%d %s", updateAdmin.Code, updateAdmin.Body.String())
	}
	var updatedAdmin generated.AdminProfile
	adminE2EDecode(t, updateAdmin, &updatedAdmin)
	if updatedAdmin.DisplayName != "Reader Updated" || updatedAdmin.Locale != "en-US" || updatedAdmin.Note != "E2E note" || updatedAdmin.Version != 2 {
		t.Fatalf("updated Admin DTO: %#v", updatedAdmin)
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
	if denied := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"forbidden","name":"Forbidden","description":"Denied","permissionCodes":[]}`, adminE2EHeaders(readerCookie, readerSession.CsrfToken, "denied-role")); denied.Code != http.StatusForbidden {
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
	if profile.DisplayName != "Reader Updated" || profile.Locale != "en-US" || profile.Note != "E2E note" || profile.LastLoginAt == nil || len(profile.EffectivePermissions) != 2 || profile.EffectivePermissions[0] != "content.poi.read" || profile.EffectivePermissions[1] != "content.poi.write" {
		t.Fatalf("complete Admin DTO after login and grant: %#v", profile)
	}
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
	readerLogin = adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":`+adminE2EJSON(resetPassword)+`}`, adminE2EAuditHeaders(nil, "audit-reader-target-login"))
	if readerLogin.Code != http.StatusOK {
		t.Fatalf("reader login after reset=%d %s", readerLogin.Code, readerLogin.Body.String())
	}
	readerCookie = adminE2ECookiePair(readerLogin.Header().Get("Set-Cookie"))
	adminE2EDecode(t, readerLogin, &readerSession)
	targetSessionID := uuid.UUID(readerSession.SessionId)
	actorLogin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":`+adminE2EJSON(resetPassword)+`}`, adminE2EAuditHeaders(nil, "audit-reader-actor-login"))
	if actorLogin.Code != http.StatusOK {
		t.Fatalf("reader actor login=%d %s", actorLogin.Code, actorLogin.Body.String())
	}
	adminE2EDecode(t, actorLogin, &readerSession)
	readerCookie = adminE2ECookiePair(actorLogin.Header().Get("Set-Cookie"))
	actorSessionID := uuid.UUID(readerSession.SessionId)
	revokeHeaders := adminE2EAuditHeaders(adminE2EHeaders(readerCookie, readerSession.CsrfToken, ""), "audit-reader-revoke")
	revoke := adminE2ERequest(server, http.MethodDelete, "/api/admin/v1/auth/sessions/"+targetSessionID.String(), "", revokeHeaders)
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke target Session=%d %s", revoke.Code, revoke.Body.String())
	}
	assertAdminE2EAuthenticationAudit(t, ctx, info.Pool, "identity.session.revoked", "audit-reader-revoke", uuid.UUID(readerSession.Admin.Id), actorSessionID, "admin_session", targetSessionID)
	newPassword := "Reader changed password 2026!"
	changeHeaders := adminE2EAuditHeaders(adminE2EHeaders(readerCookie, readerSession.CsrfToken, ""), "audit-reader-change-password")
	change := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/change-password", `{"currentPassword":`+adminE2EJSON(resetPassword)+`,"newPassword":`+adminE2EJSON(newPassword)+`}`, changeHeaders)
	if change.Code != http.StatusOK {
		t.Fatalf("change password=%d %s", change.Code, change.Body.String())
	}
	assertAdminE2EAuthenticationAudit(t, ctx, info.Pool, "identity.password.changed", "audit-reader-change-password", uuid.UUID(readerSession.Admin.Id), actorSessionID, "admin_account", uuid.UUID(readerSession.Admin.Id))
	if stale := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": readerCookie}); stale.Code != http.StatusUnauthorized {
		t.Fatalf("password-changed Session=%d", stale.Code)
	}
	logoutLogin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"reader@example.test","password":`+adminE2EJSON(newPassword)+`}`, adminE2EAuditHeaders(nil, "audit-reader-logout-login"))
	if logoutLogin.Code != http.StatusOK {
		t.Fatalf("reader login before logout=%d %s", logoutLogin.Code, logoutLogin.Body.String())
	}
	adminE2EDecode(t, logoutLogin, &readerSession)
	readerCookie = adminE2ECookiePair(logoutLogin.Header().Get("Set-Cookie"))
	logoutSessionID := uuid.UUID(readerSession.SessionId)
	logoutHeaders := adminE2EAuditHeaders(adminE2EHeaders(readerCookie, readerSession.CsrfToken, ""), "audit-reader-logout")
	logout := adminE2ERequest(server, http.MethodDelete, "/api/admin/v1/auth/sessions", "", logoutHeaders)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout=%d %s", logout.Code, logout.Body.String())
	}
	assertAdminE2EAuthenticationAudit(t, ctx, info.Pool, "identity.sessions.revoked_all", "audit-reader-logout", uuid.UUID(readerSession.Admin.Id), logoutSessionID, "admin_account", uuid.UUID(readerSession.Admin.Id))
	if stale := adminE2ERequest(server, http.MethodGet, "/api/admin/v1/auth/session", "", map[string]string{"Cookie": readerCookie}); stale.Code != http.StatusUnauthorized {
		t.Fatalf("logged-out Session=%d", stale.Code)
	}

	metrics := adminE2ERequest(api.Internal.Handler, http.MethodGet, "/metrics", "", nil)
	if metrics.Code != http.StatusOK {
		t.Fatalf("metrics=%d %s", metrics.Code, metrics.Body.String())
	}
	databaseObservables := adminE2EDatabaseObservables(t, ctx, info.Pool)
	observableCorpus := applicationLogs.String() + metrics.Body.String() + databaseObservables
	for label, sensitive := range map[string]string{
		"bootstrap password":     "Bootstrap password 2026!",
		"activation token":       *grant.Activation.Token,
		"previous token":         previousBearer,
		"expired previous token": expiredPreviousBearer,
		"current cutoff token":   currentAfterCutoffBearer,
		"reader password":        "Reader password 2026!",
		"reset token":            *resetGrant.Token,
		"replacement password":   resetPassword,
		"changed password":       newPassword,
		"session bearer":         strings.TrimPrefix(readerCookie, "admin_session="),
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
	roleBody := `{"code":"no_effect","name":"No Effect","description":"No Effect","permissionCodes":[]}`
	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		headers     map[string]string
		mutate      func(*http.Request)
		status      int
		code        string
		clearCookie bool
	}{
		{"host mismatch", http.MethodGet, "/api/admin/v1/permissions", "", map[string]string{"Cookie": cookie}, func(r *http.Request) { r.Host = "evil.test" }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"wrong origin", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-origin"), func(r *http.Request) { r.Header.Set("Origin", "http://evil.test") }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"duplicate origin", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-origin-duplicate"), func(r *http.Request) { r.Header.Add("Origin", adminOrigin) }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"origin trailing slash", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-origin-slash"), func(r *http.Request) { r.Header.Set("Origin", adminOrigin+"/") }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"source absent", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-source-absent"), func(r *http.Request) { r.Header.Del("Origin") }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"fetch cross site", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-fetch-cross"), func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"fetch duplicate", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, session.CsrfToken, "security-fetch-duplicate"), func(r *http.Request) { r.Header.Add("Sec-Fetch-Site", "same-origin") }, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"missing csrf", http.MethodPost, "/api/admin/v1/roles", roleBody, map[string]string{"Cookie": cookie, "Idempotency-Key": "security-no-csrf"}, nil, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"wrong csrf", http.MethodPost, "/api/admin/v1/roles", roleBody, adminE2EHeaders(cookie, "v1.invalid", "security-wrong-csrf"), nil, 403, "REQUEST_ORIGIN_REJECTED", false},
		{"malformed cookie", http.MethodGet, "/api/admin/v1/permissions", "", map[string]string{"Cookie": "travel_china_admin_session=not_base64"}, nil, 401, "SESSION_INVALID", true},
		{"duplicate cookie", http.MethodGet, "/api/admin/v1/permissions", "", map[string]string{"Cookie": cookie + "; " + cookie}, nil, 401, "SESSION_INVALID", true},
		{"quoted cookie", http.MethodGet, "/api/admin/v1/permissions", "", map[string]string{"Cookie": strings.Replace(cookie, "=", "=\"", 1) + "\""}, nil, 401, "SESSION_INVALID", true},
		{"login missing content type", http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security@example.test","password":"Security password 2026!"}`, nil, func(r *http.Request) { r.Header.Del("Content-Type") }, 400, "INVALID_REQUEST", false},
		{"login wrong content type", http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security@example.test","password":"Security password 2026!"}`, nil, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 400, "INVALID_REQUEST", false},
		{"login declared body over cap", http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security@example.test","password":"Security password 2026!"}`, nil, func(r *http.Request) { r.ContentLength = 16<<10 + 1 }, 400, "INVALID_REQUEST", false},
		{"login streamed body over cap", http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security@example.test","password":"Security password 2026!"}` + strings.Repeat(" ", 16<<10), nil, func(r *http.Request) { r.ContentLength = -1 }, 400, "INVALID_REQUEST", false},
		{"malformed management cursor", http.MethodGet, "/api/admin/v1/permissions?cursor=not-a-cursor", "", map[string]string{"Cookie": cookie}, nil, 400, "CURSOR_INVALID", false},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			response := adminE2EMutatedRequest(server, testCase.method, testCase.path, testCase.body, testCase.headers, testCase.mutate)
			if response.Code != testCase.status || adminE2EProblemCode(t, response) != testCase.code {
				t.Fatalf("response=%d code=%s body=%s", response.Code, adminE2EProblemCode(t, response), response.Body.String())
			}
			cleared := strings.Contains(response.Header().Get("Set-Cookie"), "Max-Age=0")
			if cleared != testCase.clearCookie {
				t.Fatalf("Set-Cookie=%q clear=%v", response.Header().Get("Set-Cookie"), testCase.clearCookie)
			}
		})
	}

	permissionRole := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"security_reader","name":"Security Reader","description":"Security reader","permissionCodes":["content.poi.read"]}`, adminE2EHeaders(cookie, session.CsrfToken, "security-role-reader"))
	if permissionRole.Code != http.StatusCreated {
		t.Fatalf("permission fixture role=%d %s", permissionRole.Code, permissionRole.Body.String())
	}
	var permissionRoleBody generated.Role
	adminE2EDecode(t, permissionRole, &permissionRoleBody)
	readerGrant := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/admins", `{"email":"security-reader@example.test","displayName":"Security Reader","roleIds":["`+permissionRoleBody.Id.String()+`"]}`, adminE2EHeaders(cookie, session.CsrfToken, "security-reader-create"))
	if readerGrant.Code != http.StatusCreated {
		t.Fatalf("reader grant=%d %s", readerGrant.Code, readerGrant.Body.String())
	}
	var reader generated.AdminWithOneTimeToken
	adminE2EDecode(t, readerGrant, &reader)
	if reader.Activation.Token == nil {
		t.Fatal("reader activation token missing")
	}
	activation := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/activate", `{"token":`+adminE2EJSON(*reader.Activation.Token)+`,"password":"Security reader 2026!"}`, nil)
	if activation.Code != http.StatusOK {
		t.Fatalf("reader activate=%d %s", activation.Code, activation.Body.String())
	}
	readerLogin := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":"security-reader@example.test","password":"Security reader 2026!"}`, nil)
	if readerLogin.Code != http.StatusOK {
		t.Fatalf("reader login=%d %s", readerLogin.Code, readerLogin.Body.String())
	}
	var readerSession generated.AdminSessionView
	adminE2EDecode(t, readerLogin, &readerSession)
	readerCookie := adminE2ECookiePair(readerLogin.Header().Get("Set-Cookie"))
	denied := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/roles", `{"code":"permission_no_effect","name":"Permission No Effect","description":"No effect","permissionCodes":[]}`, adminE2EHeaders(readerCookie, readerSession.CsrfToken, "security-permission-denied"))
	if denied.Code != http.StatusForbidden || adminE2EProblemCode(t, denied) != "PERMISSION_DENIED" {
		t.Fatalf("missing permission=%d %s", denied.Code, denied.Body.String())
	}
	var count int
	if err := info.Pool.QueryRow(ctx, `SELECT count(*) FROM identity.roles WHERE code IN ('no_effect','permission_no_effect')`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected request side effect count=%d err=%v", count, err)
	}
}

func TestAdminIdentityLockedLoginResponsesRemainUniform(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	info := migratedAndSeededPOIPool(t, ctx)
	hasher, _ := password.NewHasher(password.WithConcurrency(1))
	bootstrapApp, _ := identityapp.NewBootstrap(identitypostgres.NewStore(info.Pool), hasher, time.Now, uuid.New)
	passwordValue := "Locked login password 2026!"
	pw, _ := secret.NewPassword(passwordValue)
	if _, err := bootstrapApp.Run(ctx, identityapp.BootstrapCommand{Email: "locked-login@example.test", DisplayName: "Locked Login", Password: pw, Metadata: identityapp.RequestMetadata{RequestID: "bootstrap-locked-login"}}); err != nil {
		t.Fatal(err)
	}
	api, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), adminE2EConfig(t), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close(context.Background()) })
	server := middleware.RequestID(api.Business.Handler)
	wrong := `{"email":"locked-login@example.test","password":"Wrong locked password 2026!"}`
	for attempt := 1; attempt <= 4; attempt++ {
		response := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", wrong, nil)
		if response.Code != http.StatusUnauthorized || adminE2EProblemCode(t, response) != "INVALID_CREDENTIALS" {
			t.Fatalf("attempt %d=%d %s", attempt, response.Code, response.Body.String())
		}
	}
	for _, testCase := range []struct {
		name, body string
	}{{"fifth wrong", wrong}, {"sixth wrong", wrong}, {"correct during lock", `{"email":"locked-login@example.test","password":` + adminE2EJSON(passwordValue) + `}`}} {
		t.Run(testCase.name, func(t *testing.T) {
			response := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", testCase.body, nil)
			if response.Code != http.StatusUnauthorized || adminE2EProblemCode(t, response) != "INVALID_CREDENTIALS" || strings.Contains(response.Body.String(), "LOCK") {
				t.Fatalf("response=%d %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestAdminIdentitySecurityConcurrentLastSystemAdministrator(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	info := migratedAndSeededPOIPool(t, ctx)
	hasher, _ := password.NewHasher(password.WithConcurrency(1))
	store := identitypostgres.NewStore(info.Pool)
	bootstrapApp, _ := identityapp.NewBootstrap(store, hasher, time.Now, uuid.New)
	firstPassword := "First system password 2026!"
	firstSecret, _ := secret.NewPassword(firstPassword)
	first, err := bootstrapApp.Run(ctx, identityapp.BootstrapCommand{Email: "first-system@example.test", DisplayName: "First System", Password: firstSecret, Metadata: identityapp.RequestMetadata{RequestID: "bootstrap-first-system"}})
	if err != nil {
		t.Fatal(err)
	}
	secondID := uuid.New()
	secondPassword := "Second system password 2026!"
	secondHash, _ := hasher.Hash(secondPassword)
	now := time.Now().UTC()
	if _, err := info.Pool.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,locale,note,status,activated_at,created_at,updated_at) VALUES($1,'second-system@example.test','second-system@example.test','Second System','zh-CN','','active',$2,$2,$2)`, secondID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := info.Pool.Exec(ctx, `INSERT INTO identity.admin_password_credentials(id,admin_id,password_hash,password_changed_at,created_at,updated_at) VALUES($1,$2,$3,$4,$4,$4)`, uuid.New(), secondID, secondHash, now); err != nil {
		t.Fatal(err)
	}
	if _, err := info.Pool.Exec(ctx, `INSERT INTO identity.admin_role_assignments(admin_id,role_id,assigned_by_id,assigned_at) VALUES($1,'10000000-0000-4000-8000-000000000001',$1,$2)`, secondID, now); err != nil {
		t.Fatal(err)
	}
	api, err := bootstrap.BuildAPI(ctx, adminE2EBaseConfig(info.DSN), adminE2EConfig(t), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close(context.Background()) })
	server := middleware.RequestID(api.Business.Handler)
	actors := []struct {
		id       uuid.UUID
		email    string
		password string
	}{{first.ID, "first-system@example.test", firstPassword}, {secondID, "second-system@example.test", secondPassword}}
	responses := make(chan *httptest.ResponseRecorder, len(actors))
	var wait sync.WaitGroup
	for index, actor := range actors {
		login := adminE2ERequest(server, http.MethodPost, "/api/admin/v1/auth/login", `{"email":`+adminE2EJSON(actor.email)+`,"password":`+adminE2EJSON(actor.password)+`}`, nil)
		var view generated.AdminSessionView
		adminE2EDecode(t, login, &view)
		cookie := adminE2ECookiePair(login.Header().Get("Set-Cookie"))
		wait.Add(1)
		go func(index int, actor struct {
			id              uuid.UUID
			email, password string
		}, cookie, csrf string) {
			defer wait.Done()
			responses <- adminE2ERequest(server, http.MethodPost, "/api/admin/v1/admins/"+actor.id.String()+"/disable", `{"version":1}`, adminE2EHeaders(cookie, csrf, "concurrent-disable-"+adminE2EJSON(index)))
		}(index, actor, cookie, view.CsrfToken)
	}
	wait.Wait()
	close(responses)
	statuses := map[int]int{}
	for response := range responses {
		statuses[response.Code]++
		if response.Code == http.StatusConflict && adminE2EProblemCode(t, response) != "LAST_SYSTEM_ADMIN_REQUIRED" {
			t.Fatalf("conflict mapping=%s", response.Body.String())
		}
	}
	if statuses[http.StatusOK] != 1 || statuses[http.StatusConflict] != 1 {
		t.Fatalf("concurrent statuses=%v", statuses)
	}
	var holders int
	if err := info.Pool.QueryRow(ctx, `SELECT count(*) FROM identity.admin_accounts a JOIN identity.admin_role_assignments ar ON ar.admin_id=a.id JOIN identity.roles r ON r.id=ar.role_id WHERE a.status='active' AND r.kind='system_administrator' AND r.status='active'`).Scan(&holders); err != nil || holders != 1 {
		t.Fatalf("effective holders=%d err=%v", holders, err)
	}
}

func adminE2EConfig(t *testing.T) bootstrap.AdminConfig {
	t.Helper()
	return adminE2EConfigWithPreviousDeadline(t, time.Now().UTC().Add(20*time.Minute))
}
func adminE2EConfigWithPreviousDeadline(t *testing.T, deadline time.Time) bootstrap.AdminConfig {
	t.Helper()
	values := map[string]string{"ADMIN_PUBLIC_ORIGIN": adminOrigin, "ADMIN_CSRF_HMAC_KEY": adminE2EKey(1), "ADMIN_ONE_TIME_TOKEN_HMAC_KEY": adminE2EKey(2), "ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "2", "ADMIN_SECURITY_FINGERPRINT_KEY": adminE2EKey(3), "ADMIN_PASSWORD_HASH_CONCURRENCY": "1", "ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY": adminE2EKey(4), "ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION": "1", "ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL": deadline.UTC().Format(time.RFC3339Nano)}
	cfg, err := bootstrap.LoadAdminConfig("test", func(k string) (string, bool) { v, ok := values[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func adminE2ESeedActivation(t *testing.T, ctx context.Context, pool *pgxpool.Pool, email string, keyVersion uint32, keyByte, random byte) string {
	t.Helper()
	adminID := uuid.New()
	now := time.Now().UTC().Truncate(time.Microsecond)
	key, _ := secret.NewKey(keyVersion, bytes.Repeat([]byte{keyByte}, 32))
	codec, _ := secret.NewOneTimeTokenCodec(key, nil, strings.NewReader(strings.Repeat(string(random), secret.TokenBytes)))
	issuanceContext := adminID.String() + "|previous-key-composition"
	token, err := codec.Issue("activation", issuanceContext)
	if err != nil {
		t.Fatal(err)
	}
	idempotency := [32]byte{random}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_accounts(id,email,email_normalized,display_name,locale,note,status,created_at,updated_at) VALUES($1,$2,$2,'Previous Key Operator','zh-CN','','invited',$3,$3)`, adminID, email, now); err != nil {
		t.Fatal(err)
	}
	digest := token.Digest()
	if _, err := pool.Exec(ctx, `INSERT INTO identity.admin_one_time_tokens(id,admin_id,purpose,key_version,token_id,token_digest,idempotency_digest,issued_at,expires_at,issuance_context) VALUES($1,$2,'activation',$3,$4,$5,$6,$7,$8,$9)`, uuid.New(), adminID, keyVersion, token.TokenID(), digest[:], idempotency[:], now, now.Add(30*time.Minute), issuanceContext); err != nil {
		t.Fatal(err)
	}
	return token.Expose()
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
func adminE2EAuditHeaders(headers map[string]string, requestID string) map[string]string {
	if headers == nil {
		headers = map[string]string{}
	}
	headers["X-Request-ID"] = requestID
	headers["User-Agent"] = "admin-e2e-audit"
	return headers
}

func assertAdminE2EAuthenticationAudit(t *testing.T, ctx context.Context, pool *pgxpool.Pool, action, requestID string, actorID, sessionID uuid.UUID, objectKind string, objectID uuid.UUID) {
	t.Helper()
	var actor, session, object uuid.UUID
	var actorName, kind, storedRequestID, clientIP, userAgent string
	var roles []string
	var summary []byte
	err := pool.QueryRow(ctx, `SELECT actor_id,actor_name,session_id,role_codes,object_kind,object_id,request_id,host(client_ip),user_agent,query_summary FROM platform.audit_log WHERE module='identity' AND action=$1 AND request_id=$2`, action, requestID).Scan(&actor, &actorName, &session, &roles, &kind, &object, &storedRequestID, &clientIP, &userAgent, &summary)
	if err != nil {
		t.Fatal(err)
	}
	if actor != actorID || strings.TrimSpace(actorName) == "" || session != sessionID || len(roles) == 0 || kind != objectKind || object != objectID || storedRequestID != requestID || clientIP != "192.0.2.1" || userAgent != "admin-e2e-audit" || len(summary) == 0 {
		t.Fatalf("authentication audit action=%s actor=%s/%q session=%s roles=%v object=%s/%s request=%q ip=%q agent=%q summary=%s", action, actor, actorName, session, roles, kind, object, storedRequestID, clientIP, userAgent, summary)
	}
	var fields map[string]any
	if err := json.Unmarshal(summary, &fields); err != nil || len(fields) != 1 {
		t.Fatalf("authentication audit summary action=%s fields=%v err=%v", action, fields, err)
	}
}
func adminE2ERequest(handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	return adminE2EMutatedRequest(handler, method, path, body, headers, nil)
}
func adminE2EMutatedRequest(handler http.Handler, method, path, body string, headers map[string]string, mutate func(*http.Request)) *httptest.ResponseRecorder {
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
	if mutate != nil {
		mutate(request)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
func adminE2EProblemCode(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem: %v body=%s", err, response.Body.String())
	}
	return problem.Code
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
