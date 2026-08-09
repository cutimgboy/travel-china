# Travel China POI 后端纵向切片 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立从 POI OpenAPI、Go API/Worker、PostgreSQL/PostGIS 正式模型、不可变发布快照到 Excel 采集复核的第一条生产级后端纵向切片。

**Architecture:** `content/poi` 作为正式 POI 深 Module，向 Admin/Public Transport 和 `content/importing` 暴露小 Interface；pgx/sqlc Adapter 隐藏事务、无外键引用校验、审计和 Outbox。OpenAPI 是 HTTP 唯一事实来源，Worker 只领取 PostgreSQL 持久任务，公开读只使用当前不可变发布快照。

**Tech Stack:** Go 当前受支持稳定版、`net/http`、Chi、oapi-codegen、pgx、sqlc、Goose、PostgreSQL/PostGIS、`pg_trgm`、Excelize、S3 兼容对象存储、Testcontainers、OpenAPI、Orval、pnpm/Turborepo

## Global Constraints

- 事实来源按 [`docs/README.md`](../../README.md)、[`CONTEXT.md`](../../../CONTEXT.md)、[`project-bootstrap.md`](../../architecture/project-bootstrap.md)、[`system-architecture.md`](../../architecture/system-architecture.md)、[`POI 获批设计`](../specs/2026-08-10-poi-ingestion-and-model-design.md) 和 [活动实施规格](../../../.scratch/poi-backend/spec.md) 的顺序读取。
- 全部业务 schema 禁止 `FOREIGN KEY`、`REFERENCES` 和级联删除；每个引用字段必须同时具有查询索引、Go 事务校验、删除保护、孤儿对账和集成测试，遵循 [`ADR-0001`](../../adr/0001-no-database-foreign-keys.md)。
- POI 主类型固定为 `attraction`、`restaurant`、`museum`、`shopping`、`experience`、`embassy`；酒店和交通枢纽不进入 POI。
- 正式语言固定为 `en`、`zh`、`zh-TW`、`ja`、`ko`、`vi`、`th`、`ms`、`fr`、`it`、`id`、`ru`、`pt`；发布不能把英语回退当作翻译完成。
- OpenAPI 是唯一 HTTP Interface；`backend/gen/**`、`backend/internal/**/dbgen/**` 和 `packages/api-client/src/generated/**` 均为生成目录，禁止手改。
- 正式业务事实使用强类型列、明确关系表和受控代码；`JSONB` 仅用于原始采集证据、字段差异、审计、任务 payload 和带 `schema_version` 的不可变发布快照。
- 所有依赖在执行当日选择受支持稳定版并固定到 `go.mod`、`package.json` 与 lockfile；Makefile、CI 和生成脚本禁止隐式安装 `@latest`。
- 根 pnpm/Turbo 工作区是 Task 2 的前置基础。当前 `main` 未包含该基础，`codex/ui-component-library` 已有对应实现；执行 worktree 必须基于已整合该基础的 commit，或先完成明确的 Git 集成，不能重复创建并覆盖根 `package.json`、`pnpm-lock.yaml`、`turbo.json` 或 Makefile。
- 管理员鉴权只建立 `AdminAuthorizer` seam；生产 bootstrap 默认使用拒绝 Adapter，测试显式注入允许 Adapter。不得添加可在生产启用的 Header 后门。
- 原始工作簿 `/Users/zhengwei/Downloads/深圳市_美食_海鲜河鲜_采集结果.xlsx` 含私有采集内容，不提交仓库。CI 使用无个人文本的合成工作簿；本地通过 `POI_IMPORT_SAMPLE_PATH` 对原文件执行附加验收。
- [`du-rc` 分析](../../../.scratch/poi-backend/du-rc-reference.md) 只提供集中 bootstrap、配置校验、context、中间件顺序、运维端口和 race test 参考；不复制其全局资源、手工路由、GORM/MySQL/Redis、进程内队列或厂内框架。
- [`Go 框架研究`](../../../.scratch/poi-backend/go-framework-reference.md) 只影响可验证的工程模式；不得因此把模块化单体改成微服务或引入第二套 HTTP/错误/配置框架。
- 每个任务严格测试先行。预期失败必须由新增行为造成；若测试先绿，先修测试，不直接写实现。
- 每个 ticket 使用 `tracing-code-changes`：先建立并验证 `task.json`，所有实现提交带固定 `Task-ID` trailer，验收后生成 `result.json` 并用独立 trace-close 提交关闭。
- 使用 `apply_patch` 修改手写文件；命令只生成明确标记的生成物和 lockfile。保留用户变更，开始每个 ticket 前运行 `git status --short`，遇到重叠文件立即停止该 ticket。

---

## Planned File Ownership

~~~text
travel-china/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go                     # API 进程入口
│   │   ├── worker/main.go                  # Worker 进程入口
│   │   └── migrate/main.go                 # Goose 受控入口
│   ├── gen/
│   │   ├── adminapi/admin.gen.go           # oapi-codegen 生成
│   │   └── publicapi/public.gen.go         # oapi-codegen 生成
│   ├── internal/
│   │   ├── bootstrap/
│   │   │   ├── config.go                   # 环境配置与启动校验
│   │   │   ├── app.go                      # composition root
│   │   │   ├── api.go                      # 业务与内部 HTTP Server
│   │   │   └── worker.go                   # Worker 装配
│   │   ├── transport/http/
│   │   │   ├── middleware/                 # request ID/IP/trace/log/metric/recover/timeout
│   │   │   ├── adminapi/                   # 生成 Interface Adapter
│   │   │   └── publicapi/                  # 生成 Interface Adapter
│   │   ├── content/
│   │   │   ├── poi/                        # 正式 POI Module 与 Interface
│   │   │   ├── importing/                  # 采集 Parser/匹配/复核 Module
│   │   │   ├── queries/                    # content sqlc 查询
│   │   │   └── postgres/dbgen/             # content sqlc 生成
│   │   ├── platform/
│   │   │   ├── audit/                      # 追加审计写入 Interface
│   │   │   ├── outbox/                     # Outbox 到 Job 的事务性交接
│   │   │   ├── jobs/                       # PostgreSQL Job Runner
│   │   │   └── media/                      # 媒体引用摘要
│   │   └── adapters/objectstore/            # S3 兼容 Adapter
│   ├── tests/
│   │   ├── contract/                       # OpenAPI 与生成约束
│   │   ├── integration/                    # Testcontainers 与 DB 集成
│   │   └── fixtures/                       # 无个人内容的合成工作簿 builder
│   ├── go.mod
│   ├── go.sum
│   └── sqlc.yaml
├── contracts/openapi/
│   ├── common.yaml
│   ├── admin-v1.yaml
│   ├── public-v1.yaml
│   ├── oapi-codegen-admin.yaml
│   └── oapi-codegen-public.yaml
├── packages/api-client/
│   ├── src/generated/{admin,public}/        # Orval 生成
│   ├── src/{browser-client,server-client,errors,index}.ts
│   ├── orval.config.ts
│   └── package.json
├── db/
│   ├── migrations/
│   │   ├── 00001_extensions_and_schemas.sql
│   │   ├── 00002_content_support.sql
│   │   ├── 00003_poi_write_and_publish.sql
│   │   ├── 00004_import_audit_and_jobs.sql
│   │   └── 00005_poi_dictionary_baseline.sql
│   ├── seeds/dev/00001_shenzhen_and_media.sql
│   └── README.md
├── deploy/compose/backend.yaml              # PostgreSQL/PostGIS + MinIO
├── scripts/
│   ├── generate-api.sh
│   ├── verify-generated.sh
│   ├── check-no-foreign-keys.sh
│   └── verify-poi-sample.sh
├── docs/runbooks/poi-backend-local.md
├── .env.example
├── Makefile
└── .github/workflows/backend.yml
~~~

