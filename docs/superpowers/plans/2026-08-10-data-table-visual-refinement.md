# DataTable Visual Refinement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply the approved “restrained enterprise” visual direction to DataTable without changing its public state, localization, or accessibility contracts.

**Architecture:** Keep TanStack state adaptation and the native table unchanged. Split the visual shell into an outer surface, an accessible table-only horizontal scroll region, and a pagination footer outside that region; use a private component padding variable to express 24px default and 20px Compact edge gutters.

**Tech Stack:** React 19, TypeScript, Tailwind CSS v4 semantic tokens, TanStack Table v9, Vitest, Testing Library, Storybook 10.

## Global Constraints

- The approved design source is `docs/superpowers/specs/2026-08-10-data-table-visual-refinement-design.md`.
- Do not add or change DataTable props, project-owned state types, TanStack Adapter behavior, localized labels, zero-based pagination callbacks, or manual sorting/pagination.
- Default edge gutter is exactly `var(--space-6)` (24px); Compact edge gutter is exactly `var(--space-5)` (20px).
- Only the named table region may scroll horizontally; pagination stays outside the horizontal scroll region.
- Use semantic color, radius, and shadow tokens. Do not consume `--palette-*` from component code and do not add a global color token for this component.
- Previous/next controls retain visible caller-provided labels and existing disabled behavior; do not add direct page-number controls.
- Row action content remains caller-owned. Stories may shorten visible action text while retaining the complete row name in `aria-label`.
- Preserve native table semantics, controlled sorting/selection/pagination, Loading/Empty/Error priority, stable row ids, axe coverage, and Default/Compact keyboard behavior.
- The old React/Vite prototype is only a visual reference and is not an implementation baseline.

---

### Task 1: Refine DataTable hierarchy, gutters, footer and Stories

**Trace:** `ui-foundation/25-refine-data-table-visual-hierarchy`

**Files:**

- Modify: `.scratch/ui-foundation/spec.md`
- Modify: `.scratch/ui-foundation/map.md`
- Create: `.scratch/ui-foundation/issues/25-refine-data-table-visual-hierarchy.md`
- Create: `.trace/ui-foundation/25-refine-data-table-visual-hierarchy/task.json`
- Modify: `packages/ui/src/components/data-table/data-table.styles.ts`
- Modify: `packages/ui/src/components/data-table/data-table.tsx`
- Modify: `packages/ui/src/components/data-table/data-table.test.tsx`
- Modify: `packages/ui/src/components/data-table/data-table.stories.tsx`

**Interfaces:**

- Consumes: the existing `DataTable<T>`, `DataTableProps<T>`, `DataTableColumn<T>`, `Button`, density tokens and semantic tokens.
- Produces: the same public exports and behavior with a private `--data-table-edge-padding` presentation variable.
- Preserves: `sorting`, `selection`, `pagination`, state slots, localized labels, table semantics, TanStack types remaining internal, and the root entry remaining free of `use client`.

- [ ] **Step 1: Create and validate the corrective work item and trace**

Append a focused subsection to `.scratch/ui-foundation/spec.md` that references the approved design and states the visual-only scope. Add this row to the map before the dependency diagram:

```markdown
| 25 | [细化 DataTable 视觉层级](issues/25-refine-data-table-visual-hierarchy.md) | ready-for-agent | 06（实现状态） |
```

Create the ticket with this contract:

```markdown
# 细化 DataTable 视觉层级

Status: ready-for-agent

Type: improvement

Blocked by: 06（实现状态）

## 目标

按已批准的方案 A 细化 DataTable 的轻边界、左右 gutter、表格滚动区和独立分页底栏。

## 范围

- 24px 默认与 20px Compact 两端 gutter。
- 表格专属横向滚动区、轻描边、微阴影和独立分页底栏。
- 缩短 Story 行操作可见文案，同时保留完整可访问名称。

不改变公共 props、受控状态、TanStack Adapter、业务列或分页协议。

## 验收

- 结构、样式、Story、自动化门禁和 Default/Compact 人工视觉与键盘检查满足已批准设计。
```

