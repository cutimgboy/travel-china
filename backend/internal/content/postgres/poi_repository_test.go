package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	integrationtest "github.com/cutimgboy/travel-china/backend/tests/integration"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestGetPOIUsesOneDatabaseSnapshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Snapshot test operator"}
	writer := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "snapshot-writer"} })
	created, err := writer.CreateDraft(ctx, actor, poi.CreateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "version one"}}})
	if err != nil {
		t.Fatalf("create snapshot fixture: %v", err)
	}
	tracer := &getPOITracer{rootRead: make(chan struct{}), continueRead: make(chan struct{})}
	config, err := pgxpool.ParseConfig(pool.Config().ConnString())
	if err != nil {
		t.Fatalf("parse traced pool config: %v", err)
	}
	config.ConnConfig.Tracer = tracer
	tracedPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("create traced pool: %v", err)
	}
	defer tracedPool.Close()
	reader := NewPOIService(tracedPool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "snapshot-reader"} })
	type outcome struct {
		value poi.POI
		err   error
	}
	result := make(chan outcome, 1)
	go func() { value, err := reader.LoadDraft(ctx, created.ID); result <- outcome{value, err} }()
	select {
	case <-tracer.rootRead:
	case <-ctx.Done():
		t.Fatal("GetPOI root query was not observed")
	}
	_, err = writer.UpdateDraft(ctx, actor, created.ID, 1, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "version two"}}})
	if err != nil {
		t.Fatalf("commit version-two translation replacement: %v", err)
	}
	close(tracer.continueRead)
	select {
	case got := <-result:
		if got.err != nil {
			t.Fatalf("GetDraft: %v", got.err)
		}
		if got.value.Version != 1 || len(got.value.Translations) != 1 || got.value.Translations[0].Content != "version one" {
			t.Fatalf("aggregate crossed snapshots: %#v", got.value)
		}
	case <-ctx.Done():
		t.Fatal("GetDraft did not finish")
	}
}

type getPOITracer struct {
	rootRead     chan struct{}
	continueRead chan struct{}
	once         sync.Once
}
type getPOITraceKey struct{}

func (t *getPOITracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, getPOITraceKey{}, strings.Contains(data.SQL, "-- name: GetPOI"))
}
func (t *getPOITracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if root, _ := ctx.Value(getPOITraceKey{}).(bool); root {
		t.once.Do(func() { close(t.rootRead); <-t.continueRead })
	}
}

