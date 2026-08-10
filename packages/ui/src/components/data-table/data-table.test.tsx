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

function renderTable(overrides: Partial<ComponentProps<typeof DataTable<FileRow>>> = {}) {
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
            accessor: (row) => row.name,
            header: "名称",
            id: "name",
            sortable: true,
          },
        ],
      }),
    ).toThrow("DataTable sortable columns require sortLabel");
  });

  it("renders semantic accessible headers, stable row ids and keyboard-reachable action cells", async () => {
    const user = userEvent.setup();
    renderTable();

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
    expect(screen.getByText("Ada 的长文件名").closest("tr")).toHaveAttribute(
      "data-row-id",
      "file-ada",
    );

    await user.tab();
    expect(screen.getByRole("button", { name: "按名称升序排序" })).toHaveFocus();
    await user.tab();
    expect(screen.getByRole("button", { name: "打开 Ada 的长文件名" })).toHaveFocus();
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
    expect(screen.getByRole("button", { name: "按名称升序排序" })).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(onSortingChange).toHaveBeenCalledWith([
      { direction: "asc", id: "name" },
    ]);
    unmount();

    function ControlledSortingTable() {
      const [sorting, setSorting] = useState<readonly { direction: "asc" | "desc"; id: string }[]>([]);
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
    expect(screen.getByRole("button", { name: "按名称降序排序" })).toBeVisible();
  });

  it("uses controlled localized selection without exposing row objects", async () => {
    const user = userEvent.setup();
    const onSelectionChange = vi.fn();
    renderTable({
      selection: {
        getRowLabel: (row) => row.name,
        onChange: onSelectionChange,
        value: {},
      },
    });

    await user.tab();
    expect(screen.getByRole("checkbox", { name: "选择所有行" })).toHaveFocus();
    await user.tab();
    expect(screen.getByRole("button", { name: "按名称升序排序" })).toHaveFocus();
    await user.tab();
    const adaCheckbox = screen.getByRole("checkbox", { name: "选择行 Ada 的长文件名" });
    expect(adaCheckbox).toHaveFocus();
    await user.keyboard(" ");
    expect(onSelectionChange).toHaveBeenCalledWith({ "file-ada": true });

    await user.click(screen.getByRole("checkbox", { name: "选择所有行" }));
    expect(onSelectionChange).toHaveBeenLastCalledWith({
      "file-ada": true,
      "file-bao": true,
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
        pagination={{ onChange: onPaginationChange, pageCount: 3, pageIndex: 2 }}
        tableLabel="文件清单"
      />,
    );
    expect(screen.getByRole("button", { name: "下一页" })).toBeDisabled();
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
