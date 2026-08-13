# 实现管理员 RBAC 操作与安全控制

Status: resolved

Type: feature

Blocked by: 06

## 目标

实现管理员、角色和权限管理 Application/HTTP，首个系统管理员 CLI、最后系统管理员并发保护、完整审计和无外键对账。

## 范围

- 管理员列表/详情/创建邀请/资料/角色替换/启停/邀请重发/密码重置签发。
- 权限只读，角色列表/详情/创建/资料/权限替换/启停；受保护角色和 `system_only` 防提权。
- 所有管理写的 version、幂等、`auth_version`、Session 撤销、安全事件与审计事务。
- `adminctl bootstrap` 使用专用数据库变量与 TTY 隐藏密码输入。
- identity 对账 Worker 只报告孤立引用、非法关系、目录漂移和系统管理员异常，并由 maintenance loop 按小时幂等入队。

不实现角色硬删除、任意权限创建、自动对账修复、生产 API bootstrap 或 Admin 页面。

## 验收

- 并发 bootstrap 和最后系统管理员修改都不能破坏唯一首建与至少一名有效持有人不变量。
- 管理写幂等、version conflict、受保护角色、非法权限、Session 撤销、事件/审计失败回滚测试通过。
- CLI 不从 argv/env 读取密码，不使用通用 `DATABASE_URL`，不回显秘密；`make backend-build` 包含 adminctl。
- 对账只报告不自动修复，sqlc/race/build/no-FK/diff/trace 全部通过。

## Comments

- 系统管理员保护必须使用固定 advisory transaction lock，并在获得锁后重新读取状态。
- 一次性 token 只在成功响应/CLI 调用者显式暴露一次；幂等重放复现相同未过期结果，不保存明文。

## Answer

已实现 HTTP-independent Administration/Bootstrap/Reconciliation、无外键 PostgreSQL 管理事务、17 个 strict management operations、TTY-only `adminctl bootstrap` 和每小时 report-only `identity.reconcile`。固定 advisory transaction lock 保护并发 bootstrap 与最后系统管理员；耐久幂等只保存摘要、白名单快照和一次性 token 重建材料，不保存 bearer。生产 Admin API 依赖装配仍保留给 Ticket 08。
