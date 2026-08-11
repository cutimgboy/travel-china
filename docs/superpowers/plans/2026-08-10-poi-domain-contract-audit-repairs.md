# POI Domain, Contract, and Audit Repairs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Repair POI audit history, opening-period validity, aggregate read consistency, public primary phone data, and localized media metadata before Admin, publishing, and import review work continues.

**Architecture:** Keep `content/poi` as the single write boundary and the PostgreSQL adapter private. Task 17 first adds versioned aggregate audit snapshots, request metadata, calendar-date input, and repeatable-read aggregate loading; Task 18 then adds the single public phone across schema/domain/contracts and extends the audit snapshot, while replacing scalar media alt text with explicit locale rows.

**Tech Stack:** Go 1.26.5, pgx/v5, sqlc, Goose, PostgreSQL 16/PostGIS 3.4, OpenAPI 3.0.3, oapi-codegen, Orval, TypeScript, Testcontainers.

## Global Constraints

- Read `docs/README.md`, `CONTEXT.md`, the approved repair design, and the active ticket/trace before changing behavior.
- Do not modify the closed Task 2, 3, 4, or 15 traces; every repair uses its own ticket and trace.
- Database migrations must not contain `FOREIGN KEY`, `REFERENCES`, or `ON DELETE CASCADE`.
- OpenAPI is the only HTTP contract; never hand-edit `backend/gen/**` or `packages/api-client/src/generated/**`.
- `UpdateDraft` remains a full aggregate replacement; Task 5 will merge omitted HTTP fields before calling it.
- `phone_normalized` is backend-derived, non-public, and non-unique.
- Media alt text never receives an assumed/default locale.
- Each task follows RED -> GREEN -> refactor, passes independent spec and quality review, and closes its own trace before unblocking the next task.
- Run PostGIS tests with `DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock` and `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` when the local Docker context requires them; do not commit these environment values.

---

### Task 1: Repair audit history, opening dates, and aggregate read consistency

**Ticket:** `poi-backend/17-repair-poi-audit-opening-read-consistency`

**Files:**

- Create: `db/migrations/00006_poi_audit_snapshots.sql`
- Create: `backend/internal/content/poi/audit_snapshot.go`
- Create: `backend/internal/content/poi/audit_snapshot_test.go`
- Modify: `contracts/openapi/common.yaml`
- Modify: `backend/tests/contract/openapi_test.go`
- Modify generated: `backend/gen/adminapi/**`, `backend/gen/publicapi/**`, `packages/api-client/src/generated/admin/**`, `packages/api-client/src/generated/public/**`
- Modify: `backend/internal/content/poi/commands.go`
- Modify: `backend/internal/content/poi/model.go`
- Modify: `backend/internal/content/poi/validation.go`
- Modify: `backend/internal/content/poi/validation_test.go`
- Modify: `backend/internal/content/poi/service.go`
- Modify: `backend/internal/content/poi/service_test.go`
- Modify: `backend/internal/platform/audit/writer.go`
- Modify: `backend/internal/content/queries/poi_audit.sql`
- Modify: `backend/internal/content/postgres/poi_repository.go`
- Modify generated: `backend/internal/content/postgres/dbgen/**`
- Modify: `backend/internal/content/postgres/poi_repository_test.go`
- Modify: `backend/tests/integration/migrations_test.go`
- Modify: `.scratch/poi-backend/map.md`
- Create/update: `.trace/poi-backend/17-repair-poi-audit-opening-read-consistency/**`

**Interfaces:**

- Produces:

```go
type RequestMetadata struct {
    RequestID string
    ClientIP  netip.Addr // invalid Addr means no network source
}

type RequestMetadataProvider func(context.Context) RequestMetadata

type OpeningPeriodInput struct {
    Weekday         int16
    OpensAt         time.Time
    ClosesAt        time.Time
    CrossesMidnight bool
    ValidFrom       *time.Time
    ValidUntil      *time.Time
}
```

- Changes `poi.NewService` and `postgres.NewPOIService` to accept `RequestMetadataProvider` instead of `RequestIDProvider`.
- Changes `platform/audit.Entry` and `poi.StatusLog` to carry `BeforeState`, `AfterState json.RawMessage`, and `ClientIP netip.Addr`; adapters persist an invalid address as SQL `NULL`.
- Keeps the audit DTO private to `content/poi`; `auditState(*POI) (json.RawMessage, error)` emits deterministic `snapshotVersion: 1` JSON.
- `Store.GetPOI` semantics become “one repeatable-read aggregate snapshot”; `TxStore.GetPOI` stays on the caller's existing transaction.

