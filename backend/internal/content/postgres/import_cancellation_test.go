package postgres

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	jobspostgres "github.com/cutimgboy/travel-china/backend/internal/platform/jobs/postgres"
	"github.com/google/uuid"
)

func TestForceCanceledFinalImportAttemptFailsJobAndBatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	now := time.Now().UTC().Truncate(time.Microsecond)
	batchID, jobID := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches
		(id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,scope_city,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at)
		VALUES ($1,'force-cancel.xlsx','force-cancel.xlsx',$2,1,$3,'crawler_spreadsheet','unverified','shenzhen/food/seafood','UTC','v1','v1','v1','uploaded',1,$4,$4)`, batchID, strings.Repeat("83", 32), importing.XLSXContentType, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,$3,'pending',1,$4,$4,$4)`, jobID, batchID.String()+":v1", `{"batchId":"`+batchID.String()+`"}`, now); err != nil {
		t.Fatal(err)
	}
	objects := &cancelBlockingObjectStore{started: make(chan struct{})}
	processor := importing.NewProcessor(
		NewImportProcessingStore(pool), objects, importing.NewWorkbookParser(), nil,
		importing.ProcessLimits{MaxFileBytes: 1024, MaxRows: 10, MaxUnzippedBytes: 1024}, nil,
	)
	handler := importing.NewJobHandler(processor)
	runner := jobs.NewRunner(jobspostgres.NewStore(pool), map[string]jobs.Handler{handler.Kind(): handler}, "worker-a", time.Minute, time.Millisecond)
	done := make(chan error, 1)
	go func() {
		_, err := runner.RunOnce(ctx)
		done <- err
	}()
	<-objects.started
	forceCtx, cancelForce := context.WithTimeout(context.Background(), time.Second)
	defer cancelForce()
	runner.ForceStop(forceCtx)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("force-canceled import did not finalize within its bounded failure path")
	}
	var jobStatus, jobCode, batchStatus, batchCode string
	if err := pool.QueryRow(ctx, `SELECT job.status,job.last_error_code,batch.status,batch.error_code FROM platform.jobs job JOIN content.poi_import_batches batch ON batch.id=$2 WHERE job.id=$1`, jobID, batchID).Scan(&jobStatus, &jobCode, &batchStatus, &batchCode); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "dead" || jobCode != jobs.CodeHandlerCanceled || batchStatus != "failed" || batchCode != "OBJECT_OPEN_FAILED" {
		t.Fatalf("force-canceled durable state = job:%s/%s batch:%s/%s", jobStatus, jobCode, batchStatus, batchCode)
	}
}

type cancelBlockingObjectStore struct{ started chan struct{} }

func (*cancelBlockingObjectStore) PutPrivate(context.Context, string, io.Reader, int64, string) error {
	return nil
}

func (s *cancelBlockingObjectStore) OpenPrivate(ctx context.Context, _ string) (io.ReadCloser, importing.ObjectInfo, error) {
	close(s.started)
	<-ctx.Done()
	return nil, importing.ObjectInfo{}, ctx.Err()
}

var _ importing.ObjectStore = (*cancelBlockingObjectStore)(nil)
