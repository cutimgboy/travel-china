# Admin IAM 最终 sanity：审计、锁定与错误可观测性

Status: claimed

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

待实现与验证后填写。
