package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestImportProcessingStoreAtomicallyPersistsPreparedRecordsAndMatches(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID, candidateID := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'poi-imports/synthetic.xlsx','synthetic.xlsx','9191919191919191919191919191919191919191919191919191919191919191',100,$2,'crawler_spreadsheet','unverified','shenzhen/food/seafood','Asia/Shanghai','v1','v1','v1','uploaded',1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	insertRunningImportJob(t, ctx, pool, jobID, batchID, 1, "worker-a", now)
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'restaurant','draft',1,$3,$3)`, candidateID, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	store := NewImportProcessingStore(pool)
	attempt := importing.ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-a"}
	claim, proceed, err := store.ClaimProcess(ctx, batchID, attempt, now.Add(time.Second))
	if err != nil || !proceed || claim.CityID != testShenzhenID {
		t.Fatalf("claim = %#v, %v, %v", claim, proceed, err)
	}
	parsed := importing.ParsedWorkbook{
		ParserVersion: importing.SchemaVersionV1, NormalizerVersion: importing.NormalizerVersionV1, CommentReferenceCount: 12,
		Records: []importing.ParsedRecord{{
			RowNumber:    2,
			Raw:          importing.RawEvidence{SourceRecordID: "synthetic-1", City: "深圳市", MainCategory: "美食", Subcategory: "海鲜河鲜", Name: "合成海鲜店", Address: "合成路1号", Phone: "0755-12345678", Rating: "4.8", Rank: "合成榜", ReviewCount: "12"},
			Candidate:    importing.Candidate{Name: "合成海鲜店", NormalizedName: "合成海鲜店", Address: "合成路1号", NormalizedAddress: "合成路1号", PoiCategory: "restaurant", ExploreCategory: "food", ExploreSubcategory: "seafood", OpeningPeriods: []importing.OpeningPeriod{{WeekdayScope: "all", Start: "18:00", End: "02:00", ClosesNextDay: true, Order: 1}}},
			QualityCodes: []importing.QualityCode{importing.QualityMissingCoordinates, importing.QualityMissingMedia}, CommentReferenceCount: 12,
		}},
	}
	prepared := importing.PreparedImport{Parsed: parsed, Records: []importing.PreparedRecord{{Source: parsed.Records[0], Record: importing.Record{
		ID: importProcessingRecordID(batchID, 2), BatchID: batchID, RowNumber: 2, Status: importing.RecordStatusSuggestedMatch, Version: 1,
		Canonical: importing.ReviewedFields{CityID: testShenzhenID, NormalizedName: "合成海鲜店"},
		Matches:   []importing.Match{{POIID: candidateID, MatcherVersion: "v1", Score: .6, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}},
	}}}}
	if err := store.CommitProcess(ctx, batchID, attempt, prepared, now.Add(3*time.Second)); err != nil {
		t.Fatalf("current job commit: %v", err)
	}
	if err := store.CommitProcess(ctx, batchID, attempt, prepared, now.Add(4*time.Second)); err != nil {
		t.Fatalf("same terminal attempt replay: %v", err)
	}

	var status string
	var total, valid, pending, rows int
	var persistedJob uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT status,total_records,valid_records,pending_review_records,job_id FROM content.poi_import_batches WHERE id=$1`, batchID).Scan(&status, &total, &valid, &pending, &persistedJob); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_import_records WHERE batch_id=$1`, batchID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "ready_for_review" || total != 1 || valid != 1 || pending != 1 || rows != 1 || persistedJob != jobID {
		t.Fatalf("batch result = status:%s total:%d valid:%d pending:%d rows:%d job:%s", status, total, valid, pending, rows, persistedJob)
	}
	var rawPayload json.RawMessage
	var rawName, normalizedName, category, explore, subcategory string
	var openingPeriods int
	var quality []string
	if err := pool.QueryRow(ctx, `SELECT raw_payload,raw_name,normalized_name,parsed_poi_category,parsed_explore_category,parsed_explore_subcategory,jsonb_array_length(parsed_opening_periods),quality_codes FROM content.poi_import_records WHERE batch_id=$1 AND row_number=2`, batchID).Scan(&rawPayload, &rawName, &normalizedName, &category, &explore, &subcategory, &openingPeriods, &quality); err != nil {
		t.Fatal(err)
	}
	if rawName != "合成海鲜店" || normalizedName != "合成海鲜店" || category != "restaurant" || explore != "food" || subcategory != "seafood" || openingPeriods != 7 || len(quality) != 2 || !json.Valid(rawPayload) {
		t.Fatalf("record result = raw:%s normalized:%s category:%s/%s/%s periods:%d quality:%v payload:%s", rawName, normalizedName, category, explore, subcategory, openingPeriods, quality, rawPayload)
	}
	var matchPOI uuid.UUID
	var matchRank int
	var matchReasons []string
	if err := pool.QueryRow(ctx, `SELECT poi_id,candidate_rank,reason_codes FROM content.poi_import_matches WHERE record_id=$1`, prepared.Records[0].Record.ID).Scan(&matchPOI, &matchRank, &matchReasons); err != nil || matchPOI != candidateID || matchRank != 1 || len(matchReasons) != 1 || matchReasons[0] != "NAME_EXACT" {
		t.Fatalf("persisted match = %s/%d/%v, %v", matchPOI, matchRank, matchReasons, err)
	}
	if _, proceed, err := store.ClaimProcess(ctx, batchID, attempt, now.Add(5*time.Second)); err != nil || proceed {
		t.Fatalf("completed replay claim = %v, %v; want false, nil", proceed, err)
	}
}

func TestImportProcessingStoreFencesReclaimedAttemptForSameJobID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'poi-imports/fenced.xlsx','fenced.xlsx','9393939393939393939393939393939393939393939393939393939393939393',100,$2,'crawler_spreadsheet','unverified','shenzhen/food/seafood','Asia/Shanghai','v1','v1','v1','uploaded',1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs
		(id,kind,dedupe_key,payload,status,attempts,max_attempts,available_at,lease_owner,lease_expires_at,created_at,updated_at)
		VALUES ($1,'poi_import.process',$2,$3,'running',1,5,$4,'worker-a',$5,$4,$4)`, jobID, batchID.String()+":v1", `{"batchId":"`+batchID.String()+`"}`, now, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	store := NewImportProcessingStore(pool)
	first := importing.ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-a"}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET kind='reference.reconcile' WHERE id=$1`, jobID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ClaimProcess(ctx, batchID, first, now.Add(time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("wrong-kind attempt claim error = %v, want state conflict", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET kind='poi_import.process',dedupe_key='wrong-batch:v1' WHERE id=$1`, jobID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ClaimProcess(ctx, batchID, first, now.Add(time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("wrong-dedupe attempt claim error = %v, want state conflict", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET dedupe_key=$2 WHERE id=$1`, jobID, batchID.String()+":v1"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET payload='{}' WHERE id=$1`, jobID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ClaimProcess(ctx, batchID, first, now.Add(time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("missing payload identity attempt claim error = %v, want state conflict", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET payload=$2 WHERE id=$1`, jobID, `{"batchId":"`+batchID.String()+`"}`); err != nil {
		t.Fatal(err)
	}
	if _, proceed, err := store.ClaimProcess(ctx, batchID, first, now.Add(time.Second)); err != nil || !proceed {
		t.Fatalf("first attempt claim = %v, %v", proceed, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET attempts=2,lease_owner='worker-b',lease_expires_at=$2,updated_at=$3 WHERE id=$1`, jobID, now.Add(2*time.Minute), now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	second := importing.ProcessAttempt{JobID: jobID, Attempt: 2, LeaseOwner: "worker-b"}
	if _, proceed, err := store.ClaimProcess(ctx, batchID, second, now.Add(3*time.Second)); err != nil || !proceed {
		t.Fatalf("reclaimed attempt claim = %v, %v", proceed, err)
	}
	prepared := importing.PreparedImport{Parsed: importing.ParsedWorkbook{ParserVersion: "v1", NormalizerVersion: "v1"}}
	if err := store.CommitProcess(ctx, batchID, first, prepared, now.Add(4*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("stale attempt commit error = %v, want state conflict", err)
	}
	if err := store.FailProcess(ctx, batchID, first, "STALE_FAILURE", now.Add(4*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("stale attempt failure error = %v, want state conflict", err)
	}
	if err := store.CommitProcess(ctx, batchID, second, prepared, now.Add(5*time.Second)); err != nil {
		t.Fatalf("current attempt commit: %v", err)
	}
	if err := store.CommitProcess(ctx, batchID, second, prepared, now.Add(6*time.Second)); err != nil {
		t.Fatalf("same terminal attempt replay: %v", err)
	}
}

func TestImportProcessingStoreLocksAndRevalidatesMatchCandidates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	store := NewImportProcessingStore(pool)

	t.Run("waits for concurrent soft delete then rolls back the whole import", func(t *testing.T) {
		batchID, candidateID, attempt, prepared := setupPreparedImportMatch(t, ctx, pool, now, "soft-delete")
		deleter, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		deletingActor := uuid.New()
		if _, err := deleter.Exec(ctx, `UPDATE content.pois SET status='offline',deleted_by_id=$2,deleted_at=$3,updated_at=$3 WHERE id=$1`, candidateID, deletingActor, now.Add(2*time.Second)); err != nil {
			_ = deleter.Rollback(context.Background())
			t.Fatal(err)
		}
		commitDone := make(chan error, 1)
		go func() { commitDone <- store.CommitProcess(ctx, batchID, attempt, prepared, now.Add(3*time.Second)) }()
		select {
		case err := <-commitDone:
			_ = deleter.Rollback(context.Background())
			t.Fatalf("CommitProcess returned before concurrent soft delete resolved: %v", err)
		case <-time.After(150 * time.Millisecond):
		}
		if err := deleter.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-commitDone; !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("commit after candidate soft delete = %v, want state conflict", err)
		}
		assertImportCommitRolledBack(t, ctx, pool, batchID)
	})

	t.Run("rejects candidate moved to another city", func(t *testing.T) {
		batchID, candidateID, attempt, prepared := setupPreparedImportMatch(t, ctx, pool, now.Add(time.Minute), "moved-city")
		otherCityID := uuid.New()
		if _, err := pool.Exec(ctx, `INSERT INTO content.cities (id,code,country_code,timezone,status,version,created_at,updated_at) VALUES ($1,$2,'CN','Asia/Shanghai','online',1,$3,$3)`, otherCityID, "other_"+strings.ReplaceAll(otherCityID.String(), "-", ""), now); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `UPDATE content.pois SET city_id=$2,updated_at=$3 WHERE id=$1`, candidateID, otherCityID, now.Add(2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		if err := store.CommitProcess(ctx, batchID, attempt, prepared, now.Add(3*time.Minute)); !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("commit after candidate moved city = %v, want state conflict", err)
		}
		assertImportCommitRolledBack(t, ctx, pool, batchID)
	})
}

// This catches CommitProcess holding the Job row lock during record writes:
// that lock blocks the runner heartbeat until the lease operation times out.
func TestImportProcessingCommitAllowsHeartbeatAndFencesReclaimBeforeExposure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	const advisoryKey int64 = 920260811
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION content.pause_import_commit_test() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN PERFORM pg_advisory_xact_lock(%d); RETURN NEW; END $$;
		CREATE TRIGGER pause_import_commit_test BEFORE INSERT ON content.poi_import_records
		FOR EACH ROW EXECUTE FUNCTION content.pause_import_commit_test()`, advisoryKey)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `
			DROP TRIGGER IF EXISTS pause_import_commit_test ON content.poi_import_records;
			DROP FUNCTION IF EXISTS content.pause_import_commit_test()`)
	})

	blockCommit := func(t *testing.T, batchID uuid.UUID, attempt importing.ProcessAttempt, prepared importing.PreparedImport, commitAt time.Time) (pgx.Tx, <-chan error) {
		t.Helper()
		blocker, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := blocker.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryKey); err != nil {
			_ = blocker.Rollback(context.Background())
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			done <- NewImportProcessingStore(pool).CommitProcess(ctx, batchID, attempt, prepared, commitAt)
		}()
		select {
		case err := <-done:
			_ = blocker.Rollback(context.Background())
			t.Fatalf("CommitProcess did not pause in the production record write: %v", err)
		case <-time.After(100 * time.Millisecond):
		}
		return blocker, done
	}

	t.Run("heartbeat renews while record writes are paused", func(t *testing.T) {
		batchID, _, attempt, prepared := setupPreparedImportMatch(t, ctx, pool, now, "heartbeat-write")
		blocker, commitDone := blockCommit(t, batchID, attempt, prepared, now.Add(2*time.Second))
		renewCtx, renewCancel := context.WithTimeout(ctx, 250*time.Millisecond)
		renewed, renewErr := jobspostgres.NewStore(pool).Renew(renewCtx, attempt.JobID, attempt.LeaseOwner, now.Add(3*time.Second), time.Minute)
		renewCancel()
		if renewErr != nil || !renewed {
			_ = blocker.Rollback(context.Background())
			<-commitDone
			t.Fatalf("heartbeat during production commit = %v, %v; want true, nil", renewed, renewErr)
		}
		if err := blocker.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-commitDone; err != nil {
			t.Fatalf("commit after heartbeat: %v", err)
		}
	})

	t.Run("reclaim before final Job lock rolls back hidden records", func(t *testing.T) {
		batchID, _, attempt, prepared := setupPreparedImportMatch(t, ctx, pool, now.Add(time.Minute), "reclaim-write")
		blocker, commitDone := blockCommit(t, batchID, attempt, prepared, now.Add(time.Minute+2*time.Second))
		reclaimCtx, reclaimCancel := context.WithTimeout(ctx, 250*time.Millisecond)
		_, reclaimErr := pool.Exec(reclaimCtx, `UPDATE platform.jobs
			SET attempts=2,lease_owner='worker-b',lease_expires_at=$2,updated_at=$3
			WHERE id=$1`, attempt.JobID, now.Add(3*time.Minute), now.Add(time.Minute+3*time.Second))
		reclaimCancel()
		if reclaimErr != nil {
			_ = blocker.Rollback(context.Background())
			<-commitDone
			t.Fatalf("reclaim blocked behind long CommitProcess Job lock: %v", reclaimErr)
		}
		if err := blocker.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-commitDone; !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("stale commit after reclaim = %v, want state conflict", err)
		}
		assertImportCommitRolledBack(t, ctx, pool, batchID)
	})

	t.Run("expired lease before final Job lock rolls back hidden records", func(t *testing.T) {
		batchID, _, attempt, prepared := setupPreparedImportMatch(t, ctx, pool, now.Add(2*time.Minute), "expired-write")
		blocker, commitDone := blockCommit(t, batchID, attempt, prepared, now.Add(2*time.Minute+2*time.Second))
		if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET lease_expires_at=$2,updated_at=$3 WHERE id=$1`, attempt.JobID, time.Now().UTC().Add(-time.Second), now.Add(2*time.Minute+3*time.Second)); err != nil {
			_ = blocker.Rollback(context.Background())
			<-commitDone
			t.Fatal(err)
		}
		if err := blocker.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-commitDone; !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("commit after lease expiry = %v, want state conflict", err)
		}
		assertImportCommitRolledBack(t, ctx, pool, batchID)
	})
}

func TestImportProcessingStoreMarksOnlyCurrentJobFailed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'k','f','9292929292929292929292929292929292929292929292929292929292929292',1,$2,'crawler_spreadsheet','unverified','shenzhen/food/seafood','UTC','v1','v1','v1','uploaded',1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	insertRunningImportJob(t, ctx, pool, jobID, batchID, 1, "worker-a", now)
	store := NewImportProcessingStore(pool)
	attempt := importing.ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-a"}
	if _, proceed, err := store.ClaimProcess(ctx, batchID, attempt, now.Add(time.Second)); err != nil || !proceed {
		t.Fatalf("claim = %v, %v", proceed, err)
	}
	if err := store.FailProcess(ctx, batchID, importing.ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-b"}, "WRONG_OWNER", now.Add(2*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("stale fail error = %v", err)
	}
	if err := store.FailProcess(ctx, batchID, attempt, "IMPORT_FILE_INVALID", now.Add(2*time.Second)); err != nil {
		t.Fatalf("current fail: %v", err)
	}
	if err := store.FailProcess(ctx, batchID, attempt, "IMPORT_FILE_INVALID", now.Add(3*time.Second)); err != nil {
		t.Fatalf("same terminal failure replay: %v", err)
	}
	var status, code string
	if err := pool.QueryRow(ctx, `SELECT status,error_code FROM content.poi_import_batches WHERE id=$1`, batchID).Scan(&status, &code); err != nil || status != "failed" || code != "IMPORT_FILE_INVALID" {
		t.Fatalf("failed batch = %s/%s, %v", status, code, err)
	}

	t.Run("invalid scope is durably failed across retry and max attempts", func(t *testing.T) {
		invalidBatchID, invalidJobID := uuid.New(), uuid.New()
		if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
			(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
			VALUES ($1,'bad-scope','bad-scope.xlsx',$2,1,$3,'crawler_spreadsheet','unverified','missing-city/food','UTC','v1','v1','v1','uploaded',1,$4,$4)`, invalidBatchID, strings.Repeat("93", 32), importing.XLSXContentType, now); err != nil {
			t.Fatal(err)
		}
		insertRunningImportJob(t, ctx, pool, invalidJobID, invalidBatchID, 1, "worker-a", now)
		if _, err := pool.Exec(ctx, `UPDATE platform.jobs SET max_attempts=2 WHERE id=$1`, invalidJobID); err != nil {
			t.Fatal(err)
		}
		firstAttempt := importing.ProcessAttempt{JobID: invalidJobID, Attempt: 1, LeaseOwner: "worker-a"}
		if _, _, err := store.ClaimProcess(ctx, invalidBatchID, firstAttempt, now.Add(time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("invalid scope claim = %v, want state conflict", err)
		}
		if err := store.FailProcess(ctx, invalidBatchID, importing.ProcessAttempt{JobID: invalidJobID, Attempt: 1, LeaseOwner: "stale"}, "IMPORT_CLAIM_FAILED", now.Add(2*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("stale invalid-scope failure = %v", err)
		}
		if err := store.FailProcess(ctx, invalidBatchID, firstAttempt, "IMPORT_CLAIM_FAILED", now.Add(2*time.Second)); err != nil {
			t.Fatalf("record first invalid-scope failure: %v", err)
		}
		jobStore := jobspostgres.NewStore(pool)
		if failed, err := jobStore.Fail(ctx, invalidJobID, "worker-a", now.Add(2*time.Second), now.Add(3*time.Second), "HANDLER_FAILED", false); err != nil || !failed {
			t.Fatalf("schedule second attempt = %v, %v", failed, err)
		}
		secondJob, claimed, err := jobStore.Claim(ctx, "worker-b", now.Add(3*time.Second), time.Minute)
		if err != nil || !claimed || secondJob.ID != invalidJobID || secondJob.Attempts != 2 {
			t.Fatalf("claim second attempt = %#v, %v, %v", secondJob, claimed, err)
		}
		secondAttempt := importing.ProcessAttempt{JobID: invalidJobID, Attempt: 2, LeaseOwner: "worker-b"}
		if _, _, err := store.ClaimProcess(ctx, invalidBatchID, secondAttempt, now.Add(3*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
			t.Fatalf("retry invalid scope claim = %v", err)
		}
		if err := store.FailProcess(ctx, invalidBatchID, secondAttempt, "IMPORT_CLAIM_FAILED", now.Add(4*time.Second)); err != nil {
			t.Fatalf("record retry invalid-scope failure: %v", err)
		}
		if failed, err := jobStore.Fail(ctx, invalidJobID, "worker-b", now.Add(4*time.Second), now.Add(5*time.Second), "HANDLER_FAILED", false); err != nil || !failed {
			t.Fatalf("exhaust job attempts = %v, %v", failed, err)
		}
		var batchStatus, batchCode, jobStatus string
		if err := pool.QueryRow(ctx, `SELECT batch.status,batch.error_code,job.status FROM content.poi_import_batches batch JOIN platform.jobs job ON job.id=$2 WHERE batch.id=$1`, invalidBatchID, invalidJobID).Scan(&batchStatus, &batchCode, &jobStatus); err != nil {
			t.Fatal(err)
		}
		if batchStatus != "failed" || batchCode != "IMPORT_CLAIM_FAILED" || jobStatus != "dead" {
			t.Fatalf("terminal invalid-scope state = batch:%s/%s job:%s", batchStatus, batchCode, jobStatus)
		}
	})
}

func insertRunningImportJob(t *testing.T, ctx context.Context, pool *pgxpool.Pool, jobID, batchID uuid.UUID, attempt int, owner string, now time.Time) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs
		(id,kind,dedupe_key,payload,status,attempts,max_attempts,available_at,lease_owner,lease_expires_at,created_at,updated_at)
		VALUES ($1,'poi_import.process',$2,$3,'running',$4,5,$5,$6,$7,$5,$5)`, jobID, batchID.String()+":v1", `{"batchId":"`+batchID.String()+`"}`, attempt, now, owner, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
}

func setupPreparedImportMatch(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time, suffix string) (uuid.UUID, uuid.UUID, importing.ProcessAttempt, importing.PreparedImport) {
	t.Helper()
	batchID, jobID, candidateID := uuid.New(), uuid.New(), uuid.New()
	fileHash := strings.Repeat(strings.ReplaceAll(batchID.String(), "-", ""), 2)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,$2,$3,$4,100,$5,'crawler_spreadsheet','unverified','shenzhen/food/seafood','Asia/Shanghai','v1','v1','v1','uploaded',1,$6,$6)`, batchID, "poi-imports/"+suffix+".xlsx", suffix+".xlsx", fileHash, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	insertRunningImportJob(t, ctx, pool, jobID, batchID, 1, "worker-a", now)
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'restaurant','draft',1,$3,$3)`, candidateID, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	attempt := importing.ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-a"}
	if _, proceed, err := NewImportProcessingStore(pool).ClaimProcess(ctx, batchID, attempt, now.Add(time.Second)); err != nil || !proceed {
		t.Fatalf("claim prepared import = %v, %v", proceed, err)
	}
	parsed := importing.ParsedWorkbook{ParserVersion: "v1", NormalizerVersion: "v1", Records: []importing.ParsedRecord{{
		RowNumber: 2, Candidate: importing.Candidate{PoiCategory: "restaurant", Name: "candidate", NormalizedName: "candidate"},
	}}}
	prepared := importing.PreparedImport{Parsed: parsed, Records: []importing.PreparedRecord{{Source: parsed.Records[0], Record: importing.Record{
		ID: importProcessingRecordID(batchID, 2), BatchID: batchID, RowNumber: 2, Status: importing.RecordStatusSuggestedMatch, Version: 1,
		Canonical: importing.ReviewedFields{CityID: testShenzhenID, Category: "restaurant", Name: "candidate", NormalizedName: "candidate"},
		Matches:   []importing.Match{{POIID: candidateID, MatcherVersion: "v1", Score: 1, ReasonCodes: []importing.MatchReason{importing.ReasonNameExact}, Rank: 1}},
	}}}}
	return batchID, candidateID, attempt, prepared
}

func assertImportCommitRolledBack(t *testing.T, ctx context.Context, pool *pgxpool.Pool, batchID uuid.UUID) {
	t.Helper()
	var status string
	var records, matches int
	if err := pool.QueryRow(ctx, `SELECT status FROM content.poi_import_batches WHERE id=$1`, batchID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_import_records WHERE batch_id=$1`, batchID).Scan(&records); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM content.poi_import_matches m JOIN content.poi_import_records r ON r.id=m.record_id WHERE r.batch_id=$1`, batchID).Scan(&matches); err != nil {
		t.Fatal(err)
	}
	if status != string(importing.BatchStatusProcessing) || records != 0 || matches != 0 {
		t.Fatalf("rolled-back import = status:%s records:%d matches:%d", status, records, matches)
	}
}

func importProcessingRecordID(batchID uuid.UUID, row int) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("travel-china:poi-import-record:"+batchID.String()+":"+strconv.Itoa(row)))
}
