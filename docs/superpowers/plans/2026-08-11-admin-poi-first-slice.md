# Admin POI First Slice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 以一个追踪 ticket 和四个里程碑交付正式 Admin Shell、POI 列表、POI 编辑器、草稿预览及内容动作，同时保持最新原型的视觉语言、组件库边界和 OpenAPI 契约边界。

**Architecture:** Next.js App Router 只负责路由和组合；`admin-shell` 与 `poi-management` 是应用内深 Module；POI Feature 依赖用例级 `PoiAdminGateway`，测试 Adapter 只存在于测试目录，生产 Adapter 只调用 `@travel-china/api-client`。列表状态由 URL 拥有，编辑草稿由 React Hook Form 拥有，Go API 对业务校验和授权保持权威。

**Tech Stack:** Next.js 16.3 App Router、React 19、TypeScript、Tailwind CSS v4、`@travel-china/ui`、React Hook Form、Zod、Vitest、Testing Library、Playwright、OpenAPI/Orval 生成客户端、Go Admin API。

## Global Constraints

- 事实来源按 [`docs/README.md`](../../README.md)、[`CONTEXT.md`](../../../CONTEXT.md)、[`product-requirements.md`](../../product/product-requirements.md)、[`project-bootstrap.md`](../../architecture/project-bootstrap.md)、[`system-architecture.md`](../../architecture/system-architecture.md)、[获批设计](../specs/2026-08-11-admin-poi-first-slice-design.md) 和 [活动实施规格](../../../.scratch/admin-poi/spec.md) 的顺序读取。
- 旧 React/Vite/HTML 原型只用于视觉、交互和有权使用的静态资产参考；禁止复制其运行时、全局状态、Mock 领域模型、DOM 字符串模板、Supabase 访问或页面路由。
- 整个切片只使用 `admin-poi/01-build-admin-poi-first-slice` 一个 trace。任务和里程碑可以有小提交，但不得为页头、筛选器、字段组或按钮新增重复的规格、ticket、trace 或分支关闭流程。
- 执行从隔离 worktree 的 `codex/admin-poi` 分支开始；不得修改仍在进行中的 `.worktrees/poi-backend-vertical-slice` 脏工作区。正式 Adapter 只在后端提交可安全整合后接入。
- `packages/ui` 只增加通用 Tabs、Textarea、Checkbox。所有 POI 类型、语言完成度、媒体关系、状态日志和操作策略留在 `apps/admin/features/poi-management`。
- 所有基础控件从 `@travel-china/ui` 根入口导入；不得深层导入、直接使用 Radix/TanStack，或在应用代码中散布原始颜色值。
- `PoiAdminGateway` 使用页面用例，而不是逐一复制 HTTP 方法。生产 Adapter 显式转换生成 DTO；Feature 不拼 URL、不解析自然语言错误，也不回退到 fixture。
- 不实现假登录、开发 Header 或前端角色放行。成功 API 响应代表当前请求已通过后端授权；`401/403` 映射为明确的 `AdminSessionState`。
- 草稿预览是 `PoiEditorDraft -> PoiPreviewModel` 的纯投影，只读取本地表单值，不调用 Public API、不读取发布快照、不生成可分享链接。
- React Hook Form 与 Zod 依赖通过 `pnpm add --save-exact` 固定到清单和 lockfile；Zod 只提供输入提示，Go API 仍是最终校验权威。
- 每个任务执行 RED → GREEN，但只在 Task 1 完成后做一次中途集成检查，在 Task 6 做一次集中质量门、视觉验收和整体代码审查。
- 当前生成契约存在明确缺口：`ListAdminPoisParams` 只有 `cursor/limit/cityId/category/status`，`PoiSummaryPage` 没有关键词、设施/字典筛选、排序或统计，且部分操作未声明 `403`。Task 1–4 不得用“过滤当前页”或假统计掩盖；Task 5 的生产 Adapter 和 Smoke 以正式补齐契约为门槛。

---

## Planned File Ownership