Create `task.json` against the repository schema with requirements `REQ-001` visual hierarchy, `REQ-002` edge gutters, `REQ-003` scroll/footer structure, and `REQ-004` Story/accessibility preservation. Map them to `AC-001` through `AC-006`: light shell, exact gutters, footer separation, caller-owned short action presentation, automated gates, and manual Default/Compact acceptance. Use the current full HEAD as `execution.baseCommit`; reference the new design specification and `.trace/ui-foundation/06-build-data-table/task.json` as sources. Auto-approve only after observing the ticket is `ready-for-agent` and Task 6 is `implemented`, then set the ticket to `claimed` and trace to `in-progress`.

Run:

```bash
python3 /Users/zhengwei/code/travel-china/.agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy --repo-root .
```

Expected: exit 0 before any component or test modification.

- [ ] **Step 2: Write failing structural and style-contract tests**

Extend `data-table.test.tsx` with a test that renders sorting and pagination, then asserts the table is inside the named scroll region while pagination is its sibling outside that region:

```tsx
it("separates the quiet table scroller from the padded pagination footer", () => {
  renderTable({
    pagination: { onChange: vi.fn(), pageCount: 3, pageIndex: 1 },
    sorting: { onChange: vi.fn(), value: [] },
  });

  const table = screen.getByRole("table", { name: "文件清单" });
  const region = screen.getByRole("region", { name: "文件清单" });
  const navigation = screen.getByRole("navigation", { name: "文件清单" });
  const shell = region.parentElement;

  expect(region).toContainElement(table);
  expect(region).not.toContainElement(navigation);
  expect(shell).toContainElement(navigation);
  expect(region).toHaveClass("overflow-x-auto");
  expect(shell).toHaveClass(
    "[--data-table-edge-padding:var(--space-6)]",
    "[[data-density=compact]_&]:[--data-table-edge-padding:var(--space-5)]",
    "shadow-[var(--shadow-raised)]",
    "ring-border/20",
  );
  expect(navigation).toHaveClass(
    "border-border/20",
    "bg-[var(--color-surface-subtle)]",
    "px-[var(--data-table-edge-padding)]",
  );
});
```

Add a second assertion for edge cells and the single-cell state row:

```tsx
expect(screen.getByRole("columnheader", { name: "名称" })).toHaveClass(
  "first:ps-[var(--data-table-edge-padding)]",
);
expect(screen.getByRole("columnheader", { name: "操作" })).toHaveClass(
  "last:pe-[var(--data-table-edge-padding)]",
);
```

Render loading without a selection column and assert the status cell uses `px-[var(--data-table-edge-padding)]`. Render selection and assert the selection header uses `ps-[var(--data-table-edge-padding)]`; the last action header still retains the end gutter.

- [ ] **Step 3: Run the new test and capture the behavioral RED**

Run:

```bash
pnpm --filter @travel-china/ui exec vitest run \
  src/components/data-table/data-table.test.tsx \
  --testNamePattern "separates|edge gutter"
```

Expected: executable assertions fail because pagination is currently inside the `role="region"` overflow container and the new shell/gutter/footer classes are absent. A missing-module, configuration or Node PATH error is not valid RED evidence.

- [ ] **Step 4: Split the visual shell without changing table behavior**

Add these responsibilities to `dataTableStyles`:

```ts
shell:
  "w-full overflow-hidden rounded-container bg-surface shadow-[var(--shadow-raised)] ring-1 ring-inset ring-border/20 [--data-table-edge-padding:var(--space-6)] [[data-density=compact]_&]:[--data-table-edge-padding:var(--space-5)]",
region: "w-full overflow-x-auto",
head: "border-b border-border/20 bg-[var(--color-surface-subtle)] text-[var(--color-text-secondary)]",
body: "divide-y divide-border/15",
header:
  "h-[var(--table-row-height)] px-[var(--control-padding-x-md)] align-middle text-sm font-medium first:ps-[var(--data-table-edge-padding)] last:pe-[var(--data-table-edge-padding)]",
cell:
  "max-w-0 px-[var(--control-padding-x-md)] py-0 align-middle text-sm text-text first:ps-[var(--data-table-edge-padding)] last:pe-[var(--data-table-edge-padding)]",
pagination:
  "flex items-center justify-end gap-[var(--density-gap)] border-t border-border/20 bg-[var(--color-surface-subtle)] px-[var(--data-table-edge-padding)] py-[var(--density-gap)]",
statusCell:
  "h-[var(--table-row-height)] px-[var(--data-table-edge-padding)] text-center text-sm text-[var(--color-text-secondary)]",
```

