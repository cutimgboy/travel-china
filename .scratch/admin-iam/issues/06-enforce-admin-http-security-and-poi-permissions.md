# 执行 Admin HTTP 安全与 POI 细权限

Status: ready-for-agent

Type: feature

Blocked by: 05

## 目标

把真实 Session authenticator 接入 Admin Router，实现 Cookie/Host/Origin/Fetch Metadata/CSRF，并把现有 POI 两级授权改为四个代码权限。

## 范围

- 实现 Admin Principal context、环境化 Cookie、CSRF HMAC、Host/Origin/Referer、Fetch Metadata、认证 JSON Content-Type 和 16 KiB body policy。
- 用真实认证/会话 strict handler 替换 auth fallback，支持 login/session/list/revoke/logout/change-password/activate/reset。
- 区分 401 无 Session 与 403 缺权限，保持统一安全错误且清除失效 Cookie。
- 将 POI read/write/publish/import operation 映射到四个稳定 permission code，并只从 Principal 投影 `poi.Actor`。

不实现管理员/角色管理 handler，不修改生产 API bootstrap，不实现 Admin 页面。

## 验收

- Cookie 环境矩阵、CSRF、Host/Origin/Referer/Fetch Metadata、认证 Content-Type/body cap 和匿名 POST policy 的表驱动测试通过。
- 登录/当前 Session/撤销/退出/改密/激活/重置的 strict HTTP 契约和 Cookie 行为通过。
- POI 每个 operation 缺权限返回 403 且不调用 Application；缺 Session 返回 401，伪造 Header 无效。
- race、api-check、diff 和 trace 验证通过，management fallback仍为 `IDENTITY_UNAVAILABLE`。

## Comments

- `Origin` 缺失时才允许精确 `Referer` 回退；`null`、cross-site 和不可信 same-site unsafe 请求必须拒绝。
- 当前 CSRF token 绑定原始 Session token，但只在 response body 暴露，不写 Cookie或数据库。

## Answer

待实现、验证并封存后填写。