```text
apps/admin/
├── app/admin/layout.tsx                         # Admin Shell composition
├── app/admin/pois/page.tsx                     # List route wrapper
├── app/admin/pois/loading.tsx                  # Route loading state
├── app/admin/pois/new/page.tsx                 # New editor route wrapper
├── app/admin/pois/[poiId]/page.tsx             # Existing editor route wrapper
├── app/globals.css                             # Admin layout variables only
├── features/admin-shell/
│   ├── admin-shell.tsx                         # Header/sidebar/breadcrumb frame
│   ├── admin-shell.styles.ts                   # Application shell presentation
│   ├── admin-shell.test.tsx                    # Navigation/session/a11y behavior
│   ├── admin-navigation.ts                     # V1 navigation presentation model
│   ├── admin-navigation-client.tsx             # Minimal usePathname active-state island
│   └── index.ts                                # Narrow module export
├── features/poi-management/
│   ├── poi-admin-gateway.ts                    # Use-case interface and action errors
│   ├── poi-admin-model.ts                      # UI list/editor/view models
│   ├── poi-list-query.ts                       # URL parse/serialize contract
│   ├── poi-list-screen.tsx                     # List composition and URL actions
│   ├── poi-list-screen.test.tsx                # List state behavior
│   ├── poi-editor-draft.ts                     # Form model and DTO-neutral helpers
│   ├── poi-editor-schema.ts                    # Client hint schema
│   ├── poi-editor-screen.tsx                   # Editor composition/actions
│   ├── poi-editor-screen.test.tsx              # Editor/action/error behavior
│   ├── sections/basic-fields.tsx               # Common/category fields
│   ├── sections/translations-panel.tsx         # 13-locale editing/completion
│   ├── sections/media-panel.tsx                # Existing asset relations/order/alt
│   ├── sections/facilities-panel.tsx           # Controlled dictionary selection
│   ├── sections/status-log-panel.tsx           # Immutable status timeline
│   ├── draft-preview.tsx                       # Pure local preview UI
│   ├── draft-preview.test.tsx                  # Projection invariants
│   └── index.ts                                # List/editor route entry points
├── lib/admin-session.ts                        # 401/403/ready UI state
├── lib/api/generated-poi-admin-gateway.ts      # Production API-client Adapter
├── lib/api/generated-poi-admin-gateway.test.ts # DTO/version/error mapping
├── lib/api/poi-api-proxy.ts                    # Same-origin API origin configuration
├── tests/fixtures/poi-admin-gateway.fixture.ts # In-memory Adapter, never production-imported
├── tests/poi-visual.spec.ts                    # Exactly three 1440x900 baselines
├── tests/poi-smoke.spec.ts                     # One final real vertical flow
├── next.config.ts                              # Same-origin Admin API rewrite
└── package.json                                # RHF/Zod/api-client dependencies

packages/ui/src/
├── components/tabs/{tabs.tsx,tabs.styles.ts,tabs.test.tsx,tabs.stories.tsx,index.ts}
├── components/textarea/{textarea.tsx,textarea.styles.ts,textarea.test.tsx,textarea.stories.tsx,index.ts}
├── components/checkbox/{checkbox.tsx,checkbox.styles.ts,checkbox.test.tsx,checkbox.stories.tsx,index.ts}
└── index.ts                                    # Root exports only

contracts/openapi/admin-v1.yaml                 # Only if backend owner has not supplied the list delta
backend/internal/content/poi/*                  # Only the approved list/stats query delta
backend/internal/transport/http/adminapi/*      # Only the approved list/stats/403 transport delta
packages/api-client/src/generated/admin/*       # Regenerated; never edited manually
```

`apps/admin/tests/fixtures/poi-admin-gateway.fixture.ts` may be imported by Vitest and Playwright fixture setup only. A boundary test must reject imports of that path from `app/` and from non-test files in `features/` and `lib/`.

## Module Interfaces

The Feature owns presentation models, not HTTP DTO copies:

```ts
export type PoiCategoryView =
  | "attraction"
  | "restaurant"
  | "museum"
  | "shopping"
  | "experience"
  | "embassy";

export type PoiStatusView = "draft" | "online" | "offline";

export interface PoiListItem {
  category: PoiCategoryView;
  cityId: string;
  id: string;
  name: string;
  sortOrder: number;
  status: PoiStatusView;
  updatedAt: string;
  version: number;
}

export interface PoiListQuery {
  category?: PoiCategoryView;
  cityId?: string;
  cursor?: string;
  dictionaryId?: string;
  facilityId?: string;
  keyword?: string;
  sort: "sortOrder" | "updatedAt";
  status?: PoiStatusView;
}

export interface PoiListPage {
  items: readonly PoiListItem[];
  nextCursor?: string;
  overview: {
    all: number;
    draft: number;
    offline: number;
    online: number;
    translationMissing: number;
  };
}

export interface PoiDictionaryOption {
  active: boolean;
  code: string;
  id: string;
  kind: string;
  name: string;
}

export interface PoiStatusLogItem {
  action: string;
  id: string;
  occurredAt: string;
  requestId: string;
}
```

The Gateway is a deep use-case Interface. One save may coordinate several versioned generated endpoints, but the screen sees one result:

```ts
export interface PoiAdminGateway {
  list(query: PoiListQuery): Promise<PoiListPage>;
  loadEditor(poiId: string): Promise<PoiEditorRecord>;
  loadDictionaries(): Promise<readonly PoiDictionaryOption[]>;
  loadStatusLog(poiId: string): Promise<readonly PoiStatusLogItem[]>;
  createDraft(command: CreatePoiDraftCommand): Promise<PoiEditorRecord>;
  saveDraft(command: SavePoiDraftCommand): Promise<PoiEditorRecord>;
  publish(command: VersionedPoiAction): Promise<PoiEditorRecord>;
  offline(command: VersionedPoiAction): Promise<PoiEditorRecord>;
  softDelete(command: VersionedPoiAction): Promise<void>;
}

export interface CreatePoiDraftCommand {
  category: PoiCategoryView;
  draft: PoiEditorDraft;
  idempotencyKey: string;
}

export interface SavePoiDraftCommand {
  draft: PoiEditorDraft;
  idempotencyKey: string;
  poiId: string;
  version: number;
}

export interface VersionedPoiAction {
  idempotencyKey: string;
  poiId: string;
  version: number;
}

export interface PoiEditorRecord {
  draft: PoiEditorDraft;
  id: string;
  status: PoiStatusView;
  version: number;
}

export interface PoiFieldError {
  code: string;
  field: string;
  messageKey?: string;
}

export type PoiAdminFailure =
  | { kind: "unauthorized"; requestId: string }
  | { kind: "forbidden"; requestId: string }
  | { kind: "notFound"; requestId: string }
  | { kind: "conflict"; requestId: string }
  | {
      kind: "validation";
      fieldErrors: readonly PoiFieldError[];
      requestId: string;
    }
  | { kind: "service"; requestId: string; retryable: boolean };
```

The form model uses strings for editable numeric inputs and a discriminated category union. It never becomes an API DTO by structural cast:

```ts
export const poiLocales = [
  "en",
  "zh",
  "zh-TW",
  "ja",
  "ko",
  "vi",
  "th",
  "ms",
  "fr",
  "it",
  "id",
  "ru",
  "pt",
] as const;

export type PoiLocale = (typeof poiLocales)[number];

export interface PoiTranslationDraft {
  address: string;
  bestTimeToVisit: string;
  collectionHighlights: string;
  description: string;
  freePolicy: string;
  name: string;
  openingNotes: string;
  seoDescription: string;
  seoTitle: string;
  summary: string;
  tips: string;
}

export interface PoiMediaDraft {
  altTextByLocale: Record<PoiLocale, string>;
  mediaAssetId: string;
  purpose: "cover" | "gallery";
  sortOrder: number;
}

export interface PoiOpeningPeriodDraft {
  closesAt: string;
  crossesMidnight: boolean;
  opensAt: string;
  weekday: number;
}

export type PoiCategoryDetailsDraft =
  | {
      category: "attraction";
      recommendedDurationMinutes: string;
      typeId: string;
    }
  | {
      category: "restaurant";
      cuisineId: string;
      isHalal: boolean;
      isVegetarian: boolean;
      priceRange: string;
    }
  | { category: "museum"; typeId: string }
  | {
      category: "shopping";
      hasDiningArea: boolean;
      hasParking: boolean;
      representativeBrands: readonly string[];
      shoppingTypeId: string;
    }
  | {
      category: "experience";
      categoryId: string;
      durationMinutes: string;
    }
  | {
      category: "embassy";
      consularHours: string;
      countryCode: string;
      email: string;
      emergencyPhone: string;
      missionType: string;
      phone: string;
      visaAppointmentUrl: string;
      visaService: boolean;
      website: string;
    };

export interface PoiEditorDraft {
  categoryDetails: PoiCategoryDetailsDraft;
  cityId: string;
  facilityIds: readonly string[];
  location: { latitude: string; longitude: string };
  media: readonly PoiMediaDraft[];
  openingPeriods: readonly PoiOpeningPeriodDraft[];
  phone: string;
  referencePrice: string;
  sortOrder: string;
  translations: Record<PoiLocale, PoiTranslationDraft>;
}
```

The production Adapter must prove `poiLocales` and the six presentation categories are exhaustive against the generated `Locale` and `PoiCategory` types with compile-time `satisfies` assertions. Generated types remain the only HTTP contract.

## Acceptance Coverage

| Acceptance | Implemented by | Primary evidence |
|---|---|---|
| AC-001 Shell visual hierarchy | Tasks 1, 5, 6 | Shell tests and list/editor visual baselines |
| AC-002 UI root components | Tasks 1, 6 | UI behavior/a11y/Storybook checks |
| AC-003 List states and URL behavior | Tasks 2, 5, 6 | Query/list tests and production Adapter tests |
| AC-004 Editor, locales and preview | Tasks 3, 4, 5, 6 | Editor/projection/action tests and baselines |
| AC-005 Gateway/auth/error boundaries | Tasks 4, 5, 6 | Adapter and boundary tests |
| AC-006 Visual equivalence | Tasks 1, 5, 6 | Exactly three Playwright screenshots and user review |
| AC-007 Central gates and vertical Smoke | Tasks 5, 6 | One real API flow and final quality commands |

