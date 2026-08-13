# Admin IAM 任务地图

| 编号 | Ticket | 状态 | 依赖 |
|---|---|---|---|
| 01 | [设计 Admin IAM 与可管理 RBAC](issues/01-design-admin-iam-and-rbac.md) | resolved | 无 |
| 02 | [规划 Admin IAM 与可管理 RBAC 实施](issues/02-plan-admin-iam-and-rbac.md) | resolved | 01 |
| 03 | [建立 Admin IAM 契约与默认拒绝传输 seam](issues/03-establish-admin-iam-contract-and-transport-seams.md) | resolved | 02 |
| 04 | [建立 identity schema 与安全原语](issues/04-create-identity-schema-and-security-primitives.md) | resolved | 03 |
| 05 | [实现 PostgreSQL 管理员认证与 Session](issues/05-implement-postgres-admin-authentication-and-sessions.md) | resolved | 04 |
| 06 | [执行 Admin HTTP 安全与 POI 细权限](issues/06-enforce-admin-http-security-and-poi-permissions.md) | resolved | 05 |
| 07 | [实现管理员 RBAC 操作与安全控制](issues/07-implement-admin-rbac-operations-and-controls.md) | resolved | 06 |
| 08 | [装配生产 Admin IAM 并完成端到端验收](issues/08-wire-production-admin-iam-and-verify-end-to-end.md) | resolved | 07 |
| 08-review-1 | [Admin IAM 生产验收 Review Fix Round 1](issues/08-review-fixes-round-1.md) | resolved | 08 |
| 08-review-2 | [Admin IAM 生产验收 Review Fix Round 2](issues/08-review-fixes-round-2.md) | resolved | 08-review-1 |
| 08-review-3 | [Admin IAM WHATWG IPv4-like Origin Review Fix Round 3](issues/08-review-fixes-round-3.md) | resolved | 08-review-2 |
| 08-review-4 | [Admin IAM WHATWG Origin 证据可复现 Review Fix Round 4](issues/08-review-fixes-round-4.md) | resolved | 08-review-3 |
| 09 | [Admin IAM 最终分支审查修复](issues/09-final-branch-review-fixes.md) | resolved | 08-review-4 |
| 10 | [Admin IAM 最终分支审查修复 Round 2](issues/10-final-branch-review-fixes-round-2.md) | resolved | 09 |
| 11 | [Admin IAM 最终 sanity：审计、锁定与错误可观测性](issues/11-final-sanity-audit-lock-observability.md) | resolved | 10 |

设计已经书面复核通过。Ticket 03–08 必须按依赖顺序执行；每个 ticket 在行为修改前创建并验证独立 trace，完成实现提交和验证后再用单独 close commit 封存。Ticket 11 是基于 `014f51b9031a8115949dd9c458dccd1e1ed4ed16` 的最终独立 sanity repair，仅取代 Tickets 09/10 对审计事务一致性、锁定可观测性和 management 基础设施错误报告的相关完成结论，不修改其 closed trace/result。