Transport 只做生成 DTO、领域命令和响应之间的转换。`content/importing` 不能导入 `content/postgres/dbgen` 中的正式 POI 写查询；它只能使用自己的 Store 和 `poi.ImportTarget` Interface。

---

## Acceptance Coverage Matrix

| Acceptance | Implemented by | Primary evidence |
|---|---|---|
| AC-PB-001 | Tasks 1, 9 | 配置/中间件单测、进程构建、优雅停机集成测试 |
| AC-PB-002 | Task 2 | OpenAPI load、生成重放、Git 无漂移 |
| AC-PB-003 | Tasks 3, 4, 9 | migration 演练、禁外键扫描、引用并发与孤儿测试 |
| AC-PB-004 | Task 4 | 领域矩阵单测和 PostgreSQL Repository 集成测试 |
| AC-PB-005 | Task 5 | Admin strict handler HTTP 集成测试 |
| AC-PB-006 | Task 6 | 发布并发、快照隔离和 Public HTTP 集成测试 |
| AC-PB-007 | Tasks 7, 9 | 合成 fixture 与私有样例附加验收 |
| AC-PB-008 | Tasks 8, 9 | 导入幂等、状态机、重复采集和 Worker 重试测试 |
| AC-PB-009 | Tasks 3, 4, 9 | 关系清单与故意孤儿注入测试 |
| AC-PB-010 | Task 9 | `make backend-check` 与 CI workflow |

Approved design coverage is explicit as well:

| Design acceptance | Implemented by |
|---|---|
| AC-POI-001 | Tasks 3, 4, 7, 8 |
| AC-POI-002 | Tasks 3, 4, 6, 8 |
| AC-POI-003 | Tasks 7, 8 |
| AC-POI-004 | Tasks 4, 8, 9 |
| AC-POI-005 | Tasks 4, 8 |
| AC-POI-006 | Tasks 7, 9 |
| AC-POI-007 | Tasks 3, 4, 6, 9 |
| AC-POI-008 | Tasks 4, 7, 8 |
| AC-POI-009 | Tasks 4, 8 |
| AC-POI-010 | Tasks 4, 5, 6, 8 |
| AC-POI-011 | Tasks 2, 5, 6, 8, 9 |
| AC-POI-012 | Tasks 7, 9 |
| AC-POI-013 | Tasks 3, 4, 9 |
| AC-POI-014 | Tasks 3, 4, 6 |

---

### Task 1: 建立 Go 运行与测试基础

**Trace:** `poi-backend/01-bootstrap-go-runtime`

**Files:**

- Create: `backend/go.mod`, `backend/go.sum`
- Create: `backend/cmd/api/main.go`, `backend/cmd/worker/main.go`, `backend/cmd/migrate/main.go`
- Create: `backend/internal/bootstrap/{config,config_test,app,api,worker}.go`
- Create: `backend/internal/transport/http/middleware/{chain,request_id,client_ip,trace,recoverer,access_log,metrics,timeout,error_writer}.go`
- Create: `backend/internal/transport/http/middleware/chain_test.go`
- Create: `backend/tests/integration/postgres.go`
- Modify: `Makefile`, `.env.example`, `.gitignore`
- Delete: `backend/cmd/api/.gitkeep`, `backend/cmd/worker/.gitkeep`, `backend/cmd/migrate/.gitkeep`, `backend/internal/bootstrap/.gitkeep`

**Interfaces:**

- Consumes: environment variables and a PostgreSQL DSN; no domain Module.
- Produces: `bootstrap.LoadConfig`, `bootstrap.BuildAPI`, `bootstrap.BuildWorker`, `middleware.Chain`, Make targets `backend-test`, `backend-build` and `backend-check`.
- Preserves: one Go Module at `backend/go.mod`; API and Worker share construction code but remain independent binaries.

- [ ] **Step 1: Create and validate the trace contract**

Read `.scratch/poi-backend/issues/01-bootstrap-go-runtime.md`, trace schemas and workflow. Create `.trace/poi-backend/01-bootstrap-go-runtime/task.json` with the actual 40-character `git rev-parse HEAD`, map all ticket requirements and acceptance checks, validate it, then set ticket/task lifecycle to claimed/in-progress:

~~~bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/poi-backend/01-bootstrap-go-runtime --repo-root .
~~~

Expected: exit 0 before any runtime file changes.

- [ ] **Step 2: Write failing configuration and middleware tests**

Define the intended configuration Interface in tests:

~~~go
type Config struct {
    APIAddr           string
    InternalAddr      string
    DatabaseURL       string
    MigrationDir      string
    TrustedProxyCIDRs []netip.Prefix
    ShutdownTimeout   time.Duration
    RequestTimeout    time.Duration
    JobTimeout        time.Duration
    Environment       string
}

func LoadConfig(lookup func(string) (string, bool)) (Config, error)
func (c Config) Validate() error
~~~

`config_test.go` must prove missing `DATABASE_URL`, identical public/internal addresses, invalid trusted proxy CIDR, non-positive timeouts and unknown environments fail; a complete environment succeeds. `chain_test.go` must prove middleware order is request ID → trusted client IP → trace → access log/metrics → recover → timeout → handler, preserves only a valid bounded `X-Request-ID`, creates one when absent, returns it on every response, rejects spoofed forwarding headers from untrusted peers, returns the standard JSON error on panic/timeout, and never logs request bodies.

- [ ] **Step 3: Run the tests and verify the red state**

