# Task 8 RED milestone

## 2026-08-11

`cd backend && go test -count=1 ./internal/content/importing ./internal/adapters/objectstore` exited 1 as expected. The failure is exclusively the missing Task 8 production surface: `NewService`, `Record`, `GenerateMatches`, `NewMemoryStore`, and their dependent importing/objectstore domain types are undefined. Task 7 parser files compile independently; no unrelated baseline failure was observed.

The privacy-safe RED tests define duplicate SHA/parser idempotency and parser replay; legal transitions, optimistic concurrency, final-decision idempotency, retry before and after POI creation, and redacted errors; deterministic exact/name-only/multiple/fuzzy matching; the three POI-seam decisions; and bounded in-memory private object behavior with no network.

## STEP-003 green evidence — 2026-08-11

- RED: `cd backend && go test -count=1 ./internal/content/poi -run 'Test(CreateDraftFromImportReturnsOneDurablePOIForTheSameImportRecord|CurrentComparableFieldsExposeChineseTextAndOpeningPeriods)'` exited 1 before the seam extension: `ImportRecordID`, Chinese comparable text, opening periods, and category fields were absent.
- GREEN: `cd backend && go test -count=1 -race ./internal/content/importing ./internal/content/poi ./internal/adapters/objectstore` exited 0. The three packages passed in 2.656s, 2.499s, and 2.957s respectively.
- Decision: a non-zero import record UUID deterministically produces the POI primary key using UUIDv5; a retry re-reads that aggregate and returns it. A zero import record UUID is rejected with the stable POI field-validation error.
- Decision: `ComparableFields` is projected from the complete POI aggregate so the POI seam exposes Chinese name/address/summary, opening periods, phone/location/price and category-specific fields without adding STEP-004 SQL.
- Decision: uploads are streamed through a bounded temporary file while hashing; parsing and private object upload rewind the file. The in-memory and injected S3-compatible adapters have no network behavior.

## STEP-004 persistence evidence — 2026-08-11

### Delivered behavior

- `UpsertBatch` now serializes same-SHA inserts with a transaction-scoped PostgreSQL advisory lock, re-reads the exact SHA/parser replay, assigns every new parser replay to the earliest same-SHA batch, and inserts exactly one `poi_import.process.requested` Outbox row in the same transaction as a newly created batch. `ON CONFLICT DO NOTHING` plus re-read remains the uniqueness race fallback.
- `GetBatch`, `GetRecord`, and cursor-based `ListRecords` use generated sqlc queries. Missing batches, records, and cursors return only `POI_IMPORT_NOT_FOUND`. Reviewed city/location and comment-reference count are decoded from a controlled `raw_payload` projection; names, addresses, normalized phone, parsed category/price/opening periods, and private evidence use their existing columns. Decode errors are stable and do not interpolate private payload values.
- The importing `Store` now exposes transactionally serialized candidate replacement per record and matcher version. Replacement uses deterministic candidate IDs, validates contiguous caller order and controlled reason codes, preserves an already accepted candidate, and relies on the existing partial unique index for one accepted candidate per record.
- `CommitResolution` performs the record CAS, field-change inserts, and global audit insert in one transaction. Exact decision/link replay returns the existing record without duplicate children; a stale unresolved record returns `POI_IMPORT_VERSION_CONFLICT`; a different resolved outcome returns `POI_IMPORT_ALREADY_RESOLVED`; child or audit failure rolls the record update back.
- Pending field changes persist `current_value`, `suggested_value`, `suggestion_version`, and source POI version. Opening-period comparison now uses complete controlled JSON rather than length-only comparison. Resolution audits store controlled before/after state without private evidence.
- `CurrentComparableFields` remains Store-backed through the complete POI aggregate. The obsolete narrow `GetCurrentComparableFields` sqlc query was removed and generated code was regenerated. No migration or formal POI-table write was added.

### RED and GREEN commands

- RED: `cd backend && go test -c ./internal/content/postgres -o /tmp/travel-china-postgres.test` exited 1 after the candidate tests were added because `importing.Store` had no `ReplaceMatches` method. The compiler reported the three intended `store.ReplaceMatches undefined` call sites.
- RED: `cd backend && go test -count=1 ./internal/content/importing -run 'Test(SuggestedOpeningPeriodChangeCarriesCompleteCurrentAndSuggestedJSON|ResolveIgnoreWritesAuditWithoutPOICall|ResolveRecordRejectsDifferentReplayOfFinalOutcome)$'` exited 1 with the intended failures: missing opening-period suggestion JSON, nil audit states, and an incorrectly accepted different replay.
- GREEN: `cd backend && go test -count=1 ./internal/content/postgres -run '^TestImportRecordMapperRoundTripsControlledReviewedDataAndRedactsDecodeErrors$'` exited 0.
- GREEN: `cd backend && go test -count=1 -race ./internal/content/importing ./internal/content/poi` exited 0: importing passed in 4.644s and POI passed in 3.589s.
- Compile-only PostgreSQL check: `cd backend && go test ./internal/content/postgres -run '^$'` exited 0 with `[no tests to run]`; the final run completed in 1.566s.
- sqlc generation: `cd backend && go tool sqlc generate` exited 0. SHA-256 manifests for all 13 generated dbgen files were identical before and after the final regeneration.
- Trace validation: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/poi-backend/08-review-and-apply-poi-imports --repo-root .` exited 0 with `OK poi-backend/08-review-and-apply-poi-imports`.
- Whitespace validation: `git diff --check` exited 0.
- Scope inspection found no migration diff and no `foreign key`, `references`, or `cascade` token in the new import SQL/repository files.

### PostgreSQL execution limitation

The local machine cannot start Testcontainers: `rootless Docker not found`. Per the task instruction, the container-backed repository tests were not repeatedly invoked and are not claimed as passed. They compile and cover batch/outbox/earliest lineage, concurrent same-key insertion, get/list cursor mapping, controlled evidence round-trip, candidate replacement/order/accepted uniqueness, resolution JSON/audit replay/conflicts, and child/audit rollback. A Docker-capable environment must execute `cd backend && go test -count=1 -race ./internal/content/postgres` before the task-wide STEP-006 acceptance claim.

### Concerns

- STEP-004 implementation and test definitions are complete, but runtime PostgreSQL behavior remains unexecuted locally because Testcontainers is unavailable. STEP-005 and STEP-006 remain pending; this report does not claim overall Task 08 completion.