func TestPOIRepositoryPersistsAuditSnapshotsDatesAndRollback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Audit test operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-poi-test", ClientIP: netip.MustParseAddr("203.0.113.9")}
	})
	from := time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), PriceCNY: moneyPointer(1200), OpeningPeriods: []poi.OpeningPeriodInput{{Weekday: 1, OpensAt: timeOfDay(9, 0), ClosesAt: timeOfDay(17, 0), ValidFrom: &from, ValidUntil: &until}}, Media: []poi.MediaInput{{MediaAssetID: testMediaID, Purpose: "cover", SortOrder: 0, Translations: []poi.MediaTranslationInput{{Locale: "en", AltText: "old alt"}}}}})
	if err != nil {
		t.Fatalf("create audit fixture: %v", err)
	}
	updated, err := service.UpdateDraft(ctx, actor, created.ID, 1, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), PriceCNY: moneyPointer(2500), OpeningPeriods: []poi.OpeningPeriodInput{{Weekday: 1, OpensAt: timeOfDay(9, 0), ClosesAt: timeOfDay(17, 0), ValidFrom: &from, ValidUntil: &until}}, Media: []poi.MediaInput{{MediaAssetID: testMediaID, Purpose: "cover", SortOrder: 0, Translations: []poi.MediaTranslationInput{{Locale: "en", AltText: "new alt"}}}}})
	if err != nil {
		t.Fatalf("update audit fixture: %v", err)
	}
	for _, table := range []string{"content.poi_status_log", "platform.audit_log"} {
		var before, after []byte
		var ipEqual bool
		query := fmt.Sprintf(`SELECT before_state, after_state, client_ip = '203.0.113.9'::inet FROM %s WHERE %s=$1 AND action=$2`, table, map[bool]string{true: "poi_id", false: "object_id"}[table == "content.poi_status_log"])
		action := "updated"
		if table == "platform.audit_log" {
			action = "poi.updated"
		}
		if err := pool.QueryRow(ctx, query, created.ID, action).Scan(&before, &after, &ipEqual); err != nil {
			t.Fatalf("read %s audit row: %v", table, err)
		}
		var oldState, newState map[string]any
		if err := json.Unmarshal(before, &oldState); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(after, &newState); err != nil {
			t.Fatal(err)
		}
		if !ipEqual || snapshotPrice(oldState) != float64(1200) || snapshotPrice(newState) != float64(2500) || snapshotOpeningDate(newState) != "2026-08-10" || snapshotMediaAlt(newState) != "new alt" || snapshotString(newState, "cuisineId") != testCuisineID.String() {
			t.Fatalf("%s snapshot/IP mismatch: before=%s after=%s", table, before, after)
		}
	}
	var statusBefore, outboxBefore int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_status_log WHERE poi_id=$1`, created.ID).Scan(&statusBefore); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events WHERE aggregate_id=$1`, created.ID).Scan(&outboxBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE FUNCTION platform.fail_audit_test() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'audit failure'; END $$; CREATE TRIGGER fail_audit_test BEFORE INSERT ON platform.audit_log FOR EACH ROW EXECUTE FUNCTION platform.fail_audit_test()`); err != nil {
		t.Fatalf("install audit trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS fail_audit_test ON platform.audit_log; DROP FUNCTION IF EXISTS platform.fail_audit_test()`)
	})
	_, err = service.UpdateDraft(ctx, actor, created.ID, updated.Version, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), PriceCNY: moneyPointer(9999)})
	if err == nil {
		t.Fatal("UpdateDraft succeeded despite audit trigger")
	}
	var version int64
	var statusAfter, outboxAfter, translations int
	if err := pool.QueryRow(ctx, `SELECT version FROM content.pois WHERE id=$1`, created.ID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_status_log WHERE poi_id=$1`, created.ID).Scan(&statusAfter); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events WHERE aggregate_id=$1`, created.ID).Scan(&outboxAfter); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_media_translations WHERE poi_media_id IN (SELECT id FROM content.poi_media WHERE poi_id=$1)`, created.ID).Scan(&translations); err != nil {
		t.Fatal(err)
	}
	if version != updated.Version || statusAfter != statusBefore || outboxAfter != outboxBefore || translations != 1 {
		t.Fatalf("audit failure partially committed: version=%d status=%d/%d outbox=%d/%d translations=%d", version, statusAfter, statusBefore, outboxAfter, outboxBefore, translations)
	}
}

func TestPOIRepositoryPhoneRoundTripCandidatesAndComparableFields(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "phone-round-trip"}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "Phone test operator"}
	phone := "+86 (755) 1234-5678"
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), Phone: &phone,
		Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "Phone candidate one"}, {Locale: "zh", FieldCode: "name", Content: "Phone candidate one"}},
	})
	if err != nil {
		t.Fatalf("create phone POI: %v", err)
	}
	if created.Phone == nil || created.PhoneNormalized == nil || *created.Phone != phone || *created.PhoneNormalized != "+8675512345678" {
		t.Fatalf("created phone = (%v, %v)", created.Phone, created.PhoneNormalized)
	}

	second, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), Phone: &phone,
		Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "Phone candidate two"}},
	})
	if err != nil {
		t.Fatalf("shared phone must not be unique: %v", err)
	}
	if second.ID == created.ID {
		t.Fatal("shared-phone fixture reused POI ID")
	}

	read, err := service.LoadDraft(ctx, created.ID)
	if err != nil {
		t.Fatalf("read phone POI: %v", err)
	}
	if read.Phone == nil || read.PhoneNormalized == nil || *read.Phone != phone || *read.PhoneNormalized != "+8675512345678" {
		t.Fatalf("read phone = (%v, %v)", read.Phone, read.PhoneNormalized)
	}
	fields, err := service.CurrentComparableFields(ctx, created.ID)
	if err != nil {
		t.Fatalf("read comparable fields: %v", err)
	}
	if fields.Phone == nil || *fields.Phone != phone {
		t.Fatalf("comparable phone = %v, want %q", fields.Phone, phone)
	}
	candidates, err := service.FindCandidates(ctx, poi.CandidateQuery{CityID: testShenzhenID, NormalizedName: "name does not match", Phone: &phone, Limit: 20})
	if err != nil {
		t.Fatalf("find candidates by phone: %v", err)
	}
	if len(candidates) != 2 {
		t.Fatalf("phone candidates = %#v, want both shared-phone POIs", candidates)
	}
	for _, candidate := range candidates {
		if candidate.Phone == nil || *candidate.Phone != phone {
			t.Fatalf("candidate phone = %#v, want %q", candidate, phone)
		}
	}

	newPhone := "+1 212 555 0100"
	updated, err := service.UpdateDraft(ctx, actor, created.ID, created.Version, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), Phone: &newPhone})
	if err != nil {
		t.Fatalf("update phone: %v", err)
	}
	if updated.Phone == nil || updated.PhoneNormalized == nil || *updated.PhoneNormalized != "+12125550100" {
		t.Fatalf("updated phone = (%v, %v)", updated.Phone, updated.PhoneNormalized)
	}
	cleared, err := service.UpdateDraft(ctx, actor, created.ID, updated.Version, poi.UpdateDraft{CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID)})
	if err != nil {
		t.Fatalf("clear phone: %v", err)
	}
	if cleared.Phone != nil || cleared.PhoneNormalized != nil {
		t.Fatalf("cleared phone = (%v, %v)", cleared.Phone, cleared.PhoneNormalized)
	}
	var beforeJSON, afterJSON []byte
	if err := pool.QueryRow(ctx, `SELECT before_state, after_state FROM platform.audit_log WHERE object_id = $1 AND action = 'poi.updated' ORDER BY occurred_at DESC, id DESC LIMIT 1`, created.ID).Scan(&beforeJSON, &afterJSON); err != nil {
		t.Fatalf("read clear-phone audit: %v", err)
	}
	var before, after map[string]any
	if err := json.Unmarshal(beforeJSON, &before); err != nil {
		t.Fatalf("decode clear-phone before audit: %v", err)
	}
	if err := json.Unmarshal(afterJSON, &after); err != nil {
		t.Fatalf("decode clear-phone after audit: %v", err)
	}
	if before["phone"] != newPhone || after["phone"] != nil {
		t.Fatalf("clear-phone audit = %#v -> %#v", before["phone"], after["phone"])
	}
}

func snapshotPrice(state map[string]any) any { return state["priceCny"] }
func snapshotString(state map[string]any, key string) string {
	value, _ := state[key].(string)
	return value
}
func snapshotOpeningDate(state map[string]any) string {
	periods, _ := state["openingPeriods"].([]any)
	if len(periods) == 0 {
		return ""
	}
	period, _ := periods[0].(map[string]any)
	value, _ := period["validFrom"].(string)
	return value
}
func snapshotMediaAlt(state map[string]any) string {
	media, _ := state["media"].([]any)
	if len(media) == 0 {
		return ""
	}
	item, _ := media[0].(map[string]any)
	translations, _ := item["translations"].([]any)
	if len(translations) == 0 {
		return ""
	}
	translation, _ := translations[0].(map[string]any)
	value, _ := translation["altText"].(string)
	return value
}

func TestPOIRepositoryPersistsTheWriteModel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "repo-roundtrip"} })
	actor := poi.Actor{ID: uuid.New(), Name: "Repository test operator"}

	t.Run("create read update soft delete and exact money conversion", func(t *testing.T) {
		id, err := createAttraction(ctx, service, actor, 12_345, 90)
		if err != nil {
			t.Fatalf("create attraction: %v", err)
		}
		assertPOIRow(t, ctx, pool, id, poiRowWant{
			category: poi.CategoryAttraction, version: 1, priceFen: 12_345,
			recommendedDuration: int32Pointer(90),
		})
		read, err := service.LoadDraft(ctx, id)
		if err != nil {
			t.Fatalf("read attraction through Service: %v", err)
		}
		if read.PriceCNY == nil || *read.PriceCNY != 12_345 || read.RecommendedDurationMinutes == nil || *read.RecommendedDurationMinutes != 90 {
			t.Fatalf("Service read = price:%v duration:%v, want 12345 fen/90", read.PriceCNY, read.RecommendedDurationMinutes)
		}

		updated, err := service.UpdateDraft(ctx, actor, id, 1, poi.UpdateDraft{
			CityID: testShenzhenID, Category: poi.CategoryAttraction,
			Location: &poi.GeoPoint{Longitude: 114.07, Latitude: 22.55},
			PriceCNY: moneyPointer(20_001), RecommendedDurationMinutes: int32Pointer(120), SortOrder: 20,
		})
		if err != nil {
			t.Fatalf("update attraction: %v", err)
		}
		if updated.Version != 2 {
			t.Fatalf("updated Version = %d, want 2", updated.Version)
		}
		assertPOIRow(t, ctx, pool, id, poiRowWant{
			category: poi.CategoryAttraction, version: 2, priceFen: 20_001,
			recommendedDuration: int32Pointer(120),
		})

		_, err = service.UpdateDraft(ctx, actor, id, 1, poi.UpdateDraft{
			CityID: testShenzhenID, Category: poi.CategoryAttraction,
		})
		assertDomainCode(t, err, poi.CodeVersionConflict)

		if err := service.SoftDelete(ctx, actor, id, 2); err != nil {
			t.Fatalf("soft delete attraction: %v", err)
		}
		var status string
		var version int64
		var deleted bool
		if err := pool.QueryRow(ctx, `SELECT status, version, deleted_at IS NOT NULL FROM content.pois WHERE id=$1`, id).Scan(&status, &version, &deleted); err != nil {
			t.Fatalf("read soft-deleted attraction: %v", err)
		}
		if status != "offline" || version != 3 || !deleted {
			t.Fatalf("soft-deleted state = (%q, %d, %t), want (offline, 3, true)", status, version, deleted)
		}
	})

	t.Run("Task 14 category fields round trip through Service and Adapter", func(t *testing.T) {
		shopping, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
			CityID: testShenzhenID, Category: poi.CategoryShopping,
			ShoppingID: idPointer(testShoppingTypeID), RepresentativeBrands: []string{"Brand A", "Brand B"},
			HasDiningArea: boolPointer(true), HasParking: boolPointer(false),
		})
		if err != nil {
			t.Fatalf("create shopping POI: %v", err)
		}
		assertPOIRow(t, ctx, pool, shopping.ID, poiRowWant{
			category: poi.CategoryShopping, version: 1,
			brands: []string{"Brand A", "Brand B"}, hasDining: boolPointer(true), hasParking: boolPointer(false),
		})

		experience, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
			CityID: testShenzhenID, Category: poi.CategoryExperience,
			ExperienceID: idPointer(testExperienceCategoryID), DurationMinutes: int32Pointer(150),
		})
		if err != nil {
			t.Fatalf("create experience POI: %v", err)
		}
		assertPOIRow(t, ctx, pool, experience.ID, poiRowWant{
			category: poi.CategoryExperience, version: 1, duration: int32Pointer(150),
		})

		embassy, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
			CityID: testShenzhenID, Category: poi.CategoryEmbassy,
			Embassy: &poi.EmbassyInput{
				CountryCode: "US", MissionType: "embassy", Phone: "+86-10-0000-0000",
				EmergencyPhone: "+86-10-1111-1111", Website: "https://example.com",
				Email: "consular@example.com", ConsularHours: "09:00-12:00",
				VisaService: true, VisaAppointmentURL: "https://example.com/visa",
			},
		})
		if err != nil {
			t.Fatalf("create embassy POI: %v", err)
		}
		embassyRead, err := service.LoadDraft(ctx, embassy.ID)
		if err != nil {
			t.Fatalf("read embassy POI: %v", err)
		}
		if embassyRead.Embassy == nil || embassyRead.Embassy.CountryCode != "US" || embassyRead.Embassy.MissionType != "embassy" || !embassyRead.Embassy.VisaService {
			t.Fatalf("embassy round trip = %#v", embassyRead.Embassy)
		}
	})

	t.Run("cross-kind dictionary reference is distinguished from missing", func(t *testing.T) {
		_, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
			CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: &testFacilityID,
		})
		assertDomainCode(t, err, poi.CodeDictionaryKindMismatch)
	})

	t.Run("database failure rolls back POI and all governed side effects", func(t *testing.T) {
		rollbackActor := poi.Actor{ID: uuid.New(), Name: "Rollback test operator"}
		rollbackPOIID := uuid.New()
		failingService := NewPOIService(pool, func() uuid.UUID { return rollbackPOIID }, time.Now, func(context.Context) poi.RequestMetadata {
			return poi.RequestMetadata{RequestID: strings.Repeat("x", 201)}
		})
		_, err := failingService.CreateDraft(ctx, rollbackActor, poi.CreateDraft{CityID: testShenzhenID, Category: poi.CategoryAttraction})
		if err == nil {
			t.Fatal("CreateDraft with invalid persisted request ID succeeded, want transaction failure")
		}
		var pois, statusLogs, audits, outbox int
		if err := pool.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM content.pois WHERE id=$2),
				(SELECT count(*) FROM content.poi_status_log WHERE actor_id=$1),
				(SELECT count(*) FROM platform.audit_log WHERE actor_id=$1),
				(SELECT count(*) FROM platform.outbox_events WHERE aggregate_id=$2)`,
			rollbackActor.ID, rollbackPOIID).Scan(&pois, &statusLogs, &audits, &outbox); err != nil {
			t.Fatalf("inspect rolled-back mutation: %v", err)
		}
		if pois != 0 || statusLogs != 0 || audits != 0 || outbox != 0 {
			t.Fatalf("rolled-back rows = pois:%d status:%d audit:%d outbox:%d, want zeroes", pois, statusLogs, audits, outbox)
		}
	})

	t.Run("every successful mutation appends status audit and outbox", func(t *testing.T) {
		var pois, statusLogs, audits, outbox int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.pois`).Scan(&pois); err != nil {
			t.Fatalf("count POIs: %v", err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_status_log`).Scan(&statusLogs); err != nil {
			t.Fatalf("count status logs: %v", err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log`).Scan(&audits); err != nil {
			t.Fatalf("count audits: %v", err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events`).Scan(&outbox); err != nil {
			t.Fatalf("count outbox: %v", err)
		}
		// One POI was created, updated and deleted; three others were created.
		if pois != 4 || statusLogs != 6 || audits != 6 || outbox != 6 {
			t.Fatalf("row counts = pois:%d status:%d audit:%d outbox:%d, want 4/6/6/6", pois, statusLogs, audits, outbox)
		}
		var actions []string
		rows, err := pool.Query(ctx, `SELECT action FROM content.poi_status_log ORDER BY occurred_at, id`)
		if err != nil {
			t.Fatalf("read status history: %v", err)
		}
		defer rows.Close()
		for rows.Next() {
			var action string
			if err := rows.Scan(&action); err != nil {
				t.Fatalf("scan status history: %v", err)
			}
			actions = append(actions, action)
		}
		if len(actions) != 6 {
			t.Fatalf("append-only status history = %v, want six entries", actions)
		}
	})
}

