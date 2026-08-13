# 装配生产 Admin IAM 并完成端到端验收

Status: resolved

Type: deploy

Blocked by: 07

## 目标

把真实 identity 模块装配进 API/Worker，删除生产双层 deny-all，完成配置、端到端、安全审查、运行手册和完整后端质量门。

## 范围

- 只在 API 入口通过独立 AdminConfig 加载并严格校验 Admin origin、三把独立 HMAC key、一次性 token 前一把 key 和 Argon2 并发配置；Worker/migrate 不依赖这些 Secret。
- `BuildAPI` 装配真实 authentication/administration stores、strict handlers、HTTP security 和 POI permission authorizer。
- API 启动验证代码权限目录、数据库 active 权限和内置角色结构一致；Worker 注册 identity reconciliation。
- Testcontainers 完成 bootstrap→login→CSRF→POI read/write/publish→RBAC邀请/激活→Session撤销→logout 流程。
- 更新本地部署示例、Nginx 认证 IP 粗粒度限流、identity 指标、运行手册、文档索引和完整质量门。

不实现 Admin 页面、普通用户身份、OAuth、MFA、邮件投递、Redis、JWT 或数据库外键。

## 验收

- 生产 `BuildAPI` 不再包含 deny-all warning、Header/allow-all 或固定管理员路径；缺配置/目录漂移时拒绝启动。
- staging/production 强制 HTTPS、`__Host-` Cookie 和独立 Secret；错误与日志不输出 key 或测试 secret。
- Nginx 认证 path 限流配置验证通过；认证/Session/权限指标只使用有界 label，不包含邮箱、账号/Session ID 或角色名。
- 真实 HTTP/PostgreSQL 端到端和并发安全流程通过。
- `make api-check`、`make sqlc-check`、`make check-no-foreign-keys`、`make db-test`、`make backend-check`、代码审查和 trace 验证全部通过。

## Comments

- 只有本 ticket 验证完成后，才能声称 V1 Admin IAM 后端可上线；前五个实现 ticket 都是安全但未完整装配的中间态。
- 运行手册必须说明 bootstrap、邀请/重置线下交付、Session 撤销、目录漂移、对账和 key 轮换，不给出直接 SQL 绕过流程。

## Answer

已完成生产 Admin IAM 装配：API 独立加载并严格校验 Admin 配置，真实 PostgreSQL authentication/authorization/administration、HTTP Security 与 POI 细权限已接入；启动和 `/readyz` 会验证权限目录及受保护内置角色。严格 Cookie、一次性 bearer OpenAPI 约束、有界 metrics、真实 HTTP/PostgreSQL bootstrap→登录→POI→RBAC→激活→Session 撤销→重置→登出流程、Nginx 三条认证路径限流和运行手册均已实现。完整生成、SQLC、migration up/down/up、无外键、race/vet/build、Nginx 与 trace Git 门禁通过。
