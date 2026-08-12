# Task 9 implementation report

Status: in-progress (implementation only; trace closure remains pending controller review)

## TDD log

### Jobs runner and registry

- RED: `cd backend && go test ./internal/platform/jobs -count=1`
- Observed: exit 1; the tests failed to compile because the required production API (`Job`, `Handler`, `Runner`, `NewRegistry`) did not exist.
- Breaks covered: duplicate registration replacing a handler; completion without lease-owner CAS; off-by-one exponential backoff; permanent/unknown jobs not becoming dead; leaked panic; polling after cancellation.
- GREEN: `cd backend && go test ./internal/platform/jobs -count=1` exited 0.

### Outbox handoff and registry

- RED: `cd backend && go test ./internal/platform/outbox -count=1`
- Observed: exit 1; the tests failed to compile because `Event`, `Registry`, `Mapper`, `jobs.Spec`, and dispatcher production APIs did not exist.
- Breaks covered: duplicate mappers; duplicate business jobs; falsely dispatched publication events; loss of a mapping-failed event.
- GREEN: `cd backend && go test ./internal/platform/jobs ./internal/platform/outbox -count=1` exited 0 for both packages.

### PostgreSQL Job claiming and lease CAS

- RED: `cd backend && go test ./internal/platform/jobs/postgres -run 'TestTwoWorkers|TestExpiredLease|TestDeadJob' -count=1`
- Observed: exit 1; `NewStore` was undefined, proving no PostgreSQL Job store implemented the tested behavior.
- Breaks covered: missing `SKIP LOCKED` concurrency, early/expired lease handling, stale owner completion, dead transition, and manual replay.
- GREEN: with Colima's Docker host/socket explicitly configured, `cd backend && go test ./internal/platform/jobs/postgres -run TestStorePostgresBehavior -count=1` exited 0. The three isolated cases share one migrated PostGIS container.
- Environment note: the first container start failed because Testcontainers did not infer the Colima socket; `DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` is required in this local shell.

### PostgreSQL Outbox handoff

- RED: `cd backend && go test ./internal/platform/outbox/postgres -run TestTwoDispatchersAtomicallyDeduplicateHandoff -count=1`
- Observed: exit 1; `NewStore` was undefined.
- Breaks covered: missing concurrent `SKIP LOCKED` handoff, non-atomic Job insertion/dispatched marker, dedupe conflict creating two Jobs, and unregistered publication consumption.
- GREEN: with the Colima Docker environment above, `cd backend && go test ./internal/platform/outbox/postgres -run TestTwoDispatchersAtomicallyDeduplicateHandoff -count=1` exited 0.

### Focused platform gate

- `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test -race -p=1 ./internal/platform/jobs/... ./internal/platform/outbox/... -count=1` exited 0.
- The PostgreSQL Job suite additionally proves two workers competing for one row produce one owner, a locked first row is skipped without waiting, and a crashed attempt is reclaimed only after lease expiry.

### Import Job handler

- RED: `cd backend && go test ./internal/content/importing -run TestJobHandler -count=1`
- Observed: exit 1; `NewJobHandler` and the permanent-error inspection API did not exist.
- Breaks covered: losing durable batch/job identity and retrying malformed payloads forever.
- GREEN: `cd backend && go test ./internal/content/importing -run TestJobHandler -count=1` exited 0.

### Import batch processor

- RED: `cd backend && go test ./internal/content/importing -run TestProcessor -count=1`
- Observed: exit 1; `NewProcessor` and `ProcessLimits` did not exist.
- Breaks covered: parsing non-private/mismatched objects, exposing partial review state, repeated object reads/record writes after success, and invalid input not transitioning the batch to failed.
- GREEN: `cd backend && go test ./internal/content/importing -run TestProcessor -count=1` exited 0 using the real parser and synthetic 14-record/229-comment fixture.

### PostgreSQL import processing

- RED: `cd backend && go test ./internal/content/postgres -run TestImportProcessingStore -count=1`
- Observed: exit 1; `NewImportProcessingStore` did not exist.
- GREEN: with the Colima Docker environment, the same command exited 0 in 25.301s.
- Breaks covered: stale job commit/fail, non-atomic record/count/status persistence, duplicate `(batch,row)` records, canonical/quality/raw evidence loss, and replay after `ready_for_review`.

### Reference reconciler domain boundary

- RED: `cd backend && go test ./internal/content/poi -run TestReferenceReconciler -count=1`
- Observed: exit 1; the finding/family/reconciler production API did not exist.
- Breaks covered: leaking full rows instead of counts/sample IDs, unbounded samples, missing total, and multiple store scans.
- GREEN: `cd backend && go test ./internal/content/poi -run TestReferenceReconciler -count=1` exited 0.

### PostgreSQL reference families

- RED: `cd backend && go test ./internal/content/postgres -run TestReferenceStore -count=1`
- Observed: exit 1; `NewReferenceStore` did not exist.
- The approved SQL boundary enumerates city, five typed dictionary targets plus translations, media, all POI-owned children, current/publication POI and city, import batch/record/match/change graph, import Job kind, known Outbox aggregates, and structurally verifiable actor pairs.
- Identity limitation: no identity actor master table exists in the approved schema, so actor reconciliation verifies `actor_id`/`actor_name` structural pairing only; it does not invent an actor existence target. Unknown audit object kinds and unknown Outbox aggregate kinds remain unguessed and unreported.
- GREEN: with the Colima Docker environment, `cd backend && go test ./internal/content/postgres -run TestReferenceStore -count=1` exited 0 in 15.627s, including soft-deleted targets and wrong-kind Job assertions.

### Reference reconciliation Job

- RED: `cd backend && go test ./internal/content/poi -run TestReferenceReconcileJob -count=1`
- Observed: exit 1; `NewReferenceJobHandler` did not exist.
- Breaks covered: an unregistered schedule kind, swallowed reconciliation failures, and dropping the bounded report instead of observing it.
- GREEN: `cd backend && go test ./internal/content/poi -run 'TestReferenceReconcileJob|TestReferenceReconciler' -count=1` exited 0.

### Worker composition and import event mapping

