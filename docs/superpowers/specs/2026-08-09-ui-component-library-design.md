# 旅迹中国 UI 组件库设计

状态：设计已确认

日期：2026-08-09

## 1. 背景

旅迹中国正式工程将包含独立部署的 `apps/web` 和 `apps/admin`。两端需要共享基础交互、设计语言和无障碍能力，但页面目标不同：Web 以目的地内容、媒体和品牌体验为主，Admin 以高密度表格、表单和内容运营效率为主。

当前正式仓库只有空 Monorepo 目录骨架，尚未初始化 Node、Next.js 或 UI 依赖。最新视觉原型位于 `/Users/zhengwei/Downloads/旅迹中国`，仅作为视觉、交互和静态资源参考；不得复用其 Vite 运行时、目录结构、数据访问或现有浅层 UI 封装。

本设计遵循以下稳定来源：

- [`项目启动规格`](../../architecture/project-bootstrap.md)，尤其是前端 Module、共享包和目标目录约束。
- [`系统架构`](../../architecture/system-architecture.md)，尤其是 Tailwind CSS、仓库内 shadcn/ui 风格组件和 Web/Admin 边界。
- [`产品需求`](../../product/product-requirements.md)，尤其是桌面尺寸、性能预算、13 语种和 WCAG 2.1 AA 基线。
- [`Ant Design 对 packages/ui 的参考价值`](../../../.scratch/ui-foundation/ant-design-reference.md)，用于借鉴令牌、组件组织和质量门，不作为运行时选型。

## 2. 决策摘要

创建一个私有、仓库内、源码所有的 `@travel-china/ui` Module，位于 `packages/ui`。

采用以下方向：

1. Tailwind CSS 负责应用层布局和原子样式，CSS variables 承载设计令牌。
2. 借鉴 Ant Design 的令牌分层、组件目录、稳定导出和质量门，但不引入 `antd`、`ConfigProvider` 或其 CSS-in-JS 运行时。
3. 复杂交互使用成熟的无障碍 headless primitives；首期 Dialog 和 Select 使用 Radix Primitives，DataTable 使用 TanStack Table 作为内部实现依赖。
4. Web 与 Admin 共用同一组件 Interface 和语义令牌；Admin 通过 `data-density="compact"` 获得紧凑密度，不建立第二套基础组件。
5. 首批只建设 Button、Input、Select、Field、Card、Badge、Dialog 和 DataTable，并以城市纵向切片验证。
6. Hero、液态玻璃、城市卡片、地图覆盖物和 Admin 资源编辑器等业务或强视觉 Module 留在各自应用内。

该选择与既有架构一致且可逆，不单独创建 ADR。

## 3. 目标

- 为 Web 和 Admin 提供一致、可访问、可测试的基础 UI Interface。
- 把颜色、排版、间距、圆角、状态、焦点和密度集中为设计令牌。
- 允许 Web 保持媒体化、品牌化表达，同时让 Admin 保持紧凑和高信息密度。
- 让调用方通过小 Interface 获得键盘交互、焦点管理、状态样式和 ARIA 语义等深层行为。
- 用真实城市页面证明共享边界，而不是脱离业务批量制造组件。
- 为后续 POI、酒店、路线、媒体、翻译和咨询功能建立可演进的前端基础。

## 4. 非目标

- 不把 `packages/ui` 发布到公共或私有 npm registry。
- 不在首期拆分 `tokens`、`icons`、`forms` 等多个包。
- 不实现完整的通用设计系统、主题编辑器、多品牌或暗色模式。
- 不复制 Ant Design 的组件数量、仓库结构、CSS-in-JS 或发布体系。
- 不把城市卡片、POI 编辑器、酒店筛选器、地图或页面布局放入共享包。
- 不从旧 Vite 原型复制组件源码、路由、全局 Store、数据服务或 Tailwind class 集合。
- 不在 UI 组件内请求 API、解析后端自然语言错误、管理 URL 查询状态或保存业务事实。

## 5. Module 与 Seam

`packages/ui` 是一个共享基础 UI Module。它的外部 Seam 是包根入口 `@travel-china/ui` 及单一全局样式入口 `@travel-china/ui/styles.css`。

调用方只需要了解：

- 组件 props、状态和组合方式。
- 必须提供的可访问名称、标题、说明或错误信息。
- 受控与非受控状态约定。
- 全局样式入口和密度 scope。

调用方不需要了解：

- Radix、TanStack Table 或 class 合并实现。
- 焦点锁定、Escape、Portal、ARIA 关联或键盘导航细节。
- token 的原始色值和派生过程。
- 组件内部 DOM 层级和选择器。

