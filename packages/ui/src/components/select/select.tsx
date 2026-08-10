"use client";

import * as RadixSelect from "@radix-ui/react-select";
import type { ReactNode } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { selectStyles } from "./select.styles";

export interface SelectOption {
  disabled?: boolean;
  label: ReactNode;
  value: string;
}

export interface SelectGroup {
  label?: ReactNode;
  options: readonly SelectOption[];
}

interface SelectSharedProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  "aria-label"?: string;
  className?: string;
  defaultValue?: string;
  disabled?: boolean;
  id?: string;
  name?: string;
  onOpenChange?: (open: boolean) => void;
  onValueChange?: (value: string) => void;
  open?: boolean;
  placeholder: ReactNode;
  required?: boolean;
  value?: string;
}

interface SelectOptionsProps extends SelectSharedProps {
  groups?: never;
  options: readonly SelectOption[];
}

interface SelectGroupsProps extends SelectSharedProps {
  groups: readonly SelectGroup[];
  options?: never;
}

export type SelectProps = SelectOptionsProps | SelectGroupsProps;

interface SelectItemsProps {
  groups?: readonly SelectGroup[] | undefined;
  options?: readonly SelectOption[] | undefined;
}

function SelectItems({ groups, options }: SelectItemsProps) {
  if (options !== undefined) {
    return options.map((option) => (
      <SelectItem key={option.value} option={option} />
    ));
  }

  return groups?.map((group, groupIndex) => (
    <RadixSelect.Group key={groupIndex}>
      {group.label === undefined ? null : (
        <RadixSelect.Label className={selectStyles.groupLabel}>
          {group.label}
        </RadixSelect.Label>
      )}
      {group.options.map((option) => (
        <SelectItem key={option.value} option={option} />
      ))}
    </RadixSelect.Group>
  ));
}

function SelectItem({ option }: { option: SelectOption }) {
  return (
    <RadixSelect.Item
      className={selectStyles.item}
      value={option.value}
      {...(option.disabled ? { disabled: true } : {})}
    >
      <RadixSelect.ItemIndicator
        aria-hidden="true"
        className={selectStyles.indicator}
      >
        ✓
      </RadixSelect.ItemIndicator>
      <RadixSelect.ItemText>{option.label}</RadixSelect.ItemText>
    </RadixSelect.Item>
  );
}

export function Select({
  "aria-describedby": ariaDescribedBy,
  "aria-invalid": ariaInvalid,
  "aria-label": ariaLabel,
  className,
  defaultValue,
  disabled,
  groups,
  id,
  name,
  onOpenChange,
  onValueChange,
  open,
  options,
  placeholder,
  required,
  value,
}: SelectProps) {
  const invalid = ariaInvalid === true || ariaInvalid === "true";

  return (
    <RadixSelect.Root
      {...(defaultValue === undefined ? {} : { defaultValue })}
      {...(disabled === undefined ? {} : { disabled })}
      {...(name === undefined ? {} : { name })}
      {...(onOpenChange === undefined ? {} : { onOpenChange })}
      {...(onValueChange === undefined ? {} : { onValueChange })}
      {...(open === undefined ? {} : { open })}
      {...(required === undefined ? {} : { required })}
      {...(value === undefined ? {} : { value })}
    >
      <RadixSelect.Trigger
        aria-describedby={ariaDescribedBy}
        aria-invalid={ariaInvalid}
        aria-label={ariaLabel}
        aria-required={required || undefined}
        className={mergeClasses(selectStyles.trigger({ invalid }), className)}
        id={id}
      >
        <RadixSelect.Value
          className={selectStyles.value}
          placeholder={placeholder}
        />
        <RadixSelect.Icon aria-hidden="true" className={selectStyles.icon}>
          ▾
        </RadixSelect.Icon>
      </RadixSelect.Trigger>
      <RadixSelect.Portal>
        <RadixSelect.Content
          className={selectStyles.content}
          position="popper"
          sideOffset={4}
        >
          <RadixSelect.Viewport className={selectStyles.viewport}>
            <SelectItems groups={groups} options={options} />
          </RadixSelect.Viewport>
        </RadixSelect.Content>
      </RadixSelect.Portal>
    </RadixSelect.Root>
  );
}
