# Admin IAM 与可管理 RBAC 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**目标：** 用六个可独立验证的后端 ticket，把现有 Admin API 的双层 deny-all 替换成可上线的邮箱密码登录、PostgreSQL Session、细粒度权限校验、可管理 RBAC、`adminctl bootstrap` 和安全运维闭环。

**架构：** `identity` 是唯一理解凭据、Session、账号、角色和权限的深模块；Admin OpenAPI 是 HTTP 契约唯一来源。HTTP Router 依据 operation security 区分匿名与受保护端点，HTTP security adapter 负责 Cookie、来源和 CSRF，identity Application 负责状态机与策略，PostgreSQL adapter 负责无外键事务、不变量锁和不可变事件。POI handler 只从上下文 Principal 投影 `poi.Actor` 并校验明确权限码。

**技术栈：** Go、pgx v5、sqlc、PostgreSQL/PostGIS、Goose、Argon2id、Chi、kin-openapi、oapi-codegen、OpenAPI 3.0、Orval、TypeScript client、Go test/Testcontainers。

## 全局执行约束

- 先阅读 [`docs/README.md`](../../README.md)、[`CONTEXT.md`](../../../CONTEXT.md)、[产品需求](../../product/product-requirements.md)、[系统架构](../../architecture/system-architecture.md)、[获批设计](../specs/2026-08-12-admin-iam-and-rbac-design.md)、[ADR-0002](../../adr/0002-code-defined-permissions-data-defined-roles.md) 和 [活动规格](../../../.scratch/admin-iam/spec.md)。
- Ticket 03–08 各自创建独立 trace；行为改动前验证 task contract，所有实现提交带对应 `Task-ID: admin-iam/<task-id>` trailer，验证通过后用单独 close commit 封存 result。
- 每个 ticket 严格 RED → GREEN；先写能够因缺失行为而失败的测试，确认失败原因正确，再写最小实现。生成目录只由 `make api-generate` 与 `make sqlc-generate` 更新，禁止手改。
- 所有 identity 表、关系和审计扩展禁止 `FOREIGN KEY`、`REFERENCES` 与级联删除。完整性由事务内显式锁/校验、唯一与访问索引、删除保护、对账和集成测试共同保证。
- 密码、原始 Session、CSRF、邀请令牌、重置令牌及哈希输入不得实现 `fmt.Stringer` 或 JSON 序列化，不得进入日志、审计、错误、指标、trace 或 URL。
- 任何受保护 operation 在真实 identity 未装配时必须返回 `401`，不能回退到 Header、allow-all 或固定管理员。匿名 operation 可以到达 fail-closed handler，但在真实 Application 接入前只返回 `503 IDENTITY_UNAVAILABLE`。
- staging/production 强制 HTTPS `ADMIN_PUBLIC_ORIGIN`、`__Host-travel_china_admin_session`、`Secure`、`HttpOnly`、`SameSite=Strict`、无 `Domain`；development/test 才允许本地 HTTP Cookie 例外。
- 管理写在同一事务完成目标变更、版本/`auth_version` 更新、相关 Session/令牌撤销、安全事件和审计。最后一个系统管理员保护使用固定 advisory transaction lock，并在持锁后重查。
- 本计划不实现 Admin 登录、管理员或角色管理页面；前端只能在本后端验收完成后另开 effort。

## 依赖与交付顺序

```text
03 IAM OpenAPI 与 fail-closed transport seam
  ↓
04 identity schema、权限目录与安全原语
  ↓
05 PostgreSQL 认证、Session 与授权 Application
  ↓
06 HTTP Session/CSRF/Origin 与 POI 细权限接入
  ↓
07 管理员/RBAC、adminctl、审计与对账
  ↓
08 生产装配、端到端与运行手册
```

03 允许契约和生成接口先稳定；04 提供所有后续实现共享的数据与安全类型；05 不依赖 HTTP；06 只替换认证/会话 strict handler 和 POI 授权；07 再替换管理 strict handler并实现高风险事务；08 是唯一允许移除生产 deny-all warning 并声称可上线的 ticket。

## 计划中的模块接口

### Principal 与权限目录

```go
package domain

type PermissionCode string
type DelegationPolicy string

const (
    PermissionPOIRead    PermissionCode = "content.poi.read"
    PermissionPOIWrite   PermissionCode = "content.poi.write"
    PermissionPOIPublish PermissionCode = "content.poi.publish"
    PermissionPOIImport  PermissionCode = "content.poi.import"
    PermissionAdminRead  PermissionCode = "identity.admin.read"
    PermissionAdminManage PermissionCode = "identity.admin.manage"
    PermissionRBACRead   PermissionCode = "identity.rbac.read"
    PermissionRBACManage PermissionCode = "identity.rbac.manage"
)

type AdminPrincipal struct {
    AdminID     uuid.UUID
    DisplayName string
    SessionID   uuid.UUID
    AuthVersion int64
    RoleIDs     []uuid.UUID
    RoleCodes   []string
    Permissions []PermissionCode
}

func (p AdminPrincipal) Allows(code PermissionCode) bool
```