~~~bash
cd backend
go test ./internal/bootstrap ./internal/transport/http/middleware
~~~

Expected: FAIL because the module and tested packages do not exist.

- [ ] **Step 4: Initialize the Go Module and pin runtime dependencies**

Use the execution-day supported stable Go toolchain:

~~~bash
cd backend
go mod init github.com/cutimgboy/travel-china/backend
go get github.com/go-chi/chi/v5@latest
go get github.com/jackc/pgx/v5@latest
go get github.com/pressly/goose/v3@latest
go get github.com/testcontainers/testcontainers-go/modules/postgres@latest
go get go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp@latest
go get github.com/prometheus/client_golang@latest
go mod tidy
~~~

`go.mod` must record exact resolved versions. Do not create `go.work`, use GORM, or add Redis.

- [ ] **Step 5: Implement explicit configuration and middleware**

`LoadConfig` receives a lookup function for deterministic tests, applies explicit defaults only for addresses/timeouts/environment, requires `DATABASE_URL`, and returns joined field errors. Use `log/slog` JSON output. Metrics and logs use the matched route pattern/operation, never raw URL as a high-cardinality label. The middleware constructor must keep order visible:

~~~go
func Chain(
    logger *slog.Logger,
    tracerProvider trace.TracerProvider,
    meter metric.Meter,
    trustedProxies []netip.Prefix,
    requestTimeout time.Duration,
) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return RequestID(
            TrustedClientIP(trustedProxies,
                Trace(tracerProvider,
                    AccessLogAndMetrics(logger, meter,
                        Recoverer(logger,
                            Timeout(requestTimeout, next),
                        ),
                    ),
                ),
            ),
        )
    }
}
~~~

Use typed context keys and expose `RequestIDFromContext(ctx) (string, bool)`. Panic, timeout, not-found and method-not-allowed all use one `ErrorWriter` implementing the approved JSON shape; when a handler has already started a response, it records the failure without trying to write a second header/body.

- [ ] **Step 6: Implement API, Worker and migrate composition roots**

Use `signal.NotifyContext` in each `main.go`; no package calls `os.Exit` except `main`. `BuildAPI` opens and pings `pgxpool`, exposes `/healthz`, `/readyz` and `/metrics` on the internal Router, and initially mounts an empty business Router. `BuildWorker` opens the same pool but starts no processors until Task 9. `cmd/migrate` accepts only `up`, `status` and `version`; do not expose automatic production `down`.

~~~go
type API struct {
    Business *http.Server
    Internal *http.Server
    DB       *pgxpool.Pool
}

func BuildAPI(ctx context.Context, cfg Config, logger *slog.Logger) (*API, error)
func (a *API) Run(ctx context.Context) error
func (a *API) Close(ctx context.Context) error
~~~

Internally model long-running dependencies with a small `Start(context.Context) error` / `Stop(context.Context) error` lifecycle seam. Tests inject fake components to prove startup failure cleanup, signal cancellation, stop order and shutdown timeout; do not introduce Kratos App or Wire.

- [ ] **Step 7: Add Testcontainers and Make interfaces**

`backend/tests/integration/postgres.go` exposes `StartPostgres(ctx, t) PoolInfo`, starts a pinned PostGIS image, registers cleanup and returns DSN/pool. HTTP tests use `httptest` and assert stable route patterns rather than raw URL metrics. Merge, do not replace, existing frontend Make targets:

~~~make
backend-test:
	cd backend && go test -race ./...

backend-build:
	cd backend && go build ./cmd/api ./cmd/worker ./cmd/migrate

backend-check: backend-test backend-build
~~~

- [ ] **Step 8: Verify, commit and close the trace**

~~~bash
make backend-check
git diff --check
git add backend Makefile .env.example .gitignore .scratch/poi-backend/issues/01-bootstrap-go-runtime.md .trace/poi-backend/01-bootstrap-go-runtime/task.json
git commit -m "feat(backend): bootstrap Go runtime" \
  -m "Task-ID: poi-backend/01-bootstrap-go-runtime"
~~~

Create `result.json` from actual command results, set the ticket resolved and task closed, validate with `--check-git`, then commit only trace closure files as `chore(trace): close poi-backend/01-bootstrap-go-runtime`.

---

### Task 2: 建立 POI OpenAPI 与双端生成

**Trace:** `poi-backend/02-establish-poi-openapi`

**Files:**

- Create: `contracts/openapi/{common,admin-v1,public-v1}.yaml`
- Create: `contracts/openapi/oapi-codegen-{admin,public}.yaml`
- Create: `backend/tests/contract/openapi_test.go`
- Generate: `backend/gen/adminapi/admin.gen.go`, `backend/gen/publicapi/public.gen.go`
- Create: `packages/api-client/{package.json,orval.config.ts}`
- Create: `packages/api-client/src/{browser-client,server-client,errors,index}.ts`
- Generate: `packages/api-client/src/generated/admin/**`, `packages/api-client/src/generated/public/**`
- Create: `scripts/generate-api.sh`, `scripts/verify-generated.sh`
- Modify: root `package.json`, `pnpm-lock.yaml`, `Makefile`
- Delete: `contracts/openapi/.gitkeep`, `backend/gen/adminapi/.gitkeep`, `backend/gen/publicapi/.gitkeep`, `packages/api-client/src/generated/.gitkeep`, `scripts/.gitkeep` only when replaced by real files

**Interfaces:**

- Consumes: Task 1 Go Module and an already integrated root pnpm/Turbo workspace.
- Produces: generated `adminapi.StrictServerInterface`, `publicapi.StrictServerInterface`, `@travel-china/api-client` fetch functions and `make api-check`.
- Preserves: schemas are owned once in `common.yaml`; generated directories contain no hand-written files.

- [ ] **Step 1: Create and validate the trace contract**

Create `.trace/poi-backend/02-establish-poi-openapi/task.json` from the approved ticket and actual base commit, validate, then claim the ticket exactly as required by tracing workflow.

- [ ] **Step 2: Write the failing contract loader test**

Use `kin-openapi` to load both roots with external refs resolved and validate them. Assert exact six `PoiCategory` values, exact 13 `Locale` values, standard `ErrorResponse` required properties, and no Admin path appears in Public. Later Handlers must add compile-time assertions that they satisfy their generated strict Interfaces:

~~~go
func TestContractsValidate(t *testing.T)
func TestPoiCategoryIsTheFixedSix(t *testing.T)
func TestPublicContractContainsNoAdminPaths(t *testing.T)
~~~

Run `cd backend && go test ./tests/contract`; expected FAIL because contract files do not exist.

- [ ] **Step 3: Define common schemas once**

