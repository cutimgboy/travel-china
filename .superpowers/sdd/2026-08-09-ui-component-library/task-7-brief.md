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
