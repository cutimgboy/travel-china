package poi

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"testing"
	"time"

	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

var _ platformaudit.Writer = (*memoryTx)(nil)

var (
	testCityID       = uuid.MustParse("60000000-0000-5000-8000-000000000001")
	testPOIID        = uuid.MustParse("90000000-0000-5000-8000-000000000001")
	testActorID      = uuid.MustParse("a0000000-0000-5000-8000-000000000001")
	testTypeID       = uuid.MustParse("1f000000-0000-5000-8000-000000000001")
	testCuisineID    = uuid.MustParse("2f000000-0000-5000-8000-000000000001")
	testShoppingID   = uuid.MustParse("3f000000-0000-5000-8000-000000000001")
	testExperienceID = uuid.MustParse("4f000000-0000-5000-8000-000000000001")
	testNow          = time.Date(2026, time.August, 10, 6, 30, 0, 0, time.UTC)
)

func TestCreateDraftCommitsPOIStatusAuditAndOutboxTogether(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	service := newTestService(tx)
	created, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
		CityID:    testCityID,
		Category:  CategoryRestaurant,
		CuisineID: id(testCuisineID),
		PriceCNY:  money(12880),
		SortOrder: 12,
	})
	if err != nil {
		t.Fatalf("CreateDraft() error = %v", err)
	}

	stored, ok := tx.pois[created.ID]
	if !ok {
		t.Fatal("created POI was not persisted")
	}
	if stored.PriceCNY == nil || *stored.PriceCNY != MoneyCNY(12880) {
		t.Fatalf("stored PriceCNY = %v, want 12880 fen", stored.PriceCNY)
	}
	if len(tx.statusLogs) != 1 || tx.statusLogs[0].Action != StatusActionCreated {
		t.Fatalf("status logs = %#v, want one created entry", tx.statusLogs)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "poi.created" {
		t.Fatalf("audits = %#v, want one poi.created entry", tx.audits)
	}
	if len(tx.outbox) != 1 || tx.outbox[0].Kind != "content.poi.draft.created" {
		t.Fatalf("outbox = %#v, want one content.poi.draft.created event", tx.outbox)
	}
	if tx.statusLogs[0].RequestID != "req-poi-test" || tx.audits[0].RequestID != "req-poi-test" {
		t.Fatalf("request IDs = (%q, %q), want req-poi-test", tx.statusLogs[0].RequestID, tx.audits[0].RequestID)
	}
	assertMutationSnapshots(t, tx.statusLogs[0], tx.audits[0], 0, 1, StatusDraft, false)
}

