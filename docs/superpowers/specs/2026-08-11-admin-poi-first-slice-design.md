# Admin POI 首期纵向切片设计

**日期：** 2026-08-11  
**状态：** 已完成分节设计确认，等待书面规格复核  
**范围：** Admin Shell、POI 列表、POI 编辑器与首期操作闭环

## 1. 背景与目标

Travel China 正式仓库已经具备两个独立 Next.js 应用、共享 `@travel-china/ui` 基础组件和静态城市验证切片。POI 后端工作正在独立分支完成 Admin OpenAPI、正式模型、发布快照、审计与采集导入，但主分支尚无可运营的管理页面。

最新原型 `/Users/zhengwei/Downloads/旅迹中国/city-detail-admin-demo.html` 展示了适合本产品的传统内容后台视觉：56px 白色顶栏、224px 左侧导航、浅灰画布、白色内容卡、紧凑数据表、中国红激活态、配置子导航和右侧实时预览。该原型同时包含单文件原生 JavaScript、全局可变状态、Mock 业务数组、直接 DOM 字符串拼装和超出当前 V1 的菜单，不能成为正式代码基线。

本首期的目标是“视觉等价重建”：尽量保留原型的布局、密度、层级和交互感受，底层全部使用正式组件库、应用 Module、OpenAPI 生成类型和可替换 Gateway。首期只交付 POI 数据中心，不铺开整个后台。

## 2. 已确认的关键决定

1. 选择方案 A：视觉等价重建；不直接复制原型页面代码。
2. 静态 Logo、SVG path、图标和图片可在确认归属后作为资产迁入。
3. 颜色、间距、尺寸和交互规则转换为语义 token 或应用布局变量，不复制整段原型 Tailwind/HTML。
4. 首期采用契约优先：Feature 依赖 `PoiAdminGateway`，测试使用内存 Adapter；后端整合后切换到生成客户端 Adapter。
5. 不实现假登录或开发 Header。首期建立 `AdminSession` 边界，测试注入管理员，生产 `401/403` 使用正式未授权状态。
6. 右侧实时预览纳入首期，只读取当前表单草稿，不写数据库、不访问公开快照、不表示发布成功。
7. 整个首期使用一个 effort、一个 ticket、一份设计、一份计划。四个里程碑是执行批次，不分别走完整规格、trace 和审查闭环。

## 3. 范围与非目标

### 3.1 首期范围

- Admin Shell：顶栏、主导航、面包屑、页面动作区、内容画布、紧凑密度。
- POI 列表：六类页签、统计、关键词/城市/状态/业务筛选、稳定排序、游标分页、行操作。
- POI 编辑器：基础信息、六类专属字段、13 语种、媒体、设施、状态日志和草稿预览。
- 操作：创建、保存草稿、发布、下线、软删除、版本冲突与字段错误定位。
- 基础组件缺口：以一个集中批次补齐通用 Tabs、Textarea 和 Checkbox。
- 测试：Module 行为、Gateway 映射、三张 Playwright 视觉基线和后端可用后的一条纵向 Smoke。

### 3.2 非目标

- 真实管理员身份、Session、RBAC、密码或登录回调。
- POI 采集上传/候选复核页面；它属于后续批次。
- 城市、酒店、路线、指南、FAQ、咨询、用户、管理员、审计查询或工作台的正式页面。
- V1.1 审核/评论/版本回滚和 V2 票务/交易。
- 旧 Vite/React/HTML 原型组件、状态管理、领域类型、Supabase 或 Mock 数据迁移。

## 4. 执行边界

首期只有一个追踪 ticket，内部按四个里程碑推进：

1. **Shell 与视觉基线**：应用框架、资产、token 和必要的通用组件缺口。
2. **POI 列表**：URL 状态、统计、筛选、DataTable、分页和页面状态。
3. **POI 编辑器**：字段组、13 语种、媒体、设施、状态日志和草稿预览。
4. **操作与契约接入**：Gateway、正式错误映射、保存/发布/下线/删除与最终 Smoke。

每个里程碑仍遵循测试先行和小提交，但不重复创建设计规格、实施计划、独立 effort 或最终分支审查。中途只在 Shell/组件公共边界稳定后做一次集成检查；全部功能完成后做一次整体审查。

## 5. 前端架构

```text
apps/admin/app/admin/*
  路由、布局、Metadata 和页面组合

apps/admin/features/admin-shell
  顶栏、导航、面包屑、页面动作与 AdminSession 边界

apps/admin/features/poi-management
  列表、编辑器、草稿预览、业务操作与页面模型

apps/admin/lib/api
  生成客户端 Adapter、统一请求上下文和错误入口

packages/ui
  通用基础组件、设计 token 和密度；不包含 POI 业务知识
```

