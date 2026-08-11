package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublicationRepositoryPersistsReplayAndImmutableOfflineVersion(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Publication operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-publication-replay", ClientIP: netip.MustParseAddr("203.0.113.41")}
	})
	created := createCompletePublicationDraft(t, ctx, service, actor, "Replay fixture")

	command := poi.PublishCommand{POIID: created.ID, ExpectedVersion: 1, IdempotencyKey: "publish-repository-replay"}
	first, err := service.Publish(ctx, actor, command)
	if err != nil {
		t.Fatalf("first Publish: %v", err)
	}
	replayed, err := service.Publish(ctx, actor, command)
	if err != nil {
		t.Fatalf("replayed Publish: %v", err)
	}
	if replayed.ID != first.ID || replayed.PublicationNumber != 1 {
		t.Fatalf("replayed publication = %#v, want original %#v", replayed, first)
	}
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: 2, IdempotencyKey: command.IdempotencyKey}); !hasDomainCode(err, poi.CodeIdempotencyConflict) {
		t.Fatalf("same key different expected version error = %v", err)
	}

	// Working data may become incomplete while the existing online snapshot
	// remains active. Offline must copy that snapshot, not rebuild from draft.
	updated, err := service.UpdateDraft(ctx, actor, created.ID, 2, poi.UpdateDraft{
		CityID: testShenzhenID, Category: poi.CategoryRestaurant, CuisineID: idPointer(testCuisineID), SortOrder: 99,
	})
	if err != nil {
		t.Fatalf("make online working draft incomplete: %v", err)
	}
	if updated.Status != poi.StatusOnline || updated.Version != 3 {
		t.Fatalf("working draft state = %#v", updated)
	}
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: 3, IdempotencyKey: "publish-invalid-working-copy"}); err == nil {
		t.Fatal("incomplete online working data republished successfully")
	}

	firstOffline, err := service.Offline(ctx, actor, created.ID, 3, "offline-repository-replay")
	if err != nil {
		t.Fatalf("first Offline: %v", err)
	}
	replayedOffline, err := service.Offline(ctx, actor, created.ID, 3, "offline-repository-replay")
	if err != nil {
		t.Fatalf("replayed Offline: %v", err)
	}
	if !reflect.DeepEqual(firstOffline, replayedOffline) {
		t.Fatalf("offline replay differs\nfirst:  %#v\nreplay: %#v", firstOffline, replayedOffline)
	}

	rows, err := pool.Query(ctx, `
		SELECT id, publication_number, source_poi_version, publication_status,
		       idempotency_key, snapshot
		FROM content.poi_publication_versions
		WHERE poi_id=$1 ORDER BY publication_number`, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type storedPublication struct {
		id, key               string
		number, sourceVersion int64
		status                string
		snapshot              []byte
	}
	var publications []storedPublication
	for rows.Next() {
		var value storedPublication
		if err := rows.Scan(&value.id, &value.number, &value.sourceVersion, &value.status, &value.key, &value.snapshot); err != nil {
			t.Fatal(err)
		}
		publications = append(publications, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(publications) != 2 || publications[0].number != 1 || publications[0].status != "online" || publications[1].number != 2 || publications[1].status != "offline" || publications[1].sourceVersion != 3 {
		t.Fatalf("publication sequence = %#v", publications)
	}
	if string(publications[0].snapshot) != string(publications[1].snapshot) {
		t.Fatalf("offline snapshot differs from current online snapshot\nonline: %s\noffline: %s", publications[0].snapshot, publications[1].snapshot)
	}

	var status string
	var version int64
	var currentID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT status,version,current_publication_id FROM content.pois WHERE id=$1`, created.ID).Scan(&status, &version, &currentID); err != nil {
		t.Fatal(err)
	}
	if status != "offline" || version != 4 || currentID.String() != publications[1].id {
		t.Fatalf("POI lifecycle = status:%s version:%d current:%s", status, version, currentID)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 2)
	assertPublicationAuditMetadata(t, ctx, pool, created.ID)
}

func TestPublicationRepositorySerializesConcurrentPublish(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Concurrent publication operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-concurrent-publication"}
	})
	created := createCompletePublicationDraft(t, ctx, service, actor, "Concurrent fixture")

	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for _, key := range []string{"concurrent-publish-one", "concurrent-publish-two"} {
		key := key
		go func() {
			ready.Done()
			<-start
			_, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: 1, IdempotencyKey: key})
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	var successes, conflicts int
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			successes++
		case hasDomainCode(err, poi.CodeVersionConflict):
			conflicts++
		default:
			t.Fatalf("concurrent Publish error = %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent outcomes = success:%d conflict:%d", successes, conflicts)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 1)
}

func TestPublicationRepositoryConcurrentSameKeyReplaysSameResult(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Concurrent replay operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-concurrent-same-key"}
	})
	created := createCompletePublicationDraft(t, ctx, service, actor, "Concurrent same key")
	command := poi.PublishCommand{POIID: created.ID, ExpectedVersion: 1, IdempotencyKey: "same-poi-same-concurrent-key"}

	start := make(chan struct{})
	results := make(chan struct {
		publication poi.Publication
		err         error
	}, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for range 2 {
		go func() {
			ready.Done()
			<-start
			publication, err := service.Publish(ctx, actor, command)
			results <- struct {
				publication poi.Publication
				err         error
			}{publication: publication, err: err}
		}()
	}
	ready.Wait()
	close(start)
	first, second := <-results, <-results
	if first.err != nil || second.err != nil {
		t.Fatalf("same-key concurrent errors = %v / %v", first.err, second.err)
	}
	if !reflect.DeepEqual(first.publication, second.publication) {
		t.Fatalf("same-key concurrent results differ\nfirst:  %#v\nsecond: %#v", first.publication, second.publication)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 1)
}

func TestOfflineReplayReturnsOriginalResultAfterEditRepublishAndDelete(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Offline replay lifecycle operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-offline-replay-lifecycle"}
	})
	created := createCompletePublicationDraft(t, ctx, service, actor, "Offline replay lifecycle")
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: 1, IdempotencyKey: "offline-lifecycle-publish-1"}); err != nil {
		t.Fatal(err)
	}
	first, err := service.Offline(ctx, actor, created.ID, 2, "offline-lifecycle-key")
	if err != nil {
		t.Fatal(err)
	}
	mutation := created.MutationDraft()
	mutation.Location = &poi.GeoPoint{Longitude: 113.88, Latitude: 22.31}
	updated, err := service.UpdateDraft(ctx, actor, created.ID, 3, mutation)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: created.ID, ExpectedVersion: updated.Version, IdempotencyKey: "offline-lifecycle-publish-2"}); err != nil {
		t.Fatal(err)
	}
	if err := service.SoftDelete(ctx, actor, created.ID, 5); err != nil {
		t.Fatal(err)
	}

	replayed, err := service.Offline(ctx, actor, created.ID, 2, "offline-lifecycle-key")
	if err != nil {
		t.Fatalf("Offline replay after later lifecycle: %v", err)
	}
	if !reflect.DeepEqual(first, replayed) {
		t.Fatalf("offline lifecycle replay differs\nfirst:  %#v\nreplay: %#v", first, replayed)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 3)
}

func TestPublicationRepositorySerializesGlobalIdempotencyAcrossPOIs(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Concurrent global idempotency operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-concurrent-global-idempotency"}
	})
	first := createCompletePublicationDraft(t, ctx, service, actor, "Concurrent global first")
	second := createCompletePublicationDraft(t, ctx, service, actor, "Concurrent global second")

	start := make(chan struct{})
	results := make(chan struct {
		id  uuid.UUID
		err error
	}, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for _, id := range []uuid.UUID{first.ID, second.ID} {
		id := id
		go func() {
			ready.Done()
			<-start
			_, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: id, ExpectedVersion: 1, IdempotencyKey: "same-concurrent-global-key"})
			results <- struct {
				id  uuid.UUID
				err error
			}{id: id, err: err}
		}()
	}
	ready.Wait()
	close(start)
	var successID uuid.UUID
	var conflictID uuid.UUID
	for range 2 {
		result := <-results
		switch {
		case result.err == nil:
			successID = result.id
		case hasDomainCode(result.err, poi.CodeIdempotencyConflict):
			conflictID = result.id
		default:
			t.Fatalf("concurrent global key error = %v", result.err)
		}
	}
	if successID == uuid.Nil || conflictID == uuid.Nil || successID == conflictID {
		t.Fatalf("global key outcomes = success:%s conflict:%s", successID, conflictID)
	}
	assertPublicationRows(t, ctx, pool, successID, 1)
	assertPublicationRows(t, ctx, pool, conflictID, 0)
}

func TestPublicationRepositoryReadsMediaAndDictionaryReadiness(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Publication readiness operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-publication-readiness"}
	})

	mediaDraft := createCompletePublicationDraft(t, ctx, service, actor, "Media readiness")
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET publication_status='private' WHERE id=$1`, testMediaID); err != nil {
		t.Fatal(err)
	}
	_, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: mediaDraft.ID, ExpectedVersion: 1, IdempotencyKey: "media-readiness"})
	assertPublicationValidationField(t, err, "media.cover", "not_publishable")
	if _, err := pool.Exec(ctx, `UPDATE platform.media_assets SET publication_status='public' WHERE id=$1`, testMediaID); err != nil {
		t.Fatal(err)
	}

	dictionaryDraft := createCompletePublicationDraft(t, ctx, service, actor, "Dictionary readiness")
	if _, err := pool.Exec(ctx, `DELETE FROM content.dictionary_translations WHERE dictionary_kind='cuisine' AND dictionary_item_id=$1 AND locale='pt'`, testCuisineID); err != nil {
		t.Fatal(err)
	}
	_, err = service.Publish(ctx, actor, poi.PublishCommand{POIID: dictionaryDraft.ID, ExpectedVersion: 1, IdempotencyKey: "dictionary-readiness"})
	assertPublicationValidationField(t, err, "cuisineId", "translations_incomplete")
}