func TestAdminReadsAppendActorAndRequestMetadataAudit(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant, Status: StatusDraft, Version: 1}
	store := &memoryStore{tx: tx}
	service := NewService(
		store,
		func() uuid.UUID { return testTypeID },
		func() time.Time { return testNow },
		func(context.Context) RequestMetadata {
			return RequestMetadata{RequestID: "req-admin-read", ClientIP: netip.MustParseAddr("203.0.113.19")}
		},
	)
	actor := testActor()

	if _, err := service.GetDraft(context.Background(), actor, testPOIID); err != nil {
		t.Fatalf("GetDraft() error = %v", err)
	}
	if _, err := service.ListDrafts(context.Background(), actor, AdminListFilter{Limit: 25}); err != nil {
		t.Fatalf("ListDrafts() error = %v", err)
	}
	if _, err := service.ListDrafts(context.Background(), actor, AdminListFilter{CityID: &testCityID, Limit: 25}); err != nil {
		t.Fatalf("ListDrafts(filtered) error = %v", err)
	}
	if _, err := service.ListDictionaries(context.Background(), actor, "zh-CN", 25, nil); err != nil {
		t.Fatalf("ListDictionaries() error = %v", err)
	}
	if _, err := service.ListStatusLog(context.Background(), actor, testPOIID, 25, nil); err != nil {
		t.Fatalf("ListStatusLog() error = %v", err)
	}

	wantActions := []string{"poi.read", "poi.listed", "poi.searched", "poi.dictionaries.viewed", "poi.status_log.viewed"}
	if len(store.readAudits) != len(wantActions) {
		t.Fatalf("read audits = %d, want %d", len(store.readAudits), len(wantActions))
	}
	for index, entry := range store.readAudits {
		if entry.Action != wantActions[index] || entry.ActorID == nil || *entry.ActorID != actor.ID || entry.ActorName != actor.Name {
			t.Fatalf("read audit[%d] actor/action = %#v", index, entry)
		}
		if entry.RequestID != "req-admin-read" || entry.ClientIP != netip.MustParseAddr("203.0.113.19") || !entry.OccurredAt.Equal(testNow) {
			t.Fatalf("read audit[%d] metadata = %#v", index, entry)
		}
		if len(entry.AfterState) == 0 {
			t.Fatalf("read audit[%d] has empty safe filter state", index)
		}
	}
	if store.readAudits[0].ObjectKind != "poi" || store.readAudits[0].ObjectID != testPOIID {
		t.Fatalf("detail audit target = %#v", store.readAudits[0])
	}
	for _, entry := range store.readAudits[1:4] {
		if entry.ObjectID != uuid.Nil {
			t.Fatalf("collection audit object ID = %s, want nil UUID", entry.ObjectID)
		}
	}
	if store.readAudits[4].ObjectID != testPOIID {
		t.Fatalf("status-log audit object ID = %s, want %s", store.readAudits[4].ObjectID, testPOIID)
	}
	if string(store.readAudits[1].AfterState) == "" || string(store.readAudits[1].AfterState) == "null" {
		t.Fatalf("list audit safe filters = %s", store.readAudits[1].AfterState)
	}
}

func TestListDraftsNormalizesManagementFilterBeforeStore(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	store := &memoryStore{tx: tx}
	service := NewService(store, nil, nil, nil)
	dictionaryID := uuid.New()
	facilityID := uuid.New()

	if _, err := service.ListDrafts(context.Background(), testActor(), AdminListFilter{
		Keyword:      "  FoRbIdDeN City  ",
		DictionaryID: &dictionaryID,
		FacilityID:   &facilityID,
		Limit:        25,
	}); err != nil {
		t.Fatalf("ListDrafts() error = %v", err)
	}

	if store.listFilter.Keyword != "FoRbIdDeN City" {
		t.Fatalf("stored keyword = %q, want trimmed keyword", store.listFilter.Keyword)
	}
	if store.listFilter.Sort != AdminSortOrder {
		t.Fatalf("stored sort = %q, want %q", store.listFilter.Sort, AdminSortOrder)
	}
	if store.listFilter.DictionaryID == nil || *store.listFilter.DictionaryID != dictionaryID || store.listFilter.FacilityID == nil || *store.listFilter.FacilityID != facilityID {
		t.Fatalf("stored management IDs = %#v", store.listFilter)
	}
}

func TestAdminReadFailsClosedWhenAuditAppendFails(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("audit store unavailable")
	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant, Status: StatusDraft, Version: 1}
	store := &memoryStore{tx: tx, readAuditErr: wantErr}
	service := NewService(store, nil, nil, nil)

	_, err := service.GetDraft(context.Background(), testActor(), testPOIID)
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetDraft() error = %v, want %v", err, wantErr)
	}
}

