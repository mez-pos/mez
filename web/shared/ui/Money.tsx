// The only way money is ever rendered (docs/design/components.md).
//
// Tabular figures (every root sets them), so a column of amounts aligns on
// the decimal point; right-aligned inside whatever width it is given. The one
// total on a screen is `total`, Geist at 700 (tokens.md).

import type { Money as Amount } from "../api-types";
import { formatKeyed } from "../money";
import { cx } from "./cx";

export interface MoneyProps {
  amount: Amount;
  /**
   * `figure` for rows and columns; `total` for the one total on a screen. The
   * payment screen's sum to collect is `display`, and a figure at a section
   * title's size is `heading` (D07).
   */
  variant?: "figure" | "total" | "heading" | "display";
  /** Tone for a figure that means something: a refund, an amount due, change to hand back. */
  tone?: "default" | "muted" | "accent" | "danger" | "success";
  locale?: string;
  /**
   * For an amount being keyed (ADR-568): how many minor digits were keyed
   * after the point, so "₹12." shows before its paise; null or left out,
   * the amount as any other.
   */
  typed?: number | null;
  className?: string;
}

const variants = {
  figure: "",
  total: "text-total font-bold",
  heading: "text-xl font-title",
  display: "text-display font-bold",
} as const;

const tones = {
  default: "",
  muted: "text-fg-muted",
  accent: "text-accent-text",
  danger: "text-danger",
  success: "text-success",
} as const;

export function Money({ amount, variant = "figure", tone = "default", locale, typed = null, className }: MoneyProps) {
  let text: string;
  try {
    text = formatKeyed(amount, typed, locale);
  } catch {
    // A bad amount is a bug upstream. Say so where staff can see it, instead
    // of a blank or a rounded guess, and keep the rest of the screen working.
    return (
      <span role="alert" className={cx("text-danger", className)}>
        Invalid amount
      </span>
    );
  }

  return (
    <data value={String(amount.minor)} className={cx("inline-block whitespace-nowrap text-right tabular-nums", variants[variant], tones[tone], className)}>
      {text}
    </data>
  );
}