- [ ] **Step 1: Create and claim the Task 17 trace before behavior changes**

Create `.trace/poi-backend/17-repair-poi-audit-opening-read-consistency/task.json` from the ticket with base commit equal to current `HEAD`. Include acceptance checks listed below, validate it, set the ticket to `claimed`, and commit the trace/ticket as the first Task 17 implementation commit with trailer:

```text
Task-ID: poi-backend/17-repair-poi-audit-opening-read-consistency
```

- [ ] **Step 2: Write the failing migration assertions**

In `backend/tests/integration/migrations_test.go`, change the expected Goose version from `5` to `6` and add assertions equivalent to:

```go
assertColumns(t, ctx, db, "content", "poi_status_log",
    "before_state", "after_state", "client_ip")
assertConstraintRejects(t, ctx, db,
    `INSERT INTO content.poi_status_log
      (id, poi_id, action, request_id, occurred_at)
      VALUES (gen_random_uuid(), gen_random_uuid(), 'updated', 'req-empty-state', now())`)
```

Also assert `before_state`/`after_state` are `jsonb`, `client_ip` is `inet`, and the existing full `down -> 0 -> up` cycle reaches version 6.

- [ ] **Step 3: Run the migration test and verify RED**

Run:

```bash
cd backend && go test ./tests/integration -run TestMigrations -count=1
```

Expected: FAIL because migration version 6 and the three status-log columns do not exist.

- [ ] **Step 4: Add migration 00006 and verify GREEN**

Create `db/migrations/00006_poi_audit_snapshots.sql` with Goose Up/Down statements. Up adds:

```sql
ALTER TABLE content.poi_status_log
    ADD COLUMN before_state jsonb,
    ADD COLUMN after_state jsonb,
    ADD COLUMN client_ip inet,
    ADD CONSTRAINT poi_status_log_state_present_check
        CHECK (before_state IS NOT NULL OR after_state IS NOT NULL);
```

Down drops the check and the three columns in reverse order. Run the Step 3 command and expect PASS.

- [ ] **Step 5: Write failing OpenAPI tests for validity dates**

Add `TestPoiOpeningPeriodsExposeCalendarValidity` to `backend/tests/contract/openapi_test.go`. Assert `PoiOpeningPeriod` has optional `validFrom` and `validUntil`, both have type `string` and format `date`, and neither changes the existing required list.

- [ ] **Step 6: Run the contract test and verify RED**

Run:

```bash
cd backend && go test ./tests/contract -run TestPoiOpeningPeriodsExposeCalendarValidity -count=1
```

Expected: FAIL because the two properties are absent.

- [ ] **Step 7: Add the OpenAPI date fields and regenerate clients**

Add to `PoiOpeningPeriod.properties` in `contracts/openapi/common.yaml`:

```yaml
validFrom:
  type: string
  format: date
validUntil:
  type: string
  format: date
```

Run `make api-generate`. Do not manually edit generated files.

- [ ] **Step 8: Verify the contract and generated output**

Run:

```bash
cd backend && go test ./tests/contract -count=1
cd .. && make api-check
pnpm --filter @travel-china/api-client typecheck
```

Expected: all commands PASS and a second generation produces no diff.

- [ ] **Step 9: Write failing domain tests for opening-date preservation and order**

Extend `validation_test.go` with `ValidFrom=2026-08-10`, `ValidUntil=2026-08-09` and expect `CodeFieldInvalid` on `openingPeriods.validUntil`. Extend `service_test.go` so a valid range survives `CreateDraft`, then survives `UpdateDraft` unchanged.

- [ ] **Step 10: Run the focused domain tests and verify RED**

Run:

```bash
cd backend && go test ./internal/content/poi -run 'TestCreateDraftRejectsInvalidOpeningPeriods|Test.*Opening.*Valid' -count=1
```

Expected: compile failure or assertion failure because `OpeningPeriodInput` lacks the fields.

- [ ] **Step 11: Implement domain date fields and validation**

Add `ValidFrom`, `ValidUntil *time.Time` to `OpeningPeriodInput`. In `validateOpeningPeriods`, compare calendar dates only and return:

