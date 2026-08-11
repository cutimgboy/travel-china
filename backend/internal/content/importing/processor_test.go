package importing

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
	"github.com/google/uuid"
)

func TestProcessorReadsPrivateObjectParsesAndCommitsIdempotently(t *testing.T) {
	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{})
	batchID, jobID := uuid.New(), uuid.New()
	store := &memoryProcessingStore{batch: Batch{
		ID: batchID, StorageKey: "poi-imports/synthetic.xlsx", ContentType: XLSXContentType, Size: int64(len(workbook)),
		ParserVersion: SchemaVersionV1, NormalizerVersion: NormalizerVersionV1, MatcherVersion: "v1",
		SourceTimezone: "Asia/Shanghai", Status: BatchStatusUploaded,
	}}
	objects := &processorObjectStore{body: workbook, info: ObjectInfo{Key: store.batch.StorageKey, Size: int64(len(workbook)), ContentType: XLSXContentType, Private: true}}
	target := &recordingImportTarget{}
	processor := NewProcessor(store, objects, NewWorkbookParser(), target, ProcessLimits{MaxFileBytes: 1 << 20, MaxRows: 500, MaxUnzippedBytes: 1 << 20}, nil)
	attempt := ProcessAttempt{JobID: jobID, Attempt: 1, LeaseOwner: "worker-a"}

	if err := processor.ProcessBatch(context.Background(), batchID, attempt); err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}
	if store.batch.Status != BatchStatusReadyForReview || len(store.parsed.Records) != 14 || store.parsed.CommentReferenceCount != 229 {
		t.Fatalf("processed state = status:%s records:%d comments:%d", store.batch.Status, len(store.parsed.Records), store.parsed.CommentReferenceCount)
	}
	if objects.opens != 1 || store.commits != 1 {
		t.Fatalf("first processing = opens:%d commits:%d", objects.opens, store.commits)
	}
	if target.findCalls != 14 {
		t.Fatalf("valid records matched outside commit = %d calls, want 14", target.findCalls)
	}
	if err := processor.ProcessBatch(context.Background(), batchID, ProcessAttempt{JobID: uuid.New(), Attempt: 1, LeaseOwner: "worker-b"}); err != nil {
		t.Fatalf("idempotent ProcessBatch: %v", err)
	}
	if objects.opens != 1 || store.commits != 1 {
		t.Fatalf("retry repeated work = opens:%d commits:%d", objects.opens, store.commits)
	}
}

func TestProcessorRejectsNonPrivateOrInvalidWorkbookAndMarksBatchFailed(t *testing.T) {
	for _, test := range []struct {
		name    string
		private bool
		body    []byte
	}{
		{name: "non-private", private: false, body: fixtures.POIWorkbook(fixtures.WorkbookOptions{})},
		{name: "invalid workbook", private: true, body: []byte("not an xlsx")},
	} {
		t.Run(test.name, func(t *testing.T) {
			batchID := uuid.New()
			store := &memoryProcessingStore{batch: Batch{ID: batchID, StorageKey: "private.xlsx", ContentType: XLSXContentType, Size: int64(len(test.body)), ParserVersion: SchemaVersionV1, NormalizerVersion: NormalizerVersionV1, SourceTimezone: "UTC", Status: BatchStatusUploaded}}
			objects := &processorObjectStore{body: test.body, info: ObjectInfo{Key: "private.xlsx", Size: int64(len(test.body)), ContentType: XLSXContentType, Private: test.private}}
			processor := NewProcessor(store, objects, NewWorkbookParser(), &recordingImportTarget{}, ProcessLimits{MaxFileBytes: 1 << 20, MaxRows: 500, MaxUnzippedBytes: 1 << 20}, nil)

			err := processor.ProcessBatch(context.Background(), batchID, ProcessAttempt{JobID: uuid.New(), Attempt: 1, LeaseOwner: "worker-a"})
			if err == nil || !jobs.IsPermanent(err) {
				t.Fatalf("ProcessBatch error = %v, want permanent", err)
			}
			if store.batch.Status != BatchStatusFailed || store.failures != 1 || store.commits != 0 {
				t.Fatalf("failure state = status:%s failures:%d commits:%d", store.batch.Status, store.failures, store.commits)
			}
		})
	}
}

type memoryProcessingStore struct {
	batch    Batch
	parsed   ParsedWorkbook
	commits  int
	failures int
}

func (s *memoryProcessingStore) ClaimProcess(_ context.Context, batchID uuid.UUID, _ ProcessAttempt, now time.Time) (ProcessClaim, bool, error) {
	if s.batch.ID != batchID {
		return ProcessClaim{}, false, &DomainError{Code: CodeNotFound}
	}
	if s.batch.Status == BatchStatusReadyForReview || s.batch.Status == BatchStatusCompleted {
		return ProcessClaim{Batch: s.batch}, false, nil
	}
	s.batch.Status, s.batch.UpdatedAt = BatchStatusProcessing, now
	return ProcessClaim{Batch: s.batch, CityID: uuid.MustParse("83000000-0000-5000-8000-000000000020")}, true, nil
}

func (s *memoryProcessingStore) CommitProcess(_ context.Context, batchID uuid.UUID, _ ProcessAttempt, prepared PreparedImport, now time.Time) error {
	if s.batch.ID != batchID || s.batch.Status != BatchStatusProcessing {
		return &DomainError{Code: CodeStateConflict}
	}
	s.parsed, s.commits = prepared.Parsed, s.commits+1
	s.batch.Status, s.batch.TotalRecords, s.batch.ValidRecords = BatchStatusReadyForReview, len(prepared.Records), len(prepared.Records)
	s.batch.UpdatedAt = now
	return nil
}

func (s *memoryProcessingStore) FailProcess(_ context.Context, batchID uuid.UUID, _ ProcessAttempt, _ string, now time.Time) error {
	if s.batch.ID != batchID {
		return &DomainError{Code: CodeNotFound}
	}
	s.failures++
	s.batch.Status, s.batch.UpdatedAt = BatchStatusFailed, now
	return nil
}

type processorObjectStore struct {
	body  []byte
	info  ObjectInfo
	opens int
}

func (*processorObjectStore) PutPrivate(context.Context, string, io.Reader, int64, string) error {
	return nil
}
func (s *processorObjectStore) OpenPrivate(context.Context, string) (io.ReadCloser, ObjectInfo, error) {
	s.opens++
	return io.NopCloser(bytes.NewReader(s.body)), s.info, nil
}