---

### Task 1: Build the generic controls and Admin Shell

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-003, milestone 1

**Files:**

- Create: `packages/ui/src/components/{tabs,textarea,checkbox}/*`
- Modify: `packages/ui/src/index.ts`
- Create: `apps/admin/features/admin-shell/{admin-shell.tsx,admin-shell.styles.ts,admin-shell.test.tsx,admin-navigation.ts,admin-navigation-client.tsx,index.ts}`
- Modify: `apps/admin/app/admin/layout.tsx`, `apps/admin/app/globals.css`

**Interfaces:**

- Consumes: `Button`, semantic/density tokens, Next `Link`, current route path.
- Produces: `Tabs`, `TabsList`, `TabsTrigger`, `TabsPanel`, `Textarea`, `Checkbox`, `AdminShell`.
- Preserves: UI components contain no POI words; layout remains a Server Component with the smallest possible interactive navigation child.

- [ ] **Step 1: Create the isolated execution workspace**

Use `superpowers:using-git-worktrees` to create `codex/admin-poi` from the commit containing this plan. Keep the existing pre-effort SHA in `execution.baseCommit`, set STEP-002 completed and STEP-003 in progress, then validate the single trace.

- [ ] **Step 2: Write one concentrated RED batch for all three controls**

Create behavior tests that assert:

```tsx
expect(screen.getByRole("tab", { name: "基础信息" })).toHaveAttribute(
  "aria-selected",
  "true",
);
expect(screen.getByRole("tabpanel", { name: "基础信息" })).toBeVisible();
expect(screen.getByRole("textbox", { name: "简介" })).toHaveValue("草稿");
expect(screen.getByRole("checkbox", { name: "提供停车位" })).toBeChecked();
```

Also test keyboard ArrowLeft/ArrowRight/Home/End for Tabs, forwarded refs and disabled states for Textarea/Checkbox, controlled callbacks, visible focus, and axe for one combined form.

Run:

```bash
pnpm --filter @travel-china/ui exec vitest run \
  src/components/tabs/tabs.test.tsx \
  src/components/textarea/textarea.test.tsx \
  src/components/checkbox/checkbox.test.tsx
```

Expected: FAIL because the three components and root exports do not exist. Configuration or module-resolution failures outside these missing components are not valid RED evidence.

- [ ] **Step 3: Implement the controls and Stories as one component-library batch**

Implement controlled native/ARIA Interfaces. Tabs must keep this public contract:

```ts
export interface TabsProps {
  children: ReactNode;
  onValueChange: (value: string) => void;
  value: string;
}

export interface TabsTriggerProps {
  children: ReactNode;
  disabled?: boolean;
  value: string;
}
```

Textarea extends `ComponentPropsWithoutRef<"textarea">`; Checkbox accepts `checked`, `indeterminate`, `onCheckedChange`, and forwards the native input ref. Add Default, Disabled, Error/Description, Compact, and Long Content stories without business-specific data.

- [ ] **Step 4: Write the Shell RED at the approved 56/224 layout seam**

Render `AdminShell` with `/admin/pois` active and assert the content is inside compact density, the POI navigation has `aria-current="page"`, the 3px active marker is present through `data-active`, the breadcrumb names POI 数据中心, and inactive future areas are plain navigation labels rather than fake pages.

Run:

```bash
pnpm --filter @travel-china/admin exec vitest run \
  features/admin-shell/admin-shell.test.tsx
```

Expected: FAIL because `AdminShell` does not exist.

- [ ] **Step 5: Implement the visual-equivalent Shell**

Use `--admin-header-height: 56px`, `--admin-sidebar-width: 224px`, `--admin-content-gutter: 24px`, semantic surface/border/shadow tokens, and the existing brand action token. The active item uses shallow semantic brand tint, brand text, and a 3px inline-start marker. Copy only rights-cleared logo/SVG assets after recording their source and ownership; otherwise render the product wordmark as text.

- [ ] **Step 6: Run the milestone-1 integration check and commit**

```bash
pnpm --filter @travel-china/ui test
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/admin test
pnpm --filter @travel-china/admin typecheck
pnpm check:boundaries
git diff --check
```

Expected: all commands exit 0. Commit the milestone with trailer:

```text
Task-ID: admin-poi/01-build-admin-poi-first-slice
```

Do not close the trace.

---

### Task 2: Build the POI list module and URL contract

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-004, milestone 2

**Files:**

- Create: `apps/admin/features/poi-management/{poi-admin-model.ts,poi-admin-gateway.ts,poi-list-query.ts,poi-list-screen.tsx,poi-list-screen.test.tsx,index.ts}`
- Create: `apps/admin/tests/fixtures/poi-admin-gateway.fixture.ts`
- Modify: `scripts/check-frontend-boundaries.mjs`, `scripts/check-frontend-boundaries.test.mjs`

