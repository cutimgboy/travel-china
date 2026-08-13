// Command web-poi-test-fixture starts the real public API against an ephemeral
// PostGIS database for browser-level Web POI tests. It is deliberately isolated
// from production bootstrap and runtime commands.
package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	generatedadmin "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/bootstrap"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	contentpostgres "github.com/cutimgboy/travel-china/backend/internal/content/postgres"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	admintransport "github.com/cutimgboy/travel-china/backend/internal/transport/http/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	transportopenapi "github.com/cutimgboy/travel-china/backend/internal/transport/http/openapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	apiAddress          = "127.0.0.1:18080"
	internalAddress     = "127.0.0.1:18081"
	mediaControlAddress = "127.0.0.1:18082"
	adminAddress        = "127.0.0.1:18083"
	fixtureMediaBaseURL = "http://127.0.0.1:18082/media/"

	fixtureAdminSessionCookieName = "travel_china_admin_session"
	fixtureAdminSession           = "travel-china-admin-playwright-session-v1"
)

var (
	fixtureCityID               = uuid.MustParse("60000000-0000-5000-8000-000000000001")
	fixtureMediaAssets          = buildFixtureMediaAssets()
	fixtureMediaID              = fixtureMediaAssets[0].ID
	fixtureAttractionTypeID     = uuid.MustParse("1f000000-0000-5000-8000-000000000001")
	fixtureMuseumTypeID         = uuid.MustParse("1f000000-0000-5000-8000-000000000002")
	fixtureCuisineID            = uuid.MustParse("2f000000-0000-5000-8000-000000000001")
	fixtureShoppingTypeID       = uuid.MustParse("3f000000-0000-5000-8000-000000000001")
	fixtureExperienceCategoryID = uuid.MustParse("4f000000-0000-5000-8000-000000000001")
	fixtureFacilityID           = uuid.MustParse("5f000000-0000-5000-8000-000000000001")
	fixtureActor                = poi.Actor{ID: uuid.MustParse("91000000-0000-5000-8000-000000000001"), Name: "Web POI browser fixture"}
	fixtureNow                  = time.Date(2026, time.August, 11, 8, 0, 0, 0, time.UTC)
	fixtureNamespace            = uuid.MustParse("92000000-0000-5000-8000-000000000001")
)

type fixtureDefinition struct {
	POIID      uuid.UUID
	Draft      poi.CreateDraft
	PublishKey string
}

type fixtureMediaAsset struct {
	ID         uuid.UUID
	StorageKey string
}

type fixtureAdminSessionAuthorizer struct{}

func (fixtureAdminSessionAuthorizer) AuthorizeAdmin(_ context.Context, request *http.Request) error {
	cookie, err := request.Cookie(fixtureAdminSessionCookieName)
	if err != nil || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(fixtureAdminSession)) != 1 {
		return transportopenapi.ErrUnauthorized
	}
	return nil
}

type fixturePOIAuthorizer struct{ actor poi.Actor }

func (a fixturePOIAuthorizer) Authorize(context.Context, domain.PermissionCode) (poi.Actor, error) {
	return a.actor, nil
}

