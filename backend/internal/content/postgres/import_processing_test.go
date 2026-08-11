package postgres

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/google/uuid"
)

func TestImportProcessingStoreUsesJobCASAndAtomicallyPersistsParsedRecords(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, firstJobID, reclaimJobID := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'poi-imports/synthetic.xlsx','synthetic.xlsx','9191919191919191919191919191919191919191919191919191919191919191',100,$2,'crawler_spreadsheet','unverified','shenzhen/food/seafood','Asia/Shanghai','v1','v1','v1','uploaded',1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	store := NewImportProcessingStore(pool)
	if _, proceed, err := store.ClaimProcess(ctx, batchID, firstJobID, now.Add(time.Second)); err != nil || !proceed {
		t.Fatalf("first claim = %v, %v", proceed, err)
	}
	if _, proceed, err := store.ClaimProcess(ctx, batchID, reclaimJobID, now.Add(2*time.Second)); err != nil || !proceed {
		t.Fatalf("reclaim = %v, %v", proceed, err)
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
	if err := store.CommitProcess(ctx, batchID, firstJobID, parsed, now.Add(3*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("stale job commit error = %v, want state conflict", err)
	}
	if err := store.CommitProcess(ctx, batchID, reclaimJobID, parsed, now.Add(3*time.Second)); err != nil {
		t.Fatalf("current job commit: %v", err)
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
	if status != "ready_for_review" || total != 1 || valid != 1 || pending != 1 || rows != 1 || persistedJob != reclaimJobID {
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
	if _, proceed, err := store.ClaimProcess(ctx, batchID, uuid.New(), now.Add(4*time.Second)); err != nil || proceed {
		t.Fatalf("completed replay claim = %v, %v; want false, nil", proceed, err)
	}
}

func TestImportProcessingStoreMarksOnlyCurrentJobFailed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'k','f','9292929292929292929292929292929292929292929292929292929292929292',1,$2,'crawler_spreadsheet','unverified','UTC','v1','v1','v1','uploaded',1,$3,$3)`, batchID, importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	store := NewImportProcessingStore(pool)
	if _, proceed, err := store.ClaimProcess(ctx, batchID, jobID, now.Add(time.Second)); err != nil || !proceed {
		t.Fatalf("claim = %v, %v", proceed, err)
	}
	if err := store.FailProcess(ctx, batchID, uuid.New(), "WRONG_OWNER", now.Add(2*time.Second)); !importing.HasCode(err, importing.CodeStateConflict) {
		t.Fatalf("stale fail error = %v", err)
	}
	if err := store.FailProcess(ctx, batchID, jobID, "IMPORT_FILE_INVALID", now.Add(2*time.Second)); err != nil {
		t.Fatalf("current fail: %v", err)
	}
	var status, code string
	if err := pool.QueryRow(ctx, `SELECT status,error_code FROM content.poi_import_batches WHERE id=$1`, batchID).Scan(&status, &code); err != nil || status != "failed" || code != "IMPORT_FILE_INVALID" {
		t.Fatalf("failed batch = %s/%s, %v", status, code, err)
	}
}
