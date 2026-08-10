import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState, type ComponentProps } from "react";
import { describe, expect, it, vi } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import {
  DataTable,
  type DataTableColumn,
  type DataTableLabels,
} from "./data-table";

type FileRow = {
  id: string;
  name: string;
  owner: string;
};

const rows: readonly FileRow[] = [
  { id: "file-ada", name: "Ada 的长文件名", owner: "Ada" },
  { id: "file-bao", name: "报表.csv", owner: "Bao" },
];

const labels: DataTableLabels = {
  nextPage: "下一页",
  page: (current, total) => `第 ${current} 页，共 ${total} 页`,
  previousPage: "上一页",
  selectAllRows: "选择所有行",
  selectRow: (rowLabel) => `选择行 ${rowLabel}`,
  sortAscending: (column) => `按${column}升序排序`,
  sortDescending: (column) => `按${column}降序排序`,
};

const columns: readonly DataTableColumn<FileRow>[] = [
  {
    accessor: (row) => row.name,
    header: "名称",
    id: "name",
    sortable: true,
    sortLabel: "名称",
  },
  {
    accessor: (row) => row.owner,
    header: "负责人",
    id: "owner",
  },
  {
    align: "end",
    cell: ({ row }) => <button type="button">打开 {row.name}</button>,
    header: "操作",
    id: "actions",
  },
];

type SortableColumn = Extract<DataTableColumn<FileRow>, { sortable: true }>;

const typedSortableColumn: SortableColumn = {
  accessor: (row) => row.name,
  header: "名称",
  id: "name",
  sortable: true,
  sortLabel: "名称",
};

// @ts-expect-error sortable columns must provide a localized plain-text sort label
const missingSortableLabel: SortableColumn = {
  accessor: (row) => row.name,
  header: "名称",
  id: "name",
  sortable: true,
};

void typedSortableColumn;
void missingSortableLabel;

function renderTable(
  overrides: Partial<ComponentProps<typeof DataTable<FileRow>>> = {},
) {
  return render(
    <DataTable
      columns={columns}
      data={rows}
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="文件清单"
      {...overrides}
    />,
  );
}

