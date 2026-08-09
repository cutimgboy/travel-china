# Travel China UI 组件库 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立由 Web 与 Admin 共同消费的 `@travel-china/ui` 私有基础组件库，用八个基础组件和城市纵向切片验证设计令牌、密度、无障碍与 Server/Client Seam。

**Architecture:** 根 pnpm/Turbo 工作区管理两个独立 Next.js 应用和共享包；`packages/ui` 只公开项目自有组件 Interface 与一个 CSS 入口，Radix 和 TanStack Table 作为内部 Adapter。Web 保留默认密度和品牌组合，Admin 只在根布局设置 compact 密度；城市业务组合分别留在两个应用的 feature Module。

**Tech Stack:** pnpm、Turborepo、Next.js App Router、React、TypeScript、Tailwind CSS v4、Radix Primitives、TanStack Table、class-variance-authority、Storybook、Vitest、Testing Library、axe-core、Playwright、ESLint、Prettier

## Global Constraints

- 事实来源按 [`docs/README.md`](../../README.md)、[`CONTEXT.md`](../../../CONTEXT.md)、[`project-bootstrap.md`](../../architecture/project-bootstrap.md)、[`system-architecture.md`](../../architecture/system-architecture.md)、[`UI 组件库设计`](../specs/2026-08-09-ui-component-library-design.md) 和 [活动实施规格](../../../.scratch/ui-foundation/spec.md) 的顺序读取。
- 旧 React/Vite 原型只用于视觉、交互和静态资源参考；禁止复制其运行时、组件源码、路由或状态实现。
- 依赖使用执行当日受支持的稳定版，通过 `pnpm add --save-exact` 固定；不得在稳定架构文档中写依赖版本，精确版本只由清单和 lockfile 持有。
- `packages/ui` 只暴露 `@travel-china/ui` 与 `@travel-china/ui/styles.css`；应用不得深层导入，也不得从公共 Interface 看见 Radix 或 TanStack 类型。
- `packages/ui/src/index.ts` 不得统一写 `use client`；交互组件只在最小实现文件声明客户端边界。
- 基础组件只消费 semantic 与 density token。原始品牌色可以存在 `primitive.css`，不得直接出现在组件样式文件。
- Web/Admin 业务 fixture、列定义、状态映射和表单状态留在各自 `features/`，不得进入共享包。
- 所有实现 ticket 使用 `tracing-code-changes`：先创建并校验对应 `task.json`，实现提交带任务中写明的固定 `Task-ID` trailer，验证后创建 `result.json` 并以独立的 trace-close 提交关闭。
- 每个任务严格执行测试先行。若预期失败没有出现，先检查测试是否真的覆盖新行为；不得在绿灯基线上直接写实现。
- 使用 `apply_patch` 修改文件；删除目录占位 `.gitkeep` 时仅删除已有真实文件取代的那个占位，不触碰无关骨架。
- 保留用户已有变更。开始每个 ticket 前运行 `git status --short`；发现重叠变更时停止该 ticket 并说明具体路径。

---

## Planned File Ownership

```text
travel-china/
├── .gitignore                           # Node/Next/Storybook/Playwright 产物
├── package.json                         # 工作区命令与固定工具版本
├── pnpm-workspace.yaml                  # apps/* 与 packages/*
├── pnpm-lock.yaml                       # 唯一 Node lockfile
├── turbo.json                           # build/lint/typecheck/test/storybook 任务图
├── tsconfig.json                        # 根 project references
├── eslint.config.mjs                    # 根共享 lint 入口
├── prettier.config.mjs                  # 格式与 Tailwind class 排序
├── postcss.config.mjs                   # 不创建；每个 Next app 和 Storybook 自持入口
├── playwright.config.ts                 # 双应用视觉回归
├── Makefile                             # ui-check 与前端便捷命令
├── scripts/check-frontend-boundaries.mjs# 工作区和共享包静态边界检查
├── apps/
│   ├── web/
│   │   ├── app/layout.tsx
│   │   ├── app/page.tsx
│   │   ├── app/globals.css
│   │   ├── app/[locale]/cities/page.tsx
│   │   ├── features/city/city-list.tsx
│   │   ├── features/city/city-list.test.tsx
│   │   ├── features/city/cities.fixture.ts
│   │   ├── tests/city-visual.spec.ts
│   │   ├── public/images/cities/{beijing,shanghai,chongqing}.jpg
│   │   ├── eslint.config.mjs
│   │   ├── next.config.ts
│   │   ├── postcss.config.mjs
│   │   ├── tsconfig.json
│   │   └── package.json
│   └── admin/
│       ├── app/layout.tsx
│       ├── app/page.tsx
│       ├── app/globals.css
│       ├── app/admin/layout.tsx
│       ├── app/admin/cities/page.tsx
│       ├── features/city-management/city-management-screen.tsx
│       ├── features/city-management/city-management-screen.test.tsx
│       ├── features/city-management/city-edit-form.tsx
│       ├── features/city-management/cities.fixture.ts
│       ├── tests/city-visual.spec.ts
│       ├── eslint.config.mjs
│       ├── next.config.ts
│       ├── postcss.config.mjs
│       ├── tsconfig.json
│       └── package.json
├── packages/
│   ├── config/
│   │   ├── eslint/base.mjs
│   │   ├── eslint/next.mjs
│   │   ├── typescript/base.json
│   │   ├── typescript/nextjs.json
│   │   ├── typescript/react-library.json
│   │   └── package.json
│   ├── testing/
│   │   └── package.json                # Playwright workspace owner
│   └── ui/
│       ├── .storybook/main.ts
│       ├── .storybook/preview.ts
│       ├── .storybook/preview.css
│       ├── src/components/{badge,button,card,data-table,dialog,field,input,select}/
│       ├── src/internal/compose-refs.ts
│       ├── src/internal/merge-classes.ts
│       ├── src/styles/{primitive,semantic,density,globals}.css
│       ├── src/test/a11y.ts
│       ├── src/test/setup.ts
│       ├── src/foundation.stories.tsx
│       ├── src/index.ts
│       ├── src/styles.css
│       ├── package.json
│       ├── tsconfig.json
│       └── vitest.config.ts
└── .github/workflows/ui.yml
```

组件目录只在真实需要时增加 `*.types.ts`。每个组件必须保留 `implementation + styles + test + stories + index` 的 Locality；应用只能从包根入口导入。

---

## Acceptance Coverage Matrix

| Acceptance | Implemented by | Primary evidence |
|---|---|---|
| AC-UI-001 | Tasks 2, 7, 8 | 双应用根入口导入扫描与生产构建 |
| AC-UI-002 | Tasks 3–8 | 公共类型评审与业务词汇边界扫描 |
| AC-UI-003 | Tasks 2–6, 8 | token 契约、对比度测试和硬编码扫描 |
| AC-UI-004 | Tasks 2, 7, 8 | Admin 根密度 scope、feature 测试和 compact 截图 |
| AC-UI-005 | Tasks 4–6, 8 | Field/Select/Dialog/DataTable 行为、axe 与人工键盘检查 |
| AC-UI-006 | Tasks 6–8 | 组件状态 Stories、城市 feature 测试与确定性状态路由 |
| AC-UI-007 | Tasks 2–6, 8 | 每个组件 Story、密度 global、长文本 fixture 和静态构建 |
| AC-UI-008 | Tasks 2–8 | 依赖/导入/第三方类型与应用反向依赖扫描 |
| AC-UI-009 | Tasks 1, 2, 7, 8 | Next 包转译、Server/Client 边界扫描和双应用生产构建 |
| AC-UI-010 | Tasks 7, 8 | 只复制三张批准的静态图片、Vite 文件扫描和源/目标哈希 |

