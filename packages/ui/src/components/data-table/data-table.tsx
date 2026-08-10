"use client";

import {
  functionalUpdate,
  rowPaginationFeature,
  rowSelectionFeature,
  rowSortingFeature,
  tableFeatures,
  useTable,
  type ColumnDef,
  type PaginationState,
  type RowSelectionState,
  type SortingState,
  type Updater,
} from "@tanstack/react-table";
import { useMemo } from "react";

import { Button } from "../button";
import { mergeClasses } from "../../internal/merge-classes";
import { dataTableStyles } from "./data-table.styles";
import type {
  DataTableColumn,
  DataTableProps,
  DataTableSelection,
  DataTableSort,
} from "./data-table.types";

const dataTableFeatures = tableFeatures({
  rowPaginationFeature,
  rowSelectionFeature,
  rowSortingFeature,
});

type DataTableFeatures = typeof dataTableFeatures;
type AdapterRow = Record<string, unknown>;

function toTanStackSorting(sorting: readonly DataTableSort[]): SortingState {
  return sorting.map(({ direction, id }) => ({
    desc: direction === "desc",
    id,
  }));
}

function fromTanStackSorting(sorting: SortingState): readonly DataTableSort[] {
  return sorting.map(({ desc, id }) => ({
    direction: desc ? "desc" : "asc",
    id,
  }));
}

function toTanStackSelection(selection: DataTableSelection): Record<string, true> {
  return Object.fromEntries(
    Object.entries(selection).flatMap(([id, selected]) =>
      selected ? [[id, true] as const] : [],
    ),
  );
}

function fromTanStackSelection(selection: Record<string, true>): DataTableSelection {
  return Object.fromEntries(Object.keys(selection).map((id) => [id, true]));
}

function renderValue(value: unknown) {
  if (typeof value === "string" || typeof value === "number") return value;
  return value == null ? null : String(value);
}

function createColumns<T>({
  columns,
  selection,
}: {
  columns: readonly DataTableColumn<T>[];
  selection: DataTableProps<T>["selection"] | undefined;
}): ColumnDef<
  DataTableFeatures,
  AdapterRow,
  unknown
>[] {
  for (const column of columns) {
    if (column.sortable && column.sortLabel === undefined) {
      throw new Error("DataTable sortable columns require sortLabel.");
    }
  }

  const dataColumns = columns.map((column) => ({
    accessorFn: (row: AdapterRow) => column.accessor?.(row as T),
    cell: (context: { getValue: () => unknown; row: { original: AdapterRow } }) =>
      column.cell?.({
        row: context.row.original as T,
        value: context.getValue(),
      }) ?? renderValue(context.getValue()),
    enableSorting: column.sortable === true,
    header: "",
    id: column.id,
  }));

  if (selection === undefined) return dataColumns;

  return [
    {
      cell: "",
      enableSorting: false,
      header: "",
      id: "__selection",
    },
    ...dataColumns,
  ];
}