func TestCreateAndUpdateDraftPreserveOpeningValidity(t *testing.T) {
	t.Parallel()
	from := time.Date(2026, time.August, 10, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	until := time.Date(2026, time.August, 11, 1, 0, 0, 0, time.UTC)
	tx := newMemoryTx()
	service := newTestService(tx)
	command := CreateDraft{CityID: testCityID, Category: CategoryRestaurant, OpeningPeriods: []OpeningPeriodInput{{Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0), ValidFrom: &from, ValidUntil: &until}}}
	created, err := service.CreateDraft(context.Background(), testActor(), command)
	if err != nil {
		t.Fatalf("CreateDraft() error = %v", err)
	}
	if got := created.OpeningPeriods[0]; got.ValidFrom == nil || got.ValidUntil == nil || !got.ValidFrom.Equal(from) || !got.ValidUntil.Equal(until) {
		t.Fatalf("created validity = %#v", got)
	}
	from = from.AddDate(1, 0, 0)
	if created.OpeningPeriods[0].ValidFrom.Equal(from) {
		t.Fatal("created opening validity aliases caller input")
	}
	updateFrom := time.Date(2026, time.August, 10, 23, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	updatedCommand := command
	updatedCommand.OpeningPeriods = append([]OpeningPeriodInput(nil), command.OpeningPeriods...)
	updatedCommand.OpeningPeriods[0].ValidFrom = &updateFrom
	updated, err := service.UpdateDraft(context.Background(), testActor(), created.ID, created.Version, UpdateDraft(updatedCommand))
	if err != nil {
		t.Fatalf("UpdateDraft() error = %v", err)
	}
	if got := updated.OpeningPeriods[0]; got.ValidFrom == nil || got.ValidUntil == nil || got.ValidFrom.Year() != 2026 || got.ValidFrom.Day() != 10 || got.ValidUntil.Day() != 11 {
		t.Fatalf("updated validity = %#v", got)
	}
}

func timePointer(value time.Time) *time.Time { return &value }

func TestCreateDraftRollsBackWhenTransactionFails(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("transaction unavailable")
	store := &memoryStore{tx: newMemoryTx(), beginErr: wantErr}
	service := NewService(store, func() uuid.UUID { return testPOIID }, func() time.Time { return testNow }, func(context.Context) RequestMetadata { return RequestMetadata{RequestID: "req-poi-test"} })
	_, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{CityID: testCityID, Category: CategoryAttraction})
	if !errors.Is(err, wantErr) {
		t.Fatalf("CreateDraft() error = %v, want %v", err, wantErr)
	}
	if len(store.tx.pois) != 0 || len(store.tx.statusLogs) != 0 || len(store.tx.audits) != 0 || len(store.tx.outbox) != 0 {
		t.Fatalf("failed transaction changed state: %#v", store.tx)
	}
}

func TestUpdateDraftRejectsCategoryMutation(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryAttraction, Status: StatusDraft, Version: 1}
	service := newTestService(tx)
	_, err := service.UpdateDraft(context.Background(), testActor(), testPOIID, 1, UpdateDraft{
		CityID:   testCityID,
		Category: CategoryMuseum,
	})
	assertDomainError(t, err, CodeCategoryLocked, "category")
	if tx.pois[testPOIID].Category != CategoryAttraction {
		t.Fatalf("category changed to %q", tx.pois[testPOIID].Category)
	}
	if len(tx.statusLogs) != 0 || len(tx.audits) != 0 || len(tx.outbox) != 0 {
		t.Fatal("rejected update emitted side effects")
	}
}

func TestUpdateDraftReturnsCurrentVersionOnConflict(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant, Status: StatusDraft, Version: 3}
	service := newTestService(tx)
	_, err := service.UpdateDraft(context.Background(), testActor(), testPOIID, 2, UpdateDraft{
		CityID:   testCityID,
		Category: CategoryRestaurant,
	})
	domainErr := assertDomainError(t, err, CodeVersionConflict, "version")
	if domainErr.Detail != "current_version=3" {
		t.Fatalf("Detail = %q, want current_version=3", domainErr.Detail)
	}
	if tx.pois[testPOIID].Version != 3 {
		t.Fatalf("stored Version = %d, want 3", tx.pois[testPOIID].Version)
	}
}