包内可以存在内部 Seam，但不对应用暴露第三方依赖类型，除非该类型已成为经过评审的公共契约。根 `index.ts` 使用显式导出；应用禁止深层导入 `@travel-china/ui/src/...`。

## 6. 目录设计

```text
packages/ui/
├── src/
│   ├── components/
│   │   ├── badge/
│   │   ├── button/
│   │   ├── card/
│   │   ├── data-table/
│   │   ├── dialog/
│   │   ├── field/
│   │   ├── input/
│   │   └── select/
│   ├── internal/
│   │   ├── compose-refs.ts
│   │   └── merge-classes.ts
│   ├── styles/
│   │   ├── primitive.css
│   │   ├── semantic.css
│   │   ├── density.css
│   │   └── globals.css
│   ├── index.ts
│   └── styles.css
├── .storybook/
├── package.json
├── tsconfig.json
└── vitest.config.ts
```

每个组件目录采用一致结构：

```text
button/
├── button.tsx
├── button.styles.ts
├── button.test.tsx
├── button.stories.tsx
└── index.ts
```

只有在类型复杂或有多文件实现时才增加 `button.types.ts`、`button.a11y.test.tsx` 等文件。不得为了模板完整而创建空文件。

## 7. 设计令牌

### 7.1 Primitive token

`primitive.css` 保存原始视觉材料：

- 中性色阶和品牌色阶。
- 成功、警告、危险、信息色阶。
- 4px 基础间距阶梯。
- 字号、行高和字重阶梯。
- 圆角、边框宽度、阴影、z-index 和动效时长。

原型中的红色、金色、山绿和瓷蓝只作为取色输入。组件不得直接消费 `--palette-*`，也不得把 `china-red` 之类品牌名称写进组件 Interface。

首期品牌色阶以 Web 原型的 `#C41E3A` 为锚点生成，并以白底、浅色底和深色底的 WCAG 2.1 AA 对比度验证结果确定各语义档位。金色 `#D4AF37` 只作为装饰和高亮输入，不直接用于白底正文、链接或唯一状态表达。

### 7.2 Semantic token

`semantic.css` 把视觉材料映射为用途：

- `--color-surface-*`
- `--color-text-*`
- `--color-border-*`
- `--color-action-*`
- `--color-status-*`
- `--color-focus-ring`
- `--radius-control`、`--radius-container`
- `--shadow-raised`、`--shadow-overlay`

Tailwind 配置和基础组件只消费语义 token。应用可以使用 primitive token 制作品牌插画或数据可视化，但通用控件不得绕过语义层。

### 7.3 Density token

默认密度面向 Web。`apps/admin` 的根布局设置 `data-density="compact"`，只覆盖：

- 控件高度。
- 控件横向和纵向内边距。
- 表格行高。
- 紧凑间距。

密度不能改变语义颜色、状态含义、组件 props 或键盘行为。首期不提供运行时密度切换 UI。

### 7.4 排版与强视觉效果

共享基础字体使用适合拉丁、简体中文和其他目标语言的 sans-serif fallback 链。Web Hero 的展示字体、液态玻璃、电影感遮罩、媒体渐变和大标题比例属于 `apps/web`，不进入基础令牌或通用 Card。

### 7.5 令牌治理

新增 token 必须满足至少两个调用场景，或表达不可替代的语义。组件级例外优先留在组件实现内；只有多个变体需要稳定定制时才提升为公开 component token。禁止为单个页面像素值扩展全局 token。

## 8. 首批组件 Interface

### 8.1 Button

- 基于原生 `button`，继承原生属性。
- 变体：`primary`、`secondary`、`outline`、`ghost`、`destructive`。
- 尺寸：`sm`、`md`、`lg`、`icon`。
- 支持 `loading`，加载时保持可访问名称、设置忙碌状态并阻止重复触发。
- 支持 `asChild` 以承载 Next.js Link 等语义元素，但调用方不得把链接伪装成不可用按钮；禁用链接由应用流程另行表达。
- Icon-only Button 必须提供 `aria-label`。

### 8.2 Input

- 基于原生 `input`，不隐藏浏览器 autocomplete、name、type 和 inputMode 能力。
- 支持 `invalid`、前后装饰和尺寸；装饰不得替代 label。
- 错误文本由 Field 关联，Input 不保存校验规则。
- 不提供金额、电话、坐标等业务格式化；这些属于应用业务 Module。

### 8.3 Select

- 使用 Radix Select 隐藏 Portal、焦点、键盘导航和 ARIA 复杂度。
- 支持受控与非受控值、禁用项、占位内容和分组。
- 选项 label 接受已本地化内容，组件不内置业务字典。
- 搜索、多选和远程加载不塞入首期 Select；出现真实需求后新增 Combobox Module。

