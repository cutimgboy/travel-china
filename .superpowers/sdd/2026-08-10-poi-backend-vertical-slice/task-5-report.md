# Task 5 report — 开放 Admin POI HTTP Interface

## Outcome

Task 5 已实现并等待独立复审。生成的 Admin strict interface 现在真实委托 POI Service，开放草稿创建、读取、更新、软删除、翻译/媒体/设施替换、筛选分页、五类字典和状态日志读取；生产装配继续使用默认拒绝 authorizer，不存在 `X-Admin-ID` 等 header 后门。

实现提交范围为 `9dab8fbf87b8ae437ee88074a71e62931d44d381`、`9d33bd58a7628ecf0fb84d1739525d664d7a2f3b`、`6dd58f97b441b44acdb3166e5d7bb534dac01b95` 和 `d5324d3811c13080e9a14992f16491d81d6074b4`，均带 `Task-ID: poi-backend/05-expose-admin-poi-http`。

## Delivered behavior

- Transport 只实现 generated strict server interface 并只使用生成的请求/响应 DTO；发布、下线和导入操作明确返回 `ErrNotImplemented`，不伪装成已实现业务错误。
- 创建/完整聚合更新保留 phone omitted/null/value 三态、六类 category details、营业日期、媒体 locale 文本和确定性关系顺序；软删除记录不会再被草稿详情读取。
- 列表在一个只读 `REPEATABLE READ` 快照中读取页 ID 与完整聚合，支持 city/category/status 过滤；状态日志使用 `(occurred_at,id)` 双键降序游标，字典读取覆盖五类字典。
- 领域错误稳定映射到生成的 400/401/404/409/422 响应；未知错误由 strict error handler 统一清洗为 500，错误 body 的 `requestId` 与 `X-Request-ID` 一致。
- `Idempotency-Key` 已通过强类型 context seam 传播到六个草稿 mutation。此任务不实现持久化 replay/deduplication，也不宣称重复请求已幂等；发布和导入的事务性幂等仍由后续纵向切片负责。
- kin-openapi v0.146.0 的 `RejectWhenRequestBodyNotSpecified` 会错误拒绝已声明 request body；Router 改用 route-aware 前置检查，既允许声明的 POST body，也继续拒绝 bodyless operation 的非空 body。

## TDD and regression evidence

RED/GREEN 覆盖了生产默认拒绝边界、声明 body 被错误拒绝、空日期 typed nil、category detail 丢失、关系顺序不确定、软删除后仍可读取、未知错误泄漏、status-log 404、幂等 header 未传播，以及 `-0.50 CNY` 被误解析为正 50 分。所有回归均先观察失败，再以最小运行时代码修复。

migrated PostgreSQL strict HTTP 集成验证了创建、phone 更新与清除、翻译/媒体/设施替换、详情、筛选/游标列表、五类字典、同时间戳状态日志翻页、request ID/可信客户端 IP 审计、409/404/422/400、软删除和清洗后的 500。

## Verification

Colima/Testcontainers socket 仅作为命令环境提供，未写入仓库配置。以下门禁均 exit 0：

- `cd backend && go test ./internal/transport/http/adminapi`：PASS，`15.847s`。
- `cd backend && go test ./internal/bootstrap ./internal/transport/http/adminapi`：PASS，`3.794s` / `16.402s`。
- `cd backend && go test -race ./internal/transport/http/adminapi`：PASS；最终全后端 race gate 中该包 `22.198s`。
- `cd backend && go test ./tests/integration`：PASS，`25.240s`。
- `make backend-check`：PASS；包含 sqlc compile、`go test -race ./...`（PostgreSQL repository `122.691s`、Admin HTTP `22.198s`、integration `36.416s`）以及 API/Worker/Migrate 构建。
- bundled Node PATH 下 `make api-generate` 与 `make api-check`：PASS，重复生成无漂移。
- `make check-no-foreign-keys`：PASS，7 个 migration 无外键/cascade 语法。
- `make sqlc-generate`、`git diff --check`：PASS，生成目录无未提交漂移。

第一次 `backend-check` 因执行器参数没有把 Colima 环境传给子 shell，所有 Testcontainers 测试一致报告 `rootless Docker not found`。以命令级 `DOCKER_HOST` 和 socket override 原样重跑后门禁通过；这是执行环境误配，不是代码断言失败。

## Review handoff

Ticket 保持 `claimed`，trace 为 `implemented`，最终复审步骤保持 `in-progress`。独立 reviewer 应重点确认 generated-only transport 边界、生产 deny 装配、完整聚合 merge、游标稳定性和错误清洗，然后由控制器关闭 ticket/trace。
