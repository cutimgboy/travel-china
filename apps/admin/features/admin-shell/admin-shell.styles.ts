const navigationItem =
  "relative flex min-h-[var(--control-height-md)] items-center rounded-control px-3 text-sm text-[var(--color-text-secondary)] transition-colors";

export const adminShellStyles = {
  breadcrumb:
    "flex items-center gap-2 text-sm text-[var(--color-text-secondary)]",
  content:
    "min-w-0 flex-1 bg-[var(--color-surface-subtle)] px-[var(--admin-content-gutter)] py-6",
  header:
    "flex h-[var(--admin-header-height)] items-center border-b border-border bg-surface px-6 shadow-[var(--shadow-raised)]",
  navigation: "grid gap-5",
  navigationLabel:
    "px-3 text-xs font-semibold tracking-[0.08em] text-[var(--color-text-muted)]",
  root: "min-h-screen bg-[var(--color-surface-subtle)]",
  sidebar:
    "h-[calc(100vh-var(--admin-header-height))] w-[var(--admin-sidebar-width)] shrink-0 overflow-y-auto border-e border-border bg-surface px-3 py-5",
  wordmark: "text-lg font-semibold tracking-tight text-text",
  navigationItem(active: boolean): string {
    return active
      ? `${navigationItem} bg-action-primary/10 font-medium text-action-primary before:absolute before:inset-y-1 before:start-0 before:w-[3px] before:rounded-e-full before:bg-action-primary`
      : `${navigationItem} hover:bg-[var(--color-surface-subtle)] hover:text-text`;
  },
};
