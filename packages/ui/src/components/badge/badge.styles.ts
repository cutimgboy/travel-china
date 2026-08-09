import type { BadgeVariant } from "./badge";

export const badgeStyles: Record<BadgeVariant, string> = {
  neutral:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control border border-border bg-[var(--color-surface-subtle)] px-[var(--control-padding-x-sm)] text-xs font-medium text-[var(--color-text-secondary)]",
  info:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control bg-[var(--color-status-info)] px-[var(--control-padding-x-sm)] text-xs font-medium text-surface",
  success:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control bg-[var(--color-status-success)] px-[var(--control-padding-x-sm)] text-xs font-medium text-surface",
  warning:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control bg-[var(--color-status-warning)] px-[var(--control-padding-x-sm)] text-xs font-medium text-surface",
  danger:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control bg-danger px-[var(--control-padding-x-sm)] text-xs font-medium text-surface",
  brand:
    "inline-flex h-[var(--control-height-sm)] items-center rounded-control bg-action-primary px-[var(--control-padding-x-sm)] text-xs font-medium text-surface",
};
