# 建立 identity schema 与安全原语

Status: resolved

Type: database

Blocked by: 03

## 目标

建立无外键 identity 数据模型、代码权限目录、纯领域状态机、Argon2id 密码和不可泄漏的 Session/一次性 token 原语。

## 范围

- migration 00012 创建 identity 九张表、八个初始权限、两个受保护内置角色和默认管理员 POI 权限。
- 向后兼容扩展 `platform.audit_log`，支持 identity 管理和读取审计上下文。
- 实现账号、角色、权限、Principal、Session 和一次性 token 纯领域类型及稳定错误。
- 实现密码策略、Argon2id PHC、参数升级、虚拟哈希、并发 semaphore、token 生成/摘要/HMAC 和 key rotation seam。

不实现 PostgreSQL Application、HTTP Cookie/CSRF、管理端点、CLI 或生产装配。

## 验收

- migration up→down→up、版本 12、schema/check/index/seed 与设计一致，全库无 FK/REFERENCES/cascade。
- 权限目录精确注册已批准八个 code 和委派策略，系统管理员隐式全 active 权限，零角色默认拒绝。
- 密码策略与 Argon2id 参数准确，秘密类型不能通过 JSON/format/log 意外暴露。
- identity unit race、migration、无外键、diff 和 trace 验证通过。

## Comments

- `platform.audit_log` 扩展必须保留现有 POI、导入和 Job 审计写入兼容性。
- migration 可以 seed 权限/内置角色，但不能创建首个管理员账号；首个账号只能由 `adminctl bootstrap` 创建。

## Answer

已建立 migration 00012 的无外键 identity 九表、八项权限与两个受保护内置角色，兼容扩展 `platform.audit_log`；Down 在存在旧结构无法表示的审计行时无损拒绝，否则可精确回滚。已交付纯领域状态机与持久态 rehydrate、权限并集、受限 Argon2id PHC、虚拟哈希、并发控制，以及默认格式化和 JSON/Text 均不可泄漏的 Session/一次性 token 与 HMAC key rotation/确定性重签原语；一次性 token 保留独立 32 字节 CSPRNG token ID，并仅持久化该非 bearer 签名输入、摘要和 key version。PostgreSQL up/down/up、全库无外键和 race 测试通过。
