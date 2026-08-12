# Admin IAM 与可管理 RBAC 设计

状态：设计已确认，等待书面复核

日期：2026-08-12

## 1. 背景

Travel China 已经具备 POI Admin OpenAPI、Go handler、PostgreSQL 内容写入和审计基础，但生产 API 仍在 OpenAPI Router 和业务 handler 两层使用 deny-all。测试可以注入 allow-all，生产管理员则无法登录，也不能执行任何后台用例。

稳定产品需求原先把 V1 后台简化为“普通管理员”和“系统管理员”两个固定角色。最新用户决定改为标准 RBAC：管理员账号、角色、权限彼此独立；系统管理员可以创建角色、把后端已注册权限分配给角色，再把一个或多个角色分配给管理员账号。两个内置角色继续提供 V1 默认权限基线，但不限制创建自定义角色。

本设计服从以下来源：

- [产品需求](../../product/product-requirements.md)
- [项目启动规格](../../architecture/project-bootstrap.md)
- [系统架构](../../architecture/system-architecture.md)
- [ADR-0001：数据库不使用外键](../../adr/0001-no-database-foreign-keys.md)
- [ADR-0002：代码定义权限、数据定义角色](../../adr/0002-code-defined-permissions-data-defined-roles.md)

安全参数参考 Go 官方 [Argon2 包说明](https://pkg.go.dev/golang.org/x/crypto/argon2)、OWASP [Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)、[Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html) 和 [CSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)。

## 2. 已确认决策

1. 本期只实现管理员身份后端，不实现 Admin 登录、账号或角色管理页面，也不实现游客/注册用户身份。
2. 管理员只支持邮箱和密码登录，不开放注册；OAuth、验证码登录和 MFA 不进入本期。
3. 首个系统管理员由一次性的 `adminctl bootstrap` 命令创建；后续管理员只能由系统管理员创建。
4. 采用 PostgreSQL 服务端不透明 Session，不采用 JWT、Redis Session 或外部身份供应商。
5. Session 30 分钟无活动失效、8 小时绝对失效，不支持“记住我”；单个管理员最多 5 个有效 Session。
6. 管理员账号、角色和权限分离，一个账号可拥有多个角色，有效权限取所有启用角色权限的并集，未授予即拒绝。
7. 权限码及其可委派属性由后端代码和 migration 注册；系统管理员不能创建后端不认识的权限码。
8. 角色由系统管理员创建、编辑、启用和停用；角色不硬删除。
9. 受保护的系统管理员角色不能编辑、停用或删除，并隐式拥有全部当前和未来有效权限。
10. 内置普通管理员角色是默认业务权限模板，可以调整权限，但不能停用或删除；自定义角色可以启停。
11. 新管理员使用一次性邀请令牌自行设置密码；密码重置由系统管理员发起，V1 通过线下安全渠道交付令牌。
12. 角色权限、角色状态或账号角色变化时，受影响管理员的现有 Session 全部撤销。
13. 所有业务 schema 坚持无数据库外键；关系完整性由事务校验、删除保护、索引、Worker 对账和测试保证。

## 3. 范围与非目标

### 3.1 范围

- 管理员账号、邮箱密码凭据、账号状态和安全锁定。
- 权限目录、内置/自定义角色、角色权限和账号角色分配。
- 登录、当前会话、会话列表、单会话退出、全部退出和修改密码。
- 管理员创建、邀请激活、邀请重发、密码重置、启停和角色分配。
- Session Cookie、CSRF、Origin/Host、Fetch Metadata、账号限频和安全事件。
- Admin OpenAPI、Go/TypeScript 生成边界、真实 Principal/Authorizer 和 deny-all 替换。
- `adminctl bootstrap`、PostgreSQL migration、审计扩展、对账和验收设计。

### 3.2 非目标

- 不实现 Admin 前端登录页、角色页或管理员页。
- 不实现游客、注册用户、访客数据合并或普通用户 Session。
- 不实现 OAuth、短信/邮箱验证码登录、MFA、恢复码和邮件自动投递。
- 不实现跨租户、字段级或行级数据范围权限。
- 不允许后台创建任意权限码，也不允许角色名称激活尚未存在的产品能力。
- 不引入 JWT、Redis、独立 Auth 服务、API Gateway、消息代理或数据库外键。

## 4. 领域语言与模块边界

`identity` 是唯一理解管理员凭据、Session、角色和权限的深模块。其他业务模块只接收已经认证和授权的 `AdminPrincipal` 或其精简操作者投影，不读取密码、Session 表或角色关系。

模块提供三个窄接口：

- **认证接口**：登录、解析 Session、查看/撤销会话、修改密码、激活邀请和重置密码。
- **管理接口**：管理管理员账号、角色、角色权限和账号角色。
- **授权接口**：从请求上下文取得 `AdminPrincipal`，校验一个明确权限码，并投影为业务操作者。

HTTP 层拥有 Cookie 写入/清除、来源校验、CSRF Header 和稳定错误映射；PostgreSQL adapter 拥有持久化与事务；密码哈希和令牌编解码是 identity 内部 seam。业务 handler 不解析 Cookie，也不把 HTTP Header 当成管理员身份。

## 5. RBAC 模型

### 5.1 权限

权限是后端用例可以执行的最小稳定动作，以 `module.resource.action` 命名。初始 IAM/POI 切片使用：

- `content.poi.read`
- `content.poi.write`
- `content.poi.publish`
- `content.poi.import`
- `identity.admin.read`
- `identity.admin.manage`
- `identity.rbac.read`
- `identity.rbac.manage`

后续模块在实际提供受保护用例时通过代码注册并由 migration 同步权限目录，例如 `platform.config.manage`。权限不能通过 Admin API 新建、改名或停用；移除权限使用显式 retirement migration，运行时忽略已退役权限但保留历史审计。

每个权限还带有代码定义的委派策略：

- `assignable`：系统管理员可以把它分配给普通内置角色或自定义角色。
- `system_only`：只由受保护系统管理员角色隐式拥有，不能写入其他角色的权限关系。

`identity.admin.*` 和 `identity.rbac.*` 为 `system_only`，防止自定义角色获得角色管理能力后给自己提权。业务内容权限默认为 `assignable`。未来权限必须在代码评审中明确委派策略。

### 5.2 角色

角色是可命名的权限集合，不是管理员账号的类型字段。角色有稳定 UUID、不可变 code、显示名、说明、种类、状态和乐观锁版本。

系统初始化两个内置角色：

- `system_administrator`：受保护、始终启用，隐式拥有所有有效权限；不维护 `role_permissions` 行。
- `default_administrator`：受保护、始终启用，初始拥有四项 POI 权限；系统管理员可以调整其可委派权限，但不能停用、删除或改变稳定 code。

自定义角色可以创建、改名、修改说明、整体替换可委派权限、启用和停用。角色不硬删除；停用后既有分配关系保留但不产生有效权限。

### 5.3 账号角色与有效权限

一个管理员账号可以同时拥有零个或多个角色；零角色账号允许登录但没有后台业务权限，所有授权默认拒绝。有效权限是所有启用角色的有效、可用权限并集。只要账号持有启用的系统管理员角色，授权器直接使用当前代码注册表中的全部有效权限。

Session 不保存权限声明。每次后台请求通过一次受控数据库查询读取 Session、账号状态、`auth_version`、有效角色和权限，因此：

- 新增代码权限后，已登录系统管理员立即拥有该权限。
- 自定义角色不会自动获得新权限。
- 角色停用、角色权限或账号角色变更与 Session 撤销在同一事务完成。
- 数据库中的非法 `system_only` 角色关系即使因人工误写出现，也不会产生有效权限，并由对账任务告警。

### 5.4 系统管理员不变量

系统中必须始终至少有一个启用账号持有系统管理员角色。以下操作共享固定 PostgreSQL advisory transaction lock，并在持锁事务中重新检查不变量：

- bootstrap 首个系统管理员。
- 分配或移除系统管理员角色。
- 停用、启用或匿名化系统管理员账号。

不能移除自己最后一个系统管理员角色，也不能停用最后一个有效系统管理员账号。并发请求不能各自观察到“还有另一个系统管理员”后同时删除最后两个持有人。

## 6. 数据模型

新增 `identity` schema 和以下表，全部不使用数据库外键或级联删除。

### 6.1 `identity.admin_accounts`

- `id uuid` 主键。
- `email text` 和 `email_normalized text`；规范值使用小写，唯一索引只作用于未匿名化账号。
- `display_name text`、`locale text`、`note text`。
- `status text`：`invited`、`active`、`disabled`、`anonymized`。
- `auth_version bigint`：凭据、状态或授权发生安全变化时递增。
- `failed_login_count`、`failed_window_started_at`、`locked_until`：账号级登录限频；`locked` 是由时间字段派生的安全状态，不覆盖运营停用状态。
- `version bigint`：管理员管理的乐观锁。
- 创建、激活、最后登录、停用、匿名化和更新的时间与操作者 ID。

管理员账号不硬删除。匿名化会移除可识别邮箱和显示资料、撤销全部 Session 和令牌，但保留稳定 ID 供审计引用。

### 6.2 `identity.admin_password_credentials`

- `id uuid` 主键、`admin_id uuid` 唯一索引。
- `password_hash text`，使用带版本与参数的 PHC 字符串。
- `password_changed_at`、`created_at`、`updated_at`。

账号与密码凭据分表，为未来 OAuth/MFA 凭据保留 seam；V1 每个已激活账号最多一条密码凭据。

### 6.3 `identity.permissions`

- `code text` 主键、`module text`、`description text`。
- `delegation_policy text`：`assignable` 或 `system_only`。
- `status text`：`active` 或 `retired`。
- `introduced_at`、`retired_at`。

表由 migration 与代码注册表同步，Admin API 只读。API 启动时验证代码注册表和数据库有效权限集合一致，不一致时拒绝启动，避免滚动部署期间产生未知授权语义。

### 6.4 `identity.roles`

- `id uuid` 主键、`code text` 唯一且创建后不可变。
- `display_name text`、`description text`。
- `kind text`：`system_administrator`、`default_administrator` 或 `custom`。
- `status text`：`active` 或 `disabled`。
- `protected boolean`、`version bigint`。
- 创建、更新和停用时间与操作者 ID。

数据库唯一约束保证系统管理员和默认管理员 kind 各最多一个；应用事务保证两者始终存在且符合保护规则。

### 6.5 `identity.role_permissions`

- `role_id uuid`、`permission_code text` 组成唯一关系。
- `granted_by_id`、`granted_at`。
- 按角色和权限分别建立索引。

写入前在同一事务验证角色有效、权限存在且为 `assignable`。系统管理员角色不能写入关系行。

### 6.6 `identity.admin_role_assignments`

- `admin_id uuid`、`role_id uuid` 组成唯一关系。
- `assigned_by_id`、`assigned_at`。
- 按账号和角色分别建立索引。

整体替换分配时锁定目标账号和涉及角色、验证引用与系统管理员不变量，再递增账号版本和 `auth_version`、撤销 Session、写安全事件和审计。

### 6.7 `identity.admin_sessions`

- `id uuid` 主键、`admin_id uuid`。
- `token_digest bytea`，32 字节且唯一；原始令牌不落库。
- `issued_auth_version bigint`。
- `created_at`、`last_seen_at`、`idle_expires_at`、`absolute_expires_at`。
- `last_ip inet`、长度受限的 `user_agent text`。
- `revoked_at`、`revoked_reason`、`revoked_by_id`。

有效 Session 使用账号、撤销与过期条件的部分索引；每个请求至多每 5 分钟推进一次 `last_seen_at` 和空闲期限，降低写放大，空闲失效精度允许最多 5 分钟保守误差。

### 6.8 `identity.admin_one_time_tokens`

- `id uuid` 主键、`admin_id uuid`。
- `purpose text`：`activation` 或 `password_reset`。
- `token_digest bytea`，只保存摘要。
- `idempotency_digest bytea`，约束同一签发者、用途和幂等键只产生一个有效结果。
- `issued_by_id`、`issued_at`、`expires_at`、`used_at`、`revoked_at`。

令牌格式包含随机 token ID 和由独立部署密钥生成的高强度 MAC。数据库只保存验证摘要；在相同幂等请求重放时，服务端可根据不可变 token ID 与幂等上下文重新生成同一个短时令牌，不保存明文或可逆密文。签发新令牌会撤销同账号同用途的旧令牌。

### 6.9 `identity.security_events`

- 稳定事件种类、发生时间、结果与内部原因码。
- 可空的目标管理员、操作者管理员、Session 和请求 ID。
- 客户端 IP、受限 User-Agent 和经过白名单过滤的 JSON metadata。
- 不存在账号的登录失败使用部署密钥 HMAC 后的邮箱指纹，不保存原始邮箱。

安全事件不可由 Admin API 修改或删除。密码、原始 Session、CSRF、邀请令牌、重置令牌和哈希输入不得进入 metadata。

## 7. 密码与凭据安全

### 7.1 密码策略

- 密码长度为 15–128 个 Unicode code point，UTF-8 编码不超过 512 字节。
- 允许空格和所有可打印 Unicode，不强制大小写、数字或符号组合。
- 不对密码做 Unicode 规范化或静默 trim；用户输入的字节序列必须原样参与哈希。
- 拒绝与规范化邮箱完全相同的密码。
- 密码和确认密码只存在于当前请求内存，不进入日志、错误详情、审计或 trace。

### 7.2 Argon2id

- `memory = 64 MiB`
- `iterations = 3`
- `parallelism = 1`
- `salt = 16 random bytes`
- `derived key = 32 bytes`

PHC 字符串保存算法版本、参数、salt 和派生值。验证使用 constant-time compare；登录发现旧参数弱于当前参数时，在认证成功事务中重新哈希。API 实例使用有界 Argon2 semaphore，默认最多同时执行 2 个密码哈希，防止认证请求耗尽内存。

不存在邮箱、停用账号和已匿名化账号也执行同参数虚拟哈希，然后统一返回 `INVALID_CREDENTIALS`，不泄漏账号存在性。

## 8. Session 与 Cookie

登录成功生成 32 字节 CSPRNG Session Token，以无填充 base64url 放入 Cookie；数据库只保存 SHA-256 摘要。登录永远创建新 Session，不接受客户端提供的既有 Session ID，防止 Session fixation。

Session 规则：

- 30 分钟空闲失效。
- 创建后 8 小时绝对失效。
- 浏览器关闭即丢失，不设置持久化 `Expires` 或 `Max-Age`。
- 每个管理员最多 5 个有效 Session；创建第 6 个时在同一事务撤销最早活动的会话。
- 修改密码、密码重置、账号停用/匿名化、角色权限/状态或账号角色变化撤销所有相关 Session。
- Session 的 `issued_auth_version` 与账号当前版本不一致时立即无效。

生产 Cookie：

```text
__Host-travel_china_admin_session=<opaque>; Path=/; Secure; HttpOnly; SameSite=Strict
```

不设置 `Domain`。`development/test` 的本地 HTTP 唯一例外是使用 `travel_china_admin_session` 且不带 `Secure`；staging/production 的 `ADMIN_PUBLIC_ORIGIN` 不是 HTTPS 或不能启用 `__Host-` Cookie 时拒绝启动。

## 9. CSRF 与请求来源

`ADMIN_PUBLIC_ORIGIN` 是每个部署环境显式配置的完整可信来源。所有 Admin 请求验证目标 Host；所有非安全方法验证 `Origin`，缺失时才回退精确 `Referer` 来源；二者都缺失或为 `null` 时拒绝。`Sec-Fetch-Site: cross-site` 和不受信任的 `same-site` 非安全请求直接拒绝。

已认证的 `POST`、`PUT`、`PATCH` 和 `DELETE` 还必须携带 `X-CSRF-Token`。Token 使用独立 `ADMIN_CSRF_HMAC_KEY` 与当前原始 Session Token、协议版本绑定生成；不落库、不进 Cookie、不进日志。登录响应和 `GET /auth/session` 返回 Token，Admin 前端只保存在内存，并可在页面恢复时重新获取。

登录、邀请激活和密码重置没有既有 Session，显式免除 CSRF Token，但仍执行严格 Origin/Host、Fetch Metadata、JSON Content-Type、请求体大小和认证限流。

## 10. 登录限流与锁定

- Nginx 负责 IP 级粗粒度认证限流。
- Go/PostgreSQL 负责账号级全局计数，不依赖单进程内存或 Redis。
- 同一账号在滚动 15 分钟窗口内连续失败 5 次，设置 `locked_until = now + 15 minutes`。
- 成功登录清零失败窗口；改密或重置密码也清零。
- 锁定、不存在、停用、匿名化和密码错误统一返回 `401 INVALID_CREDENTIALS`。
- 锁定和频繁失败写安全事件；公开指标只按结果与原因类别聚合，不把邮箱或管理员 ID 放入指标 label。

账号锁定不是系统管理员停用。锁定到期自动允许重试，停用必须由系统管理员显式启用。

## 11. HTTP 与 OpenAPI 契约

所有端点继续位于 `contracts/openapi/admin-v1.yaml`，由 OpenAPI 生成 Go server 类型和 TypeScript Client。全局仍声明管理员 Session；匿名操作显式使用 `security: []`。

### 11.1 认证与会话

- `POST /api/admin/v1/auth/login`：匿名；邮箱密码登录，成功设置 Cookie并返回当前会话视图。
- `POST /api/admin/v1/auth/activate`：匿名；消费邀请令牌并设置密码。
- `POST /api/admin/v1/auth/reset-password`：匿名；消费重置令牌并设置密码。
- `GET /api/admin/v1/auth/session`：当前管理员、角色、有效权限、空闲/绝对到期和 CSRF Token。
- `GET /api/admin/v1/auth/sessions`：查看自己的有效 Session，标识当前会话。
- `DELETE /api/admin/v1/auth/sessions/{sessionId}`：撤销自己的指定 Session；撤销当前会话时清除 Cookie。
- `DELETE /api/admin/v1/auth/sessions`：撤销自己的全部 Session并清除 Cookie。
- `POST /api/admin/v1/auth/change-password`：验证当前密码后修改并撤销全部 Session。

### 11.2 管理员管理

- `GET/POST /api/admin/v1/admins`
- `GET/PUT /api/admin/v1/admins/{adminId}`
- `PUT /api/admin/v1/admins/{adminId}/roles`
- `POST /api/admin/v1/admins/{adminId}/disable`
- `POST /api/admin/v1/admins/{adminId}/enable`
- `POST /api/admin/v1/admins/{adminId}/invitation`
- `POST /api/admin/v1/admins/{adminId}/password-reset`

创建管理员返回账号和只显示一次的激活令牌；重发邀请会撤销旧激活令牌。密码重置响应同样只显示一次令牌。Token 不能出现在 URL query、重定向、访问日志或 Referer 中。

### 11.3 角色与权限

- `GET /api/admin/v1/permissions`
- `GET/POST /api/admin/v1/roles`
- `GET/PUT /api/admin/v1/roles/{roleId}`
- `PUT /api/admin/v1/roles/{roleId}/permissions`
- `POST /api/admin/v1/roles/{roleId}/disable`
- `POST /api/admin/v1/roles/{roleId}/enable`

权限列表返回 code、说明、状态和是否可委派。角色写入只能选择当前 `assignable` 权限；未知、退役或 `system_only` 权限返回字段级错误。

### 11.4 并发与幂等

- 角色、管理员资料、账号状态和账号角色替换都携带当前 `version`，冲突返回 `409 VERSION_CONFLICT`。
- 所有管理写入携带 `Idempotency-Key`。
- 邀请和重置令牌使用用途、签发者、目标账号与幂等键组成稳定签发上下文；相同请求重放返回同一个未过期结果。
- 令牌已经消费、撤销或过期后重放不会生成新令牌；必须显式发起新的签发操作。

## 12. Principal、鉴权与现有 POI 接入

认证成功后，请求上下文包含：

```text
AdminPrincipal
  adminId
  displayName
  sessionId
  authVersion
  roleIds[]
  roleCodes[]
  permissions[]
```

Principal 不包含邮箱、密码哈希、Session Token 或 CSRF Token。角色和权限集合使用稳定排序，便于审计和测试。

Admin Router 的安全层按 OpenAPI operation security 判断匿名或认证要求，替换当前全局无条件 deny-all。业务 handler 的 authorizer 从 context 读取 Principal，并按具体权限码授权；认证与授权是两个独立检查：

- 无有效 Session 返回 `401`。
- 有 Session 但缺少用例权限返回 `403`。

现有 POI 权限映射：

- 列表、详情、字典和状态日志：`content.poi.read`
- 创建、更新、翻译、媒体、设施和软删除：`content.poi.write`
- 发布和下线：`content.poi.publish`
- 导入创建、查看和复核：`content.poi.import`

POI handler 仍接收 `poi.Actor`，由 identity adapter 从 Principal 投影 ID 和显示名。不得继续使用 Header 假身份、allow-all 或从请求体接收操作者信息。

## 13. 管理员生命周期

### 13.1 Bootstrap

`backend/cmd/adminctl bootstrap` 连接数据库后取得系统管理员不变量 advisory lock，只在不存在任何管理员账号时执行。命令从 TTY 交互读取邮箱、显示名和两次密码，不接受命令行密码参数，也不从环境变量读取初始密码。

事务验证内置角色和权限注册表，创建 active 账号、Argon2id 凭据、系统管理员角色分配、安全事件和审计。并发或重复执行安全失败，不修改已有账号。

### 13.2 邀请

系统管理员创建账号时写入 `invited` 状态和初始角色集合，签发 30 分钟一次性激活令牌。被邀请人通过匿名激活端点设置自己的密码，成功后账号原子转为 `active`、消费令牌、递增版本并写安全事件。

系统管理员不知道他人的初始密码。激活令牌丢失或过期时，重发操作撤销旧令牌并生成新令牌；停用 invited 账号会撤销所有激活令牌。

### 13.3 密码重置

系统管理员只能为 active 账号签发 30 分钟一次性重置令牌，不能设置或查看新密码。消费成功时替换密码哈希、递增 `auth_version`、撤销全部 Session和同用途令牌、清零失败锁定并写安全事件。

### 13.4 停用、启用与匿名化

停用立即撤销 Session 和令牌并阻止登录；启用不会恢复旧 Session、旧令牌或旧锁定。匿名化只在明确保留期流程中执行，不属于首期 Admin API 的普通删除操作。系统管理员不变量在状态事务中重新校验。

## 14. 错误与安全响应

稳定错误至少包括：

- `INVALID_CREDENTIALS`：登录失败统一语义。
- `SESSION_INVALID`：Session 缺失、过期、撤销或版本失效，并清除 Cookie。
- `PERMISSION_DENIED`：已认证但缺少权限。
- `REQUEST_ORIGIN_REJECTED`：Host、Origin、Referer、Fetch Metadata 或 CSRF 校验失败；内部日志保存精确原因，外部不区分。
- `ONE_TIME_TOKEN_INVALID`：邀请/重置令牌错误、过期、撤销或已使用的统一语义。
- `PASSWORD_POLICY_VIOLATION`：密码字段错误。
- `ADMIN_EMAIL_EXISTS`：规范化邮箱冲突。
- `ROLE_PERMISSION_INVALID`：未知、退役或不可委派权限。
- `ROLE_PROTECTED`：尝试修改受保护角色的不允许属性。
- `LAST_SYSTEM_ADMIN_REQUIRED`：操作会破坏最后一个系统管理员不变量。
- `VERSION_CONFLICT`：乐观锁冲突。

客户端响应不得包含 SQL、堆栈、账号存在性、密码哈希、原始 Token 或内部锁定原因。

## 15. 审计、安全事件与可观测性

identity 安全事件记录认证和凭据安全事实；`platform.audit_log` 记录管理员对业务或权限对象的访问和变更。两者职责不互相替代。

本期同步扩展通用审计以支持：

- actor、Session、当时角色 code 快照、请求 ID、IP、User-Agent。
- 模块、动作、结果、失败码、可空对象 ID。
- 写操作的必要 before/after 快照。
- 列表和详情读取的受限查询摘要；不记录密码、Token 或敏感明文筛选值。

登录成功/失败、锁定、退出、会话撤销、改密、邀请、激活、重置、账号启停、角色/权限变化和授权拒绝写安全事件。管理员、角色和权限的所有后台读取与写入写不可变审计；系统管理员同样不能修改或删除审计。

指标包括认证请求结果、认证延迟、Argon2 排队、活跃 Session、Session 撤销和权限拒绝。指标 label 不包含邮箱、管理员 ID、Session ID、角色名称或权限任意值；权限拒绝只使用受控权限 code。

## 16. 无外键完整性协议

每一条关系同时具备：

- 写事务中的存在、状态、种类和保护规则校验。
- 访问路径索引和唯一约束。
- 被引用对象停用/匿名化前的依赖扫描与显式处理。
- Worker 对凭据、角色权限、账号角色、Session、令牌和系统管理员不变量的周期对账。
- PostgreSQL 集成测试覆盖孤立引用、并发写和回滚。

对账默认只报告并告警，不自动猜测修复授权关系。系统管理员保护、角色权限替换、账号角色替换、Session 撤销、安全事件和审计必须在同一事务完成，任一写入失败则全部回滚。

## 17. 配置与 Secret

新增配置：

- `ADMIN_PUBLIC_ORIGIN`：完整可信 Admin 来源。
- `ADMIN_CSRF_HMAC_KEY`：至少 32 字节、base64 编码的独立 CSRF 密钥。
- `ADMIN_ONE_TIME_TOKEN_HMAC_KEY`：至少 32 字节、base64 编码的一次性令牌签发密钥。
- `ADMIN_SECURITY_FINGERPRINT_KEY`：至少 32 字节、base64 编码的登录主体指纹密钥。
- `ADMIN_PASSWORD_HASH_CONCURRENCY`：每实例 Argon2 并发，默认 2。

生产和 staging 缺少或复用这些用途不同的密钥时拒绝启动。开发环境可以由本地 `.env` 注入，但仓库不保存真实 Secret。密钥轮换必须保留前一把一次性令牌密钥最多 30 分钟；CSRF 密钥轮换会使当前 CSRF Token 失效，但不撤销 Session。

## 18. 测试与验收

### 18.1 单元测试

- 邮箱规范化、密码策略、Argon2id PHC round-trip、参数升级和虚拟哈希。
- Session 空闲/绝对过期、最多 5 会话、`auth_version` 和撤销原因。
- 多角色权限并集、默认拒绝、系统管理员隐式全权限和 `system_only` 防提权。
- 账号、角色、令牌状态机和稳定错误映射。
- CSRF HMAC、constant-time 校验、Origin/Host 和 Cookie 属性。

### 18.2 PostgreSQL 集成测试

- migration `up -> down -> up` 与全库无外键扫描。
- bootstrap 并发只能创建一个首个系统管理员。
- 并发移除/停用也不能破坏最后一个系统管理员不变量。
- 角色权限和账号角色替换的引用校验、乐观锁、Session 撤销和事务回滚。
- 登录失败窗口、锁定、成功清零、Token 单次消费和幂等签发。
- 对账能发现孤立引用和非法 `system_only` 关系且不自动修复。

### 18.3 契约与 HTTP 测试

- OpenAPI 匿名/受保护 operation、Go/TypeScript 确定性生成和无漂移。
- 登录 Cookie、当前会话、退出清 Cookie、401/403、CSRF、Origin、Fetch Metadata 和限流。
- 邀请/重置令牌只在成功响应出现一次，不进入日志或 Location。
- 未知权限、受保护角色、最后系统管理员和版本冲突映射稳定错误。
- POI 各用例使用四个细权限，越权请求不调用业务 Application。

### 18.4 生产装配验收

- API 启动使用真实 identity Session authenticator 和 permission authorizer，移除 deny-all warning、两层 deny-all 和生产 allow-all 可能性。
- 端到端验证 `adminctl bootstrap -> 登录 -> 获取 CSRF -> 读取 POI -> 写 POI -> 发布 -> 退出 -> Session 被拒绝`。
- 配置、migration、生成、Go race、无外键和完整 `make backend-check` 全部通过。
- 日志和指标检查证明没有密码、Session、CSRF、邀请或重置令牌泄漏。

## 19. 实施拆分

书面设计复核后，实施计划按依赖拆成独立、可审查 ticket：

1. 建立 IAM OpenAPI、稳定错误与生成类型。
2. 建立 identity migration、权限注册、领域类型和密码/令牌原语。
3. 实现 PostgreSQL 管理员、Session 与 RBAC Application。
4. 实现 HTTP Cookie、CSRF、来源校验、认证与权限 adapter。
5. 实现管理员/角色管理、`adminctl bootstrap`、审计与对账。
6. 替换生产 deny-all，完成集成、端到端、运行手册与安全验收。

每个 ticket 在修改行为前建立独立 trace，按 TDD 完成，并使用带 `Task-ID` trailer 的提交。Admin 登录和权限管理页面另开前端 effort。

## 20. 被否决的方案

- **账号保存固定角色枚举**：接口简单，但把账号身份与授权策略耦合，无法满足角色组合和权限扩展。
- **后台自由创建权限码**：数据库里会出现后端没有执行点的虚假权限，无法提供真实授权语义。
- **系统管理员通过普通角色权限行获得全权限**：每次新增权限都可能漏配并意外锁死系统管理员；改为受保护角色隐式全权限。
- **JWT + Refresh Token**：立即撤销、角色变化和账号停用仍需服务端状态，增加复杂度却没有 V1 收益。
- **外部身份供应商**：MFA 能力成熟，但引入供应商依赖、回调和额外运维，不符合当前核心身份可自托管方向。
- **Redis Session**：当前 PostgreSQL 足以承担低规模 Admin Session，架构明确要求按容量证据再增加 Redis。
- **由系统管理员替新账号设置密码**：管理员会知道他人初始密码；改为短时邀请令牌由本人设置。