func main() {
	if err := run(); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("web POI test fixture stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runFixture(ctx)
}

func runFixture(parent context.Context) error {
	root, err := findRepositoryRoot()
	if err != nil {
		return err
	}

	runContext, cancel := context.WithCancel(parent)
	defer cancel()
	container, err := postgrescontainer.Run(runContext, "postgis/postgis:16-3.4",
		postgrescontainer.WithDatabase("travel_china"),
		postgrescontainer.WithUsername("travel"),
		postgrescontainer.WithPassword("travel"),
		postgrescontainer.BasicWaitStrategies(),
	)
	if err != nil {
		return fmt.Errorf("start PostGIS: %w", err)
	}
	defer func() {
		terminateContext, terminateCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer terminateCancel()
		if terminateErr := container.Terminate(terminateContext); terminateErr != nil {
			slog.Error("terminate fixture PostGIS", "error", terminateErr)
		}
	}()

	databaseURL, err := container.ConnectionString(runContext, "sslmode=disable")
	if err != nil {
		return fmt.Errorf("resolve PostGIS connection: %w", err)
	}
	if err := migrateAndSeed(runContext, root, databaseURL); err != nil {
		return err
	}

	pool, err := pgxpool.New(runContext, databaseURL)
	if err != nil {
		return fmt.Errorf("open fixture control pool: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(runContext); err != nil {
		return fmt.Errorf("ping fixture database: %w", err)
	}
	if err := ensureFixtureSupport(runContext, pool); err != nil {
		return err
	}
	definitions := buildFixtureDefinitions()
	if err := createAndPublishFixtures(runContext, pool, definitions); err != nil {
		return err
	}

	// BuildAPI constructs the production import seam as well as the public
	// router. Dummy local credentials prevent the AWS SDK from probing instance
	// metadata; no object-store request is made by this read-only fixture.
	setDefaultEnvironment("AWS_ACCESS_KEY_ID", "web-poi-fixture")
	setDefaultEnvironment("AWS_SECRET_ACCESS_KEY", "web-poi-fixture")
	setDefaultEnvironment("AWS_EC2_METADATA_DISABLED", "true")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "web-poi-test-fixture")
	adminConfig, err := bootstrap.LoadAdminConfig("test", func(key string) (string, bool) {
		values := map[string]string{
			"ADMIN_PUBLIC_ORIGIN":              "http://127.0.0.1:3000",
			"ADMIN_CSRF_HMAC_KEY":              "ERERERERERERERERERERERERERERERERERERERERERE=",
			"ADMIN_ONE_TIME_TOKEN_HMAC_KEY":    "IiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiI=",
			"ADMIN_ONE_TIME_TOKEN_KEY_VERSION": "1",
			"ADMIN_SECURITY_FINGERPRINT_KEY":   "MzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM=",
		}
		value, ok := values[key]
		return value, ok
	})
	if err != nil {
		return err
	}
	api, err := bootstrap.BuildAPI(runContext, bootstrap.Config{
		APIAddr:            apiAddress,
		InternalAddr:       internalAddress,
		DatabaseURL:        databaseURL,
		MigrationDir:       filepath.Join(root, "db", "migrations"),
		S3Endpoint:         "http://127.0.0.1:1",
		S3Region:           "fixture",
		S3Bucket:           "fixture-private",
		PublicMediaBaseURL: fixtureMediaBaseURL,
		ShutdownTimeout:    10 * time.Second,
		RequestTimeout:     30 * time.Second,
		JobTimeout:         time.Minute,
		Environment:        "test",
	}, adminConfig, logger)
	if err != nil {
		return fmt.Errorf("build real API: %w", err)
	}

	controller := &fixtureController{
		service: contentpostgres.NewPOIService(pool, uuid.New, func() time.Time { return fixtureNow }, fixtureRequestMetadata),
		known:   fixtureDefinitionMap(definitions),
	}
	adminDocument, err := generatedadmin.GetSwagger()
	if err != nil {
		return fmt.Errorf("load generated Admin contract: %w", err)
	}
	adminHandler, err := transportopenapi.NewAdminRouter(
		adminDocument,
		admintransport.NewHandler(controller.service, fixturePOIAuthorizer{actor: fixtureActor}),
		fixtureAdminSessionAuthorizer{},
		transportopenapi.NewSlogErrorReporter(logger),
	)
	if err != nil {
		return fmt.Errorf("build fixture Admin router: %w", err)
	}
	adminServer := &http.Server{
		Addr:              adminAddress,
		Handler:           middleware.RequestID(adminHandler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	mediaControl := &http.Server{
		Addr:              mediaControlAddress,
		Handler:           newMediaControlHandler(controller),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 3)
	go func() { errCh <- normalizeServerError(api.Run(runContext)) }()
	go func() { errCh <- normalizeServerError(adminServer.ListenAndServe()) }()
	go func() { errCh <- normalizeServerError(mediaControl.ListenAndServe()) }()

	var firstErr error
	completedServers := 0
	select {
	case <-parent.Done():
	case firstErr = <-errCh:
		completedServers = 1
	}
	cancel()
	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	shutdownErr := errors.Join(adminServer.Shutdown(shutdownContext), mediaControl.Shutdown(shutdownContext))
	shutdownCancel()

	serverErr := collectServerErrors(errCh, completedServers, 15*time.Second)
	return errors.Join(firstErr, shutdownErr, serverErr)
}

func collectServerErrors(results <-chan error, completed int, timeout time.Duration) error {
	const serverCount = 3
	if completed < 0 || completed > serverCount {
		return fmt.Errorf("invalid completed server count %d", completed)
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var result error
	for completed < serverCount {
		select {
		case err := <-results:
			result = errors.Join(result, err)
			completed++
		case <-timer.C:
			return errors.Join(result, fmt.Errorf("%d fixture server(s) did not terminate within %s", serverCount-completed, timeout))
		}
	}
	return result
}

func migrateAndSeed(ctx context.Context, root, databaseURL string) error {
	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open migration database: %w", err)
	}
	defer database.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set Goose dialect: %w", err)
	}
	if err := goose.UpContext(ctx, database, filepath.Join(root, "db", "migrations")); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	seed, err := os.ReadFile(filepath.Join(root, "db", "seeds", "dev", "00001_shenzhen_and_media.sql"))
	if err != nil {
		return fmt.Errorf("read development seed: %w", err)
	}
	if _, err := database.ExecContext(ctx, string(seed)); err != nil {
		return fmt.Errorf("apply development seed: %w", err)
	}
	return nil
}

func ensureFixtureSupport(ctx context.Context, pool *pgxpool.Pool) error {
	for index, asset := range fixtureMediaAssets {
		body := syntheticSVGFor(index)
		digest := sha256.Sum256([]byte(body))
		if _, err := pool.Exec(ctx, `
			INSERT INTO platform.media_assets (
				id, storage_key, mime_type, byte_size, sha256, width, height,
				rights_status, rights_source, rights_confirmed_at,
				publication_status, processing_status, version
			) VALUES ($1, $2, 'image/svg+xml', $3, $4, 1200, 800,
				'cleared', 'Travel China synthetic fixture; no third-party content', $5,
				'public', 'ready', 1)
			ON CONFLICT DO NOTHING`, asset.ID, asset.StorageKey, len(body), fmt.Sprintf("%x", digest), fixtureNow); err != nil {
			return fmt.Errorf("insert test-only media asset %d: %w", index, err)
		}
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO content.poi_types (id, poi_category, code, status, sort_order)
		VALUES ($1, 'museum', 'dev_test_museum_type', 'active', 9001)
		ON CONFLICT DO NOTHING`, fixtureMuseumTypeID); err != nil {
		return fmt.Errorf("insert test-only museum type: %w", err)
	}
	for index, locale := range poi.RequiredLocales {
		translationID := uuid.NewSHA1(fixtureNamespace, []byte("museum-type/"+string(locale)))
		name := fmt.Sprintf("Synthetic museum type fixture [%s]", locale)
		if locale == "zh" || locale == "zh-TW" {
			name = "合成博物馆类型夹具 [" + string(locale) + "]"
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO content.dictionary_translations (id, dictionary_kind, dictionary_item_id, locale, name)
			VALUES ($1, 'type', $2, $3, $4)
			ON CONFLICT (dictionary_kind, dictionary_item_id, locale) DO NOTHING`, translationID, fixtureMuseumTypeID, string(locale), name); err != nil {
			return fmt.Errorf("insert test-only museum translation %d: %w", index, err)
		}
	}
	return nil
}

func createAndPublishFixtures(ctx context.Context, pool *pgxpool.Pool, definitions []fixtureDefinition) error {
	for _, definition := range definitions {
		generator := stableDefinitionIDGenerator(definition.POIID)
		service := contentpostgres.NewPOIService(pool, generator, func() time.Time { return fixtureNow }, fixtureRequestMetadata)
		created, err := service.CreateDraft(ctx, fixtureActor, definition.Draft)
		if err != nil {
			return fmt.Errorf("create %s fixture: %w", definition.Draft.Category, err)
		}
		if created.ID != definition.POIID {
			return fmt.Errorf("create %s fixture ID = %s, want %s", definition.Draft.Category, created.ID, definition.POIID)
		}
		if _, err := service.Publish(ctx, fixtureActor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: created.Version, IdempotencyKey: definition.PublishKey}); err != nil {
			return fmt.Errorf("publish %s fixture: %w", definition.Draft.Category, err)
		}
	}
	return nil
}

