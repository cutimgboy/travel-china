import { mergeClasses } from "../../internal/merge-classes";

const baseStyles =
  "block min-h-24 w-full resize-y rounded-control border border-border bg-surface px-[var(--control-padding-x-md)] py-2 text-sm text-text outline-none transition-colors placeholder:text-[var(--color-text-muted)] focus-visible:border-[var(--color-focus-ring)] focus-visible:ring-1 focus-visible:ring-[var(--color-focus-ring)] disabled:cursor-not-allowed disabled:opacity-50";

export function textareaStyles(invalid: boolean): string {
  return mergeClasses(
    baseStyles,
    invalid &&
      "border-danger focus-visible:border-danger focus-visible:ring-[var(--color-danger)]",
  );
}