Give `selectionCell` an explicit start gutter so its checkbox is not centered against the outer edge:

```ts
selectionCell:
  "w-[calc(var(--data-table-edge-padding)+var(--space-6))] ps-[var(--data-table-edge-padding)] pe-[var(--space-3)] text-center",
```

In `data-table.tsx`, wrap the existing named region and optional pagination in the new shell. Keep the table in the named `role="region"` scroller, close that region immediately after `</table>`, then render the existing `<nav>` as a sibling. Change only previous/next `Button` presentation from `variant="outline"` to `variant="ghost"`; retain visible labels, click guards, disabled state and callbacks verbatim.

- [ ] **Step 5: Run focused GREEN and the existing behavior suite**

Run:

```bash
pnpm --filter @travel-china/ui exec vitest run \
  src/components/data-table/data-table.test.tsx
```

Expected: all DataTable tests pass, including sorting, selection, current-page select-all, pagination, four data states, stable ids and axe.

- [ ] **Step 6: Refine Story action presentation without changing the component API**

In `ControlledDataTable` and `RowActions`, keep the caller-owned ordinary column renderer but shorten the visible label and preserve the full row identity:

```tsx
cell: ({ row }) => (
  <Button
    aria-label={`Open ${row.name}`}
    size="sm"
    type="button"
    variant="ghost"
  >
    Open
  </Button>
),
```

Keep the Chinese/English/Russian fixture rows, long-cell overflow Story, Default density and Compact density. Do not add page-number controls or business-specific actions.

- [ ] **Step 7: Run all automated gates**

Run with `PATH="/Users/zhengwei/.nvm/versions/node/v26.5.1/bin:$PATH"`:

```bash
pnpm --filter @travel-china/ui test
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
NODE_OPTIONS=--disable-warning=DEP0205 pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
python3 /Users/zhengwei/code/travel-china/.agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy --repo-root .
git diff --check
```

Expected: 90 or more UI tests pass; every other command exits 0 without new warning output.

- [ ] **Step 8: Perform visual and keyboard acceptance in Storybook**

Open both `Components/DataTable/Controlled Sorting Selection And Pagination` and `Components/DataTable/Compact`.

Visually verify:

- one quiet rounded shell with light ring and subtle shadow;
- 24px Default and 20px Compact edge gutters around first/last content and footer;
- pagination footer is visually separated and does not move with horizontal table overflow;
- short visible row action does not touch the right edge;
- long Latin, Chinese and Russian content remains readable or ellipsized without clipping the footer.

Using only Tab, Shift+Tab, Space and Enter, verify selection, sort, row action and pagination focus order, names, activation and single-layer visible focus. Record the user-confirmed result in the trace; do not substitute automated user-event tests for the manual result.

- [ ] **Step 9: Commit implementation and close the corrective trace**

Commit the ticket, trace contract, tests, component and Story changes with:

```bash
git add \
  .scratch/ui-foundation/spec.md \
  .scratch/ui-foundation/map.md \
  .scratch/ui-foundation/issues/25-refine-data-table-visual-hierarchy.md \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy/task.json \
  packages/ui/src/components/data-table/data-table.styles.ts \
  packages/ui/src/components/data-table/data-table.tsx \
  packages/ui/src/components/data-table/data-table.test.tsx \
  packages/ui/src/components/data-table/data-table.stories.tsx
git commit -m "fix(ui): refine data table visual hierarchy" \
  -m "Task-ID: ui-foundation/25-refine-data-table-visual-hierarchy"
```

After every automated and manual criterion passes, generate `result.json`, resolve ticket 25, complete its map lifecycle, set the trace to `closed`, and run:

```bash
python3 /Users/zhengwei/code/travel-china/.agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy \
  --repo-root . --check-git
```

Then make the separate closure commit:

```bash
git add \
  .scratch/ui-foundation/map.md \
  .scratch/ui-foundation/issues/25-refine-data-table-visual-hierarchy.md \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy/task.json \
  .trace/ui-foundation/25-refine-data-table-visual-hierarchy/result.json
git commit -m "chore(trace): close ui-foundation/25-refine-data-table-visual-hierarchy"
```
