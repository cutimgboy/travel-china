package importing

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

var (
	testBatchID       = uuid.MustParse("81000000-0000-5000-8000-000000000001")
	testReplayBatchID = uuid.MustParse("81000000-0000-5000-8000-000000000002")
	testActor         = poi.Actor{ID: uuid.MustParse("81000000-0000-5000-8000-000000000003"), Name: "import operator"}
	testNow           = time.Date(2026, time.August, 11, 3, 30, 0, 0, time.UTC)
)

// This catches duplicate SHA/parser uploads allocating a second batch or
// enqueueing a second process request instead of returning the persisted batch.
func TestCreateBatchIsIdempotentForDigestAndParserVersion(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	objects := newMemoryObjectStore()
	parser := acceptingWorkbookParser()
	service := NewService(store, objects, parser, unusedImportTarget{}, store.nextID, func() time.Time { return testNow })

	first, err := service.CreateBatch(context.Background(), testActor, batchCommand("parser-v1", []byte("synthetic workbook")))
	if err != nil {
		t.Fatalf("first CreateBatch: %v", err)
	}
	second, err := service.CreateBatch(context.Background(), testActor, batchCommand("parser-v1", []byte("synthetic workbook")))
	if err != nil {
		t.Fatalf("duplicate CreateBatch: %v", err)
	}

	if first.ID != testBatchID || second.ID != first.ID {
		t.Fatalf("duplicate IDs = (%s, %s), want %s", first.ID, second.ID, testBatchID)
	}
	if store.batchInsertions != 1 || store.outboxInsertions != 1 {
		t.Fatalf("persisted batches/outbox = %d/%d, want 1/1", store.batchInsertions, store.outboxInsertions)
	}
	if objects.putCalls != 2 || len(objects.values) != 1 {
		t.Fatalf("object puts/keys = %d/%d, want 2 calls to one deterministic key", objects.putCalls, len(objects.values))
	}
	wantKey := "poi-imports/sha256/3c474369d94aef3abcf97117fea3356317ed76d63b21c9950604e5835f779fc5.xlsx"
	if first.StorageKey != wantKey {
		t.Fatalf("storage key = %q, want %q", first.StorageKey, wantKey)
	}
}

// This catches an explicit parser-version replay being collapsed into the old
// batch or losing the source-batch lineage needed for audit and cleanup.
func TestCreateBatchWithNewParserVersionCreatesLinkedReplay(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), unusedImportTarget{}, store.nextID, func() time.Time { return testNow })
	ctx := context.Background()

	original, err := service.CreateBatch(ctx, testActor, batchCommand("parser-v1", []byte("synthetic workbook")))
	if err != nil {
		t.Fatal(err)
	}
	replay, err := service.CreateBatch(ctx, testActor, batchCommand("parser-v2", []byte("synthetic workbook")))
	if err != nil {
		t.Fatal(err)
	}

	if replay.ID != testReplayBatchID || replay.SourceBatchID == nil || *replay.SourceBatchID != original.ID {
		t.Fatalf("replay lineage = %#v, want ID %s sourced from %s", replay, testReplayBatchID, original.ID)
	}
	if store.batchInsertions != 2 || store.outboxInsertions != 2 {
		t.Fatalf("persisted batches/outbox = %d/%d, want 2/2", store.batchInsertions, store.outboxInsertions)
	}
}

func TestCreateBatchRejectsParserProvenanceMismatchBeforePersistence(t *testing.T) {
	store := newMemoryImportStore(testBatchID)
	objects := newMemoryObjectStore()
	parser := fakeWorkbookParser{result: ParsedWorkbook{ParserVersion: "parser-v1", NormalizerVersion: NormalizerVersionV1}}
	service := NewService(store, objects, parser, unusedImportTarget{}, store.nextID, func() time.Time { return testNow })
	command := batchCommand("parser-v2", []byte("synthetic workbook"))

	if _, err := service.CreateBatch(context.Background(), testActor, command); !HasCode(err, CodeFileInvalid) {
		t.Fatalf("CreateBatch provenance error = %v, want %s", err, CodeFileInvalid)
	}
	if store.batchInsertions != 0 || objects.putCalls != 0 {
		t.Fatalf("mismatched parser persisted batch/object = %d/%d", store.batchInsertions, objects.putCalls)
	}
}