export function DataTable<T>({
  columns,
  data,
  emptyContent,
  errorContent,
  getRowId,
  labels,
  loading = false,
  loadingContent,
  pagination,
  selection,
  sorting,
  tableLabel,
}: DataTableProps<T>) {
  const tableColumns = useMemo(
    () => createColumns({ columns, selection }),
    [columns, selection],
  );
  const table = useTable({
    autoResetPageIndex: false,
    columns: tableColumns,
    data: data as readonly AdapterRow[],
    enableMultiSort: false,
    enableSortingRemoval: false,
    features: dataTableFeatures,
    getRowId: (row) => getRowId(row as T),
    manualPagination: true,
    manualSorting: true,
    ...(pagination === undefined
      ? {}
      : {
          onPaginationChange: (updater: Updater<PaginationState>) => {
            const next = functionalUpdate(updater, {
              pageIndex: pagination.pageIndex,
              pageSize: 1,
            });
            pagination.onChange(next.pageIndex);
          },
          pageCount: pagination.pageCount,
        }),
    ...(selection === undefined
      ? {}
      : {
          onRowSelectionChange: (updater: Updater<RowSelectionState>) =>
            selection.onChange(
              fromTanStackSelection(
                functionalUpdate(updater, toTanStackSelection(selection.value)),
              ),
            ),
        }),
    ...(sorting === undefined
      ? {}
      : {
          onSortingChange: (updater: Updater<SortingState>) =>
            sorting.onChange(
              fromTanStackSorting(
                functionalUpdate(updater, toTanStackSorting(sorting.value)),
              ),
            ),
        }),
    sortDescFirst: false,
    state: {
      ...(pagination === undefined
        ? {}
        : { pagination: { pageIndex: pagination.pageIndex, pageSize: 1 } }),
      ...(selection === undefined
        ? {}
        : { rowSelection: toTanStackSelection(selection.value) }),
      ...(sorting === undefined
        ? {}
        : { sorting: toTanStackSorting(sorting.value) }),
    },
  });
  const columnById = new Map(columns.map((column) => [column.id, column]));
  const statusContent = loading
    ? loadingContent
    : errorContent !== undefined
      ? errorContent
      : data.length === 0
        ? emptyContent
        : undefined;

  return (
    <div aria-label={tableLabel} className={dataTableStyles.region} role="region">
      <table aria-label={tableLabel} className={dataTableStyles.table}>
        <thead className={dataTableStyles.head}>
          {table.getHeaderGroups().map((headerGroup) => (
            <tr key={headerGroup.id}>
              {headerGroup.headers.map((header) => {
                if (header.isPlaceholder) return <th key={header.id} />;

                if (header.column.id === "__selection") {
                  return (
                    <th
                      className={mergeClasses(dataTableStyles.header, dataTableStyles.selectionCell)}
                      key={header.id}
                      scope="col"
                    >
                      <input
                        aria-label={labels.selectAllRows}
                        checked={table.getIsAllRowsSelected()}
                        className={dataTableStyles.checkbox}
                        onClick={table.getToggleAllRowsSelectedHandler()}
                        type="checkbox"
                      />
                    </th>
                  );
                }

                const column = columnById.get(header.column.id)!;
                const sorted = header.column.getIsSorted();
                const sortName =
                  sorted === "asc"
                    ? labels.sortDescending(column.sortLabel!)
                    : labels.sortAscending(column.sortLabel!);

                return (
                  <th
                    aria-sort={
                      sorted === "asc" ? "ascending" : sorted === "desc" ? "descending" : "none"
                    }
                    className={mergeClasses(
                      dataTableStyles.header,
                      dataTableStyles.align[column.align ?? "start"],
                    )}
                    key={header.id}
                    scope="col"
                  >
                    {column.sortable ? (
                      <Button
                        aria-label={sortName}
                        className={dataTableStyles.sortButton}
                        onClick={() => header.column.toggleSorting()}
                        size="sm"
                        type="button"
                        variant="ghost"
                      >
                        {column.header}
                      </Button>
                    ) : (
                      column.header
                    )}
                  </th>
                );
              })}
            </tr>
          ))}
        </thead>
        <tbody className={dataTableStyles.body}>
          {statusContent === undefined ? (
            table.getRowModel().rows.map((row) => (
              <tr className={dataTableStyles.row} data-row-id={row.id} key={row.id}>
                {row.getAllCells().map((cell) => {
                  if (cell.column.id === "__selection") {
                    const rowLabel = selection!.getRowLabel(row.original as T);
                    return (
                      <td
                        className={mergeClasses(dataTableStyles.cell, dataTableStyles.selectionCell)}
                        key={cell.id}
                      >
                        <input
                          aria-label={labels.selectRow(rowLabel)}
                          checked={row.getIsSelected()}
                          className={dataTableStyles.checkbox}
                          onClick={row.getToggleSelectedHandler()}
                          type="checkbox"
                        />
                      </td>
                    );
                  }

                  const column = columnById.get(cell.column.id)!;
                  return (
                    <td
                      className={mergeClasses(
                        dataTableStyles.cell,
                        dataTableStyles.align[column.align ?? "start"],
                      )}
                      key={cell.id}
                    >
                      <span className={dataTableStyles.cellContent}>
                        <table.FlexRender cell={cell} />
                      </span>
                    </td>
                  );
                })}
              </tr>
            ))
          ) : (
            <tr className={dataTableStyles.row}>
              <td className={dataTableStyles.statusCell} colSpan={table.getAllLeafColumns().length}>
                {statusContent}
              </td>
            </tr>
          )}
        </tbody>
      </table>
      {pagination === undefined ? null : (
        <nav aria-label={tableLabel} className={dataTableStyles.pagination}>
          <Button
            disabled={!table.getCanPreviousPage()}
            onClick={() => table.previousPage()}
            size="sm"
            type="button"
            variant="outline"
          >
            {labels.previousPage}
          </Button>
          <output className={dataTableStyles.pageLabel}>
            {labels.page(pagination.pageIndex + 1, pagination.pageCount)}
          </output>
          <Button
            disabled={!table.getCanNextPage()}
            onClick={() => table.nextPage()}
            size="sm"
            type="button"
            variant="outline"
          >
            {labels.nextPage}
          </Button>
        </nav>
      )}
    </div>
  );
}

export type {
  DataTableAlign,
  DataTableColumn,
  DataTableColumnContext,
  DataTableLabels,
  DataTableProps,
  DataTableSelection,
  DataTableSort,
  DataTableSortDirection,
} from "./data-table.types";
