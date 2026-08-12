package adminapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	generatedpublic "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	publictransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/publicapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// This vertical test keeps the publication lifecycle at the HTTP boundary:
// Admin changes the immutable pointer and Public proves what is (and is not)
// visible from migrated PostGIS.
func TestPublicationHTTPVerticalSlice(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedAdminPool(t, ctx)
	service := postgres.NewPOIService(pool, uuid.New, time.Now, func(ctx context.Context) poi.RequestMetadata {
		requestID, _ := middleware.RequestIDFromContext(ctx)
		clientIP, _ := middleware.ClientIPFromContext(ctx)
		return poi.RequestMetadata{RequestID: requestID, ClientIP: clientIP}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "publication HTTP integration"}
	created := createPublishableHTTPFixture(t, ctx, service, actor, "First publication")
	server := newPublicationHTTPServer(t, pool, service, actor)

	denied := newDeniedPublicationAdminServer(t, service)
	deniedPublish := performAdminRequest(t, denied, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/publish", `{"version":1}`, "req-denied-publish", true)
	assertHTTPProblem(t, deniedPublish, http.StatusUnauthorized, "UNAUTHORIZED", "req-denied-publish")
	assertHTTPPublicationCount(t, ctx, pool, created.ID, 0)

	published := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/publish", `{"version":1}`, "req-http-publish-1", true)
	if published.Code != http.StatusOK {
		t.Fatalf("publish status=%d body=%s", published.Code, published.Body.String())
	}
	publishedDetail := decodeDetail(t, published)
	if publishedDetail.Status != generated.Online || publishedDetail.Version != 2 || publishedDetail.Translation.Name != "First publication en name" {
		t.Fatalf("published Admin detail = %#v", publishedDetail)
	}
	publicFacts, err := postgres.NewPublicPOIStore(pool).Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("load published public facts: %v", err)
	}
	if publicFacts.City.Names["zh"] != "深圳" || publicFacts.CategoryReference == nil || publicFacts.CategoryReference.Names["zh"] == "" || len(publicFacts.Facilities) != 1 || publicFacts.Facilities[0].Names["zh"] == "" || len(publicFacts.MediaAssets) != 1 {
		t.Fatalf("published public facts = %#v", publicFacts)
	}

	publicDetail := getPublicHTTPDetail(t, server, created.ID)
	if publicDetail.Locale != generatedpublic.Zh || publicDetail.Name != "First publication zh name" || publicDetail.City.Name != "深圳" || publicDetail.Location == nil || publicDetail.Location.Longitude != 114.0579 || publicDetail.Cover == nil || publicDetail.Cover.Url != "https://media.example.test/dev/synthetic/shenzhen-placeholder.svg" {
		t.Fatalf("first Public detail = %#v", publicDetail)
	}
	publicType, err := publicDetail.CategoryDetails.AsPublicAttractionPoiDetails()
	if err != nil || publicType.Type.Name != "合成类型夹具 [zh]" {
		t.Fatalf("first Public category details = %#v, err=%v", publicType, err)
	}
	publicJSON, err := json.Marshal(publicDetail)
	if err != nil || strings.Contains(string(publicJSON), "storageKey") || strings.Contains(string(publicJSON), "translations") || strings.Contains(string(publicJSON), "status") {
		t.Fatalf("public delivery leaked internal facts: %s, err=%v", publicJSON, err)
	}
	publicPage := getPublicHTTPPage(t, server)
	if len(publicPage.Items) != 1 || publicPage.Items[0].Id != created.ID || publicPage.Items[0].Locale != generatedpublic.Zh || publicPage.Items[0].Name != "First publication zh name" || publicPage.Items[0].City.Name != "深圳" {
		t.Fatalf("first Public list = %#v", publicPage)
	}

	mutated := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.ID.String(), `{"version":2,"location":{"longitude":113.91,"latitude":22.41}}`, "req-http-working-mutation", true)
	if mutated.Code != http.StatusOK {
		t.Fatalf("working mutation status=%d body=%s", mutated.Code, mutated.Body.String())
	}
	working := decodeDetail(t, mutated)
	if working.Version != 3 || working.Location == nil || working.Location.Longitude != 113.91 {
		t.Fatalf("working Admin detail = %#v", working)
	}
	stillPublished := getPublicHTTPDetail(t, server, created.ID)
	if stillPublished.Location == nil || stillPublished.Location.Longitude != 114.0579 {
		t.Fatalf("working mutation leaked before republish: %#v", stillPublished.Location)
	}

	republished := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/publish", `{"version":3}`, "req-http-publish-2", true)
	if republished.Code != http.StatusOK {
		t.Fatalf("republish status=%d body=%s", republished.Code, republished.Body.String())
	}
	republishedDetail := decodeDetail(t, republished)
	if republishedDetail.Version != 4 || republishedDetail.Location == nil || republishedDetail.Location.Longitude != 113.91 {
		t.Fatalf("republished Admin detail = %#v", republishedDetail)
	}
	publicAfterRepublish := getPublicHTTPDetail(t, server, created.ID)
	if publicAfterRepublish.Location == nil || publicAfterRepublish.Location.Longitude != 113.91 {
		t.Fatalf("republished Public detail = %#v", publicAfterRepublish)
	}

	offlined := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/offline", `{"version":4}`, "req-http-offline", true)
	if offlined.Code != http.StatusOK {
		t.Fatalf("offline status=%d body=%s", offlined.Code, offlined.Body.String())
	}
	offlineDetail := decodeDetail(t, offlined)
	if offlineDetail.Status != generated.Offline || offlineDetail.Version != 5 {
		t.Fatalf("offline Admin detail = %#v", offlineDetail)
	}
	publicMissing := performPublicRequest(server, "/api/v1/pois/"+created.ID.String()+"?locale=zh")
	if publicMissing.Code != http.StatusNotFound {
		t.Fatalf("offlined Public get status=%d body=%s", publicMissing.Code, publicMissing.Body.String())
	}
	if page := getPublicHTTPPage(t, server); len(page.Items) != 0 {
		t.Fatalf("offlined Public list = %#v", page.Items)
	}
	firstOfflineBody := append([]byte(nil), offlined.Body.Bytes()...)

	laterEdit := performAdminRequest(t, server, http.MethodPut, "/api/admin/v1/pois/"+created.ID.String(), `{"version":5,"location":{"longitude":113.77,"latitude":22.27}}`, "req-http-after-offline-edit", true)
	if laterEdit.Code != http.StatusOK {
		t.Fatalf("later edit status=%d body=%s", laterEdit.Code, laterEdit.Body.String())
	}
	laterPublish := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/publish", `{"version":6}`, "req-http-after-offline-publish", true)
	if laterPublish.Code != http.StatusOK {
		t.Fatalf("later publish status=%d body=%s", laterPublish.Code, laterPublish.Body.String())
	}
	laterDelete := performAdminRequest(t, server, http.MethodDelete, "/api/admin/v1/pois/"+created.ID.String()+"?version=7", "", "req-http-after-offline-delete", true)
	if laterDelete.Code != http.StatusNoContent {
		t.Fatalf("later delete status=%d body=%s", laterDelete.Code, laterDelete.Body.String())
	}
	replayedOffline := performAdminRequest(t, server, http.MethodPost, "/api/admin/v1/pois/"+created.ID.String()+"/offline", `{"version":4}`, "req-http-offline", true)
	if replayedOffline.Code != http.StatusOK {
		t.Fatalf("offline replay status=%d body=%s", replayedOffline.Code, replayedOffline.Body.String())
	}
	if string(replayedOffline.Body.Bytes()) != string(firstOfflineBody) {
		t.Fatalf("offline replay body changed\nfirst:  %s\nreplay: %s", firstOfflineBody, replayedOffline.Body.Bytes())
	}
	assertHTTPPublicationCount(t, ctx, pool, created.ID, 4)
}