describe("DataTable", () => {
  it("requires a plain-text sort label for every sortable column", () => {
    expect(() =>
      renderTable({
        columns: [
          {
            accessor: (row: FileRow) => row.name,
            header: "名称",
            id: "name",
            sortable: true,
          },
        ] as unknown as readonly DataTableColumn<FileRow>[],
      }),
    ).toThrow("DataTable sortable columns require sortLabel");
  });

  it("renders semantic accessible headers, stable row ids and keyboard-reachable action cells", async () => {
    const user = userEvent.setup();
    renderTable({ sorting: { onChange: vi.fn(), value: [] } });

    const table = screen.getByRole("table", { name: "文件清单" });
    expect(table).toBeVisible();
    expect(screen.getByRole("columnheader", { name: "名称" })).toHaveAttribute(
      "scope",
      "col",
    );
    expect(screen.getByRole("columnheader", { name: "名称" })).toHaveAttribute(
      "aria-sort",
      "none",
    );
    expect(
      screen.getByRole("columnheader", { name: "负责人" }),
    ).not.toHaveAttribute("aria-sort");
    expect(screen.getByText("Ada 的长文件名").closest("tr")).toHaveAttribute(
      "data-row-id",
      "file-ada",
    );

    await user.tab();
    expect(
      screen.getByRole("button", { name: "按名称升序排序" }),
    ).toHaveFocus();
    await user.tab();
    expect(
      screen.getByRole("button", { name: "打开 Ada 的长文件名" }),
    ).toHaveFocus();
  });

  it("does not expose sort controls or aria-sort when controlled sorting is absent", () => {
    renderTable();

    expect(
      screen.queryByRole("button", { name: "按名称升序排序" }),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole("columnheader", { name: "名称" }),
    ).not.toHaveAttribute("aria-sort");
  });

  it("preserves an explicit null result from a custom cell renderer", () => {
    renderTable({
      columns: [
        {
          accessor: (row) => row.name,
          cell: () => null,
          header: "可空自定义内容",
          id: "nullable",
        },
      ],
      data: [rows[0]!],
    });

    const cell = screen
      .getByRole("columnheader", { name: "可空自定义内容" })
      .closest("table")
      ?.querySelector("tbody td");
    expect(cell).toHaveTextContent("");
    expect(screen.queryByText("Ada 的长文件名")).not.toBeInTheDocument();
  });

  it("formats sort labels only for sortable columns", () => {
    const strictLabels: DataTableLabels = {
      ...labels,
      sortAscending: (column) => column.toLocaleUpperCase(),
      sortDescending: (column) => column.toLocaleLowerCase(),
    };

    expect(() =>
      renderTable({
        labels: strictLabels,
        sorting: { onChange: vi.fn(), value: [] },
      }),
    ).not.toThrow();
    expect(screen.getByRole("button", { name: "名称" })).toBeVisible();
  });

  it("emits project-owned controlled sorting and reflects the supplied sort state", async () => {
    const user = userEvent.setup();
    const onSortingChange = vi.fn();
    const { unmount } = renderTable({
      sorting: {
        onChange: onSortingChange,
        value: [],
      },
    });

    await user.tab();
    expect(
      screen.getByRole("button", { name: "按名称升序排序" }),
    ).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(onSortingChange).toHaveBeenCalledWith([
      { direction: "asc", id: "name" },
    ]);
    unmount();

    function ControlledSortingTable() {
      const [sorting, setSorting] = useState<
        readonly { direction: "asc" | "desc"; id: string }[]
      >([]);
      return (
        <DataTable
          columns={columns}
          data={rows}
          getRowId={(row) => row.id}
          labels={labels}
          sorting={{ onChange: setSorting, value: sorting }}
          tableLabel="受控文件清单"
        />
      );
    }

    render(<ControlledSortingTable />);
    await user.click(screen.getByRole("button", { name: "按名称升序排序" }));
    expect(screen.getByRole("columnheader", { name: "名称" })).toHaveAttribute(
      "aria-sort",
      "ascending",
    );
    expect(
      screen.getByRole("button", { name: "按名称降序排序" }),
    ).toBeVisible();
  });

  it("uses controlled localized selection without exposing row objects", async () => {
    const user = userEvent.setup();
    const onSelectionChange = vi.fn();
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => undefined);
    renderTable({
      selection: {
        getRowLabel: (row) => row.name,
        onChange: onSelectionChange,
        value: {},
      },
      sorting: { onChange: vi.fn(), value: [] },
    });

    await user.tab();
    expect(screen.getByRole("checkbox", { name: "选择所有行" })).toHaveFocus();
    await user.tab();
    expect(
      screen.getByRole("button", { name: "按名称升序排序" }),
    ).toHaveFocus();
    await user.tab();
    const adaCheckbox = screen.getByRole("checkbox", {
      name: "选择行 Ada 的长文件名",
    });
    expect(adaCheckbox).toHaveFocus();
    await user.keyboard(" ");
    expect(onSelectionChange).toHaveBeenCalledWith({ "file-ada": true });

    await user.click(screen.getByRole("checkbox", { name: "选择所有行" }));
    expect(onSelectionChange).toHaveBeenLastCalledWith({
      "file-ada": true,
      "file-bao": true,
    });
    expect(consoleError).not.toHaveBeenCalled();
    consoleError.mockRestore();
  });

  it("exposes empty, partial and complete controlled selection states", () => {
    const selection = {
      getRowLabel: (row: FileRow) => row.name,
      onChange: vi.fn(),
      value: {},
    };
    const { rerender } = renderTable({ data: [], selection });
    const selectAll = screen.getByRole<HTMLInputElement>("checkbox", {
      name: "选择所有行",
    });
    expect(selectAll.checked).toBe(false);
    expect(selectAll.indeterminate).toBe(false);
    expect(selectAll).toHaveAttribute("aria-checked", "false");

    rerender(
      <DataTable
        columns={columns}
        data={rows}
        getRowId={(row) => row.id}
        labels={labels}
        selection={{ ...selection, value: { "file-ada": true } }}
        tableLabel="文件清单"
      />,
    );
    expect(selectAll.checked).toBe(false);
    expect(selectAll.indeterminate).toBe(true);
    expect(selectAll).toHaveAttribute("aria-checked", "mixed");

    rerender(
      <DataTable
        columns={columns}
        data={rows}
        getRowId={(row) => row.id}
        labels={labels}
        selection={{
          ...selection,
          value: { "file-ada": true, "file-bao": true },
        }}
        tableLabel="文件清单"
      />,
    );
    expect(selectAll.checked).toBe(true);
    expect(selectAll.indeterminate).toBe(false);
    expect(selectAll).toHaveAttribute("aria-checked", "true");
  });

  it("treats retained off-page selection as empty and preserves it when selecting this page", async () => {
    const user = userEvent.setup();
    const onSelectionChange = vi.fn();
    renderTable({
      selection: {
        getRowLabel: (row) => row.name,
        onChange: onSelectionChange,
        value: { "file-on-another-page": true },
      },
    });

    const selectAll = screen.getByRole<HTMLInputElement>("checkbox", {
      name: "选择所有行",
    });
    expect(selectAll.checked).toBe(false);
    expect(selectAll.indeterminate).toBe(false);
    expect(selectAll).toHaveAttribute("aria-checked", "false");

    await user.click(selectAll);
    expect(onSelectionChange).toHaveBeenLastCalledWith({
      "file-ada": true,
      "file-bao": true,
      "file-on-another-page": true,
    });
  });

  it("uses zero-based controlled pagination and disables boundary controls", async () => {
    const user = userEvent.setup();
    const onPaginationChange = vi.fn();
    const { rerender } = renderTable({
      pagination: {
        onChange: onPaginationChange,
        pageCount: 3,
        pageIndex: 0,
      },
    });

    expect(screen.getByText("第 1 页，共 3 页")).toBeVisible();
    expect(screen.getByRole("button", { name: "上一页" })).toBeDisabled();
    const nextPage = screen.getByRole("button", { name: "下一页" });
    nextPage.focus();
    await user.keyboard("{Enter}");
    expect(onPaginationChange).toHaveBeenCalledWith(1);

    rerender(
      <DataTable
        columns={columns}
        data={rows}
        getRowId={(row) => row.id}
        labels={labels}
        pagination={{
          onChange: onPaginationChange,
          pageCount: 3,
          pageIndex: 2,
        }}
        tableLabel="文件清单"
      />,
    );
    expect(screen.getByRole("button", { name: "下一页" })).toBeDisabled();
  });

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
      "rounded-[var(--radius-container)]",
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

  it("preserves edge gutters for ordinary, state and selection cells", () => {
    const { unmount } = renderTable({
      loading: true,
      loadingContent: "正在加载文件",
    });

    expect(screen.getByRole("columnheader", { name: "名称" })).toHaveClass(
      "first:ps-[var(--data-table-edge-padding)]",
    );
    expect(screen.getByRole("columnheader", { name: "操作" })).toHaveClass(
      "last:pe-[var(--data-table-edge-padding)]",
    );
    expect(screen.getByText("正在加载文件").closest("td")).toHaveClass(
      "px-[var(--data-table-edge-padding)]",
    );
    unmount();

    renderTable({
      selection: {
        getRowLabel: (row) => row.name,
        onChange: vi.fn(),
        value: {},
      },
    });

    expect(
      screen.getByRole("checkbox", { name: "选择所有行" }).closest("th"),
    ).toHaveClass("ps-[var(--data-table-edge-padding)]");
    expect(screen.getByRole("columnheader", { name: "操作" })).toHaveClass(
      "last:pe-[var(--data-table-edge-padding)]",
    );
  });

  it("labels an empty pagination set as page zero and never emits an out-of-range change", async () => {
    const user = userEvent.setup();
    const onPaginationChange = vi.fn();
    const page = vi.fn(() => "没有可用页面");
    renderTable({
      labels: { ...labels, page },
      pagination: { onChange: onPaginationChange, pageCount: 0, pageIndex: 0 },
    });

    expect(page).toHaveBeenLastCalledWith(0, 0);
    expect(screen.getByText("没有可用页面")).toBeVisible();
    const previous = screen.getByRole("button", { name: "上一页" });
    const next = screen.getByRole("button", { name: "下一页" });
    expect(previous).toBeDisabled();
    expect(next).toBeDisabled();
    await user.click(previous);
    await user.click(next);
    expect(onPaginationChange).not.toHaveBeenCalled();
  });

  it("renders loading before every other state without stale rows", () => {
    renderTable({
      emptyContent: "没有文件",
      errorContent: "加载失败",
      loading: true,
      loadingContent: "正在加载文件",
    });

    expect(screen.getByText("正在加载文件")).toBeVisible();
    expect(screen.queryByText("Ada 的长文件名")).not.toBeInTheDocument();
    expect(screen.queryByText("加载失败")).not.toBeInTheDocument();
  });

  it("hides stale rows while loading even without loading content", () => {
    renderTable({ loading: true });

    expect(screen.queryByText("Ada 的长文件名")).not.toBeInTheDocument();
  });

  it("renders an error state without stale rows", () => {
    renderTable({ errorContent: "加载失败" });

    expect(screen.getByText("加载失败")).toBeVisible();
    expect(screen.queryByText("Ada 的长文件名")).not.toBeInTheDocument();
  });

  it("renders an empty state without stale rows", () => {
    renderTable({ data: [], emptyContent: "没有文件" });

    expect(screen.getByText("没有文件")).toBeVisible();
    expect(screen.queryByText("Ada 的长文件名")).not.toBeInTheDocument();
  });

  it("rejects public column ids reserved for internal selection", () => {
    expect(() =>
      renderTable({
        columns: [
          {
            accessor: (row) => row.name,
            header: "名称",
            id: "__selection",
          },
        ],
      }),
    ).toThrow('DataTable column id "__selection" is reserved.');
  });

  it("rejects duplicate public column ids instead of assigning cells ambiguously", () => {
    expect(() =>
      renderTable({
        columns: [
          { accessor: (row) => row.name, header: "名称", id: "name" },
          { accessor: (row) => row.owner, header: "负责人", id: "name" },
        ],
      }),
    ).toThrow("DataTable columns require unique ids.");
  });

  it("has no axe violations with sorting, selection and pagination", async () => {
    const { container } = renderTable({
      pagination: { onChange: vi.fn(), pageCount: 3, pageIndex: 1 },
      selection: {
        getRowLabel: (row) => row.name,
        onChange: vi.fn(),
        value: { "file-ada": true },
      },
      sorting: { onChange: vi.fn(), value: [{ direction: "asc", id: "name" }] },
    });

    await expectNoA11yViolations(container);
  });
});
