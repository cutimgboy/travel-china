package importing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

// This catches create_draft copying private ratings/ranks/comments or invoking
// the POI seam more than once for an idempotent final decision.
func TestResolveCreateDraftMapsOnlyReviewedCanonicalFieldsAndCallsImportTargetOnce(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	target := &recordingImportTarget{}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
	command := ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionCreateDraft, IdempotencyKey: "create-reviewed"}

	first, err := service.ResolveRecord(context.Background(), testActor, command)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.ResolveRecord(context.Background(), testActor, command)
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if first.ID != second.ID || target.createCalls != 1 {
		t.Fatalf("replay IDs/calls = %s/%s/%d", first.ID, second.ID, target.createCalls)
	}
	if target.lastDraft.CityID != record.Canonical.CityID || target.lastDraft.Category != poi.CategoryRestaurant || len(target.lastDraft.Translations) != 2 {
		t.Fatalf("reviewed draft = %#v", target.lastDraft)
	}
	for _, translation := range target.lastDraft.Translations {
		if translation.FieldCode != "name" && translation.FieldCode != "address" {
			t.Fatalf("unreviewed/private field mapped into draft: %#v", translation)
		}
	}
	if target.lastDraft.SortOrder != 0 {
		t.Fatalf("external ranking leaked into sort order: %d", target.lastDraft.SortOrder)
	}
}

// This catches link_existing mutating a formal draft instead of persisting only
// pending field suggestions against the observed POI version.
func TestResolveLinkExistingCreatesFieldSuggestionsWithoutUpdatingPOI(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	targetID := uuid.MustParse("83000000-0000-5000-8000-000000000001")
	oldPhone := "+8675500000000"
	target := &recordingImportTarget{comparable: poi.ComparableFields{ID: targetID, CityID: record.Canonical.CityID, Category: poi.CategoryRestaurant, Version: 7, ChineseName: "旧名称", ChineseAddress: "旧地址", Phone: &oldPhone}}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })

	resolved, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionLinkExisting, TargetPOIID: &targetID, IdempotencyKey: "link-reviewed"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.LinkedPOIID == nil || *resolved.LinkedPOIID != targetID || target.createCalls != 0 {
		t.Fatalf("linked result/create calls = %#v/%d", resolved, target.createCalls)
	}
	if target.comparableCalls != 1 || len(store.fieldChanges) == 0 {
		t.Fatalf("comparable calls/field changes = %d/%#v", target.comparableCalls, store.fieldChanges)
	}
	for _, change := range store.fieldChanges {
		if change.Decision != FieldChangePending || change.SourcePOIVersion != 7 || change.SuggestionVersion != 1 {
			t.Fatalf("field suggestion = %#v", change)
		}
		if !json.Valid(change.CurrentValue) || !json.Valid(change.SuggestedValue) {
			t.Fatalf("field suggestion JSON = current:%q suggested:%q", change.CurrentValue, change.SuggestedValue)
		}
		if change.FieldCode == FieldRating || change.FieldCode == FieldRanking || change.FieldCode == FieldReviews {
			t.Fatalf("private evidence became a canonical suggestion: %#v", change)
		}
	}
	if !hasFieldChange(store.fieldChanges, FieldName) || !hasFieldChange(store.fieldChanges, FieldAddress) {
		t.Fatalf("link suggestions omitted reviewed Chinese name/address comparison: %#v", store.fieldChanges)
	}
}

func TestSuggestedOpeningPeriodChangeCarriesCompleteCurrentAndSuggestedJSON(t *testing.T) {
	record := reviewedRecord()
	record.Canonical.OpeningPeriods = []poi.OpeningPeriodInput{{Weekday: 1, OpensAt: testNow, ClosesAt: testNow.Add(8 * time.Hour)}}
	fields := poi.ComparableFields{
		ID: uuid.New(), Version: 7,
		OpeningPeriods: []poi.OpeningPeriod{{Weekday: 1, PeriodOrder: 1, OpensAt: testNow, ClosesAt: testNow.Add(7 * time.Hour)}},
	}
	changes := suggestedChanges(uuid.New, record, fields)
	var opening *FieldChange
	for index := range changes {
		if changes[index].FieldCode == FieldOpeningPeriods {
			opening = &changes[index]
			break
		}
	}
	if opening == nil {
		t.Fatalf("opening-period suggestion missing: %#v", changes)
	}
	if opening.SuggestionVersion != 1 || !json.Valid(opening.CurrentValue) || !json.Valid(opening.SuggestedValue) || string(opening.CurrentValue) == "null" || string(opening.SuggestedValue) == "null" {
		t.Fatalf("opening-period suggestion = %#v", opening)
	}
}