func createPublishableHTTPFixture(t *testing.T, ctx context.Context, service *poi.Service, actor poi.Actor, label string) poi.POI {
	t.Helper()
	translations := make([]poi.TranslationInput, 0, len(poi.RequiredLocales)*5)
	mediaTranslations := make([]poi.MediaTranslationInput, 0, len(poi.RequiredLocales))
	for _, locale := range poi.RequiredLocales {
		for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
			translations = append(translations, poi.TranslationInput{
				Locale: string(locale), FieldCode: field, Content: label + " " + string(locale) + " " + field,
				SourceKind: "manual", TranslationStatus: "approved",
			})
		}
		mediaTranslations = append(mediaTranslations, poi.MediaTranslationInput{Locale: string(locale), AltText: label + " " + string(locale) + " cover"})
	}
	typeID := uuid.MustParse(adminTypeID)
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: uuid.MustParse(adminCityID), Category: poi.CategoryAttraction,
		Location:  &poi.GeoPoint{Longitude: 114.0579, Latitude: 22.5431},
		SubTypeID: &typeID, SortOrder: 7, Translations: translations,
		Media:       []poi.MediaInput{{MediaAssetID: uuid.MustParse(adminMediaID), Purpose: "cover", Translations: mediaTranslations}},
		FacilityIDs: []uuid.UUID{uuid.MustParse("5f000000-0000-5000-8000-000000000001")},
	})
	if err != nil {
		t.Fatalf("create publishable HTTP fixture: %v", err)
	}
	return created
}