**Interfaces:**

- Consumes: `DataTable`, `Tabs`, `Input`, `Select`, `Badge`, `Button`, the use-case Gateway.
- Produces: `parsePoiListQuery`, `serializePoiListQuery`, `PoiListScreen`, `PoiListQuery`, `PoiListPage`.
- Preserves: every visible filter is URL-owned; cursor is reset when a non-pagination filter changes; no filter is applied only to the current page.

- [ ] **Step 1: Write query-contract RED tests**

Cover single-value normalization, unknown category/status removal, keyword trimming, stable default sort, cursor preservation for pagination, and cursor reset for filter/sort changes:

```ts
expect(parsePoiListQuery({ category: "restaurant", keyword: " 海鲜 " })).toEqual({
  category: "restaurant",
  keyword: "海鲜",
  sort: "sortOrder",
});
expect(withPoiListPatch(query, { status: "online" })).not.toHaveProperty(
  "cursor",
);
```

Run `pnpm --filter @travel-china/admin exec vitest run features/poi-management/poi-list-query.test.ts`; expected failure is the missing query module.

- [ ] **Step 2: Implement parse/serialize as pure functions**

Accept Next page `searchParams` values as `string | string[] | undefined`; emit `URLSearchParams`. Include only `keyword`, `category`, `cityId`, `status`, `dictionaryId`, `facilityId`, `sort`, and `cursor`. Never store Loading/Error fixture state in production query parameters.

- [ ] **Step 3: Write the list-screen RED in one behavior suite**

Using the test-only in-memory Gateway, cover six category tabs, status overview, keyword/city/status/dictionary/facility filters, stable sort, next cursor, Loading/Empty/Error/Unauthorized, row navigation, and destructive confirmation. Assert that filter callbacks receive a complete next URL query rather than mutating a hidden global store.

Run:

```bash
pnpm --filter @travel-china/admin exec vitest run \
  features/poi-management/poi-list-screen.test.tsx
```

Expected: FAIL because the screen is missing.

- [ ] **Step 4: Implement the list screen with honest capability states**

Render title/action, five overview cards, six POI category tabs, filter toolbar, compact DataTable and cursor footer. If a Gateway reports an unsupported filter capability before Task 5, keep that control disabled with an accessible explanation; do not return fixture totals or filter only loaded rows.

- [ ] **Step 5: Enforce fixture isolation and run focused GREEN**

Extend the boundary checker so any import containing `/tests/fixtures/` from `apps/admin/app` or a non-test source under `apps/admin/features` and `apps/admin/lib` fails. Vitest files and Playwright setup may import the in-memory Adapter. Run:

```bash
pnpm --filter @travel-china/admin test
pnpm check:boundaries
git diff --check
```

Expected: all list and boundary tests pass. Commit with the single trace trailer; do not run the full workspace quality loop.

---

### Task 3: Build the POI editor, 13 locales and draft preview

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-005, milestone 3

**Files:**

- Modify: `apps/admin/package.json`, `pnpm-lock.yaml`
- Create: `apps/admin/features/poi-management/{poi-editor-draft.ts,poi-editor-schema.ts,poi-editor-screen.tsx,poi-editor-screen.test.tsx,draft-preview.tsx,draft-preview.test.tsx}`
- Create: `apps/admin/features/poi-management/sections/{basic-fields,translations-panel,media-panel,facilities-panel,status-log-panel}.tsx`

**Interfaces:**

- Consumes: Gateway editor record/dictionaries/log, RHF, Zod, UI Field/Input/Select/Tabs/Textarea/Checkbox/Card/Button.
- Produces: `PoiEditorScreen`, `PoiEditorDraft`, `toPoiEditorDraft`, `toPoiPreviewModel`, field-group error routing.
- Preserves: category is selected before creation and locked after creation; local draft survives Gateway errors; preview is pure and read-only.

- [ ] **Step 1: Install exact editor dependencies**

```bash
pnpm --filter @travel-china/admin add --save-exact \
  react-hook-form zod @hookform/resolvers
```

Expected: exact versions appear in `apps/admin/package.json` and the single workspace lockfile changes.

- [ ] **Step 2: Write draft/projection RED tests**

Prove all 13 locale keys are initialized, translation completion counts only required fields, numeric input strings remain lossless until mapping, and the preview selects a requested locale without falling back to public data:

```ts
expect(Object.keys(draft.translations)).toEqual(poiLocales);
expect(toTranslationProgress(draft)).toEqual({ complete: 1, total: 13 });
expect(toPoiPreviewModel(draft, "zh").badge).toBe("草稿预览");
```

