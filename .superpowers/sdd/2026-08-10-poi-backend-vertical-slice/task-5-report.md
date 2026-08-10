# Task 5 report — 开放 Admin POI HTTP Interface

## Outcome

Task 5 已实现并完成第一轮独立复审修复，等待复审确认。生成的 Admin strict interface 真实委托 POI Service，开放草稿创建、读取、更新、软删除、翻译/媒体/设施替换、筛选分页、五类字典和状态日志读取；生产装配继续使用默认拒绝 authorizer，不存在 `X-Admin-ID` 等 header 后门。

实现范围为 `dac812ba584811a8e8dda6bad205b9aa79d7a975..cbdc2aefb8508b40980acebb1aed1729b388e093`，其中六个提交均带 `Task-ID: poi-backend/05-expose-admin-poi-http`。

## Delivered behavior

- Transport 只实现 generated strict server interface 并只使用生成的请求/响应 DTO；发布、下线和导入操作明确返回 `ErrNotImplemented`，不伪装成已实现业务错误。
- 创建/完整聚合更新保留 phone omitted/null/value 三态、六类 category details、营业日期、媒体 locale 文本和确定性关系顺序；软删除记录不会再被草稿详情读取。
- OpenAPI 将分类相关文案统一放入 `PoiTranslation`，公开 `sortOrder`，把 CNY 精度限制为 PostgreSQL `numeric(12,2)`，并声明列表畸形游标的 400；Go/TypeScript 生成物完全由契约再生成。
- 列表在一个只读 `REPEATABLE READ` 快照中读取页 ID 与完整聚合，POI、字典、状态日志分别使用 `(sort_order,id)`、`(kind,id)`、`(occurred_at,id)` 类型化 keyset；全零 UUID、负排序值和零时间游标均返回 400。
- Admin detail/list/search/dictionary/status 五类成功读取都会在 service/store seam 追加 actor、request ID、可信 IP、对象和安全过滤快照；审计写失败采用 fail-closed，状态日志读取关联目标 POI ID。
- 生产只把 Admin handler 分发到 `/api/admin/v1/*` 且保留完整契约路径；启动读取生成包内嵌、自包含的 Admin OpenAPI，不依赖当前工作目录或仓库 YAML。
- 领域错误只映射已知稳定错误码；未知普通错误和未知领域码由注入的结构化 reporter 记录 request ID/operation 后清洗为 500。OpenAPI 内外通用错误码统一为大写。
- `Idempotency-Key` 已通过强类型 context seam 传播到六个草稿 mutation。此任务不实现持久化 replay/deduplication，也不宣称重复请求已幂等；发布和导入的事务性幂等仍由后续纵向切片负责。
- kin-openapi v0.146.0 的 `RejectWhenRequestBodyNotSpecified` 会错误拒绝已声明 request body；Router 使用 route-aware 前置检查，允许声明的 POST body和零长 GET，同时拒绝定长、未知长度及 chunked 的 bodyless request body。

## TDD and regression evidence

新增 RED/GREEN 覆盖了 localized 字段错误归属、缺失 `sortOrder`、Money 精度漂移、缺失列表 400、非自包含生成 spec、负金额丢符号、category discriminator 不一致、类型化游标、全零 keyset、负排序游标、读取审计缺失、chunked body 绕过、启动依赖 CWD、未知领域码误映射及结构化错误日志。所有回归均先观察失败，再以最小运行时代码修复。

migrated PostgreSQL strict HTTP 集成验证了创建、phone 更新与清除、翻译/媒体/设施替换、详情、`sort_order` 列表、过滤搜索、五类字典、同时间戳状态日志翻页、五类读取审计、409/404/422/400、软删除和清洗后的 500。

## Verification

Colima/Testcontainers socket 仅作为命令环境提供，未写入仓库配置。以下门禁均 exit 0：

- `cd backend && go test ./...`：PASS；PostgreSQL repository `135.323s`、Admin HTTP `25.576s`、generated contract `5.538s`、migration integration `41.111s`。
- `make backend-check`：PASS；包含 sqlc compile、`go test -race ./...`（PostgreSQL repository `134.907s`、Admin HTTP `24.320s`、generated contract `5.266s`、integration `41.647s`）以及 API/Worker/Migrate 构建。
- `TestAdminHTTPVerticalSlice`：PASS，`14.716s`，覆盖五类真实读取审计。
- bundled Node PATH 下 `make api-check`：PASS，重新生成无漂移；`@travel-china/api-client` typecheck/test 同时通过。
- `make sqlc-compile`、`make sqlc-generate`、`make check-no-foreign-keys` 和 `git diff --check`：PASS；7 个 migration 无外键/cascade，生成目录无漂移。

## Review handoff

Ticket 保持 `claimed`，trace 为 `implemented`，最终复审步骤保持 `in-progress`。第一轮要求的 route scope、embedded spec、契约漂移、discriminator、localized 字段、类型化游标、字典/POI排序、Money、chunked body、错误 reporter、读取审计均已修复。列表仍逐个加载完整聚合，存在可接受的次要 N+1 性能优化空间，但当前 correctness、快照一致性和页序均有测试保护；可在独立性能切片中批量化。复审通过后由控制器关闭 ticket/trace。