func TestPublicationRepositoryBindsIdempotencyKeyGlobally(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Global idempotency operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-global-idempotency"}
	})
	first := createCompletePublicationDraft(t, ctx, service, actor, "First global key fixture")
	second := createCompletePublicationDraft(t, ctx, service, actor, "Second global key fixture")
	key := "globally-bound-publication-key"
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: first.ID, ExpectedVersion: 1, IdempotencyKey: key}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: second.ID, ExpectedVersion: 1, IdempotencyKey: key}); !hasDomainCode(err, poi.CodeIdempotencyConflict) {
		t.Fatalf("second POI reused global key: %v", err)
	}
	if _, err := service.Publish(ctx, actor, poi.PublishCommand{POIID: uuid.New(), ExpectedVersion: 1, IdempotencyKey: key}); !hasDomainCode(err, poi.CodeIdempotencyConflict) {
		t.Fatalf("missing POI reused globally bound key: %v", err)
	}
	assertPublicationRows(t, ctx, pool, first.ID, 1)
	assertPublicationRows(t, ctx, pool, second.ID, 0)
}

func TestPublicationRepositoryRollsBackWhenAuditInsertFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "Publication rollback operator"}
	service := NewPOIService(pool, uuid.New, time.Now, func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "req-publication-rollback"}
	})
	created := createCompletePublicationDraft(t, ctx, service, actor, "Publication rollback fixture")

	type poiLifecycle struct {
		status               string
		version              int64
		currentPublicationID *uuid.UUID
	}
	readLifecycle := func() poiLifecycle {
		t.Helper()
		var value poiLifecycle
		if err := pool.QueryRow(ctx, `
			SELECT status,version,current_publication_id
			FROM content.pois
			WHERE id=$1`, created.ID).Scan(&value.status, &value.version, &value.currentPublicationID); err != nil {
			t.Fatal(err)
		}
		return value
	}

	before := readLifecycle()
	if before.status != "draft" || before.version != 1 || before.currentPublicationID != nil {
		t.Fatalf("initial POI lifecycle = %#v", before)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 0)

	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION platform.fail_publication_audit_test() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.action = 'poi.published' THEN
				RAISE EXCEPTION 'publication audit failure';
			END IF;
			RETURN NEW;
		END
		$$;
		CREATE TRIGGER fail_publication_audit_test
		BEFORE INSERT ON platform.audit_log
		FOR EACH ROW EXECUTE FUNCTION platform.fail_publication_audit_test()`); err != nil {
		t.Fatalf("install publication audit trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `
			DROP TRIGGER IF EXISTS fail_publication_audit_test ON platform.audit_log;
			DROP FUNCTION IF EXISTS platform.fail_publication_audit_test()`)
	})

	command := poi.PublishCommand{POIID: created.ID, ExpectedVersion: 1, IdempotencyKey: "publish-audit-rollback"}
	if _, err := service.Publish(ctx, actor, command); err == nil {
		t.Fatal("Publish succeeded despite publication audit trigger")
	}

	after := readLifecycle()
	if after.status != before.status || after.version != before.version || after.currentPublicationID != nil {
		t.Fatalf("audit failure partially committed POI lifecycle: before=%#v after=%#v", before, after)
	}
	assertPublicationRows(t, ctx, pool, created.ID, 0)
}

func createCompletePublicationDraft(t *testing.T, ctx context.Context, service *poi.Service, actor poi.Actor, label string) poi.POI {
	t.Helper()
	translations := make([]poi.TranslationInput, 0, len(poi.RequiredLocales)*5)
	mediaTranslations := make([]poi.MediaTranslationInput, 0, len(poi.RequiredLocales))
	for _, locale := range poi.RequiredLocales {
		for _, field := range []string{"name", "description", "address", "seo_title", "seo_description"} {
			translations = append(translations, poi.TranslationInput{Locale: string(locale), FieldCode: field, Content: label + " " + string(locale) + " " + field, TranslationStatus: "approved", SourceKind: "manual"})
		}
		mediaTranslations = append(mediaTranslations, poi.MediaTranslationInput{Locale: string(locale), AltText: label + " " + string(locale) + " cover"})
	}
	created, err := service.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryRestaurant,
		Location: &poi.GeoPoint{Longitude: 114.0579, Latitude: 22.5431}, CuisineID: idPointer(testCuisineID), SortOrder: 12,
		Translations: translations,
		Media:        []poi.MediaInput{{MediaAssetID: testMediaID, Purpose: "cover", SortOrder: 0, Translations: mediaTranslations}},
		FacilityIDs:  []uuid.UUID{testFacilityID},
	})
	if err != nil {
		t.Fatalf("create complete publication draft: %v", err)
	}
	return created
}

func assertPublicationRows(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID, want int) {
	t.Helper()
	var publications, statuses, audits, outbox int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_publication_versions WHERE poi_id=$1`, poiID).Scan(&publications); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_status_log WHERE poi_id=$1 AND action IN ('published','offlined')`, poiID).Scan(&statuses); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_id=$1 AND action IN ('poi.published','poi.offlined')`, poiID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox_events WHERE aggregate_id=$1 AND event_kind IN ('content.poi.published','content.poi.offlined')`, poiID).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if publications != want || statuses != want || audits != want || outbox != want {
		t.Fatalf("publication transaction rows = versions:%d status:%d audit:%d outbox:%d, want %d each", publications, statuses, audits, outbox, want)
	}
	if want > 0 {
		var payload []byte
		if err := pool.QueryRow(ctx, `SELECT payload FROM platform.outbox_events WHERE aggregate_id=$1 AND event_kind IN ('content.poi.published','content.poi.offlined') ORDER BY occurred_at DESC,id DESC LIMIT 1`, poiID).Scan(&payload); err != nil {
			t.Fatal(err)
		}
		var object map[string]any
		if err := json.Unmarshal(payload, &object); err != nil {
			t.Fatal(err)
		}
		if object["publicationId"] == nil || object["publicationNumber"] == nil || object["status"] == nil || object["schemaVersion"] == nil || object["sourcePoiVersion"] == nil {
			t.Fatalf("publication Outbox payload incomplete: %s", payload)
		}
	}
}

func assertPublicationValidationField(t *testing.T, err error, field, code string) {
	t.Helper()
	var validationErr *poi.PublicationValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error = %v, want *PublicationValidationError", err)
	}
	for _, item := range validationErr.Fields {
		if item.Field == field && item.Code == code {
			return
		}
	}
	t.Fatalf("publication fields = %#v, want %s:%s", validationErr.Fields, field, code)
}

func assertPublicationAuditMetadata(t *testing.T, ctx context.Context, pool *pgxpool.Pool, poiID uuid.UUID) {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT action,before_state,after_state,request_id,COALESCE(host(client_ip),'')
		FROM content.poi_status_log
		WHERE poi_id=$1 AND action IN ('published','offlined')
		ORDER BY occurred_at,id`, poiID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	wantActions := []string{"published", "offlined"}
	index := 0
	for rows.Next() {
		var action, requestID, clientIP string
		var beforeJSON, afterJSON []byte
		if err := rows.Scan(&action, &beforeJSON, &afterJSON, &requestID, &clientIP); err != nil {
			t.Fatal(err)
		}
		if index >= len(wantActions) || action != wantActions[index] || requestID != "req-publication-replay" || clientIP != "203.0.113.41" {
			t.Fatalf("status metadata[%d] = action:%s request:%s ip:%s", index, action, requestID, clientIP)
		}
		var before, after map[string]any
		if err := json.Unmarshal(beforeJSON, &before); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(afterJSON, &after); err != nil {
			t.Fatal(err)
		}
		if before["version"] == after["version"] || after["currentPublicationId"] == nil {
			t.Fatalf("status snapshots[%d] do not capture publication lifecycle: before=%s after=%s", index, beforeJSON, afterJSON)
		}
		index++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if index != len(wantActions) {
		t.Fatalf("publication status rows = %d, want %d", index, len(wantActions))
	}
	var audits, withIP int
	if err := pool.QueryRow(ctx, `
		SELECT count(*),count(*) FILTER (WHERE request_id='req-publication-replay' AND client_ip='203.0.113.41'::inet AND before_state IS NOT NULL AND after_state IS NOT NULL)
		FROM platform.audit_log
		WHERE object_id=$1 AND action IN ('poi.published','poi.offlined')`, poiID).Scan(&audits, &withIP); err != nil {
		t.Fatal(err)
	}
	if audits != 2 || withIP != 2 {
		t.Fatalf("publication audit metadata = rows:%d complete:%d", audits, withIP)
	}
}

func hasDomainCode(err error, code string) bool {
	var domainErr *poi.DomainError
	return errors.As(err, &domainErr) && domainErr.Code == code
}