func TestUpdateDraftIncrementsVersionAndEmitsAtomicSideEffects(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryRestaurant, Status: StatusDraft, Version: 1}
	service := newTestService(tx)
	updated, err := service.UpdateDraft(context.Background(), testActor(), testPOIID, 1, UpdateDraft{
		CityID:    testCityID,
		Category:  CategoryRestaurant,
		CuisineID: id(testCuisineID),
		PriceCNY:  money(24600),
		SortOrder: 20,
	})
	if err != nil {
		t.Fatalf("UpdateDraft() error = %v", err)
	}
	if updated.Version != 2 || tx.pois[testPOIID].Version != 2 {
		t.Fatalf("versions = (%d, %d), want (2, 2)", updated.Version, tx.pois[testPOIID].Version)
	}
	if len(tx.statusLogs) != 1 || tx.statusLogs[0].BeforeVersion != 1 || tx.statusLogs[0].AfterVersion != 2 {
		t.Fatalf("status logs = %#v, want 1 -> 2", tx.statusLogs)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "poi.updated" {
		t.Fatalf("audits = %#v, want one poi.updated", tx.audits)
	}
	if len(tx.outbox) != 1 || tx.outbox[0].Kind != "content.poi.draft.updated" {
		t.Fatalf("outbox = %#v, want one content.poi.draft.updated", tx.outbox)
	}
	assertMutationSnapshots(t, tx.statusLogs[0], tx.audits[0], 1, 2, StatusDraft, false)
}

func TestSoftDeleteUsesOptimisticVersionAndKeepsAnAuditTrail(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	tx.pois[testPOIID] = POI{ID: testPOIID, CityID: testCityID, Category: CategoryEmbassy, Status: StatusDraft, Version: 1}
	service := newTestService(tx)
	if err := service.SoftDelete(context.Background(), testActor(), testPOIID, 1); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}
	deleted := tx.pois[testPOIID]
	if deleted.Status != StatusOffline || deleted.Version != 2 || deleted.DeletedAt == nil || deleted.DeletedByID == nil || *deleted.DeletedByID != testActorID {
		t.Fatalf("deleted POI = %#v, want offline version 2 with deletion governance", deleted)
	}
	if len(tx.statusLogs) != 1 || tx.statusLogs[0].Action != StatusActionDeleted {
		t.Fatalf("status logs = %#v, want deleted", tx.statusLogs)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "poi.deleted" {
		t.Fatalf("audits = %#v, want poi.deleted", tx.audits)
	}
	if len(tx.outbox) != 1 || tx.outbox[0].Kind != "content.poi.deleted" {
		t.Fatalf("outbox = %#v, want content.poi.deleted", tx.outbox)
	}
	assertMutationSnapshots(t, tx.statusLogs[0], tx.audits[0], 1, 2, StatusOffline, true)
}

func assertMutationSnapshots(t *testing.T, status StatusLog, audit AuditEntry, beforeVersion, afterVersion int64, afterStatus Status, deleted bool) {
	t.Helper()
	wantIP := netip.MustParseAddr("203.0.113.9")
	if status.ClientIP != wantIP || audit.ClientIP != wantIP || string(status.BeforeState) != string(audit.BeforeState) || string(status.AfterState) != string(audit.AfterState) {
		t.Fatalf("mutation log metadata/snapshots differ")
	}
	if beforeVersion == 0 {
		if status.BeforeState != nil || audit.BeforeState != nil {
			t.Fatal("create before snapshots must be nil")
		}
	} else {
		var before auditSnapshot
		if err := json.Unmarshal(status.BeforeState, &before); err != nil || before.Version != beforeVersion {
			t.Fatalf("before snapshot = %#v, %v", before, err)
		}
	}
	var after auditSnapshot
	if err := json.Unmarshal(status.AfterState, &after); err != nil || after.Version != afterVersion || after.Status != afterStatus {
		t.Fatalf("after snapshot = %#v, %v", after, err)
	}
	if deleted != (after.DeletedAt != nil && after.DeletedByID != nil) {
		t.Fatalf("deleted governance = %#v", after)
	}
}

