# UI 基础组件库实施规格

## 问题

Travel China 已确认使用两个独立 Next.js 应用，但当前仓库只有目录骨架。Web 需要保留内容与媒体驱动的品牌表现，Admin 需要紧凑、稳定的表格和表单交互；若两个应用分别建立控件，会重复实现状态、键盘、焦点和无障碍行为。

## 目标

建立私有仓库包 `@travel-china/ui`，由 Web 和 Admin 共享语义设计令牌与八个基础组件，并通过城市列表与城市编辑表单验证组件 Seam。

## 范围

- pnpm workspace、Turborepo、共享 TypeScript/ESLint 配置和两个可构建的 Next.js 空应用。
- CSS 变量、Tailwind CSS v4、默认与 compact 密度、Storybook 和组件测试基线。
- Button、Input、Select、Field、Card、Badge、Dialog、DataTable。
- Web 城市列表、Admin 城市列表和 Admin 城市编辑基础表单的静态纵向切片。
- 格式化、lint、类型检查、单元测试、Storybook、双应用构建和三张 Playwright 视觉基线。

## 非目标

- 不接入 Go API、数据库、身份鉴权、发布流程或真实保存。
- 不复制旧 React/Vite 原型源码或运行时配置。
- 不在 `packages/ui` 中加入城市、POI、酒店、路线或发布业务知识。
- 不引入 Ant Design 运行时，不一次性补齐完整组件目录。
- 不实现搜索型 Combobox、多选 Select、远程数据表或 React Hook Form Adapter。

## 约束

- 设计与验收以 [`UI 组件库设计`](../../docs/superpowers/specs/2026-08-09-ui-component-library-design.md) 为准。
- 架构边界以 [`项目启动规格`](../../docs/architecture/project-bootstrap.md) 和 [`系统架构`](../../docs/architecture/system-architecture.md) 为准。
- 领域词汇以 [`CONTEXT.md`](../../CONTEXT.md) 为准。
- Ant Design 只提供工程组织参考，结论记录在 [`ant-design-reference.md`](ant-design-reference.md)。
- `@travel-china/ui` 根入口不得统一声明 `use client`，不得向调用方泄漏 Radix 或 TanStack Table 类型。
- 所有依赖在执行时选择受支持的稳定版，并由 `package.json` 与 `pnpm-lock.yaml` 固定精确版本。

## 验收标准

- **AC-UI-001**：Web 和 Admin 从同一个 `@travel-china/ui` 根入口消费首批基础组件。
- **AC-UI-002**：组件实现不包含城市、POI、酒店、路线或发布流程知识。
- **AC-UI-003**：Tailwind 和基础组件只消费已批准的语义 token，不直接使用品牌色、状态色、圆角或控件尺寸硬编码值。
- **AC-UI-004**：Admin 只通过根布局 `data-density="compact"` 获得紧凑布局，不 fork 组件。
- **AC-UI-005**：Dialog、Select、Field 和 DataTable 的关键键盘、焦点、语义和受控状态通过自动化测试，并保留人工键盘检查步骤。
- **AC-UI-006**：城市切片覆盖正常、Loading、Empty 和 Error 状态。
- **AC-UI-007**：每个组件有 Story，覆盖默认与 compact 密度以及长文本或多语言内容。
- **AC-UI-008**：组件包不依赖业务 API、Next.js 路由、应用词典或全局业务 Store。
- **AC-UI-009**：Storybook 静态构建和两个 Next.js 生产构建均能消费组件包，纯展示组件不迫使页面成为 Client Component。
- **AC-UI-010**：原型只作为视觉与交互参考，仓库不包含从 Vite 原型复制的运行时代码。

## 设计与计划

- [`获批设计`](../../docs/superpowers/specs/2026-08-09-ui-component-library-design.md)
- [`实施计划`](../../docs/superpowers/plans/2026-08-09-ui-component-library.md)

## DataTable 视觉层级细化

按已批准的[DataTable 视觉细化设计](../../docs/superpowers/specs/2026-08-10-data-table-visual-refinement-design.md)的方案 A，仅细化 DataTable 的轻边界、左右 gutter、表格滚动区、独立分页底栏与 Story 行操作呈现。此工作不改变公共 props、受控状态、TanStack Adapter、业务列或分页协议。

## UI 质量门审查修正

Task 27 作为 Task 8 的唯一集中修复轮，修复已确认的可执行缺口：让 `on-first-retry` 在 CI 实际可产出 trace，完整覆盖 UI workflow 自身路径，扩展边界 checker 至所有 workspace consumer、组件 CSS、完整导出形式、裸跨应用包名和 sibling-app 相对导入，并把 mutation suite 接入既有 `check:boundaries`，同时保留 Task 8 的精确 `ui:check` 聚合字符串。该修正只保留一种 Next 16.3 首图 preload 策略，并修复 Task 7 map 状态；不改变视觉基线、产品功能或已关闭 trace/result。

## 最终整分支审查修正