func TestPOIRepositoryMediaRoundTripPreservesExplicitLocales(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool := migratedPOIPool(t, ctx)
	secondMediaID := insertMedia(t, ctx, pool, "second")
	secondFacilityID := insertFacility(t, ctx, pool, "second")
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "repo-relations"} })
	actor := poi.Actor{ID: uuid.New(), Name: "Relation test operator"}
	coverCropX, coverCropY := 0.125, 0.875
	galleryCropX, galleryCropY := 0.25, 0.75

	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryShopping, ShoppingID: idPointer(testShoppingTypeID),
		OpeningPeriods: []poi.OpeningPeriodInput{
			{Weekday: 1, OpensAt: timeOfDay(9, 0), ClosesAt: timeOfDay(17, 30), CrossesMidnight: false},
			{Weekday: 5, OpensAt: timeOfDay(20, 0), ClosesAt: timeOfDay(2, 0), CrossesMidnight: true},
		},
		Translations: []poi.TranslationInput{
			{Locale: "en", FieldCode: "name", Content: "Original name"},
			{Locale: "zh", FieldCode: "name", Content: "Original name"},
		},
		Media: []poi.MediaInput{
			{MediaAssetID: testMediaID, Purpose: "cover", SortOrder: 0, CropFocusX: &coverCropX, CropFocusY: &coverCropY, Translations: []poi.MediaTranslationInput{{Locale: "en", Title: "Cover title", AltText: "Cover alt text"}, {Locale: "zh", Title: "封面标题", AltText: "封面替代文本"}}},
			{MediaAssetID: secondMediaID, Purpose: "gallery", SortOrder: 0, CropFocusX: &galleryCropX, CropFocusY: &galleryCropY, Translations: []poi.MediaTranslationInput{{Locale: "zh", Title: "画廊标题", AltText: "画廊替代文本"}}},
		},
		FacilityIDs: []uuid.UUID{testFacilityID, secondFacilityID},
	})
	if err != nil {
		t.Fatalf("create POI with relations: %v", err)
	}
	assertRelationCounts(t, ctx, pool, created.ID, 2, 2, 2)
	aggregate, err := service.LoadDraft(ctx, created.ID)
	if err != nil {
		t.Fatalf("read created relation aggregate: %v", err)
	}
	if len(aggregate.Translations) != 2 || len(aggregate.OpeningPeriods) != 2 || len(aggregate.Media) != 2 || len(aggregate.Facilities) != 2 {
		t.Fatalf("created aggregate relation counts = %d/%d/%d/%d, want 2/2/2/2", len(aggregate.Translations), len(aggregate.OpeningPeriods), len(aggregate.Media), len(aggregate.Facilities))
	}
	type mediaKey struct {
		assetID uuid.UUID
		purpose string
	}
	mediaByKey := make(map[mediaKey]poi.MediaLink, len(aggregate.Media))
	for _, media := range aggregate.Media {
		mediaByKey[mediaKey{assetID: media.MediaAssetID, purpose: media.Purpose}] = media
	}
	cover, ok := mediaByKey[mediaKey{assetID: testMediaID, purpose: "cover"}]
	if !ok || cover.ID == uuid.Nil || cover.CropFocusX == nil || *cover.CropFocusX != coverCropX || cover.CropFocusY == nil || *cover.CropFocusY != coverCropY {
		t.Fatalf("cover media identity/crop round trip = %#v", cover)
	}
	if len(cover.Translations) != 2 || cover.Translations[0].Locale != "en" || cover.Translations[0].Title != "Cover title" || cover.Translations[0].AltText != "Cover alt text" || cover.Translations[1].Locale != "zh" || cover.Translations[1].Title != "封面标题" || cover.Translations[1].AltText != "封面替代文本" {
		t.Fatalf("cover translations round trip = %#v", cover.Translations)
	}
	gallery, ok := mediaByKey[mediaKey{assetID: secondMediaID, purpose: "gallery"}]
	if !ok || gallery.ID == uuid.Nil || gallery.CropFocusX == nil || *gallery.CropFocusX != galleryCropX || gallery.CropFocusY == nil || *gallery.CropFocusY != galleryCropY {
		t.Fatalf("gallery media identity/crop round trip = %#v", gallery)
	}
	if len(gallery.Translations) != 1 || gallery.Translations[0].Locale != "zh" || gallery.Translations[0].Title != "画廊标题" || gallery.Translations[0].AltText != "画廊替代文本" {
		t.Fatalf("gallery translations round trip = %#v, want only exact zh metadata", gallery.Translations)
	}
	candidates, err := service.FindCandidates(ctx, poi.CandidateQuery{CityID: testShenzhenID, NormalizedName: "Original name", Limit: 20})
	if err != nil {
		t.Fatalf("find candidates: %v", err)
	}
	if len(candidates) != 1 || candidates[0].ID != created.ID {
		t.Fatalf("same-POI multilingual candidates = %#v, want one POI", candidates)
	}

	updated, err := service.UpdateDraft(ctx, actor, created.ID, 1, poi.UpdateDraft{
		CityID: testShenzhenID, Category: poi.CategoryShopping, ShoppingID: idPointer(testShoppingTypeID),
		OpeningPeriods: []poi.OpeningPeriodInput{
			{Weekday: 2, OpensAt: timeOfDay(10, 0), ClosesAt: timeOfDay(19, 0), CrossesMidnight: false},
		},
		Translations: []poi.TranslationInput{{Locale: "en", FieldCode: "name", Content: "Replacement name"}},
		Media:        []poi.MediaInput{{MediaAssetID: secondMediaID, Purpose: "cover", SortOrder: 0, Translations: []poi.MediaTranslationInput{{Locale: "en", AltText: "Replacement alt text"}}}},
		FacilityIDs:  []uuid.UUID{secondFacilityID},
	})
	if err != nil {
		t.Fatalf("replace POI relations: %v", err)
	}
	if updated.Version != 2 {
		t.Fatalf("updated Version = %d, want 2", updated.Version)
	}
	assertRelationCounts(t, ctx, pool, created.ID, 1, 1, 1)
	aggregate, err = service.LoadDraft(ctx, created.ID)
	if err != nil {
		t.Fatalf("read replacement relation aggregate: %v", err)
	}
	if len(aggregate.Translations) != 1 || aggregate.Translations[0].Content != "Replacement name" || len(aggregate.OpeningPeriods) != 1 || aggregate.OpeningPeriods[0].Weekday != 2 || len(aggregate.Media) != 1 || len(aggregate.Facilities) != 1 {
		t.Fatalf("replacement aggregate = %#v", aggregate)
	}
	var content string
	if err := pool.QueryRow(ctx, `SELECT content FROM content.poi_translations WHERE poi_id=$1`, created.ID).Scan(&content); err != nil {
		t.Fatalf("read replacement translation: %v", err)
	}
	if content != "Replacement name" {
		t.Fatalf("replacement translation = %q", content)
	}
	var mediaID, facilityID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT media_asset_id FROM content.poi_media WHERE poi_id=$1`, created.ID).Scan(&mediaID); err != nil {
		t.Fatalf("read replacement media: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT facility_id FROM content.poi_facility_links WHERE poi_id=$1`, created.ID).Scan(&facilityID); err != nil {
		t.Fatalf("read replacement facility: %v", err)
	}
	if mediaID != secondMediaID || facilityID != secondFacilityID {
		t.Fatalf("replacement relations = (%s, %s), want (%s, %s)", mediaID, facilityID, secondMediaID, secondFacilityID)
	}
}

