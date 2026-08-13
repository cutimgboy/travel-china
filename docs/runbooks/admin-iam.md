# Admin IAM 运行手册

## 部署顺序

先备份并执行兼容性 migration，再部署 API/Worker，最后运行健康检查和登录 smoke test。API 启动会精确比较代码权限目录、数据库 active 权限和两个受保护内置角色；目录、说明、委派策略、状态、稳定 ID/code/kind、系统角色权限行或默认角色非法权限有任何漂移都会拒绝启动。Worker 的只报告 `identity.reconcile` 不依赖 Admin Secret。

## Secret 与来源

分别运行 `openssl rand -base64 32` 生成 CSRF、一次性令牌和身份指纹三把不同的密钥；不要把输出写进终端记录、工单或仓库。production/staging 的 `ADMIN_PUBLIC_ORIGIN` 必须是精确 HTTPS origin；Cookie 使用带 `Secure` 的 `__Host-travel_china_admin_session`。development/test 只允许 localhost/loopback：HTTPS 同样使用带 `Secure` 的 `__Host-` Cookie，只有本地 HTTP 使用不带 `Secure` 的 `travel_china_admin_session`。本地从 HTTP 切换到 HTTPS 后，应先清除旧的本地 Cookie；不得用 HTTP origin 验证 HTTPS Cookie。Argon2 并发默认 2，并按实例内存谨慎调整。

CSRF key 轮换会立即使现有 CSRF token 失效，但不会撤销 Session。指纹 key 轮换改变不存在账号登录事件的不可逆聚合值。一次性令牌轮换时先计算一个不超过当前 UTC 时间 30 分钟的绝对截止时间，以 RFC3339 `Z` 格式同时完整配置 `ADMIN_ONE_TIME_TOKEN_PREVIOUS_KEY`、`ADMIN_ONE_TIME_TOKEN_PREVIOUS_VERSION` 和 `ADMIN_ONE_TIME_TOKEN_PREVIOUS_ACCEPT_UNTIL`，再部署新的 current key/version。该截止时间不会因 API 重启而顺延；到点后 previous key 会立即失效，应移除 previous 三项。Session/管理 cursor key 由 CSRF master 派生，不另设第四把部署 Secret。

## 首个系统管理员

在 migration 完成后，通过真实 TTY 运行 `ADMINCTL_DATABASE_URL=... go run ./cmd/adminctl bootstrap`。命令交互读取邮箱、显示名和两次隐藏密码。bootstrap 只能成功一次；初始密码不能通过 argv、环境变量、管道或文件输入。不要用直接 SQL 绕过最后系统管理员保护。

登录时确认精确 Host/Origin、JSON Content-Type、Session Cookie 和内存中的 CSRF。所有 unsafe 请求同时携带 `X-CSRF-Token`。邀请和密码重置仅由成功 JSON 响应显示一次 bearer，运维通过独立线下安全渠道交付，禁止放进 URL、重定向、日志或邮件自动化。

## 撤销、对账与限流

管理员停用、改密、账号角色、角色状态或角色权限变化会在同一事务撤销受影响 Session。必要时使用“撤销全部会话”；旧 Cookie 应返回 401 并被清除。Nginx 共享 IP zone 只粗粒度限制 login、activate、reset-password 三条精确路径并返回 429，普通 Admin 和公开路由不受该 limiter 影响。

每小时 reconciliation 只报告孤立凭据、关系、Session、token、管理员/角色 actor、身份安全事件、身份管理幂等记录、身份审计引用、非法 `system_only`、内置角色/active 权限目录漂移和零有效系统管理员；它不会自动修复。同一来源行即使有多个坏引用也只计一次。retired 权限是保留历史，不与代码中的 active 目录比较；必需权限被退役、active 字段漂移或数据库多出 active 权限才报告目录漂移。收到 finding 后先停止管理写入、核对 migration/应用版本和审计，再按单独评审的修复方案处理。

## 回滚边界

优先回退应用并前向修复数据库。一次性 key 在 30 分钟 previous 窗口内支持平滑回滚；CSRF/fingerprint 回滚有上述失效/聚合影响。migration Down 在身份审计行无法无损表示时会有意拒绝，不能强制删除审计。任何时候都不能直接 SQL 删除或降级最后一个有效系统管理员。