Task 28 是 UI component library 分支的唯一 final whole-branch 修复轮，集中关闭最终审查确认的 Server/RSC Seam、已编译 CSS 语义 token、Admin hydration 视觉基线、CI `patches/**` 路径、DataTable `null` cell、Select 受控 open、Next 生成类型、map lifecycle 和 pnpm 11.21.0 lockfile hermeticity 缺口。修正必须逐项保留真实 RED→GREEN，使用 Next 16.3 bundled 官方文档约定，不修改任何已关闭 trace/result 历史，不改变产品文案、业务领域、三大架构或 Task 8 的精确 `ui:check` 顶层命令字符串。

## 最终 scoped re-review 残留修正

Task 29 仅关闭 final scoped re-review 的三个残留：为 Button-as-Next-Link 组合建立可观察的运行时契约、让 UI workflow 与其可执行配置覆盖 `.gitignore` 和 `.scratch/ui-foundation/**`，以及拒绝 lifecycle map 的重复 ticket/编号行。该 corrective task 不改变产品文案、视觉样式、快照、依赖、Next 生成策略、业务逻辑或既有已关闭 trace/result。

## Button slotted marker 稳定性修正

Task 30 仅修正 Task 29 marker 在 Radix `Slot` child 自带普通 `data-slot` 属性时可被覆盖的问题。共享 Button 必须始终拥有 slotted output 的 `data-slot="button"`，同时保持既有 class/style、事件、refs、children 与 loading 契约；不改页面文案、样式、视觉基线或任何已关闭记录。

## UI trace source 可移植性修正

Task 31 修复已关闭 UI trace 的 source references 指向已清理、未跟踪的 SDD 临时文件，导致干净 Git checkout 无法进行 `--check-git` 验证的问题。保留已关闭 trace/result 的不可变历史，在其原引用路径建立最小、可追踪的 Markdown 兼容归档；归档只记录重建来源、原始意图/结论和权威 trace 或 Git 指针，不伪造原始命令输出。质量证明必须来自 implementation commit 的无 hardlink、本地 detached clean clone，覆盖 01–31 的所有 trace、每个 validator-reachable SDD source reference 的 Git 跟踪状态，以及格式与边界质量门；不改变运行时、快照、依赖或 sibling SDD effort。经明确授权，Task 25 已存在的 sibling Task 1 brief 仅原样纳入 Git，以满足其历史 source reference；不修改其内容或 sibling 的其他文件。

## Trace archive tool compatibility 修正

Task 32 supersedes Task 31's tool-policy conclusions without rewriting its closed history. The standard SDD workspace helper writes `.superpowers/sdd/.gitignore` as exactly `*`; durable trace archives remain portable because they are tracked, not because ignore negations preserve them. A load-bearing quality-policy test will enumerate all closed UI trace SDD references, require them to exist and be Git tracked, require temporary artifacts to remain ignored, and exercise a helper roundtrip without a dirty worktree. The UI workflow must trigger when trace/archive policy inputs change. Task 32 also records the prior Task 31 RED command as semantically inaccurate: it described a direct failing validator with exit code zero; Task 32 keeps the immutable history and records a real nonzero/wrapped RED instead.

## Trace archive roundtrip enforcement 修正

Task 33 supersedes only the insufficient executable-proof conclusion in Task 32, without altering any closed Task 31/32 ticket, task, or result. The quality-policy suite must run a real `sdd-workspace`/`review-package` roundtrip inside an isolated temporary Git repository via a repository-versioned helper contract, so a future helper that rewrites a non-standard ignore file fails the gate. Trace SDD source references must be canonical repository-relative paths below `.superpowers/sdd`, with traversal, noncanonical paths, and Git pathspec metacharacters rejected before literal Git pathspec operations. Task 33's result must durably record no-hardlinks detached-clone proof for validators 01–33 and the full required gates.

## Trace archive proof gaps 修正

Task 34 supersedes only Task 33's remaining proof gaps, preserving closed Task31–33 ticket/task/result history. Its isolated helper test first tracks the exact-star SDD ignore file, then runs the v1 review-package/sdd-workspace path and proves the tracked bytes/blob and status remain unchanged while the review artifact stays ignored. SDD source collection must recognize only the exact `.superpowers/sdd` path segment, retaining rejection of malformed SDD values without treating non-SDD filenames as SDD refs. The Task34 trace records explicit durable command, exit-code, count, gate, and clean-status evidence for all 34 validators and a no-hardlinks detached clone through a pre-close evidence commit followed by an immutable close commit.

## Multi-run SDD path normalization 修正

Task 35 corrects only the multi-run separator normalization missed by Task34. Closed trace source collection must identify malformed SDD candidates such as `./.superpowers//sdd/archive.md` and `./.superpowers/sdd//archive.md`, so canonicalization rejects them before they can be silently omitted. The correction is limited to global slash normalization and a regression test; it preserves the closed Task31–34 history, helper behavior, runtime, dependencies, and visual output.