func hasFieldChange(changes []FieldChange, field FieldCode) bool {
	for _, change := range changes {
		if change.FieldCode == field {
			return true
		}
	}
	return false
}

// This catches ignore performing any POI read/write while omitting the import
// decision audit required for operator accountability.
func TestResolveIgnoreWritesAuditWithoutPOICall(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	target := &recordingImportTarget{}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow }, WithRequestMetadataProvider(func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "request-ignore-reviewed", ClientIP: netip.MustParseAddr("203.0.113.42")}
	}))

	resolved, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionIgnore, IdempotencyKey: "ignore-reviewed"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != RecordStatusIgnored || target.totalCalls() != 0 {
		t.Fatalf("ignore result/POI calls = %#v/%d", resolved, target.totalCalls())
	}
	if len(store.audits) != 1 || store.audits[0].Action != "poi_import.record.ignored" || store.audits[0].ObjectID != record.ID {
		t.Fatalf("ignore audits = %#v", store.audits)
	}
	if store.audits[0].RequestID != "request-ignore-reviewed" || store.audits[0].RequestID == "ignore-reviewed" || store.audits[0].ClientIP.String() != "203.0.113.42" {
		t.Fatalf("ignore audit request metadata = %#v", store.audits[0])
	}
	if !json.Valid(store.audits[0].BeforeState) || !json.Valid(store.audits[0].AfterState) || bytes.Contains(store.audits[0].BeforeState, []byte(record.PrivateEvidence.ExternalRating)) || bytes.Contains(store.audits[0].AfterState, []byte(record.PrivateEvidence.ExternalRanking)) {
		t.Fatalf("audit state is missing or contains private evidence: %#v", store.audits[0])
	}
}

func TestResolveRecordRejectsDifferentReplayOfFinalOutcome(t *testing.T) {
	store := newMemoryImportStore(testBatchID, testReplayBatchID)
	record := reviewedRecord()
	firstTarget := uuid.New()
	resolved, err := DecideRecord(record, testActor, DecisionLinkExisting, &firstTarget, testNow)
	if err != nil {
		t.Fatal(err)
	}
	store.records[record.ID] = resolved
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), unusedImportTarget{}, store.nextID, func() time.Time { return testNow })

	secondTarget := uuid.New()
	_, err = service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionLinkExisting, TargetPOIID: &secondTarget, IdempotencyKey: "different-replay"})
	if !HasCode(err, CodeAlreadyResolved) {
		t.Fatalf("different replay error = %v, want %s", err, CodeAlreadyResolved)
	}
}

func TestResolveInvalidRecordRejectsCreateAndLinkBeforePOICallButAllowsIgnore(t *testing.T) {
	for _, decision := range []Decision{DecisionCreateDraft, DecisionLinkExisting} {
		t.Run(string(decision), func(t *testing.T) {
			store := newMemoryImportStore(testBatchID)
			record := reviewedRecord()
			record.Status = RecordStatusInvalid
			store.records[record.ID] = record
			targetID := uuid.New()
			target := &recordingImportTarget{comparable: poi.ComparableFields{ID: targetID, Version: 1}}
			service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
			command := ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: decision, IdempotencyKey: "invalid-record"}
			if decision == DecisionLinkExisting {
				command.TargetPOIID = &targetID
			}

			if _, err := service.ResolveRecord(context.Background(), testActor, command); !HasCode(err, CodeStateConflict) {
				t.Fatalf("ResolveRecord error = %v, want %s", err, CodeStateConflict)
			}
			if target.totalCalls() != 0 || store.resolutionCommits != 0 {
				t.Fatalf("invalid record POI calls/commits = %d/%d", target.totalCalls(), store.resolutionCommits)
			}
		})
	}

	store := newMemoryImportStore(testBatchID)
	record := reviewedRecord()
	record.Status = RecordStatusInvalid
	store.records[record.ID] = record
	target := &recordingImportTarget{}
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
	resolved, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionIgnore, IdempotencyKey: "ignore-invalid"})
	if err != nil || resolved.Status != RecordStatusIgnored || target.totalCalls() != 0 {
		t.Fatalf("ignore invalid result/error/calls = %#v/%v/%d", resolved, err, target.totalCalls())
	}
}