`AdminPrincipal` 不包含邮箱和任何秘密；角色与权限必须在构造时去重并稳定排序。`PermissionCatalog` 是代码注册表，必须显式记录 `assignable`/`system_only`，且启动时与数据库 active 权限精确比对。

### Application 边界

```go
package app

type Authentication interface {
    Login(context.Context, LoginCommand) (SessionGrant, error)
    ResolveSession(context.Context, secret.SessionToken, RequestMetadata) (domain.AdminPrincipal, SessionView, error)
    CurrentSession(context.Context, domain.AdminPrincipal) (SessionView, error)
    ListOwnSessions(context.Context, domain.AdminPrincipal) ([]SessionView, error)
    RevokeOwnSession(context.Context, domain.AdminPrincipal, uuid.UUID) (RevokeResult, error)
    RevokeAllOwnSessions(context.Context, domain.AdminPrincipal) error
    ChangePassword(context.Context, domain.AdminPrincipal, ChangePasswordCommand) error
    Activate(context.Context, ActivateCommand) error
    ResetPassword(context.Context, ResetPasswordCommand) error
}

type Authorization interface {
    Resolve(context.Context, secret.SessionToken, RequestMetadata) (domain.AdminPrincipal, SessionView, error)
    RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, RequestMetadata) error
}

type Administration interface {
    ListAdmins(context.Context, domain.AdminPrincipal, AdminListQuery) (AdminPage, error)
    GetAdmin(context.Context, domain.AdminPrincipal, uuid.UUID) (AdminView, error)
    CreateAdmin(context.Context, domain.AdminPrincipal, CreateAdminCommand) (IssuedAdminInvitation, error)
    UpdateAdmin(context.Context, domain.AdminPrincipal, UpdateAdminCommand) (AdminView, error)
    ReplaceAdminRoles(context.Context, domain.AdminPrincipal, ReplaceAdminRolesCommand) (AdminView, error)
    SetAdminStatus(context.Context, domain.AdminPrincipal, SetAdminStatusCommand) (AdminView, error)
    IssueInvitation(context.Context, domain.AdminPrincipal, IssueInvitationCommand) (IssuedOneTimeToken, error)
    IssuePasswordReset(context.Context, domain.AdminPrincipal, IssuePasswordResetCommand) (IssuedOneTimeToken, error)
    ListPermissions(context.Context, domain.AdminPrincipal) ([]PermissionView, error)
    ListRoles(context.Context, domain.AdminPrincipal, RoleListQuery) (RolePage, error)
    GetRole(context.Context, domain.AdminPrincipal, uuid.UUID) (RoleView, error)
    CreateRole(context.Context, domain.AdminPrincipal, CreateRoleCommand) (RoleView, error)
    UpdateRole(context.Context, domain.AdminPrincipal, UpdateRoleCommand) (RoleView, error)
    ReplaceRolePermissions(context.Context, domain.AdminPrincipal, ReplaceRolePermissionsCommand) (RoleView, error)
    SetRoleStatus(context.Context, domain.AdminPrincipal, SetRoleStatusCommand) (RoleView, error)
}
```

所有管理 command 包含 `ExpectedVersion` 和 `IdempotencyKey`；列表使用不透明 cursor。`SessionGrant` 与 `IssuedOneTimeToken` 使用不可序列化 secret value，只有对应 HTTP/CLI adapter 可以显式调用 `Expose()` 一次。

### HTTP security 与 strict handler 组合

```go
package openapi

type AdminOperation struct {
    ID        string
    Anonymous bool
    Method    string
}

type AdminSecurity interface {
    Secure(context.Context, *http.Request, AdminOperation) (context.Context, error)
}
```

Router 从已加载的 OpenAPI route 计算 effective security。`adminapi.Handler` 继续实现 generated `StrictServerInterface`，但把新增 IAM 方法分为两个可替换的 embedded interface：

```go
type Handler struct {
    IdentityAuthStrictHandler
    IdentityManagementStrictHandler
    // existing POI applications and permission authorizer
}
```

Ticket 03 的两个 fallback 实现只返回 `503 IDENTITY_UNAVAILABLE`；Ticket 06 替换认证/会话方法；Ticket 07 替换管理方法。这样每个 ticket 都能编译，同时不存在临时成功或绕过授权。

---

## Ticket 03：建立 IAM OpenAPI 与 fail-closed transport seam

**Trace：** `admin-iam/03-establish-admin-iam-contract-and-transport-seams`

**文件：**

- 修改：`contracts/openapi/admin-v1.yaml`
- 修改：`backend/tests/contract/openapi_test.go`
- 重新生成：`backend/gen/adminapi/admin.gen.go`
- 重新生成：`backend/gen/adminapi/spec.gen.go`
- 重新生成：`packages/api-client/src/generated/admin/**`
- 新建：`backend/internal/transport/http/adminapi/identity_handler.go`
- 新建：`backend/internal/transport/http/adminapi/identity_unavailable.go`
- 修改：`backend/internal/transport/http/adminapi/handler.go`
- 修改：`backend/internal/transport/http/adminapi/errors.go`
- 修改：`backend/internal/transport/http/openapi/router.go`
- 修改：`backend/internal/transport/http/openapi/router_test.go`

