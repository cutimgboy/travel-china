# Task 5 report — 开放 Admin POI HTTP Interface

## Outcome

Task 5 已实现并完成第三轮独立复审修复，等待复审确认。生成的 Admin strict interface 真实委托 POI Service，开放草稿创建、读取、更新、软删除、翻译/媒体/设施替换、筛选分页、五类字典和状态日志读取；生产装配继续使用默认拒绝 authorizer，不存在 `X-Admin-ID` 等 header 后门。

实现范围为 `dac812ba584811a8e8dda6bad205b9aa79d7a975..a5a0f00613db60767830aff48c1dd050714c1409`，其中十个提交均带 `Task-ID: poi-backend/05-expose-admin-poi-http`。

## Delivered behavior

- Transport 只实现 generated strict server interface 并只使用生成的请求/响应 DTO；发布、下线和导入操作明确返回 `ErrNotImplemented`，不伪装成已实现业务错误。
- 创建/完整聚合更新保留 phone omitted/null/value 三态、六类 category details、营业日期、媒体 locale 文本和确定性关系顺序；软删除记录不会再被草稿详情读取。
- OpenAPI 将分类相关文案统一放入 `PoiTranslation`，公开非负 `sortOrder`，把 CNY 精度限制为 PostgreSQL `numeric(12,2)`，声明三个列表畸形游标的 400，并为全部 16 个 Admin operation 声明共享 `ApiError` 500；Go/TypeScript 生成物完全由契约再生成。
- attraction 翻译只接受并返回 `bestTimeToVisit`/`tips`，museum 只接受并返回 `freePolicy`/`collectionHighlights`，其余四类不接受这四个字段；create/update/replace 使用同一领域规则。历史跨类别或未知翻译由领域-owned 投影从响应与 mutation draft 排除，成功的普通更新或关系替换会清理持久化脏值，并在 audit before/after 中明确显示清理。
- 列表在一个只读 `REPEATABLE READ` 快照中读取页 ID 与完整聚合，POI、字典、状态日志分别使用 `(sort_order,id)`、`(kind,id)`、`(occurred_at,id)` 类型化 keyset；全零 UUID、负排序值和零时间游标均返回 400。
- `sort_order >= 0` 同时由领域 create/update、游标编码和 `00008` 数据库 CHECK 保护；升级遇到历史负值会以清晰错误停止并保持原值不变，由人工决定修复后重试，down 只移除约束。
- Admin detail/list/search/dictionary/status 五类成功读取都会在 service/store seam 追加 actor、request ID、可信 IP、对象和安全过滤快照；审计写失败采用 fail-closed，状态日志读取关联目标 POI ID。
- 生产只把 Admin handler 分发到 `/api/admin/v1/*` 且保留完整契约路径；生成 Chi Router 使用独立 `RouteContext`，operation middleware 在进入 strict handler 前把 exact route 写入并发安全的 telemetry writer，外层 wildcard 不会覆盖，超时后的后台 handler 也不能迟写或把 504 的 access log/metric 降级为 `unmatched`；启动读取生成包内嵌、自包含的 Admin OpenAPI，不依赖当前工作目录或仓库 YAML。
- 领域错误只映射已知稳定错误码；未知普通错误和未知领域码由注入的结构化 reporter 记录 request ID/operation 后清洗为 500。OpenAPI 内外通用错误码统一为大写。
- `Idempotency-Key` 已通过强类型 context seam 传播到六个草稿 mutation。此任务不实现持久化 replay/deduplication，也不宣称重复请求已幂等；发布和导入的事务性幂等仍由后续纵向切片负责。
- kin-openapi v0.146.0 的 `RejectWhenRequestBodyNotSpecified` 会错误拒绝已声明 request body；Router 使用 route-aware 前置检查，允许声明的 POST body和零长 GET，同时拒绝定长、未知长度及 chunked 的 bodyless request body。

## TDD and regression evidence

第三轮先在真实 PostGIS 中给 attraction 注入历史 `free_policy`，观察普通 sort update 返回 422，再以领域 `ApplicableTranslations`/`MutationDraft` 投影让普通更新和 facilities replacement 成功清理；响应和 DB 不再含脏字段，audit before 保留、after 移除。完整 generated Admin + `newBusinessRouter` + `middleware.Chain` + ManualReader + 阻塞 strict handler 的超时回归先观察 504 日志 route=`unmatched`，再验证 504 的 exact access log/metric，并等待后台 goroutine 退出；该用例及正常 reporter/log/metric 用例均在 `-race` 下通过。前两轮回归继续保留，所有运行时代码修复均先观察对应失败。

migrated PostgreSQL strict HTTP 集成额外验证历史跨类别翻译不会阻塞普通字段更新或设施关系替换，并在成功 mutation 中被清理；既有非零 `sortOrder`、类型专属文案、phone 三态、媒体/设施替换、三个坏游标、五类读取审计、软删除和清洗后的 500 覆盖继续通过。迁移集成仍验证历史负排序使 `00008` 失败、值保持不变、人工清理后升级成功、CHECK 生效及 down/up 可逆。

## Verification

Colima/Testcontainers socket 仅作为命令环境提供，未写入仓库配置。以下门禁均 exit 0：

- 任务声明的 focused commands：Admin HTTP `13.142s`；bootstrap `0.640s` + Admin HTTP `13.353s`；race Admin HTTP `14.137s`；migration integration `24.399s`，全部 PASS。
- `make backend-check`：PASS；包含 sqlc compile、`go test -race ./...`（PostgreSQL repository `123.632s`、bootstrap `2.448s`、Admin HTTP `24.750s`、middleware `3.960s`、OpenAPI router `5.815s`、integration `38.345s`）以及 API/Worker/Migrate 构建。
- 完整 timeout route 的 focused `go test -race ./internal/bootstrap`：PASS，`2.804s`；历史脏翻译 `TestAdminHTTPVerticalSlice`：PASS，`12.900s`。
- bundled Node PATH 下 `make api-check`：PASS，重新生成无漂移；`@travel-china/api-client` typecheck/test 同时通过。
- `make sqlc-compile`、`make sqlc-generate`、`make check-no-foreign-keys`、`go vet` 和 `git diff --check`：PASS；8 个 migration 无外键/cascade，生成目录无漂移。

## Review handoff

Ticket 保持 `claimed`，trace 为 `implemented`，最终复审步骤保持 `in-progress`。第三轮要求的历史脏翻译 mutation 兼容/清理和 timeout exact-route 并发安全均已修复；前两轮修复继续通过全量 race 门禁。列表仍逐个加载完整聚合，存在可接受的次要 N+1 性能优化空间，但当前 correctness、快照一致性和页序均有测试保护；可在独立性能切片中批量化。复审通过后由控制器关闭 ticket/trace。
