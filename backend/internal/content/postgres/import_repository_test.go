package postgres

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestImportRecordMapperRoundTripsControlledReviewedDataAndRedactsDecodeErrors(t *testing.T) {
	cityID, recordID, batchID := uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()
	payload, err := json.Marshal(map[string]any{
		"reviewed":        map[string]any{"cityId": cityID, "location": map[string]any{"longitude": 114.0579, "latitude": 22.5431}},
		"privateEvidence": map[string]any{"commentReferenceCount": 12},
	})
	if err != nil {
		t.Fatal(err)
	}
	periods, err := json.Marshal([]poi.OpeningPeriodInput{{Weekday: 1, OpensAt: now, ClosesAt: now.Add(8 * time.Hour)}})
	if err != nil {
		t.Fatal(err)
	}
	var price pgtype.Numeric
	if err := price.Scan("128.00"); err != nil {
		t.Fatal(err)
	}
	phone := "+8675512345678"
	row := dbgen.ContentPoiImportRecord{
		ID: pgUUID(recordID), BatchID: pgUUID(batchID), RowNumber: 1, RawPayload: payload,
		RawName: pgText("Reviewed Name"), NormalizedName: pgText("reviewed name"),
		RawAddress: pgText("Reviewed Address"), NormalizedAddress: pgText("reviewed address"),
		NormalizedPhone: pgText(phone), RawRating: pgText("4.9"), RawRanking: pgText("#1"),
		RawReviewCount: pgText("999"), ParsedPoiCategory: pgText("restaurant"),
		ParsedPriceCny: price, ParsedOpeningPeriods: periods, Status: "suggested_match", Version: 3,
	}
	record, err := importRecord(row)
	if err != nil {
		t.Fatal(err)
	}
	if record.ID != recordID || record.BatchID != batchID || record.Canonical.CityID != cityID || record.Canonical.Category != poi.CategoryRestaurant || record.Canonical.Location == nil || record.Canonical.Phone == nil || *record.Canonical.Phone != phone || record.Canonical.PriceCNY == nil || *record.Canonical.PriceCNY != 12800 || len(record.Canonical.OpeningPeriods) != 1 || record.PrivateEvidence.CommentReferenceCount != 12 {
		t.Fatalf("mapped record = %#v", record)
	}

	const privateValue = "private-cell-must-not-leak"
	row.RawPayload = []byte(`{"reviewed":{"cityId":"` + privateValue + `"}}`)
	if _, err := importRecord(row); err == nil || strings.Contains(err.Error(), privateValue) {
		t.Fatalf("controlled decode error = %v", err)
	}
}

