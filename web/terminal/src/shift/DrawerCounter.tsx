// The counter (terminal-close.md): a row per note and coin, largest first.
// Tap a row, type its count on the pad, Next for the row below. It shows
// what has been counted and nothing else: no expected figure reaches it.
// A count is keyed digit by digit; a currency with no table is counted as
// one total on the pad, keyed as the pay screen keys money (ADR-568,
// ADR-569): 1, 5, 0 is 150, the point starts what comes after it.
//
// On a 768 screen the coins sit under the screen's sticky foot, so a row
// picked by a tap or by Next is scrolled into sight (TBS-15); the screen
// keeps room for its foot when it scrolls (CloseDayScreen).

import { useEffect, useRef, useState } from "react";
import { exponentOf } from "../../../shared/money";
import { Button, Money, NumPad, moneyPad } from "../../../shared/ui";
import { keyAmount, unkeyed, type Keyed, type NumKey } from "../../../shared/ui/numpad-keys";
import { cx } from "../../../shared/ui/cx";
import { focusButton, selectedRing } from "../../../shared/ui/focus";
import { faceText } from "./open-shift-logic";
import { facesFor, keyCount, nextFace, tallyTotal, type Tally } from "./shift-logic";

/** The most a typed total can be: far past any drawer. */
const maxTyped = 99_999_999_99;

/** The face, the count, the row's value: the rows and the labels over them line up. */
const columns = "grid grid-cols-[1fr_5rem_8rem] items-center gap-3 px-4";

export interface Counted {
  tally: Tally;
  /** The total typed on the pad, as it is keyed, for a currency with no table. */
  typed: Keyed;
}

interface DrawerCounterProps {
  /** The section's name for a screen reader: the page's title says it to the eye (T16). */
  label: string;
  currency: string;
  value: Counted;
  onChange: (next: Counted) => void;
  disabled?: boolean;
  /**
   * The screen shows the total beside the counter from 1024px wide (its rail):
   * the counter's own line is then left out there, so the screen has one total.
   */
  totalBeside?: boolean;
}

export function DrawerCounter({ label, currency, value, onChange, disabled = false, totalBeside = false }: DrawerCounterProps) {
  const rows = facesFor(currency);
  const [picked, setPicked] = useState<number | null>(rows[0] ?? null);
  const list = useRef<HTMLOListElement>(null);

  // A row picked under the foot, or off the top, comes into sight; one in sight stays put.
  useEffect(() => {
    if (picked === null) return;
    list.current?.querySelector(`[data-face="${picked}"]`)?.scrollIntoView({ block: "nearest" });
  }, [picked]);

  const key = (k: NumKey) => {
    if (rows.length === 0) onChange({ ...value, typed: keyAmount(value.typed, k, maxTyped, exponentOf(currency)) });
    else if (picked !== null) onChange({ ...value, tally: keyCount(value.tally, picked, k) });
  };
  const total = rows.length > 0 ? tallyTotal(value.tally) : value.typed.minor;
  // Only a typed total shows a point keyed; the rows' sum is whole.
  const typed = rows.length > 0 ? null : value.typed.decimals;

  return (
    <section aria-label={label} className="flex w-full max-w-3xl flex-col gap-4 short:gap-3">
      <div className="flex flex-wrap items-start gap-6">
        {rows.length > 0 ? (
          <div className="flex min-w-72 flex-1 flex-col gap-1">
            {/* The columns in the open's words (T16): Note or coin, How many, Amount. */}
            <p className={cx(columns, "text-meta font-semibold text-fg-3 uppercase")}>
              <span>Note or coin</span>
              <span className="text-right">How many</span>
              <span className="text-right">Amount</span>
            </p>
            <ol ref={list} aria-label="Notes and coins" className="flex flex-col gap-1">
              {rows.map((face) => {
                const count = value.tally[face] ?? 0;
                const here = face === picked;
                return (
                  <li key={face}>
                    <button
                      type="button"
                      data-face={face}
                      disabled={disabled}
                      aria-pressed={here}
                      onClick={() => setPicked(face)}
                      // The row the pad types into: the ink ring inside its edge, as a chosen option's (tokens.md).
                      className={cx(
                        columns,
                        "min-h-tap w-full rounded border border-line bg-raised text-left disabled:opacity-40",
                        focusButton,
                        here ? cx(selectedRing, "font-semibold") : "hover:bg-raised-high",
                      )}
                    >
                      <span className="text-base">{faceText(face, currency)}</span>
                      <span className="text-right text-base">
                        <span className="sr-only">How many </span>
                        {count}
                      </span>
                      <span className="text-right">
                        <span className="sr-only">Amount </span>
                        <Money amount={{ minor: face * count, currency }} tone={count === 0 ? "muted" : "default"} />
                      </span>
                    </button>
                  </li>
                );
              })}
            </ol>
          </div>
        ) : (
          <p className="min-w-72 flex-1 text-base text-fg-2">Type the total counted on the pad.</p>
        )}
        <div className="flex flex-col gap-tap-gap">
          <NumPad
            // A count has 00 where money has the point (ADR-568).
            layout={rows.length > 0 ? "amount" : moneyPad(exponentOf(currency))}
            size="lg"
            label={picked !== null && rows.length > 0 ? "Count of this note" : "Total counted"}
            onKey={key}
            disabled={disabled}
          />
          {rows.length > 0 && (
            <Button disabled={disabled || picked === null} onClick={() => picked !== null && setPicked(nextFace(rows, picked))}>
              Next
            </Button>
          )}
        </div>
      </div>
      <p className={cx("flex items-baseline justify-between border-t border-line pt-3", totalBeside && "lg:hidden")}>
        <span className="text-lg font-semibold">Counted so far</span>
        <Money amount={{ minor: total, currency }} typed={typed} variant="total" />
      </p>
    </section>
  );
}

/** A counter with nothing counted yet. */
export const emptyCount: Counted = { tally: {}, typed: unkeyed };