---

### Task 1: 初始化 pnpm/Turbo 与两个 Next.js 应用

**Trace:** `ui-foundation/01-bootstrap-frontend-workspace`

**Files:**

- Create: `package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml`, `turbo.json`, `tsconfig.json`
- Create: `eslint.config.mjs`, `prettier.config.mjs`, `.gitignore`, `Makefile`
- Create: `scripts/check-frontend-boundaries.mjs`
- Create: `packages/config/package.json`, `packages/config/eslint/base.mjs`, `packages/config/eslint/next.mjs`
- Create: `packages/config/typescript/base.json`, `packages/config/typescript/nextjs.json`, `packages/config/typescript/react-library.json`
- Create: `apps/web/{package.json,tsconfig.json,eslint.config.mjs,next.config.ts,next-env.d.ts,postcss.config.mjs}`
- Create: `apps/web/app/{layout.tsx,page.tsx,globals.css}`
- Create: `apps/admin/{package.json,tsconfig.json,eslint.config.mjs,next.config.ts,next-env.d.ts,postcss.config.mjs}`
- Create: `apps/admin/app/{layout.tsx,page.tsx,globals.css}`
- Delete: `packages/config/.gitkeep`
- Delete: `scripts/.gitkeep`

**Interfaces:**

- Consumes: project bootstrap frontend architecture and current stable package registry releases.
- Produces: root commands `pnpm build`, `pnpm lint`, `pnpm typecheck`, `pnpm test`; package names `@travel-china/web`, `@travel-china/admin`, `@travel-china/config`.
- Preserves: Web/Admin are independent deployables; no application imports the other application.

- [ ] **Step 1: Create and validate the trace contract**