// This catches an upload path trusting the declared Content-Length or retaining
// an over-limit workbook long enough to parse or persist it.
func TestCreateBatchRejectsDeclaredSizeMismatchAndOverLimitBeforePersistence(t *testing.T) {
	store := newMemoryImportStore(testBatchID)
	objects := newMemoryObjectStore()
	service := NewService(store, objects, acceptingWorkbookParser(), unusedImportTarget{}, store.nextID, func() time.Time { return testNow })

	short := batchCommand("parser-v1", []byte("short"))
	short.Size++
	if _, err := service.CreateBatch(context.Background(), testActor, short); !HasCode(err, CodeFileInvalid) {
		t.Fatalf("declared-size mismatch error = %v, want %s", err, CodeFileInvalid)
	}
	over := batchCommand("parser-v1", []byte("six-bytes"))
	over.MaxFileBytes = 5
	if _, err := service.CreateBatch(context.Background(), testActor, over); !HasCode(err, CodeFileInvalid) {
		t.Fatalf("over-limit error = %v, want %s", err, CodeFileInvalid)
	}
	if store.batchInsertions != 0 || objects.putCalls != 0 {
		t.Fatalf("invalid uploads persisted batch/object = %d/%d", store.batchInsertions, objects.putCalls)
	}
}

// This catches backward/skipped batch transitions and a resolved record being
// decided twice, which would make later retries create duplicate formal work.
func TestImportStateMachinesRejectIllegalTransitionsAndSecondFinalDecision(t *testing.T) {
	if err := ValidateBatchTransition(BatchStatusUploaded, BatchStatusReadyForReview); !HasCode(err, CodeStateConflict) {
		t.Fatalf("uploaded -> ready_for_review error = %v, want %s", err, CodeStateConflict)
	}
	if err := ValidateBatchTransition(BatchStatusFailed, BatchStatusProcessing); err != nil {
		t.Fatalf("failed retry transition: %v", err)
	}
	record := Record{ID: uuid.New(), BatchID: testBatchID, RowNumber: 2, Status: RecordStatusUnmatched, Version: 1}
	resolved, err := DecideRecord(record, testActor, DecisionIgnore, nil, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != RecordStatusIgnored || resolved.FinalDecision != DecisionIgnore || resolved.Version != 2 {
		t.Fatalf("resolved record = %#v", resolved)
	}
	if _, err := DecideRecord(resolved, testActor, DecisionCreateDraft, nil, testNow.Add(time.Second)); !HasCode(err, CodeAlreadyResolved) {
		t.Fatalf("second decision error = %v, want %s", err, CodeAlreadyResolved)
	}
}

// This catches stale review pages overwriting a newer decision.
func TestResolveRecordRejectsVersionConflict(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	record.Version = 4
	store.records[record.ID] = record
	observer := &recordingResolutionConflictObserver{}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), unusedImportTarget{}, store.nextID, func() time.Time { return testNow }, WithResolutionConflictObserver(observer))

	_, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: 3, Decision: DecisionIgnore, IdempotencyKey: "stale-page"})
	if !HasCode(err, CodeVersionConflict) {
		t.Fatalf("ResolveRecord error = %v, want %s", err, CodeVersionConflict)
	}
	if store.resolutionCommits != 0 {
		t.Fatalf("resolution commits = %d, want 0", store.resolutionCommits)
	}
	if len(observer.observations) != 1 || observer.observations[0].Code != CodeVersionConflict {
		t.Fatalf("version-conflict observations = %#v", observer.observations)
	}
}

type recordingResolutionConflictObserver struct {
	observations []ResolutionConflictObservation
}

func (o *recordingResolutionConflictObserver) ObserveResolutionConflict(_ context.Context, observation ResolutionConflictObservation) {
	o.observations = append(o.observations, observation)
}

// This catches a failed downstream POI operation losing its durable claim;
// the same command must resume it and finalize exactly once after recovery.
func TestResolveRecordRetriesAfterTargetFailureWithoutDuplicateCommit(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	target := &recordingImportTarget{createErrors: []error{errors.New("temporary target failure"), nil}}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
	command := ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionCreateDraft, IdempotencyKey: "retry-create"}

	if _, err := service.ResolveRecord(context.Background(), testActor, command); err == nil {
		t.Fatal("first ResolveRecord succeeded, want target failure")
	}
	claimed := store.records[record.ID]
	if claimed.FinalDecision != DecisionCreateDraft || claimed.LinkedPOIID != nil || claimed.Status != record.Status || claimed.Version != record.Version+1 || store.resolutionCommits != 0 {
		t.Fatalf("failed attempt claim = %#v", claimed)
	}
	resolved, err := service.ResolveRecord(context.Background(), testActor, command)
	if err != nil {
		t.Fatalf("retry ResolveRecord: %v", err)
	}
	if resolved.FinalDecision != DecisionCreateDraft || store.resolutionCommits != 1 || target.createCalls != 2 {
		t.Fatalf("retry result/commits/calls = %#v/%d/%d", resolved, store.resolutionCommits, target.createCalls)
	}
}