func buildFixtureDefinitions() []fixtureDefinition {
	categories := []struct {
		id       string
		category poi.Category
		name     string
	}{
		{"90000000-0000-5000-8000-000000000001", poi.CategoryAttraction, "莲花山城市公园"},
		{"90000000-0000-5000-8000-000000000002", poi.CategoryRestaurant, "南海风味餐厅"},
		{"90000000-0000-5000-8000-000000000003", poi.CategoryMuseum, "深圳城市博物馆"},
		{"90000000-0000-5000-8000-000000000004", poi.CategoryShopping, "海岸文化商城"},
		{"90000000-0000-5000-8000-000000000005", poi.CategoryExperience, "湾区非遗体验"},
		{"90000000-0000-5000-8000-000000000006", poi.CategoryEmbassy, "旅行服务联络处"},
	}
	definitions := make([]fixtureDefinition, 0, len(categories))
	for index, item := range categories {
		id := uuid.MustParse(item.id)
		draft := commonFixtureDraft(item.category, item.name, int32(index+1))
		switch item.category {
		case poi.CategoryAttraction:
			draft.SubTypeID = uuidPointer(fixtureAttractionTypeID)
			draft.PriceCNY = moneyPointer(6800)
			draft.RecommendedDurationMinutes = int32Pointer(120)
		case poi.CategoryRestaurant:
			draft.CuisineID = uuidPointer(fixtureCuisineID)
			draft.PriceCNY = moneyPointer(12800)
			draft.PriceRange = int16Pointer(3)
			draft.IsHalal = boolPointer(false)
			draft.IsVegetarian = boolPointer(true)
		case poi.CategoryMuseum:
			draft.SubTypeID = uuidPointer(fixtureMuseumTypeID)
			draft.PriceCNY = moneyPointer(0)
		case poi.CategoryShopping:
			draft.ShoppingID = uuidPointer(fixtureShoppingTypeID)
			draft.RepresentativeBrands = []string{"岭南设计", "湾区手作"}
			draft.HasDiningArea = boolPointer(true)
			draft.HasParking = boolPointer(true)
		case poi.CategoryExperience:
			draft.ExperienceID = uuidPointer(fixtureExperienceCategoryID)
			draft.PriceCNY = moneyPointer(18800)
			draft.DurationMinutes = int32Pointer(180)
		case poi.CategoryEmbassy:
			draft.Embassy = &poi.EmbassyInput{
				CountryCode: "CN", MissionType: "embassy", Phone: "+86 755 1234 5678",
				EmergencyPhone: "+86 755 1234 5679", Website: "https://example.com/travel-office",
				Email: "travel-office@example.com", ConsularHours: "周一至周五 09:00–17:00",
				VisaService: true, VisaAppointmentURL: "https://example.com/travel-office/appointment",
			}
		}
		definitions = append(definitions, fixtureDefinition{
			POIID: id, Draft: draft, PublishKey: "web-poi-fixture-publish-" + id.String(),
		})
	}
	return definitions
}