### 8.4 Field

- 负责生成稳定 id，并关联 Label、Control、Description 和 Error。
- 支持 `required`、`invalid` 和错误播报。
- 不保存 Zod schema，不请求 API，也不解析 Go 错误文本。
- React Hook Form Adapter 留在应用表单层；基础 Field 不要求所有调用方依赖 React Hook Form context。

### 8.5 Card

- 提供 `Card`、`CardHeader`、`CardContent`、`CardFooter` 等纯结构原语。
- Card 默认不可点击，不接受业务 `onClick` 作为交互捷径。
- 可点击内容使用真实 Link 或 Button，保证键盘与语义一致。
- 城市卡片、酒店卡片和统计卡片由应用组合，不成为 Card 变体。

### 8.6 Badge

- 变体：`neutral`、`info`、`success`、`warning`、`danger`、`brand`。
- 状态必须包含可读文本，颜色和圆点不能成为唯一信息载体。
- POI 类型、发布状态等业务映射由应用完成后传入。

### 8.7 Dialog

- 使用 Radix Dialog 隐藏 Portal、焦点锁定、Escape、遮罩和焦点返回。
- `DialogContent` 必须关联标题；说明可选但有明确 Interface。
- 关闭按钮必须有已本地化的可访问名称。
- 支持受控和非受控打开状态，不内置确认删除、登录或发布业务。
- 验证滚动锁定、嵌套表单、长内容和 reduced motion。

### 8.8 DataTable

`DataTable<T>` 是首期最深的 Module，使用 TanStack Table 作为内部 Adapter。

公共入口定义项目自己的 `DataTableColumn<T>` 和受控状态类型，只表达列 id、取值、标题、单元格渲染、可排序性和对齐方式。不得从根入口导出或要求调用方传入 TanStack `ColumnDef` 等第三方类型。

它负责：

- 列定义渲染和稳定 row id。
- 排序、选择和分页的受控状态 Interface。
- Loading、Empty 和 Error 展示插槽。
- 键盘可达的行内操作区域。
- Admin compact 密度下的行高和溢出处理。

它不负责：

- 请求 API 或缓存数据。
- 把筛选、排序和分页写入 URL。
- 定义城市、POI、酒店等业务列。
- 权限判断、发布状态机或删除确认。
- 在客户端复制服务端完整数据集做隐式分页。

## 9. Server 与 Client Component 规则

- `packages/ui` 根入口不得统一添加 `use client`。
- 纯展示组件保持可由 Server Component 使用。
- Dialog、Select、Field 状态和 DataTable 等交互入口在各自最小文件中声明 `use client`。
- 包内不得读取 `window`、Cookie、locale 或环境变量，除非交互实现本身需要浏览器能力且有 SSR 安全保护。
- 应用仍负责决定页面的 Server/Client seam；引入一个基础组件不能迫使整页成为 Client Component。

## 10. 国际化

- `packages/ui` 不拥有 13 语种产品词典。
- 所有用户可见 label、placeholder、empty、error、close 和 loading 文案由调用方传入本地化结果。
- 组件可以提供开发期英文 warning，但不得把英文 fallback 渲染给生产用户。
- 组件必须容纳长文本和非拉丁文字，不得假设 ASCII、固定字宽或单行 label；首期自动化至少覆盖中文、英文和泰文或俄文 fixture。当前 13 个目标语种没有 RTL 语言，因此首期不建立 RTL 专项测试。

## 11. 状态与错误处理

基础组件统一处理视觉和无障碍状态：

- default、hover、focus-visible、active、disabled。
- loading、empty、invalid、error。
- reduced motion。

应用负责把 API 的稳定错误 code 转换为本地化文案，再交给 Field、Alert 或页面状态。UI 组件不得解析 `detail` 文本或自行推断权限、发布状态和重试策略。

## 12. 文档与示例

使用 Storybook 作为开发期组件工作台，Stories 与组件同目录。首期每个组件至少展示：

- 默认状态和所有正式变体。
- disabled、loading、invalid 或 empty 等适用状态。
- Web 默认密度和 Admin compact 密度。
- 长文本和多语言内容。
- 键盘操作说明。

Storybook 不成为产品路由，也不承载业务 mock API。Chromatic 等托管服务不进入首期；视觉回归先使用现有 CI 中的 Playwright 截图能力。

## 13. 测试与质量门

### 13.1 每个组件必须具备

- TypeScript Interface 校验。
- Vitest + Testing Library 行为测试。
- 键盘与焦点测试。
- 可访问名称、ARIA 关联和状态测试。
- 自动化 axe 检查；自动化结果不能替代人工键盘检查。
- 至少一个 Story。