func TestReferenceSoftDeletionWinsWithoutCreatingANewOrphan(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "reference-lock-order"}
	})
	actor := poi.Actor{ID: uuid.New(), Name: "Lock test operator"}

	t.Run("city", func(t *testing.T) {
		cityID := insertCity(t, ctx, pool, "locking-city")

		deleter, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin city deleter: %v", err)
		}
		defer func() { _ = deleter.Rollback(context.Background()) }()
		if _, err := deleter.Exec(ctx, `UPDATE content.cities SET status='offline', deleted_at=now(), deleted_by_id=$2 WHERE id=$1`, cityID, actor.ID); err != nil {
			t.Fatalf("soft delete city: %v", err)
		}
		result := make(chan error, 1)
		go func() {
			_, err := service.CreateDraft(ctx, actor, poi.CreateDraft{CityID: cityID, Category: poi.CategoryAttraction})
			result <- err
		}()
		assertStillWaitingForReferenceLock(t, result)
		if err := deleter.Commit(ctx); err != nil {
			t.Fatalf("commit city deletion: %v", err)
		}
		assertDomainCode(t, <-result, poi.CodeReferenceDeleted)
		assertNoPOIForCity(t, ctx, pool, cityID)
	})

	t.Run("dictionary", func(t *testing.T) {
		cuisineID := insertCuisine(t, ctx, pool, "locking_cuisine")

		deleter, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin cuisine deleter: %v", err)
		}
		defer func() { _ = deleter.Rollback(context.Background()) }()
		if _, err := deleter.Exec(ctx, `UPDATE content.poi_cuisines SET status='inactive', updated_at=now() WHERE id=$1`, cuisineID); err != nil {
			t.Fatalf("deactivate cuisine: %v", err)
		}
		result := make(chan error, 1)
		go func() {
			_, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
				CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: &cuisineID,
			})
			result <- err
		}()
		assertStillWaitingForReferenceLock(t, result)
		if err := deleter.Commit(ctx); err != nil {
			t.Fatalf("commit cuisine deactivation: %v", err)
		}
		assertDomainCode(t, <-result, poi.CodeDictionaryInactive)
		assertNoPOIWithCuisine(t, ctx, pool, cuisineID)
	})

	t.Run("media", func(t *testing.T) {
		mediaID := insertMedia(t, ctx, pool, "locking")
		created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
			CityID: testShenzhenID, Category: poi.CategoryShopping, ShoppingID: idPointer(testShoppingTypeID),
		})
		if err != nil {
			t.Fatalf("create media test POI: %v", err)
		}

		deleter, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin media deleter: %v", err)
		}
		defer func() { _ = deleter.Rollback(context.Background()) }()
		if _, err := deleter.Exec(ctx, `UPDATE platform.media_assets SET deleted_at=now(), deleted_by_id=$2 WHERE id=$1`, mediaID, actor.ID); err != nil {
			t.Fatalf("soft delete media: %v", err)
		}
		result := make(chan error, 1)
		go func() {
			_, err := service.UpdateDraft(ctx, actor, created.ID, 1, poi.UpdateDraft{
				CityID: testShenzhenID, Category: poi.CategoryShopping, ShoppingID: idPointer(testShoppingTypeID),
				Media: []poi.MediaInput{{MediaAssetID: mediaID, Purpose: "cover", SortOrder: 0}},
			})
			result <- err
		}()
		assertStillWaitingForReferenceLock(t, result)
		if err := deleter.Commit(ctx); err != nil {
			t.Fatalf("commit media deletion: %v", err)
		}
		assertDomainCode(t, <-result, poi.CodeReferenceDeleted)
		assertNoMediaOrVersionChange(t, ctx, pool, created.ID)
	})
}