func commonFixtureDraft(category poi.Category, chineseName string, sortOrder int32) poi.CreateDraft {
	translations := make([]poi.TranslationInput, 0, len(poi.RequiredLocales)*8)
	mediaCount := 1
	if category == poi.CategoryAttraction {
		mediaCount = len(fixtureMediaAssets)
	}
	mediaTranslations := make([][]poi.MediaTranslationInput, mediaCount)
	for _, locale := range poi.RequiredLocales {
		localizedName := localizedFixtureName(category, chineseName, locale)
		values := map[string]string{
			"name":            localizedName,
			"summary":         localizedName + "是一处用于验证公开浏览链路的合成地点。",
			"description":     localizedName + "展示深圳的城市气质、旅行信息与清晰的公开内容层级。本内容仅用于自动化测试。",
			"address":         "中国广东省深圳市测试大道 " + fmt.Sprint(sortOrder) + " 号",
			"seo_title":       localizedName + "｜旅迹中国",
			"seo_description": "查看" + localizedName + "的地址、开放信息与旅行参考。",
		}
		if category == poi.CategoryAttraction {
			values["best_time_to_visit"] = "春秋季清晨或傍晚"
			values["tips"] = "建议预留两小时，并以现场公告为准。"
		}
		if category == poi.CategoryMuseum {
			values["free_policy"] = "合成夹具免费开放"
			values["collection_highlights"] = "城市记忆与湾区文化专题"
		}
		for _, field := range []string{"name", "summary", "description", "address", "seo_title", "seo_description", "best_time_to_visit", "tips", "free_policy", "collection_highlights"} {
			content, exists := values[field]
			if !exists {
				continue
			}
			translations = append(translations, poi.TranslationInput{
				Locale: string(locale), FieldCode: field, Content: content,
				SourceKind: "manual", TranslationStatus: "approved", IsManuallyEdited: true,
			})
		}
		for mediaIndex := range mediaCount {
			label := "合成封面"
			if mediaIndex > 0 {
				label = fmt.Sprintf("合成画面 %d", mediaIndex)
			}
			mediaTranslations[mediaIndex] = append(mediaTranslations[mediaIndex], poi.MediaTranslationInput{
				Locale: string(locale), Title: localizedName + label, AltText: localizedName + label,
			})
		}
	}
	media := make([]poi.MediaInput, 0, mediaCount)
	for mediaIndex := range mediaCount {
		purpose := "cover"
		if mediaIndex > 0 {
			purpose = "gallery"
		}
		media = append(media, poi.MediaInput{
			MediaAssetID: fixtureMediaAssets[mediaIndex].ID,
			Purpose:      purpose,
			SortOrder:    int32(mediaIndex),
			Translations: mediaTranslations[mediaIndex],
		})
	}
	return poi.CreateDraft{
		CityID: fixtureCityID, Category: category,
		Location:       &poi.GeoPoint{Longitude: 114.0579 + float64(sortOrder)/1000, Latitude: 22.5431 + float64(sortOrder)/1000},
		SortOrder:      sortOrder,
		Translations:   translations,
		OpeningPeriods: []poi.OpeningPeriodInput{{Weekday: 1, OpensAt: timeOfDay(9, 0), ClosesAt: timeOfDay(18, 0)}},
		Media:          media,
		FacilityIDs:    []uuid.UUID{fixtureFacilityID},
	}
}

