# 修复 Go bootstrap 生命周期与路由边界

Status: resolved

Type: bugfix

Blocked by: 01-bootstrap-go-runtime

## 目标

修复 Task 1 review 发现的 API listener 失败清理、API/Worker shutdown timeout、内部 Router problem JSON 与 Chi 路由模式 telemetry 问题。

## 范围

- API listener 出错或 context 取消时关闭两个 HTTP server 和 pgxpool，并使用配置的 shutdown timeout。
- Worker context 取消时使用配置的 shutdown timeout。
- 内部 Router 采用统一 NotFound/MethodNotAllowed error writer。
- access log 与 metric 使用 Chi 已匹配的 route pattern。

不改变 POI、OpenAPI、数据库 schema 或闭合的 Task 1 trace 历史。

## 验收

- API listener 失败的回归测试证明另一个 listener 与 pool 都被清理。
- API 和 Worker 的关闭使用 Config.ShutdownTimeout。
- 内部 Router 的 404/405 返回 application/problem+json。
- Chi handler 的 access log 和 metric 使用匹配 route pattern，不是 unmatched 或原始 URL。

## Comments

- 2026-08-10：Task 1 review fix round 1，范围由 review findings 限定。

## Answer

已修复 listener failure cleanup、配置 shutdown timeout、内部 Router problem JSON 和 Chi route pattern telemetry；回归测试与 `make backend-check` 均通过。
