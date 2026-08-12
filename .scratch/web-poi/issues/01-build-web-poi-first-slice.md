# 构建 Web POI 首期纵向切片

Status: resolved

Type: feature

Blocked by: none

## 目标

以专用公开读模型和深 Web POI Module，交付 13 语种路由下可真实读取已发布内容的 POI 列表与详情。

## 范围

- 补深 Public POI 契约、Go 公开读取和生成客户端。
- 新增最小城市翻译结构和严格限定在测试/开发环境的合成数据，不等待真实爬虫内容。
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
- 2026-08-11：实施计划发现现有数据模型没有城市多语言名称，等待确认是否在本切片新增最小 `city_translations` 支持。
- 2026-08-11：用户确认采用建议方案：现在新增最小城市翻译结构和合成测试/开发数据；真实爬虫内容后续经导入、发布和同一 Public API 接入，Web 不直接适配爬虫数据。

## Answer

已交付 13 locale 下与已确认原型视觉一致的 Web POI 列表和详情。页面通过 `packages/api-client` 的 OpenAPI 生成客户端读取 Go Public API，只展示当前已发布内容，并覆盖六类 POI、城市摘要、公开媒体、Canonical、Metadata、300 秒重验证、完整页面状态和响应式无障碍交互。

真实爬虫数据尚未到达不阻塞当前切片：开发与测试数据严格限于非生产环境；真实数据到达后继续经过 Worker 导入、发布和同一 Public API，无需改 Web 协议或直连数据库。

契约、Go race/build、数据库迁移、前端格式/lint/type/test/build、31 项边界检查、两张视觉基线、1024px 操作性及真实 Go/PostGIS 发布—下线 Smoke 全部通过。最终整体审查为 0 Critical、0 Important、0 Minor；评分因缺少可靠来源而按已确认约束不展示。
