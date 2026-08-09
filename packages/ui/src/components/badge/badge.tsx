import { forwardRef, type HTMLAttributes } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { badgeStyles } from "./badge.styles";

export type BadgeVariant =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger"
  | "brand";

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant;
}

export const Badge = forwardRef<HTMLSpanElement, BadgeProps>(
  ({ children, className, variant = "neutral", ...props }, ref) => (
    <span
      {...props}
      className={mergeClasses(badgeStyles[variant], className)}
      data-variant={variant}
      ref={ref}
    >
      {children}
    </span>
  ),
);