func localizedFixtureName(category poi.Category, chineseName string, locale poi.Locale) string {
	if locale == "zh" || locale == "zh-TW" {
		return chineseName
	}
	english := map[poi.Category]string{
		poi.CategoryAttraction: "Lotus Hill City Park",
		poi.CategoryRestaurant: "Nanhai Flavours",
		poi.CategoryMuseum:     "Shenzhen City Museum",
		poi.CategoryShopping:   "Coastal Culture Mall",
		poi.CategoryExperience: "Greater Bay Heritage Experience",
		poi.CategoryEmbassy:    "Travel Services Office",
	}[category]
	return english + " [" + string(locale) + "]"
}

func newFixtureMediaHandler() http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			response.Header().Set("Allow", "GET, HEAD")
			http.Error(response, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		mediaIndex := fixtureMediaIndex(request.URL.Path)
		if mediaIndex < 0 || (request.URL.RawPath != "" && request.URL.RawPath != request.URL.Path) {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Content-Type", "image/svg+xml")
		response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		response.WriteHeader(http.StatusOK)
		if request.Method == http.MethodGet {
			_, _ = response.Write([]byte(syntheticSVGFor(mediaIndex)))
		}
	})
}

func newMediaControlHandler(controller *fixtureController) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/media/", newFixtureMediaHandler())
	mux.HandleFunc("POST /__test/reset", func(response http.ResponseWriter, request *http.Request) {
		if err := controller.reset(request.Context()); err != nil {
			writeControlError(response, err)
			return
		}
		writeControlJSON(response, http.StatusOK, map[string]string{"status": "reset"})
	})
	mux.HandleFunc("POST /__test/offline/{id}", func(response http.ResponseWriter, request *http.Request) {
		id, err := uuid.Parse(request.PathValue("id"))
		if err != nil {
			http.Error(response, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		if err := controller.offline(request.Context(), id); err != nil {
			if errors.Is(err, errUnknownFixture) {
				http.NotFound(response, request)
				return
			}
			writeControlError(response, err)
			return
		}
		writeControlJSON(response, http.StatusOK, map[string]string{"status": "offline", "id": id.String()})
	})
	return mux
}

var errUnknownFixture = errors.New("unknown fixture POI")

type fixtureController struct {
	mu      sync.Mutex
	service *poi.Service
	known   map[uuid.UUID]fixtureDefinition
}

func (controller *fixtureController) reset(ctx context.Context) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	for id := range controller.known {
		current, err := controller.service.LoadDraft(ctx, id)
		if err != nil {
			return err
		}
		if current.Status == poi.StatusOnline {
			continue
		}
		if current.Status != poi.StatusOffline {
			return fmt.Errorf("fixture %s has unexpected status %s", id, current.Status)
		}
		key := fmt.Sprintf("web-poi-fixture-reset-%s-v%d", id, current.Version)
		if _, err := controller.service.Publish(ctx, fixtureActor, poi.PublishCommand{POIID: id, ExpectedVersion: current.Version, IdempotencyKey: key}); err != nil {
			return err
		}
	}
	return nil
}