func newPublicationHTTPServer(t *testing.T, pool *pgxpool.Pool, service *poi.Service, actor poi.Actor) http.Handler {
	t.Helper()
	admin := newAllowedAdminServer(t, service, actor)
	document, err := generatedpublic.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	public, err := transportopenapi.NewPublicRouter(document, publictransport.NewHandler(postgres.NewPublicPOIStore(pool), publicationPublicMediaURLResolver{}, nil))
	if err != nil {
		t.Fatal(err)
	}
	public = middleware.RequestID(public)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case strings.HasPrefix(request.URL.Path, "/api/admin/v1/"):
			admin.ServeHTTP(writer, request)
		case strings.HasPrefix(request.URL.Path, "/api/v1/"):
			public.ServeHTTP(writer, request)
		default:
			http.NotFound(writer, request)
		}
	})
}

type publicationPublicMediaURLResolver struct{}

func (publicationPublicMediaURLResolver) Resolve(storageKey string) (string, error) {
	return "https://media.example.test/" + storageKey, nil
}

func newDeniedPublicationAdminServer(t *testing.T, service *poi.Service) http.Handler {
	t.Helper()
	document, err := generated.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	strict := NewHandler(service, DenyAllAdminAuthorizer{})
	router, err := transportopenapi.NewAdminRouter(document, strict, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	trusted := []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
	return middleware.RequestID(middleware.TrustedClientIP(trusted, router))
}

func performPublicRequest(server http.Handler, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("X-Request-ID", "req-public-"+uuid.NewString())
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

func getPublicHTTPDetail(t *testing.T, server http.Handler, id uuid.UUID) generatedpublic.PublicPoiDetail {
	t.Helper()
	response := performPublicRequest(server, "/api/v1/pois/"+id.String()+"?locale=zh")
	if response.Code != http.StatusOK {
		t.Fatalf("Public get status=%d body=%s", response.Code, response.Body.String())
	}
	return decodeJSON[generatedpublic.PublicPoiDetail](t, response)
}

func getPublicHTTPPage(t *testing.T, server http.Handler) generatedpublic.PublicPoiSummaryPage {
	t.Helper()
	response := performPublicRequest(server, "/api/v1/pois?locale=zh&limit=20")
	if response.Code != http.StatusOK {
		t.Fatalf("Public list status=%d body=%s", response.Code, response.Body.String())
	}
	return decodeJSON[generatedpublic.PublicPoiSummaryPage](t, response)
}

func assertHTTPPublicationCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, want int) {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_publication_versions WHERE poi_id=$1`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("publication rows = %d, want %d (%s)", count, want, fmt.Sprint(id))
	}
}