- RED: `cd backend && go test ./internal/bootstrap -run 'TestWorkerRuns|TestWorkerStops|TestRegisterWorkerHandlers' -count=1`
- Observed: exit 1; `Worker` had no dispatcher/runner lifecycle fields and `registerWorkerHandlers` did not exist.
- A second RED, `cd backend && go test ./internal/bootstrap -run TestRegisterWorkerMappers -count=1`, proved the initial mapper incorrectly hard-coded parser version `v1` instead of using the durable event payload.
- Breaks covered: starting only one loop, leaking the peer or database after failure/cancellation, missing import/reference handlers, deduplicating different parser replays together, malformed or cross-batch payloads, and exposing unbounded reconciliation detail in logs.
- GREEN: `cd backend && go test ./internal/bootstrap -run 'TestWorkerRuns|TestWorkerStops|TestRegisterWorkerHandlers|TestRegisterWorkerMappers' -count=1` exited 0 in 0.338s. The import outbox payload now carries both `batchId` and `parserVersion`; the mapper rejects unknown, incomplete, or aggregate-mismatched payloads.

### Focused handler/reconciler/Worker gate

- `cd backend && go test -race -p=1 ./internal/content/importing ./internal/content/poi ./internal/bootstrap -count=1` exited 0: importing 2.264s, POI 1.578s, bootstrap 2.046s.
- With the Colima Docker environment, `cd backend && go test -race -p=1 ./internal/content/postgres -run TestImportProcessingStore -count=1` exited 0 in 31.557s.
- With the same environment, `cd backend && go test -race -p=1 ./internal/content/postgres -run TestReferenceStore -count=1` exited 0 in 19.262s.
- `make sqlc-compile` and `make sqlc-generate` both exited 0; generation produced no unexpected drift.

### Generated HTTP to Worker to Public end to end

- RED: `cd backend && go test ./tests/integration -run TestPOIEndToEnd -count=1`
- Observed first compile failure: `bootstrap.NewWorker` did not exist, so the production dispatcher/runner could not be composed with the test's in-memory private object store.
- After adding the infrastructure-injection constructor, the first runtime RED reached the real publish endpoint and returned 422 with all 65 required translation fields marked `not_approved`.
- Root cause and V1 decision: the approved API/PRD has no separate translation-approval endpoint or review workflow. Authenticated Admin manual translation writes are therefore persisted as `source_kind=manual`, `translation_status=approved`, and `is_manually_edited=true`. Import-created/machine translations still use their existing `import`/`draft` semantics; this decision only affects Admin manual input.
- Focused REDs proved the decision at both boundaries: the mapper produced empty metadata, and `TestAdminHTTPVerticalSlice` persisted 5 rows with zero approved. After the minimal mapper change, the focused mapper test exited 0 in 3.095s and the PostgreSQL HTTP persistence test exited 0 in 15.126s.
- The E2E test uploads the privacy-safe 14-row/229-comment workbook through the generated Admin handler and injected authorizer; runs the production PostgreSQL dispatcher, runner, stores, handlers, and in-memory private-object adapter; proves incomplete publication is rejected with missing location/translation/media errors without advancing version; resolves a restaurant draft; supplies cuisine, 13 approved locales, 13 cover alt texts, media, and location; publishes; proves immutable Public snapshot isolation; offlines; and proves Public get/list exclusion.
- The existing 28-family orphan SQL fixture was extracted into `tests/fixtures` and reused by both the store test and E2E. The completed normal flow first reports exactly zero orphans; after injection E2E requires exactly one count and the exact sample UUID for all 28 families.
- GREEN with the Colima Docker environment: `cd backend && go test ./internal/content/postgres -run TestReferenceStore -count=1` exited 0 in 12.563s after fixture extraction; `cd backend && go test ./tests/integration -run TestPOIEndToEnd -count=1` exited 0 in 15.949s with one PostGIS container.

### Non-mutating generation drift gates

- API RED: after adding a handwritten file under `backend/gen/adminapi`, the previous verifier detected drift but deleted the caller's pre-check file/state. That made the quality gate mutating on failure.
- API GREEN: `PATH=/Users/zhengwei/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin:$PATH bash ./scripts/verify-generated.test.sh` exited 0 in 13.36s. The verifier snapshots only the four approved API generated trees, reports drift, and restores their exact pre-check existence and contents; a sentinel outside those trees remains untouched.
- sqlc RED: there was no sqlc drift verifier. The first regression therefore failed because `scripts/verify-sqlc.sh` did not exist. After the comment-drift case was implemented, a second RED moved the entire Outbox `dbgen` tree away: the initial snapshot attempted to copy the missing tree and the check recreated an empty directory instead of preserving the missing state.
- sqlc GREEN: `bash ./scripts/verify-sqlc.test.sh` exited 0 after the snapshot was made existence-aware. The test proves both deliberate file drift and a wholly missing generated directory are rejected while all three sqlc trees return byte-for-byte to their pre-check state.

### Local Compose, runbook, and CI

- `deploy/compose/backend.yaml` pins PostGIS and MinIO images, health checks both services, idempotently creates the private import bucket, and names exactly `travel_china_postgis_data` and `travel_china_minio_data`.
- The host Docker CLI did not include the Compose v2 plugin, so validation used the official Docker CLI image with the repository mounted: `docker run --rm -v <worktree>:/work -w /work docker:29-cli docker compose -f deploy/compose/backend.yaml config` exited 0.
- A real Compose smoke using the same CLI image and the Colima socket reached `pg_isready`, passed MinIO health, and reported `private-imports` with anonymous access disabled. Cleanup used `docker compose ... down --volumes` and removed only the smoke containers, network, and the two explicitly named empty test volumes.
- The local runbook documents migration, idempotent synthetic seed, API/Worker startup, deny-all Admin bootstrap, non-mutating verification, private-sample opt-in, common failures, and the exact destructive scope of `backend-reset`.
- `.github/workflows/backend.yml` preserves the separate UI workflow and runs `make backend-check` against healthy PostGIS/MinIO for backend, contract, database, API-client, Compose, script, and root quality-gate path changes.

### Private sample privacy gate

- `POI_IMPORT_SAMPLE_PATH=<private-file> ./scripts/verify-poi-sample.sh` exited 0 when explicitly pointed at the local workbook outside the repository.
- Its only sample-specific log was `aggregate summary: locations=14 comment_refs=229 shops_with_comments=13 recent_suffix_removed=11 missing_coordinates=14 missing_media=14 invalid_phone=1 cross_midnight=9`; it did not print the source path, shop names, comment text, or raw fields.

### Complete backend quality gate

- With bundled Node on `PATH` and the Colima Docker variables set, `make backend-check` exited 0. It passed no-foreign-key scanning, API/sqlc compile and non-mutating drift checks (including their deliberate-drift tests), migration integration in 16.607s, gofmt check, `go vet`, the complete race suite, and builds for API, Worker, and migrate.
- Representative race timings were content/PostgreSQL 531.643s, jobs/PostgreSQL 43.199s, outbox/PostgreSQL 44.916s, Admin HTTP 66.430s, and integration 77.893s; every package exited 0. Because content/PostgreSQL completed only about 68 seconds below Go's default ten-minute timeout on this machine, the committed `backend-test` target now explicitly uses `-timeout=20m` for repeatable local and CI headroom. The already-completed full run used the default timeout and was not rerun solely for that timeout increase.
- A final lighter non-mutation gate ran `make check-no-foreign-keys api-check sqlc-check generated-check-tests backend-format-check backend-vet backend-build`; it exited 0 and a programmatic before/after comparison of `git status --porcelain=v1` returned `unchanged:true`.

