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

### PostgreSQL execution status

The initial STEP-004 environment could not discover the Colima socket. During STEP-005, Docker became available and Testcontainers was configured with the explicit Colima `DOCKER_HOST` plus `/var/run/docker.sock` container override. The full PostgreSQL race suite then exited 0 in 409.818s, covering batch/outbox/earliest lineage, concurrent same-key insertion, get/list cursor mapping, controlled evidence and candidate round-trip, candidate replacement/order/accepted uniqueness, resolution JSON/audit replay/conflicts, and child/audit rollback.

### Concerns

- STEP-004 implementation and PostgreSQL behavior are now verified. STEP-006 remains pending; this report does not claim overall Task 08 completion.

## STEP-005 Admin and bootstrap evidence — 2026-08-11

### Delivered behavior

- The fixed generated Admin interface now exposes a narrow, optionally injected `ImportApplication`. Upload and resolve authorize as writes; batch and record reads authorize as reads. Existing `NewHandler` callers remain source-compatible.
- Multipart uploads accept `file`, `parserVersion`, and `scope` in any order, reject duplicates and unknown parts, stream the XLSX into a bounded temporary file, enforce the 32 MiB upload limit before application dispatch, and remove the temporary file after the synchronous application call. The command uses the fixed 10,000-row and 64 MiB expanded-workbook limits, the explicitly requested parser/schema version, normalizer `v1`, matcher `v1`, and `Asia/Shanghai`. The service rejects a parser result whose parser or normalizer provenance differs from the command before object or database persistence.
- Batch, quality-code, ordered candidate, record cursor, and resolution DTOs contain only controlled data. Invalid uploads and resolution combinations use stable import codes. Malformed or wrong-kind record cursors map to the fixed interface's declared 404 response with `POI_IMPORT_NOT_FOUND`; no OpenAPI or generated Admin file was changed.
- Record reads now project persisted `quality_codes` and candidate rows ordered by rank and ID. Batch reads project persisted counts, error code, and update time. The added sqlc query was generated; no migration was added.
- Production bootstrap validates an explicit credential-free HTTP(S) S3 endpoint, region, and private bucket, then constructs the importing service from the PostgreSQL import Store, Task 7 parser, POI ImportTarget, and AWS SDK v2 S3 adapter. The adapter uses an explicit endpoint and path-style requests. Tests inject the SDK-facing and bootstrap factories, perform no network calls, and never resolve credentials.
- AWS SDK v2 was pinned offline from the locally available module cache: `config v1.32.36`, `service/s3 v1.107.1`, root module `v1.43.5`, and their resolved transitive modules. `GOPROXY=off go mod tidy` and `GOPROXY=off go mod verify` completed; verification reported `all modules verified`.

### RED and GREEN commands