func (controller *fixtureController) offline(ctx context.Context, id uuid.UUID) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if _, exists := controller.known[id]; !exists {
		return errUnknownFixture
	}
	current, err := controller.service.LoadDraft(ctx, id)
	if err != nil {
		return err
	}
	if current.Status == poi.StatusOffline {
		return nil
	}
	key := fmt.Sprintf("web-poi-fixture-offline-%s-v%d", id, current.Version)
	_, err = controller.service.Offline(ctx, fixtureActor, id, current.Version, key)
	return err
}

func fixtureDefinitionMap(definitions []fixtureDefinition) map[uuid.UUID]fixtureDefinition {
	known := make(map[uuid.UUID]fixtureDefinition, len(definitions))
	for _, definition := range definitions {
		known[definition.POIID] = definition
	}
	return known
}

func stableDefinitionIDGenerator(first uuid.UUID) poi.IDGenerator {
	counter := 0
	return func() uuid.UUID {
		counter++
		if counter == 1 {
			return first
		}
		return uuid.NewSHA1(fixtureNamespace, []byte(fmt.Sprintf("%s/%d", first, counter)))
	}
}

func fixtureRequestMetadata(ctx context.Context) poi.RequestMetadata {
	requestID, _ := middleware.RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = "web-poi-browser-fixture"
	}
	return poi.RequestMetadata{RequestID: requestID}
}

func findRepositoryRoot() (string, error) {
	directory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "db", "migrations")); err == nil {
			if _, err := os.Stat(filepath.Join(directory, "backend", "go.mod")); err == nil {
				return directory, nil
			}
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("repository root containing db/migrations and backend/go.mod was not found")
		}
		directory = parent
	}
}

