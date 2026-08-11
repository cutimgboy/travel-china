import { forwardRef, type HTMLAttributes } from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { cardStyles } from "./card.styles";

export const Card = forwardRef<HTMLDivElement, HTMLAttributes<HTMLDivElement>>(
  ({ className, ...props }, ref) => (
    <div
      {...props}
      className={mergeClasses(cardStyles.card, className)}
      ref={ref}
    />
  ),
);

export const CardHeader = forwardRef<
  HTMLDivElement,
  HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    {...props}
    className={mergeClasses(cardStyles.header, className)}
    ref={ref}
  />
));

export const CardContent = forwardRef<
  HTMLDivElement,
  HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    {...props}
    className={mergeClasses(cardStyles.content, className)}
    ref={ref}
  />
));

export const CardFooter = forwardRef<
  HTMLDivElement,
  HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    {...props}
    className={mergeClasses(cardStyles.footer, className)}
    ref={ref}
  />
));