func TestReferenceGuardRejectsDeletionAfterRelationshipCommit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool := migratedPOIPool(t, ctx)
	mediaID := insertMedia(t, ctx, pool, "guarded")
	cuisineID := insertCuisine(t, ctx, pool, "guarded_cuisine")
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata { return poi.RequestMetadata{RequestID: "reverse-lock-order"} })
	actor := poi.Actor{ID: uuid.New(), Name: "Reverse lock operator"}

	if _, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: &cuisineID,
	}); err != nil {
		t.Fatalf("commit city/dictionary relationship first: %v", err)
	}
	if _, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryShopping, ShoppingID: &testShoppingTypeID,
		Media: []poi.MediaInput{{MediaAssetID: mediaID, Purpose: "cover", SortOrder: 0}},
	}); err != nil {
		t.Fatalf("commit media relationship first: %v", err)
	}

	for _, tt := range []struct {
		name  string
		guard func(context.Context, *ReferenceUsageGuard) error
	}{
		{name: "city", guard: func(ctx context.Context, guard *ReferenceUsageGuard) error {
			return guard.EnsureCityUnused(ctx, testShenzhenID)
		}},
		{name: "dictionary", guard: func(ctx context.Context, guard *ReferenceUsageGuard) error {
			return guard.EnsureDictionaryUnused(ctx, poi.DictionaryCuisine, cuisineID)
		}},
		{name: "media", guard: func(ctx context.Context, guard *ReferenceUsageGuard) error {
			return guard.EnsureMediaUnused(ctx, mediaID)
		}},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("begin guarded deletion: %v", err)
			}
			defer func() { _ = tx.Rollback(context.Background()) }()
			guard := NewReferenceUsageGuard(tx)
			assertDomainCode(t, tt.guard(ctx, guard), poi.CodeReferenceInUse)
		})
	}
}