`common.yaml` defines `RequestId`, `Locale`, `PoiCategory`, `PoiStatus`, `ImportBatchStatus`, `ImportRecordStatus`, `FieldError`, `ErrorResponse`, `CursorPage`, `GeoPoint`, `MoneyCNY`, `PoiTranslation`, `PoiOpeningPeriod`, `PoiMedia`, `PoiSummary`, `PoiDetail` and import summaries. Money crosses HTTP as a decimal string plus fixed `CNY`; timestamps use `date-time`; IDs use UUID format.

The error Interface is exact:

~~~yaml
ErrorResponse:
  type: object
  additionalProperties: false
  required: [requestId, code, messageKey, fieldErrors, retryable]
  properties:
    requestId: { type: string }
    code: { type: string }
    messageKey: { type: string }
    fieldErrors:
      type: array
      items: { $ref: '#/components/schemas/FieldError' }
    retryable: { type: boolean }
    retryAfterSeconds: { type: integer, minimum: 1 }
~~~

- [ ] **Step 4: Define the Admin and Public operations**

Admin operation IDs are stable and unique:

~~~text
listAdminPois, createPoi, getAdminPoi, updatePoi, deletePoi,
replacePoiTranslations, replacePoiMedia, replacePoiFacilities,
listPoiStatusLog, listPoiDictionaries, publishPoi, offlinePoi,
createPoiImport, getPoiImport, listPoiImportRecords, resolvePoiImportRecord
~~~

Public operation IDs are `listPois` and `getPoi`. All mutation requests carry `Idempotency-Key` where creation/action is retryable and `version` where an existing object changes. List operations use `limit` 1–100 and opaque `cursor`. Admin security uses `adminSession`; Public has no security declaration.

- [ ] **Step 5: Configure deterministic Go and TypeScript generation**

Configure oapi-codegen `chi-server + strict-server` output per root. Add kin-openapi request validation middleware and an independent security middleware because generated strict handlers do not perform either automatically. `packages/api-client/orval.config.ts` exports two fetch clients, one from each root, and writes into separate generated directories. Hand-written clients only inject base URL, cookie/request ID/locale and normalize generated errors; they contain no POI business mapping.

Pin tools once:

~~~bash
cd backend
go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
go get github.com/getkin/kin-openapi@latest
cd ..
pnpm --filter @travel-china/api-client add -D --save-exact orval
~~~

If the supported Go toolchain does not support `go get -tool`, pin the generator in `backend/tools.go` inside the same module; do not create a second Go Module.

- [ ] **Step 6: Implement generation and drift scripts**

`scripts/generate-api.sh` runs from repository root, fails on invalid contract input, validates both specs, then invokes Go and Orval generators. `scripts/verify-generated.sh` copies current generated directories to a temporary directory, regenerates, and exits non-zero if `git diff --exit-code` finds changes. It never deletes outside the four exact generated directories. Request validation, strict-handler failures, not-found, method-not-allowed, panic and timeout all call the Task 1 `ErrorWriter` so body, content type, request ID and logging policy stay identical.

- [ ] **Step 7: Verify, commit and close the trace**

~~~bash
./scripts/generate-api.sh
cd backend && go test ./tests/contract
cd .. && ./scripts/verify-generated.sh
pnpm --filter @travel-china/api-client typecheck
git diff --check
git add contracts backend/gen backend/tests/contract backend/go.mod backend/go.sum packages/api-client scripts package.json pnpm-lock.yaml Makefile .scratch/poi-backend/issues/02-establish-poi-openapi.md .trace/poi-backend/02-establish-poi-openapi/task.json
git commit -m "feat(contract): define POI APIs" \
  -m "Task-ID: poi-backend/02-establish-poi-openapi"
~~~

Record actual results in `result.json`, close ticket/task, validate Git provenance and create the separate trace-close commit.

---

### Task 3: 建立 POI 数据库 Schema

**Trace:** `poi-backend/03-create-poi-database-schema`

**Files:**

- Create: `db/migrations/00001_extensions_and_schemas.sql`
- Create: `db/migrations/00002_content_support.sql`
- Create: `db/migrations/00003_poi_write_and_publish.sql`
- Create: `db/migrations/00004_import_audit_and_jobs.sql`
- Create: `db/migrations/00005_poi_dictionary_baseline.sql`
- Create: `db/seeds/dev/00001_shenzhen_and_media.sql`, `db/README.md`
- Create: `backend/sqlc.yaml`
- Create: `backend/tests/integration/{migrations,no_foreign_keys}_test.go`
- Create: `scripts/check-no-foreign-keys.sh`
- Modify: `backend/cmd/migrate/main.go`, `Makefile`
- Delete: `db/migrations/.gitkeep`, `db/seeds/dev/.gitkeep`

**Interfaces:**

- Consumes: Task 1 Testcontainers harness.
- Produces: versioned schemas/tables/indexes, `make db-test`, baseline dictionary codes and sqlc package configuration.
- Preserves: all UUIDs are generated by Go or explicit seed data; no database relation has FK/cascade semantics.

- [ ] **Step 1: Create and validate the trace contract**

Create and validate `.trace/poi-backend/03-create-poi-database-schema/task.json`, then claim the ticket before editing migrations.

- [ ] **Step 2: Write failing migration architecture tests**

`no_foreign_keys_test.go` scans every migration after removing line/block comments and rejects case-insensitive `FOREIGN\s+KEY`, `REFERENCES\s+` or `ON\s+DELETE`. `migrations_test.go` starts PostGIS, runs Goose up, asserts schemas/tables/indexes/checks, runs down to zero only in the disposable container, then runs up again.

Run `cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'`; expected FAIL because migrations do not exist.

- [ ] **Step 3: Add extensions, schemas and minimal support objects**

`00001` enables `postgis` and `pg_trgm` and creates `content`/`platform`. `00002` creates minimal `content.cities` and `platform.media_assets` with stable UUIDs, status/version, WGS84 location where relevant, rights/publication state for media, governance fields and reference indexes. These are support records, not full City/Media CRUD Modules.

- [ ] **Step 4: Add the typed POI write and publish tables**

Create `content.pois`, `poi_translations`, `poi_opening_periods`, `poi_media`, `poi_media_translations`, `poi_facility_links`, `poi_embassies`, `poi_status_log`, `poi_publication_versions`, five dictionary tables and `dictionary_translations`. Shared dictionary translations carry both a checked `dictionary_kind` discriminator and `dictionary_item_id`; an untyped polymorphic ID is not sufficient.

The `pois` invariant surface includes:

