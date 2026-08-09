import { mergeClasses } from "../../internal/merge-classes";

export const dialogStyles = {
  overlay:
    "fixed inset-0 z-40 bg-text/30 data-[state=closed]:animate-none data-[state=open]:animate-in data-[state=open]:fade-in-0 motion-reduce:animate-none motion-reduce:transition-none",
  content: (className?: string) =>
    mergeClasses(
      "fixed start-1/2 top-1/2 z-50 grid max-h-[calc(100dvh-var(--space-8))] w-[min(calc(100vw-var(--space-8)),36rem)] -translate-x-1/2 -translate-y-1/2 gap-4 overflow-y-auto rounded-container border border-border bg-surface p-[var(--space-6)] text-text shadow-overlay outline-none data-[state=closed]:animate-none data-[state=open]:animate-in data-[state=open]:fade-in-0 motion-reduce:animate-none motion-reduce:transition-none",
      className,
    ),
  header: "grid gap-1 pe-[calc(var(--control-height-sm)+var(--space-2))]",
  title: "text-lg font-semibold text-text",
  description: "text-sm text-[var(--color-text-secondary)]",
  close:
    "absolute end-[var(--space-4)] top-[var(--space-4)] inline-flex size-[var(--control-height-sm)] items-center justify-center rounded-control text-[var(--color-text-secondary)] outline-none transition-colors hover:bg-surface focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2",
  footer: "flex flex-wrap items-center justify-end gap-2",
} as const;
