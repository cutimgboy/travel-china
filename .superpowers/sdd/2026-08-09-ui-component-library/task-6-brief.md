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
