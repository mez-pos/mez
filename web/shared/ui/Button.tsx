// The button. Five variants, four sizes (docs/design/components.md).
//
// Every label is --text-base, even on `sm`: the 15px floor for anything
// interactive is not relaxed for density (tokens.md, ADR-014). `sm` and `md`
// are for keyboard-and-mouse screens in the back office; anything touched
// during service is `tap` or larger, which is why `tap` is the default.

import type { ButtonHTMLAttributes } from "react";
import { cx } from "./cx";
import { focusButton } from "./focus";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "tint";
export type ButtonSize = "sm" | "md" | "tap" | "charge";

const variants: Record<ButtonVariant, string> = {
  // Ink commits: pay, save, confirm. One per screen. Light on dark at night.
  primary: "bg-accent text-accent-fg hover:bg-accent-hover",
  // Everything reversible beside it: print, send beside pay, cancel.
  secondary: "border border-line-strong bg-raised text-fg hover:bg-raised-high",
  ghost: "text-fg hover:bg-sunken",
  // Tinted, not filled: a void is serious, and a filled red button next to
  // the ink one reads as two calls to action.
  danger: "border border-danger-line bg-danger-tint text-danger hover:bg-danger-tint-hover",
  // Ink on the well: an add repeated down a list (the guest's Add on every
  // dish), where a fill on each would outweigh the screen's one primary.
  tint: "bg-sunken text-fg hover:bg-selected",
};

const sizes: Record<ButtonSize, string> = {
  // 32px in a 44px row for a mouse; 44px where a finger taps it (BO-36).
  sm: "h-8 px-4 text-base pointer-coarse:h-11",
  md: "h-10 px-5 text-base",
  tap: "min-h-tap min-w-tap px-5 text-base",
  charge: "min-h-charge px-7 text-lg",
};

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
}

/**
 * The classes a Button wears, for what must look like one and cannot be one:
 * a link, or a button that holds a ref (TECH-23, ADR-406: one button).
 * With no size, the caller gives the height and padding.
 */
export function buttonClass(variant: ButtonVariant = "secondary", size: ButtonSize | null = "tap"): string {
  return cx(
    "inline-flex select-none items-center justify-center gap-2 whitespace-nowrap rounded-button font-semibold",
    focusButton,
    "disabled:pointer-events-none disabled:opacity-40",
    variants[variant],
    size && sizes[size],
  );
}

export function Button({ variant = "secondary", size = "tap", type = "button", className, ...rest }: ButtonProps) {
  return (
    <button
      // "button", not the HTML default "submit": a stray Enter in a form must
      // never charge a card.
      type={type}
      className={cx(buttonClass(variant, size), className)}
      {...rest}
    />
  );
}
