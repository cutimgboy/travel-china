import { mergeClasses } from "../../internal/merge-classes";

const triggerBaseStyles =
  "flex w-full items-center justify-between gap-2 rounded-control border border-border bg-surface px-[var(--control-padding-x-md)] text-start text-sm text-text outline-none transition-colors data-[placeholder]:text-[var(--color-text-muted)] focus-visible:border-[var(--color-focus-ring)] focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50";

export const selectStyles = {
  trigger: ({ invalid }: { invalid: boolean }) =>
    mergeClasses(
      triggerBaseStyles,
      "h-[var(--control-height-md)]",
      invalid &&
        "border-danger focus-visible:border-danger focus-visible:ring-[var(--color-danger)]",
    ),
  value: "min-w-0 flex-1 truncate",
  icon: "shrink-0 text-[var(--color-text-muted)]",
  content:
    "z-50 max-h-[min(20rem,var(--radix-select-content-available-height))] min-w-[var(--radix-select-trigger-width)] overflow-hidden rounded-container border border-border bg-surface text-text shadow-overlay data-[state=closed]:animate-none data-[state=open]:animate-in data-[state=open]:fade-in-0 motion-reduce:animate-none motion-reduce:transition-none",
  viewport: "p-1",
  groupLabel:
    "px-[var(--control-padding-x-sm)] py-1 text-xs font-medium text-[var(--color-text-secondary)]",
  item:
    "relative flex min-h-[var(--control-height-sm)] cursor-default select-none items-center rounded-control py-1 pe-[calc(var(--control-padding-x-sm)*2+1rem)] ps-[calc(var(--control-padding-x-sm)*2+1rem)] text-sm outline-none data-[highlighted]:bg-surface data-[highlighted]:text-text data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
  indicator:
    "absolute start-[var(--control-padding-x-sm)] inline-flex size-4 items-center justify-center text-action-primary",
} as const;