### Controller review round 1: real match generation and attempt fencing

- I1 RED: the production Worker E2E reached `ready_for_review`, but synthetic row 3 remained `unmatched` with no candidates even though a same-city POI with the same normalized name, phone, and address existed. This proved the real import processor never called the approved `GenerateMatches` seam.
- I1 implementation: `ClaimProcess` now returns the resolved city, the processor prepares deterministic records and calls the existing POI `GenerateMatches` use case outside the database transaction for valid records only, and `CommitProcess` atomically persists records plus ordered match candidates before exposing `ready_for_review`. Invalid records remain `invalid`; valid records with and without candidates become `suggested_match` and `unmatched` respectively.
- A second focused RED, `cd backend && go test ./internal/content/importing -run TestParserNormalizesChinaLandlineForPOICandidateMatching -count=1`, observed the parser retaining `075512345678`, which the real POI candidate target rejects because it requires E.164. The minimal normalizer change canonicalizes supported Chinese mobile/landline forms to `+86...`; the focused test exited 0.
- I1 GREEN: with the Colima Docker environment, `cd backend && go test -timeout=2m ./tests/integration -run '^TestPOIEndToEnd$' -count=1` exited 0 in 19.544s. The E2E now proves the production Worker persists exactly one real existing POI candidate with score `1` and ordered `NAME_EXACT`, `PHONE_EXACT`, `ADDRESS_EXACT` reasons, while a separate unmatched row still drives `create_draft`.
- I2 RED: the new same-job reclaim test initially failed to compile because the processing boundary had no explicit `ProcessAttempt`; the old store accepted only `jobID` and therefore could not distinguish attempt 1/`worker-a` from reclaimed attempt 2/`worker-b`. A later RED also showed a wrong-kind Job was accepted by `ClaimProcess`.
- I2 implementation: handler, processor, and PostgreSQL store now carry `ProcessAttempt{JobID, Attempt, LeaseOwner}`. Every claim/commit/fail transaction locks the Job row first and the import batch second, verifies kind, dedupe identity, running status, attempt number, and lease owner, then applies business state. Stale success and failure from the reclaimed attempt are rejected, while an exact current terminal replay is idempotent. Prepared record identity, batch/city/version, status, and match invariants are revalidated inside the atomic commit.
- I2 GREEN: with the Colima Docker environment, `cd backend && go test -timeout=2m ./internal/content/postgres -run '^TestImportProcessingStore' -count=1` exited 0 in 50.303s. `cd backend && go test -race -timeout=2m ./internal/content/importing ./internal/bootstrap -count=1` also exited 0 (4.154s and 2.877s), `go tool sqlc compile` exited 0, and `./scripts/verify-sqlc.sh` exited 0.

### Controller review round 1: poison Outbox isolation

- I3 RED: with the Colima Docker environment, `cd backend && go test -timeout=2m ./internal/platform/outbox/postgres -run '^TestPoisonEventPersistsRetryAndDoesNotBlockValidSuccessor$' -count=1` exited 1 in 16.741s because `RunOnce` returned the mapper's private error. The failed transaction rolled back the already-incremented attempt and lease state, so the poison event could hot-loop and terminate the Worker dispatcher.
- I3 implementation: mapper and invalid-spec failures now use stable `MAPPER_FAILED`/`INVALID_JOB_SPEC` codes. In the claim transaction they retain the incremented attempt, calculate exponential retry from that attempt with a 15-minute cap, persist `next_attempt_at`, clear owner/lease, and commit; the handoff then reports `worked=true,nil`, allowing the same dispatcher to immediately process an eligible successor. Database/query/commit failures remain fatal. A post-commit observer emits a structured warning with event ID/kind, attempts, stable error code, and next-attempt timestamp without persisting raw mapper text.
- A focused in-memory RED showed an invalid mapper result was incorrectly inserted as an empty Job and marked dispatched. The fake and its contract test now mirror production: mapping and validation poison remains undispatched, has durable retry metadata, and does not prevent a valid successor from becoming a deduplicated Job.
- I3 GREEN: the focused PostgreSQL poison/successor test exited 0 in 19.671s and asserts `dispatch_attempts=1`, future `next_attempt_at`, stable code, NULL owner/lease, NULL `dispatched_at`, one structured failure observation, and a dispatched/enqueued valid successor. `cd backend && go test -timeout=30s ./internal/platform/outbox -count=1` exited 0 in 0.436s; focused Bootstrap structured-warning coverage exited 0; capped-backoff coverage exited 0; and `go tool sqlc compile` exited 0.

### Controller review round 1: bounded Worker shutdown

- I4 RED: focused Bootstrap coverage first failed to compile because no explicit shutdown-timeout error existed. Once the boundary was introduced, the stuck-peer test exposed that the close goroutine may start just after `Run` returns; synchronizing that assertion then exposed cancellation filtering incorrectly discarding a joined timeout sentinel. These failures kept the test bounded by explicit release channels and a 30-second Go timeout.
- I4 implementation: `Run` now treats either the first loop result or parent cancellation as the shutdown trigger, immediately cancels peers, creates one `shutdownTimeout` context, and uses that same deadline for remaining-loop collection and database close. The result channel remains fully buffered so a stuck loop can later exit safely. Timeout errors preserve both `ErrWorkerShutdownTimeout` and `context.DeadlineExceeded`. `Close(ctx)` uses `sync.Once` only to create the done channel and start one close goroutine; every call independently selects close completion against its context. The unused `runUntilCancelled` test helper and implementation were removed.
- I4 GREEN: `cd backend && go test -timeout=30s ./internal/bootstrap -run 'TestWorkerBoundsShutdownWhenPeerIgnoresCancellation|TestWorkerCloseHonorsContextAndClosesExactlyOnce|TestWorkerRunsDispatcherAndRunnerUntilCancellation|TestWorkerStopsPeerAndClosesDatabaseWhenLoopFails' -count=1` exited 0 in 1.645s. It proves a cancellation-ignoring peer is bounded by the configured 25ms timeout, blocked close returns on deadline, later/repeated close succeeds, and the underlying close runs exactly once. `cd backend && go test -race -timeout=1m ./internal/bootstrap -count=1` exited 0 in 2.880s.