Run the two focused test files; expected failure is missing draft/projection functions.

- [ ] **Step 3: Implement the discriminated draft and client-hint schema**

Model six exact category branches. Zod checks input shape, coordinate ranges, non-negative sort order, money string syntax and basic phone shape, but permits incomplete drafts. Publishing does not use a stricter client schema as a substitute for the API's `422 fieldErrors`.

- [ ] **Step 4: Write one editor-screen RED suite**

Cover configuration navigation, common fields, each category-specific section, 13-language switching/completion, media relation reorder/remove/alt text, facility selection, immutable status log, preview language/visibility, dirty state, `beforeunload`, and application navigation confirmation. Use one parameterized category test instead of six duplicate suites.

- [ ] **Step 5: Implement the editor composition**

Use a 224px configuration rail, adaptive form column and 384px preview rail at the 1440 baseline. Below the approved narrow breakpoint, hide the preview rail behind an explicit toggle while keeping all form sections operable at 1024px. Media editing manages existing `mediaAssetId` relations; do not invent a media upload endpoint.

- [ ] **Step 6: Run focused GREEN and commit**

```bash
pnpm --filter @travel-china/admin exec vitest run \
  features/poi-management/poi-editor-screen.test.tsx \
  features/poi-management/draft-preview.test.tsx
pnpm --filter @travel-china/admin typecheck
git diff --check
```

Expected: editor/projection tests and typecheck pass. Commit with the single trace trailer; do not close the trace.

---

### Task 4: Add actions, session states and stable failure handling

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-006, milestone 4a

**Files:**

- Modify: `apps/admin/features/poi-management/{poi-admin-gateway.ts,poi-editor-screen.tsx,poi-editor-screen.test.tsx,poi-list-screen.tsx,poi-list-screen.test.tsx}`
- Create: `apps/admin/lib/admin-session.ts`

**Interfaces:**

- Consumes: versioned Gateway use cases and `PoiAdminFailure`.
- Produces: stable save/publish/offline/delete UI, `AdminSessionState`, conflict and destructive dialogs.
- Preserves: dirty draft on any failure; no auto-merge on `409`; no parsing of human error details; backend authorization remains authoritative.

- [ ] **Step 1: Write the action RED matrix**

In the existing editor/list suites, use one table-driven matrix for `401`, `403`, `404`, `409`, `422`, retryable service and non-retryable service failures. Assert:

```ts
expect(screen.getByRole("dialog", { name: "内容版本已变化" })).toBeVisible();
expect(screen.getByRole("alert")).toHaveTextContent("请补充简体中文名称");
expect(nameInput).toHaveValue("尚未保存的本地名称");
```

Also assert publish/offline/delete display the exact POI name, require confirmation, disable repeated submission, and pass current `version` plus a non-empty idempotency key.

- [ ] **Step 2: Implement stable error-to-section mapping**

Map generated-style field paths such as `translations.zh.name`, `media.0.altText`, `location.latitude`, `facilityIds`, and `categoryDetails.cuisineId` to known editor sections. Unknown field paths remain in the summary and never crash or select an arbitrary field.

- [ ] **Step 3: Implement one versioned save use case at the Gateway seam**

The Gateway command remains one UI action:

```ts
export interface SavePoiDraftCommand {
  draft: PoiEditorDraft;
  idempotencyKey: string;
  poiId: string;
  version: number;
}
```

The later production Adapter may call base update, translations, media and facilities sequentially, always carrying the latest returned version. When a later step fails, return the stable failure and preserve the local draft; the UI states that the server may contain an earlier partial section save and offers reload after confirmation.

- [ ] **Step 4: Implement session and destructive states**

Use `AdminSessionState = { kind: "ready" } | { kind: "unauthorized" } | { kind: "forbidden" }`. Successful Gateway data renders ready state; `401/403` render dedicated actions/instructions. Do not introduce roles, tokens, login forms or Header bypasses.

- [ ] **Step 5: Run action GREEN and commit**

```bash
pnpm --filter @travel-china/admin test
pnpm --filter @travel-china/admin typecheck
pnpm check:boundaries
git diff --check
```

Expected: all Admin module/action tests pass. Commit with the single trace trailer and set STEP-006 completed only after this evidence exists.

---

### Task 5: Reconcile the backend contract and wire production routes

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-007, milestone 4b

**Files:**

- Create: `apps/admin/lib/api/{generated-poi-admin-gateway.ts,generated-poi-admin-gateway.test.ts,poi-api-proxy.ts}`
- Create: `apps/admin/app/admin/pois/{page.tsx,loading.tsx}`
- Create: `apps/admin/app/admin/pois/new/page.tsx`
- Create: `apps/admin/app/admin/pois/[poiId]/page.tsx`
- Modify: `apps/admin/{package.json,next.config.ts}`
- Create: `apps/admin/tests/{poi-visual.spec.ts,poi-smoke.spec.ts}`
- Modify only when still absent after backend integration: `contracts/openapi/admin-v1.yaml`, corresponding Go query/handler tests and generated files.