```go
domainError(CodeFieldInvalid, "openingPeriods.validUntil", fmt.Sprintf("item %d precedes validFrom", index))
```

Copy both fields into `OpeningPeriod` in `replaceOwnedRelations`; clone pointers so caller mutation cannot change the aggregate.

- [ ] **Step 12: Run domain tests and verify GREEN**

Run `cd backend && go test ./internal/content/poi -count=1`. Expected: PASS.

- [ ] **Step 13: Write failing audit snapshot unit tests**

Create `audit_snapshot_test.go` with three assertions:

1. `auditState(nil)` returns nil JSON.
2. A restaurant aggregate serializes `snapshotVersion`, core fields, price, translations, opening validity, media translations, facilities and embassy deterministically.
3. Reordering semantically unordered input collections produces byte-identical JSON after canonical sorting.

In `service_test.go`, assert create has nil before/full after, update has full before/full after, delete has pre-delete/full deleted after, and `RequestMetadata{RequestID:"req-poi-test", ClientIP: netip.MustParseAddr("203.0.113.9")}` reaches both status and global audit entries.

- [ ] **Step 14: Run the audit tests and verify RED**

Run:

```bash
cd backend && go test ./internal/content/poi -run 'TestAuditState|Test.*Audit' -count=1
```

Expected: compile failure because snapshot state and request metadata do not exist.

- [ ] **Step 15: Implement the private snapshot and metadata boundary**

In `audit_snapshot.go`, define private JSON structs with explicit field tags and `SnapshotVersion int`. Sort copied collections by these keys before marshaling: translation `(locale, fieldCode, id)`, opening `(weekday, periodOrder, validFrom, id)`, media `(purpose, sortOrder, id)`, media translation `(locale, id)`, facility `(sortOrder, facilityId)`.

Change `appendMutation` to:

```go
func (s *Service) appendMutation(
    ctx context.Context,
    tx TxStore,
    actor Actor,
    before *POI,
    after POI,
    statusAction StatusAction,
    auditAction, eventKind string,
) error
```

Marshal before/after once, reuse the bytes for both logs, fetch request metadata once, then enqueue the existing version-only Outbox event. Create passes `nil`; update and delete pass `&current`.

- [ ] **Step 16: Run all POI domain tests and verify GREEN**

Run `cd backend && go test ./internal/content/poi -count=1`. Expected: PASS, including rollback behavior in the memory store.

- [ ] **Step 17: Write failing PostgreSQL audit/date round-trip tests**

Extend `poi_repository_test.go` to create and update an aggregate containing effective dates and media translations. Query both `content.poi_status_log` and `platform.audit_log`; decode JSON and assert the old/new price, opening validity, dictionary IDs and media alt text. Assert `client_ip = '203.0.113.9'::inet`. For rollback proof, install a test-only `BEFORE INSERT` trigger on `platform.audit_log` whose function raises `audit failure`, invoke `UpdateDraft`, then assert POI version, relations, status-log count and Outbox count remain unchanged; drop the trigger/function in test cleanup.

- [ ] **Step 18: Run the PostgreSQL tests and verify RED**

Run:

```bash
cd backend && go test ./internal/content/postgres -run 'Test.*Audit|Test.*Opening' -count=1
```

Expected: FAIL because queries still persist version-only state and omit IP/date input mapping.

- [ ] **Step 19: Update audit SQL, adapter mapping, and regenerate sqlc**

Change both inserts in `poi_audit.sql` to include `before_state`, `after_state`, and `client_ip`. Infer IP as text before casting so nullable sqlc mapping stays explicit:

```sql
sqlc.narg(client_ip)::text::inet
```

Pass `json.RawMessage` states directly and `pgText(entry.ClientIP.String())` only for a valid address. Map `OpeningPeriodInput.ValidFrom/ValidUntil` through existing `pgDatePointer` and keep the existing read mapping. Run `make sqlc-generate` and `make sqlc-compile`.

- [ ] **Step 20: Run audit/date PostgreSQL tests and verify GREEN**

Run the Step 18 command. Expected: PASS.

- [ ] **Step 21: Write a deterministic failing aggregate-snapshot concurrency test**

