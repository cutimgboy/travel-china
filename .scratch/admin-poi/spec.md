# Admin POI 首期实施规格

## 问题

Travel China 已完成 Admin 前端基础组件与静态城市验证切片，并正在完成 POI 后端首条纵向切片，但正式管理后台尚无应用框架、POI 列表、POI 编辑器或契约驱动的数据接入。现有 `city-detail-admin-demo.html` 能提供视觉、交互和静态资产参考，却使用单文件原生 JavaScript、全局 Mock 数据与直接 DOM 拼装，不能成为正式实现基线。

## 目标

建立 Admin 的第一个正式业务纵向切片：以现有 `@travel-china/ui` 为基础，实现与最新原型视觉语言一致的 Admin Shell、POI 列表、POI 编辑器、13 语种、媒体、设施、草稿实时预览、发布/下线/软删除和状态日志，并通过可替换 Gateway 对接生成的 OpenAPI 客户端。

## 范围

- Admin 顶栏、主导航、面包屑、内容画布和紧凑桌面布局。
- 六类 POI 列表、统计、筛选、URL 状态、排序、分页和完整页面状态。
- POI 基础字段、类型专属字段、翻译、媒体、设施和状态日志编辑体验。
- 本地草稿实时预览、未保存离开提示、字段错误定位和版本冲突处理。
- `PoiAdminGateway`、测试内存 Adapter、正式生成客户端 Adapter 和无假登录的 `AdminSession` 边界。
- 组件库中确实缺少的通用 Tabs、Textarea 和 Checkbox，以一个集中批次补齐。
- 三张 Admin Playwright 视觉基线和一条后端可用后的纵向 Smoke。

## 非目标

- 不实现真实管理员登录、Session 或 RBAC；不增加开发 Header 绕过生产授权。
- 不实现城市、酒店、路线、指南、FAQ、咨询、用户、管理员或工作台的真实业务页面。
- 不实现 POI 采集复核 UI；该能力属于后续批次。
- 不复制旧 React/Vite/HTML 原型运行时代码、领域模型、Mock 状态或数据访问。
- 不实现 V1.1 审核、评论、版本回滚或 V2 交易能力。

## 约束

- 设计与验收以 [`Admin POI 首期设计`](../../docs/superpowers/specs/2026-08-11-admin-poi-first-slice-design.md) 为准。
- 架构、领域与产品规则分别服从项目启动规格、系统架构、`CONTEXT.md` 和产品需求。
- 基础控件只从 `@travel-china/ui` 使用；业务组件留在 `apps/admin/features/poi-management`。
- OpenAPI 和生成客户端是 HTTP 类型唯一来源；页面不得拼接 API URL 或解析自然语言错误。
- 原型 `/Users/zhengwei/Downloads/旅迹中国/city-detail-admin-demo.html` 只作为视觉、交互和静态资产参考。
- 一个 effort、一个 ticket 覆盖本首期；内部里程碑不分别创建完整追踪闭环。

## 验收标准

- Admin Shell、列表和编辑器在 1440×900 下与获批原型方向保持一致的布局比例、密度、灰白层级与品牌红交互。
- POI 列表和编辑器覆盖 Loading、Empty、Error、Unauthorized、Not Found、Validation 和 Conflict 状态。
- 列表筛选保存在 URL；编辑提交携带版本/幂等信息并按稳定字段错误定位。
- 草稿预览只读本地表单，不伪装发布成功或写入公开数据。
- 基础控件来自组件库，生成 DTO 不在应用内重复定义，测试内存数据不进入生产路径。
- 三张视觉基线、Module 测试、边界、lint、类型、构建和后端可用后的最终 Smoke 均通过。

## 设计与计划

- [`获批设计`](../../docs/superpowers/specs/2026-08-11-admin-poi-first-slice-design.md)
- [`实施计划`](../../docs/superpowers/plans/2026-08-11-admin-poi-first-slice.md)
