import { mergeClasses } from "../../internal/merge-classes";

import type { InputSize } from "./input";

const baseStyles =
  "block w-full rounded-control border border-border bg-surface text-text outline-none transition-colors placeholder:text-[var(--color-text-muted)] focus-visible:border-[var(--color-focus-ring)] focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50";

const sizeStyles: Record<InputSize, string> = {
  sm: "h-[var(--control-height-sm)] px-[var(--control-padding-x-sm)] text-sm",
  md: "h-[var(--control-height-md)] px-[var(--control-padding-x-md)] text-sm",
  lg: "h-[var(--control-height-lg)] px-[var(--control-padding-x-lg)] text-base",
};

const prefixPaddingStyles: Record<InputSize, string> = {
  sm: "pl-[calc(var(--control-padding-x-sm)*2+1em)]",
  md: "pl-[calc(var(--control-padding-x-md)*2+1em)]",
  lg: "pl-[calc(var(--control-padding-x-lg)*2+1em)]",
};

const suffixPaddingStyles: Record<InputSize, string> = {
  sm: "pr-[calc(var(--control-padding-x-sm)*2+1em)]",
  md: "pr-[calc(var(--control-padding-x-md)*2+1em)]",
  lg: "pr-[calc(var(--control-padding-x-lg)*2+1em)]",
};

const decorationGutterStyles: Record<InputSize, string> = {
  sm: "px-[var(--control-padding-x-sm)]",
  md: "px-[var(--control-padding-x-md)]",
  lg: "px-[var(--control-padding-x-lg)]",
};

export function inputDecorationStyles(inputSize: InputSize): string {
  return mergeClasses(
    "pointer-events-none absolute inset-y-0 flex items-center text-[var(--color-text-muted)]",
    decorationGutterStyles[inputSize],
  );
}

export function inputStyles({
  hasPrefix,
  hasSuffix,
  inputSize,
  invalid,
}: {
  hasPrefix: boolean;
  hasSuffix: boolean;
  inputSize: InputSize;
  invalid: boolean;
}): string {
  return mergeClasses(
    baseStyles,
    sizeStyles[inputSize],
    hasPrefix && prefixPaddingStyles[inputSize],
    hasSuffix && suffixPaddingStyles[inputSize],
    invalid &&
      "border-danger focus-visible:border-danger focus-visible:ring-[var(--color-danger)]",
  );
}