### Controller review round 1: durable reconciliation scheduling and maintenance

- I5 RED: the PostgreSQL multi-instance test failed to compile because the durable Job store had no Enqueue operation. After establishing that seam, focused maintenance tests failed to compile because there was no maintenance loop, no UTC window policy, and no dedicated `jobs.Enqueuer` boundary.
- I5 implementation: a separate `jobs.Enqueuer` inserts pending Jobs with `ON CONFLICT (kind,dedupe_key) DO NOTHING RETURNING`, leaving the runner Store interface unchanged. The production maintenance loop runs immediately, then every five minutes, and enqueues `reference.reconcile` with a dedupe key derived from the UTC hour. Multiple Worker instances therefore converge on one durable reconciliation Job per window. Worker lifecycle collection now uses the actual loop count and starts dispatcher, runner, and maintenance together.
- M2 implementation: the same low-frequency maintenance round calls `CountUndispatched` once, sorts event kinds, and emits structured `event_kind`/`undispatched_count` logs. It does not add the query to the 500ms dispatcher/runner poll path.
- I5/M2 E2E: direct reconciler calls were removed. The production maintenance startup enqueue flows through the real PostgreSQL runner/handler into an injected thread-safe observer and reports zero families before the HTTP/import flow. After the 28-family fixture is injected, a separate test-only dedupe Job is enqueued through the production Enqueuer; the same runner reports total 28 with exactly one expected sample for every family. Observer waits have their own 30-second bound.
- GREEN: `cd backend && go test -race -timeout=1m ./internal/bootstrap ./internal/platform/jobs -count=1` exited 0 (2.476s/1.480s). With the Colima Docker environment, the two-enqueuer PostgreSQL test exited 0 in 14.825s, and the final `TestPOIEndToEnd` exited 0 in 17.003s. `go tool sqlc compile` and `./scripts/verify-sqlc.sh` both exited 0.
- M1: the local runbook probes now use the implemented internal endpoints `/healthz` and `/readyz`; the nonexistent `/health/live` and `/health/ready` paths were removed.

### Controller review round 2: match-candidate integrity and phone canonicalization

- A RED: with the Colima Docker environment, `cd backend && go test -timeout=2m ./internal/content/postgres -run '^TestImportProcessingStoreLocksAndRevalidatesMatchCandidates$' -count=1` exited 1 in 16.126s. `CommitProcess` returned nil while a candidate soft-delete transaction was still open, and also returned nil after the candidate had moved to another city. This proved the no-foreign-key match edge could expose stale candidates.
- A implementation: after locking the exact running Job attempt and batch, `CommitProcess` validates all prepared records, deduplicates candidate IDs, locks them in stable UUID order with `FOR SHARE`, and revalidates that every candidate still exists, is not soft-deleted, and remains in the record city. Only then are records/matches written and the batch exposed as `ready_for_review`. This preserves the global job→batch→candidate lock order and conflicts with concurrent POI update/delete.
- A GREEN: the focused concurrent soft-delete/moved-city test exited 0 in 15.966s. It proves the commit waits for the delete transaction, then returns state conflict with the batch still `processing` and zero records/matches; moved-city candidates produce the same atomic rollback. The complete `^TestImportProcessingStore` PostgreSQL set exited 0 in 55.678s.
- B RED: `cd backend && go test -timeout=30s ./internal/content/importing -run 'TestNormalizePhoneRejectsValuesOutsidePOICanonicalDomain|TestProcessorCompletesBatchWhenRawPhoneCannotEnterCanonicalDomain' -count=1` exited 1 in 1.597s. `+1234567`, `+01234567`, and a local number that expanded beyond 15 digits all entered canonical candidates; a POI-domain-validating target then failed the whole batch.
- B implementation: import normalization now validates the final value against the same E.164 canonical subset accepted by POI (`+`, first digit 1–9, 8–15 digits), including after China local/mobile conversion. Out-of-domain raw values retain evidence, produce nil candidate phone plus `INVALID_PHONE`, and do not reach match lookup as invalid canonical filters.
- B GREEN: the focused normalizer/real processor regression exited 0 in 1.155s; `cd backend && go test -race -timeout=1m ./internal/content/importing -count=1` exited 0 in 4.206s. The final production Worker E2E exited 0 in 16.943s, and `go tool sqlc compile` plus `./scripts/verify-sqlc.sh` both exited 0.

### Controller review round 3: terminal import lifecycle and source integrity

- Lifecycle RED: the real PostgreSQL resolution test expected the first decision to move a batch to `applying` with exact pending/ignored/failed counters and the final decision to set `completed_at`, but observed `ready_for_review` with the original counters. The focused test exited 1 in 16.712s.
- Lifecycle implementation: resolution now locks batch before record, transitions `ready_for_review` to `applying` in the claim transaction, accepts subsequent decisions only while applying, and atomically recomputes counters after the record/match/change/audit commit. It marks `completed` with `completed_at` only when no unmatched or suggested records remain. Exact completed-record replay stays idempotent; a new decision against a completed batch is rejected.
- Lifecycle GREEN: the focused PostgreSQL test exited 0 in 17.054s. The production E2E now resolves all 14 valid rows, creates one draft, ignores 13 rows, and asserts `completed`, non-null `completed_at`, total/valid `14/14`, pending `0`, ignored `13`, failed `0`; `TestPOIEndToEnd` exited 0 in 17.061s.
- Failure-stage RED: focused processor coverage exited 1 in 2.485s because claim and commit errors left batches uploaded/processing with no durable stable failure code. A separate same-size object mutation returned nil and ran the parser because only metadata size was verified.
- Failure-stage implementation: claim and commit failures route through exact-attempt `FailProcess` as `IMPORT_CLAIM_FAILED` and `IMPORT_COMMIT_FAILED`. The store accepts the exact current Job from uploaded or processing state, fences stale attempts, and makes same-job/code terminal replay idempotent. The processor calculates SHA-256 after its bounded read and rejects a digest mismatch permanently as `IMPORT_FILE_INVALID` before parsing.
- Failure-stage GREEN: focused importing tests, including the happy/phone cases, exited 0 in 1.351s; `TestImportProcessingStoreMarksOnlyCurrentJobFailed` exited 0 in 17.796s.
- Compatibility RED/GREEN: the import mapper initially rejected both the legacy `{batchId}` event and an additive-field payload (focused exit 1 in 3.9s). It now defaults missing parser version to V1, accepts additive fields, preserves the original payload, and still rejects malformed, trailing, nil/cross-aggregate identities; the same focused test exited 0 in 0.632s.