- RED: `cd backend && go test -count=1 ./internal/transport/http/adminapi -run 'TestAdminImport|TestReadImportMultipart'` exited 1 with the intended missing seams: batch summary fields, record quality/candidates, bounded multipart reader, `ImportApplication`, and optional `NewHandler` injection were undefined.
- RED: `cd backend && GOPROXY=off go test -count=1 ./internal/bootstrap -run '^TestConfigValidateRejectsInvalidS3Endpoint$'` exited 1 because a scheme-less endpoint was accepted.
- Provenance RED: the focused importing test accepted a parser result labeled `parser-v1` for a declared `parser-v2`; the focused Admin test showed `ParserVersion:"parser-v2"` but `ParserOptions.SchemaVersion:"v1"`. Both exited 1 before correction.
- GREEN: `cd backend && GOPROXY=off go test -race -count=1 ./internal/content/importing ./internal/adapters/objectstore ./internal/bootstrap` exited 0; the packages passed in 2.542s, 1.703s, and 1.923s.
- Provenance GREEN: `cd backend && GOPROXY=off go test -count=1 -race ./internal/content/importing ./internal/transport/http/adminapi -run 'Test(CreateBatch|AdminImportHTTP|ReadImportMultipart)'` exited 0 in 1.630s and 2.152s.
- Full PostgreSQL GREEN: with the explicit Colima socket variables, `cd backend && GOPROXY=off go test -count=1 -race ./internal/content/postgres` exited 0 in 409.818s.
- Remaining full Task 08 GREEN: with the same Docker variables, `cd backend && GOPROXY=off go test -count=1 -race ./internal/content/importing ./internal/adapters/objectstore ./internal/transport/http/adminapi` exited 0 in 3.261s, 3.821s, and 32.421s. The Admin result includes both PostGIS/Testcontainers vertical slices.
- Compile-only: `cd backend && GOPROXY=off go test ./... -run '^$'` exited 0 for every backend package.
- sqlc validation: `cd backend && go tool sqlc generate` and `cd backend && GOPROXY=off go tool sqlc compile` exited 0.
- Module validation: `cd backend && GOPROXY=off go mod verify` exited 0 with `all modules verified`.
- Generated API validation: with the bundled Node and pnpm directories prepended to `PATH`, `./scripts/verify-generated.sh` exited 0. The fixed Admin contract and generated clients have no drift.
- Trace validation: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/poi-backend/08-review-and-apply-poi-imports --repo-root .` exited 0.

### STEP-006 handoff

- STEP-005 implementation and its mapped race/generated checks are complete. Overall Task 08 remains open only for the task-wide STEP-006 report/trace closure workflow.

## Review fix round 1 — 2026-08-11

### Applied findings

- The Admin import route now applies a 33 MiB request-body cap before kin-openapi validation can buffer multipart input. Authorization remains the outer boundary, normal multipart uploads still reach the strict handler, and an unbounded chunked reader is stopped at the cap.
- Import resolution now executes through a Store-owned locked callback. Both the in-memory Store and PostgreSQL adapter serialize the final-decision check, POI ImportTarget call, record CAS, candidate decisions, field suggestions, and audit construction around the record resolution lock. A losing create/ignore race therefore cannot perform a second POI side effect.
- Invalid import records reject `create_draft` and `link_existing` before any POI call while retaining the explicitly supported `ignore` decision.
- `CurrentComparableFields` now loads through the deleted-aware draft read and rejects soft-deleted targets. Known POI reference, idempotency, and validation domain errors are mapped to the Admin operation's declared 404, 409, and 422 responses without leaking private details.
- Linking an existing matcher candidate marks it accepted and all other candidates for that matcher version rejected, with operator and decision time. A manual POI selection creates a deterministic rank-last candidate with score zero and the controlled `MANUAL_SELECTION` reason before applying the same governance fields.
- Import audit request metadata is now independent of the idempotency key. A source-compatible optional metadata provider supplies the middleware request ID and client IP through bootstrap; PostgreSQL persists both values in the same resolution transaction.

### RED and GREEN evidence

- Multipart RED: `cd backend && GOPROXY=off go test -count=1 ./internal/transport/http/openapi -run '^TestAdminImportRouter'` showed kin-openapi reading 35,651,584 bytes from an unbounded body before dispatch. GREEN passed all three focused router tests in 3.305s after installing the pre-validation cap.
- Resolution RED: focused importing tests showed invalid create/link reaching the POI seam and a competing ignore committing while create was blocked. GREEN: `cd backend && GOPROXY=off go test -count=1 ./internal/content/importing -run 'TestResolve(InvalidRecord|SerializesCompeting)'` passed in 1.598s with one POI side effect and one committed decision.
- Target/error RED: the deleted comparable-fields test returned a soft-deleted POI, and known POI errors all became 500 responses. GREEN: the focused POI and Admin tests passed after deleted-aware loading and existing POI error mapping were reused.
- Metadata RED: the importing constructor lacked the metadata seam and bootstrap had no shared request-metadata provider; the focused build failed at those two missing surfaces. GREEN: importing, Admin, and bootstrap metadata tests passed in 2.236s, 2.223s, and 2.260s respectively, proving request ID/client IP propagation separately from the idempotency key.
- PostgreSQL GREEN: with the explicit Colima socket variables, the focused candidate-governance and audit-metadata integration tests passed in 24.495s, and their race run passed in 27.911s. The complete impacted `^TestImportRepository` suite passed in 93.654s, including child/audit rollback and stale-version behavior. The tests cover selected-candidate acceptance, alternative rejection, deterministic manual candidate insertion, replay, request ID, and client IP persistence.
- Scoped race GREEN: importing, POI, OpenAPI, and bootstrap passed in 3.049s, 3.113s, 4.106s, and 3.778s. The first Admin invocation lacked the Colima socket and failed only during Testcontainers provider discovery; the explicit-socket rerun passed in 26.852s.
- Generation and static checks: `go tool sqlc generate`, `GOPROXY=off go tool sqlc compile`, and `git diff --check` exited 0. No migration, OpenAPI contract, generated Admin API, foreign key, `references`, `cascade`, Task 9, or global JSON behavior was added.

### Remaining handoff

- Review fix round 1 addresses every Critical and Important finding supplied against `60071b56585a2275f6a11e0c10f7a5c72131e442`. STEP-006 remains open for the parent task's remaining review rounds and final closure decision.

## Review fix round 2 — 2026-08-11

### Applied finding

- The round-1 locked callback could hold an import transaction and one pool connection while the production POI module opened another transaction. A pool with `MaxConns=1` therefore waited for itself; a saturated pool of any size could deadlock all concurrent resolutions.
- Resolution now uses a no-migration durable claim/finalize protocol hidden by the importing Store. A short claim transaction locks the record, validates decision/version/status, persists the immutable decision, link target, operator, decision time, and single version increment, then releases its connection. The POI seam runs with no import transaction or connection held. A second short transaction locks the claim and atomically finalizes status, create target, candidate governance, field suggestions, and the resolution audit.
- The original record status remains unchanged while a claim is incomplete. The resolution audit is the atomic completion marker, and an exact completed replay additionally requires the decision's finalized status and linked-target shape. This keeps a durable claim observable and prevents an audit/record mismatch from being treated as success.
- POI seam errors and finalize errors retain the claim. An exact retry by the claiming actor resumes with the persisted decision time; `create_draft` reuses the POI module's deterministic `importRecordID` identity, `link_existing` cannot change its claimed target, and a different decision or target returns `POI_IMPORT_ALREADY_RESOLVED`. Finalize rollback leaves no candidate decision, field suggestion, or resolution audit.

### RED and GREEN evidence

- MaxConns RED: `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock GOPROXY=off go test -count=1 ./internal/content/postgres -run '^TestImportResolutionWithActualPOIServiceCompletesAndReplaysWithOnePoolConnection$'` failed deterministically at `create resolution with MaxConns=1: context deadline exceeded`. The regression uses the actual importing Service, PostgreSQL importing Store, and production POI Service against the same one-connection pool.
- MaxConns GREEN: the same test passed in 14.962s after claim/finalize. It completes both create and link, replays both, and proves one created POI, two resolution audits, exactly two controlled link suggestions, and one accepted candidate after replay.
- Durable-claim RED: importing tests failed the former assumptions that a POI/finalize error leaves no decision and that a competing decision waits behind the POI call. GREEN: the importing package passed in 1.642s after asserting a version-2 claim with original status, exact recovery, one formal POI side effect, and immediate rejection of the competing decision.
- Finalize RED: the existing PostgreSQL rollback test observed the expected durable version-2 claim instead of the old unresolved version-1 row. GREEN: `TestImportRepository(DurableClaimRejectsCompetingDecisionWhileWorkRuns|ResolutionRollsBackOnChildOrAuditFailure)` passed in 25.357s. The tests prove first-writer durability while work is blocked, loser work is never invoked, failed finalization leaves zero children/audits/matches, and an exact retry finalizes once.
- Focused PostgreSQL race GREEN: the MaxConns actual-service regression, durable competing claim, atomic replay/candidate governance, manual candidate, finalize rollback/resume, and stale-version cases passed under `-race` in 81.548s with the explicit Colima socket variables.
- Scoped race GREEN: importing, POI, OpenAPI, and bootstrap passed in 3.245s, 3.258s, 4.422s, and 3.324s. The combined Admin invocation omitted the Colima variables and failed only at Testcontainers discovery; its final explicit-socket race rerun passed in 29.826s.

### Remaining handoff

- Review fix round 2 addresses the Important nested-pool finding supplied against `a15cc1af05a4233e73e9b7df8bd67a53ff7fa3ed`. STEP-006 remains open for scoped rereview and the parent task's final closure decision.

## STEP-006 final closure — 2026-08-11

### Independent review

- Independent spec and code-quality rereview of `a15cc1a..4d090a6` returned APPROVED. The prior pool-starvation Important is closed and no new Critical or Important finding remains.

### Parent-level final evidence

- With the explicit Colima socket variables, `GOPROXY=off go test -count=1 -race ./internal/content/importing ./internal/content/postgres ./internal/adapters/objectstore ./internal/transport/http/adminapi` exited 0: importing 3.775s, PostgreSQL 452.417s, object store 3.149s, and Admin 34.401s.
- `go test -count=1 -race ./internal/content/poi ./internal/transport/http/openapi ./internal/bootstrap` exited 0 in 3.378s, 4.861s, and 2.397s.
- `go mod verify`, `go tool sqlc generate`, `GOPROXY=off go tool sqlc compile`, `./scripts/verify-generated.sh`, trace validation, `git diff --check`, and the final generated-drift `git diff --exit-code` all exited 0 at implementation head `4d090a64cdac1d06b74093fac3ad436d67b7caef` with a clean worktree.

### Closure

- All six acceptance criteria and five requirements are satisfied. STEP-006 and Task 08 are complete; the ticket and trace are closed. Task 09 is dependency-ready but was not started by this closure.