func TestResolveDurablyClaimsBeforePOICallAndRejectsCompetingDecision(t *testing.T) {
	store := newMemoryImportStore(testBatchID)
	record := reviewedRecord()
	store.records[record.ID] = record
	target := newBlockingCreateTarget()
	service := NewService(store, newMemoryObjectStore(), acceptingWorkbookParser(), target, store.nextID, func() time.Time { return testNow })
	type result struct {
		record Record
		err    error
	}
	createDone := make(chan result, 1)
	go func() {
		resolved, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionCreateDraft, IdempotencyKey: "create-wins"})
		createDone <- result{record: resolved, err: err}
	}()
	<-target.entered

	ignoreDone := make(chan result, 1)
	go func() {
		resolved, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionIgnore, IdempotencyKey: "ignore-loses"})
		ignoreDone <- result{record: resolved, err: err}
	}()
	var ignored result
	select {
	case ignored = <-ignoreDone:
		if !HasCode(ignored.err, CodeAlreadyResolved) {
			t.Fatalf("competing ignore = %#v/%v, want durable claim conflict", ignored.record, ignored.err)
		}
	case <-time.After(time.Second):
		t.Fatal("competing ignore waited for the POI call instead of observing the durable claim")
	}
	close(target.release)
	created := <-createDone
	if created.err != nil || created.record.FinalDecision != DecisionCreateDraft {
		t.Fatalf("create result = %#v/%v", created.record, created.err)
	}
	if !HasCode(ignored.err, CodeAlreadyResolved) || target.sideEffects != 1 || store.resolutionCommits != 1 {
		t.Fatalf("ignore error/side effects/commits = %v/%d/%d", ignored.err, target.sideEffects, store.resolutionCommits)
	}
	if _, err := service.ResolveRecord(context.Background(), testActor, ResolveRecord{RecordID: record.ID, ExpectedVersion: record.Version, Decision: DecisionCreateDraft, IdempotencyKey: "create-replay"}); err != nil || target.calls != 1 {
		t.Fatalf("create replay error/calls = %v/%d", err, target.calls)
	}
}

func reviewedRecord() Record {
	phone := "+8675512345678"
	price := poi.MoneyCNY(12800)
	return Record{
		ID: uuid.MustParse("83000000-0000-5000-8000-000000000010"), BatchID: testBatchID, RowNumber: 2,
		Status: RecordStatusSuggestedMatch, Version: 1,
		Canonical: ReviewedFields{
			CityID: uuid.MustParse("83000000-0000-5000-8000-000000000020"), Category: poi.CategoryRestaurant,
			Name: "Synthetic Harbour", NormalizedName: "synthetic harbour", Address: "1 Test Road", NormalizedAddress: "1 test road",
			Phone: &phone, PriceCNY: &price,
		},
		PrivateEvidence: PrivateEvidence{ExternalRating: "4.9", ExternalRanking: "#1", ExternalReviewCount: "999", CommentReferenceCount: 12},
	}
}

type recordingImportTarget struct {
	candidates            []poi.CandidateSummary
	comparable            poi.ComparableFields
	createErrors          []error
	createCalls           int
	createdPOISideEffects int
	createdByRecord       map[uuid.UUID]poi.POI
	findCalls             int
	comparableCalls       int
	lastDraft             poi.ImportDraft
}

type blockingCreateTarget struct {
	entered, release   chan struct{}
	calls, sideEffects int
}

func newBlockingCreateTarget() *blockingCreateTarget {
	return &blockingCreateTarget{entered: make(chan struct{}), release: make(chan struct{})}
}

func (*blockingCreateTarget) FindCandidates(context.Context, poi.CandidateQuery) ([]poi.CandidateSummary, error) {
	return nil, errors.New("unexpected FindCandidates")
}

func (target *blockingCreateTarget) CreateDraftFromImport(context.Context, poi.Actor, poi.ImportDraft) (poi.POI, error) {
	target.calls++
	close(target.entered)
	<-target.release
	target.sideEffects++
	return poi.POI{ID: uuid.MustParse("83000000-0000-5000-8000-000000000030")}, nil
}

func (*blockingCreateTarget) CurrentComparableFields(context.Context, uuid.UUID) (poi.ComparableFields, error) {
	return poi.ComparableFields{}, errors.New("unexpected CurrentComparableFields")
}