**Interfaces:**

- Consumes: merged `@travel-china/api-client`, browser request options, same-origin cookie credentials, Feature Gateway.
- Produces: production routes, generated-client Adapter, three visual baselines, one real API Smoke.
- Preserves: generated files are never edited manually; app routes never import test fixtures; browser and Next never access PostgreSQL.

**Compatibility closure approved on 2026-08-12:**

- Extend the existing create request so translations, media relations and facility relations are persisted atomically with the new POI; do not create a POI and then rely on a second browser save to finish it.
- Expose one read-only, paginated POI-editor reference feed for online cities and publishable existing media assets. It is a selection source only and must not grow into city management, media upload or media-library CRUD.
- Preserve POI type applicability on dictionary entries and expose actor, before/after version and before/after status on status-log entries; paginate the production Gateway until exhaustion.
- Use OpenAPI as the source for these additions, regenerate Go/TypeScript outputs, and keep generated files unedited by hand.
- Represent weekdays as ISO 1–7 end to end and preserve optional opening-period validity dates through editor load/save.
- Keep every production operation behind `PoiAdminGateway`; render editor unauthorized, forbidden and not-found load failures distinctly; require API origin during production build/server config so a build cannot silently omit the rewrite.
- Update the single lifecycle Smoke to supply city, coordinates, an existing cover asset with all 13 alt texts, all required translations, and a category-applicable type before publish.

- [ ] **Step 1: Apply the contract readiness gate**

Before editing production Adapter code, require a clean, committed backend integration point and verify the generated Admin client supplies:

1. keyword, dictionary, facility and stable sort list parameters;
2. server-provided list overview/total semantics;
3. declared `403` responses where authorization can forbid a request;
4. list/create/detail/update/translation/media/facility/log/dictionary/publish/offline/delete operations;
5. version and idempotency header types.

If items 1–3 remain absent, stop STEP-007 and request approval for the minimal OpenAPI/Go contract delta. Do not change the active backend worktree, weaken AC-003/AC-005, or substitute client-only current-page filtering.

- [ ] **Step 2: Write production Adapter RED tests against injected Fetch**

Assert exact generated request URLs, cookies via same-origin browser credentials, request IDs, idempotency headers, DTO-to-view mapping, the multi-endpoint version chain for save, and total mappings for all stable failures. Compile-time assertions cover all generated category/locale/status values.

Run:

```bash
pnpm --filter @travel-china/admin exec vitest run \
  lib/api/generated-poi-admin-gateway.test.ts
```

Expected: FAIL because the Adapter is missing. A missing merged `@travel-china/api-client` means the readiness gate has not passed and is not valid RED evidence.

- [ ] **Step 2a: Write compatibility RED tests before changing behavior**

Cover atomic create media/facilities, paginated editor references, dictionary category applicability, status-log actor/version/status mapping, ISO weekdays plus validity dates, Gateway-only route construction, distinct editor load states and production-build rewrite validation. Each test must fail for the missing behavior before its implementation is written.

- [ ] **Step 3: Implement the generated-client Adapter and same-origin proxy**

Add `@travel-china/api-client` as a workspace dependency. `GeneratedPoiAdminGateway` calls only generated operations using `browserRequestOptions({ baseURL: "" })`; `next.config.ts` rewrites `/api/:path*` to the configured `TRAVEL_CHINA_API_ORIGIN`. Reject an invalid/missing production origin at deployment configuration validation; never embed a localhost fallback in production.

- [ ] **Step 3a: Implement the minimum compatibility contract and data flow**

Implement only the approved create aggregation, editor-reference read model, dictionary applicability and status-log projection. Reuse existing POI service/repository seams, validate references with existing publication/reference rules, and avoid new modules or mutable endpoints.

- [ ] **Step 4: Add thin App Router wrappers using Next 16.3 contracts**

Re-read the bundled `page`, `dynamic-routes`, `loading`, `linking-and-navigating`, and `server-and-client-components` guides. Pages await `searchParams`/`params`, normalize them with Feature functions, and render the narrow client route entry. `app/` owns no business fixture or API response mapping.

- [ ] **Step 5: Add exactly three visual baselines**

In Playwright, intercept the same-origin generated API requests at the browser network edge; do not add fixture routes or login bypasses. Capture only:

1. `admin-poi-list.png` — default list;
2. `admin-poi-editor-basic.png` — basic/category fields;
3. `admin-poi-editor-translations-preview.png` — translations with draft preview.

