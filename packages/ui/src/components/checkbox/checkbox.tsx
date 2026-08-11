"use client";

import {
  forwardRef,
  useEffect,
  useRef,
  type ChangeEvent,
  type ComponentPropsWithoutRef,
} from "react";

import { composeRefs } from "../../internal/compose-refs";
import { mergeClasses } from "../../internal/merge-classes";
import { checkboxStyles } from "./checkbox.styles";

export interface CheckboxProps extends Omit<
  ComponentPropsWithoutRef<"input">,
  "checked" | "indeterminate" | "onChange" | "type"
> {
  checked: boolean;
  indeterminate?: boolean;
  onCheckedChange?: (checked: boolean) => void;
}

export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(
  (
    {
      checked,
      className,
      indeterminate = false,
      onCheckedChange,
      ...inputProps
    },
    ref,
  ) => {
    const inputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
      if (inputRef.current !== null) {
        inputRef.current.indeterminate = indeterminate;
      }
    }, [checked, indeterminate]);

    const handleChange = (event: ChangeEvent<HTMLInputElement>) => {
      event.currentTarget.indeterminate = indeterminate;
      onCheckedChange?.(event.currentTarget.checked);
    };

    return (
      <input
        {...inputProps}
        checked={checked}
        className={mergeClasses(checkboxStyles, className)}
        onChange={handleChange}
        ref={composeRefs(inputRef, ref)}
        type="checkbox"
      />
    );
  },
);