### Controller review round 3: renewable leases, drain, and observability

- Lease/drain RED: focused Job tests failed because a long handler never renewed its lease and external cancellation reached the handler rather than quiescing claims. Focused Worker tests also observed no force-stop or database close at the shutdown deadline.
- Lease/drain implementation: the Job store adds an owner/status/unexpired lease renewal CAS; the runner heartbeats at one-third of the lease, cancels and fences a handler on renewal error/lost ownership, and leaves complete/fail untouched after lease loss. Normal Worker cancellation stops new claims and drains the active handler; an internal loop failure or elapsed shutdown deadline force-cancels it with stable `HANDLER_CANCELED`. Completion, failure, and renewal use fresh bounded contexts so the canceled polling context cannot prevent finalization.
- A final lease-fencing RED proved an expired owner could still complete before another worker reclaimed the row (focused PostgreSQL exit 1 in 13.428s). Complete and fail SQL now also require `lease_expires_at > now`; the focused expired-lease test exited 0 in 13.254s.
- Lease/drain GREEN: the complete Job unit package exited 0 in 4.107s; focused Worker drain/force/lifecycle coverage exited 0 in 1.543s. The real PostgreSQL heartbeat test kept a 300ms lease through a 450ms handler, prevented a second owner from reclaiming, and completed once with attempt 1 (focused exit 0 in 15.725s).
- Failure observability uses stable, sanitized observations containing Job ID, kind, attempt, bounded outcome/code, dead flag, and duration. Structured logs intentionally omit raw handler errors. Prometheus labels use only Job kind/outcome/code and never Job ID or attempt.

### Controller review round 3: stronger reconciliation and Worker operations

- Reconciliation RED: after injecting an inactive dictionary target, the focused PostgreSQL fixture still counted only one cuisine orphan instead of two (exit 1 in 15.803s).
- Reconciliation implementation: dictionary targets and translations require active rows; all approved POI references reject soft-deleted targets; import batch-to-Job requires kind plus exact `batch UUID:parser version` dedupe identity; and the reverse `process_job_batch` family detects orphan or cross-identity import Jobs. The reusable fixture now covers 29 families and 33 source rows.
- Reconciliation GREEN: `TestReferenceStoreFindsEverySupportedFamilyWithoutGuessingUnknownKinds` exited 0 in 16.169s, and the production E2E requires the exact 29-family/33-source report.
- Operability RED: focused Bootstrap tests initially failed to compile because no Worker metrics/router, backlog observation seam, separate internal address, or structured Job logger existed. The first `jobctl` test likewise failed because no command boundary existed.
- Operability implementation: `WORKER_INTERNAL_ADDR` defaults to `:8082` and must differ from both API listeners. BuildWorker alone binds the internal server; `NewWorker` remains safe for in-process tests. `/healthz`, `/readyz`, and a per-Worker Prometheus registry expose process/readiness, Job outcome/duration, and low-frequency Outbox backlog metrics. A dead-only `jobctl replay <job-id>` command uses the existing PostgreSQL replay CAS; invalid UUIDs, missing database configuration, connection failures, missing rows, and non-dead states fail closed.
- Operability GREEN: the focused Bootstrap/config/metrics/logger/maintenance tests exited 0 in 5.2s; `cmd/jobctl` exited 0 in 1.4s. Compose host publications are now loopback-bound, the Make build gate includes jobctl, and the runbook documents Worker probes, metrics, and exact dead-job replay.
- A final cardinality RED showed an unregistered Job kind and arbitrary Outbox kind appeared verbatim in the scrape. Production metrics now whitelist the two Job kinds and three approved Outbox event kinds, collapsing everything else to one `unknown` bucket; the focused scrape/logger tests exited 0 in 2.390s and prove UUID-bearing values cannot become labels.
- Deferred Minors: an Outbox partial/expression index was not added because the approved Task 09 scope forbids a new migration unless the schema cannot support the behavior, and backlog counting runs only once per five-minute maintenance round. Duplicate reconciliation report suppression beyond the durable hourly Job dedupe key is also deferred; reports are read-only and bounded, while sink-level exactly-once semantics are not part of the approved observer contract.

### Controller review round 3 verification

- `GOPROXY=off go test -timeout=1m ./internal/platform/jobs ./internal/content/importing ./internal/content/poi ./internal/bootstrap ./cmd/jobctl -count=1` exited 0 (2.272s, 3.681s, 4.524s, 5.092s, and 3.660s respectively).
- The final `GOPROXY=off go test -race -timeout=1m ./internal/bootstrap ./internal/platform/jobs ./internal/content/importing ./internal/content/poi ./cmd/jobctl -count=1` exited 0 (4.757s, 5.251s, 4.750s, 4.788s, and 5.922s respectively).
- The selected PostgreSQL content gate covering processing, actual-POI resolution lifecycle, and all reconciliation families exited 0 in 83.179s. The production E2E exited 0 in 17.061s.
- The complete PostgreSQL Job store behavior suite, including concurrent claiming, expiry fencing, live heartbeat, dead replay, and maintenance dedupe, exited 0 in 16.514s after the final lease-expiry SQL change.
- After the final SQL generation, `go tool sqlc compile`, the non-mutating `scripts/verify-sqlc.sh`, `backend-format-check`, `backend-vet`, and builds for API, Worker, migrate, and jobctl all exited 0. Per controller direction, the already-passing full `make backend-check` was not repeated for this review-only fix round.
- The official `docker:29-cli` Compose parser accepted the final loopback-bound `deploy/compose/backend.yaml` with exit 0.

## Final implementation self-review

Result: `DONE_WITH_CONCERNS`; implementation is ready for controller review, while trace closure deliberately remains pending.

- Scope and provenance: the implementation range starts at base commit `e5bb35dd96c513ff06d0347860494dc4fc5ae793`; every task commit has the exact `Task-ID: poi-backend/09-run-worker-and-sample-acceptance` trailer. The changed paths map to the approved Worker, import/reconciliation, E2E, local operations, CI, test/report, lifecycle, and least-privilege replay scope. The only added migration is the reviewed replay capability boundary; it adds no foreign key. No broker, cache, gateway, search/CDN consumer, or private workbook was added.
- Lifecycle and privacy: regular trace validation returned `OK`; the task remains `in-progress`, ticket remains `claimed`, `result.json` is absent, and STEP-007 remains pending. The only remaining worktree change is the pre-existing user-owned `progress.md`, which was never staged. No workbook file or `.turbo` path appears in the implementation range.
- Concerns/known limits: the approved schema has no actor master, so reconciliation can validate only actor ID/name structural pairing; authenticated manual Admin translations are approved on write because V1 has no separate approval endpoint; local host Compose was exercised through the official Docker CLI image because its installed Docker client lacks the v2 plugin; and the full race run predates only the Makefile timeout-headroom change, which was instead covered by the fresh non-mutating vet/build gate.