func setDefaultEnvironment(key, value string) {
	if strings.TrimSpace(os.Getenv(key)) == "" {
		_ = os.Setenv(key, value)
	}
}

func normalizeServerError(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func writeControlJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeControlError(response http.ResponseWriter, err error) {
	writeControlJSON(response, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func uuidPointer(value uuid.UUID) *uuid.UUID        { return &value }
func moneyPointer(value poi.MoneyCNY) *poi.MoneyCNY { return &value }
func int16Pointer(value int16) *int16               { return &value }
func int32Pointer(value int32) *int32               { return &value }
func boolPointer(value bool) *bool                  { return &value }

func timeOfDay(hour, minute int) time.Time {
	return time.Date(2000, time.January, 1, hour, minute, 0, 0, time.UTC)
}

func buildFixtureMediaAssets() []fixtureMediaAsset {
	return []fixtureMediaAsset{
		{ID: uuid.MustParse("70000000-0000-5000-8000-000000000001"), StorageKey: "dev/synthetic/shenzhen-placeholder.svg"},
		{ID: uuid.MustParse("70000000-0000-5000-8000-000000000002"), StorageKey: "dev/synthetic/shenzhen-gallery-1.svg"},
		{ID: uuid.MustParse("70000000-0000-5000-8000-000000000003"), StorageKey: "dev/synthetic/shenzhen-gallery-2.svg"},
		{ID: uuid.MustParse("70000000-0000-5000-8000-000000000004"), StorageKey: "dev/synthetic/shenzhen-gallery-3.svg"},
		{ID: uuid.MustParse("70000000-0000-5000-8000-000000000005"), StorageKey: "dev/synthetic/shenzhen-gallery-4.svg"},
	}
}

func fixtureMediaIndex(path string) int {
	for index, asset := range fixtureMediaAssets {
		if path == "/media/"+asset.StorageKey {
			return index
		}
	}
	return -1
}

func syntheticSVGFor(index int) string {
	palettes := [][4]string{
		{"#8f1028", "#d85643", "#4d1320", "#25141a"},
		{"#183a62", "#3f7ca4", "#1c4056", "#12212d"},
		{"#17605a", "#5ba897", "#24524b", "#142d2a"},
		{"#a55b18", "#e0a24d", "#714118", "#342313"},
		{"#603268", "#a46891", "#47274f", "#28172d"},
	}
	palette := palettes[index]
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="800" viewBox="0 0 1200 800" role="img" aria-label="Travel China synthetic fixture %d" data-fixture="%d">
  <defs>
    <linearGradient id="sky" x1="0" y1="0" x2="1" y2="1"><stop stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>
    <linearGradient id="sun" x1="0" y1="0" x2="0" y2="1"><stop stop-color="#ffe7ba"/><stop offset="1" stop-color="#f8b95a"/></linearGradient>
  </defs>
  <rect width="1200" height="800" fill="url(#sky)"/>
  <circle cx="930" cy="210" r="115" fill="url(#sun)" opacity=".92"/>
  <path d="M0 620 205 455 365 565 560 360 770 540 950 395 1200 565V800H0Z" fill="%s" opacity=".55"/>
  <path d="M0 690 250 535 430 650 640 470 840 630 1020 500 1200 625V800H0Z" fill="%s" opacity=".7"/>
  <g fill="#fff" opacity=".9"><path d="M125 250h250v24H125zM210 166h80v168h-80z"/><path d="m175 166 75-70 75 70z"/></g>
  <text x="125" y="390" fill="#fff" font-family="sans-serif" font-size="66" font-weight="700">旅迹中国</text>
  <text x="128" y="445" fill="#fff" font-family="sans-serif" font-size="25" letter-spacing="5" opacity=".82">TRAVEL CHINA · SYNTHETIC VIEW %d</text>
</svg>`, index+1, index+1, palette[0], palette[1], palette[2], palette[3], index+1)
}
