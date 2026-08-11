import { mergeClasses } from "../../internal/merge-classes";

const list =
  "inline-flex items-center gap-1 rounded-control border border-border bg-[var(--color-surface-subtle)] p-1";

const triggerBase =
  "inline-flex min-h-[var(--control-height-sm)] items-center justify-center rounded-control px-[var(--control-padding-x-sm)] text-sm font-medium text-[var(--color-text-secondary)] outline-none transition-colors hover:text-text focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50";

export const tabsStyles = {
  list,
  panel:
    "mt-[var(--density-gap)] outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2",
  trigger(active: boolean): string {
    return mergeClasses(
      triggerBase,
      active && "bg-surface text-text shadow-raised",
    );
  },
};