// This catches a successful formal draft being duplicated when persisting the
// importing decision fails after the POI seam returns. Retrying the seam is
// allowed; it must return one durable POI outcome for this import record.
func TestResolveCreateDraftRetriesAfterResolutionCommitFailureWithoutDuplicatePOI(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	store.commitErrors = []error{errors.New("temporary importing persistence failure")}
	target := &recordingImportTarget{}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
	command := ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionCreateDraft, IdempotencyKey: "retry-after-commit-failure"}

	if _, err := service.ResolveRecord(context.Background(), testActor, command); err == nil {
		t.Fatal("first ResolveRecord succeeded, want resolution commit failure")
	}
	if target.createCalls != 1 || target.createdPOISideEffects != 1 || store.resolutionCommits != 0 {
		t.Fatalf("first result calls/POIs/commits = %d/%d/%d, want 1/1/0", target.createCalls, target.createdPOISideEffects, store.resolutionCommits)
	}
	claimed := store.records[record.ID]
	if claimed.FinalDecision != DecisionCreateDraft || claimed.LinkedPOIID != nil || claimed.Status != record.Status || claimed.Version != record.Version+1 {
		t.Fatalf("failed finalize claim = %#v", claimed)
	}

	resolved, err := service.ResolveRecord(context.Background(), testActor, command)
	if err != nil {
		t.Fatalf("retry ResolveRecord: %v", err)
	}
	createdID := uuid.MustParse("83000000-0000-5000-8000-000000000030")
	if target.createCalls != 2 || target.createdPOISideEffects != 1 || store.resolutionCommits != 1 || resolved.LinkedPOIID == nil || *resolved.LinkedPOIID != createdID {
		t.Fatalf("retry calls/POIs/commits/record = %d/%d/%d/%#v, want 2/1/1 linked %s", target.createCalls, target.createdPOISideEffects, store.resolutionCommits, resolved, createdID)
	}
}

// This catches parser/storage errors interpolating a filename, cell value, or
// other private evidence into the returned error.
func TestCreateBatchErrorsNeverLeakRawEvidence(t *testing.T) {
	const privateValue = "private-cell-do-not-log"
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	service := NewService(store, newMemoryObjectStore(), rejectingWorkbookParser{err: errors.New(privateValue)}, unusedImportTarget{}, store.nextID, func() time.Time { return testNow })

	_, err := service.CreateBatch(context.Background(), testActor, batchCommand("parser-v1", []byte(privateValue)))
	if !HasCode(err, CodeFileInvalid) {
		t.Fatalf("CreateBatch error = %v, want %s", err, CodeFileInvalid)
	}
	if strings.Contains(err.Error(), privateValue) {
		t.Fatalf("error leaked raw evidence: %q", err)
	}
}

func batchCommand(parserVersion string, body []byte) CreateBatch {
	return CreateBatch{
		Filename: "synthetic.xlsx", ContentType: XLSXContentType, Body: bytes.NewReader(body), Size: int64(len(body)),
		ParserVersion: parserVersion, NormalizerVersion: NormalizerVersionV1, MatcherVersion: "matcher-v1",
		Scope: "synthetic scope", SourceTimezone: "Asia/Shanghai", MaxFileBytes: 1 << 20,
		ParserOptions: ParserOptions{SchemaVersion: parserVersion, Timezone: time.FixedZone("CST", 8*60*60), MaxFileBytes: 1 << 20, MaxRows: 100, MaxUnzippedBytes: 1 << 20},
	}
}

type fakeWorkbookParser struct{ result ParsedWorkbook }

func acceptingWorkbookParser() WorkbookParser {
	return echoingWorkbookParser{}
}
func (p fakeWorkbookParser) Parse(context.Context, io.ReaderAt, int64, ParserOptions) (ParsedWorkbook, error) {
	return p.result, nil
}

type echoingWorkbookParser struct{}

func (echoingWorkbookParser) Parse(_ context.Context, _ io.ReaderAt, _ int64, options ParserOptions) (ParsedWorkbook, error) {
	return ParsedWorkbook{ParserVersion: options.SchemaVersion, NormalizerVersion: NormalizerVersionV1}, nil
}

type rejectingWorkbookParser struct{ err error }

func (p rejectingWorkbookParser) Parse(context.Context, io.ReaderAt, int64, ParserOptions) (ParsedWorkbook, error) {
	return ParsedWorkbook{}, p.err
}