`app/` 不拥有业务状态。`features/poi-management` 是深 Module，对路由只暴露列表页与编辑页入口，并在内部拥有页面模型、Gateway Interface、字段组、预览投影和动作协调。

基础组件继续从 `@travel-china/ui` 根入口使用。新增 Tabs、Textarea、Checkbox 时沿用现有受控状态、键盘、焦点、Story 和测试约定；不把语言完成度、POI 类型字段或媒体关系放入组件库。

## 6. 路由与页面结构

首期路由：

- `/admin/pois`：POI 列表。
- `/admin/pois/new?category=...`：选择并创建主类型后进入草稿编辑。
- `/admin/pois/{poiId}`：编辑详情。

列表筛选状态使用 URL Query Parameters，至少覆盖关键词、`poiCategory`、城市、状态、字典/设施筛选、排序和游标。页面刷新和浏览器返回不会丢失筛选状态。

编辑页使用独立路由，不使用巨型 Dialog。页面结构为：

```text
Admin 主导航 224px
  └─ 编辑配置导航 224px
       └─ 表单主区（自适应）
            └─ 实时预览 384px（可切换）
```

## 7. 视觉系统

### 7.1 布局与层级

- 顶栏固定高度 56px，白色背景和底部轻边框。
- 主导航固定宽度 224px，白色背景、独立滚动。
- 页面画布使用浅灰表面，卡片使用白色 raised surface。
- 激活导航使用浅品牌背景、品牌红文字和左侧 3px 指示条。
- 内容页默认 24px 外边距；列表/编辑器采用 compact density。
- 表格保持约 40px 行高、12px 表头和 13–14px 数据/操作文本。
- 预览面板宽 384px；桌面较窄时默认关闭，由明确按钮展开。
- V1 只面向桌面，但 1024px 以上必须可操作，宽表格提供横向滚动。

### 7.2 Token 与资产

现有组件库品牌红 token 已接近原型中国红，首期继续消费获批 token，不在页面散布 `#c8102e`。如果视觉验证确认边框层级不足，只新增通用的 subtle border 语义 token，不加入 Admin/POI 专属 palette。

Logo 与 SVG 可转为仓库静态资产或小型图标组件。复制对象是视觉资源，不是包含 `onclick`、Tailwind class、全局状态或页面模板的运行时代码。

## 8. 列表设计

列表页从上到下为：标题/描述与主操作、状态统计卡、六类 POI 页签、筛选工具条、DataTable 和独立分页底栏。

列表必须支持：

- `attraction`、`restaurant`、`museum`、`shopping`、`experience`、`embassy` 六类；不得出现酒店或交通 POI。
- Loading、Empty、Error、Unauthorized 状态。
- 稳定排序、列展示、游标分页和 URL 状态。
- 编辑、发布/下线、软删除等权限动作；破坏性动作进入确认 Dialog。
- 列表响应和列定义使用生成类型与页面展示模型，不能从字段存在性猜测对象类型。

## 9. 编辑器设计

编辑器配置导航首期包含：

1. 基础信息与类型专属字段。
2. 多语言内容。
3. 媒体。
4. 设施与关联字典。
5. 状态日志。

新建时先确定主类型；编辑时主类型只读。React Hook Form 管理表单，Zod 只提供即时输入提示，Go API 是最终校验权威。

`PoiEditorDraft` 是应用表单模型，允许组织页面字段组和本地预览，但不重新定义后端领域事实。Gateway 边界负责生成 DTO 与草稿模型之间的显式转换。

13 语种编辑显示完成度和逐语言状态。草稿可以不完整；发布失败时根据稳定 `fieldErrors` 定位至语言、媒体、坐标或类型专属字段组。

## 10. 草稿实时预览

预览是 `PoiEditorDraft -> PoiPreviewModel` 的纯投影：

- 使用当前选择语言和当前未保存表单值。
- 只展示 POI 详情的关键视觉结构，不复制 Web 页面业务实现。
- 不调用 Public API，不读取发布快照，不生成可分享 URL。
- 明确标记“草稿预览”；任何本地变化都不显示发布成功。

预览投影可独立测试，不依赖 Gateway、数据库或全局 Store。

## 11. 数据流与 Gateway

```text
URL / Route
  → POI Feature
  → PoiAdminGateway
  → Generated Admin API Client
  → Go API
```

`PoiAdminGateway` 暴露页面需要的用例，而不是复制每个 HTTP 函数。测试使用内存 Adapter，正式 Adapter 调用 `packages/api-client` 的浏览器/服务端入口。生产代码不得隐式回退到测试数据。

