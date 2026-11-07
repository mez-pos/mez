// The opening float, counted (D02, T03): a row for each note and coin, its
// face, a box for how many and what they come to, the way a drawer is counted;
// the counted total is FloatTotal, which the screen keeps in its foot. It
// shows what has been counted and nothing else: no expected figure reaches it,
// as at the close (ADR-094, ADR-150). T03's "Matches the float left in last
// night" is not taken for that reason.
//
// A currency with no table of notes is one box for the whole amount.

import { useState } from "react";
import { amountInputText } from "../../../shared/money";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { faceText, setFaceCount, typedFloat, type FloatCounted } from "./open-shift-logic";
import { facesFor } from "./shift-logic";
import { fieldClass } from "../../../shared/ui/field";

interface FloatCountProps {
  currency: string;
  value: FloatCounted;
  onChange: (next: FloatCounted) => void;
  disabled?: boolean;
}

// The kit's field (TECH-23, ADR-406), sized for a count. Every root sets
// tabular figures (tokens.md), so the counts align with no face of their own.
const boxClass = `${fieldClass} h-tap w-24 shrink-0 px-3 sm:w-28 text-right text-lg font-semibold`;

export function FloatCount({ currency, value, onChange, disabled = false }: FloatCountProps) {
  const faces = facesFor(currency);

  return (
    <section aria-label="Opening float">
      {faces.length > 0 ? (
        <>
          {/* The columns' words, for the eye: each box says its own to a screen reader. */}
          <p aria-hidden="true" className="flex items-center gap-3 border-b border-line pb-2 text-meta font-semibold text-fg-3 uppercase sm:gap-4">
            <span className="w-20 shrink-0 sm:w-28">Note or coin</span>
            <span className="w-24 shrink-0 text-right sm:w-28">How many</span>
            <span className="ml-auto">Amount</span>
          </p>
          <ul>
            {faces.map((face) => {
              const count = value.tally[face] ?? 0;
              const name = faceText(face, currency);
              return (
                <li key={face}>
                  <label className="flex min-h-tap items-center gap-3 border-b border-line-soft sm:gap-4">
                    {/* The note as staff say it; the figure is the row's amount. */}
                    <span className="w-20 shrink-0 text-base font-semibold whitespace-nowrap sm:w-28">{name}</span>
                    <input
                      inputMode="numeric"
                      autoComplete="off"
                      placeholder="0"
                      aria-label={`How many of ${name}`}
                      value={count === 0 ? "" : String(count)}
                      disabled={disabled}
                      onFocus={(e) => e.currentTarget.select()}
                      onChange={(e) => onChange({ ...value, tally: setFaceCount(value.tally, face, e.target.value) })}
                      className={boxClass}
                    />
                    <Money amount={{ minor: face * count, currency }} tone={count === 0 ? "muted" : "default"} className="ml-auto text-base" />
                  </label>
                </li>
              );
            })}
          </ul>
        </>
      ) : (
        <TotalBox currency={currency} typed={value.typed} disabled={disabled} onTyped={(typed) => onChange({ ...value, typed })} />
      )}
    </section>
  );
}

/** The counted opening float: the one total on the screen, at the total's size (T03). */
export function FloatTotal({ currency, total, className }: { currency: string; total: number; className?: string }) {
  return (
    <div className={cx("min-w-0", className)}>
      <p className="text-sm text-fg-2">Opening float</p>
      <Money amount={{ minor: total, currency }} variant="total" />
    </div>
  );
}

/** The whole amount, for a currency with no notes and coins to count. */
function TotalBox({
  currency,
  typed,
  disabled,
  onTyped,
}: {
  currency: string;
  typed: number | null;
  disabled: boolean;
  onTyped: (minor: number | null) => void;
}) {
  const [text, setText] = useState(typed === null || typed === 0 ? "" : amountInputText({ minor: typed, currency }));
  const bad = typedFloat(text, currency) === null;
  return (
    <label className="flex max-w-sm flex-col gap-2">
      <span className="text-base font-semibold">Total counted ({currency})</span>
      <input
        inputMode="decimal"
        autoComplete="off"
        placeholder="0"
        value={text}
        disabled={disabled}
        aria-invalid={bad}
        onFocus={(e) => e.currentTarget.select()}
        onChange={(e) => {
          setText(e.target.value);
          onTyped(typedFloat(e.target.value, currency));
        }}
        className={cx(fieldClass, "h-tap w-full px-3 text-right text-lg font-semibold")}
      />
      {bad && (
        <span role="alert" className="text-sm text-danger">
          Type the total as a plain amount, like 1500 or 1500.50.
        </span>
      )}
    </label>
  );
}
