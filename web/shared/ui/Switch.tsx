// A switch (TECH-23, ADR-406): the word, a pill whose knob slides, and On or
// Off said as well as shown. The whole thing is the target, 48px tall. One
// for every app: the kitchen's board settings and a role's permissions were
// two copies.

import type { ReactNode } from "react";
import { cx } from "./cx";
import { focusButton } from "./focus";

export interface SwitchProps {
  label: ReactNode;
  on: boolean;
  onChange: (on: boolean) => void;
  disabled?: boolean;
  /**
   * `row` fills its line, the word at the left and the switch at the right: a
   * list of settings. `inline` sits among other controls.
   */
  layout?: "row" | "inline";
  /** Its words' size: `lg` (17px) where it is read from a distance, as on the kitchen's Display sheet (EK-9). */
  size?: "base" | "lg";
  className?: string;
}

export function Switch({ label, on, onChange, disabled = false, layout = "inline", size = "base", className }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      disabled={disabled}
      onClick={() => onChange(!on)}
      className={cx(
        "min-h-tap items-center gap-3 rounded text-left",
        size === "lg" ? "text-lg" : "text-base",
        focusButton,
        layout === "row" ? "flex w-full" : "inline-flex",
        disabled && "text-fg-muted",
        className,
      )}
    >
      <span className={cx("min-w-0", layout === "row" && "flex-1")}>{label}</span>
      <span
        aria-hidden="true"
        className={cx(
          "flex h-7.5 w-13 shrink-0 items-center rounded-pill p-0.75",
          on ? "justify-end bg-accent" : "justify-start bg-line-strong",
          disabled && "opacity-50",
        )}
      >
        {/* On, the knob is the primary's own text colour; off, a light knob on the grey track (fg-2 at night). */}
        <span className={cx("size-6 rounded-round", on ? "bg-accent-fg" : "bg-raised ink:bg-fg-2")} />
      </span>
      {/* The word is for the eye; aria-checked says it to a screen reader. */}
      <span aria-hidden="true" className={cx("w-8 text-left font-semibold text-fg-muted", size === "lg" ? "text-lg" : "text-base")}>
        {on ? "On" : "Off"}
      </span>
    </button>
  );
}