列表加载、详情加载和动作状态保持在 Feature 内；不引入全局万能 Store。表单本地状态由 React Hook Form 管理，筛选/排序/分页由 URL 管理，Dialog/预览开关使用 React 本地状态。

写请求按契约携带对象 `version` 和需要的幂等键。保存成功后以服务端返回值替换本地基线；不假设客户端提交值就是最终事实。

## 12. 身份与授权边界

首期定义可替换的 `AdminSession`/授权视图边界：

- 测试可以注入普通管理员或系统管理员能力。
- 正式路径没有可用身份时显示 Unauthorized，不使用 Mock 登录。
- 不接受开发 Header 作为生产凭据，不在页面硬编码角色放行。
- 权限可见性只改善体验；所有实际授权仍由 Go API 执行。

identity 纵向切片完成后，在不改 POI Feature 接口的情况下接入 Secure/HttpOnly Cookie Session。

## 13. 错误与并发

- `401/403`：正式未授权页面或权限提示。
- `404`：POI 不存在或已经软删除。
- `409`：版本冲突 Dialog，展示当前版本信息并提供重新加载；首期不自动合并。
- `422`：使用稳定 `fieldErrors` 映射字段和字段组，不解析 `detail` 自然语言。
- 网络或 `5xx`：保留未提交草稿，显示可重试错误。
- 发布校验失败：停留编辑页、保持草稿、定位缺失字段。
- 下线和软删除：二次确认并显示具体对象；成功后刷新服务端状态。

离开存在脏数据的编辑页时必须提醒。浏览器意外关闭以 `beforeunload` 提示；应用内导航使用可测试的离开确认边界。

## 14. 测试策略

本首期只采用三个层级，不为每个小功能建立独立闭环。

### 14.1 Module 与组件测试

覆盖：

- Shell 导航、面包屑和授权状态。
- 列表 URL 筛选、排序、分页和 Loading/Empty/Error。
- 六类 POI 字段组、13 语种完成度、媒体/设施修改和草稿预览。
- 保存、发布、下线、删除、409、422 和未保存离开提示。
- Gateway DTO 映射与测试数据不能进入生产 Adapter。

### 14.2 三张视觉基线

统一 1440×900：

1. POI 列表默认状态。
2. POI 编辑器基础信息。
3. 13 语种编辑 + 右侧草稿预览。

三张快照同时验证原型布局比例、灰白层级、品牌红交互、紧凑密度和溢出行为，不为每一个字段或弹窗建立快照。

### 14.3 一条最终纵向 Smoke

后端分支完成并整合后执行：

```text
读取列表
→ 创建草稿
→ 编辑字段
→ 尝试发布并定位缺失字段
→ 补齐测试夹具要求
→ 发布
→ 下线
```

身份通过明确的测试 Adapter 注入，不能构造生产绕过。

该 Smoke 的固定命令为：

```bash
pnpm --filter @travel-china/testing exec playwright test ../../apps/admin/tests/poi-smoke.spec.ts --config=../../playwright.config.ts
```

## 15. 质量门

里程碑结束集中执行：

- 格式与前端边界检查。
- `@travel-china/ui` lint、typecheck、test、Storybook（若补通用组件）。
- `@travel-china/admin` lint、typecheck、test 和生产构建。
- 三张 Playwright 视觉快照。
- 后端整合后的一条纵向 Smoke。
- trace schema、Git provenance 和 whitespace 检查。

## 16. 风险与控制

| 风险 | 控制 |
|---|---|
| 直接复制原型导致第二次迁移 | 只迁静态资产和视觉规则；运行时全部正式重写 |
| 组件库被 POI 业务污染 | 只增加 Tabs、Textarea、Checkbox 和必要通用 token |
| 后端未合并阻塞页面 | Gateway + 内存测试 Adapter 先行；正式 Adapter 留在最后里程碑 |
| 假登录形成安全债务 | 无假登录、无开发 Header，明确 Unauthorized 状态 |
| 首期被完整后台范围拖垮 | 只做 POI 数据中心；其他菜单不造假页面 |
| 每个小功能重复闭环导致速度过慢 | 一个 ticket、四个里程碑、一次中途集成检查和一次最终审查 |

## 17. 完成定义

本首期只有在以下事实同时成立时完成：

- Admin Shell、POI 列表、编辑器和操作符合本文边界。
- 基础控件来自组件库，OpenAPI 类型来自生成客户端。
- 生产路径不包含原型运行时代码、测试 Mock 或身份绕过。
- 三张视觉基线和规定自动化质量门通过。
- 后端可用后的一条纵向 Smoke 通过。
- 人工对照确认整体视觉与最新原型一致，而不是通用 SaaS 后台风格。
