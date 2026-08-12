package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	generatedadmin "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/google/uuid"
)

func TestCollectServerErrorsWaitsForEveryServer(t *testing.T) {
	t.Parallel()

	apiErr := errors.New("api stopped")
	adminErr := errors.New("admin stopped")
	mediaErr := errors.New("media stopped")
	results := make(chan error, 3)
	results <- apiErr
	results <- adminErr
	results <- mediaErr

	err := collectServerErrors(results, 0, time.Second)
	if !errors.Is(err, apiErr) || !errors.Is(err, adminErr) || !errors.Is(err, mediaErr) {
		t.Fatalf("collectServerErrors() error = %v, want all server errors", err)
	}
}

func TestFixtureAdminSessionAuthorizerRequiresExactCookie(t *testing.T) {
	t.Parallel()

	authorizer := fixtureAdminSessionAuthorizer{}
	valid := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	valid.AddCookie(&http.Cookie{Name: fixtureAdminSessionCookieName, Value: fixtureAdminSession})
	if err := authorizer.AuthorizeAdmin(context.Background(), valid); err != nil {
		t.Fatalf("valid fixture session denied: %v", err)
	}

	for name, configure := range map[string]func(*http.Request){
		"missing cookie": func(*http.Request) {},
		"wrong cookie": func(request *http.Request) {
			request.AddCookie(&http.Cookie{Name: fixtureAdminSessionCookieName, Value: "wrong-session"})
		},
		"header bypass": func(request *http.Request) {
			request.Header.Set("X-Admin-User", fixtureAdminSession)
		},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
			configure(request)
			if err := authorizer.AuthorizeAdmin(context.Background(), request); !errors.Is(err, transportopenapi.ErrUnauthorized) {
				t.Fatalf("AuthorizeAdmin() error = %v, want ErrUnauthorized", err)
			}
		})
	}
}

func TestFixtureAdminRouterRejectsInvalidSessionBeforeStrictHandler(t *testing.T) {
	t.Parallel()

	document, err := generatedadmin.GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	strict := &recordingFixtureAdminStrictHandler{}
	handler, err := transportopenapi.NewAdminRouter(document, strict, fixtureAdminSessionAuthorizer{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/admin/v1/pois", nil)
	request.AddCookie(&http.Cookie{Name: fixtureAdminSessionCookieName, Value: "invalid"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusUnauthorized, response.Body.String())
	}
	if strict.called {
		t.Fatal("invalid fixture session reached strict Admin handler")
	}
}

func TestFixtureRequestMetadataUsesHTTPContextRequestID(t *testing.T) {
	t.Parallel()

	var metadata poi.RequestMetadata
	handler := middleware.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		metadata = fixtureRequestMetadata(request.Context())
	}))
	request := httptest.NewRequest(http.MethodPost, "/api/admin/v1/pois", nil)
	request.Header.Set("X-Request-ID", "req-fixture-admin")
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if metadata.RequestID != "req-fixture-admin" {
		t.Fatalf("request ID = %q, want req-fixture-admin", metadata.RequestID)
	}
}

type recordingFixtureAdminStrictHandler struct {
	generatedadmin.StrictServerInterface
	called bool
}

func (handler *recordingFixtureAdminStrictHandler) ListAdminPois(context.Context, generatedadmin.ListAdminPoisRequestObject) (generatedadmin.ListAdminPoisResponseObject, error) {
	handler.called = true
	return generatedadmin.ListAdminPois200JSONResponse{}, nil
}

func TestBuildFixtureDefinitionsReturnsSixPublishableCategoriesInStableOrder(t *testing.T) {
	t.Parallel()

	definitions := buildFixtureDefinitions()
	wantCategories := []poi.Category{
		poi.CategoryAttraction,
		poi.CategoryRestaurant,
		poi.CategoryMuseum,
		poi.CategoryShopping,
		poi.CategoryExperience,
		poi.CategoryEmbassy,
	}
	wantIDs := []uuid.UUID{
		uuid.MustParse("90000000-0000-5000-8000-000000000001"),
		uuid.MustParse("90000000-0000-5000-8000-000000000002"),
		uuid.MustParse("90000000-0000-5000-8000-000000000003"),
		uuid.MustParse("90000000-0000-5000-8000-000000000004"),
		uuid.MustParse("90000000-0000-5000-8000-000000000005"),
		uuid.MustParse("90000000-0000-5000-8000-000000000006"),
	}

	if len(definitions) != len(wantCategories) {
		t.Fatalf("fixture definition count = %d, want %d", len(definitions), len(wantCategories))
	}
	for index, definition := range definitions {
		if definition.POIID != wantIDs[index] {
			t.Errorf("definition %d POI ID = %s, want %s", index, definition.POIID, wantIDs[index])
		}
		if definition.Draft.Category != wantCategories[index] {
			t.Errorf("definition %d category = %q, want %q", index, definition.Draft.Category, wantCategories[index])
		}
		if definition.Draft.SortOrder != int32(index+1) {
			t.Errorf("definition %d sort order = %d, want %d", index, definition.Draft.SortOrder, index+1)
		}
		if definition.PublishKey != "web-poi-fixture-publish-"+definition.POIID.String() {
			t.Errorf("definition %d publish key = %q", index, definition.PublishKey)
		}
		assertCompleteLocalizedDraft(t, index, definition.Draft)
		assertMatchingCategoryProjection(t, index, definition.Draft)
	}
}