### Controller review round 3 correction pass after `69bfbc1`

- Long import commit RED: the real PostgreSQL advisory-trigger test paused an actual `content.poi_import_records` insert. While paused, both Job heartbeat renewal and a reclaim update timed out behind the early `FOR SHARE` Job lock (focused exit 1 in 13.10s). Commit processing now locks batch and candidate rows first, keeps record/match/batch-ready writes invisible in one transaction, and takes a short final Job lock immediately before commit. That lock validates kind, dedupe, actual JSON payload batch/parser identity (legacy absent parser version means V1), running attempt, owner, and unexpired lease. Heartbeats no longer block; reclaim or expiry before the final lock rolls all hidden writes back. Claim and fail use the same batch→Job order.
- Cancellation/shutdown RED: the runner waited beyond 40ms for a cancellation-ignoring handler after lease loss; `Processor.fail` made zero durable failure calls after cancellation because it reused the canceled context; a readiness scrape remained blocked past 200ms; and a Worker loop drain plus database close consumed separate 25ms budgets. The runner now abandons a fenced handler without waiting, ForceStop returns through handler-context cancellation, processor failure uses a fresh bounded 10-second context, readiness probes are capped at 100ms, and Worker drain/force/close share one shutdown deadline. A real PostgreSQL final-attempt test proves force cancellation leaves Job `dead/HANDLER_CANCELED` and batch `failed/OBJECT_OPEN_FAILED`.
- Reconciliation semantics RED: retained soft-deleted cities/media/POIs were reported as orphans, while Job payload identity was not checked. Reconciliation now treats retained inactive/soft-deleted history as present, while still reporting hard-missing, wrong-type, wrong-kind/dedupe, and cross-identity references. Both batch→Job and Job→batch checks validate JSON `batchId` and parser version with legacy V1 default. The fixture contains 29 families and 35 corrupt sources; the production E2E expectation is 35/29. Reconciliation observations now carry the stable Job ID and durable dedupe window so external sinks can suppress repeated delivery.
- Import operations RED: focused tests failed to compile because no durable import snapshot model/reader/metrics existed. A single PostgreSQL statement now produces one MVCC snapshot every five-minute maintenance round: batch/record statuses, seven bounded quality codes, candidate/accepted/created-draft/ignored/field-suggestion totals, oldest non-terminal batch age, and nine stable failure stages, with unknown buckets. Gauge vectors reset from each successful snapshot; read failure fails the maintenance round rather than marking stale values fresh. The runbook maps every metric.
- Expired-dead observation RED: Job sweep tests failed because the prior claim-side update returned no transitioned fields. `SweepExpired` now returns stable Job rows, and Runner emits exactly one dead observation with `LEASE_EXPIRED_MAX_ATTEMPTS`; a second sweep returns none.
- Replay audit RED: command and store tests failed because replay accepted only Job ID/time, used generic `DATABASE_URL`, and had no audit transaction. `jobs.Replayer` now accepts explicit Job/operator UUID/operator name/reason/time. `jobctl` requires `JOBCTL_DATABASE_URL` and explicit flags. The dead→pending update and `platform.job.replayed` audit insert commit together; a PostgreSQL trigger-forced audit failure proves rollback leaves the Job dead. Normal output contains only Job ID, and the runbook documents a dedicated least-privilege role with only platform schema usage, Job select/update, and audit insert grants—never Admin/API/Worker privileges.
- Deferred minor remains unchanged: no Outbox expression/partial migration was added because maintenance reads only every five minutes and Task 09 forbids a migration unless existing schema cannot support approved behavior.

### Correction-pass verification

- Focused unit GREEN: importing/platform jobs/bootstrap correction tests passed. A subsequent race run found one test-only asynchronous close counter race; replacing the bare counter with a channel made `GOPROXY=off go test -race -timeout=2m ./internal/bootstrap -count=1` pass in 4.044s. In the same initial race command, platform jobs, importing, POI, and jobctl passed in 5.502s, 7.453s, 4.360s, and 4.905s.
- Focused real PostgreSQL GREEN: commit heartbeat/reclaim/expiry final-lock proof passed in 16.760s; force-canceled final import passed in 15.208s; operational snapshot passed in 14.425s; retained-history/corrupt-reference reconciliation passed in 14.299s. The complete race-enabled Job store behavior suite, including stable dead sweep and audited replay rollback, passed in 16.001s.
- Production E2E GREEN: `GOPROXY=off go test -race -timeout=3m ./tests/integration -run '^TestPOIEndToEnd$' -count=1` passed in 16.553s with the 35-source/29-family reconciliation assertion.
- Generation/quality GREEN: `go tool sqlc compile`, the non-mutating `scripts/verify-sqlc.sh`, `make backend-format-check backend-vet backend-build`, and official `docker:29-cli` Compose config validation all exited 0. An all-package compile-only `go test ./... -run '^$'` exited 0.
- Per controller direction, this correction pass did not rerun full `make backend-check`. Trace status remains `in-progress`, ticket remains `claimed`, STEP-006 remains in progress, no `result.json` exists, and closure remains pending controller review.

### Controller review round 4: one-budget shutdown finalization

- RED: a real PostgreSQL Worker test canceled a final-attempt import while its object-open failure was still being persisted. The Job became `dead/HANDLER_CANCELED` before the batch reached `failed/OBJECT_OPEN_FAILED`, proving that the prior force path could consume the entire shutdown deadline before business failure persistence finished.
- Implementation: external shutdown now spends the first half of one shared shutdown deadline draining normally, then force-cancels the active handler while retaining the remaining budget for cooperative handler cleanup, Job terminalization, loop collection, and database close. Internal-loop failure forces immediately with the full remaining budget. `Runner.ForceStop(ctx)` is concurrent and idempotent; it waits for a cooperative canceled handler for the smallest of half the force budget, one-third of the lease, or ten seconds, while lease loss still abandons immediately. Complete/fail operation contexts are clamped to the same force deadline.
- GREEN: `TestWorkerForceStopLetsImportFailureFinishBeforeJobTerminalization` proves the batch reaches `failed/OBJECT_OPEN_FAILED` before the Job reaches `dead/HANDLER_CANCELED`, close observes terminal state exactly once, and total shutdown remains bounded by the configured deadline. The combined shutdown and durable-dead-observation PostgreSQL run passed in 29.318s (33.73s wall).

### Controller review round 4: bounded API/import observations

