export const dataTableStyles = {
  align: {
    center: "text-center",
    end: "text-end",
    start: "text-start",
  },
  body: "divide-y divide-border/15",
  cell:
    "max-w-0 px-[var(--control-padding-x-md)] py-0 align-middle text-sm text-text first:ps-[var(--data-table-edge-padding)] last:pe-[var(--data-table-edge-padding)]",
  cellContent: "block overflow-hidden text-ellipsis whitespace-nowrap",
  checkbox:
    "size-4 rounded-control border-border accent-[var(--color-action-primary)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2",
  head:
    "border-b border-border/20 bg-[var(--color-surface-subtle)] text-[var(--color-text-secondary)]",
  header:
    "h-[var(--table-row-height)] px-[var(--control-padding-x-md)] align-middle text-sm font-medium first:ps-[var(--data-table-edge-padding)] last:pe-[var(--data-table-edge-padding)]",
  pageLabel: "min-w-28 text-center text-sm text-[var(--color-text-secondary)]",
  pagination:
    "flex items-center justify-end gap-[var(--density-gap)] border-t border-border/20 bg-[var(--color-surface-subtle)] px-[var(--data-table-edge-padding)] py-[var(--density-gap)]",
  region: "w-full overflow-x-auto",
  row: "h-[var(--table-row-height)] hover:bg-[var(--color-surface-subtle)]",
  selectionCell:
    "w-[calc(var(--data-table-edge-padding)+var(--space-6))] ps-[var(--data-table-edge-padding)] pe-[var(--space-3)] text-center",
  shell:
    "w-full overflow-hidden rounded-[var(--radius-container)] bg-surface shadow-[var(--shadow-raised)] ring-1 ring-inset ring-border/20 [--data-table-edge-padding:var(--space-6)] [[data-density=compact]_&]:[--data-table-edge-padding:var(--space-5)]",
  sortButton: "h-auto max-w-full px-0 py-0 font-medium",
  statusCell:
    "h-[var(--table-row-height)] px-[var(--data-table-edge-padding)] text-center text-sm text-[var(--color-text-secondary)]",
  table: "w-full min-w-max border-collapse",
} as const;
