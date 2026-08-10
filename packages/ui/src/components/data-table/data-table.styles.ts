export const dataTableStyles = {
  align: {
    center: "text-center",
    end: "text-end",
    start: "text-start",
  },
  body: "divide-y divide-border",
  cell: "max-w-0 px-[var(--control-padding-x-md)] py-0 align-middle text-sm text-text",
  cellContent: "block overflow-hidden text-ellipsis whitespace-nowrap",
  checkbox:
    "size-4 rounded-control border-border accent-[var(--color-action-primary)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2",
  head: "bg-[var(--color-surface-subtle)] text-[var(--color-text-secondary)]",
  header:
    "h-[var(--table-row-height)] px-[var(--control-padding-x-md)] align-middle text-sm font-medium",
  pageLabel: "min-w-28 text-center text-sm text-[var(--color-text-secondary)]",
  pagination: "flex items-center justify-end gap-[var(--density-gap)] py-[var(--density-gap)]",
  region: "w-full overflow-x-auto rounded-container border border-border bg-surface",
  row: "h-[var(--table-row-height)] hover:bg-[var(--color-surface-subtle)]",
  selectionCell: "w-12 text-center",
  sortButton: "h-auto max-w-full px-0 py-0 font-medium",
  statusCell:
    "h-[var(--table-row-height)] px-[var(--control-padding-x-md)] text-center text-sm text-[var(--color-text-secondary)]",
  table: "w-full min-w-max border-collapse",
} as const;
