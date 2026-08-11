# Web POI 首期纵向切片规格

## 问题

`apps/web` 已有可构建的 Next.js 骨架、组件库和城市视觉验证切片，但生产路径仍读取 fixture。现有 Public POI 契约可读取已发布 POI，却缺少适合公开页面的城市摘要、可交付媒体、Canonical URL 与完整 locale seam，无法直接完成生产级 POI 列表和详情。

## 目标

以一个聚焦纵向切片交付 Web Shell、13 种 locale 路由、POI 列表和 POI 详情，并补深公开 POI 读模型，使页面只通过正式生成客户端读取已发布内容。

## 范围

- 专用 Public POI Summary/Detail 读模型、城市摘要和可交付媒体描述。
- 最小 `city_translations` 数据结构，以及只用于测试和开发联调的 13 语种合成种子。
- `/{locale}/pois` 与 `/{locale}/pois/{slug}-{uuid}` 正式路由。
- 13 种 Web locale 与 Public API locale 的显式映射。
- POI 列表、详情、SEO Metadata、Canonical、分页/筛选 URL 和完整页面状态。
- 深 `features/poi` Module、正式 HTTP Adapter 和仅供测试使用的内存 Adapter。
- TDD、契约/Go/前端测试、两张视觉基线和最终真实读取 Smoke。

## 非目标

- 城市正式页面、首页推荐、全局搜索、地图、币种换算、账户、收藏、咨询或分享。
- Admin POI、Worker 导入、媒体上传/转码或发布事件缓存失效消费者。
- 真实库存、购买、支付、评论、返现承诺或其他 V1.1/V2 能力。
- 旧 React/Vite/HTML 原型运行时代码或生产 fixture。
- 城市 CRUD、城市发布工作流、城市页面，以及等待中的真实爬虫内容本身。

## 约束

- OpenAPI 是 HTTP Interface 的唯一来源；先改契约，再生成 Go/TypeScript，再实现。
- 公开读取只返回已发布快照，不向 Web 暴露草稿、全部翻译或对象存储内部键。
- POI 六类主类型固定；酒店和交通枢纽不得进入 POI 页面模型。
- UUID 负责稳定定位；slug 只负责可读性，过期 slug 必须重定向到当前 Canonical URL。
- 正式 Adapter 与测试 Adapter 通过同一个 POI Module Interface；测试数据不得进入生产路径。
- 真实爬虫内容未到不阻塞契约和页面开发；合成数据只能通过测试 Adapter、开发种子或测试夹具提供，生产失败不得回退到它们。
- 当前活跃 Admin/Worker worktree 不作为实现基线，也不在其中并发修改。

## 验收

- 13 个 locale 均可进入 POI 列表和详情；`zh-CN` 正确映射为 Public API 的 `zh`。
- 列表和详情只消费专用公开读模型，能展示城市摘要、已解析媒体和本地化内容。
- 列表覆盖类型/城市/菜系/设施/地理/游标 Query 的合法映射及 Loading/Empty/Error。
- 详情覆盖 Canonical、404、媒体缺失、营业信息和六类专属字段的条件展示。
- 生产路径无 fixture、无直接数据库/对象存储访问、无自行拼接媒体内部键。
- migration/SQLC、Go 读模型、OpenAPI 双端生成与 Web Adapter 的自动化检查共同证明数据库到页面的映射链对齐。
- 契约生成、Go 测试、Web 测试、类型、lint、构建、可访问性、视觉基线和纵向 Smoke 全部通过。
