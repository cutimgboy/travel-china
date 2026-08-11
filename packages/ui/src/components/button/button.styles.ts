import { mergeClasses } from "../../internal/merge-classes";

import type { ButtonSize, ButtonVariant } from "./button";

const baseStyles =
  "inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-control border border-transparent text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50";

const variantStyles: Record<ButtonVariant, string> = {
  primary: "bg-action-primary text-surface hover:bg-action-primary/90",
  secondary: "bg-text text-surface hover:bg-text/90",
  outline: "border-border bg-surface text-text hover:bg-surface/80",
  ghost: "bg-transparent text-text hover:bg-surface",
  destructive: "bg-danger text-surface hover:bg-danger/90",
};

const sizeStyles: Record<ButtonSize, string> = {
  sm: "h-[var(--control-height-sm)] px-[var(--control-padding-x-sm)] text-xs",
  md: "h-[var(--control-height-md)] px-[var(--control-padding-x-md)] text-sm",
  lg: "h-[var(--control-height-lg)] px-[var(--control-padding-x-lg)] text-base",
  icon: "h-[var(--control-height-md)] w-[var(--control-height-md)] p-0",
};

export function buttonStyles({
  size,
  variant,
}: {
  size: ButtonSize;
  variant: ButtonVariant;
}): string {
  return mergeClasses(baseStyles, variantStyles[variant], sizeStyles[size]);
}
