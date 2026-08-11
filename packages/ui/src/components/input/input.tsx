import { forwardRef, type InputHTMLAttributes, type ReactNode } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { inputDecorationStyles, inputStyles } from "./input.styles";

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
    const visuallyInvalid =
      invalid || ariaInvalid === true || ariaInvalid === "true";
    const input = (
      <input
        {...inputProps}
        aria-invalid={invalid ? true : ariaInvalid}
        className={mergeClasses(
          inputStyles({
            hasPrefix: prefix !== undefined,
            hasSuffix: suffix !== undefined,
            inputSize,
            invalid: visuallyInvalid,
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
            className={mergeClasses(
              inputDecorationStyles(inputSize),
              "start-0",
            )}
          >
            {prefix}
          </span>
        )}
        {input}
        {suffix === undefined ? null : (
          <span
            aria-hidden="true"
            className={mergeClasses(inputDecorationStyles(inputSize), "end-0")}
          >
            {suffix}
          </span>
        )}
      </span>
    );
  },
);