func (t *recordingImportTarget) FindCandidates(context.Context, poi.CandidateQuery) ([]poi.CandidateSummary, error) {
	t.findCalls++
	return append([]poi.CandidateSummary(nil), t.candidates...), nil
}
func (t *recordingImportTarget) CreateDraftFromImport(_ context.Context, _ poi.Actor, cmd poi.ImportDraft) (poi.POI, error) {
	t.createCalls++
	t.lastDraft = cmd
	if len(t.createErrors) >= t.createCalls && t.createErrors[t.createCalls-1] != nil {
		return poi.POI{}, t.createErrors[t.createCalls-1]
	}
	if t.createdByRecord == nil {
		t.createdByRecord = make(map[uuid.UUID]poi.POI)
	}
	if created, ok := t.createdByRecord[cmd.ImportRecordID]; ok {
		return created, nil
	}
	created := poi.POI{ID: uuid.MustParse("83000000-0000-5000-8000-000000000030")}
	t.createdByRecord[cmd.ImportRecordID] = created
	t.createdPOISideEffects++
	return created, nil
}
func (t *recordingImportTarget) CurrentComparableFields(context.Context, uuid.UUID) (poi.ComparableFields, error) {
	t.comparableCalls++
	return t.comparable, nil
}
func (t *recordingImportTarget) totalCalls() int {
	return t.findCalls + t.createCalls + t.comparableCalls
}

type unusedImportTarget struct{}

func (unusedImportTarget) FindCandidates(context.Context, poi.CandidateQuery) ([]poi.CandidateSummary, error) {
	return nil, errors.New("unexpected FindCandidates")
}
func (unusedImportTarget) CreateDraftFromImport(context.Context, poi.Actor, poi.ImportDraft) (poi.POI, error) {
	return poi.POI{}, errors.New("unexpected CreateDraftFromImport")
}
func (unusedImportTarget) CurrentComparableFields(context.Context, uuid.UUID) (poi.ComparableFields, error) {
	return poi.ComparableFields{}, errors.New("unexpected CurrentComparableFields")
}

type memoryImportStore struct {
	mu                sync.Mutex
	ids               []uuid.UUID
	batches           map[string]Batch
	records           map[uuid.UUID]Record
	fieldChanges      []FieldChange
	audits            []platformaudit.Entry
	commitErrors      []error
	batchInsertions   int
	outboxInsertions  int
	resolutionCommits int
}