Read the ticket, trace schemas and workflow. Record the actual 40-character `git rev-parse HEAD` result in `.trace/ui-foundation/01-bootstrap-frontend-workspace/task.json`; map the ticket acceptance statements to stable `REQ-*`, `AC-*` and `STEP-*` IDs. Validate:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root .
```

Expected: exit 0. Then set the ticket to `claimed` and task to `in-progress` according to the trace workflow.

- [ ] **Step 2: Write the failing workspace boundary check**

Create `scripts/check-frontend-boundaries.mjs` with Node assertions that load the three workspace `package.json` files, assert their fixed names, assert both Next configs contain `@travel-china/ui` in `transpilePackages`, and recursively reject imports beginning with `@travel-china/web/` from Admin or `@travel-china/admin/` from Web.

Run:

```bash
node scripts/check-frontend-boundaries.mjs
```

Expected: non-zero because the package manifests and Next configs do not exist yet. The error must name the first missing path.

- [ ] **Step 3: Add the root workspace contract**

Create the root `package.json` with this script Interface before installing exact dependencies:

```json
{
  "name": "travel-china",
  "private": true,
  "packageManager": "pnpm@11.21.0",
  "engines": { "node": ">=22.0.0" },
  "scripts": {
    "build": "turbo run build",
    "dev": "turbo run dev",
    "format": "prettier --write .",
    "format:check": "prettier --check .",
    "lint": "turbo run lint",
    "test": "turbo run test",
    "typecheck": "turbo run typecheck",
    "check:boundaries": "node scripts/check-frontend-boundaries.mjs"
  }
}
```

Create `pnpm-workspace.yaml` with `apps/*` and `packages/*`. Create `turbo.json` with `build` depending on `^build`, cache outputs `.next/**`, `dist/**` and `storybook-static/**`, and with `lint`, `typecheck`, `test` depending on their upstream equivalents. Mark `dev` persistent and uncached.

Install the root toolchain without floating ranges:

```bash
pnpm add -Dw --save-exact turbo typescript eslint prettier prettier-plugin-tailwindcss
```

Expected: `package.json` contains exact versions and `pnpm-lock.yaml` is created.

- [ ] **Step 4: Add shared TypeScript and ESLint configuration**

Create `@travel-china/config` with explicit exports:

```json
{
  "name": "@travel-china/config",
  "private": true,
  "type": "module",
  "exports": {
    "./eslint/base": "./eslint/base.mjs",
    "./eslint/next": "./eslint/next.mjs",
    "./typescript/base.json": "./typescript/base.json",
    "./typescript/nextjs.json": "./typescript/nextjs.json",
    "./typescript/react-library.json": "./typescript/react-library.json"
  }
}
```

Use strict TypeScript settings in `base.json`: `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `useUnknownInCatchVariables`, `moduleResolution: "Bundler"`, `verbatimModuleSyntax`, `isolatedModules`, `resolveJsonModule`, `skipLibCheck: false`. `nextjs.json` adds DOM libs, `jsx: "preserve"`, `noEmit`, `incremental` and the Next plugin. `react-library.json` uses `jsx: "react-jsx"`, DOM libs and `noEmit`.

Install `eslint-config-next` exactly into the config package:

```bash
pnpm --filter @travel-china/config add --save-exact eslint-config-next typescript-eslint
```

Export a flat `nextConfig` from `eslint/next.mjs` by composing `eslint-config-next/core-web-vitals` and `eslint-config-next/typescript`; add ignores for `.next`, `storybook-static` and generated files. The root `eslint.config.mjs` re-exports the shared base configuration.

- [ ] **Step 5: Add minimal Web and Admin applications**

Create both package manifests with `dev`, `build`, `lint`, `typecheck`, and a no-tests-success command `vitest run --passWithNoTests`. Web runs port 3000; Admin runs port 3001. Install exact runtime and build dependencies:

```bash
pnpm --filter @travel-china/web add --save-exact next react react-dom
pnpm --filter @travel-china/web add -D --save-exact '@travel-china/config@workspace:*' @types/node @types/react @types/react-dom tailwindcss @tailwindcss/postcss vitest
pnpm --filter @travel-china/admin add --save-exact next react react-dom
pnpm --filter @travel-china/admin add -D --save-exact '@travel-china/config@workspace:*' @types/node @types/react @types/react-dom tailwindcss @tailwindcss/postcss vitest
```

Both `next.config.ts` files must export:

```ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  transpilePackages: ["@travel-china/ui"],
};

export default nextConfig;
```

Both PostCSS configs use only `@tailwindcss/postcss`. Each app `eslint.config.mjs` exports `nextConfig` from `@travel-china/config/eslint/next`. Each root layout imports `./globals.css`, declares `lang="zh-CN"`, and renders its own plain product name. `app/page.tsx` remains a Server Component and contains no UI-library import yet. `.gitignore` excludes `node_modules`, `.turbo`, `.next`, `storybook-static`, `coverage`, `playwright-report`, `test-results` and local environment files while preserving `.env.example`.

- [ ] **Step 6: Run the workspace checks and build both consumers**

```bash
pnpm check:boundaries
pnpm format
pnpm lint
pnpm typecheck
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/admin build
```

Expected: every command exits 0; boundary output reports three valid workspace packages and no cross-app imports.

- [ ] **Step 7: Commit implementation and close the trace**

Commit all Task 1 implementation files, human status update and `task.json` with:

```text
Task-ID: ui-foundation/01-bootstrap-frontend-workspace
```

Create `result.json` from actual files, commits and fresh validation output; resolve the ticket; run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root . --check-git
```

Then commit only the closing record/status as:

```text
chore(trace): close ui-foundation/01-bootstrap-frontend-workspace
```

---

### Task 2: 建立 `@travel-china/ui` Harness 与设计令牌

**Trace:** `ui-foundation/02-build-ui-harness-and-tokens`

**Files:**

- Create: `packages/ui/package.json`, `packages/ui/tsconfig.json`, `packages/ui/vitest.config.ts`
- Create: `packages/ui/.storybook/{main.ts,preview.ts,preview.css}`
- Create: `packages/ui/src/{index.ts,styles.css,foundation.stories.tsx}`
- Create: `packages/ui/src/internal/{merge-classes.ts,merge-classes.test.ts,compose-refs.ts,compose-refs.test.ts}`
- Create: `packages/ui/src/styles/{primitive.css,semantic.css,density.css,globals.css,tokens.test.ts}`
- Create: `packages/ui/src/test/{setup.ts,a11y.ts}`
- Modify: `apps/web/package.json`, `apps/web/app/globals.css`
- Modify: `apps/admin/package.json`, `apps/admin/app/globals.css`
- Modify: `tsconfig.json`
- Delete: `packages/ui/.gitkeep`

**Interfaces:**

- Consumes: Tailwind v4 CSS processor, shared React library TypeScript config, design anchors `#C41E3A` and decorative `#D4AF37`.
- Produces: `@travel-china/ui`, `@travel-china/ui/styles.css`, `mergeClasses`, `composeRefs`, Storybook and Vitest commands.
- Preserves: primitive tokens are private visual material; components and Tailwind utilities consume semantic/density tokens only.

- [ ] **Step 1: Create and validate the trace contract**

Create `.trace/ui-foundation/02-build-ui-harness-and-tokens/task.json` from the ticket using the current HEAD as baseline, validate it, then claim the ticket. Expected validation exit: 0.

- [ ] **Step 2: Write failing utility and token contract tests**

Write these tests before their implementations:

```ts
// merge-classes.test.ts
expect(mergeClasses("px-2", false && "hidden", "px-4")).toBe("px-4");

// compose-refs.test.ts
expect(objectRef.current).toBe(node);
expect(callbackRef).toHaveBeenCalledWith(node);

// tokens.test.ts
expect(semanticCss).toContain("--color-action-primary:");
expect(densityCss).toContain('[data-density="compact"]');
expect(densityCss).not.toMatch(/--color-|--radius-|--shadow-/);
expect(componentSources).not.toMatch(/#[0-9a-f]{3,8}|var\(--palette-/i);
expect(contrast("--color-action-primary", "--color-on-action-primary")).toBeGreaterThanOrEqual(4.5);
expect(contrast("--color-status-danger", "--color-on-status-danger")).toBeGreaterThanOrEqual(4.5);
```

Run:

```bash
pnpm --filter @travel-china/ui test
```

Expected: non-zero because the package, utilities and token files do not yet exist.

- [ ] **Step 3: Create the private UI package and exact dependency set**

Use this package export and script contract:

```json
{
  "name": "@travel-china/ui",
  "private": true,
  "type": "module",
  "exports": {
    ".": "./src/index.ts",
    "./styles.css": "./src/styles.css"
  },
  "scripts": {
    "build": "tsc --noEmit",
    "build-storybook": "storybook build",
    "lint": "eslint .",
    "storybook": "storybook dev -p 6006",
    "test": "vitest run",
    "test:watch": "vitest",
    "typecheck": "tsc --noEmit"
  },
  "peerDependencies": {
    "react": ">=19",
    "react-dom": ">=19"
  }
}
```

Install exact internal runtime and test dependencies:

```bash
pnpm --filter @travel-china/ui add --save-exact @radix-ui/react-dialog @radix-ui/react-select @radix-ui/react-slot @tanstack/react-table class-variance-authority clsx tailwind-merge
pnpm --filter @travel-china/ui add -D --save-exact '@travel-china/config@workspace:*' react react-dom @types/react @types/react-dom vitest jsdom @vitejs/plugin-react @testing-library/react @testing-library/user-event @testing-library/jest-dom axe-core storybook @storybook/nextjs-vite @storybook/addon-a11y @storybook/addon-docs tailwindcss
pnpm --filter @travel-china/web add --save-exact '@travel-china/ui@workspace:*'
pnpm --filter @travel-china/admin add --save-exact '@travel-china/ui@workspace:*'
```

- [ ] **Step 4: Implement the test Harness and internal helpers**

Configure Vitest with React plugin, `environment: "jsdom"`, `setupFiles: ["./src/test/setup.ts"]`, CSS enabled, and test globs under `src/**/*.test.{ts,tsx}`. Setup imports `@testing-library/jest-dom/vitest`, calls Testing Library cleanup after every test, and provides deterministic `matchMedia`, `ResizeObserver`, `PointerEvent`, and pointer-capture shims required by Radix.

Extend the root `tsconfig.json` project references with `packages/ui` so editor and explicit project builds see the new package.

Implement `mergeClasses` exactly as the stable composition of `clsx` and `tailwind-merge`:

```ts
export function mergeClasses(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
```

Implement `composeRefs<T>` so callback refs and mutable object refs receive the same value and receive `null` during cleanup. Add `expectNoA11yViolations(container)` using `axe.run(container)` and an assertion over `results.violations`.

- [ ] **Step 5: Implement token layers and the Tailwind semantic bridge**

Create primitive scales for neutral, brand, success, warning, danger and information colors; 4px spacing; type; radius; border; shadow; z-index; and motion. The brand action anchor is exactly `#C41E3A`; `#D4AF37` remains decorative and must not map to body text, link, action, focus or sole status tokens. Map the scales in `semantic.css` to the approved surface, text, border, action, status, focus, radius and shadow names. In `tokens.test.ts`, parse and recursively resolve custom properties, calculate WCAG relative luminance, and assert every foreground/background action and status pair is at least 4.5:1 plus every focus/border indicator pair is at least 3:1.

The density public contract is fixed:

```css
:root {
  --control-height-sm: 2rem;
  --control-height-md: 2.5rem;
  --control-height-lg: 3rem;
  --control-padding-x-sm: 0.75rem;
  --control-padding-x-md: 1rem;
  --control-padding-x-lg: 1.25rem;
  --table-row-height: 3rem;
  --density-gap: 1rem;
}

[data-density="compact"] {
  --control-height-sm: 1.75rem;
  --control-height-md: 2rem;
  --control-height-lg: 2.5rem;
  --control-padding-x-sm: 0.5rem;
  --control-padding-x-md: 0.75rem;
  --control-padding-x-lg: 1rem;
  --table-row-height: 2.5rem;
  --density-gap: 0.75rem;
}
```

`styles.css` imports the four layers and declares `@theme inline` aliases such as `--color-surface`, `--color-text`, `--color-border`, `--color-action-primary`, `--color-danger`, `--radius-control` and `--shadow-overlay`. No component may consume `--palette-*`.

- [ ] **Step 6: Wire Tailwind source detection and Storybook**

In each app `globals.css`, use this portable structure with the app-relative source path adjusted only where necessary:

```css
@import "tailwindcss" source("..");
@import "@travel-china/ui/styles.css";
@source "../../../packages/ui/src";
```

Storybook `.storybook/preview.css` imports Tailwind with `source("../src")` and then `../src/styles.css`. `main.ts` uses `@storybook/nextjs-vite`, discovers `../src/**/*.stories.@(ts|tsx)`, and enables docs and a11y addons. `preview.ts` imports the CSS, exposes `density` global values `default`/`compact`, and wraps every story in a `div` whose `data-density` is set only for compact.

Add `foundation.stories.tsx` showing semantic colors, control heights and both density scopes without importing application code.

- [ ] **Step 7: Verify Harness, styles and both consumers**

```bash
pnpm --filter @travel-china/ui test
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui build-storybook
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/admin build
pnpm check:boundaries
```

Expected: all commands exit 0; token tests prove compact changes density only and component source contains no hex or primitive-token consumption.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/02-build-ui-harness-and-tokens`. Build `result.json` from fresh evidence, resolve the ticket, pass Git-aware trace validation, then create `chore(trace): close ui-foundation/02-build-ui-harness-and-tokens`.

---

### Task 3: 实现 Button、Card 与 Badge

**Trace:** `ui-foundation/03-build-presentational-primitives`

**Files:**

- Create: `packages/ui/src/components/button/{button.tsx,button.styles.ts,button.test.tsx,button.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/card/{card.tsx,card.styles.ts,card.test.tsx,card.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/badge/{badge.tsx,badge.styles.ts,badge.test.tsx,badge.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: semantic/density Tailwind utilities, Radix Slot, `mergeClasses`, native button and div attributes.
- Produces: `Button`, `ButtonProps`, `Card`, `CardHeader`, `CardContent`, `CardFooter`, `Badge`, `BadgeProps`.
- Preserves: no city/statistics/publishing variants; Card is structural and non-interactive by default.

- [ ] **Step 1: Create and validate the trace contract**

Create and validate `.trace/ui-foundation/03-build-presentational-primitives/task.json` against the claimed ticket and current baseline. Expected: exit 0 before component files change.

- [ ] **Step 2: Write failing Button behavior and a11y tests**

Cover these observable behaviors:

```tsx
it("keeps native submit behavior", async () => {
  const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());
  render(<form onSubmit={onSubmit}><Button type="submit">保存</Button></form>);
  await user.click(screen.getByRole("button", { name: "保存" }));
  expect(onSubmit).toHaveBeenCalledOnce();
});

it("blocks repeat activation while loading", async () => {
  const onClick = vi.fn();
  render(<Button loading onClick={onClick}>保存</Button>);
  const button = screen.getByRole("button", { name: "保存" });
  expect(button).toHaveAttribute("aria-busy", "true");
  await user.click(button);
  expect(onClick).not.toHaveBeenCalled();
});

it("requires an accessible name for icon-only usage", async () => {
  const { container } = render(<Button size="icon" aria-label="关闭"><span aria-hidden>×</span></Button>);
  expect(screen.getByRole("button", { name: "关闭" })).toBeVisible();
  await expectNoA11yViolations(container);
});
```

Also cover `primary`, `secondary`, `outline`, `ghost`, `destructive`, sizes, disabled, ref forwarding, custom class merging and `asChild` link semantics.

Run `pnpm --filter @travel-china/ui test -- button.test.tsx`. Expected: missing-module failure.

- [ ] **Step 3: Implement the Button public contract and minimal styles**

Use the following project-owned public types; do not export CVA or Radix types. The discriminated union prevents callers from putting native disabled/type semantics on a slotted link:

```ts
export type ButtonVariant =
  | "primary"
  | "secondary"
  | "outline"
  | "ghost"
  | "destructive";

export type ButtonSize = "sm" | "md" | "lg" | "icon";

interface ButtonVisualProps {
  disabled?: boolean;
  loading?: boolean;
  size?: ButtonSize;
  variant?: ButtonVariant;
}

type NativeButtonProps = ButtonVisualProps &
  React.ButtonHTMLAttributes<HTMLButtonElement> & {
    asChild?: false;
  };

type SlottedButtonProps = Omit<
  React.HTMLAttributes<HTMLElement>,
  "children"
> &
  Omit<ButtonVisualProps, "disabled"> & {
    asChild: true;
    children: React.ReactElement;
    disabled?: never;
  };

export type ButtonProps = NativeButtonProps | SlottedButtonProps;
```

Implement a `forwardRef` component. For native buttons, pass `disabled={disabled || loading}`. For a slotted child, set `aria-disabled` and intercept activation while disabled/loading rather than passing an invalid native `disabled` attribute. Always retain visible children so the accessible name does not disappear during loading; add an `aria-hidden` spinner and `aria-busy`.

All variant class strings must be complete static strings in `button.styles.ts`. Heights/padding use density variables; colors/radius/focus use semantic aliases. Never interpolate class fragments from props.

- [ ] **Step 4: Write failing Card and Badge tests**

Card tests assert structural composition, custom element attributes and the absence of implicit `role="button"`/`tabIndex`. Badge tests cover all six variants, visible text and axe:

```tsx
render(<Badge variant="success">已发布</Badge>);
expect(screen.getByText("已发布")).toHaveAttribute("data-variant", "success");
```

Run `pnpm --filter @travel-china/ui test -- card.test.tsx badge.test.tsx`. Expected: missing-module failures.

- [ ] **Step 5: Implement Card and Badge**

Card exports four ref-forwarding structural elements whose default tags are `div` and whose styles use surface, border, container-radius and shadow semantic tokens. No Card prop adds click behavior.

Badge uses this public contract:

```ts
export type BadgeVariant =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger"
  | "brand";

export interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant;
}
```

Each variant maps to a full static semantic class string. Do not embed a business label or status dictionary.

- [ ] **Step 6: Add complete component Stories**

Button Stories: all variants/sizes, loading, disabled, icon-only, `asChild`, long Chinese and English labels, default and compact globals. Card Stories: header/content/footer composition and a real anchor inside the content. Badge Stories: six variants with text, Chinese/English/Russian fixtures and compact density. Add keyboard usage notes in Story descriptions.

- [ ] **Step 7: Verify exports, behavior and Storybook**

```bash
pnpm --filter @travel-china/ui test -- button.test.tsx card.test.tsx badge.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
```

Expected: all exit 0; `src/index.ts` explicitly re-exports only project symbols from each component `index.ts`.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/03-build-presentational-primitives`. Generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/03-build-presentational-primitives`.

---

### Task 4: 实现 Input 与 Field

**Trace:** `ui-foundation/04-build-form-primitives`

**Files:**

- Create: `packages/ui/src/components/input/{input.tsx,input.styles.ts,input.test.tsx,input.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/field/{field.tsx,field.styles.ts,field.test.tsx,field.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: native input attributes, React `useId`, semantic/density styles, `mergeClasses`.
- Produces: `Input`, `InputProps`, `InputSize`, `Field`, `FieldProps`.
- Preserves: Input owns no validation rule; Field owns no schema, form library, API error parsing or business formatting.

- [ ] **Step 1: Create and validate the trace contract**

Create `.trace/ui-foundation/04-build-form-primitives/task.json`, validate against the current baseline, then claim the ticket. Expected: exit 0.

- [ ] **Step 2: Write failing Input tests**

Test passthrough and state on the actual native element:

```tsx
render(
  <Input
    name="slug"
    type="text"
    inputMode="url"
    autoComplete="off"
    invalid
    prefix={<span aria-hidden>／</span>}
  />,
);

const input = screen.getByRole("textbox");
expect(input).toHaveAttribute("name", "slug");
expect(input).toHaveAttribute("inputmode", "url");
expect(input).toHaveAttribute("aria-invalid", "true");
expect(input).toHaveAttribute("autocomplete", "off");
```

Also cover suffix, `sm/md/lg`, disabled, ref forwarding, caller-provided `aria-describedby`, and decoration not entering the accessible name. Run the focused test; expected: missing-module failure.

- [ ] **Step 3: Implement Input**

Use a wrapper only when a prefix or suffix is present. The public contract is:

```ts
export type InputSize = "sm" | "md" | "lg";

export interface InputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, "size" | "prefix"> {
  invalid?: boolean;
  inputSize?: InputSize;
  prefix?: React.ReactNode;
  suffix?: React.ReactNode;
}
```

Forward every native field to `<input>`, merge caller ARIA attributes, and set `aria-invalid` only when `invalid` is true or the caller supplied it. Decorations are rendered in `aria-hidden` containers and never replace a label. Use semantic/density classes only.

- [ ] **Step 4: Write failing Field association tests**

Use the final intended API in the first test:

```tsx
render(
  <Field
    label="城市名称"
    description="用于前台展示"
    error="请输入城市名称"
    invalid
    required
  >
    <Input name="name" />
  </Field>,
);

const input = screen.getByRole("textbox", { name: /城市名称/ });
expect(input).toBeRequired();
expect(input).toHaveAccessibleDescription("用于前台展示 请输入城市名称");
expect(input).toHaveAttribute("aria-invalid", "true");
expect(screen.getByRole("alert")).toHaveTextContent("请输入城市名称");
```

Also cover caller-supplied id, description-only, error-only, no description/error, focus by clicking label, stable ids across rerender and axe. Expected initial run: missing-module failure.

- [ ] **Step 5: Implement Field as a deep association Module**

Keep its public Interface independent from Input so a Select can be the control:

```ts
export interface FieldControlProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  id?: string;
  required?: boolean;
}

export interface FieldProps extends React.HTMLAttributes<HTMLDivElement> {
  children: React.ReactElement<FieldControlProps>;
  description?: React.ReactNode;
  error?: React.ReactNode;
  invalid?: boolean;
  label: React.ReactNode;
  required?: boolean;
}
```

`Field` declares `use client`, generates one `useId`, preserves an existing child id, clones exactly one control with merged `id`, `required`, `aria-invalid` and `aria-describedby`, and renders the matching label/description/error elements. The error uses `role="alert"`; required adds both native required state and localized-neutral visual `aria-hidden` marker. Joining description ids must preserve any caller-provided `aria-describedby` tokens.

- [ ] **Step 6: Add Input and Field Stories**

Cover raw Input sizes/decorations/disabled/invalid and composed Field normal/required/description/error states. Include long English text and Thai control text, both densities, and explicit keyboard/focus notes. No Story imports React Hook Form or an application dictionary.

- [ ] **Step 7: Verify form semantics and public exports**

```bash
pnpm --filter @travel-china/ui test -- input.test.tsx field.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
```

Expected: all exit 0; label, description, error, required and focus associations pass in jsdom and axe has no violations.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/04-build-form-primitives`; produce and validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/04-build-form-primitives`.

---

### Task 5: 用 Radix Adapter 实现 Select 与 Dialog

**Trace:** `ui-foundation/05-build-select-and-dialog`

**Files:**

- Create: `packages/ui/src/components/select/{select.tsx,select.styles.ts,select.test.tsx,select.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/dialog/{dialog.tsx,dialog.styles.ts,dialog.test.tsx,dialog.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: internal Radix Select/Dialog primitives, semantic/density styles, project Button/Input/Field composition.
- Produces: high-level project types `SelectOption`, `SelectGroup`, `SelectProps`, `DialogProps`, plus `Select` and `Dialog`.
- Preserves: no Radix type exports; Select remains single-choice; Dialog owns no confirmation or publishing workflow.

- [ ] **Step 1: Create and validate the trace contract**

After Tasks 3 and 4 are closed, create and validate `.trace/ui-foundation/05-build-select-and-dialog/task.json`, record both trace dependencies, and claim the ticket. Expected validation exit: 0.

- [ ] **Step 2: Write failing Select keyboard and state tests**

Use a high-level data Interface rather than exposing Radix subcomponents:

```tsx
const options = [
  { value: "low", label: "低" },
  { value: "medium", label: "中" },
  { value: "high", label: "高", disabled: true },
];

render(
  <Select
    aria-label="状态"
    options={options}
    placeholder="请选择状态"
    onValueChange={onValueChange}
  />,
);

await user.click(screen.getByRole("combobox", { name: "状态" }));
await user.keyboard("[ArrowDown][Enter]");
expect(onValueChange).toHaveBeenCalledWith("low");
```

Cover default and controlled value, groups, disabled options, placeholder, Escape, focus return, forwarded `id`/required/ARIA from Field, and axe. Run the focused test; expected: missing-module failure.

- [ ] **Step 3: Implement the project-owned Select Interface**

Public types are fixed as:

```ts
export interface SelectOption {
  disabled?: boolean;
  label: React.ReactNode;
  value: string;
}

export interface SelectGroup {
  label?: React.ReactNode;
  options: readonly SelectOption[];
}

export interface SelectProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  "aria-label"?: string;
  className?: string;
  defaultValue?: string;
  disabled?: boolean;
  groups?: readonly SelectGroup[];
  id?: string;
  name?: string;
  onOpenChange?: (open: boolean) => void;
  onValueChange?: (value: string) => void;
  open?: boolean;
  options?: readonly SelectOption[];
  placeholder: React.ReactNode;
  required?: boolean;
  value?: string;
}
```

Require exactly one of `options` or `groups` through a TypeScript union in the exported declaration. Internally render Radix Root, Trigger, Value, Portal, Content, Viewport, Group, Label and Item. The trigger receives Field association props. Item indicators are `aria-hidden`; all user text comes from caller-provided React nodes. Use semantic/density classes and reduced-motion media variants only.

- [ ] **Step 4: Write failing Dialog focus and control tests**

Cover this final high-level API:

```tsx
render(
  <Dialog
    closeLabel="关闭"
    description="修改基础信息"
    title="编辑内容"
    trigger={<Button>打开编辑</Button>}
  >
    <Input aria-label="名称" />
  </Dialog>,
);

await user.click(screen.getByRole("button", { name: "打开编辑" }));
const dialog = screen.getByRole("dialog", { name: "编辑内容" });
expect(dialog).toBeVisible();
expect(dialog).toContainElement(document.activeElement);
await user.keyboard("{Escape}");
expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
expect(screen.getByRole("button", { name: "打开编辑" })).toHaveFocus();
```

Also test controlled open state, default open state, localized close button, optional description, Tab containment, long scrollable content, nested form submission staying in the dialog, overlay pointer dismissal policy and axe. Initial run must fail because Dialog is absent.

- [ ] **Step 5: Implement Dialog while keeping Radix internal**

Use this public contract:

```ts
export interface DialogProps {
  children: React.ReactNode;
  className?: string;
  closeLabel: string;
  defaultOpen?: boolean;
  description?: React.ReactNode;
  footer?: React.ReactNode;
  onOpenChange?: (open: boolean) => void;
  open?: boolean;
  title: React.ReactNode;
  trigger?: React.ReactElement;
}
```

Internally render Radix Root, optional Trigger `asChild`, Portal, Overlay, Content, Title, optional Description and Close. Place the close control after the title region with the provided localized name. Give content an overflow limit using viewport-relative size, preserve native form bubbling, and use Radix focus management without home-grown document listeners. Overlay/content animation must be disabled under `prefers-reduced-motion: reduce`.

- [ ] **Step 6: Add Select and Dialog Stories**

Select Stories cover controlled/uncontrolled, group, disabled item, placeholder, Field invalid association, long English and Thai labels, both densities and keyboard instructions. Dialog Stories cover controlled/uncontrolled, long content, nested form, footer actions, both densities and explicit Escape/Tab behavior. Stories use generic content labels, not Travel China business enums.

- [ ] **Step 7: Verify behavior, a11y and package boundaries**

```bash
pnpm --filter @travel-china/ui test -- select.test.tsx dialog.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
```

Expected: all exit 0; tests demonstrate Arrow/Enter/Escape, Tab containment and focus return; only implementation files import `@radix-ui/*`.

- [ ] **Step 8: Perform the manual keyboard check**

Run `pnpm --filter @travel-china/ui storybook`, open the Select and Dialog Stories, and verify without a pointer: Tab reaches trigger, Enter/Space opens, arrows move Select active option, Enter selects, Escape closes, Dialog focus never leaves while open, and focus returns to the trigger. Record the observed browser and result in the trace validation, not in a raw log file.

- [ ] **Step 9: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/05-build-select-and-dialog`; generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/05-build-select-and-dialog`.

---

### Task 6: 实现受控泛型 DataTable

**Trace:** `ui-foundation/06-build-data-table`

**Files:**

- Create: `packages/ui/src/components/data-table/{data-table.tsx,data-table.types.ts,data-table.styles.ts,data-table.test.tsx,data-table.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: internal TanStack Table Adapter, Button and semantic/density styles.
- Produces: `DataTable<T>` and project-owned column/sort/selection/pagination/label types.
- Preserves: data fetching, URL state, permissions, business columns and server response shape remain outside the package.

- [ ] **Step 1: Create and validate the trace contract**

After Tasks 3 and 4 are closed, create `.trace/ui-foundation/06-build-data-table/task.json`, record trace dependencies, validate it and claim the ticket. Expected: exit 0.

- [ ] **Step 2: Write failing semantic and state tests**

Use a local test row type and the public column contract. Cover accessible headers, normal data, stable row id, sort callback, controlled selection, controlled pagination, row action cells and axe. The primary sorting assertion is:

```tsx
await user.click(screen.getByRole("button", { name: "按名称升序排序" }));
expect(onSortingChange).toHaveBeenCalledWith([
  { direction: "asc", id: "name" },
]);
```

Add separate tests for `loading`, `empty`, and `error`; when any of those states applies, the table must not render stale rows. Initial focused run must fail because DataTable is absent.

- [ ] **Step 3: Define a third-party-free public type surface**

Use these exported project types:

```ts
export type DataTableAlign = "start" | "center" | "end";
export type DataTableSortDirection = "asc" | "desc";

export interface DataTableSort {
  direction: DataTableSortDirection;
  id: string;
}

export type DataTableSelection = Readonly<Record<string, boolean>>;

export interface DataTableColumnContext<T> {
  row: T;
  value: unknown;
}

export interface DataTableColumn<T> {
  accessor?: (row: T) => unknown;
  align?: DataTableAlign;
  cell?: (context: DataTableColumnContext<T>) => React.ReactNode;
  header: React.ReactNode;
  id: string;
  sortLabel?: string;
  sortable?: boolean;
}

export interface DataTableLabels {
  nextPage: string;
  page: (current: number, total: number) => string;
  previousPage: string;
  selectAllRows: string;
  selectRow: (rowLabel: string) => string;
  sortAscending: (column: string) => string;
  sortDescending: (column: string) => string;
}
```

`DataTableProps<T>` must require `columns`, `data`, `getRowId`, `labels`, and a localized `tableLabel`; a sortable column must also provide its plain-text `sortLabel`. Optional controlled objects are:

```ts
sorting?: {
  onChange: (sorting: readonly DataTableSort[]) => void;
  value: readonly DataTableSort[];
};
selection?: {
  getRowLabel: (row: T) => string;
  onChange: (selection: DataTableSelection) => void;
  value: DataTableSelection;
};
pagination?: {
  onChange: (pageIndex: number) => void;
  pageCount: number;
  pageIndex: number;
};
```

State slots are `loading?: boolean`, `loadingContent?: ReactNode`, `emptyContent?: ReactNode`, and `errorContent?: ReactNode`. Do not export or accept TanStack `ColumnDef`, `SortingState`, `RowSelectionState` or `PaginationState`.

- [ ] **Step 4: Implement the TanStack Adapter and semantic table DOM**

Declare `use client` only in `data-table.tsx`. Convert each project column to an internal `ColumnDef<T>` with `accessorFn`, header metadata and cell renderer. Use `manualSorting: true` and `manualPagination: true`: DataTable emits state changes but never assumes it owns the complete server dataset. Adapt TanStack functional updaters to plain project values before calling public callbacks.

Render a native `<table>` with `<thead>`, `<tbody>`, `<th scope="col">`, and `<td>`. Sortable headers contain real Buttons and expose current `aria-sort`. When selection is configured, prepend a checkbox column with localized select-all/row labels. Callers create row action cells through ordinary column renderers; the table only supplies an overflow-safe cell region. Loading/empty/error occupy one full-width row and are mutually exclusive in that priority order.

- [ ] **Step 5: Implement controlled pagination and density behavior**

Render pagination only when the public pagination object exists. Previous/next are Buttons using caller labels, disable at boundaries, and call `onChange` with zero-based indices. Display the localized `page(current,total)` result. Rows use `--table-row-height`; compact scope changes no component prop or semantics. Horizontal overflow belongs to an outer region with an accessible name derived from a required `tableLabel` prop.

- [ ] **Step 6: Add complete DataTable Stories**

Create controlled Story wrappers for sorting, selection and pagination so callbacks visibly update state. Add normal, Loading, Empty, Error, long-cell overflow, row actions, Chinese/English/Russian labels, default density and compact density. Fixture rows must be generic records such as files or tasks, not Travel China cities or publishing objects.

- [ ] **Step 7: Verify the deepest Module**

```bash
pnpm --filter @travel-china/ui test -- data-table.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
```

Expected: all exit 0; sorting/selection/pagination callbacks contain only project types; all four states and axe pass.

- [ ] **Step 8: Perform the manual keyboard check**

In Storybook, use Tab/Shift+Tab/Space/Enter only. Verify sort controls, row selection, row actions and pagination have visible focus, logical order and localized names; compact density must remain operable. Record the concise result in the trace.

- [ ] **Step 9: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/06-build-data-table`; generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/06-build-data-table`.

---

### Task 7: 用城市列表与基础编辑表单验证共享 Seam

**Trace:** `ui-foundation/07-build-city-validation-slice`

**Files:**

- Create: `apps/web/app/[locale]/cities/page.tsx`
- Create: `apps/web/features/city/{cities.fixture.ts,city-list.tsx,city-list.test.tsx}`
- Create: `apps/web/public/images/cities/{beijing.jpg,shanghai.jpg,chongqing.jpg}` by copying the approved prototype-owned static assets
- Create: `apps/admin/app/admin/layout.tsx`, `apps/admin/app/admin/cities/page.tsx`
- Create: `apps/admin/features/city-management/{cities.fixture.ts,city-management-screen.tsx,city-management-screen.test.tsx,city-edit-form.tsx}`
- Modify: `apps/web/app/page.tsx`, `apps/admin/app/page.tsx`
- Delete: `apps/web/app/[locale]/cities/.gitkeep`, `apps/web/features/city/.gitkeep`
- Delete: `apps/admin/app/admin/cities/.gitkeep`, `apps/admin/features/city-management/.gitkeep`

**Interfaces:**

- Consumes: all eight components only from `@travel-china/ui`; local deterministic fixtures; App Router params/searchParams.
- Produces: `/zh-CN/cities`, `/admin/cities`; `CityList` Server Component; `CityManagementScreen` client feature; `CityEditForm` application form.
- Preserves: no API, auth, publishing state machine or shared business component; Admin compact density is layout-scoped.

- [ ] **Step 1: Create and validate the trace contract**

After component tickets 03–06 are closed, create `.trace/ui-foundation/07-build-city-validation-slice/task.json`, record all four trace dependencies, validate and claim. Expected: exit 0.

- [ ] **Step 2: Write failing Web city feature tests**

Define the feature-facing state union in the test:

```ts
type CityListState =
  | { kind: "loading" }
  | { kind: "empty" }
  | { kind: "error"; message: string }
  | { kind: "ready"; cities: readonly CitySummary[] };
```

Test ready state renders one Card per fixture, a visible localized Badge and a real city link; Loading exposes `aria-busy`, Empty has a clear heading/action, and Error uses an alert with retry Button. Assert imports are available only through the UI root. Initial run must fail because the feature is absent.

- [ ] **Step 3: Implement the Web Server Component slice**

Create a local `CitySummary` with only `id`, `slug`, localized `name`, localized `province`, `summary`, `imageSrc` and `tag`. Keep `city-list.tsx` free of `use client`; use semantic Web layout classes plus shared Button/Card/Badge. City image/media treatment and responsive card grid remain in the Web feature, not Card variants.

`page.tsx` awaits Next.js `params` and `searchParams`, maps `?state=loading|empty|error` to deterministic fixture states, and defaults to ready. It must reject unsupported locale values with `notFound()` using an initial local allowed list containing only `zh-CN` for this validation slice. Root Web page links to `/zh-CN/cities`.

Copy only these three existing binary assets, leaving the prototype unchanged:

```bash
mkdir -p apps/web/public/images/cities
cp '/Users/zhengwei/Downloads/旅迹中国/public/images/hero/beijing.jpg' apps/web/public/images/cities/beijing.jpg
cp '/Users/zhengwei/Downloads/旅迹中国/public/images/hero/shanghai.jpg' apps/web/public/images/cities/shanghai.jpg
cp '/Users/zhengwei/Downloads/旅迹中国/public/images/hero/chongqing.jpg' apps/web/public/images/cities/chongqing.jpg
```

Record source and destination SHA-256 values in the trace validation and assert each pair matches. These are static-asset references explicitly allowed by the rewrite rules; no prototype source file is copied.

- [ ] **Step 4: Write failing Admin feature tests**

Test ready state renders a compact table, filter Input, status Select, localized Badges and an edit action. Interact through the final UI:

```tsx
await user.click(screen.getByRole("button", { name: "编辑 北京" }));
expect(screen.getByRole("dialog", { name: "编辑城市" })).toBeVisible();
expect(screen.getByRole("textbox", { name: /城市名称/ })).toHaveValue("北京");
await user.clear(screen.getByRole("textbox", { name: /城市名称/ }));
await user.click(screen.getByRole("button", { name: "保存" }));
expect(screen.getByRole("alert")).toHaveTextContent("请输入城市名称");
```

Also test filter text, status selection, sort callback, dialog cancel/focus return, successful local submit callback and Loading/Empty/Error state slots. Initial run must fail because the feature is absent.

- [ ] **Step 5: Implement the Admin client feature and application form**

`app/admin/layout.tsx` remains a Server Component and renders one root `<div data-density="compact">`. `CityManagementScreen` is the only client feature boundary; it owns local filter, controlled DataTable sorting, dialog open state and selected city. Column definitions and status-to-Badge mapping stay in `features/city-management`.

`CityEditForm` composes Field/Input/Select/Button. It owns its local draft and required-name validation, passes localized messages to Field, calls a supplied `onSubmit` callback, and never pretends to persist. Use this application Interface:

```ts
export interface CityEditDraft {
  name: string;
  province: string;
  status: "draft" | "published";
}

export interface CityEditFormProps {
  initialValue: CityEditDraft;
  onCancel: () => void;
  onSubmit: (value: CityEditDraft) => void;
}
```

The Admin page maps the same deterministic query state values and defaults to ready. Root Admin page links to `/admin/cities`.

- [ ] **Step 6: Verify Server/Client boundaries and all four states**

```bash
pnpm --filter @travel-china/web test -- city-list.test.tsx
pnpm --filter @travel-china/admin test -- city-management-screen.test.tsx
pnpm --filter @travel-china/web typecheck
pnpm --filter @travel-china/admin typecheck
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/admin build
pnpm check:boundaries
```

Expected: all exit 0. `rg -n '^"use client"' apps/web/features/city` returns no output; Admin returns only the interactive feature/form files. Both apps import shared components only from `@travel-china/ui`.

- [ ] **Step 7: Compare against the approved prototype direction**

Run both apps and inspect the two routes. Web should express a media-led, generous public surface without moving cinematic Hero/glass styles into shared tokens. Admin should be compact, table/form-led and visually related through semantic colors only. Compare with `/Users/zhengwei/Downloads/旅迹中国` read-only; do not copy or modify prototype files. Record concise observations in trace validation.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/07-build-city-validation-slice`; generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/07-build-city-validation-slice`.

---

### Task 8: 建立可重复的 UI 质量门与视觉基线

**Trace:** `ui-foundation/08-establish-ui-quality-gates`

**Files:**

- Create: `packages/testing/package.json`
- Create: `playwright.config.ts`
- Create: `apps/web/tests/city-visual.spec.ts`, `apps/admin/tests/city-visual.spec.ts`
- Create: generated Playwright snapshot PNGs beside the two specs
- Create: `packages/ui/README.md`
- Create: `.github/workflows/ui.yml`
- Modify: `package.json`, `turbo.json`, `Makefile`, `scripts/check-frontend-boundaries.mjs`
- Delete: `packages/testing/.gitkeep`, `.github/workflows/.gitkeep`
- Delete: `apps/web/tests/.gitkeep`, `apps/admin/tests/.gitkeep`

**Interfaces:**

- Consumes: fixed pnpm lockfile, two local Next dev servers, complete Storybook and component/feature test suites.
- Produces: `pnpm ui:check`, `make ui-check`, CI workflow, three reviewable Chromium screenshot baselines, persistent usage/keyboard guide.
- Preserves: no hosted visual service, deployment or npm publication.

- [ ] **Step 1: Create and validate the trace contract**

After Task 7 is closed, create and validate `.trace/ui-foundation/08-establish-ui-quality-gates/task.json`, record the dependency and claim the ticket. Expected: exit 0.

- [ ] **Step 2: Write failing Playwright smoke/visual specs**

Create exact scenarios before Playwright configuration and snapshots exist:

```ts
test("Web city surface", async ({ page }) => {
  await page.goto("http://127.0.0.1:3000/zh-CN/cities");
  await expect(page.getByRole("heading", { name: "探索中国城市" })).toBeVisible();
  await expect(page).toHaveScreenshot("web-cities-default.png", { fullPage: true });
});

test("Admin compact city surface and dialog", async ({ page }) => {
  await page.goto("http://127.0.0.1:3001/admin/cities");
  await expect(page.locator('[data-density="compact"]')).toBeVisible();
  await expect(page).toHaveScreenshot("admin-cities-compact.png", { fullPage: true });
  await page.getByRole("button", { name: "编辑 北京" }).click();
  await expect(page.getByRole("dialog", { name: "编辑城市" })).toHaveScreenshot("admin-city-dialog.png");
});
```

Run `pnpm exec playwright test`. Expected: non-zero because the package/configuration and baselines do not exist.

- [ ] **Step 3: Add the Playwright workspace owner and configuration**

Create private `@travel-china/testing` and install exact `@playwright/test`. Add root scripts `test:visual` and `test:visual:update`. Configure Chromium desktop, deterministic locale `zh-CN`, timezone `Asia/Shanghai`, reduced motion `reduce`, trace on first retry and screenshot only on failure. Use a platform-neutral `snapshotPathTemplate` and a documented `maxDiffPixelRatio` no higher than 0.015 so the same committed baseline is used locally and in Linux CI without masking layout changes. Configure two `webServer` entries using the Web/Admin `dev` scripts, ports 3000/3001, and reuse existing servers outside CI.

Install the local browser once:

```bash
pnpm exec playwright install chromium
```

Generate the three approved baselines:

```bash
pnpm test:visual:update
pnpm test:visual
```

Expected: the update creates exactly three named PNG baselines; the second command exits 0 without rewriting them.

- [ ] **Step 4: Strengthen the static boundary gate**

Extend `check-frontend-boundaries.mjs` to fail on:

- imports matching `@travel-china/ui/` other than `@travel-china/ui/styles.css`;
- `@radix-ui/` or `@tanstack/` imports outside their owning UI implementation files;
- hex colors or `var(--palette-` in `packages/ui/src/components`;
- domain tokens `city`, `poi`, `hotel`, `route`, `publish` in UI component filenames and exported identifiers; fixture text passed to a generic component is not treated as an Interface leak;
- application imports inside `packages/ui`;
- copied Vite entry/config filenames in the new workspace.

Run `pnpm check:boundaries`; expected: exit 0 and a count for each checked boundary.

- [ ] **Step 5: Add the aggregate local and CI gates**

Add this root command contract:

```json
{
  "scripts": {
    "ui:check": "pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual"
  }
}
```

Add `ui-check` to the root Makefile as `pnpm ui:check`. Create `.github/workflows/ui.yml` triggered on pull requests and pushes affecting `apps/**`, `packages/**`, root Node configs, or the workflow. It checks out code, installs the package manager from the `packageManager` field, sets up a supported Node release with pnpm cache, runs `pnpm install --frozen-lockfile`, installs Chromium with OS dependencies, and runs `pnpm ui:check`. Upload Playwright report only on failure.

- [ ] **Step 6: Document the consumer contract and manual checks**

Create `packages/ui/README.md` with only durable package guidance: root/component/style imports, default and compact density setup, localization responsibilities, Server/Client rules, Storybook commands, how to add a component, and keyboard checks for Select/Dialog/DataTable. Link to the approved design instead of duplicating all token values or acceptance criteria.

- [ ] **Step 7: Run a fresh full verification**

```bash
pnpm install --frozen-lockfile
pnpm ui:check
git diff --check
git status --short
```

Expected: install and `ui:check` exit 0; diff check is clean; status lists only Task 8 implementation/trace files before commit. Confirm the final test count and the three visual snapshot names from fresh output.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/08-establish-ui-quality-gates`. Generate `result.json` using the fresh full-check results, resolve the ticket, run Git-aware validation, and close with `chore(trace): close ui-foundation/08-establish-ui-quality-gates`.

---

## Final Acceptance Sweep

After all eight traces are closed, run:

```bash
pnpm ui:check
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/02-build-ui-harness-and-tokens --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/03-build-presentational-primitives --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/04-build-form-primitives --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/05-build-select-and-dialog --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/06-build-data-table --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/07-build-city-validation-slice --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/08-establish-ui-quality-gates --repo-root . --check-git
git diff --check
git status --short
```

Expected: every command exits 0 and the worktree is clean. Re-read AC-UI-001 through AC-UI-010 from `.scratch/ui-foundation/spec.md`; each must be backed by a named test, build, scan, screenshot or manual keyboard observation in the relevant `result.json`.

## Current Official References

- [Next.js `transpilePackages`](https://nextjs.org/docs/app/api-reference/config/next-config-js/transpilePackages)
- [Tailwind CSS source detection and `@source`](https://tailwindcss.com/docs/detecting-classes-in-source-files)
- [Storybook for Next.js with Vite](https://storybook.js.org/docs/get-started/frameworks/nextjs-vite/)
- [Vitest test environments](https://vitest.dev/guide/environment)
- [Radix Dialog](https://www.radix-ui.com/primitives/docs/components/dialog)
- [Radix Select](https://www.radix-ui.com/primitives/docs/components/select)
- [TanStack Table controlled state](https://tanstack.com/table/latest/docs/framework/react/guide/table-state)