var (
	testShenzhenID           = uuid.MustParse("60000000-0000-5000-8000-000000000001")
	testMediaID              = uuid.MustParse("70000000-0000-5000-8000-000000000001")
	testCuisineID            = uuid.MustParse("2f000000-0000-5000-8000-000000000001")
	testShoppingTypeID       = uuid.MustParse("3f000000-0000-5000-8000-000000000001")
	testExperienceCategoryID = uuid.MustParse("4f000000-0000-5000-8000-000000000001")
	testFacilityID           = uuid.MustParse("5f000000-0000-5000-8000-000000000001")
)

type poiRowWant struct {
	category            poi.Category
	version             int64
	priceFen            poi.MoneyCNY
	recommendedDuration *int32
	brands              []string
	hasDining           *bool
	hasParking          *bool
	duration            *int32
}

func createAttraction(ctx context.Context, service *poi.Service, actor poi.Actor, price poi.MoneyCNY, duration int32) (uuid.UUID, error) {
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryAttraction,
		Location: &poi.GeoPoint{Longitude: 114.0579, Latitude: 22.5431},
		PriceCNY: &price, RecommendedDurationMinutes: &duration, SortOrder: 10,
	})
	return created.ID, err
}

func assertPOIRow(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, want poiRowWant) {
	t.Helper()
	var category string
	var version int64
	var priceText *string
	var recommended, duration *int32
	var brands []string
	var dining, parking *bool
	if err := pool.QueryRow(ctx, `
		SELECT poi_category, version, price_cny::text, recommended_duration_minutes,
		       representative_brands, has_dining_area, has_parking, duration_minutes
		FROM content.pois WHERE id=$1`, id).Scan(&category, &version, &priceText, &recommended, &brands, &dining, &parking, &duration); err != nil {
		t.Fatalf("read POI %s: %v", id, err)
	}
	wantPrice := ""
	if want.priceFen != 0 {
		wantPrice = moneyText(want.priceFen)
	}
	if category != string(want.category) || version != want.version || valueOrEmpty(priceText) != wantPrice ||
		!equalInt32(recommended, want.recommendedDuration) || !equalStrings(brands, want.brands) ||
		!equalBool(dining, want.hasDining) || !equalBool(parking, want.hasParking) || !equalInt32(duration, want.duration) {
		t.Fatalf("POI row = category:%s version:%d price:%v recommended:%v brands:%v dining:%v parking:%v duration:%v; want %#v",
			category, version, priceText, recommended, brands, dining, parking, duration, want)
	}
}

func migratedPOIPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	postgres := integrationtest.StartPostgres(ctx, t)
	db, err := sql.Open("pgx", postgres.DSN)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}
	if err := goose.UpContext(ctx, db, repositoryPath(t, "db", "migrations")); err != nil {
		t.Fatalf("migrate repository database: %v", err)
	}
	seed, err := os.ReadFile(repositoryPath(t, "db", "seeds", "dev", "00001_shenzhen_and_media.sql"))
	if err != nil {
		t.Fatalf("read development seed: %v", err)
	}
	if _, err := postgres.Pool.Exec(ctx, string(seed)); err != nil {
		t.Fatalf("apply development seed: %v", err)
	}
	return postgres.Pool
}

func repositoryPath(t *testing.T, elements ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve repository test file")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
	return filepath.Join(append([]string{root}, elements...)...)
}

func insertCity(t *testing.T, ctx context.Context, pool *pgxpool.Pool, code string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.cities (id,code,country_code,timezone,status,version) VALUES ($1,$2,'CN','Asia/Shanghai','draft',1)`, id, code); err != nil {
		t.Fatalf("insert city: %v", err)
	}
	return id
}

func insertCuisine(t *testing.T, ctx context.Context, pool *pgxpool.Pool, code string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_cuisines (id,code,status) VALUES ($1,$2,'active')`, id, code); err != nil {
		t.Fatalf("insert cuisine: %v", err)
	}
	return id
}