func TestFixtureMediaHandlerServesOnlyTheKnownSyntheticSVGs(t *testing.T) {
	t.Parallel()

	handler := newFixtureMediaHandler()
	paths := []string{
		"/media/dev/synthetic/shenzhen-placeholder.svg",
		"/media/dev/synthetic/shenzhen-gallery-1.svg",
		"/media/dev/synthetic/shenzhen-gallery-2.svg",
		"/media/dev/synthetic/shenzhen-gallery-3.svg",
		"/media/dev/synthetic/shenzhen-gallery-4.svg",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://fixture.test"+path, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			result := response.Result()
			t.Cleanup(func() { _ = result.Body.Close() })
			body, err := io.ReadAll(result.Body)
			if err != nil {
				t.Fatalf("read media response: %v", err)
			}
			if result.StatusCode != http.StatusOK {
				t.Fatalf("media status = %d, want %d", result.StatusCode, http.StatusOK)
			}
			if got := result.Header.Get("Content-Type"); got != "image/svg+xml" {
				t.Fatalf("media content type = %q, want image/svg+xml", got)
			}
			if !strings.Contains(string(body), "<svg") {
				t.Fatalf("media body is not SVG: %q", body)
			}
		})
	}
}

func TestFixtureMediaHandlerRejectsUnknownAndTraversalPaths(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		rawPath string
	}{
		{name: "unknown media", path: "/media/dev/synthetic/other.svg"},
		{name: "unlisted gallery media", path: "/media/dev/synthetic/shenzhen-gallery-5.svg"},
		{name: "parent traversal", path: "/media/dev/synthetic/../secret.svg"},
		{name: "encoded parent traversal", path: "/media/dev/synthetic/../secret.svg", rawPath: "/media/dev/synthetic/%2e%2e/secret.svg"},
		{name: "encoded separator", path: "/media/dev/synthetic/shenzhen-placeholder.svg/secret", rawPath: "/media/dev/synthetic/shenzhen-placeholder.svg%2fsecret"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequest(http.MethodGet, "http://fixture.test/", nil)
			request.URL.Path = test.path
			request.URL.RawPath = test.rawPath
			response := httptest.NewRecorder()

			newFixtureMediaHandler().ServeHTTP(response, request)

			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
			}
			if got := response.Header().Get("Content-Type"); got == "image/svg+xml" {
				t.Fatalf("rejected path was served as SVG")
			}
		})
	}
}

