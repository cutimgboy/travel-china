# Admin IAM 最终分支审查修复

Status: resolved

Type: bugfix

Blocked by: 08-review-4

## 目标

修复从固定基线 `a16215c9e7cf997af97fa8c1a09cf4d3c09b658d` 开始的最终整分支审查中已接受的七项问题，补齐数据库一致性、安全策略、管理 DTO/写路径、权限目录兼容性、任务状态和游标协议内核，并完成生产级全量门禁。

## 范围

- 无外键 identity schema 的完整引用一致性扫描，包含真实 PostgreSQL report-only 证据。
- Argon2 仅对被当前策略严格支配的弱参数触发 rehash；更强或不可比较参数不触发。
- Cookie 策略同时接收环境与传输协议：HTTPS loopback 使用 `Secure` `__Host-` Cookie，HTTP 本地开发/测试继续使用非 Secure 本地 Cookie。
- Role 与 AdminProfile 的完整 DTO、OpenAPI、应用、存储、审计、幂等和 HTTP 写路径；仍严格保持 17 个管理操作且不增加删除/匿名化操作。
- PermissionCatalogDrift 只对 active 数据库权限与 active 代码目录做精确比较，retired 权限保留历史且不形成 drift。
- 修正 Ticket 03/04 issue 与 map 的状态不一致。
- 抽取 `adminapi` 私有 signed-cursor envelope/HMAC 内核，保留各领域 payload、错误与合法性规则。

## 验收

- 每项行为修改均有失败在先的聚焦测试和通过后的真实 PostgreSQL/HTTP 证据。
- OpenAPI 与生成 TypeScript/Go 合同、SQLC 生成物、数据库迁移和 no-FK 门禁均无漂移。
- 精确 Admin IAM E2E/security race、全量 backend race/vet/build 和 Nginx 门禁通过。
- 所有实现提交使用 `Task-ID: admin-iam/09-final-branch-review-fixes`，trace 封存单独提交；不合并、不推送。