func TestImportResolutionWithActualPOIServiceCompletesAndReplaysWithOnePoolConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	actor := poi.Actor{ID: uuid.New(), Name: "single connection operator"}
	now := time.Date(2026, time.August, 11, 6, 0, 0, 0, time.UTC)
	metadata := func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "request-single-connection", ClientIP: netip.MustParseAddr("203.0.113.61")}
	}

	fixturePOI := NewPOIService(pool, uuid.New, func() time.Time { return now }, metadata)
	linkTarget, err := fixturePOI.CreateDraft(ctx, actor, poi.CreateDraft{
		CityID: testShenzhenID, Category: poi.CategoryAttraction,
		Translations: []poi.TranslationInput{{Locale: "zh", FieldCode: "name", Content: "旧名称"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	batchID, createRecordID, linkRecordID := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,total_records,valid_records,pending_review_records,failed_records,version,created_at,updated_at)
		VALUES ($1,'k','f','3131313131313131313131313131313131313131313131313131313131313131',1,$2,'crawler_spreadsheet','unverified','UTC','v1','v1','v1','ready_for_review',3,2,2,1,1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	rawPayload, err := json.Marshal(map[string]any{"reviewed": map[string]any{"cityId": testShenzhenID}})
	if err != nil {
		t.Fatal(err)
	}
	for rowNumber, fixture := range []struct {
		id, target uuid.UUID
		status     string
		name       string
	}{
		{id: createRecordID, status: "unmatched", name: "新建景点"},
		{id: linkRecordID, target: linkTarget.ID, status: "suggested_match", name: "新名称"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records
			(id,batch_id,row_number,raw_payload,raw_name,normalized_name,normalization_version,raw_address,normalized_address,parsed_poi_category,status,version,created_at,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,'v1','测试地址','测试地址','attraction',$7,1,$8,$8)`, fixture.id, batchID, rowNumber+1, rawPayload, fixture.name, fixture.name, fixture.status, now); err != nil {
			t.Fatal(err)
		}
	}
	invalidRecordID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records
		(id,batch_id,row_number,raw_payload,raw_name,normalized_name,normalization_version,raw_address,normalized_address,status,version,created_at,updated_at)
		VALUES ($1,$2,3,$3,'坏行','坏行','v1','','','invalid',1,$4,$4)`, invalidRecordID, batchID, rawPayload, now); err != nil {
		t.Fatal(err)
	}
	if err := NewImportStore(pool).ReplaceMatches(ctx, linkRecordID, "v1", []importing.Match{{POIID: linkTarget.ID, MatcherVersion: "v1", Score: .9, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}}); err != nil {
		t.Fatal(err)
	}

	poolConfig := pool.Config().Copy()
	poolConfig.MaxConns = 1
	oneConnectionPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(oneConnectionPool.Close)
	actualPOITarget := NewPOIService(oneConnectionPool, uuid.New, func() time.Time { return now }, metadata)
	application := importing.NewService(NewImportStore(oneConnectionPool), nil, nil, actualPOITarget, uuid.New, func() time.Time { return now }, importing.WithRequestMetadataProvider(metadata))

	resolveCtx, resolveCancel := context.WithTimeout(ctx, 2*time.Second)
	defer resolveCancel()
	createCommand := importing.ResolveRecord{RecordID: createRecordID, ExpectedVersion: 1, Decision: importing.DecisionCreateDraft, IdempotencyKey: "create-single-connection"}
	created, err := application.ResolveRecord(resolveCtx, actor, createCommand)
	if err != nil {
		t.Fatalf("create resolution with MaxConns=1: %v", err)
	}
	assertImportBatchReviewProgress(t, resolveCtx, pool, batchID, "applying", 1, 0, 1)
	createReplay, err := application.ResolveRecord(resolveCtx, actor, createCommand)
	if err != nil || createReplay.LinkedPOIID == nil || created.LinkedPOIID == nil || *createReplay.LinkedPOIID != *created.LinkedPOIID {
		t.Fatalf("create replay = %#v/%v, first %#v", createReplay, err, created)
	}
	linkCommand := importing.ResolveRecord{RecordID: linkRecordID, ExpectedVersion: 1, Decision: importing.DecisionLinkExisting, TargetPOIID: &linkTarget.ID, IdempotencyKey: "link-single-connection"}
	linked, err := application.ResolveRecord(resolveCtx, actor, linkCommand)
	if err != nil || linked.LinkedPOIID == nil || *linked.LinkedPOIID != linkTarget.ID {
		t.Fatalf("link resolution with MaxConns=1 = %#v/%v", linked, err)
	}
	if _, err := application.ResolveRecord(resolveCtx, actor, linkCommand); err != nil {
		t.Fatalf("link replay: %v", err)
	}
	assertImportBatchReviewProgress(t, resolveCtx, pool, batchID, "completed", 0, 0, 1)

	var createdPOIs, resolutionAudits, fieldChanges, acceptedMatches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.pois WHERE id=$1`, *created.LinkedPOIID).Scan(&createdPOIs); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_kind='poi_import_record' AND object_id=ANY($1)`, []uuid.UUID{createRecordID, linkRecordID}).Scan(&resolutionAudits); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_import_field_changes WHERE record_id=$1`, linkRecordID).Scan(&fieldChanges); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_import_matches WHERE record_id=$1 AND poi_id=$2 AND decision='accepted'`, linkRecordID, linkTarget.ID).Scan(&acceptedMatches); err != nil {
		t.Fatal(err)
	}
	if createdPOIs != 1 || resolutionAudits != 2 || fieldChanges != 2 || acceptedMatches != 1 {
		t.Fatalf("durable side effects = POIs:%d audits:%d changes:%d accepted:%d", createdPOIs, resolutionAudits, fieldChanges, acceptedMatches)
	}
}

func assertImportBatchReviewProgress(t *testing.T, ctx context.Context, pool *pgxpool.Pool, batchID uuid.UUID, wantStatus string, wantPending, wantIgnored, wantFailed int) {
	t.Helper()
	var status string
	var pending, ignored, failed int
	if err := pool.QueryRow(ctx, `SELECT status,pending_review_records,ignored_records,failed_records FROM content.poi_import_batches WHERE id=$1`, batchID).Scan(&status, &pending, &ignored, &failed); err != nil {
		t.Fatal(err)
	}
	if status != wantStatus || pending != wantPending || ignored != wantIgnored || failed != wantFailed {
		t.Fatalf("batch review progress = %s/%d/%d/%d, want %s/%d/%d/%d", status, pending, ignored, failed, wantStatus, wantPending, wantIgnored, wantFailed)
	}
}

func TestImportRepositoryDurableClaimRejectsCompetingDecisionWhileWorkRuns(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	_, recordID := seedImportRecord(t, ctx, pool, "3232323232323232323232323232323232323232323232323232323232323232")
	actor := poi.Actor{ID: uuid.New(), Name: "first writer"}
	claimedAt := time.Now().UTC()
	createCommand := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionCreateDraft, IdempotencyKey: "first-writer"}
	entered, release := make(chan struct{}), make(chan struct{})
	type result struct {
		record importing.Record
		err    error
	}
	createDone := make(chan result, 1)
	go func() {
		record, err := store.Resolve(ctx, importing.ResolutionRequest{Command: createCommand, Actor: actor, ClaimedAt: claimedAt}, func(_ context.Context, claim importing.ResolutionClaim) (importing.ResolutionCommit, error) {
			close(entered)
			<-release
			createdPOI := uuid.New()
			resolved, err := importing.DecideRecord(claim.Record, actor, importing.DecisionCreateDraft, nil, claim.ClaimedAt)
			if err != nil {
				return importing.ResolutionCommit{}, err
			}
			resolved.LinkedPOIID = &createdPOI
			actorID := actor.ID
			return importing.ResolutionCommit{Record: resolved, ExpectedVersion: 1, Audit: platformaudit.Entry{
				ID: uuid.New(), ActorID: &actorID, ActorName: actor.Name, Action: "poi_import.record.resolved",
				ObjectKind: "poi_import_record", ObjectID: recordID, BeforeVersion: 1, AfterVersion: 2,
				BeforeState: json.RawMessage(`{"status":"suggested_match"}`), AfterState: json.RawMessage(`{"status":"create_draft"}`),
				RequestID: "first-writer", OccurredAt: time.Now().UTC(),
			}}, nil
		})
		createDone <- result{record: record, err: err}
	}()
	<-entered

	differentCommand := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionIgnore, IdempotencyKey: "losing-writer"}
	differentCtx, differentCancel := context.WithTimeout(ctx, time.Second)
	defer differentCancel()
	workCalled := false
	_, err := store.Resolve(differentCtx, importing.ResolutionRequest{Command: differentCommand, Actor: actor, ClaimedAt: claimedAt.Add(time.Second)}, func(context.Context, importing.ResolutionClaim) (importing.ResolutionCommit, error) {
		workCalled = true
		return importing.ResolutionCommit{}, nil
	})
	if !importing.HasCode(err, importing.CodeAlreadyResolved) || workCalled {
		t.Fatalf("competing decision error/work = %v/%v", err, workCalled)
	}
	close(release)
	created := <-createDone
	if created.err != nil || created.record.FinalDecision != importing.DecisionCreateDraft {
		t.Fatalf("first writer result = %#v/%v", created.record, created.err)
	}
	var audits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.audit_log WHERE object_kind='poi_import_record' AND object_id=$1`, recordID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("first writer audits = %d/%v", audits, err)
	}
}

func TestImportRepositoryBatchUpsertOutboxAndParserReplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	actor := poi.Actor{ID: uuid.New(), Name: "import test"}
	now := time.Now().UTC()
	first := importing.Batch{ID: uuid.New(), StorageKey: "poi-imports/sha256/a.xlsx", FileSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Filename: "a.xlsx", ContentType: importing.XLSXContentType, Size: 1, ParserVersion: "v1", NormalizerVersion: "v1", MatcherVersion: "v1", SourceTimezone: "Asia/Shanghai", UploadedBy: actor, CreatedAt: now}
	got, created, err := store.UpsertBatch(ctx, first, importing.ProcessRequested{BatchID: first.ID, OccurredAt: now})
	if err != nil || !created {
		t.Fatalf("first upsert = %#v/%v", created, err)
	}
	replay, created, err := store.UpsertBatch(ctx, first, importing.ProcessRequested{BatchID: first.ID, OccurredAt: now})
	if err != nil || created || replay.ID != got.ID {
		t.Fatalf("same parser replay = %#v/%v/%v", replay, created, err)
	}
	second := first
	second.ID = uuid.New()
	second.ParserVersion = "v2"
	got2, created, err := store.UpsertBatch(ctx, second, importing.ProcessRequested{BatchID: second.ID, OccurredAt: now})
	if err != nil || !created || got2.SourceBatchID == nil || *got2.SourceBatchID != got.ID {
		t.Fatalf("parser replay = %#v/%v/%v", got2, created, err)
	}
	var count int
	if err := pool.QueryRow(ctx, "select count(*) from platform.outbox_events where event_kind='poi_import.process.requested'").Scan(&count); err != nil || count != 2 {
		t.Fatalf("outbox = %d/%v", count, err)
	}
	for _, batch := range []importing.Batch{got, got2} {
		var payloadBatchID, parserVersion string
		if err := pool.QueryRow(ctx, `SELECT payload->>'batchId',payload->>'parserVersion' FROM platform.outbox_events WHERE aggregate_id=$1`, batch.ID).Scan(&payloadBatchID, &parserVersion); err != nil {
			t.Fatal(err)
		}
		if payloadBatchID != batch.ID.String() || parserVersion != batch.ParserVersion {
			t.Fatalf("outbox payload = batch:%s parser:%s, want %s/%s", payloadBatchID, parserVersion, batch.ID, batch.ParserVersion)
		}
	}
	if err := pool.QueryRow(ctx, "select count(*) from content.poi_import_batches").Scan(&count); err != nil || count != 2 {
		t.Fatalf("batches = %d/%v", count, err)
	}
}

func TestImportRepositoryBatchUpsertResolvesConcurrentInsertRace(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	now := time.Now().UTC()
	actor := poi.Actor{ID: uuid.New(), Name: "concurrent importer"}
	base := importing.Batch{StorageKey: "poi-imports/sha256/c.xlsx", FileSHA256: "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", Filename: "c.xlsx", ContentType: importing.XLSXContentType, Size: 1, ParserVersion: "v1", NormalizerVersion: "v1", MatcherVersion: "v1", SourceTimezone: "UTC", UploadedBy: actor, CreatedAt: now}

	type result struct {
		batch   importing.Batch
		created bool
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	var callers sync.WaitGroup
	for range 2 {
		callers.Add(1)
		go func() {
			defer callers.Done()
			candidate := base
			candidate.ID = uuid.New()
			<-start
			batch, created, err := store.UpsertBatch(ctx, candidate, importing.ProcessRequested{BatchID: candidate.ID, OccurredAt: now})
			results <- result{batch: batch, created: created, err: err}
		}()
	}
	close(start)
	callers.Wait()
	close(results)

	var firstID uuid.UUID
	createdCount := 0
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent UpsertBatch: %v", result.err)
		}
		if firstID == uuid.Nil {
			firstID = result.batch.ID
		} else if result.batch.ID != firstID {
			t.Fatalf("concurrent batch IDs = %s and %s", firstID, result.batch.ID)
		}
		if result.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("created results = %d, want 1", createdCount)
	}
	var batches, outbox int
	if err := pool.QueryRow(ctx, "select count(*) from content.poi_import_batches where file_sha256=$1", base.FileSHA256).Scan(&batches); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "select count(*) from platform.outbox_events where aggregate_id=$1", firstID).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if batches != 1 || outbox != 1 {
		t.Fatalf("batches/outbox = %d/%d, want 1/1", batches, outbox)
	}
}

func TestImportRepositoryGetAndListRecordsRoundTripControlledReviewedData(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	now := time.Now().UTC()
	batchID, actorID, cityID := uuid.New(), uuid.New(), uuid.New()
	_, err := pool.Exec(ctx, `insert into content.poi_import_batches
        (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,uploaded_by_id,status,version,created_at,updated_at)
        values ($1,'poi-imports/sha256/d.xlsx','d.xlsx','dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd',2,$2,'crawler_spreadsheet','unverified','Shenzhen','Asia/Shanghai','v1','v1','v1',$3,'ready_for_review',3,$4,$4)`, batchID, importing.XLSXContentType, actorID, now)
	if err != nil {
		t.Fatal(err)
	}
	phone := "+8675512345678"
	rawPayload, err := json.Marshal(map[string]any{
		"reviewed": map[string]any{
			"cityId":   cityID.String(),
			"location": map[string]any{"longitude": 114.0579, "latitude": 22.5431},
		},
		"privateEvidence": map[string]any{"commentReferenceCount": 12},
		"privateComment":  "must-never-appear-in-errors",
	})
	if err != nil {
		t.Fatal(err)
	}
	periods, err := json.Marshal([]poi.OpeningPeriodInput{{Weekday: 1, OpensAt: now, ClosesAt: now.Add(8 * time.Hour)}})
	if err != nil {
		t.Fatal(err)
	}
	recordIDs := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	for index, recordID := range recordIDs {
		status := "unmatched"
		if index == 2 {
			status = "invalid"
		}
		qualityCodes := []string{}
		if index == 0 {
			qualityCodes = []string{"missing_coordinates"}
		}
		_, err = pool.Exec(ctx, `insert into content.poi_import_records
            (id,batch_id,row_number,raw_payload,raw_name,normalized_name,normalization_version,raw_address,normalized_address,raw_phone,normalized_phone,raw_rating,raw_ranking,raw_review_count,parsed_poi_category,parsed_price_cny,parsed_opening_periods,status,version,created_at,updated_at)
			values ($1,$2,$3,$4,'Reviewed Name','reviewed name','v1','Reviewed Address','reviewed address',$5,$5,'4.9','#1','999','restaurant',128.00,$6,$7,1,$8,$8)`, recordID, batchID, index+1, rawPayload, phone, periods, status, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `update content.poi_import_records set quality_codes=$2 where id=$1`, recordID, qualityCodes); err != nil {
			t.Fatal(err)
		}
	}
	firstCandidate, secondCandidate := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `insert into content.poi_import_matches
		(id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank)
		values ($1,$2,$3,'v1',0.75,array['NAME_EXACT'],2),
		       ($4,$2,$5,'v1',0.95,array['NAME_EXACT','PHONE_EXACT'],1)`,
		uuid.New(), recordIDs[0], secondCandidate, uuid.New(), firstCandidate); err != nil {
		t.Fatal(err)
	}

	batch, err := store.GetBatch(ctx, batchID)
	if err != nil {
		t.Fatal(err)
	}
	if batch.ID != batchID || batch.Scope != "Shenzhen" || batch.UploadedBy.ID != actorID || batch.Version != 3 {
		t.Fatalf("batch round trip = %#v", batch)
	}
	record, err := store.GetRecord(ctx, recordIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	if record.Canonical.CityID != cityID || record.Canonical.Category != poi.CategoryRestaurant || record.Canonical.Name != "Reviewed Name" || record.Canonical.Phone == nil || *record.Canonical.Phone != phone || record.Canonical.PriceCNY == nil || *record.Canonical.PriceCNY != 12800 || record.Canonical.Location == nil || len(record.Canonical.OpeningPeriods) != 1 {
		t.Fatalf("record canonical round trip = %#v", record.Canonical)
	}
	if record.PrivateEvidence.ExternalRating != "4.9" || record.PrivateEvidence.ExternalRanking != "#1" || record.PrivateEvidence.ExternalReviewCount != "999" || record.PrivateEvidence.CommentReferenceCount != 12 {
		t.Fatalf("private evidence round trip = %#v", record.PrivateEvidence)
	}
	if len(record.QualityCodes) != 1 || record.QualityCodes[0] != "missing_coordinates" || len(record.Matches) != 2 || record.Matches[0].POIID != firstCandidate || record.Matches[1].POIID != secondCandidate || record.Matches[0].ReasonCodes[1] != importing.ReasonPhoneExact {
		t.Fatalf("record quality/candidates = %#v/%#v", record.QualityCodes, record.Matches)
	}
	page, err := store.ListRecords(ctx, importing.RecordQuery{BatchID: batchID, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Items[0].RowNumber != 1 || page.Items[1].RowNumber != 2 || page.Next == nil || *page.Next != recordIDs[1] {
		t.Fatalf("first page = %#v", page)
	}
	second, err := store.ListRecords(ctx, importing.RecordQuery{BatchID: batchID, Limit: 2, After: page.Next})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != recordIDs[2] || second.Next != nil {
		t.Fatalf("second page = %#v", second)
	}
	status := importing.RecordStatusInvalid
	filtered, err := store.ListRecords(ctx, importing.RecordQuery{BatchID: batchID, Status: &status, Limit: 10})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].ID != recordIDs[2] {
		t.Fatalf("filtered page = %#v/%v", filtered, err)
	}
	for _, missingID := range []uuid.UUID{uuid.New()} {
		if _, err := store.GetBatch(ctx, missingID); !importing.HasCode(err, importing.CodeNotFound) || len(err.Error()) != len(string(importing.CodeNotFound)) {
			t.Fatalf("GetBatch missing error = %v", err)
		}
		if _, err := store.GetRecord(ctx, missingID); !importing.HasCode(err, importing.CodeNotFound) || len(err.Error()) != len(string(importing.CodeNotFound)) {
			t.Fatalf("GetRecord missing error = %v", err)
		}
		if _, err := store.ListRecords(ctx, importing.RecordQuery{BatchID: missingID, Limit: 10}); !importing.HasCode(err, importing.CodeNotFound) {
			t.Fatalf("ListRecords missing batch error = %v", err)
		}
	}
}

func TestImportRepositoryReplaceCandidatesPreservesOrderAndEnforcesOneAccepted(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	_, recordID := seedImportRecord(t, ctx, pool, "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	firstPOI, secondPOI, replacementPOI := uuid.New(), uuid.New(), uuid.New()
	first := []importing.Match{
		{POIID: firstPOI, MatcherVersion: "matcher-v1", Score: .95, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact, importing.ReasonPhoneExact}, Rank: 1},
		{POIID: secondPOI, MatcherVersion: "matcher-v1", Score: .75, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 2},
	}
	if err := store.ReplaceMatches(ctx, recordID, "matcher-v1", first); err != nil {
		t.Fatalf("first ReplaceMatches: %v", err)
	}
	var gotPOIs []uuid.UUID
	var gotRanks []int
	rows, err := pool.Query(ctx, "select poi_id,candidate_rank from content.poi_import_matches where record_id=$1 and matcher_version='matcher-v1' order by candidate_rank,id", recordID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id uuid.UUID
		var rank int
		if err := rows.Scan(&id, &rank); err != nil {
			t.Fatal(err)
		}
		gotPOIs, gotRanks = append(gotPOIs, id), append(gotRanks, rank)
	}
	rows.Close()
	if len(gotPOIs) != 2 || gotPOIs[0] != firstPOI || gotPOIs[1] != secondPOI || gotRanks[0] != 1 || gotRanks[1] != 2 {
		t.Fatalf("ordered candidates = %v/%v", gotPOIs, gotRanks)
	}

	replacement := []importing.Match{{POIID: replacementPOI, MatcherVersion: "matcher-v1", Score: .60, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}}
	if err := store.ReplaceMatches(ctx, recordID, "matcher-v1", replacement); err != nil {
		t.Fatalf("replacement ReplaceMatches: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, "select count(*) from content.poi_import_matches where record_id=$1 and matcher_version='matcher-v1'", recordID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("replacement count = %d/%v", count, err)
	}
	if _, err := pool.Exec(ctx, "update content.poi_import_matches set decision='accepted',decided_by_id=$2,decided_at=now() where record_id=$1 and poi_id=$3", recordID, uuid.New(), replacementPOI); err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceMatches(ctx, recordID, "matcher-v1", first); !importing.HasCode(err, importing.CodeAlreadyResolved) {
		t.Fatalf("replace accepted candidate error = %v, want %s", err, importing.CodeAlreadyResolved)
	}
	var acceptedPOI uuid.UUID
	if err := pool.QueryRow(ctx, "select poi_id from content.poi_import_matches where record_id=$1 and decision='accepted'", recordID).Scan(&acceptedPOI); err != nil || acceptedPOI != replacementPOI {
		t.Fatalf("accepted candidate after refused replacement = %s/%v", acceptedPOI, err)
	}
	if err := store.ReplaceMatches(ctx, recordID, "matcher-v2", []importing.Match{
		{POIID: firstPOI, MatcherVersion: "matcher-v2", Score: .9, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1},
		{POIID: secondPOI, MatcherVersion: "matcher-v2", Score: .8, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 2},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "update content.poi_import_matches set decision='accepted',decided_by_id=$2,decided_at=now() where record_id=$1 and poi_id=$3", recordID, uuid.New(), firstPOI); err == nil {
		t.Fatal("accepted a second candidate, want unique-constraint failure")
	}
}

func TestImportRepositoryResolutionIsAtomicIdempotentAndCASProtected(t *testing.T) {
	var count int
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	batchID, recordID, poiID, actorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()
	raw, _ := json.Marshal(map[string]any{"cityId": uuid.New().String(), "category": "restaurant", "name": "safe"})
	_, err := pool.Exec(ctx, "insert into content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at) values ($1,'k','f','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',1,$2,'crawler_spreadsheet','unverified','UTC','v1','v1','v1','ready_for_review',1,$3,$3)", batchID, importing.XLSXContentType, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, "insert into content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at) values ($1,$2,1,$3,'v1','suggested_match',1,$4,$4)", recordID, batchID, raw, now)
	if err != nil {
		t.Fatal(err)
	}
	alternativePOI := uuid.New()
	if err := store.ReplaceMatches(ctx, recordID, "v1", []importing.Match{
		{POIID: poiID, MatcherVersion: "v1", Score: .9, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1},
		{POIID: alternativePOI, MatcherVersion: "v1", Score: .8, ReasonCodes: []importing.MatchReason{importing.ReasonAddressExact}, Rank: 2},
	}); err != nil {
		t.Fatal(err)
	}
	linked := poiID
	actor := poi.Actor{ID: actorID, Name: "operator"}
	resolved, err := importing.DecideRecord(importing.Record{ID: recordID, BatchID: batchID, Status: importing.RecordStatusSuggestedMatch, Version: 1}, actor, importing.DecisionLinkExisting, &linked, now)
	if err != nil {
		t.Fatal(err)
	}
	clientIP := netip.MustParseAddr("203.0.113.41")
	commit := importing.ResolutionCommit{Record: resolved, ExpectedVersion: 1, FieldChanges: []importing.FieldChange{{ID: uuid.New(), RecordID: recordID, POIID: poiID, FieldCode: importing.FieldPhone, CurrentValue: json.RawMessage(`"old"`), SuggestedValue: json.RawMessage(`"new"`), SuggestionVersion: 1, SourcePOIVersion: 1, Decision: importing.FieldChangePending}}, Audit: platformaudit.Entry{ID: uuid.New(), ActorID: &actorID, ActorName: "operator", Action: "poi_import.record.resolved", ObjectKind: "poi_import_record", ObjectID: recordID, BeforeVersion: 1, AfterVersion: 2, BeforeState: json.RawMessage(`{"status":"suggested_match"}`), AfterState: json.RawMessage(`{"status":"link_existing"}`), RequestID: "request-import-resolution", ClientIP: clientIP, OccurredAt: now}}
	command := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionLinkExisting, TargetPOIID: &poiID, IdempotencyKey: "resolution"}
	got, err := resolveCommit(ctx, store, command, commit)
	if err != nil || got.FinalDecision != importing.DecisionLinkExisting {
		t.Fatalf("atomic resolution = %#v/%v", got, err)
	}
	var version int64
	var decision string
	var linkedID uuid.UUID
	if err := pool.QueryRow(ctx, "select version, final_decision, linked_poi_id from content.poi_import_records where id=$1", recordID).Scan(&version, &decision, &linkedID); err != nil || version != 2 || decision != "link_existing" || linkedID != poiID {
		t.Fatalf("record=%d/%q/%s/%v", version, decision, linkedID, err)
	}
	var current, suggested []byte
	var suggestion int32
	var source int64
	if err := pool.QueryRow(ctx, "select current_value,suggested_value,suggestion_version,source_poi_version from content.poi_import_field_changes where record_id=$1", recordID).Scan(&current, &suggested, &suggestion, &source); err != nil || string(current) != `"old"` || string(suggested) != `"new"` || suggestion != 1 || source != 1 {
		t.Fatalf("change=%s/%s/%d/%d/%v", current, suggested, suggestion, source, err)
	}
	if err := pool.QueryRow(ctx, "select count(*) from platform.audit_log where object_id=$1", recordID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit=%d/%v", count, err)
	}
	var auditRequestID, auditClientIP string
	if err := pool.QueryRow(ctx, "select request_id,host(client_ip) from platform.audit_log where object_id=$1", recordID).Scan(&auditRequestID, &auditClientIP); err != nil || auditRequestID != "request-import-resolution" || auditClientIP != clientIP.String() {
		t.Fatalf("audit metadata = %q/%q/%v", auditRequestID, auditClientIP, err)
	}
	rows, err := pool.Query(ctx, "select poi_id,decision,decided_by_id,decided_at from content.poi_import_matches where record_id=$1 and matcher_version='v1' order by candidate_rank", recordID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	decisions := map[uuid.UUID]string{}
	for rows.Next() {
		var candidate, decidedBy uuid.UUID
		var decision string
		var decidedAt time.Time
		if err := rows.Scan(&candidate, &decision, &decidedBy, &decidedAt); err != nil {
			t.Fatal(err)
		}
		if decidedBy != actorID || decidedAt.IsZero() {
			t.Fatalf("candidate governance = %s/%s", decidedBy, decidedAt)
		}
		decisions[candidate] = decision
	}
	if decisions[poiID] != "accepted" || decisions[alternativePOI] != "rejected" {
		t.Fatalf("candidate decisions = %#v", decisions)
	}
	replayed, err := resolveCommit(ctx, store, command, commit)
	if err != nil || replayed.ID != recordID {
		t.Fatalf("replay=%#v/%v", replayed, err)
	}
	if err := pool.QueryRow(ctx, "select count(*) from content.poi_import_field_changes where record_id=$1", recordID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate changes=%d/%v", count, err)
	}
	different := commit
	different.Record.FinalDecision = importing.DecisionIgnore
	different.Record.LinkedPOIID = nil
	if _, err := resolveCommit(ctx, store, importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionIgnore, IdempotencyKey: "different"}, different); !importing.HasCode(err, importing.CodeAlreadyResolved) {
		t.Fatalf("different resolved outcome error = %v, want %s", err, importing.CodeAlreadyResolved)
	}
}

func TestImportRepositoryLinkManualTargetCreatesControlledAcceptedCandidate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	_, recordID := seedImportRecord(t, ctx, pool, "abababababababababababababababababababababababababababababababab")
	existingTarget, manualTarget, actorID := uuid.New(), uuid.New(), uuid.New()
	if err := store.ReplaceMatches(ctx, recordID, "v1", []importing.Match{{POIID: existingTarget, MatcherVersion: "v1", Score: .8, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	resolved, err := importing.DecideRecord(importing.Record{ID: recordID, Status: importing.RecordStatusSuggestedMatch, Version: 1}, poi.Actor{ID: actorID, Name: "operator"}, importing.DecisionLinkExisting, &manualTarget, now)
	if err != nil {
		t.Fatal(err)
	}
	commit := importing.ResolutionCommit{Record: resolved, ExpectedVersion: 1, Audit: platformaudit.Entry{ID: uuid.New(), ActorID: &actorID, ActorName: "operator", Action: "poi_import.record.resolved", ObjectKind: "poi_import_record", ObjectID: recordID, BeforeVersion: 1, AfterVersion: 2, BeforeState: json.RawMessage(`{"status":"suggested_match"}`), AfterState: json.RawMessage(`{"status":"link_existing"}`), RequestID: "manual-selection", OccurredAt: now}}
	command := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionLinkExisting, TargetPOIID: &manualTarget, IdempotencyKey: "manual-selection-key"}
	if _, err := resolveCommit(ctx, store, command, commit); err != nil {
		t.Fatal(err)
	}
	var matcherVersion, decision string
	var score float64
	var reasons []string
	var decidedBy uuid.UUID
	if err := pool.QueryRow(ctx, "select matcher_version,score,reason_codes,decision,decided_by_id from content.poi_import_matches where record_id=$1 and poi_id=$2", recordID, manualTarget).Scan(&matcherVersion, &score, &reasons, &decision, &decidedBy); err != nil {
		t.Fatal(err)
	}
	if matcherVersion != "v1" || score != 0 || len(reasons) != 1 || reasons[0] != "MANUAL_SELECTION" || decision != "accepted" || decidedBy != actorID {
		t.Fatalf("manual candidate = %q/%v/%v/%q/%s", matcherVersion, score, reasons, decision, decidedBy)
	}
	var existingDecision string
	if err := pool.QueryRow(ctx, "select decision from content.poi_import_matches where record_id=$1 and poi_id=$2", recordID, existingTarget).Scan(&existingDecision); err != nil || existingDecision != "rejected" {
		t.Fatalf("existing candidate decision = %q/%v", existingDecision, err)
	}
	if replay, err := resolveCommit(ctx, store, command, commit); err != nil || replay.ID != recordID {
		t.Fatalf("manual replay = %#v/%v", replay, err)
	}
}

func TestImportRepositoryResolutionRollsBackOnChildOrAuditFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)

	for _, test := range []struct {
		name   string
		digest string
		change importing.FieldChange
		audit  platformaudit.Entry
	}{
		{name: "invalid field change", digest: "1111111111111111111111111111111111111111111111111111111111111111", change: importing.FieldChange{FieldCode: importing.FieldRating, CurrentValue: json.RawMessage(`"old"`), SuggestedValue: json.RawMessage(`"new"`), SuggestionVersion: 1, SourcePOIVersion: 1}},
		{name: "invalid audit", digest: "2222222222222222222222222222222222222222222222222222222222222222", change: importing.FieldChange{FieldCode: importing.FieldPhone, CurrentValue: json.RawMessage(`"old"`), SuggestedValue: json.RawMessage(`"new"`), SuggestionVersion: 1, SourcePOIVersion: 1}, audit: platformaudit.Entry{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, recordID := seedImportRecord(t, ctx, pool, test.digest)
			poiID, actorID := uuid.New(), uuid.New()
			resolved, err := importing.DecideRecord(importing.Record{ID: recordID, Status: importing.RecordStatusSuggestedMatch, Version: 1}, poi.Actor{ID: actorID, Name: "operator"}, importing.DecisionLinkExisting, &poiID, time.Now().UTC())
			if err != nil {
				t.Fatal(err)
			}
			change := test.change
			change.ID, change.RecordID, change.POIID = uuid.New(), recordID, poiID
			audit := test.audit
			if audit.ID == uuid.Nil && test.name != "invalid audit" {
				audit = platformaudit.Entry{ID: uuid.New(), ActorID: &actorID, ActorName: "operator", Action: "poi_import.record.resolved", ObjectKind: "poi_import_record", ObjectID: recordID, BeforeVersion: 1, AfterVersion: 2, BeforeState: json.RawMessage(`{"status":"suggested_match"}`), AfterState: json.RawMessage(`{"status":"link_existing"}`), RequestID: uuid.NewString(), OccurredAt: time.Now().UTC()}
			}
			command := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 1, Decision: importing.DecisionLinkExisting, TargetPOIID: &poiID, IdempotencyKey: "rollback"}
			if _, err := resolveCommit(ctx, store, command, importing.ResolutionCommit{Record: resolved, ExpectedVersion: 1, FieldChanges: []importing.FieldChange{change}, Audit: audit}); err == nil {
				t.Fatal("Resolve succeeded, want child failure")
			}
			var version int64
			var status, finalDecision string
			var claimedTarget uuid.UUID
			if err := pool.QueryRow(ctx, "select version,status,final_decision,linked_poi_id from content.poi_import_records where id=$1", recordID).Scan(&version, &status, &finalDecision, &claimedTarget); err != nil {
				t.Fatal(err)
			}
			if version != 2 || status != "suggested_match" || finalDecision != "link_existing" || claimedTarget != poiID {
				t.Fatalf("durable claim after finalize failure = version:%d status:%q decision:%q target:%s", version, status, finalDecision, claimedTarget)
			}
			var children, audits, matches int
			_ = pool.QueryRow(ctx, "select count(*) from content.poi_import_field_changes where record_id=$1", recordID).Scan(&children)
			_ = pool.QueryRow(ctx, "select count(*) from platform.audit_log where object_id=$1", recordID).Scan(&audits)
			_ = pool.QueryRow(ctx, "select count(*) from content.poi_import_matches where record_id=$1", recordID).Scan(&matches)
			if children != 0 || audits != 0 || matches != 0 {
				t.Fatalf("children/audits/matches after finalize rollback = %d/%d/%d", children, audits, matches)
			}

			validChange := importing.FieldChange{ID: uuid.New(), RecordID: recordID, POIID: poiID, FieldCode: importing.FieldPhone, CurrentValue: json.RawMessage(`"old"`), SuggestedValue: json.RawMessage(`"new"`), SuggestionVersion: 1, SourcePOIVersion: 1, Decision: importing.FieldChangePending}
			validAudit := platformaudit.Entry{ID: uuid.New(), ActorID: &actorID, ActorName: "operator", Action: "poi_import.record.resolved", ObjectKind: "poi_import_record", ObjectID: recordID, BeforeVersion: 1, AfterVersion: 2, BeforeState: json.RawMessage(`{"status":"suggested_match"}`), AfterState: json.RawMessage(`{"status":"link_existing"}`), RequestID: uuid.NewString(), OccurredAt: time.Now().UTC()}
			resumed, err := resolveCommit(ctx, store, command, importing.ResolutionCommit{Record: resolved, ExpectedVersion: 1, FieldChanges: []importing.FieldChange{validChange}, Audit: validAudit})
			if err != nil || resumed.Status != importing.RecordStatusLinkExisting {
				t.Fatalf("resume durable claim = %#v/%v", resumed, err)
			}
			if err := pool.QueryRow(ctx, "select count(*) from platform.audit_log where object_id=$1", recordID).Scan(&audits); err != nil || audits != 1 {
				t.Fatalf("resumed audit count = %d/%v", audits, err)
			}
		})
	}
}

func TestImportRepositoryResolutionReturnsVersionConflictForStaleUnresolvedRecord(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewImportStore(pool)
	_, recordID := seedImportRecord(t, ctx, pool, "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	actorID := uuid.New()
	resolved, err := importing.DecideRecord(importing.Record{ID: recordID, Status: importing.RecordStatusSuggestedMatch, Version: 1}, poi.Actor{ID: actorID, Name: "operator"}, importing.DecisionIgnore, nil, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	command := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: 9, Decision: importing.DecisionIgnore, IdempotencyKey: "stale"}
	if _, err := resolveCommit(ctx, store, command, importing.ResolutionCommit{Record: resolved, ExpectedVersion: 9}); !importing.HasCode(err, importing.CodeVersionConflict) {
		t.Fatalf("stale unresolved error = %v, want %s", err, importing.CodeVersionConflict)
	}
}

func resolveCommit(ctx context.Context, store importing.Store, command importing.ResolveRecord, commit importing.ResolutionCommit) (importing.Record, error) {
	actor := poi.Actor{Name: commit.Audit.ActorName}
	if commit.Record.DecidedBy != nil {
		actor.ID = *commit.Record.DecidedBy
	}
	claimedAt := time.Now().UTC()
	if commit.Record.DecidedAt != nil {
		claimedAt = *commit.Record.DecidedAt
	}
	request := importing.ResolutionRequest{Command: command, Actor: actor, ClaimedAt: claimedAt}
	return store.Resolve(ctx, request, func(context.Context, importing.ResolutionClaim) (importing.ResolutionCommit, error) {
		return commit, nil
	})
}

func seedImportRecord(t *testing.T, ctx context.Context, pool *pgxpool.Pool, digest string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	batchID, recordID := uuid.New(), uuid.New()
	now := time.Now().UTC()
	if _, err := pool.Exec(ctx, `insert into content.poi_import_batches
        (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
        values ($1,'k','f',$2,1,$3,'crawler_spreadsheet','unverified','UTC','v1','v1','v1','ready_for_review',1,$4,$4)`, batchID, digest, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `insert into content.poi_import_records
        (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at)
        values ($1,$2,1,'{}','v1','suggested_match',1,$3,$3)`, recordID, batchID, now); err != nil {
		t.Fatal(err)
	}
	return batchID, recordID
}