func assertCompleteLocalizedDraft(t *testing.T, index int, draft poi.CreateDraft) {
	t.Helper()

	wantLocales := make([]string, 0, len(poi.RequiredLocales))
	for _, locale := range poi.RequiredLocales {
		wantLocales = append(wantLocales, string(locale))
	}
	requiredFields := []string{"name", "description", "address", "seo_title", "seo_description"}
	translations := make(map[string]map[string]poi.TranslationInput, len(wantLocales))
	for _, translation := range draft.Translations {
		if translations[translation.Locale] == nil {
			translations[translation.Locale] = make(map[string]poi.TranslationInput, len(requiredFields))
		}
		if _, duplicate := translations[translation.Locale][translation.FieldCode]; duplicate {
			t.Fatalf("definition %d duplicate translation %s/%s", index, translation.Locale, translation.FieldCode)
		}
		translations[translation.Locale][translation.FieldCode] = translation
	}
	if len(draft.Translations) < len(wantLocales)*len(requiredFields) {
		t.Fatalf("definition %d translation count = %d, want at least %d", index, len(draft.Translations), len(wantLocales)*len(requiredFields))
	}
	if got := sortedKeys(translations); !reflect.DeepEqual(got, sortedStrings(wantLocales)) {
		t.Fatalf("definition %d translation locales = %v, want %v", index, got, sortedStrings(wantLocales))
	}
	for _, locale := range wantLocales {
		for _, field := range requiredFields {
			translation, ok := translations[locale][field]
			if !ok || strings.TrimSpace(translation.Content) == "" {
				t.Errorf("definition %d missing nonblank translation %s/%s", index, locale, field)
			}
			if translation.SourceKind != "manual" || translation.TranslationStatus != "approved" {
				t.Errorf("definition %d translation %s/%s governance = %q/%q", index, locale, field, translation.SourceKind, translation.TranslationStatus)
			}
		}
	}

	wantMediaCount := 1
	if index == 0 {
		wantMediaCount = 5
	}
	if len(draft.Media) != wantMediaCount {
		t.Fatalf("definition %d media count = %d, want %d", index, len(draft.Media), wantMediaCount)
	}
	for mediaIndex, media := range draft.Media {
		wantMediaID := fixtureMediaID
		wantPurpose := "cover"
		if mediaIndex > 0 {
			wantMediaID = uuid.MustParse("70000000-0000-5000-8000-" + fmt.Sprintf("%012d", mediaIndex+1))
			wantPurpose = "gallery"
		}
		if media.MediaAssetID != wantMediaID || media.Purpose != wantPurpose || media.SortOrder != int32(mediaIndex) {
			t.Fatalf("definition %d media %d = %#v", index, mediaIndex, media)
		}
		altByLocale := make(map[string]string, len(media.Translations))
		for _, translation := range media.Translations {
			if _, duplicate := altByLocale[translation.Locale]; duplicate {
				t.Fatalf("definition %d media %d duplicate translation %s", index, mediaIndex, translation.Locale)
			}
			altByLocale[translation.Locale] = translation.AltText
		}
		if got := sortedKeys(altByLocale); !reflect.DeepEqual(got, sortedStrings(wantLocales)) {
			t.Fatalf("definition %d media %d locales = %v, want %v", index, mediaIndex, got, sortedStrings(wantLocales))
		}
		for _, locale := range wantLocales {
			if strings.TrimSpace(altByLocale[locale]) == "" {
				t.Errorf("definition %d media %d alt %s is blank", index, mediaIndex, locale)
			}
		}
	}
}

func assertMatchingCategoryProjection(t *testing.T, index int, draft poi.CreateDraft) {
	t.Helper()

	setReferences := 0
	for _, reference := range []*uuid.UUID{draft.SubTypeID, draft.CuisineID, draft.ShoppingID, draft.ExperienceID} {
		if reference != nil {
			setReferences++
		}
	}
	if draft.Embassy != nil {
		setReferences++
	}
	if setReferences != 1 {
		t.Fatalf("definition %d has %d category projections, want 1", index, setReferences)
	}

	switch draft.Category {
	case poi.CategoryAttraction:
		assertUUIDPointer(t, index, "attraction type", draft.SubTypeID, fixtureAttractionTypeID)
	case poi.CategoryRestaurant:
		assertUUIDPointer(t, index, "restaurant cuisine", draft.CuisineID, fixtureCuisineID)
	case poi.CategoryMuseum:
		assertUUIDPointer(t, index, "museum type", draft.SubTypeID, fixtureMuseumTypeID)
	case poi.CategoryShopping:
		assertUUIDPointer(t, index, "shopping type", draft.ShoppingID, fixtureShoppingTypeID)
	case poi.CategoryExperience:
		assertUUIDPointer(t, index, "experience category", draft.ExperienceID, fixtureExperienceCategoryID)
	case poi.CategoryEmbassy:
		if draft.Embassy == nil || draft.Embassy.CountryCode != "CN" || draft.Embassy.MissionType != "embassy" || strings.TrimSpace(draft.Embassy.Phone) == "" {
			t.Fatalf("definition %d embassy projection = %#v", index, draft.Embassy)
		}
	default:
		t.Fatalf("definition %d unknown category %q", index, draft.Category)
	}
}

func assertUUIDPointer(t *testing.T, index int, label string, got *uuid.UUID, want uuid.UUID) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("definition %d %s = %v, want %s", index, label, got, want)
	}
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return sortedStrings(keys)
}

func sortedStrings(values []string) []string {
	copyOfValues := append([]string(nil), values...)
	for left := range copyOfValues {
		for right := left + 1; right < len(copyOfValues); right++ {
			if copyOfValues[right] < copyOfValues[left] {
				copyOfValues[left], copyOfValues[right] = copyOfValues[right], copyOfValues[left]
			}
		}
	}
	return copyOfValues
}
