"use client";

import * as RadixDialog from "@radix-ui/react-dialog";
import type { ReactElement, ReactNode } from "react";

import { dialogStyles } from "./dialog.styles";

export interface DialogProps {
  children: ReactNode;
  className?: string;
  closeLabel: string;
  defaultOpen?: boolean;
  description?: ReactNode;
  footer?: ReactNode;
  onOpenChange?: (open: boolean) => void;
  open?: boolean;
  title: ReactNode;
  trigger?: ReactElement;
}

export function Dialog({
  children,
  className,
  closeLabel,
  defaultOpen,
  description,
  footer,
  onOpenChange,
  open,
  title,
  trigger,
}: DialogProps) {
  return (
    <RadixDialog.Root
      {...(defaultOpen === undefined ? {} : { defaultOpen })}
      {...(onOpenChange === undefined ? {} : { onOpenChange })}
      {...(open === undefined ? {} : { open })}
    >
      {trigger === undefined ? null : (
        <RadixDialog.Trigger asChild>{trigger}</RadixDialog.Trigger>
      )}
      <RadixDialog.Portal>
        <RadixDialog.Overlay
          className={dialogStyles.overlay}
          data-dialog-overlay=""
        />
        <RadixDialog.Content className={dialogStyles.content(className)}>
          <div className={dialogStyles.header}>
            <RadixDialog.Title className={dialogStyles.title}>
              {title}
            </RadixDialog.Title>
            {description === undefined ? null : (
              <RadixDialog.Description className={dialogStyles.description}>
                {description}
              </RadixDialog.Description>
            )}
          </div>
          <RadixDialog.Close
            aria-label={closeLabel}
            className={dialogStyles.close}
            type="button"
          >
            <span aria-hidden="true">×</span>
          </RadixDialog.Close>
          {children}
          {footer === undefined ? null : (
            <footer className={dialogStyles.footer}>{footer}</footer>
          )}
        </RadixDialog.Content>
      </RadixDialog.Portal>
    </RadixDialog.Root>
  );
}
