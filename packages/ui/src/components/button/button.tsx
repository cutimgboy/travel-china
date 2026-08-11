import { Slot } from "@radix-ui/react-slot";
import {
  cloneElement,
  forwardRef,
  type ButtonHTMLAttributes,
  type HTMLAttributes,
  type MouseEvent,
  type ReactElement,
  type ReactNode,
} from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { buttonStyles } from "./button.styles";

export type ButtonVariant =
  "primary" | "secondary" | "outline" | "ghost" | "destructive";

export type ButtonSize = "sm" | "md" | "lg" | "icon";

interface ButtonVisualProps {
  disabled?: boolean;
  loading?: boolean;
  size?: ButtonSize;
  variant?: ButtonVariant;
}

type NativeButtonProps = ButtonVisualProps &
  ButtonHTMLAttributes<HTMLButtonElement> & {
    asChild?: false;
  };

type SlottedButtonProps = Omit<HTMLAttributes<HTMLElement>, "children"> &
  Omit<ButtonVisualProps, "disabled"> & {
    asChild: true;
    children: ReactElement;
    disabled?: never;
  };

export type ButtonProps = NativeButtonProps | SlottedButtonProps;

function LoadingSpinner() {
  return (
    <span
      aria-hidden="true"
      className="size-4 animate-spin rounded-full border-2 border-current border-r-transparent"
    />
  );
}

function withSpinner(children: ReactNode, loading: boolean) {
  return (
    <>
      {loading ? <LoadingSpinner /> : null}
      {children}
    </>
  );
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  (props, ref) => {
    if (props.asChild) {
      const {
        asChild: _asChild,
        children,
        className,
        loading = false,
        onClick,
        size = "md",
        variant = "primary",
        ...slotProps
      } = props;
      const clickProps = loading
        ? {
            onClick: (event: MouseEvent<HTMLElement>) => {
              event.preventDefault();
              event.stopPropagation();
            },
          }
        : onClick === undefined
          ? {}
          : { onClick };
      const child = children as ReactElement<{
        children?: ReactNode;
        "data-slot"?: string;
        onClick?: (event: MouseEvent<HTMLElement>) => void;
      }>;
      const preventSlottedActivation = (event: MouseEvent<HTMLElement>) => {
        event.preventDefault();
        event.stopPropagation();
      };

      return (
        <Slot
          {...slotProps}
          {...clickProps}
          aria-busy={loading || undefined}
          aria-disabled={loading || undefined}
          className={mergeClasses(buttonStyles({ size, variant }), className)}
          data-slot="button"
          ref={ref}
        >
          {cloneElement(
            child,
            {
              "data-slot": "button",
              ...(loading ? { onClick: preventSlottedActivation } : {}),
            },
            withSpinner(child.props.children, loading),
          )}
        </Slot>
      );
    }

    const {
      asChild: _asChild,
      children,
      className,
      disabled = false,
      loading = false,
      size = "md",
      variant = "primary",
      ...buttonProps
    } = props;

    return (
      <button
        {...buttonProps}
        aria-busy={loading || undefined}
        className={mergeClasses(buttonStyles({ size, variant }), className)}
        data-slot="button"
        disabled={disabled || loading}
        ref={ref}
      >
        {withSpinner(children, loading)}
      </button>
    );
  },
);
