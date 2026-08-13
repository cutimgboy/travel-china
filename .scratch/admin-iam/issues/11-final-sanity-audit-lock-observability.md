# Admin IAM 最终 sanity：审计、锁定与错误可观测性

Status: resolved

Type: bugfix

Blocked by: 10

## 目标

修复最终独立 sanity review 发现的三项身份安全缺口：关键认证/凭据/Session 动作的安全事件与不可变审计同事务一致性、账号锁定的内部可观测性，以及 17 个管理操作基础设施错误的统一 unexpected reporter。

## 范围

- 登录成功/失败、激活消费、密码重置消费、改密、撤销自己的指定 Session、撤销全部 Session/登出的状态变化、安全事件和脱敏 `platform.audit_log` 同事务写入；审计失败回滚全部关联副作用。
- 受控 `RequestMetadata` 贯穿匿名与已认证路径；已认证安全事件使用当前 actor Session，撤销目标只作为审计对象表达。
- 登录事务在账号行锁下区分普通无效、新触发锁定、已锁定三个内部 outcome，写稳定事件/原因并向有界 metrics 暴露 `locked`，HTTP 继续统一 401 `INVALID_CREDENTIALS`。
- 17 个 management operation 的未知 Store/基础设施错误经一个 cause-preserving unavailable classifier 进入 Router `ErrorReporter` 一次，并返回安全的 503 `IDENTITY_UNAVAILABLE`；已知领域错误保持 typed problem 且不报告 unexpected。
- PostgreSQL rollback/reconciliation、HTTP E2E、race 和完整 release gates。

不修改 OpenAPI 语义或生成合同，不增加端点、外键、Redis、Broker、Secret 或新认证能力。

## 验收

- 关键动作存在真实 PostgreSQL 同事务审计和审计失败回滚证据；审计/安全事件 actor、Session、请求上下文正确且不含密码、哈希、Token 或任意请求文本。
- 第五次错误触发锁、第六次错误和锁内正确密码均产生受控内部 lock 信号和 `locked` 指标，外部响应不可区分。
- 代表性 sentinel Store error 证明 reporter 恰好调用一次、HTTP 503 且 body 无原始错误；全 17 operation 共享 classifier 的广覆盖测试通过。
- focused/PostgreSQL/HTTP/full race、SQLC/API/trace/backend/build/diff/clean-worktree 全部门禁通过。

## Comments

- 本 Ticket 只取代 Tickets 09/10 对上述三项最终 sanity 结论的过度完成声明；两个 closed trace/result 保持不可变历史。

## Answer

已完成。关键认证、凭据与自有 Session 变更现在把安全事件、不可变审计和状态变化放在同一 PostgreSQL 事务中，并携带受控请求及当前 actor/Session 上下文；真实 trigger 测试证明审计失败会回滚全部副作用。账号锁定在普通失败、新触发锁定、已锁定以及成功提交前并发触发锁定的交错中都有稳定内部分类、事件和有界 `locked` 指标，外部仍统一为 `401 INVALID_CREDENTIALS`。17 个 management operation 共享 cause-preserving unavailable classifier，Router 对未知基础设施错误恰好报告一次并返回脱敏 `503 IDENTITY_UNAVAILABLE`，已知领域错误不进入 unexpected reporter。

实现提交为 `6e91ac01b4cc3c9e905f1f5b40e3b26063c2f91d`、`0e02ce99ff3a0a0d885699a9f3141d652f12f663` 和 `8361b607458600da7df6cfb235eed7dc12996ca9`。双轴独立复核为 Spec PASS / Standards PASS；focused PostgreSQL、HTTP、全仓 race、SQLC/API、Nginx、构建、trace、无外键和 whitespace 门禁全部通过。Tickets 09/10 的 closed task/result 保持不变。
