import { forwardRef, type InputHTMLAttributes, type ReactNode } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { inputStyles } from "./input.styles";

export type InputSize = "sm" | "md" | "lg";

export interface InputProps extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  "prefix" | "size"
> {
  invalid?: boolean;
  inputSize?: InputSize;
  prefix?: ReactNode;
  suffix?: ReactNode;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(
  (
    {
      "aria-invalid": ariaInvalid,
      className,
      inputSize = "md",
      invalid = false,
      prefix,
      suffix,
      ...inputProps
    },
    ref,
  ) => {
    const hasDecoration = prefix !== undefined || suffix !== undefined;
    const input = (
      <input
        {...inputProps}
        aria-invalid={invalid ? true : ariaInvalid}
        className={mergeClasses(
          inputStyles({
            hasPrefix: prefix !== undefined,
            hasSuffix: suffix !== undefined,
            inputSize,
            invalid,
          }),
          className,
        )}
        ref={ref}
      />
    );

    if (!hasDecoration) return input;

    return (
      <span className="relative block w-full">
        {prefix === undefined ? null : (
          <span
            aria-hidden="true"
            className="pointer-events-none absolute inset-y-0 start-0 flex items-center px-[var(--control-padding-x-md)] text-[var(--color-text-muted)]"
          >
            {prefix}
          </span>
        )}
        {input}
        {suffix === undefined ? null : (
          <span
            aria-hidden="true"
            className="pointer-events-none absolute inset-y-0 end-0 flex items-center px-[var(--control-padding-x-md)] text-[var(--color-text-muted)]"
          >
            {suffix}
          </span>
        )}
      </span>
    );
  },
);