- RED: domain resolution had no observer seam, API `/metrics` had no version-conflict counter, and durable import-flow snapshot tests counted provisional `create_draft` and `ignored` rows as finalized outcomes.
- Implementation: exact `POI_IMPORT_VERSION_CONFLICT` resolution failures emit a domain observation. API wiring records an OpenTelemetry counter and a private Prometheus counter with only the exact bounded conflict code or `unknown`; the API internal router combines the default gatherer with that private registry without changing the Worker's isolated registry. Durable flow SQL counts created drafts only when status, final decision, and linked POI agree, and counts ignored records only when status and final decision agree.
- GREEN: race-enabled bootstrap/importing tests prove exact/unknown metric labels, default-registry coexistence, no UUID-bearing label exposure, and Worker `/metrics` isolation. `TestImportOperationalStoreSnapshotsDurableBoundedSignals` passed against PostgreSQL in 15.967s (18.68s wall) with provisional rows excluded.

### Controller review round 4: durable expired-dead delivery

- RED: direct in-process sweep observation could be lost if the process stopped after committing the expired Job's `dead` transition but before invoking observers.
- Implementation: the sweep now updates the Job and inserts one deterministic `platform.job.dead` Outbox event in the same PostgreSQL statement. The event carries only the stable original Job identity/kind/dedupe/attempt/code, maps to one logical `platform.job.dead.observe` Job keyed by event ID, and invokes the existing bounded failure/outcome observers. Observation Jobs are excluded from recursive dead-event creation. The guarantee is durable at-least-once with stable dedupe identity, not physical exactly-once.
- GREEN: the store test proves the exact five-field payload, stable deterministic event ID, and one event after repeated sweep. A restart test proves sweep commit, process loss before observation, later dispatcher handoff, duplicate handoff dedupe, exact original-Job observation, and no recursive event if the observation Job itself expires. The combined real PostgreSQL bootstrap run passed in 29.318s; the complete Job Store PostgreSQL behavior suite passed in 15.309s (16.50s wall).

### Controller review round 4: least-privilege audited replay

- RED: replay required direct `SELECT/UPDATE` on `platform.jobs` and `INSERT` on `platform.audit_log`, which exceeded the dedicated operator command's mutation boundary.
- Implementation: migration `00010` adds `platform.replay_dead_job(uuid,uuid,text,text,timestamptz)` as a `SECURITY DEFINER` function with fixed `pg_catalog, pg_temp` search path, bounded non-zero inputs, `PUBLIC` execute revoked, and one atomic dead-to-pending transition plus immutable audit insert. The Go store now validates its request and invokes only this function. The runbook grants the dedicated role only database connect, platform schema usage, and function execute; no table DML or invented identity-master validation is required.
- GREEN: a real least-privilege role executes replay through the Store while direct Job update and audit insert are denied; admin verification sees the exact pending state and operator/reason audit. Existing replay, audit rollback, and transition tests remain green. Migration up-10/down-0/up-10, security/search-path/ACL, and zero-UUID checks passed in 15.298s (18.83s wall).

### Controller review round 4 final focused verification

- `make sqlc-check` exited 0 in 0.84s after gofmt. With explicit Colima Testcontainers socket configuration, `GOPROXY=off go test -race -p=1 -timeout=5m ./internal/bootstrap ./internal/platform/jobs ./internal/content/importing ./internal/content/poi ./cmd/jobctl -count=1` exited 0 in 42.83s (package times 30.157s, 2.414s, 2.527s, 1.845s, and 1.501s). An initial attempt without the explicit socket did not start containers because Testcontainers could not identify the rootless provider; the same command was rerun with the active Colima socket and passed.
- All newly added PostgreSQL proofs passed independently: shutdown plus dead-observation restart 33.73s wall, import operational snapshot 18.68s, complete Job Store including durable sweep and least-privilege/audited replay 16.50s, and migration up/down/up 18.83s. Production `TestPOIEndToEnd` passed in 19.344s (21.14s wall).
- `make check-no-foreign-keys backend-format-check backend-vet backend-build` exited 0 in 95.94s and checked all ten migration files. The official `docker:29-cli` Compose parser exited 0 in 0.63s. `git diff --check` remained clean.
- Per controller direction, this round did not run full `make backend-check`. Trace status remains `in-progress`, ticket remains `claimed`, STEP-006 remains in progress, STEP-007 remains pending, no `result.json` exists, and closure remains reserved for controller review.

### Controller review round 5: shutdown handoff and occurrence identity

- Lifecycle RED: a force stop committed between Job claim and active-attempt registration was lost; external drain let terminal persistence retain the pre-shutdown operation budget and race database close; an in-flight lease renewal likewise retained its old budget. A further focused RED proved that a canceled force budget could be replaced by a later, wider quiesce budget.
- Lifecycle implementation: one runner mutex now atomically latches the earliest shutdown context, forced state, active attempt, and generation-tagged store operation. Quiesce rebudgets lease/terminal operations without canceling the handler; force also cancels the current or next claimed attempt. Lifecycle-canceled renewals retry under the latched budget rather than masquerading as lease loss. Worker latches its single shutdown deadline before canceling claim loops, so terminal persistence completes or times out before database close.
- Dead occurrence RED/GREEN: the restart test observed only one dead event after replaying and killing the same Job again. Sweep identity now includes the terminal occurrence timestamp, and the strict seven-field payload carries matching event ID and occurrence time through Outbox, observation Job, logs, and observers. The real restart/replay/second-death test passed in 15.68s and proves two distinct events and two deliveries while a repeated sweep of one transition remains idempotent.
- Replay chronology RED/GREEN: a function-only role could call the five-argument replay function with `infinity` or a future timestamp. Replay now exposes only four arguments and derives one `statement_timestamp()` internally for Job availability/update and audit occurrence. The least-privilege PostgreSQL test passed in 13.59s, rejects both caller-controlled five-argument calls and direct table DML, and proves exact chronology inside a database clock window. Migration up/down/up, four-argument arity, fixed search path, revoked `PUBLIC`, and zero-UUID validation passed in 15.53s.
- Final focused verification: the four lifecycle regressions passed under `-race` (jobs 1.915s, bootstrap 1.873s); full jobs/jobctl unit packages and affected bootstrap tests also passed under `-race`. `make sqlc-check` passed in 0.93s; production `TestPOIEndToEnd` passed in 17.04s; `make check-no-foreign-keys backend-format-check backend-vet backend-build` passed in 94.61s; official `docker:29-cli` Compose config passed in 0.35s; and `git diff --check` remained clean. Per controller direction, full `make backend-check` was not rerun.
- Trace remains deliberately open: task `in-progress`, ticket `claimed`, STEP-006 `in-progress`, STEP-007 pending, and no `result.json`.