~~~sql
poi_category text NOT NULL CHECK (poi_category IN ('attraction','restaurant','museum','shopping','experience','embassy')),
status text NOT NULL CHECK (status IN ('draft','online','offline')),
version bigint NOT NULL CHECK (version > 0),
location geography(Point, 4326),
price_cny numeric(12,2) CHECK (price_cny IS NULL OR price_cny >= 0),
price_range smallint CHECK (price_range IS NULL OR price_range BETWEEN 1 AND 5),
rating numeric(2,1) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
review_count bigint NOT NULL DEFAULT 0 CHECK (review_count >= 0),
current_publication_id uuid,
CHECK (status <> 'online' OR current_publication_id IS NOT NULL)
~~~

Add type-applicability `CHECK` constraints for dictionary/scalar fields, partial unique active indexes, GiST indexes for write location and published location, and B-tree indexes for every `*_id`. Publication rows also copy immutable `city_id`, `poi_category`, `location` and `sort_order` beside JSON snapshot so Public filtering never reads mutable draft fields.

- [ ] **Step 5: Add import, audit, Outbox and Job tables**

Create exactly the four import tables from the approved design. Add `platform.audit_log`, `platform.outbox_events` and `platform.jobs`. Outbox rows have immutable event ID, kind, aggregate identity, JSON payload, occurred/dispatched timestamps and dispatch attempt metadata. Jobs have `kind`, `dedupe_key`, JSON payload, status, attempts/max attempts, `available_at`, lease owner/expiry, last error code and timestamps; `(kind,dedupe_key)` is unique. Import record uniqueness is `(batch_id,row_number)` and only one accepted match per record is enforced by a partial unique index.

- [ ] **Step 6: Seed fixed codes idempotently**

`00005` inserts PRD section 29 type/cuisine/shopping/experience/facility codes using deterministic UUIDs and `ON CONFLICT DO NOTHING`; the six POI main categories remain fixed code/OpenAPI/`CHECK` values rather than editable dictionary rows. Baseline dictionary items remain unavailable for publication until their 13 translations are curated. Dev/test seed adds Shenzhen, one rights-cleared synthetic media asset and fully translated synthetic dictionary fixtures. Production baseline migration never inserts scraped POI data or invented translations.

- [ ] **Step 7: Configure migration and sqlc commands**

Pin sqlc in the existing Go Module using the same tool strategy as oapi-codegen:

~~~bash
cd backend
go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go mod tidy
~~~

If the supported Go toolchain does not support `go get -tool`, pin sqlc in `backend/tools.go`; do not create a second Go Module. `backend/sqlc.yaml` defines separate generated packages for `content`, `platform/outbox` and `platform/jobs`, all using pgx/v5. Add:

~~~make
db-test:
	cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'

check-no-foreign-keys:
	./scripts/check-no-foreign-keys.sh
~~~

The shell scanner and Go test must agree; neither ignores generated or future migration files.

- [ ] **Step 8: Verify, commit and close the trace**

~~~bash
make check-no-foreign-keys db-test
git diff --check
git add db backend/sqlc.yaml backend/cmd/migrate backend/tests/integration scripts/check-no-foreign-keys.sh Makefile .scratch/poi-backend/issues/03-create-poi-database-schema.md .trace/poi-backend/03-create-poi-database-schema/task.json
git commit -m "feat(database): add POI schema" \
  -m "Task-ID: poi-backend/03-create-poi-database-schema"
~~~

Record evidence, close and validate the trace, then make the separate closure commit.

---

### Task 4: 实现 POI 领域与持久化

**Trace:** `poi-backend/04-implement-poi-domain-and-persistence`

**Files:**

- Create: `backend/internal/content/poi/{model,commands,errors,validation,service,store,import_target}.go`
- Create: `backend/internal/content/poi/{validation,service}_test.go`
- Create: `backend/internal/content/queries/{pois,poi_relations,poi_references,poi_audit}.sql`
- Generate: `backend/internal/content/postgres/dbgen/**`
- Create: `backend/internal/content/postgres/{poi_repository,poi_repository_test}.go`
- Create: `backend/internal/platform/audit/writer.go`
- Modify: `backend/sqlc.yaml`, `Makefile`

**Interfaces:**

- Consumes: Task 3 tables and generated sqlc queries.
- Produces: `poi.Service` for Admin/Publication and narrow `poi.ImportTarget` for importing.
- Preserves: domain package does not import pgx/sqlc/OpenAPI; Postgres Adapter does not decide HTTP errors.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate the trace from ticket 04 and claim it before adding domain files.

- [ ] **Step 2: Write the failing domain invariant matrix**

Define value types and command signatures in tests:

~~~go
type Category string
type Status string
type Actor struct {
    ID   uuid.UUID
    Name string
}

type CreateDraft struct {
    CityID        uuid.UUID
    Category      Category
    Location      *GeoPoint
    PriceCNY      *MoneyCNY
    PriceRange    *int16
    SubTypeID     *uuid.UUID
    CuisineID     *uuid.UUID
    ShoppingID    *uuid.UUID
    ExperienceID  *uuid.UUID
    IsHalal       *bool
    IsVegetarian  *bool
    SortOrder     int32
}

func (s *Service) CreateDraft(ctx context.Context, actor Actor, cmd CreateDraft) (POI, error)
func (s *Service) UpdateDraft(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64, cmd UpdateDraft) (POI, error)
func (s *Service) SoftDelete(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64) error
~~~

Table tests cover all six categories, `hotel`/`transport` rejection, category mutation, restaurant-only fields, dictionary kind/status mismatch, embassy rating normalization, coordinate bounds, direct rating/review/cashback writes and version conflicts.

- [ ] **Step 3: Run the unit tests and verify red**

~~~bash
cd backend
go test ./internal/content/poi
~~~

Expected: FAIL because the POI Module does not exist.

- [ ] **Step 4: Implement the deep POI Module Interface**

Expose one `Service`; keep the persistence seam package-private except bootstrap construction. Use typed domain errors with stable codes:

~~~go
type DomainError struct {
    Code   string
    Field  string
    Detail string
}

type Store interface {
    InTx(ctx context.Context, fn func(context.Context, TxStore) error) error
}

type TxStore interface {
    LockCity(ctx context.Context, id uuid.UUID) (ReferenceState, error)
    LockDictionary(ctx context.Context, kind DictionaryKind, id uuid.UUID) (DictionaryRef, error)
    CreatePOI(ctx context.Context, poi POI) error
    UpdatePOI(ctx context.Context, poi POI, expectedVersion int64) (bool, error)
    AppendStatusLog(ctx context.Context, entry StatusLog) error
    AppendAudit(ctx context.Context, entry AuditEntry) error
    EnqueueOutbox(ctx context.Context, event OutboxEvent) error
}
~~~

