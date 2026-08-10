import type { ReactNode } from "react";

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
  cell?: (context: DataTableColumnContext<T>) => ReactNode;
  header: ReactNode;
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

export interface DataTableProps<T> {
  columns: readonly DataTableColumn<T>[];
  data: readonly T[];
  emptyContent?: ReactNode;
  errorContent?: ReactNode;
  getRowId: (row: T) => string;
  labels: DataTableLabels;
  loading?: boolean;
  loadingContent?: ReactNode;
  pagination?: {
    onChange: (pageIndex: number) => void;
    pageCount: number;
    pageIndex: number;
  };
  selection?: {
    getRowLabel: (row: T) => string;
    onChange: (selection: DataTableSelection) => void;
    value: DataTableSelection;
  };
  sorting?: {
    onChange: (sorting: readonly DataTableSort[]) => void;
    value: readonly DataTableSort[];
  };
  tableLabel: string;
}