### Controller review round 6: handler compensation shares the Worker deadline

- RED: a deterministic `Worker → Runner → import JobHandler → Processor` unit held `FailProcess` without releasing it after object cancellation. With a 200ms Worker budget, `FailProcess` received an independent deadline about ten seconds later; Job terminalization and database close both started before compensation returned. A second RED began `FailProcess` during quiesce and proved Force neither canceled nor retried it under the tighter cleanup budget. The focused failures completed in 0.15s and 0.22s.
- Implementation: the Jobs package now carries a concurrency-safe handler cleanup budget in the handler context. Quiesce latches the shared terminal deadline; Force first narrows cleanup to the earliest of half the remaining terminal budget, one-third of the lease, or ten seconds, interrupts active generation-tagged compensation operations, then cancels the handler. `Processor.fail` retries only lifecycle-interrupted `FailProcess` calls. Claim-gap handlers inherit the latched budget. Runner waits for active cooperative compensation before terminalizing; if the shared terminal deadline expires first, it leaves the Job running for lease expiry/sweep. Handlers with no compensation retain the prior bounded force behavior, and lease loss still abandons immediately.
- GREEN: both deterministic compensation-order tests passed, including an in-flight quiesce-to-force retry with an earlier deadline. A separate runner regression proves exhausted compensation leaves the Job running without Complete/Fail. The combined race gate for compensation, claim-gap, noncooperative force, lease loss, renewal rebudget, terminal persistence, and standalone processor failure contexts passed in 9.72s (jobs 2.032s, importing 1.492s, bootstrap 2.155s).
- Real PostgreSQL and quality evidence: `TestWorkerForceStopLetsImportFailureFinishBeforeJobTerminalization` passed in 16.51s, preserving batch-failed before Job-dead ordering. `make backend-format-check backend-vet backend-build` passed in 4.88s, and `git diff --check` remained clean. Per controller direction, full `make backend-check` was not run.
- Trace remains deliberately open: task `in-progress`, ticket `claimed`, STEP-006 `in-progress`, STEP-007 pending, and no `result.json`.

### Controller review round 7: incomplete compensation never terminalizes the Job

- RED: the cleanup-order fix still treated a naturally expired `FailProcess` as an ordinary handler failure once the compensation call returned. A focused Runner test observed the Job become `dead/HANDLER_FAILED` with one failure CAS after an 80ms cleanup deadline. The real Worker/Processor composition likewise observed Job terminalization and a simulated dead Job even though the batch failure had not persisted. The focused REDs completed in 0.04s and 0.15s.
- Implementation: Jobs now defines the typed `ErrCleanupIncomplete` sentinel and a cause-preserving constructor. A lifecycle-interrupted compensation call still retries; any final `FailProcess` error is explicitly marked incomplete because no durable batch failure exists. Runner recognizes only that marker—not arbitrary deadline errors—and abandons the lease without Complete, Fail, or terminal observation. The Job therefore remains running for lease expiry and durable sweep.
- GREEN: the new Runner and Worker/Processor regressions passed. The complete focused race set covering incomplete cleanup, dynamic rebudget, deadline exhaustion, claim-gap, non-compensation force, lease loss, renewal, terminal persistence, and standalone processor failure contexts passed in 13.08s (jobs 2.232s, importing 1.579s, bootstrap 2.247s). The real PostgreSQL successful-compensation shutdown path still passed in 16.93s and retained batch-failed before Job-dead ordering. Formatting, vet, and all backend command builds passed in 4.49s; `git diff --check` remained clean.
- Per controller direction, full `make backend-check` was not run. Trace remains `in-progress`, ticket `claimed`, STEP-006 `in-progress`, STEP-007 pending, and no `result.json` exists.

### Controller review round 8: cleanup completion publishes its final outcome atomically

- RED: `-race -count=20` reproduced the gap between `finish()` removing the active cleanup and the handler goroutine sending its result. Runner misclassified 5/20 attempts as `dead/HANDLER_CANCELED`; the real `Worker → Runner → import JobHandler → Processor` composition did the same in 6/20 attempts. The new atomic-finish seam also first failed to compile against the old zero-argument API.
- Implementation: cleanup finish now accepts the operation error and final handler outcome. Under the cleanup-budget mutex it either leaves a lifecycle-interrupted failed operation unpublished for retry, or publishes the final outcome before removing the active generation and waking Runner. Runner snapshots active state and the published outcome atomically after cleanup and terminal deadlines; a published outcome, including nil success, wins over synthesized cancellation. Processor constructs its original, permanent, or `CleanupIncomplete` outcome before finish, preserving the existing lifecycle rebudget retry.
- GREEN: the deadline-incomplete and successful-compensation Runner regressions passed under `-race -count=50` in 4.31s wall. The incomplete and successful Worker/Processor composition regressions passed together under `-race -count=50` in 18.52s wall; successful compensation now explicitly proves `dead/HANDLER_FAILED`, not synthesized `HANDLER_CANCELED`. Full affected Jobs and importing race packages plus the focused Worker lifecycle set passed in 4.16s wall (jobs 1.573s, importing 2.486s, bootstrap 2.031s). The real PostgreSQL shutdown path passed under race in 16.02s wall (package 14.785s), preserving durable batch failure before Job terminalization. Formatting, vet, and all backend command builds passed in 4.89s; `git diff --check` remained clean.
- Per controller direction, full `make backend-check` was not run. Trace remains `in-progress`, ticket `claimed`, STEP-006 `in-progress`, STEP-007 pending, and no `result.json` exists.

### Controller verification correction: align PostgreSQL integration budgets

- RED/root cause: the first full `make backend-check` reached `go test -race ./...` and failed only `TestExpiredMaxAttemptObservationSurvivesSweepCrashAndRestartDelivery`. Under concurrent package/container load, the PostGIS image emitted its second required ready message just after the test's 45-second whole-test context expired. The same test passed alone in 13.46s. These two Task 09 bootstrap integration tests were the only PostgreSQL integration tests using a 45-second budget; the repository pattern is two minutes.
- Minimal correction: both bootstrap PostgreSQL integration contexts now use the existing two-minute repository budget. The PostGIS `BasicWaitStrategies` readiness condition, production behavior, and all business assertions are unchanged.
- Focused GREEN: both `TestExpiredMaxAttemptObservationSurvivesSweepCrashAndRestartDelivery` and `TestWorkerForceStopLetsImportFailureFinishBeforeJobTerminalization` passed together under race in 27.932s. A fresh full `make backend-check` remains required before trace closure.