func newMemoryImportStore(ids ...uuid.UUID) *memoryImportStore {
	return &memoryImportStore{ids: append([]uuid.UUID(nil), ids...), batches: map[string]Batch{}, records: map[uuid.UUID]Record{}}
}
func (s *memoryImportStore) nextID() uuid.UUID {
	if len(s.ids) == 0 {
		return uuid.New()
	}
	id := s.ids[0]
	s.ids = s.ids[1:]
	return id
}
func (s *memoryImportStore) UpsertBatch(_ context.Context, batch Batch, event ProcessRequested) (Batch, bool, error) {
	key := batch.FileSHA256 + "/" + batch.ParserVersion
	if existing, ok := s.batches[key]; ok {
		return existing, false, nil
	}
	for _, existing := range s.batches {
		if existing.FileSHA256 == batch.FileSHA256 {
			id := existing.ID
			batch.SourceBatchID = &id
			break
		}
	}
	s.batches[key] = batch
	s.batchInsertions++
	s.outboxInsertions++
	return batch, true, nil
}
func (s *memoryImportStore) GetBatch(_ context.Context, id uuid.UUID) (Batch, error) {
	for _, batch := range s.batches {
		if batch.ID == id {
			return batch, nil
		}
	}
	return Batch{}, &DomainError{Code: CodeNotFound}
}
func (s *memoryImportStore) ListRecords(_ context.Context, query RecordQuery) (RecordPage, error) {
	page := RecordPage{Limit: query.Limit}
	for _, record := range s.records {
		if record.BatchID == query.BatchID && (query.Status == nil || record.Status == *query.Status) {
			page.Items = append(page.Items, record)
		}
	}
	return page, nil
}
func (s *memoryImportStore) GetRecord(_ context.Context, id uuid.UUID) (Record, error) {
	record, ok := s.records[id]
	if !ok {
		return Record{}, &DomainError{Code: CodeNotFound}
	}
	return record, nil
}
func (s *memoryImportStore) ReplaceMatches(context.Context, uuid.UUID, string, []Match) error {
	return nil
}
func (s *memoryImportStore) Resolve(ctx context.Context, request ResolutionRequest, work ResolutionWork) (Record, error) {
	command := request.Command
	s.mu.Lock()
	current, ok := s.records[command.RecordID]
	if !ok {
		s.mu.Unlock()
		return Record{}, &DomainError{Code: CodeNotFound}
	}
	if current.FinalDecision != "" {
		if s.resolutionCompleted(current.ID) {
			s.mu.Unlock()
			if IsResolutionReplay(current, command) {
				return current, nil
			}
			if IsResolutionClaim(current, command) {
				return Record{}, &DomainError{Code: CodeStateConflict}
			}
			return Record{}, &DomainError{Code: CodeAlreadyResolved}
		}
		if !IsResolutionClaim(current, command) {
			s.mu.Unlock()
			if IsResolutionReplay(current, command) {
				return Record{}, &DomainError{Code: CodeStateConflict}
			}
			return Record{}, &DomainError{Code: CodeAlreadyResolved}
		}
		if current.DecidedBy == nil || *current.DecidedBy != request.Actor.ID {
			s.mu.Unlock()
			return Record{}, &DomainError{Code: CodeAlreadyResolved}
		}
		if current.Version != command.ExpectedVersion+1 || current.DecidedAt == nil {
			s.mu.Unlock()
			return Record{}, &DomainError{Code: CodeVersionConflict}
		}
		request.ClaimedAt = *current.DecidedAt
		current.FinalDecision, current.LinkedPOIID, current.DecidedBy, current.DecidedAt = "", nil, nil, nil
		current.Version = command.ExpectedVersion
	} else {
		if current.Version != command.ExpectedVersion {
			s.mu.Unlock()
			return Record{}, &DomainError{Code: CodeVersionConflict}
		}
		if err := ValidateResolutionCommand(current, command); err != nil {
			s.mu.Unlock()
			return Record{}, err
		}
		claimed := current
		claimed.FinalDecision = command.Decision
		if command.Decision == DecisionLinkExisting {
			target := *command.TargetPOIID
			claimed.LinkedPOIID = &target
		}
		actorID := request.Actor.ID
		claimed.DecidedBy = &actorID
		claimedAt := request.ClaimedAt.UTC()
		claimed.DecidedAt = &claimedAt
		claimed.Version++
		s.records[current.ID] = claimed
	}
	s.mu.Unlock()

	commit, err := work(ctx, ResolutionClaim{Record: current, ClaimedAt: request.ClaimedAt})
	if err != nil {
		return Record{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	claimed := s.records[command.RecordID]
	if s.resolutionCompleted(command.RecordID) {
		if IsResolutionReplay(claimed, command) {
			return claimed, nil
		}
		return Record{}, &DomainError{Code: CodeAlreadyResolved}
	}
	if !IsResolutionClaim(claimed, command) {
		return Record{}, &DomainError{Code: CodeAlreadyResolved}
	}
	if len(s.commitErrors) > 0 {
		err := s.commitErrors[0]
		s.commitErrors = s.commitErrors[1:]
		return Record{}, err
	}
	if commit.Record.ID != current.ID || commit.ExpectedVersion != command.ExpectedVersion || commit.Record.FinalDecision != command.Decision || commit.Record.Version != claimed.Version {
		return Record{}, &DomainError{Code: CodeStateConflict}
	}
	s.records[commit.Record.ID] = commit.Record
	s.fieldChanges = append(s.fieldChanges, commit.FieldChanges...)
	s.audits = append(s.audits, commit.Audit)
	s.resolutionCommits++
	return commit.Record, nil
}

func (s *memoryImportStore) resolutionCompleted(recordID uuid.UUID) bool {
	for _, audit := range s.audits {
		if audit.ObjectID == recordID && audit.ObjectKind == "poi_import_record" && (audit.Action == "poi_import.record.resolved" || audit.Action == "poi_import.record.ignored") {
			return true
		}
	}
	return false
}

type memoryObject struct {
	body        []byte
	contentType string
}
type memoryObjectStore struct {
	values   map[string]memoryObject
	putCalls int
}

func newMemoryObjectStore() *memoryObjectStore {
	return &memoryObjectStore{values: map[string]memoryObject{}}
}
func (s *memoryObjectStore) PutPrivate(_ context.Context, key string, body io.Reader, size int64, contentType string) error {
	s.putCalls++
	value, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(value)) != size {
		return errors.New("size mismatch")
	}
	s.values[key] = memoryObject{body: append([]byte(nil), value...), contentType: contentType}
	return nil
}
func (s *memoryObjectStore) OpenPrivate(_ context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	value, ok := s.values[key]
	if !ok {
		return nil, ObjectInfo{}, errors.New("not found")
	}
	return io.NopCloser(bytes.NewReader(value.body)), ObjectInfo{Key: key, Size: int64(len(value.body)), ContentType: value.contentType}, nil
}
