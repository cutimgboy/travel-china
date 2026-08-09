# Ant Design 对 Travel China UI 基础库的参考价值

> 调研日期：2026-08-09
> 来源范围：仅使用 Ant Design 官方网站、`ant-design/ant-design` 官方仓库与仓库内源码。
> 项目边界：Travel China 已确定使用 Tailwind CSS 与仓库内 shadcn/ui 风格基础组件；`packages/ui` 只放设计令牌和通用基础能力，业务组合留在 Web/Admin 应用内。参见[系统架构](../../docs/architecture/system-architecture.md#3-技术栈)与[共享包规则](../../docs/architecture/project-bootstrap.md#64-共享包规则)。
>
> 本文记录对照研究，不是最终实施规格。经确认的项目决策以[`旅迹中国 UI 组件库设计`](../../docs/superpowers/specs/2026-08-09-ui-component-library-design.md)为准。

## 结论

Ant Design **有较高的方法论参考价值，但不适合作为 Travel China 的实现模板整体照搬**。

最值得借鉴的是：组件代码、样式、Demo、文档和测试围绕同一组件就近组织；Token 分层表达设计决策；组件公开 Interface 继承原生语义并隐藏底层实现；同一组 Demo 同时服务文档、行为测试、无障碍检查和视觉回归。官方 Button 目录同时包含 `__tests__`、`demo`、`style`、实现和中英文文档，直接体现了这种“组件是一个可独立验收单元”的组织方式。[Button 目录](https://github.com/ant-design/ant-design/tree/master/components/button)

不应照搬的是：Ant Design 的 CSS-in-JS 主题运行时、大量 `@rc-component/*` 包、兼容旧 API 的复杂适配层、面向公共 npm 生态的多格式发布，以及近 6,000 张截图和自建基线存储的视觉回归系统。这些是成熟公共组件库的规模成本，不是当前单人/小团队、仓库内共享包的必要条件。[依赖与发布配置](https://github.com/ant-design/ant-design/blob/master/package.json)；[官方视觉回归说明](https://ant.design/docs/blog/visual-regression-cn/)

## 1. 仓库与目录组织

### 官方项目实际做法

`ant-design/ant-design` 本身不是一个可直接参考的 `packages/*` workspace Monorepo：根 `package.json` 发布单个 `antd` 包，源码位于根 `components/`，网站位于 `docs/` 与 `.dumi/`，跨组件测试工具位于 `tests/`，构建工具位于 `scripts/`。[官方仓库根目录](https://github.com/ant-design/ant-design)；[根 package.json](https://github.com/ant-design/ant-design/blob/master/package.json)

真正有价值的是组件内部的垂直切分。以 Button 为例：

- `Button.tsx` 与 `index.tsx` 定义实现、公开 Props 和导出；
- `style/` 保存组件 Token 和样式生成；
- `demo/` 保存可执行状态示例；
- `__tests__/` 保存行为、Demo、语义、无障碍和截图测试；
- `index.en-US.md`、`index.zh-CN.md` 保存使用场景、API、Semantic DOM 与 Token 文档。

证据见 [Button 目录](https://github.com/ant-design/ant-design/tree/master/components/button)和[Button 英文文档源码](https://github.com/ant-design/ant-design/blob/master/components/button/index.en-US.md)。

### Travel China 应如何借鉴

建议在既定 `packages/ui` 内采用“每个基础组件自包含”的目录，而不是模仿 Ant Design 的仓库根布局：

```text
packages/ui/
├── src/
│   ├── components/
│   │   └── button/
│   │       ├── button.tsx
│   │       ├── button.variants.ts
│   │       ├── button.test.tsx
│   │       └── button.demo.tsx
│   ├── tokens/
│   ├── styles/
│   ├── lib/
│   └── index.ts
└── package.json
```

测试与 Demo 是否保留在组件目录可由工具链调整，但一个组件的 Interface、状态矩阵、视觉例子和验收证据应能从该目录快速找到。Web/Admin 的城市卡片、POI 表单和页面布局仍留在应用的 `features/` 或 `components/`，不进入 `packages/ui`。

## 2. 设计令牌与主题

### 官方项目实际做法

Ant Design 把 Token 分为清晰的派生链：Seed Token 是主题输入，算法将其派生为 Map Token，再形成面向使用场景的 Alias Token，组件还可定义 Component Token。官方主题文档同时支持全局 Token、组件 Token、预设算法、嵌套主题、CSS Variables 和运行时切换。[定制主题](https://ant.design/docs/react/customize-theme-cn/)；[Token 类型入口](https://github.com/ant-design/ant-design/blob/master/components/theme/interface/index.ts)

组件样式只消费 Token，而不是散落硬编码值；例如 Button 样式通过 `genStyleHooks` 合并全局 Token 与组件 Token，并集中处理尺寸、变体、焦点和 motion。[Button 样式源码](https://github.com/ant-design/ant-design/blob/master/components/button/style/index.ts)

### Travel China 应如何借鉴

借鉴“语义分层”，但第一阶段压缩为两层即可：

1. **基础值**：品牌色、灰阶、字体、间距、圆角、阴影、动效时长；
2. **语义值**：`background`、`foreground`、`primary`、`muted`、`border`、`focus-ring`、`destructive` 等，再由少量组件变体消费。

基础值最终落为 CSS Custom Properties，Tailwind 只负责映射和组合。Web 与 Admin 共用语义，Admin 只通过根作用域覆盖密度。先不要建设 Seed→算法→多主题实时派生引擎；等到暗色、多品牌或嵌套主题成为真实需求后再增加派生层。

还应借鉴 Ant Design 的一个边界：Token 负责可跨组件复用的设计变量，局部结构定制使用稳定语义槽位，避免为了一个局部样式不断增加全局 Token。Ant Design v6 对 Token 与 Semantic Styling 的职责有明确说明。[Semantic Design 官方说明](https://ant.design/docs/blog/semantic-beauty/)

## 3. 组件 Interface 与底层依赖

### 官方项目实际做法

Ant Design 的公开组件不是裸露底层依赖。Button 的 `ButtonProps` 组合原生 button/anchor 属性，显式收窄冲突字段，转发 DOM ref，区分原生 `htmlType` 与视觉 `type`，并为 `root`、`icon`、`content` 暴露稳定语义槽位。[Button Interface 与实现](https://github.com/ant-design/ant-design/blob/master/components/button/Button.tsx)

复杂交互则建立在低层组件上，再由 Ant 层统一产品 API、主题、状态和兼容策略。例如 Modal 包装 `@rc-component/dialog`，Select 包装 `@rc-component/select`，但对外导出的是 Ant 自己的 Props，而不是让业务直接依赖 rc 的内部结构。[Modal 源码](https://github.com/ant-design/ant-design/blob/master/components/modal/Modal.tsx)；[Select 源码](https://github.com/ant-design/ant-design/blob/master/components/select/index.tsx)

Ant Design 还通过统一根导出显式控制公共 API，并把组件类型与组件实现一起导出。[组件总入口](https://github.com/ant-design/ant-design/blob/master/components/index.ts)

### Travel China 应如何借鉴

- 基础组件优先继承原生元素 Props、使用正确 HTML 元素并转发 ref；不要用 `div + onClick` 模拟 Button。
- Dialog、Popover、Select 等有焦点管理和键盘交互的组件，使用经过验证的 headless primitive 承担交互语义，`packages/ui` 负责 Travel China 的 API、Token 和样式。
- 公开 API 使用少量稳定的 `variant`、`size`、`status` 和组合槽位；先从真实的 Web/Admin 场景提取，不为“也许会用”预造参数。
- `packages/ui/src/index.ts` 是公共边界；应用不得深层导入组件内部文件或底层 primitive。
- 每个组件明确受控/非受控契约、disabled/loading/error/empty 等状态和 ref 指向。

### 不应照搬

Ant 根包当前依赖大量 `@rc-component/*`、主题、图标、动效与工具包，这是其组件覆盖面和公共生态造成的成本。[官方依赖清单](https://github.com/ant-design/ant-design/blob/master/package.json#L1113-L1211) Travel China 不应复制“一种组件一个底层包”的体系，也不需要 Ant 源码中的旧属性兼容、deprecated warning、私有逃生参数和跨大版本迁移层；项目仍在 greenfield 阶段，应先把 API 设计小而一致。

## 4. 样式、构建与包发布

### 官方项目实际做法

Ant Design 使用 `@ant-design/cssinjs` 实现 Token、主题隔离和按组件样式生成，也提供 CSS Variables、SSR 提取和 v6 `zeroRuntime` 预编译 CSS 方案。[主题配置](https://ant.design/docs/react/customize-theme/)；[SSR 样式提取](https://ant.design/docs/react/server-side-rendering/)；[CSS 兼容与 zeroRuntime](https://ant.design/docs/react/compatible-style/)

作为公共 npm 库，它同时产出 CommonJS `lib`、ESM `es`、UMD `dist` 和类型声明，限制 npm 发布文件，并把 `*.css` 标记为 side effect；同时用 size-limit 约束完整 bundle。[根 package.json 的发布字段与体积预算](https://github.com/ant-design/ant-design/blob/master/package.json#L960-L985)

### Travel China 应如何借鉴

- 保留明确的公共导出、React peer dependency、样式入口和可 tree-shake 的导入方式。
- CSS Variables 是设计令牌的单一运行时载体；Tailwind utility 与组件 variant 组合消费它们。
- Web/Admin 都必须在 CI 中实际构建，验证共享包在 Next.js Server/Client Component 边界下可用。
- 只有包体积出现可观察增长时，再为基础组件或两端首屏设置按入口的体积预算。

### 不应照搬

`packages/ui` 是同仓库内部包，第一阶段不需要 UMD、CommonJS/ESM 双产物、独立版本号、npm publish、CSS-in-JS SSR 提取或动态主题算法。多产物发布只会增加构建和调试面；使用 workspace 源码、显式 `exports` 与 Next.js/Turbo 构建即可。

## 5. 文档与 Demo

### 官方项目实际做法

Ant Design 用 dumi 将 `components/*` 识别为组件文档源；每个组件文档声明使用场景、Demo、API、Semantic DOM 和 Design Token。Button 文档直接引用 `demo/*.tsx`，这些 Demo 又被共享测试工具自动发现。[dumi 配置](https://github.com/ant-design/ant-design/blob/master/.dumirc.ts)；[Button 文档源码](https://github.com/ant-design/ant-design/blob/master/components/button/index.en-US.md)

这意味着 Demo 不是装饰截图，而是可执行的组件契约：官方 `demoTest` 会遍历组件 Demo 做 SSR/DOM 快照，`accessibilityTest` 会遍历同一组 Demo 运行 axe。[Demo 测试工具](https://github.com/ant-design/ant-design/blob/master/tests/shared/demoTest.tsx)；[无障碍 Demo 测试工具](https://github.com/ant-design/ant-design/blob/master/tests/shared/accessibilityTest.tsx)

### Travel China 应如何借鉴

每个首批组件至少提供一个可执行 Demo，覆盖默认、主要变体、disabled/loading/error、长中文/英文、键盘焦点和窄宽度。Demo 应直接导入正式组件，并被测试复用，避免维护一套“文档专用假代码”。

第一阶段不引入 dumi 或建设独立门户。使用 Storybook 承载同目录 Stories 和状态矩阵，但不把 Storybook 变成业务 mock 应用或产品路由。

## 6. 测试、无障碍与质量门

### 官方项目实际做法

Ant Design 的质量层次包括：

- 组件行为测试与快照；
- 所有 Demo 的渲染/SSR 测试；
- Testing Library + `jest-axe` 的 Demo 无障碍扫描；
- 默认、暗色、紧凑等主题的截图回归；
- lint、TypeScript、不同 React/产物矩阵、coverage、构建文件检查和 bundle size CI。

证据见 [Button 测试目录](https://github.com/ant-design/ant-design/tree/master/components/button/__tests__)、[无障碍测试实现](https://github.com/ant-design/ant-design/blob/master/tests/shared/accessibilityTest.tsx)、[贡献前检查清单](https://ant.design/docs/react/contributing/)和[主测试工作流](https://github.com/ant-design/ant-design/blob/master/.github/workflows/test.yml)。官方也明确主张测试用户可见行为而不是内部状态。[Testing Library 迁移说明](https://ant.design/docs/blog/testing-migrate-cn/)

### Travel China 的最小质量门

每个基础组件合并前至少满足：

1. TypeScript 类型检查与 lint 通过；
2. Testing Library 行为测试覆盖主要交互、disabled/loading 和 ref/原生属性透传；
3. 交互组件覆盖键盘、焦点进入/返回、Escape、ARIA 名称等关键路径；
4. Demo 运行 axe，无已知严重违规；
5. Web/Admin 消费方构建通过；
6. 视觉影响大的组件在真实主题和关键状态下有少量稳定截图。

axe 只能发现部分问题，不能替代键盘和焦点测试。视觉回归也应从 Button、Input、Dialog、表格密度和真实“城市切片”开始，不要复制 Ant 每次 PR 近 6,000 张、多主题全量截图和自建 OSS 基线系统。[官方视觉回归的规模说明](https://ant.design/docs/blog/visual-regression-cn/)

## 7. 借鉴与不照搬清单

| 主题 | 建议 | Travel China 处理 |
|---|---|---|
| 组件自包含目录 | 借鉴 | 实现、variant、Demo、测试就近组织 |
| Token 语义分层 | 借鉴并简化 | CSS Variables：基础值 → 语义值，组件级 Token 按需增加 |
| 原生 Props、ref、语义 DOM | 借鉴 | 保持 HTML 语义和可组合性，复杂交互封装 headless primitive |
| 单一公共导出边界 | 借鉴 | `packages/ui/src/index.ts` + 明确 `exports`，禁止深层导入 |
| Demo 同时驱动文档与测试 | 借鉴 | 每组件最小状态矩阵，可执行 Demo 复用于 axe/视觉测试 |
| 行为、a11y、视觉分层测试 | 借鉴并缩小 | 关键交互全测，视觉回归只覆盖高价值状态与真实切片 |
| CSS-in-JS Token 运行时 | 不照搬 | 使用既定 Tailwind + CSS Variables |
| Seed/Map/Alias 算法引擎 | 暂不照搬 | 等真实暗色/多品牌需求出现再深化 |
| 大量 `@rc-component/*` 依赖 | 不照搬 | 只为复杂交互引入少量经过验证的 primitive |
| 兼容旧 API 与 deprecated 层 | 不照搬 | greenfield 阶段保持 API 小且一致 |
| `lib`/`es`/`dist`/UMD/npm 发布矩阵 | 不照搬 | 先做内部 workspace 包，不独立发布 |
| dumi 定制官网与全量多主题截图平台 | 不照搬 | 先使用轻量预览与少量关键截图 |

## 8. 对首期搭建的直接建议

把 Ant Design 当作“组件如何成为可验收产品”的参考，而不是视觉风格或代码模板。首期先完成：

1. CSS Variables 设计令牌与 Admin compact 密度作用域；
2. `cn`/variant 工具、统一 focus ring、disabled/loading 规范；
3. Button、Input、Select、Field、Card、Badge、Dialog 和 DataTable 八个首批组件；
4. 每个组件的公开类型、Story、行为测试和 a11y 测试；
5. 用 Web 城市展示、Admin 城市列表和 Admin 城市编辑验证组合能力，再按真实缺口决定后续组件。

这条路线保留了 Ant Design 最有价值的系统性和质量纪律，同时符合 Travel China 的 greenfield、小团队与 `packages/ui` 边界。
