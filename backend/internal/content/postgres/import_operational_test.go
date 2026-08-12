package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/google/uuid"
)

func TestImportOperationalStoreSnapshotsDurableBoundedSignals(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	uploadedBatch, failedBatch := uuid.New(), uuid.New()
	for _, row := range []struct {
		id, hash, status, code string
		created                time.Time
	}{
		{id: uploadedBatch.String(), hash: strings.Repeat("81", 32), status: "uploaded", created: now.Add(-2 * time.Hour)},
		{id: failedBatch.String(), hash: strings.Repeat("82", 32), status: "failed", code: "OBJECT_OPEN_FAILED", created: now.Add(-time.Hour)},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,total_records,valid_records,pending_review_records,failed_records,error_code,version,created_at,updated_at) VALUES ($1,$2,$3,$4,1,$5,'crawler_spreadsheet','unverified','UTC','v1','v1','v1',$6,3,2,1,0,NULLIF($7,''),1,$8,$8)`, row.id, "signals/"+row.id, row.id+".xlsx", row.hash, importing.XLSXContentType, row.status, row.code, row.created); err != nil {
			t.Fatal(err)
		}
	}
	actor := uuid.New()
	linkedDraft := uuid.New()
	records := []struct {
		id, status, decision string
		quality              []string
		linked               *uuid.UUID
	}{
		{id: uuid.NewString(), status: "suggested_match", quality: []string{"missing_coordinates", "future_quality"}},
		{id: uuid.NewString(), status: "create_draft", decision: "create_draft", quality: []string{}, linked: &linkedDraft},
		{id: uuid.NewString(), status: "ignored", decision: "ignore", quality: []string{}},
		{id: uuid.NewString(), status: "suggested_match", decision: "create_draft", quality: []string{}},
		{id: uuid.NewString(), status: "suggested_match", decision: "ignore", quality: []string{}},
	}
	for index, record := range records {
		if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,quality_codes,status,final_decision,linked_poi_id,decided_by_id,decided_at,version,created_at,updated_at) VALUES ($1,$2,$3,'{}','v1',$4,$5,NULLIF($6,''),$7,CASE WHEN $6='' THEN NULL ELSE $8::uuid END,CASE WHEN $6='' THEN NULL ELSE $9::timestamptz END,1,$9,$9)`, record.id, failedBatch, index+1, record.quality, record.status, record.decision, record.linked, actor, now); err != nil {
			t.Fatal(err)
		}
	}
	pendingMatch, acceptedMatch := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,decision,decided_by_id,decided_at,created_at) VALUES ($1,$2,$3,'v1',.7,ARRAY['NAME_EXACT'],1,'pending',NULL,NULL,$7),($4,$2,$5,'v1',.8,ARRAY['PHONE_EXACT'],2,'accepted',$6,$7,$7)`, pendingMatch, records[0].id, uuid.New(), acceptedMatch, uuid.New(), actor, now); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"name", "address"} {
		if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version,created_at) VALUES ($1,$2,$3,$4,'{}','{}',1,1,$5)`, uuid.New(), records[0].id, uuid.New(), field, now); err != nil {
			t.Fatal(err)
		}
	}

	snapshot, err := NewImportOperationalStore(pool).Snapshot(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.BatchStatuses["uploaded"] != 1 || snapshot.BatchStatuses["failed"] != 1 || snapshot.RecordStatuses["suggested_match"] != 3 || snapshot.RecordStatuses["create_draft"] != 1 || snapshot.RecordStatuses["ignored"] != 1 {
		t.Fatalf("status snapshot = %#v / %#v", snapshot.BatchStatuses, snapshot.RecordStatuses)
	}
	if snapshot.QualityIssues["missing_coordinates"] != 1 || snapshot.QualityIssues["unknown"] != 1 {
		t.Fatalf("quality snapshot = %#v", snapshot.QualityIssues)
	}
	for key, want := range map[string]int64{"candidates": 2, "accepted": 1, "created_drafts": 1, "ignored": 1, "field_suggestions": 2} {
		if snapshot.FlowCounts[key] != want {
			t.Fatalf("flow %s = %d, want %d; snapshot=%#v", key, snapshot.FlowCounts[key], want, snapshot.FlowCounts)
		}
	}
	if snapshot.FailureStages["object_open"] != 1 || snapshot.OldestPendingAge != 2*time.Hour {
		t.Fatalf("failure/age snapshot = %#v / %s", snapshot.FailureStages, snapshot.OldestPendingAge)
	}
}