Each uses the existing 1440×900 Chromium project and validates the 56/224/384 layout anchors before screenshot comparison.

- [ ] **Step 6: Run the one real vertical Smoke when backend identity test support exists**

The Smoke uses an explicit test identity Adapter supplied by the backend test environment, never an application Header bypass:

```text
list → create draft → edit → publish returns fieldErrors → fill fixture → publish → offline
```

Run only this file:

```bash
pnpm --filter @travel-china/testing exec playwright test \
  ../../apps/admin/tests/poi-smoke.spec.ts \
  --config=../../playwright.config.ts
```

Expected: one test passes and verifies final offline status plus status-log entries.

- [ ] **Step 7: Run focused production integration and commit**

```bash
pnpm --filter @travel-china/admin test
pnpm --filter @travel-china/admin typecheck
pnpm --filter @travel-china/admin lint
pnpm --filter @travel-china/admin build
pnpm test:visual
git diff --check
```

Expected: all commands exit 0 and the visual suite contains exactly the three new POI baselines. Commit with the single trace trailer; do not close until Task 6.

---

### Task 6: Run centralized verification, review and trace closure

**Trace:** `admin-poi/01-build-admin-poi-first-slice` — STEP-008

**Files:**

- Modify: `.scratch/admin-poi/{map.md,issues/01-build-admin-poi-first-slice.md}`
- Modify: `.trace/admin-poi/01-build-admin-poi-first-slice/task.json`
- Create: `.trace/admin-poi/01-build-admin-poi-first-slice/result.json`

**Interfaces:**

- Consumes: Tasks 1–5 implementation commits and all required acceptance commands.
- Produces: one overall review, user visual confirmation, durable result capsule and closed trace.
- Preserves: no per-field or per-button close cycles; final evidence is current, not copied from earlier milestones.

- [ ] **Step 1: Run the single centralized automated quality gate**

```bash
pnpm format:check
pnpm check:boundaries
pnpm lint
pnpm typecheck
pnpm test
pnpm --filter @travel-china/ui build-storybook
pnpm build
pnpm test:visual
pnpm --filter @travel-china/testing exec playwright test \
  ../../apps/admin/tests/poi-smoke.spec.ts \
  --config=../../playwright.config.ts
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/admin-poi/01-build-admin-poi-first-slice --repo-root .
git diff --check
```

Expected: every command exits 0. Record the actual exit code and acceptance IDs once in `result.json`; do not repeat the full loop for small fixes unless a failure changes a shared boundary.

- [ ] **Step 2: Perform one overall code review**

Use `superpowers:requesting-code-review` once against `execution.baseCommit..HEAD`. Review standards and the approved design together, with special attention to fixture isolation, generated DTO mapping, category exhaustiveness, auth bypasses, current-page filter deception, dirty-draft preservation and UI package domain leakage. Resolve every blocking finding and rerun only affected focused checks plus the final gate if shared behavior changed.

- [ ] **Step 3: Obtain one visual acceptance**

Present the three current baselines together and compare them with `/Users/zhengwei/Downloads/旅迹中国/city-detail-admin-demo.html`. Ask for one confirmation covering layout proportions, gray/white hierarchy, China-red active treatment, table density, editor navigation and preview rail. Do not ask for separate confirmation per screenshot or field group.

- [ ] **Step 4: Verify completion evidence before claims**

Use `superpowers:verification-before-completion`. Confirm the current outputs, commits, worktree status and backend Smoke evidence. Do not claim completion while Task 5's contract or identity test gate is unavailable.

- [ ] **Step 5: Commit implementation head, compact and close**

Ensure the last implementation commit has:

```text
Task-ID: admin-poi/01-build-admin-poi-first-slice
```

Create `result.json` from actual behavior/commits/files, resolve the single ticket, set all trace steps completed and run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/admin-poi/01-build-admin-poi-first-slice \
  --repo-root . --check-git
```

Then commit only the result and lifecycle closure as:

```text
chore(trace): close admin-poi/01-build-admin-poi-first-slice
```

---

## Plan Self-Review

- Every approved scope item maps to Tasks 1–5 and an acceptance row; import review and other Admin domains remain excluded.
- The four user-approved milestones are preserved: Task 1, Task 2, Task 3, and Tasks 4–5 together. Task 6 is centralized verification, not a fifth feature milestone.
- No production file imports the in-memory Adapter; visual requests are intercepted outside application code.
- The list contract gap is explicit and blocks production completion instead of being hidden by client-only filtering or fake totals.
- Interface names and field shapes are consistent across list, editor, Gateway, Adapter and error mapping.
- Every implementation step names concrete behavior; none relies on future fill-in markers, copied prototype runtime, fake login, direct database access or generated-file manual edits.
- Review/closure happens once for the complete slice; only one mid-integration check exists after the shared Shell/component batch.
