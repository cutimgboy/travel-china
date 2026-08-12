# 构建 Admin POI 首期纵向切片

Status: resolved

Type: feature

Blocked by: none

## 目标

以组件库和正式契约建立视觉对齐最新原型的 Admin Shell、POI 列表与 POI 编辑器，并完成草稿、发布、下线、软删除、状态日志及错误处理的首期纵向体验。

## 范围

- 四个内部里程碑：Shell/视觉、POI 列表、POI 编辑器、操作与契约接入。
- 测试内存 Gateway 与正式生成客户端 Gateway 使用相同 Feature Interface。
- 集中补齐 Tabs、Textarea、Checkbox 三个通用组件缺口。
- 三张视觉基线和一条最终纵向 Smoke。
- STEP-007 按用户已批准补充扩展 Admin POI 列表 OpenAPI/Go：服务端关键词、类型字典、设施、稳定排序与排序专用游标，完整筛选 `total`，忽略状态的五项 `overview`，以及权威授权可拒绝操作的 `403` 契约/错误映射。

不实现真实身份体系、采集复核 UI、其他 Admin 业务域或原型运行时代码迁移。

## 验收

- 获批设计中的架构、视觉、数据流、错误状态和测试要求全部满足。
- 所有规定质量门有本轮实际通过证据。
- 最终实现提交保持一个 ticket 的可审查 Git/trace 边界。
- STEP-007 列表契约严格遵守补充语义：`keyword` 去空白后对 ID/翻译名称不区分大小写匹配；`dictionaryId` 只匹配类型适用字典关系；`facilityId` 只匹配现有设施关系；`sortOrder` 升序、`updatedAt` 降序，两者游标不能混用；`translationMissing` 覆盖精确 13 语种的五个发布必需翻译字段。

## Comments

- 2026-08-11：用户选择“视觉等价重建”方案 A；确认契约优先 + 测试内存 Adapter、无假登录、右侧本地草稿预览。
- 2026-08-11：用户要求控制执行边界，不为每个小功能重复完整闭环；本 ticket 统一覆盖四个内部里程碑。
- 2026-08-11：正式 API Adapter 与纵向 Smoke 必须等待 POI 后端分支整合；此前里程碑可基于 Gateway 与测试内存 Adapter 独立推进。
- 2026-08-11：后端整合点 `9fec159` 已提供，准备门确认原契约仍缺列表关键词/字典/设施/排序、服务端 total/overview 和部分 `403`；用户已批准在本 ticket/trace 内以 OpenAPI-first 的最小 Go 增量继续。
- 2026-08-11：STEP-007 已完成 OpenAPI-first 契约补充、Go/SQL 实现与正式 Admin 路由接线；生成漂移、Admin 单测/类型/lint/build、边界和三张视觉基线通过。真实 PostGIS 测试因当前主机缺少 rootless Docker 而保留为条件门，真实身份 Smoke 因未提供显式测试 Session 而跳过；ticket 保持 claimed，等待 STEP-008。
- 2026-08-11：Task 5 复审确认当前人工翻译写入始终为 draft，而 V1 发布要求翻译 approved，且新建流程缺少可用媒体关联；真实 Smoke 即使获得测试身份也无法成功。需要用户确认按 V1 语义把后台人工翻译直接标记为 approved，并补齐媒体 ID 关联、完整创建保存链及窄状态日志/字典契约后继续。
- 2026-08-12：最终 POI 后端已整合并在合并后的 `main` 通过完整 `make backend-check`；人工 Admin 翻译已按 V1 语义直接写为 `approved`。用户明确要求开始，以单一兼容性收尾批次补齐媒体/城市选择、完整创建保存链及状态日志/字典等窄契约，不新增媒体库或城市管理模块。
- 2026-08-12：显式测试 Session fixture、真实 PostGIS 生命周期 Smoke、生成漂移、前后端集中门禁与两轴代码审查全部通过；用户一次性确认三张 1440×900 Admin POI 视觉基线。

## Answer

- 已交付 Admin Shell、POI 列表、六类筛选/统计/分页、列表发布/下线/软删除操作，以及覆盖 13 语种、媒体、设施、状态日志和本地草稿预览的 POI 编辑器。
- 正式页面只通过 `PoiAdminGateway` 与生成客户端访问同源 `/api`，请求使用 `no-store`；Admin 通过 metadata 与 `robots.txt` 禁止索引。
- OpenAPI/Go/PostgreSQL 已补齐编辑器引用、字典适用范围、状态日志和列表筛选/排序/overview 契约；生成漂移、领域、HTTP 与真实 PostGIS 测试通过。
- 测试专用 Cookie Session 仅挂在 loopback fixture，缺失/错误 Cookie 与 Header 冒充均被拒绝，生产 `DenyAllAdminAuthorizer` 未放宽。
- 真实 Smoke 已验证列表读取、创建草稿、发布 422 字段错误、补齐内容、发布、下线与状态日志；完整 Playwright 套件 8/8 通过，三张视觉基线经用户确认。