func TestCreateDraftFromImportCanOnlyCreateANewDraft(t *testing.T) {
	t.Parallel()

	var _ ImportTarget = (*Service)(nil)
	tx := newMemoryTx()
	service := newTestService(tx)
	importRecordID := uuid.MustParse("84000000-0000-5000-8000-000000000010")
	created, err := service.CreateDraftFromImport(context.Background(), testActor(), ImportDraft{
		ImportRecordID: importRecordID,
		CityID:         testCityID,
		Category:       CategoryRestaurant,
		Location:       nil,
		PriceCNY:       money(8800),
		CuisineID:      id(testCuisineID),
		IsHalal:        boolValue(false),
		IsVegetarian:   boolValue(false),
		SortOrder:      5,
		Translations:   []TranslationInput{{Locale: "zh", FieldCode: "name", Content: "已核验名称"}},
		OpeningPeriods: []OpeningPeriodInput{{
			Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0),
		}},
	})
	if err != nil {
		t.Fatalf("CreateDraftFromImport() error = %v", err)
	}
	if created.ID != importPOIID(importRecordID) || created.Status != StatusDraft || created.Version != 1 {
		t.Fatalf("created = %#v, want a new version-1 draft", created)
	}
	if len(created.Translations) != 1 || created.Translations[0].Content != "已核验名称" || len(created.OpeningPeriods) != 1 || created.OpeningPeriods[0].Weekday != 1 {
		t.Fatalf("reviewed import relations = %#v/%#v, want translated name and opening period", created.Translations, created.OpeningPeriods)
	}
	if tx.updateAttempts != 0 {
		t.Fatalf("import attempted %d existing-POI updates", tx.updateAttempts)
	}
}

func TestDraftPhoneLifecycleAndAuditSnapshot(t *testing.T) {
	t.Parallel()

	phone := "+86 (755) 1234-5678"
	tx := newMemoryTx()
	service := newTestService(tx)
	created, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{CityID: testCityID, Category: CategoryRestaurant, Phone: &phone})
	if err != nil {
		t.Fatalf("CreateDraft() error = %v", err)
	}
	phone = "+1 212 555 0100"
	if created.Phone == nil || *created.Phone != "+86 (755) 1234-5678" || created.PhoneNormalized == nil || *created.PhoneNormalized != "+8675512345678" {
		t.Fatalf("created phone = (%v, %v)", created.Phone, created.PhoneNormalized)
	}
	updated, err := service.UpdateDraft(context.Background(), testActor(), created.ID, created.Version, UpdateDraft{CityID: testCityID, Category: CategoryRestaurant})
	if err != nil {
		t.Fatalf("UpdateDraft() error = %v", err)
	}
	if updated.Phone != nil || updated.PhoneNormalized != nil {
		t.Fatalf("cleared phone = (%v, %v)", updated.Phone, updated.PhoneNormalized)
	}
	var before, after auditSnapshot
	if err := json.Unmarshal(tx.audits[len(tx.audits)-1].BeforeState, &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(tx.audits[len(tx.audits)-1].AfterState, &after); err != nil {
		t.Fatal(err)
	}
	if before.Phone == nil || *before.Phone != "+86 (755) 1234-5678" || after.Phone != nil {
		t.Fatalf("audit phone = (%v, %v)", before.Phone, after.Phone)
	}
}