### 13.2 重点行为

- Button：原生提交行为、禁用、加载、icon-only label。
- Input/Field：label、description、error、required 和焦点关联。
- Select：方向键、Enter、Escape、禁用项和焦点返回。
- Dialog：打开焦点、Tab 环、Escape、遮罩策略和关闭后焦点返回。
- DataTable：表头语义、排序状态、选择、分页和空/错/加载状态。

### 13.3 CI 门槛

首期 CI 必须执行：

1. 格式与 lint。
2. TypeScript typecheck。
3. 组件单元与交互测试。
4. Storybook 静态构建。
5. `packages/ui` 构建或由两个 Next.js 应用消费的构建验证。

城市切片稳定后增加三个视觉回归基线：Web 默认表面、Admin compact 表面和 Overlay/Dialog。

## 14. 城市纵向切片

首个验证切片包括：

- Web 城市列表：共享 Button、Card 和 Badge；城市卡片组合留在 `apps/web/features/city`。
- Admin 城市列表：共享 Button、Input、Select、Badge、Dialog 和 DataTable；列与操作留在 `apps/admin/features/city-management`。
- Admin 城市编辑基础表单：共享 Field、Input、Select、Button；schema、保存、权限和 API 错误映射留在业务 Module。

城市切片不要求一次实现完整 PRD 城市详情、19 个后台配置 Section 或真实发布流程。它只验证共享 UI Seam 和状态模型。

## 15. 验收标准

- **AC-UI-001**：Web 和 Admin 从同一个 `@travel-china/ui` 根入口消费首批基础组件。
- **AC-UI-002**：组件实现不包含城市、POI、酒店、路线或发布流程知识。
- **AC-UI-003**：Tailwind 和组件不直接使用未批准的硬编码品牌色、状态色、圆角或控件尺寸。
- **AC-UI-004**：Admin 只通过密度 scope 获得紧凑布局，不 fork 基础组件。
- **AC-UI-005**：Dialog、Select、Field 和 DataTable 的关键键盘与焦点行为通过自动化测试和人工检查。
- **AC-UI-006**：城市切片覆盖 Loading、Empty、Error 和正常数据状态。
- **AC-UI-007**：组件 Stories 同时展示默认和 compact 密度，并覆盖长文本。
- **AC-UI-008**：组件包不引入业务 API、Next.js 路由、应用 i18n 词典或全局业务 Store。
- **AC-UI-009**：两个 Next.js 应用的生产构建能够消费组件包，且组件包不会把整个页面树强制变为 Client Component。
- **AC-UI-010**：原型仅作为视觉参考，没有复制 Vite 运行时或旧业务组件源码。

## 16. 实施阶段

1. 初始化 pnpm workspace、Turborepo、前端共享配置、两个 Next.js 应用和测试基线。
2. 建立 `packages/ui`、设计令牌、样式入口和 Storybook 工作台。
3. 先实现 Button、Input、Field、Card 和 Badge。
4. 再实现 Select、Dialog 和 DataTable 的深层交互。
5. 实现 Web/Admin 城市验证切片。
6. 根据真实缺口决定是否增加 Textarea、Checkbox、Tabs、Tooltip、Dropdown Menu、Skeleton、Alert、Pagination、Combobox 和 Upload。

任何新增组件必须由至少一个已批准页面需求驱动，不能仅因 Ant Design 或其他组件库存在同名组件而创建。

## 17. 风险与控制

| 风险 | 控制方式 |
| --- | --- |
| 组件库脱离页面需求膨胀 | 以城市切片为准入门槛，新增组件绑定真实需求 |
| Web 与 Admin 风格互相污染 | 共享语义和行为，密度用 scope，强视觉 Module 留在应用 |
| 包装 headless primitive 仍暴露复杂度 | 以调用方 Interface 和测试为准，禁止泄漏第三方内部类型 |
| DataTable 变成业务万能表格 | 只管理渲染与受控状态，数据、URL、权限和业务操作留在应用 |
| 无障碍被视觉覆盖破坏 | 自动化 axe、键盘测试、Story 和人工验收共同设门 |
| Token 数量失控 | 新 token 需要多场景或明确语义，单页像素值不得提升 |
| Storybook 成为第二套应用 | 只承载组件状态，不请求业务 API 或复刻完整页面 |

## 18. 回退策略

首期均为新增基础设施和组件。如果某个 headless Adapter 不满足需求，可以在保持 `@travel-china/ui` Interface 不变的前提下替换其实现。若某个候选组件只被一个应用使用，则将其移动回对应应用，而不是继续扩大共享 Interface。

不通过复制组件到两个应用进行回退；这会丢失共享行为、无障碍和测试的 Locality。
