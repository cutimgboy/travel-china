### Task 9: 接通 Worker 与样例端到端验收

**Trace:** `poi-backend/09-run-worker-and-sample-acceptance`

**Files:**

- Create: `backend/internal/platform/jobs/{model,store,runner,registry}.go`
- Create: `backend/internal/platform/jobs/{runner,registry}_test.go`
- Create: `backend/internal/platform/jobs/queries/jobs.sql`
- Generate: `backend/internal/platform/jobs/postgres/dbgen/**`
- Create: `backend/internal/platform/jobs/postgres/{store,store_test}.go`
- Create: `backend/internal/platform/outbox/{model,store,dispatcher,registry}.go`
- Create: `backend/internal/platform/outbox/{dispatcher,registry}_test.go`
- Create: `backend/internal/platform/outbox/queries/outbox.sql`
- Generate: `backend/internal/platform/outbox/postgres/dbgen/**`
- Create: `backend/internal/platform/outbox/postgres/{store,store_test}.go`
- Create: `backend/internal/content/importing/job_handler.go`
- Create: `backend/internal/content/poi/reference_reconciler.go`
- Create: `backend/internal/content/poi/reference_reconciler_test.go`
- Modify: `backend/internal/bootstrap/worker.go`, `backend/cmd/worker/main.go`, `backend/sqlc.yaml`
- Create: `backend/tests/integration/poi_end_to_end_test.go`
- Create: `deploy/compose/backend.yaml`, `docs/runbooks/poi-backend-local.md`
- Create: `.github/workflows/backend.yml`
- Modify: `.env.example`, `Makefile`, `README.md`

**Interfaces:**

- Consumes: persisted Outbox/Jobs, importing Service, POI publishing/public handlers and reference queries from Tasks 3–8.
- Produces: durable Outbox dispatcher and Worker runner, orphan reconciler, local Compose and `make backend-check`.
- Preserves: at-least-once delivery; handlers own idempotency and no task relies on process memory for durability.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate ticket 09 trace against the actual integrated base, then claim it.

- [ ] **Step 2: Write failing Outbox handoff and Job lease/retry/idempotency tests**

Define:

~~~go
type Handler interface {
    Kind() string
    Handle(ctx context.Context, job Job) error
}

type Runner struct {
    store        Store
    handlers     map[string]Handler
    workerID     string
    lease        time.Duration
    pollInterval time.Duration
    clock        Clock
}

func (r *Runner) Run(ctx context.Context) error
func (r *Runner) RunOnce(ctx context.Context) (bool, error)
~~~

Unit tests cover Outbox event-to-Job dedupe, crash between attempts, unknown Job kind, successful completion, retryable exponential delay, permanent failure, panic recovery, cancellation and duplicate handler registration. Integration tests run two dispatchers and two workers against the same rows and prove one Outbox handoff and one Job lease owner per attempt.

- [ ] **Step 3: Implement PostgreSQL Outbox handoff, Job claiming and retries**

Claim registered Outbox kinds in a short transaction using `FOR UPDATE SKIP LOCKED`; insert the corresponding Job with `(kind,dedupe_key)` uniqueness and mark the Outbox row dispatched in the same transaction. `poi_import.process.requested` maps to a `poi_import.process` Job keyed by batch ID + parser version. Publication events remain recorded and intentionally unbound in this slice; metrics report them separately, and no fake search/CDN consumer marks them propagated.

Claim due jobs in a separate short transaction, set lease owner/expiry and increment attempt. Run handlers outside the claim transaction. Complete/fail operations compare job ID + lease owner; expired jobs are reclaimable. Backoff is deterministic with bounded jitter injected in tests. `dedupe_key` prevents duplicate business jobs.

- [ ] **Step 4: Register import processing and reference reconciliation**

`poi_import.process` opens the private object, parses it, persists records/candidates and transitions the batch idempotently. `reference.reconcile` executes explicit orphan queries for city, all dictionary kinds, media, POI children, current publication, import record/batch, matches/changes and job/outbox actor references. It returns counts and sample IDs only; it never auto-repairs.

- [ ] **Step 5: Write the failing end-to-end test first**

The test starts PostGIS and an in-memory object store, migrates/seeds, uploads the synthetic workbook through Admin generated Handler with an injected test authorizer, runs Worker until idle, resolves one record to create a restaurant draft, fills 13 locales/media/location, publishes, reads it from Public, mutates draft without publishing, verifies snapshot isolation, then offlines it and verifies Public exclusion.

Also inject one orphan per reference family after the normal run and assert reconciliation detects each exact family.

- [ ] **Step 6: Add local Compose and runbook**

`deploy/compose/backend.yaml` pins PostgreSQL/PostGIS and MinIO images, uses health checks, named volumes and no production secrets. `docs/runbooks/poi-backend-local.md` documents prerequisites, environment creation, `make backend-up`, migration/seed, API/Worker run, sample opt-in verification, reset of only the named local volumes and common failure diagnosis.

- [ ] **Step 7: Define the complete quality gate and CI**

Merge with existing frontend targets:

~~~make
backend-check: check-no-foreign-keys api-check db-test
	cd backend && test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './gen/*' -not -path '*/dbgen/*'))"
	cd backend && go vet ./...
	cd backend && go test -race ./...
	cd backend && go build ./cmd/api ./cmd/worker ./cmd/migrate
~~~

CI uses the fixed lockfiles, starts PostGIS/MinIO services, runs generation drift before tests and never accesses the private source workbook. Provide a separate `backend-format` target for rewriting; `backend-check` only checks and never changes files.

- [ ] **Step 8: Run final verification**

~~~bash
make backend-check
POI_IMPORT_SAMPLE_PATH=/Users/zhengwei/Downloads/深圳市_美食_海鲜河鲜_采集结果.xlsx ./scripts/verify-poi-sample.sh
git diff --check
git status --short
~~~

Expected: all automated checks pass; private sample reports only aggregate counts; `.turbo/` remains untracked and untouched; no source workbook is staged.

- [ ] **Step 9: Commit implementation and close the effort ticket**

~~~bash
git add backend deploy/compose/backend.yaml docs/runbooks/poi-backend-local.md .github/workflows/backend.yml .env.example Makefile README.md .scratch/poi-backend/issues/09-run-worker-and-sample-acceptance.md .trace/poi-backend/09-run-worker-and-sample-acceptance/task.json
git commit -m "feat(backend): complete POI vertical slice" \
  -m "Task-ID: poi-backend/09-run-worker-and-sample-acceptance"
~~~

Create `result.json` with every AC-PB result and the exact implementation commits, set ticket resolved/task closed, run trace validation with `--check-git`, then create `chore(trace): close poi-backend/09-run-worker-and-sample-acceptance`. Update `.scratch/poi-backend/map.md` only with lifecycle state changes; do not rewrite approved intent.

---

## Execution Handoff

Plan execution requires a clean isolated worktree based on a commit that already contains the root pnpm/Turbo foundation. Before Task 1, use `superpowers:using-git-worktrees`; before every implementation task use `tracing-code-changes` and `superpowers:test-driven-development`.

Two supported execution modes:

1. **Subagent-Driven (recommended):** use `superpowers:subagent-driven-development`, dispatch one fresh implementer per ticket and run spec/code review between tickets.
2. **Inline Execution:** use `superpowers:executing-plans`, execute serial batches in the current task and pause at ticket checkpoints.
