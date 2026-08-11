import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";

import { Button } from "../button";
import {
  DataTable,
  type DataTableColumn,
  type DataTableLabels,
  type DataTableSelection,
  type DataTableSort,
} from "./data-table";

type WorkItem = {
  assignee: string;
  id: string;
  name: string;
  status: string;
};

const rows: readonly WorkItem[] = [
  {
    assignee: "Ada",
    id: "task-ada",
    name: "Prepare accessibility notes",
    status: "Open",
  },
  {
    assignee: "Борис",
    id: "task-boris",
    name: "Проверить длинный локализованный заголовок",
    status: "In review",
  },
  {
    assignee: "陈",
    id: "task-chen",
    name: "整理通用组件验收清单",
    status: "Done",
  },
];

const labels: DataTableLabels = {
  nextPage: "Next page",
  page: (current, total) => `Page ${current} of ${total}`,
  previousPage: "Previous page",
  selectAllRows: "Select all rows",
  selectRow: (rowLabel) => `Select row ${rowLabel}`,
  sortAscending: (column) => `Sort ${column} ascending`,
  sortDescending: (column) => `Sort ${column} descending`,
};

const columns: readonly DataTableColumn<WorkItem>[] = [
  {
    accessor: (row) => row.name,
    header: "Task",
    id: "name",
    sortable: true,
    sortLabel: "task name",
  },
  { accessor: (row) => row.status, header: "Status", id: "status" },
  { accessor: (row) => row.assignee, header: "Assignee", id: "assignee" },
];

const meta = {
  title: "Components/DataTable",
  component: DataTable<WorkItem>,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: Tab and Shift+Tab move through sortable headers, selection checkboxes, row actions and pagination. Space toggles checkboxes; Enter activates sort, row actions and pagination. All visible labels are caller-provided localized content.",
      },
    },
  },
} satisfies Meta<typeof DataTable<WorkItem>>;

export default meta;

type Story = StoryObj<typeof meta>;

function ControlledDataTable({
  compact = false,
  localizedLabels = labels,
}: {
  compact?: boolean;
  localizedLabels?: DataTableLabels;
}) {
  const [sorting, setSorting] = useState<readonly DataTableSort[]>([]);
  const [selection, setSelection] = useState<DataTableSelection>({});
  const [pageIndex, setPageIndex] = useState(0);

  return (
    <div
      {...(compact ? { "data-density": "compact" } : {})}
      className="grid gap-[var(--density-gap)]"
    >
      <DataTable
        columns={[
          ...columns,
          {
            align: "end",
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
            header: "Actions",
            id: "actions",
          },
        ]}
        data={rows}
        getRowId={(row) => row.id}
        labels={localizedLabels}
        pagination={{ onChange: setPageIndex, pageCount: 3, pageIndex }}
        selection={{
          getRowLabel: (row) => row.name,
          onChange: setSelection,
          value: selection,
        }}
        sorting={{ onChange: setSorting, value: sorting }}
        tableLabel="Generic work items"
      />
      <output className="text-sm text-[var(--color-text-secondary)]">
        Sorting:{" "}
        {sorting.map((item) => `${item.id}:${item.direction}`).join(", ") ||
          "none"}
        ; selected: {Object.keys(selection).length}; page: {pageIndex + 1}
      </output>
    </div>
  );
}

export const Default: Story = {
  render: () => (
    <DataTable
      columns={columns}
      data={rows}
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="Generic work items"
    />
  ),
};

export const ControlledSortingSelectionAndPagination: Story = {
  render: () => <ControlledDataTable />,
};

export const Loading: Story = {
  render: () => (
    <DataTable
      columns={columns}
      data={rows}
      getRowId={(row) => row.id}
      labels={labels}
      loading
      loadingContent="Loading generic work items…"
      tableLabel="Loading work items"
    />
  ),
};

export const Empty: Story = {
  render: () => (
    <DataTable
      columns={columns}
      data={[]}
      emptyContent="No generic work items match this view."
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="Empty work items"
    />
  ),
};

export const Error: Story = {
  render: () => (
    <DataTable
      columns={columns}
      data={rows}
      errorContent="The generic list could not be loaded."
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="Work item error"
    />
  ),
};

export const LongCellOverflow: Story = {
  render: () => (
    <DataTable
      columns={columns}
      data={[
        {
          assignee: "Alexandra",
          id: "long-task",
          name: "A deliberately long generic task title that keeps extending beyond a compact list viewport so the outer table region can scroll safely without breaking the cell layout",
          status: "Needs additional internationalized review",
        },
      ]}
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="Long generic work item"
    />
  ),
};

export const RowActions: Story = {
  render: () => (
    <DataTable
      columns={[
        ...columns,
        {
          align: "end",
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
          header: "Actions",
          id: "actions",
        },
      ]}
      data={rows}
      getRowId={(row) => row.id}
      labels={labels}
      tableLabel="Work items with row actions"
    />
  ),
};

export const ChineseEnglishAndRussian: Story = {
  render: () => (
    <ControlledDataTable
      localizedLabels={{
        nextPage: "下一页",
        page: (current, total) => `第 ${current} 页，共 ${total} 页`,
        previousPage: "上一页",
        selectAllRows: "Выбрать все строки",
        selectRow: (rowLabel) => `选择行 ${rowLabel}`,
        sortAscending: (column) => `Сортировать ${column} по возрастанию`,
        sortDescending: (column) => `按${column}降序排序`,
      }}
    />
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <ControlledDataTable compact />,
};