Add a pgx `QueryTracer` in `poi_repository_test.go`. Its `TraceQueryEnd` detects the root `-- name: GetPOI` query, signals `rootRead`, and blocks on `continueRead`. The test then commits a version-2 translation replacement through another pool, releases `continueRead`, and asserts the returned aggregate is entirely version 1 rather than root version 1 plus version-2 translations.

- [ ] **Step 22: Run the concurrency test and verify RED**

Run:

```bash
cd backend && go test ./internal/content/postgres -run TestGetPOIUsesOneDatabaseSnapshot -count=1
```

Expected: FAIL with an old root version and new relation content under the current pool-per-query implementation.

- [ ] **Step 23: Implement repeatable-read aggregate loading**

Change only external `poiRepository.GetPOI`:

```go
tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
    IsoLevel:   pgx.RepeatableRead,
    AccessMode: pgx.ReadOnly,
})
value, err := getPOIAggregate(ctx, r.queries.WithTx(tx), id)
// rollback on every error; commit before returning value
```

Do not open a nested transaction from `poiTxStore.GetPOI`.

- [ ] **Step 24: Run the concurrency and full adapter suites**

Run:

```bash
cd backend && go test ./internal/content/postgres -run TestGetPOIUsesOneDatabaseSnapshot -count=1
go test -race ./internal/content/poi ./internal/content/postgres
```

Expected: PASS.

- [ ] **Step 25: Run Task 17 acceptance gates**

Run from the repository root:

```bash
make api-check
make check-no-foreign-keys
make db-test
make backend-check
git diff --check
```

Expected: every command exits 0; `git status --short` shows only intended Task 17 files.

- [ ] **Step 26: Commit, independently review, and close Task 17**

Commit implementation files with the exact Task-ID trailer, run independent spec/code-quality review, repair any Important/Critical findings in a new trace if the Task 17 trace has already closed, generate `result.json`, validate with `--check-git`, and make the separate `chore(trace): close ...` commit.

---

### Task 2: Complete public primary phone and localized media contract

**Ticket:** `poi-backend/18-complete-poi-phone-media-contract`

**Files:**

- Create: `db/migrations/00007_poi_primary_phone.sql`
- Modify: `contracts/openapi/common.yaml`
- Modify: `contracts/openapi/admin-v1.yaml`
- Modify: `backend/tests/contract/openapi_test.go`
- Modify generated: `backend/gen/adminapi/**`, `backend/gen/publicapi/**`, `packages/api-client/src/generated/admin/**`, `packages/api-client/src/generated/public/**`
- Modify: `backend/internal/content/poi/commands.go`
- Modify: `backend/internal/content/poi/model.go`
- Modify: `backend/internal/content/poi/validation.go`
- Modify: `backend/internal/content/poi/validation_test.go`
- Modify: `backend/internal/content/poi/service.go`
- Modify: `backend/internal/content/poi/service_test.go`
- Modify: `backend/internal/content/poi/import_target.go`
- Modify: `backend/internal/content/poi/audit_snapshot.go`
- Modify: `backend/internal/content/poi/audit_snapshot_test.go`
- Modify: `backend/internal/content/queries/pois.sql`
- Modify: `backend/internal/content/postgres/poi_repository.go`
- Modify generated: `backend/internal/content/postgres/dbgen/**`
- Modify: `backend/internal/content/postgres/poi_repository_test.go`
- Modify: `backend/tests/integration/migrations_test.go`
- Modify: `.scratch/poi-backend/map.md`
- Create/update: `.trace/poi-backend/18-complete-poi-phone-media-contract/**`

**Interfaces:**

- Produces:

```go
type CreateDraft struct {
    // existing fields
    Phone *string
}

type POI struct {
    // existing fields
    Phone           *string
    PhoneNormalized *string
}

type PoiMediaTranslation struct { // OpenAPI schema
    Locale  Locale
    Title   *string
    AltText string
}
```

- `normalizePhone(*string) (display *string, normalized *string, err error)` trims the display value, removes only ASCII whitespace plus `-`, `.`, `(`, `)`, requires leading `+`, and requires 8-15 digits with a non-zero country-code first digit.
- `CandidateQuery.Phone` accepts a display-form international phone and is normalized by `Service.FindCandidates`; `CandidateSummary.Phone` returns the verified display phone; `ComparableFields.Phone` and `ImportDraft.Phone` become optional.
- Admin create/update accept optional public `phone`; update additionally accepts explicit JSON `null`. `PoiDetail.phone` is optional for both Admin and Public. No schema contains `phoneNormalized`.