func insertMedia(t *testing.T, ctx context.Context, pool *pgxpool.Pool, suffix string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO platform.media_assets
		(id,storage_key,mime_type,byte_size,sha256,rights_status,publication_status,processing_status,version)
		VALUES ($1,$2,'image/png',1,$3,'pending','private','ready',1)`, id, "test/"+suffix, repeatedSHA(suffix)); err != nil {
		t.Fatalf("insert media: %v", err)
	}
	return id
}

func insertFacility(t *testing.T, ctx context.Context, pool *pgxpool.Pool, suffix string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_facilities (id,code,status) VALUES ($1,$2,'active')`, id, "facility_"+suffix); err != nil {
		t.Fatalf("insert facility: %v", err)
	}
	return id
}

func assertRelationCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, translations, media, facilities int) {
	t.Helper()
	var gotTranslations, gotMedia, gotFacilities int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_translations WHERE poi_id=$1`, poiID).Scan(&gotTranslations); err != nil {
		t.Fatalf("count translations: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_media WHERE poi_id=$1`, poiID).Scan(&gotMedia); err != nil {
		t.Fatalf("count media: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_facility_links WHERE poi_id=$1`, poiID).Scan(&gotFacilities); err != nil {
		t.Fatalf("count facilities: %v", err)
	}
	if gotTranslations != translations || gotMedia != media || gotFacilities != facilities {
		t.Fatalf("relation counts = (%d,%d,%d), want (%d,%d,%d)", gotTranslations, gotMedia, gotFacilities, translations, media, facilities)
	}
}

func assertStillWaitingForReferenceLock(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		t.Fatalf("relationship write returned before reference deletion committed: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
}

func assertNoPOIForCity(t *testing.T, ctx context.Context, pool *pgxpool.Pool, cityID uuid.UUID) {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.pois WHERE city_id=$1`, cityID).Scan(&count); err != nil {
		t.Fatalf("count city POIs: %v", err)
	}
	if count != 0 {
		t.Fatalf("new POIs for deleted city = %d, want 0", count)
	}
}

func assertNoPOIWithCuisine(t *testing.T, ctx context.Context, pool *pgxpool.Pool, cuisineID uuid.UUID) {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.pois WHERE cuisine_id=$1`, cuisineID).Scan(&count); err != nil {
		t.Fatalf("count cuisine POIs: %v", err)
	}
	if count != 0 {
		t.Fatalf("new POIs for inactive cuisine = %d, want 0", count)
	}
}

func assertNoMediaOrVersionChange(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID) {
	t.Helper()
	var links int
	var version int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_media WHERE poi_id=$1`, poiID).Scan(&links); err != nil {
		t.Fatalf("count media links: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT version FROM content.pois WHERE id=$1`, poiID).Scan(&version); err != nil {
		t.Fatalf("read POI version: %v", err)
	}
	if links != 0 || version != 1 {
		t.Fatalf("media links/version = %d/%d, want 0/1", links, version)
	}
}

func assertDomainCode(t *testing.T, err error, code string) {
	t.Helper()
	var domainErr *poi.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != code {
		t.Fatalf("error = %v, want DomainError code %s", err, code)
	}
}

func moneyPointer(value poi.MoneyCNY) *poi.MoneyCNY { return &value }
func int32Pointer(value int32) *int32               { return &value }
func boolPointer(value bool) *bool                  { return &value }
func idPointer(value uuid.UUID) *uuid.UUID          { return &value }
func timeOfDay(hour, minute int) time.Time {
	return time.Date(2000, time.January, 1, hour, minute, 0, 0, time.UTC)
}

func repeatedSHA(suffix string) string {
	base := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if suffix == "" {
		return base
	}
	return base[:63] + string("0123456789abcdef"[len(suffix)%16])
}

func moneyText(fen poi.MoneyCNY) string {
	return fmt.Sprintf("%d.%02d", fen/100, fen%100)
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func equalInt32(left, right *int32) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && *left == *right)
}

func equalBool(left, right *bool) bool {
	return (left == nil && right == nil) || (left != nil && right != nil && *left == *right)
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