`Service` owns validation, transaction boundaries and audit/outbox requirements. Callers cannot obtain `TxStore` or bypass validation.

- [ ] **Step 5: Write failing Repository integration tests**

On migrated Testcontainers data, prove create/read/update/soft-delete, translation replacement, media/facility replacement, status log append-only behavior and reference locking. A concurrency test starts relation creation and city/dictionary/media soft deletion in separate transactions and proves one wins without producing a new orphan.

- [ ] **Step 6: Add sqlc queries and Postgres Adapter**

Queries explicitly lock target rows with `FOR SHARE` before relation writes; soft deletion uses `UPDATE`, never database cascade. Updates use `WHERE id=$1 AND version=$2 AND deleted_at IS NULL` and increment version. Replace-to-many operations validate all references first, then delete/insert only the owned relation rows within the same transaction.

Run `go tool sqlc generate`, then implement `poi_repository.go` as the only Adapter importing `dbgen`. Do not edit generated Go. `MoneyCNY` stores integer fen in the domain and converts explicitly to/from PostgreSQL `numeric(12,2)` at the Adapter.

- [ ] **Step 7: Define the importing seam**

Expose only the capability importing needs:

~~~go
type ImportTarget interface {
    FindCandidates(ctx context.Context, query CandidateQuery) ([]CandidateSummary, error)
    CreateDraftFromImport(ctx context.Context, actor Actor, cmd ImportDraft) (POI, error)
    CurrentComparableFields(ctx context.Context, id uuid.UUID) (ComparableFields, error)
}
~~~

`ImportDraft` contains only fields allowed from reviewed evidence. It has no method for writing published snapshots or overwriting existing POIs.

- [ ] **Step 8: Verify, commit and close the trace**

~~~bash
cd backend
go tool sqlc generate
go test -race ./internal/content/poi ./internal/content/postgres
go test ./tests/integration
cd ..
git diff --check
git add backend/internal/content backend/internal/platform/audit backend/sqlc.yaml Makefile .scratch/poi-backend/issues/04-implement-poi-domain-and-persistence.md .trace/poi-backend/04-implement-poi-domain-and-persistence/task.json
git commit -m "feat(content): implement POI write model" \
  -m "Task-ID: poi-backend/04-implement-poi-domain-and-persistence"
~~~

Generate and validate completion evidence, close the ticket/task and commit the trace closure separately.

---

### Task 5: 开放 Admin POI HTTP Interface

**Trace:** `poi-backend/05-expose-admin-poi-http`

**Files:**

- Create: `backend/internal/transport/http/adminapi/{handler,mapper,errors,auth}.go`
- Create: `backend/internal/transport/http/adminapi/{handler,errors}_test.go`
- Create: `backend/internal/transport/http/adminapi/integration_test.go`
- Modify: `backend/internal/bootstrap/api.go`

**Interfaces:**

- Consumes: generated `adminapi.StrictServerInterface` and Task 4 `poi.Service`.
- Produces: mounted `/api/admin/v1` Handler and `AdminAuthorizer` seam.
- Preserves: production bootstrap rejects Admin requests until identity Module supplies a real Adapter.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate the ticket 05 trace and claim it.

- [ ] **Step 2: Write failing Handler and error-mapping tests**

Use only generated request/response types. Inject a fake POI application Interface and assert mapping for success, malformed UUID, validation error 422, missing object 404, category locked 409, version conflict 409 and unexpected error 500. Every error includes the response `X-Request-ID` value.

Define authorization without transport leakage:

~~~go
type AdminAction string
type AdminAuthorizer interface {
    Authorize(ctx context.Context, action AdminAction) (poi.Actor, error)
}
~~~

Tests prove deny-by-default and explicit fake authorization.

- [ ] **Step 3: Run tests and verify red**

~~~bash
cd backend
go test ./internal/transport/http/adminapi
~~~

Expected: FAIL because the Adapter is absent.

- [ ] **Step 4: Implement DTO mapping and stable errors**

`mapper.go` converts generated nullable values into domain pointers/value types and back. `errors.go` is a total mapping over documented domain codes; unknown errors log the internal chain and return `INTERNAL_ERROR` without SQL or stack text. Do not duplicate `PoiCategory`, `PoiStatus`, locale or error DTOs.

- [ ] **Step 5: Implement the generated strict Interface**

`Handler` implements list/create/get/update/delete, translation/media/facility replacement, dictionary listing and status-log listing. It delegates exactly once to the POI Module, supplies actor/request ID/idempotency/version and returns generated response variants. Keep parsing and pagination in Transport; keep reference and category rules in POI.

- [ ] **Step 6: Add HTTP integration tests and bootstrap mounting**

Mount the generated strict handler under `/api/admin/v1` with an explicitly injected allowing authorizer in tests. Run against migrated Postgres and cover create → update → get/list → replace relations → status log → soft delete. Production `BuildAPI` injects `DenyAllAdminAuthorizer` and logs a startup warning that identity integration is pending; it never reads an `X-Admin-ID` shortcut.

- [ ] **Step 7: Verify, commit and close the trace**

~~~bash
cd backend
go test -race ./internal/transport/http/adminapi
go test ./tests/integration
cd ..
git diff --check
git add backend/internal/transport/http/adminapi backend/internal/bootstrap/api.go .scratch/poi-backend/issues/05-expose-admin-poi-http.md .trace/poi-backend/05-expose-admin-poi-http/task.json
git commit -m "feat(api): expose admin POI operations" \
  -m "Task-ID: poi-backend/05-expose-admin-poi-http"
~~~

Create `result.json`, validate `--check-git`, resolve ticket and close trace in a separate commit.

---

### Task 6: 实现发布与 Public POI 读取

**Trace:** `poi-backend/06-publish-and-read-pois`

**Files:**

- Create: `backend/internal/content/poi/{publication,publication_test,snapshot}.go`
- Create: `backend/internal/content/queries/{poi_publication,poi_public_read}.sql`
- Regenerate: `backend/internal/content/postgres/dbgen/**`
- Modify: `backend/internal/content/postgres/poi_repository.go`
- Create: `backend/internal/transport/http/publicapi/{handler,mapper,errors}.go`
- Create: `backend/internal/transport/http/publicapi/{handler,integration}_test.go`
- Modify: `backend/internal/transport/http/adminapi/handler.go`, `backend/internal/bootstrap/api.go`

**Interfaces:**

- Consumes: Task 4 POI aggregate/Store and Task 2 generated Admin/Public Interfaces.
- Produces: `poi.Publish`, `poi.Offline`, immutable `SnapshotV1`, Public list/detail.
- Preserves: public responses derive only from the row pointed to by `current_publication_id`, never mutable translations or relations.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate the ticket 06 trace, then claim it.

