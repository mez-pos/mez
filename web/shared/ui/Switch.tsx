// A switch (TECH-23, ADR-406): the word, a pill whose knob slides, and On or
// Off said as well as shown. The whole thing is the target, 48px tall. One
// for every app: the kitchen's board settings and a role's permissions were
// two copies. `word` leaves the pill out and says On in green or Off in the
// quiet ink beside the word, "Sound On" (K2): a row of six fits a 1024
// kitchen's foot (ADR-443).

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
   * list of settings. `inline` sits among other controls. `word` is the
   * state as a word in its colour, no pill: where a row of them must fit.
   */
  layout?: "row" | "inline" | "word";
  className?: string;
}

export function Switch({ label, on, onChange, disabled = false, layout = "inline", className }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      disabled={disabled}
      onClick={() => onChange(!on)}
      className={cx(
        "min-h-tap items-center rounded text-left text-base",
        layout === "word" ? "gap-1.5 whitespace-nowrap font-semibold" : "gap-3",
        focusButton,
        layout === "row" ? "flex w-full" : "inline-flex",
        disabled && "text-fg-muted",
        className,
      )}
    >
      <span className={cx("min-w-0", layout === "row" && "flex-1")}>{label}</span>
      {layout === "word" ? (
        // The state is the word, in its colour; aria-checked says it to a screen reader.
        // As wide for On as for Off, so the switches beside it do not move when it is tapped.
        <span aria-hidden="true" className={cx("inline-block w-7 font-semibold", on ? "text-success" : "text-fg-3", disabled && "opacity-50")}>
          {on ? "On" : "Off"}
        </span>
      ) : (
        <>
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
          <span aria-hidden="true" className="w-8 text-left text-base font-semibold text-fg-muted">
            {on ? "On" : "Off"}
          </span>
        </>
      )}
    </button>
  );
}