- [ ] **步骤 1：建立并验证 Ticket 03 trace**

创建 ticket/task，引用本计划、获批设计、Admin OpenAPI、Router 和 Handler；先运行：

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/admin-iam/03-establish-admin-iam-contract-and-transport-seams --repo-root .
```

预期：task contract 验证通过，工作树尚无运行时改动。

- [ ] **步骤 2：先写契约失败测试**

在 `openapi_test.go` 增加：

- operation ID 精确包含设计第 11 节全部 IAM 端点。
- `login`、`activate`、`resetPassword` 显式 `security: []`；其余 IAM/POI operation 继承 `adminSession`。
- 所有受保护 operation 声明 `401/403`；管理写声明 `409/422` 和 `Idempotency-Key`。
- 每个已认证 `POST/PUT/PATCH/DELETE` 声明必填 `X-CSRF-Token`，匿名 login/activate/reset 不声明该 header。
- 登录/退出/改密需要的 `Set-Cookie` response header 与 `X-CSRF-Token` response field 存在。
- 密码字段 `writeOnly`、长度 15–128；一次性令牌只出现在成功 response body，不出现在 query/path。

运行：

```bash
cd backend && go test ./tests/contract -run 'TestAdminIAM|TestAdminProtectedOperationsDeclareForbidden'
```

预期：因端点和 schema 尚不存在而 RED。

- [ ] **步骤 3：补齐 OpenAPI 和稳定 DTO**

在 `admin-v1.yaml` 增加设计第 11 节全部认证、会话、管理员、权限和角色端点；使用统一 `ApiError`，列表 cursor，管理写 `Idempotency-Key` 与 body `version`，已认证 unsafe operation 引用统一 `CsrfToken` header parameter。生产 Cookie scheme 名称使用 `__Host-travel_china_admin_session`，description 记录 development/test 名称例外。响应只暴露必要账号字段、角色/权限快照、到期时间、当前会话标识和一次性 token；不暴露密码哈希、token digest、锁定内部原因或 `auth_version` 写权限。

再次运行 focused contract tests，预期 GREEN。

- [ ] **步骤 4：生成 Go/TypeScript 契约并确认 strict compile RED**

```bash
make api-generate
cd backend && go test ./internal/transport/http/adminapi ./internal/transport/http/openapi
```

预期：生成成功；Go 测试因现有 `Handler` 不满足扩张后的 `StrictServerInterface` 或旧 Router 测试语义而 RED。不得手改生成文件。

- [ ] **步骤 5：实现分类 fail-closed strict handler**

定义 `IdentityAuthStrictHandler`、`IdentityManagementStrictHandler`，让主 Handler embed 两者；构造函数未注入时分别使用 unavailable fallback。每个新增 operation 返回其声明的 `503` response，code 为 `IDENTITY_UNAVAILABLE`，不调用 POI Application。更新 problem 映射，但不在本 ticket 建立真实身份行为。

增加编译断言和测试：匿名登录到达 unavailable handler；受保护 IAM/POI 在默认 security 下仍返回 `401`；伪造 `X-Admin-*` 不生效。

- [ ] **步骤 6：让 Router 按 operation security 执行默认拒绝**

用 `AdminSecurity` 替换全局无条件 `AdminAuthorizer`。Router 通过同一 OpenAPI document 和 route 查找获得 operation ID/effective security，并对已识别的 operation 一律调用 security；实现根据 `Anonymous` 决定是否解析 Session，但仍可对匿名 operation 执行来源策略。nil security 替换为 `DenyProtectedSecurity`：只放过声明 `security: []` 的 operation，受保护 operation 默认 401。未知 route/method 继续交给验证层生成 `404/405`；保留 POI import body cap 和“受保护请求先鉴权再解析大 body”的属性。

运行：

```bash
cd backend && go test ./internal/transport/http/openapi ./internal/transport/http/adminapi ./tests/contract
make api-check
git diff --check
```

预期：全部 GREEN，生成检查无漂移。

- [ ] **步骤 7：提交、验证并封存 Ticket 03**

先提交实现，再运行 `make api-check`、focused Go tests、trace `--check-git`，生成 result 并用独立 close commit 封存。不得把 identity fallback 当成可上线行为。

---

## Ticket 04：建立 identity schema、权限目录与安全原语

**Trace：** `admin-iam/04-create-identity-schema-and-security-primitives`

**文件：**

- 新建：`db/migrations/00012_admin_identity.sql`
- 修改：`backend/tests/integration/migrations_test.go`
- 修改：`backend/tests/integration/no_foreign_keys_test.go`
- 新建：`backend/internal/identity/domain/errors.go`
- 新建：`backend/internal/identity/domain/account.go`
- 新建：`backend/internal/identity/domain/role.go`
- 新建：`backend/internal/identity/domain/permission.go`
- 新建：`backend/internal/identity/domain/session.go`
- 新建：`backend/internal/identity/domain/token.go`
- 新建：`backend/internal/identity/domain/*_test.go`
- 新建：`backend/internal/identity/password/argon2id.go`
- 新建：`backend/internal/identity/password/argon2id_test.go`
- 新建：`backend/internal/identity/secret/token.go`
- 新建：`backend/internal/identity/secret/token_test.go`
- 修改：`backend/go.mod`
- 修改：`backend/go.sum`

- [ ] **步骤 1：建立并验证 Ticket 04 trace**

记录 migration、无外键、Argon2 参数、权限目录和秘密不可序列化验收，验证 task contract。

- [ ] **步骤 2：先写 migration RED**

扩展 migration 集成测试，要求版本 12、`identity` schema 九张表、设计中的状态/check/唯一/部分索引、两个受保护内置角色、八个权限及委派策略准确。要求 `platform.audit_log` 支持可空 object、Session/角色快照/module/result/failure code/User-Agent，并保留旧 POI/Job audit 可写。

运行：

```bash
cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'
```

预期：因版本仍为 11 且 identity schema 不存在而 RED。

- [ ] **步骤 3：实现 migration 00012**

创建设计第 6 节全部表：`admin_accounts`、`admin_password_credentials`、`permissions`、`roles`、`role_permissions`、`admin_role_assignments`、`admin_sessions`、`admin_one_time_tokens`、`security_events`。使用行内 check、唯一和访问索引，不使用引用约束。seed 八个代码权限、受保护系统管理员角色和默认管理员角色，并为默认管理员授予四项 POI 权限；系统管理员没有权限关系行。

同一 migration 以向后兼容方式扩展 `platform.audit_log`；Down 精确恢复旧 check/列后删除 identity schema。运行 up→down→up、全库无外键和静态 SQL 扫描，预期 GREEN。

- [ ] **步骤 4：先写领域与权限 RED**

测试账号/角色/Session/令牌状态机、稳定错误码、权限目录精确集合、委派策略、Principal 稳定排序与权限并集、系统管理员隐式全部 active 权限、零角色默认拒绝和非法 `system_only` 关系无效。

```bash
cd backend && go test ./internal/identity/domain
```

预期：包或符号不存在而 RED。

- [ ] **步骤 5：实现纯领域模型与代码权限目录**

领域构造函数拒绝零 UUID、空 code、非法状态和无序重复集合；`PermissionCatalog` 不允许重复 code 或未声明委派策略。错误使用稳定 typed code，不携带 SQL、凭据或秘密。实现后 focused domain tests GREEN。

- [ ] **步骤 6：先写密码与 token 原语 RED**

测试：15–128 Unicode code point/512 byte；不 trim/normalize；拒绝等于规范邮箱；Argon2id PHC round-trip、错误格式、constant-time compare、旧参数需要 rehash、并发 semaphore=2、虚拟哈希同参数；Session/one-time token 32-byte CSPRNG、base64url、SHA-256/HMAC digest；secret 类型不能 JSON marshal 且格式化不泄漏。

- [ ] **步骤 7：实现密码与秘密原语**

用 `golang.org/x/crypto/argon2` 实现固定参数和可注入 RNG/clock/semaphore；只让 HTTP/CLI adapter 显式 `Expose()`。一次性 token codec 绑定用途、token ID、签发上下文和 key version，支持当前/前一把 key 验证，不保存明文或可逆密文。

运行：

```bash
cd backend && go test -race ./internal/identity/...
make check-no-foreign-keys
make db-test
git diff --check
```

预期：全部 GREEN。

- [ ] **步骤 8：提交、验证并封存 Ticket 04**

实现提交包含 migration、领域和安全原语；封存前记录 up/down/up、无外键、race 和 secret 泄漏扫描的真实证据。

---

## Ticket 05：实现 PostgreSQL 认证、Session 与授权 Application

**Trace：** `admin-iam/05-implement-postgres-admin-authentication-and-sessions`

**文件：**

- 新建：`backend/internal/identity/app/authentication.go`
- 新建：`backend/internal/identity/app/authentication_test.go`
- 新建：`backend/internal/identity/app/authorization.go`
- 新建：`backend/internal/identity/app/authorization_test.go`
- 新建：`backend/internal/identity/app/metadata.go`
- 新建：`backend/internal/identity/queries/authentication.sql`
- 新建：`backend/internal/identity/queries/sessions.sql`
- 新建：`backend/internal/identity/queries/authorization.sql`
- 新建：`backend/internal/identity/queries/security_events.sql`
- 修改：`backend/sqlc.yaml`
- 重新生成：`backend/internal/identity/postgres/dbgen/**`
- 新建：`backend/internal/identity/postgres/authentication_store.go`
- 新建：`backend/internal/identity/postgres/session_store.go`
- 新建：`backend/internal/identity/postgres/authorization_store.go`
- 新建：`backend/internal/identity/postgres/*_test.go`

- [ ] **步骤 1：建立并验证 Ticket 05 trace**

范围只包含认证、Session、自己的会话/改密、邀请激活/重置消费和 Principal 解析；管理员/RBAC 管理写留给 Ticket 07。

- [ ] **步骤 2：先用 fake ports 写 Application RED**

覆盖统一登录失败语义、虚拟哈希、15 分钟/5 次锁定、成功清零与旧参数升级、最多 5 Session、30 分钟 idle/8 小时 absolute、5 分钟 touch、`auth_version`、邀请/重置单次消费、改密/重置撤销、自己的会话边界和稳定安全事件。

```bash
cd backend && go test ./internal/identity/app -run 'TestAuthentication|TestSession|TestAuthorization'
```

预期：Application 接口与实现不存在而 RED。

- [ ] **步骤 3：实现 Authentication/Authorization Application**

密码哈希在开启数据库事务前执行；敏感状态提交采用短事务。所有 clock、UUID/RNG、密码、邮箱指纹 HMAC 和 token 组件可注入。不存在/停用/匿名/锁定/错误密码对外统一 `INVALID_CREDENTIALS`，内部安全事件只保存受控原因与部署密钥 HMAC 邮箱指纹。`ResolveSession` 每次读取账号、Session、角色和权限，不信任 Session 缓存权限。Authorization 提供 `RecordDenied`，同步尝试追加受控安全事件；记录失败不改变已经决定的 403，但必须上报 unexpected observer。

- [ ] **步骤 4：先写 SQLC 与 PostgreSQL RED**

增加集成测试覆盖登录失败并发计数、Session 第 6 个淘汰最早活动项、过期/撤销/版本失效、touch 写放大、激活/重置并发只成功一次、非法孤立关系不产生权限、系统管理员新权限立即生效以及任一事件写失败整笔回滚。

- [ ] **步骤 5：实现查询、生成代码和事务 store**

为 identity 增加独立 sqlc stanza。普通读写用 sqlc；advisory lock、动态 role/permission 聚合和多步骤事务可用明确手写 pgx，但 SQL 仍集中在 adapter。使用 digest 查 Session/token，原始值从不落库。所有引用先锁定并显式验证；忽略/告警非法 `system_only` 关系。

```bash
make sqlc-generate
make sqlc-check
cd backend && go test -race ./internal/identity/app ./internal/identity/postgres
```

预期：生成、编译、单元和 Testcontainers 集成测试 GREEN。

- [ ] **步骤 6：验证 secret 与事务不变量**

运行 focused rollback tests，并扫描 identity Go/SQL 测试输出与结构化日志不包含测试密码/token。再运行 `make check-no-foreign-keys` 和 `git diff --check`。

- [ ] **步骤 7：提交、验证并封存 Ticket 05**

封存结果记录认证/Session/授权边界，明确管理 API 和生产 HTTP 尚未接入。

---

## Ticket 06：接入 Admin HTTP Session、CSRF、Origin 与 POI 细权限

**Trace：** `admin-iam/06-enforce-admin-http-security-and-poi-permissions`

**文件：**

- 新建：`backend/internal/identity/httpsecurity/context.go`
- 新建：`backend/internal/identity/httpsecurity/cookie.go`
- 新建：`backend/internal/identity/httpsecurity/csrf.go`
- 新建：`backend/internal/identity/httpsecurity/origin.go`
- 新建：`backend/internal/identity/httpsecurity/security.go`
- 新建：`backend/internal/identity/httpsecurity/*_test.go`
- 新建：`backend/internal/identity/observability/observer.go`
- 新建：`backend/internal/transport/http/adminapi/identity_auth_handler.go`
- 新建：`backend/internal/transport/http/adminapi/identity_auth_handler_test.go`
- 修改：`backend/internal/transport/http/adminapi/identity_handler.go`
- 修改：`backend/internal/transport/http/adminapi/auth.go`
- 修改：`backend/internal/transport/http/adminapi/*_test.go`
- 修改：`backend/internal/transport/http/openapi/router.go`
- 修改：`backend/internal/transport/http/openapi/router_test.go`

- [ ] **步骤 1：建立并验证 Ticket 06 trace**

记录 HTTP trust boundary、Cookie 环境矩阵、CSRF/Origin 顺序、401/403 分离和 POI 四权限映射。

- [ ] **步骤 2：先写 HTTP security RED**

表驱动测试覆盖：缺失/重复/畸形 Cookie；production Cookie 属性；development/test 例外；Host 不匹配；unsafe method Origin/Referer；`Origin: null`；`Sec-Fetch-Site: cross-site` 和不可信 same-site；匿名认证 POST 免 CSRF 但不免来源；已认证 unsafe operation 缺失/错误 CSRF；safe GET 不需要 CSRF；认证 JSON Content-Type 和 16 KiB 请求体上限在解析前生效。

```bash
cd backend && go test ./internal/identity/httpsecurity
```

预期：包不存在而 RED。

- [ ] **步骤 3：实现 HTTP security adapter**

`Secure` 先验证目标 Host 和 Fetch Metadata，再对 unsafe 请求验证 Origin/Referer；受保护 operation 解析 Session、调用 `ResolveSession` 并把 Principal 放入私有 context；已认证 unsafe operation 最后 constant-time 校验绑定原始 Session token 的 CSRF。认证 JSON operation 在 OpenAPI 解码前限制 Content-Type 和 16 KiB body；POI import 继续使用独立 33 MiB 上限。外部统一映射 `SESSION_INVALID` 或 `REQUEST_ORIGIN_REJECTED`，内部日志使用受控原因且不包含 header/token 值。

- [ ] **步骤 4：先写认证 strict handler RED**

测试登录设置 Cookie并返回会话/CSRF、`GET auth/session` 刷新内存 CSRF、自己的 Session 列表与 current 标识、撤销当前/全部/改密清 Cookie、撤销其他会话不清当前 Cookie、activate/reset 不自动登录，以及 domain error 到稳定 HTTP status/code 的映射。

- [ ] **步骤 5：实现认证/会话 strict handler**

用真实 `app.Authentication` 替换 `IdentityAuthStrictHandler` fallback，管理 strict handler仍保持 unavailable。Handler 只在明确响应 header 写 `Set-Cookie`；不把 token 放 Location、query 或日志。Request metadata 从现有 Request ID/可信 Client IP 和受限 User-Agent 构建。

- [ ] **步骤 6：先写 POI 细权限 RED**

把现有 read/write 两级测试改为四个 permission code：read、write、publish、import；为每组 operation 断言缺权限返回 `403 PERMISSION_DENIED` 且不调用业务 Application，缺 Session 在 Router 返回 `401`。系统管理员 Principal 允许全部，普通角色只允许并集中的权限。

- [ ] **步骤 7：实现 Principal authorizer 与 `poi.Actor` 投影**

删除 `AllowAllAdminAuthorizer` 的生产可达性和 `poi.read`/`poi.write` 字符串；authorizer 只读取 context Principal，按 `domain.PermissionCode` 校验并投影 ID/DisplayName。POI import read/write均使用 `content.poi.import`，发布/下线使用 publish，其他映射按设计第 12 节。缺权限时调用 Authorization `RecordDenied`；即使安全事件存储失败也保持 403，并将受控错误交给 reporter。定义窄 `identity/observability.Observer`，只接收受控结果/原因/permission code 与 duration，不接收邮箱、管理员/Session ID、角色名或秘密；真实指标 adapter 留给 Ticket 08。

运行：

```bash
cd backend && go test -race ./internal/identity/httpsecurity ./internal/transport/http/openapi ./internal/transport/http/adminapi
make api-check
git diff --check
```

预期：全部 GREEN；management operation 仍安全返回 unavailable，不误报已完成 RBAC 管理。

- [ ] **步骤 8：提交、验证并封存 Ticket 06**

结果必须记录 Cookie/CSRF/Origin/401/403 与 POI 权限矩阵证据，不能声称生产 bootstrap 已切换。

---

## Ticket 07：实现管理员/RBAC、adminctl、审计与对账

**Trace：** `admin-iam/07-implement-admin-rbac-operations-and-controls`

**文件：**

- 新建：`backend/internal/identity/app/administration.go`
- 新建：`backend/internal/identity/app/administration_test.go`
- 新建：`backend/internal/identity/app/bootstrap.go`
- 新建：`backend/internal/identity/app/bootstrap_test.go`
- 新建：`backend/internal/identity/app/reconciliation.go`
- 新建：`backend/internal/identity/app/reconciliation_test.go`
- 新建：`backend/internal/identity/queries/administration.sql`
- 新建：`backend/internal/identity/queries/roles.sql`
- 新建：`backend/internal/identity/queries/reconciliation.sql`
- 修改并重新生成：`backend/internal/identity/postgres/dbgen/**`
- 新建：`backend/internal/identity/postgres/administration_store.go`
- 新建：`backend/internal/identity/postgres/bootstrap_store.go`
- 新建：`backend/internal/identity/postgres/reconciliation_store.go`
- 新建：`backend/internal/identity/postgres/*_test.go`
- 新建：`backend/internal/transport/http/adminapi/identity_management_handler.go`
- 新建：`backend/internal/transport/http/adminapi/identity_management_handler_test.go`
- 新建：`backend/cmd/adminctl/main.go`
- 新建：`backend/cmd/adminctl/main_test.go`
- 新建：`backend/internal/platform/jobs/handler_identity_reconciliation.go`
- 修改：`backend/internal/platform/jobs/registry.go`
- 修改：`backend/internal/bootstrap/maintenance.go`
- 修改：`backend/internal/bootstrap/maintenance_test.go`
- 修改：`Makefile`

- [ ] **步骤 1：建立并验证 Ticket 07 trace**

把管理员、角色、权限、bootstrap、最后系统管理员、审计和只报告对账作为一个高风险事务 ticket；不在此 ticket 修改生产 API bootstrap。

- [ ] **步骤 2：先写管理 Application RED**

用 fake store 覆盖：权限只读；创建 invited 管理员并返回一次 token；邀请重发/重置幂等；资料更新；启停；账号角色整体替换；角色创建/更新/权限整体替换/启停；受保护角色属性；未知/retired/system_only 权限；version conflict；权限/角色变化撤销相关 Session。

- [ ] **步骤 3：先写系统管理员并发与回滚 RED**

PostgreSQL 测试并发 bootstrap 只能一个成功，并发移除/停用两个最后候选者不能把有效系统管理员降到零。测试管理变更、`auth_version`、Session 撤销、安全事件、`platform.audit_log` 任一失败时全部回滚；测试幂等重放不重复副作用并返回同一个未过期一次性 token。

- [ ] **步骤 4：实现 Administration/Bootstrap store**

使用固定 `pg_advisory_xact_lock` 常量；持锁后重读有效系统管理员计数。所有引用加行锁并显式验证，不依赖外键。角色不硬删除；受保护系统管理员不可写，默认管理员只允许替换 assignable 权限。管理读取写受限 access audit，写入保存白名单 before/after；audit 包含 actor、Session、角色 code 快照、module/action/result/request/IP/UA，但不含秘密。

- [ ] **步骤 5：实现管理 strict handler**

用 `app.Administration` 替换 management fallback；每个 operation 在调用 Application 前校验 `identity.admin.read/manage` 或 `identity.rbac.read/manage`。处理 cursor、version、幂等键、字段错误、保护错误和一次性 token 成功 response。权限列表只读，不能创建任意 permission code。

- [ ] **步骤 6：先写并实现 `adminctl bootstrap`**

测试拒绝命令行密码、通用 `DATABASE_URL`、非 TTY secret input、密码不一致、已有账号和并发重复；测试输出只含成功摘要，不回显密码/hash。命令使用 `ADMINCTL_DATABASE_URL`，通过可注入 Prompter/Store 测试，TTY 交互读取邮箱、显示名和两次隐藏密码；调用同一 Bootstrap Application，不复制 SQL。

- [ ] **步骤 7：先写并实现 identity 对账**

只报告：无凭据 active 账号、孤立凭据/角色权限/账号角色/Session/token、非法 `system_only` 关系、缺失/异常内置角色、权限目录漂移和零有效系统管理员。默认不自动修复；注册稳定 Worker job kind，并由 maintenance loop 按小时用窗口化 dedupe key 入队，错误/指标不把任意 ID 放 label。

运行：

```bash
make sqlc-generate
make sqlc-check
cd backend && go test -race ./internal/identity/... ./internal/transport/http/adminapi ./cmd/adminctl ./internal/platform/jobs
make backend-build
make check-no-foreign-keys
git diff --check
```

预期：全部 GREEN，`backend-build` 已包含 `./cmd/adminctl`。

- [ ] **步骤 8：提交、验证并封存 Ticket 07**

result 记录并发、回滚、幂等、审计秘密白名单、TTY 和对账证据；生产 API 仍要等 Ticket 08 装配。

---

## Ticket 08：生产装配、端到端与安全验收

**Trace：** `admin-iam/08-wire-production-admin-iam-and-verify-end-to-end`

**文件：**

- 新建：`backend/internal/bootstrap/admin_config.go`
- 新建：`backend/internal/bootstrap/admin_config_test.go`
- 修改：`backend/internal/bootstrap/api.go`
- 修改：`backend/internal/bootstrap/api_test.go`
- 修改：`backend/internal/bootstrap/worker.go`
- 修改：`backend/internal/bootstrap/worker_test.go`
- 修改：`backend/cmd/api/main.go`
- 修改：`backend/cmd/api/main_test.go`
- 新建：`backend/internal/identity/observability/metrics.go`
- 新建：`backend/internal/identity/observability/metrics_test.go`
- 新建：`backend/tests/integration/admin_identity_end_to_end_test.go`
- 修改：`deploy/compose/backend.yaml`
- 新建：`deploy/nginx/admin-auth-rate-limit.conf`
- 修改：`.env.example`
- 修改：`Makefile`
- 新建：`docs/runbooks/admin-iam.md`
- 修改：`docs/README.md`

- [ ] **步骤 1：建立并验证 Ticket 08 trace**

验收必须包括真实 bootstrap 装配、权限目录 startup check、端到端、全量 backend gates、Secret/日志检查和运行手册。

- [ ] **步骤 2：先写配置 RED**

新增独立 `AdminConfig/LoadAdminConfig`，测试读取/校验 `ADMIN_PUBLIC_ORIGIN`、三把独立 base64 32-byte key、前一把 one-time key 的可选轮换窗口和 `ADMIN_PASSWORD_HASH_CONCURRENCY`。staging/production 缺失、复用 key、非 HTTPS origin 或 origin 带 path/query/userinfo 时失败；development/test 仍要求显式安全配置但允许 HTTP localhost Cookie 模式。共享 `LoadConfig`、Worker 和 migrate 不得因此要求 Admin Secret；只有 `cmd/api` 同时加载基础 Config 与 AdminConfig，`BuildAPI` 显式接收两者。

- [ ] **步骤 3：实现配置与部署示例**

AdminConfig 保存解析后的专用类型或字节，不在错误中输出 key。`.env.example` 只提供生成说明/明显非生产占位，compose 本地环境使用 development-only Secret，不把真实值提交。新增 Nginx include，针对 login/activate/reset 使用共享 IP zone 做粗粒度 burst 限流并返回 429；配置测试或 `nginx -t` fixture 证明只覆盖认证 paths，不限制普通 Admin 读取。运行手册给出 `openssl rand -base64 32` 类生成步骤，但不记录实际 Secret。

- [ ] **步骤 4：先写生产 bootstrap RED**

测试 `BuildAPI` 使用真实 `app.Authentication`、`app.Administration`、PostgreSQL stores、HTTP security 和 Principal authorizer；权限代码目录与数据库不一致时启动失败；不存在 Header/allow-all/deny-all warning 生产路径；Worker 注册 reconciliation handler。

- [ ] **步骤 5：替换生产 deny-all 并增加 readiness**

在 `buildAdminRouter` 构建 identity dependencies、两个真实 strict handler 和 `httpsecurity.Security`，注入 POI permission authorizer。启动先做 permission catalog parity 与内置角色结构验证；失败关闭 pool 并拒绝启动。删除 deny-all warning 和生产构造路径，保留测试 fake 只能通过测试 helper 显式注入。把认证结果/延迟、Argon2 排队、活跃/撤销 Session 和权限拒绝 observer 接到有界 Prometheus/OpenTelemetry 指标；测试拒绝邮箱、ID、Session、角色名等高基数字段成为 label。

- [ ] **步骤 6：写并执行真实端到端 RED/GREEN**

Testcontainers 流程：migration → Bootstrap Application 创建首个系统管理员 → HTTP login → 取得 Cookie/CSRF → current session → 读 POI → 写 POI → publish → 创建自定义角色/管理员邀请 → 激活 → 验证允许/拒绝矩阵 → 修改角色撤销 Session → 重新登录 → logout → 旧 Session 401。补充 concurrent last-system-admin、一次性 token只出现于成功 response、日志不含测试 secrets 的断言。

```bash
cd backend && go test -race -timeout=20m ./tests/integration -run 'TestAdminIdentityEndToEnd|TestAdminIdentitySecurity'
```

预期：真实 HTTP 和 PostgreSQL 流程 GREEN。

- [ ] **步骤 7：编写运行手册和故障恢复边界**

`docs/runbooks/admin-iam.md` 记录 migration、Secret、`adminctl bootstrap`、登录验证、邀请/重置线下交付、Session 撤销、权限目录漂移、对账告警、key 轮换和回滚。明确 bootstrap 不能重复、不能从 CLI/env 输入初始密码、不能直接 SQL 绕过最后系统管理员保护；更新文档索引。

- [ ] **步骤 8：执行集中质量门与安全审查**

```bash
make api-check
make sqlc-check
make check-no-foreign-keys
make db-test
make backend-check
docker run --rm -v "$PWD/deploy/nginx:/etc/nginx/conf.d:ro" nginx:stable-alpine nginx -t
git diff --check
git status --short
```

预期：全部退出 0；提交前只包含本 effort 文件。按 `superpowers:requesting-code-review` 对 Standards 与获批设计逐项复核；修复 finding 后重新执行相关 focused tests 与全量门。

- [ ] **步骤 9：提交、封存并交付分支**

实现提交后生成 immutable result，记录端到端、全量 gates、权限启动校验和 secrets 扫描证据；`validate_trace --check-git` 通过后单独 close commit。最后按 `superpowers:finishing-a-development-branch` 选择合并/推送，不在未获授权时自行改变远端。

## 完成定义

- Admin API 启动不再使用双层 deny-all，匿名和受保护 operation 完全由 OpenAPI security 与真实 HTTP security 决定。
- 管理员可通过 `adminctl bootstrap` 建立首个系统管理员，经 HTTP 登录获得 PostgreSQL Session/CSRF，并按代码权限目录与数据角色授权。
- 系统管理员能创建角色、分配 assignable 权限、邀请管理员和分配多角色；`system_only` 与最后系统管理员不变量在并发下成立。
- 密码、Session、CSRF、邀请/重置 token 不落日志/审计/客户端持久化；Cookie/Origin/CSRF/限流策略有自动化证据。
- migration up/down/up、无外键、契约生成、sqlc、race、完整 backend gate、端到端和 trace 全部通过。
- 本期仍不包含 Admin 身份页面、普通用户身份、OAuth、MFA、邮件投递、Redis、JWT 或数据库外键。
