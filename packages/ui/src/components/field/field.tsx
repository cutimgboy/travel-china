"use client";

import {
  cloneElement,
  useId,
  type HTMLAttributes,
  type ReactElement,
  type ReactNode,
} from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { fieldStyles } from "./field.styles";

export interface FieldControlProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  id?: string;
  required?: boolean;
}

export interface FieldProps extends HTMLAttributes<HTMLDivElement> {
  children: ReactElement<FieldControlProps>;
  description?: ReactNode;
  error?: ReactNode;
  invalid?: boolean;
  label: ReactNode;
  required?: boolean;
}

function joinDescriptionIds(
  ...ids: Array<string | undefined>
): string | undefined {
  const joined = ids.filter(Boolean).join(" ");
  return joined || undefined;
}

export function Field({
  children,
  className,
  description,
  error,
  invalid = false,
  label,
  required = false,
  ...fieldProps
}: FieldProps) {
  const generatedId = useId();
  const controlId = children.props.id ?? `${generatedId}-control`;
  const descriptionId =
    description === undefined ? undefined : `${generatedId}-description`;
  const errorId = error === undefined ? undefined : `${generatedId}-error`;
  const describedBy = joinDescriptionIds(
    children.props["aria-describedby"],
    descriptionId,
    errorId,
  );
  const controlProps: FieldControlProps = { id: controlId };
  const ariaInvalid = invalid ? true : children.props["aria-invalid"];
  const controlRequired = required || children.props.required;

  if (describedBy !== undefined) controlProps["aria-describedby"] = describedBy;
  if (ariaInvalid !== undefined) controlProps["aria-invalid"] = ariaInvalid;
  if (controlRequired !== undefined) controlProps.required = controlRequired;

  const control = cloneElement(children, controlProps);

  return (
    <div {...fieldProps} className={mergeClasses(fieldStyles.root, className)}>
      <label className={fieldStyles.label} htmlFor={controlId}>
        {label}
        {required ? (
          <span aria-hidden="true" className={fieldStyles.requiredMarker}>
            *
          </span>
        ) : null}
      </label>
      {control}
      {description === undefined ? null : (
        <p className={fieldStyles.description} id={descriptionId}>
          {description}
        </p>
      )}
      {error === undefined ? null : (
        <p className={fieldStyles.error} id={errorId} role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