func TestImportAndCandidatePhoneUsePublicAndNormalizedValues(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	store := &memoryStore{tx: tx}
	service := NewService(store, func() uuid.UUID { return testPOIID }, func() time.Time { return testNow }, nil)
	phone := "+86 (755) 1234-5678"
	created, err := service.CreateDraftFromImport(context.Background(), testActor(), ImportDraft{ImportRecordID: uuid.MustParse("84000000-0000-5000-8000-000000000011"), CityID: testCityID, Category: CategoryRestaurant, Phone: &phone})
	if err != nil {
		t.Fatalf("CreateDraftFromImport() error = %v", err)
	}
	if created.Phone == nil || *created.Phone != phone {
		t.Fatalf("import phone = %v, want %q", created.Phone, phone)
	}
	if _, err := service.FindCandidates(context.Background(), CandidateQuery{CityID: testCityID, NormalizedName: "different", Phone: &phone}); err != nil {
		t.Fatalf("FindCandidates() error = %v", err)
	}
	if store.candidateQuery.Phone == nil || *store.candidateQuery.Phone != "+8675512345678" {
		t.Fatalf("candidate phone = %v, want normalized E.164", store.candidateQuery.Phone)
	}
	fields, err := service.CurrentComparableFields(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fields.Phone == nil || *fields.Phone != phone {
		t.Fatalf("comparable phone = %v, want %q", fields.Phone, phone)
	}
}

// This catches import-decision retries creating a second formal POI after the
// caller failed to persist its own resolution. The idempotency must survive
// process restarts in the POI aggregate identity, not an importing cache.
func TestCreateDraftFromImportReturnsOneDurablePOIForTheSameImportRecord(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	service := NewService(&memoryStore{tx: tx}, uuid.New, func() time.Time { return testNow }, nil)
	importRecordID := uuid.MustParse("84000000-0000-5000-8000-000000000001")
	command := ImportDraft{
		ImportRecordID: importRecordID,
		CityID:         testCityID,
		Category:       CategoryRestaurant,
		CuisineID:      id(testCuisineID),
		Translations:   []TranslationInput{{Locale: "zh", FieldCode: "name", Content: "已核验名称"}},
	}

	first, err := service.CreateDraftFromImport(context.Background(), testActor(), command)
	if err != nil {
		t.Fatalf("first CreateDraftFromImport: %v", err)
	}
	// A fresh service instance models the importing caller retrying after its
	// own commit failed; no process-local result cache may participate.
	retryService := NewService(&memoryStore{tx: tx}, uuid.New, func() time.Time { return testNow }, nil)
	second, err := retryService.CreateDraftFromImport(context.Background(), testActor(), command)
	if err != nil {
		t.Fatalf("caller retry CreateDraftFromImport: %v", err)
	}
	wantID := uuid.MustParse("b0113d2b-230d-5f5a-9351-06f1e40515fa")
	if first.ID != wantID || second.ID != wantID {
		t.Fatalf("POI identities = %s/%s, want stable %s", first.ID, second.ID, wantID)
	}
	if len(tx.pois) != 1 || len(tx.statusLogs) != 1 || len(tx.audits) != 1 || len(tx.outbox) != 1 {
		t.Fatalf("retry created duplicate aggregate side effects: pois=%d logs=%d audits=%d outbox=%d", len(tx.pois), len(tx.statusLogs), len(tx.audits), len(tx.outbox))
	}
}

func TestCreateDraftFromImportRejectsNilImportRecordID(t *testing.T) {
	_, err := newTestService(newMemoryTx()).CreateDraftFromImport(context.Background(), testActor(), ImportDraft{CityID: testCityID, Category: CategoryRestaurant})
	assertDomainError(t, err, CodeFieldInvalid, "importRecordId")
}

// This catches link_existing comparisons silently omitting Chinese reviewed
// text or structured hours, causing operators to miss differences or suggest
// only a partial canonical POI update.
func TestCurrentComparableFieldsExposeChineseTextAndOpeningPeriods(t *testing.T) {
	t.Parallel()

	tx := newMemoryTx()
	service := newTestService(tx)
	phone := "+86 (755) 1234-5678"
	price := MoneyCNY(12800)
	created, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{
		CityID: testCityID, Category: CategoryRestaurant, CuisineID: id(testCuisineID), Phone: &phone, PriceCNY: &price,
		Translations: []TranslationInput{
			{Locale: "zh", FieldCode: "name", Content: "海港餐厅"},
			{Locale: "zh", FieldCode: "address", Content: "测试路 1 号"},
			{Locale: "zh", FieldCode: "summary", Content: "已核验摘要"},
		},
		OpeningPeriods: []OpeningPeriodInput{{Weekday: 1, OpensAt: testTimeOfDay(9, 0), ClosesAt: testTimeOfDay(17, 0)}},
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	fields, err := service.CurrentComparableFields(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("CurrentComparableFields: %v", err)
	}
	if fields.ChineseName != "海港餐厅" || fields.ChineseAddress != "测试路 1 号" || fields.ChineseSummary != "已核验摘要" {
		t.Fatalf("Chinese comparable text = %#v", fields)
	}
	if len(fields.OpeningPeriods) != 1 || fields.OpeningPeriods[0].Weekday != 1 || fields.Phone == nil || *fields.Phone != phone || fields.PriceCNY == nil || *fields.PriceCNY != price || fields.CuisineID == nil || *fields.CuisineID != testCuisineID {
		t.Fatalf("comparable operational fields = %#v", fields)
	}
}

func TestCurrentComparableFieldsRejectsSoftDeletedPOI(t *testing.T) {
	t.Parallel()
	tx := newMemoryTx()
	service := newTestService(tx)
	created, err := service.CreateDraft(context.Background(), testActor(), CreateDraft{CityID: testCityID, Category: CategoryRestaurant, CuisineID: id(testCuisineID)})
	if err != nil {
		t.Fatal(err)
	}
	deleted := tx.pois[created.ID]
	deletedAt := testNow.Add(time.Minute)
	deleted.DeletedAt = &deletedAt
	tx.pois[created.ID] = deleted

	if _, err := service.CurrentComparableFields(context.Background(), created.ID); err == nil {
		t.Fatal("CurrentComparableFields returned a soft-deleted POI")
	} else {
		assertDomainError(t, err, CodeReferenceDeleted, "id")
	}
}

func newTestService(tx *memoryTx) *Service {
	return NewService(
		&memoryStore{tx: tx},
		func() uuid.UUID { return testPOIID },
		func() time.Time { return testNow },
		func(context.Context) RequestMetadata {
			return RequestMetadata{RequestID: "req-poi-test", ClientIP: netip.MustParseAddr("203.0.113.9")}
		},
	)
}

func testActor() Actor { return Actor{ID: testActorID, Name: "POI test operator"} }

func boolValue(value bool) *bool { return &value }

func assertDomainError(t *testing.T, err error, code, field string) *DomainError {
	t.Helper()
	var domainErr *DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != code || domainErr.Field != field {
		t.Fatalf("DomainError = (%q, %q), want (%q, %q)", domainErr.Code, domainErr.Field, code, field)
	}
	return domainErr
}

type memoryStore struct {
	tx             *memoryTx
	beginErr       error
	candidateQuery CandidateQuery
	readAuditErr   error
	readAudits     []AuditEntry
	listFilter     AdminListFilter
}

func (s *memoryStore) InTx(ctx context.Context, fn func(context.Context, TxStore) error) error {
	if s.beginErr != nil {
		return s.beginErr
	}
	return fn(ctx, s.tx)
}

func (s *memoryStore) FindCandidates(_ context.Context, query CandidateQuery) ([]CandidateSummary, error) {
	s.candidateQuery = query
	return nil, nil
}

func (s *memoryStore) GetPOI(ctx context.Context, id uuid.UUID) (POI, error) {
	return s.tx.GetPOI(ctx, id)
}

func (s *memoryStore) AppendAudit(_ context.Context, entry AuditEntry) error {
	if s.readAuditErr != nil {
		return s.readAuditErr
	}
	s.readAudits = append(s.readAudits, entry)
	return nil
}

func (s *memoryStore) CurrentComparableFields(_ context.Context, id uuid.UUID) (ComparableFields, error) {
	value, err := s.tx.GetPOI(context.Background(), id)
	if err != nil {
		return ComparableFields{}, err
	}
	return ComparableFieldsFromPOI(value), nil
}
func (s *memoryStore) ListDrafts(_ context.Context, filter AdminListFilter) (POIPage, error) {
	s.listFilter = filter
	values := make([]POI, 0, len(s.tx.pois))
	for _, v := range s.tx.pois {
		values = append(values, v)
	}
	return POIPage{Items: values}, nil
}
func (s *memoryStore) ListDictionaries(context.Context, string, int, *DictionaryCursor) (DictionaryPage, error) {
	return DictionaryPage{}, nil
}
func (s *memoryStore) ListEditorReferences(context.Context, string, int, *EditorReferenceCursor) (EditorReferencePage, error) {
	return EditorReferencePage{}, nil
}
func (s *memoryStore) ListStatusLog(context.Context, uuid.UUID, int, *StatusLogCursor) (StatusLogPage, error) {
	return StatusLogPage{Items: s.tx.statusLogs}, nil
}

type memoryTx struct {
	city           ReferenceState
	dictionaries   map[uuid.UUID]DictionaryRef
	media          map[uuid.UUID]MediaReferenceState
	pois           map[uuid.UUID]POI
	translations   map[uuid.UUID][]Translation
	openingPeriods map[uuid.UUID][]OpeningPeriod
	statusLogs     []StatusLog
	audits         []AuditEntry
	outbox         []OutboxEvent
	updateAttempts int
}

func newMemoryTx() *memoryTx {
	return &memoryTx{
		city: ReferenceState{Exists: true},
		dictionaries: map[uuid.UUID]DictionaryRef{
			testTypeID:       {ID: testTypeID, Kind: DictionaryType, Category: CategoryAttraction, Active: true},
			testCuisineID:    {ID: testCuisineID, Kind: DictionaryCuisine, Active: true},
			testShoppingID:   {ID: testShoppingID, Kind: DictionaryShoppingType, Active: true},
			testExperienceID: {ID: testExperienceID, Kind: DictionaryExperienceCategory, Active: true},
		},
		media:          make(map[uuid.UUID]MediaReferenceState),
		pois:           make(map[uuid.UUID]POI),
		translations:   make(map[uuid.UUID][]Translation),
		openingPeriods: make(map[uuid.UUID][]OpeningPeriod),
	}
}

func (tx *memoryTx) LockCity(context.Context, uuid.UUID) (ReferenceState, error) {
	return tx.city, nil
}

func (tx *memoryTx) LockDictionary(_ context.Context, _ DictionaryKind, id uuid.UUID) (DictionaryRef, error) {
	return tx.dictionaries[id], nil
}

func (tx *memoryTx) LockMedia(_ context.Context, id uuid.UUID) (MediaReferenceState, error) {
	return tx.media[id], nil
}

func (tx *memoryTx) GetPOI(_ context.Context, id uuid.UUID) (POI, error) {
	poi, ok := tx.pois[id]
	if !ok {
		return POI{}, &DomainError{Code: CodeReferenceNotFound, Field: "id"}
	}
	if values, exists := tx.translations[id]; exists {
		poi.Translations = append([]Translation(nil), values...)
	}
	if values, exists := tx.openingPeriods[id]; exists {
		poi.OpeningPeriods = append([]OpeningPeriod(nil), values...)
	}
	return poi, nil
}

func (tx *memoryTx) CreatePOI(_ context.Context, value POI) error {
	tx.pois[value.ID] = value
	return nil
}

func (tx *memoryTx) UpdatePOI(_ context.Context, value POI, expectedVersion int64) (bool, error) {
	tx.updateAttempts++
	current, ok := tx.pois[value.ID]
	if !ok || current.Version != expectedVersion || current.DeletedAt != nil {
		return false, nil
	}
	tx.pois[value.ID] = value
	return true, nil
}

func (tx *memoryTx) ReplaceTranslations(_ context.Context, poiID uuid.UUID, values []Translation) error {
	tx.translations[poiID] = append([]Translation(nil), values...)
	return nil
}

func (tx *memoryTx) ReplaceOpeningPeriods(_ context.Context, poiID uuid.UUID, values []OpeningPeriod) error {
	tx.openingPeriods[poiID] = append([]OpeningPeriod(nil), values...)
	return nil
}

func (tx *memoryTx) ReplaceMedia(context.Context, uuid.UUID, []MediaLink) error {
	return nil
}

func (tx *memoryTx) ReplaceFacilities(context.Context, uuid.UUID, []FacilityLink) error {
	return nil
}

func (tx *memoryTx) ReplaceEmbassy(context.Context, uuid.UUID, *Embassy) error {
	return nil
}

func (tx *memoryTx) AppendStatusLog(_ context.Context, entry StatusLog) error {
	tx.statusLogs = append(tx.statusLogs, entry)
	return nil
}

func (tx *memoryTx) AppendAudit(_ context.Context, entry AuditEntry) error {
	tx.audits = append(tx.audits, entry)
	return nil
}

func (tx *memoryTx) EnqueueOutbox(_ context.Context, event OutboxEvent) error {
	tx.outbox = append(tx.outbox, event)
	return nil
}
