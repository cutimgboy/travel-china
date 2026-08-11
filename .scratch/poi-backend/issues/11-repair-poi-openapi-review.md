# 修复 POI OpenAPI 审查问题

Status: resolved

Type: bugfix

Blocked by: 02

## 目标

修复 POI OpenAPI、双端客户端生成、生成路由 middleware 和生成物漂移门的审查缺口，使后续 POI Domain、Admin HTTP 和 Public HTTP 任务可以依赖完整且可执行的契约边界。

## 范围

- 为 POI 翻译、餐厅、受控字典、其他主类型专属字段和大使馆详情补齐强类型 OpenAPI request/read shape。
- 让 Orval 生成操作经由实际 browser/server request adapter，保留 base URL、凭据、cookie、locale、request ID、trace 和统一 API error 归一化。
- 将每个写操作的 `Idempotency-Key` 作为不可省略的生成客户端参数。
- 提供 generated router 外层的 OpenAPI 请求校验、AdminAuthorizer seam 和 ErrorWriter 对齐。
- 修正 server/path API 前缀、closed-object schema 组合和可重复的四目录生成/漂移校验。

不实现真实身份、Session、POI Handler、数据库迁移、领域持久化或自由 JSON/EAV 类型字段。

## 验收

- 契约代表性草稿/公开 POI 响应满足 closed schema，覆盖餐厅、字典和大使馆数据；六类主类型保持不变。
- 生成客户端的写调用必须要求 typed idempotency key，browser/server adapter 的目标 URL、headers、credentials/cookie 和 error parser 可被测试观察。
- generated router 外层拒绝无效请求和未授权 Admin 请求，所有失败走共享 ErrorWriter。
- Admin/Public API 前缀各出现一次，Go/TypeScript 产物可从空的四个允许目录重建；额外生成文件会使 drift check 非零退出。
- focused Go、TypeScript、script 检查、生成漂移和 `make backend-check` 通过。

## Comments

- 2026-08-10：本票据仅修复 Task 2 review 的 Critical/Important findings；开放时间正则 Minor 不在本轮范围内。

## Answer

已完成七项 Critical/Important 审查修复并通过契约、双端客户端、router guard、generated drift 和完整 backend quality checks。Task 2 的关闭 trace 保持未修改；本票据以独立 trace 记录实现与验证。