- [ ] **Step 1: Create and claim the Task 18 trace**

Create/validate the Task 18 `task.json` at current `HEAD`, set the ticket to `claimed`, and commit those work items with trailer:

```text
Task-ID: poi-backend/18-complete-poi-phone-media-contract
```

- [ ] **Step 2: Write failing migration assertions for the phone pair**

Update the expected Goose version to `7`. Add assertions that `content.pois.phone` and `phone_normalized` exist, the pair constraint rejects one-sided values, malformed normalized values are rejected, two POIs may share the same normalized number, and `content.pois_phone_normalized_idx` exists but is not unique.

- [ ] **Step 3: Run migration tests and verify RED**

Run `cd backend && go test ./tests/integration -run TestMigrations -count=1`. Expected: FAIL because migration 7 and phone columns are absent.

- [ ] **Step 4: Add migration 00007 and verify GREEN**

Create a reversible migration whose Up includes:

```sql
ALTER TABLE content.pois
    ADD COLUMN phone text,
    ADD COLUMN phone_normalized text,
    ADD CONSTRAINT pois_phone_pair_check
      CHECK ((phone IS NULL) = (phone_normalized IS NULL)),
    ADD CONSTRAINT pois_phone_display_check
      CHECK (phone IS NULL OR (phone = btrim(phone) AND length(phone) BETWEEN 8 AND 50)),
    ADD CONSTRAINT pois_phone_normalized_check
      CHECK (phone_normalized IS NULL OR phone_normalized ~ '^\+[1-9][0-9]{7,14}$');

CREATE INDEX pois_phone_normalized_idx
    ON content.pois (phone_normalized)
    WHERE phone_normalized IS NOT NULL;
```

Down drops the index, constraints, and columns. Re-run Step 3 and expect PASS.

- [ ] **Step 5: Write failing phone and media OpenAPI tests**

Add assertions that:

- `PoiDetail.phone` exists and `PoiSummary.phone` does not.
- `CreatePoiRequest.phone` and nullable `UpdatePoiRequest.phone` exist.
- No schema property is named `phoneNormalized`.
- `PoiMedia` requires `translations`, exposes optional `cropFocusX/Y` bounded 0..1, and no longer has scalar `altText`.
- `PoiMediaTranslation` requires `locale` and `altText`, with optional `title` and the approved limits.

Update `representativePoiDetail()` with one phone and two media locale rows.

- [ ] **Step 6: Run contract tests and verify RED**

Run:

```bash
cd backend && go test ./tests/contract -run 'TestPoiPrimaryPhoneContract|TestPoiMediaUsesLocalizedMetadata|TestClosedResponseSchemas' -count=1
```

Expected: FAIL because the contract still has scalar media `altText` and no general phone.

- [ ] **Step 7: Implement the OpenAPI schemas**

Add shared `Phone` and `PoiMediaTranslation` schemas. Define `Phone` exactly as `type: string`, `minLength: 8`, `maxLength: 50`, `pattern: '^\+[0-9][0-9 .()\-]*[0-9]$'`; domain code remains authoritative for structural E.164 normalization. For nullable Admin update, repeat those constraints inline with `nullable: true` instead of adding a sibling to `$ref`. Make `PoiMedia.required` exactly `[mediaAssetId, purpose, sortOrder, translations]` and add:

```yaml
cropFocusX: { type: number, format: double, minimum: 0, maximum: 1 }
cropFocusY: { type: number, format: double, minimum: 0, maximum: 1 }
translations:
  type: array
  items: { $ref: '#/components/schemas/PoiMediaTranslation' }
```

Add optional `phone` to `PoiDetail` and Admin create. Define Admin update `phone` as nullable without exposing `phoneNormalized`.

- [ ] **Step 8: Regenerate and verify Go/TypeScript clients**

Run:

```bash
make api-generate
cd backend && go test ./tests/contract -count=1
cd .. && make api-check
pnpm --filter @travel-china/api-client typecheck
```

Expected: PASS and a second `make api-generate` produces no diff.

- [ ] **Step 9: Write failing phone normalization and domain service tests**

Add table tests for:

```text
"+86 (755) 1234-5678" -> display preserved after trim, normalized "+8675512345678"
" +1 212 555 0100 "  -> trimmed display, normalized "+12125550100"
nil                    -> nil, nil
"0755-12345678"        -> POI_FIELD_INVALID on phone
"+012345678"           -> POI_FIELD_INVALID on phone
"+86 abc"              -> POI_FIELD_INVALID on phone
```

Assert create/update/clear behavior, caller pointer isolation, `ImportDraft.Phone` forwarding, `FindCandidates` query normalization, `ComparableFields.Phone`, and phone inclusion in before/after audit snapshots.

- [ ] **Step 10: Run focused domain tests and verify RED**

Run:

```bash
cd backend && go test ./internal/content/poi -run 'TestNormalizePhone|Test.*Phone|TestAuditState' -count=1
```

Expected: compile/assertion failures because phone fields and normalization do not exist.

- [ ] **Step 11: Implement the minimal phone domain model**

Implement `normalizePhone` without country inference or a new dependency. Accept only leading `+`, digits and the approved separators; remove separators, validate `^\+[1-9][0-9]{7,14}$`, and return `CodeFieldInvalid` with field `phone` on failure. Populate `POI.Phone`/`PhoneNormalized` from normalized `CreateDraft.Phone`, add phone to import/comparable/candidate types, and extend the private audit DTO with public `phone` only.

- [ ] **Step 12: Run domain tests and verify GREEN**

Run `cd backend && go test ./internal/content/poi -count=1`. Expected: PASS.

- [ ] **Step 13: Write failing PostgreSQL phone round-trip and candidate tests**

Extend `poi_repository_test.go` to assert:

- create reads both `phone` and `phone_normalized` from SQL and returns public phone from the aggregate;
- update changes both, a nil phone clears both, and each change appears in audit JSON;
- two POIs with the same normalized phone both commit;
- `FindCandidates` returns a phone match even when normalized names differ, and still deduplicates each POI;
- `CurrentComparableFields` returns the public phone.

- [ ] **Step 14: Run focused PostgreSQL tests and verify RED**

Run:

```bash
cd backend && go test ./internal/content/postgres -run 'Test.*Phone|Test.*Candidates|Test.*Comparable' -count=1
```

Expected: FAIL because SQL and adapter mappings omit phone.

- [ ] **Step 15: Update POI SQL and adapter mappings**

Add both phone columns to `CreatePOI`, `GetPOI`, and `UpdatePOI`. Add them to `GetCurrentComparableFields`. Extend `FindPOICandidates` to select display phone and include this bounded candidate condition:

```sql
AND (
  lower(btrim(name.content)) = lower(btrim(sqlc.arg(normalized_name)))
  OR (
    NULLIF(sqlc.arg(normalized_phone), '') IS NOT NULL
    AND p.phone_normalized = sqlc.arg(normalized_phone)
  )
)
```

Map nullable phone fields explicitly in `createParams`, `updateParams`, `poiFromRow`, candidate summaries and comparable fields. Run `make sqlc-generate` and `make sqlc-compile`.

- [ ] **Step 16: Run PostgreSQL phone tests and verify GREEN**

Run the Step 14 command. Expected: PASS.

- [ ] **Step 17: Verify localized media round-trip against generated contract shape**

Extend existing domain/adapter media tests with two locale rows (`zh`, `en`), titles, alt text and crop focus. Assert duplicate locale still returns `media.translations`, and a read aggregate returns exactly the stored rows without inventing `en` or another default locale.

- [ ] **Step 18: Run media-focused tests**

Run:

```bash
cd backend && go test ./internal/content/poi ./internal/content/postgres -run 'Test.*Media|TestCreateDraftRejectsInvalidMedia' -count=1
```

Expected: PASS using the pre-existing normalized media domain/storage model and the new generated HTTP shape.

- [ ] **Step 19: Run Task 18 acceptance gates**

Run from the repository root:

```bash
make api-check
make check-no-foreign-keys
make db-test
make backend-check
pnpm --filter @travel-china/api-client test
git diff --check
```

Expected: every command exits 0; generation is deterministic and only intended Task 18 files changed.

- [ ] **Step 20: Commit, independently review, and close Task 18**

Commit with the exact Task-ID trailer, independently review spec compliance and code quality, repair every Important/Critical finding without changing closed traces, generate/validate `result.json`, make the separate trace-close commit, and then mark Tasks 5, 6, and 8 dependency-ready.
