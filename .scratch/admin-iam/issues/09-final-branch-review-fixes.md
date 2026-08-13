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

## Answer

实现提交 `67237465635d00c6d5c1198b3623c4277e30b5d3` 交付了七项审查修复：完整 report-only identity 引用对账、Argon2 严格支配升级、环境与传输联合 Cookie 策略、Admin/Role 完整 DTO 写路径、active-only 权限目录一致性、生命周期修正和共享 signed-cursor 内核。API/SQLC/no-FK/db、真实 PostgreSQL、精确 IAM E2E/security race、fresh `backend-check` 与 `nginx-check` 当时均通过。

后续复审发现本轮“完整字段校验”和“游标协议完全下沉”的结论仍有小尾巴：Admin/Role 显示名仍按 UTF-8 字节而非 Unicode code point 计算 200 上限，management cursor wrapper 仍重复检查分段。Ticket 10 专门修复并取代这些过度结论；本 Ticket 的已关闭 trace/result 保持不可变历史，不应再被理解为这两个细节已经最终完成。