- [ ] **Step 2: Write failing publication policy tests**

Define the complete policy as data, not scattered conditionals:

~~~go
var RequiredLocales = [...]Locale{
    "en", "zh", "zh-TW", "ja", "ko", "vi", "th", "ms", "fr", "it", "id", "ru", "pt",
}

type PublishCommand struct {
    POIID           uuid.UUID
    ExpectedVersion int64
    IdempotencyKey  string
}

func (s *Service) Publish(ctx context.Context, actor Actor, cmd PublishCommand) (Publication, error)
func (s *Service) Offline(ctx context.Context, actor Actor, id uuid.UUID, expectedVersion int64, key string) error
~~~

Tests require valid city/type references, WGS84 location, one rights-cleared public media, all 13 `name`/`description`/`address`/`seo_title`/`seo_description` fields, primary media alt text in 13 locales, type-specific dictionary validity, experience address/location and embassy extension with one valid contact. Missing requirements return all field errors in stable order.

- [ ] **Step 3: Verify publication tests fail**

~~~bash
cd backend
go test ./internal/content/poi -run 'TestPublish|TestOffline|TestSnapshot'
~~~

Expected: FAIL because publication behavior is absent.

- [ ] **Step 4: Implement immutable snapshot creation and transaction**

`SnapshotV1` is a strongly typed Go struct marshalled once to JSON with `schemaVersion=1`, all locales, media, facilities, hours and only the active category fields. Within one transaction: lock POI → load/validate all references → check idempotency/version → allocate next publication number → insert typed projection + JSON snapshot → update status/pointer/version → append status log/audit/outbox. Never update an existing publication row.

- [ ] **Step 5: Write failing public-read isolation tests**

Publish a complete POI, mutate its working name/location/media without republishing, and prove Public detail/list still returns the old snapshot. Then republish and prove the new version appears atomically. Offline and soft delete must disappear immediately; old snapshot rows remain queryable only through internal Repository tests.

- [ ] **Step 6: Implement Public queries and Handler**

Queries start from active `content.pois.current_publication_id` and join one immutable publication row. Filters use the publication row's copied `city_id`, `poi_category`, `location` and `sort_order`; cursor ordering is `(sort_order,id)`. The Handler selects requested locale from the snapshot, records an observable English fallback only for corrupt historical data, returns `objectKind=poi`, and never returns draft/import/audit fields.

- [ ] **Step 7: Mount publish/offline and Public Routers**

Complete Admin `publishPoi`/`offlinePoi` generated methods and mount Public generated strict Router under `/api/v1`. Public Router is unauthenticated but keeps request ID/recover/log/timeout middleware.

- [ ] **Step 8: Verify, commit and close the trace**

~~~bash
cd backend
go tool sqlc generate
go test -race ./internal/content/poi ./internal/content/postgres ./internal/transport/http/adminapi ./internal/transport/http/publicapi
cd ..
./scripts/verify-generated.sh
git diff --check
git add backend/internal/content backend/internal/transport/http backend/internal/bootstrap/api.go .scratch/poi-backend/issues/06-publish-and-read-pois.md .trace/poi-backend/06-publish-and-read-pois/task.json
git commit -m "feat(content): publish and read POIs" \
  -m "Task-ID: poi-backend/06-publish-and-read-pois"
~~~

Record actual acceptance evidence and close the trace with its separate commit.

---

### Task 7: 解析和规范化 POI 采集工作簿

**Trace:** `poi-backend/07-parse-poi-import-workbook`

**Files:**

- Create: `backend/internal/content/importing/{model,errors,archive,parser,normalizer,opening_hours}.go`
- Create: `backend/internal/content/importing/{archive,parser,normalizer,opening_hours}_test.go`
- Create: `backend/tests/fixtures/poi_workbook.go`
- Create: `scripts/verify-poi-sample.sh`
- Modify: `backend/go.mod`, `backend/go.sum`, `Makefile`

**Interfaces:**

- Consumes: an `io.ReaderAt`/size and explicit parser version/timezone.
- Produces: deterministic `ParsedWorkbook` with raw evidence, normalized candidate values and stable quality codes.
- Preserves: Parser has no database/object-storage dependency and never creates a POI identity.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate the ticket 07 trace and claim it.

- [ ] **Step 2: Build a privacy-safe failing workbook fixture**

`backend/tests/fixtures/poi_workbook.go` builds an in-memory `.xlsx` with the exact V1 sheets/headers, 14 synthetic restaurant rows and 229 synthetic comment references. It reproduces 11 `最近浏览` suffixes, 14 coordinate/media placeholders, one `000000007610` phone and nine cross-midnight schedules without copying real names, usernames or comment bodies.

Define Parser Interface:

~~~go
type ParserOptions struct {
    SchemaVersion    string
    Timezone         *time.Location
    MaxFileBytes     int64
    MaxRows          int
    MaxUnzippedBytes int64
}

type WorkbookParser interface {
    Parse(ctx context.Context, r io.ReaderAt, size int64, opts ParserOptions) (ParsedWorkbook, error)
}
~~~

- [ ] **Step 3: Write the failing parser and normalizer tests**

Assert exact counts and quality codes from AC-PB-007. Add cases for missing sheet/header, unknown schema version, corrupt ZIP, oversized entry/row count, invalid date/time/price/phone and an address with only a building name. Run `cd backend && go test ./internal/content/importing ./tests/fixtures`; expected FAIL.

- [ ] **Step 4: Pin Excelize and implement archive safety**

~~~bash
cd backend
go get github.com/xuri/excelize/v2@latest
go mod tidy
~~~

Before Excelize opens content, inspect ZIP central-directory entry count, individual uncompressed size and total uncompressed size. Reject external links/macros and unexpected sheets for V1. Never log cell content on validation failure.

- [ ] **Step 5: Implement versioned parsing and pure normalization**

Normalize NFKC, whitespace/punctuation and the reviewed `最近浏览` suffix while retaining raw values and normalizer version. Convert `UI加密/未提供` to candidate `nil`, never `0,0` or empty URL. Parse `¥N/人` as decimal CNY, batch-local timestamps to UTC, phone into normalized candidate plus quality code, and each weekday schedule into ordered periods with `ClosesNextDay`.

Map the sample scope only to:

~~~go
ProposedPoiCategory        = "restaurant"
ProposedExploreCategory    = "food"
ProposedExploreSubcategory = "seafood"
~~~

External rating/rank/comments remain raw evidence and cannot appear in canonical draft fields.

- [ ] **Step 6: Add private-sample opt-in verification**

