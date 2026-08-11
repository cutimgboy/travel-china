# 构建 Web POI 首期纵向切片

Status: claimed

Type: feature

Blocked by: none

## 目标

以专用公开读模型和深 Web POI Module，交付 13 语种路由下可真实读取已发布内容的 POI 列表与详情。

## 范围

- 补深 Public POI 契约、Go 公开读取和生成客户端。
- 建立 Web locale、Canonical POI URL、Shell、列表和详情。
- 正式 HTTP Adapter、测试内存 Adapter、页面状态、SEO 与时间型缓存。
- 集中完成自动化、两张视觉基线和真实公开读取 Smoke。

不实现城市、首页、搜索、地图、币种、身份、收藏、咨询、分享、交易或旧原型运行时代码。

## 验收

- 正式页面只读取已发布 POI，并能展示本地化名称、城市、公开媒体和六类类型字段。
- 13 种 locale、`slug-uuid` Canonical、筛选/游标 URL、404 和错误状态具有自动化覆盖。
- 生产路径不包含 fixture、对象存储内部键、直接数据库访问或未实现能力的虚假入口。
- 契约、Go、Web、构建、可访问性、视觉和真实读取 Smoke 的集中质量门通过。

## Comments

- 2026-08-11：用户确认立即启动 Web，但限制为 POI 首期纵向切片，不全面铺开其他页面。
- 2026-08-11：用户确认列表使用 `/{locale}/pois`，详情使用 `/{locale}/pois/{slug}-{uuid}`；中文路由 `zh-CN` 映射 Public API `zh`。
- 2026-08-11：用户确认契约优先方案；公开媒体、城市摘要和错误归一化留在公开读模型与 Adapter seam，不散落到页面。
