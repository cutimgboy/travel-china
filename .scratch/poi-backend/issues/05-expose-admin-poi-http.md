# 开放 Admin POI HTTP Interface

Status: claimed

Type: feature

Blocked by: resolved 02, 04, 11, 12, 17, 18

## 目标

用生成的 Admin strict handler Interface 开放 POI 草稿 CRUD、翻译、关系、状态日志和字典读取，并稳定映射领域错误。

## 范围

- Admin Handler Adapter、请求/领域/响应转换和错误映射。
- `AdminAuthorizer` seam 与生产拒绝、测试允许 Adapter。
- 分页、筛选、对象版本、幂等键和 request ID。

不实现真实登录/Session、Admin 页面、发布或采集端点。

## 验收

- Handler 只使用生成请求/响应类型，不重新定义 HTTP DTO。
- 未授权默认拒绝；测试身份只通过显式依赖注入启用。
- 版本冲突、类型锁定、引用错误和字段错误映射为已定义状态码与稳定错误码。
- Admin HTTP 集成测试覆盖创建、更新、读取、列表和软删除。

## Comments

- 2026-08-10：真实 identity 不在本 effort 中，但生产装配不能以开发 Header 绕过授权。