`scripts/verify-poi-sample.sh` runs the private-file test only when `POI_IMPORT_SAMPLE_PATH` is set, checks the file exists, then asserts the previously observed counts/anomalies without printing raw rows. If the variable is absent, it prints a skip reason and exits 0; normal CI still runs the privacy-safe fixture.

- [ ] **Step 7: Verify, commit and close the trace**

~~~bash
cd backend
go test -race ./internal/content/importing ./tests/fixtures
cd ..
POI_IMPORT_SAMPLE_PATH=/Users/zhengwei/Downloads/深圳市_美食_海鲜河鲜_采集结果.xlsx ./scripts/verify-poi-sample.sh
git diff --check
git add backend/internal/content/importing backend/tests/fixtures backend/go.mod backend/go.sum scripts/verify-poi-sample.sh Makefile .scratch/poi-backend/issues/07-parse-poi-import-workbook.md .trace/poi-backend/07-parse-poi-import-workbook/task.json
git commit -m "feat(content): parse POI import workbooks" \
  -m "Task-ID: poi-backend/07-parse-poi-import-workbook"
~~~

Do not stage the private `.xlsx`. Record only redacted counts in trace evidence, then close and validate the trace.

---

### Task 8: 实现采集复核与应用

**Trace:** `poi-backend/08-review-and-apply-poi-imports`

**Files:**

- Create: `backend/internal/content/importing/{service,store,matching,resolution}.go`
- Create: `backend/internal/content/importing/{service,matching,resolution}_test.go`
- Create: `backend/internal/content/queries/{poi_imports,poi_import_matches,poi_import_changes}.sql`
- Regenerate: `backend/internal/content/postgres/dbgen/**`
- Create: `backend/internal/content/postgres/{import_repository,import_repository_test}.go`
- Create: `backend/internal/adapters/objectstore/{store,s3}.go`
- Create: `backend/internal/adapters/objectstore/{store,s3}_test.go`
- Modify: `backend/internal/transport/http/adminapi/{handler,mapper,errors}.go`
- Create: `backend/internal/transport/http/adminapi/import_integration_test.go`
- Modify: `backend/internal/bootstrap/app.go`, `backend/go.mod`, `backend/go.sum`

**Interfaces:**

- Consumes: Task 7 Parser and Task 4 `poi.ImportTarget`.
- Produces: `importing.Service`, import Admin operations, persistent batch/review decisions and S3-compatible private storage Adapter.
- Preserves: importing Store owns only import tables; POI mutations cross `poi.ImportTarget`.

- [ ] **Step 1: Create and validate the trace contract**

Create/validate ticket 08 trace and claim it.

- [ ] **Step 2: Write failing batch/idempotency/state-machine tests**

Define the Module Interface:

~~~go
type Service struct {
    store       Store
    objects     ObjectStore
    parser      WorkbookParser
    poi         poi.ImportTarget
    idGenerator IDGenerator
    clock       Clock
}

func (s *Service) CreateBatch(ctx context.Context, actor poi.Actor, cmd CreateBatch) (Batch, error)
func (s *Service) GetBatch(ctx context.Context, id uuid.UUID) (Batch, error)
func (s *Service) ListRecords(ctx context.Context, query RecordQuery) (RecordPage, error)
func (s *Service) ResolveRecord(ctx context.Context, actor poi.Actor, cmd ResolveRecord) (Record, error)
~~~

Tests cover duplicate SHA/parser idempotency, explicit replay, legal batch/record transitions, one final decision, version conflict, retry after failure and no raw value leakage in errors.

- [ ] **Step 3: Write failing matching and application tests**

Use exact scenarios: city+name+phone/address unique produces a high-confidence candidate; name-only still requires human confirmation; same name with multiple POIs produces ordered candidates; fuzzy name never auto-links; create-draft calls `ImportTarget` once; link-existing creates field changes only; ignore writes audit but no POI call.

- [ ] **Step 4: Implement private object storage and upload flow**

Define:

~~~go
type ObjectStore interface {
    PutPrivate(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
    OpenPrivate(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
}
~~~

Use a deterministic `poi-imports/sha256/<digest>.xlsx` key. Stream to a bounded temporary file while hashing, validate before upload, then upsert the batch and append a `poi_import.process.requested` Outbox event in one DB transaction. A DB failure may leave a deterministic unreferenced object, which a later cleanup can safely remove. Pin AWS SDK for Go v2's `config` and `service/s3` modules:

~~~bash
cd backend
go get github.com/aws/aws-sdk-go-v2/config@latest
go get github.com/aws/aws-sdk-go-v2/service/s3@latest
go mod tidy
~~~

Configure an explicit S3-compatible endpoint and path-style access for MinIO, and keep credentials out of logs. Tests use a small in-memory Adapter, not network.

- [ ] **Step 5: Implement Store, candidates and field changes**

Add sqlc queries for batch/record insert, state/version compare-and-set, candidate replacement per rule version, one accepted candidate, pending field-change uniqueness and per-record apply transaction. Candidate reasons are controlled codes such as `NAME_EXACT`, `PHONE_EXACT`, `ADDRESS_EXACT`, `COORDINATE_NEAR`; score is explanatory order, never an identity fact.

- [ ] **Step 6: Implement resolution through the POI seam**

For `create_draft`, re-read and lock the record, ensure resolved version, map only reviewed canonical candidates and call `CreateDraftFromImport`. For `link_existing`, fetch current comparable fields and insert suggestions; never call `UpdateDraft`. Store linked POI ID, actor, timestamp, status log/audit and idempotency result atomically.

- [ ] **Step 7: Complete generated Admin import operations**

Implement multipart upload, batch status, cursor record list and resolve endpoints through generated types. Apply upload size/content-type checks before reading the whole body. Map stable import errors from the design, including duplicate, unresolved and version conflict.

- [ ] **Step 8: Verify, commit and close the trace**

~~~bash
cd backend
go tool sqlc generate
go test -race ./internal/content/importing ./internal/content/postgres ./internal/adapters/objectstore ./internal/transport/http/adminapi
cd ..
./scripts/verify-generated.sh
git diff --check
git add backend/internal/content backend/internal/adapters/objectstore backend/internal/transport/http/adminapi backend/internal/bootstrap backend/go.mod backend/go.sum .scratch/poi-backend/issues/08-review-and-apply-poi-imports.md .trace/poi-backend/08-review-and-apply-poi-imports/task.json
git commit -m "feat(content): review and apply POI imports" \
  -m "Task-ID: poi-backend/08-review-and-apply-poi-imports"
~~~

Record actual DB/object/idempotency evidence, close the ticket/task, validate provenance and commit trace closure separately.

---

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
