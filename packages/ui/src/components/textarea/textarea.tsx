import { forwardRef, type ComponentPropsWithoutRef } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { textareaStyles } from "./textarea.styles";

export interface TextareaProps extends ComponentPropsWithoutRef<"textarea"> {
  invalid?: boolean;
}

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(
  (
    { "aria-invalid": ariaInvalid, className, invalid = false, ...props },
    ref,
  ) => {
    const visuallyInvalid =
      invalid || ariaInvalid === true || ariaInvalid === "true";

    return (
      <textarea
        {...props}
        aria-invalid={invalid ? true : ariaInvalid}
        className={mergeClasses(textareaStyles(visuallyInvalid), className)}
        ref={ref}
      />
    );
  },
);
