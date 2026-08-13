# 建立 Admin IAM 契约与默认拒绝传输 seam

Status: resolved

Type: api

Blocked by: 02

## 目标

把获批设计中的认证、会话、管理员、权限和角色端点加入 Admin OpenAPI，并建立能够承载匿名认证 operation、同时让所有受保护 operation 保持默认拒绝的可编译 transport seam。

## 范围

- 补齐 IAM OpenAPI paths、schemas、headers、security、错误和生成 Go/TypeScript 类型。
- 把 Router 从全局无条件鉴权改为按 operation effective security 调用 `AdminSecurity`。
- 把新增 strict methods 分类为认证/会话与管理两个 handler interface；未注入真实 Application 时稳定返回 `503 IDENTITY_UNAVAILABLE`。
- 保持现有 POI/import 行为、请求验证、body cap、未知 route/method 和默认拒绝测试。

不创建 identity schema，不实现真实登录/Session/RBAC，不修改生产 deny-all 装配，不实现 Admin 页面。

## 验收

- OpenAPI 与获批设计第 11 节一致，匿名 operation 只有 login/activate/reset，所有其他 operation 受 `adminSession` 保护。
- oapi-codegen/Orval 确定性生成且 generated strict interface 由组合 Handler 完整实现。
- 匿名 IAM operation 可达 fail-closed handler；受保护 operation 在 nil/deny security 下返回 401，伪造 Header 无效。
- `make api-check`、契约、Router、Admin handler focused tests 和 trace 验证通过。

## Comments

- 过渡态刻意使用 `IDENTITY_UNAVAILABLE` 而不是临时成功或 501；只有 Ticket 06/07 可以逐类替换 fallback。
- Router 必须从同一已验证 OpenAPI document 获取 operation security，禁止维护第二份匿名 path 白名单；nil security 只允许契约明确标记的匿名 operation。

## Answer

已补齐 Admin IAM OpenAPI、生成 Go/TypeScript 契约、分类 503 identity fallback 和按 OpenAPI operation security 的默认拒绝 Router seam。真实身份、Session、CSRF/Origin 与 RBAC 业务仍由后续 ticket 实现。
