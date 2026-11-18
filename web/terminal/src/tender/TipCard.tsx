// The tip row (T08, Phase 19 Task 9a, ADR-437): three tips in one tap and a
// custom amount the keypad types into, on one row so the whole payment is in
// view at 768. What the payment comes to with the tip is on the pay button.
// A tip is kept apart from the bill, always: it is never part of what the
// invoice says was sold. Who shares a tip is the venue's rule, not this
// screen's to promise. A tip over the venue's ceiling says it needs a
// manager, who approves it when the payment is taken (ADR-261).

import type { Money as Amount } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { selectedRing } from "../../../shared/ui/focus";
import { keyFromKeyboard, type NumKey } from "../../../shared/ui/numpad-keys";
import { tipFor, tipPercents } from "./tender-logic";
import { focusButton } from "../../../shared/ui/focus";

interface TipCardProps {
  /**
   * What the percentages are of, in minor units: the balance or the share
   * being paid, which does not move as the cash and the tip are keyed.
   */
  base: number;
  tip: Amount;
  /** How many minor digits of a custom tip were keyed after the point (ADR-568). */
  typed?: number | null;
  /** Tips come out of the cash handed over. */
  cash: boolean;
  /** "Over 50%: needs a manager" for a tip over the venue's ceiling, or null (tipNote). */
  note: string | null;
  /** The keypad types into the custom tip. */
  active: boolean;
  busy: boolean;
  onActivate: () => void;
  onKey: (key: NumKey) => void;
  /** Enter from the keyboard: the pay button's action (ET-9). */
  onEnter?: (() => void) | undefined;
  onTip: (minor: number) => void;
}

const chip = cx("flex min-h-tap flex-col items-center justify-center rounded-button border px-2 leading-tight disabled:opacity-40", focusButton);

export function TipCard({ base, tip, typed = null, cash, note, active, busy, onActivate, onKey, onEnter, onTip }: TipCardProps) {
  const money = (minor: number): Amount => ({ minor, currency: tip.currency });
  const offers = tipPercents.map((percent) => ({ percent, minor: tipFor(base, percent, tip.currency) })).filter((o) => o.minor > 0);
  const chosen = offers.find((o) => o.minor === tip.minor);
  // A tip keyed on the pad that is none of the three.
  const custom = tip.minor > 0 && !chosen;

  return (
    <section aria-label="Tip" className="flex flex-col gap-2">
      <p className="flex items-baseline gap-2">
        <span className="text-base font-semibold">Tip</span>
        <span className="text-sm text-fg-muted">{cash ? "Out of the change, never part of the bill." : "Charged with the bill, kept apart from it."}</span>
      </p>
      <div role="group" aria-label="Tip" className="grid grid-cols-4 gap-2">
        {offers.map((o) => {
          const on = chosen?.percent === o.percent;
          return (
            <button
              key={o.percent}
              type="button"
              aria-pressed={on}
              disabled={busy}
              // A second tap takes the tip off again.
              onClick={() => onTip(on ? 0 : o.minor)}
              className={cx(chip, on ? "border-highlight bg-chip-warning-bg text-chip-warning-fg" : "border-line-strong bg-raised hover:bg-raised-high")}
            >
              <span className="text-base font-semibold">{o.percent}%</span>
              <Money amount={money(o.minor)} className={cx("text-sm", !on && "text-fg-muted")} />
            </button>
          );
        })}
        <button
          type="button"
          aria-pressed={active || custom}
          aria-label={custom ? undefined : "Custom tip"}
          disabled={busy}
          onClick={() => {
            // Tapped, it is plainly a custom tip: the preset goes at once. (A key typed onto one starts afresh too, tender-logic's isOfferedTip.)
            if (chosen) onTip(0);
            onActivate();
          }}
          onFocus={onActivate}
          onKeyDown={(e) => {
            // Ctrl+0 and the like are the browser's, not digits for the till.
            if (e.ctrlKey || e.metaKey || e.altKey) return;
            if (e.key === "Enter" && onEnter) {
              e.preventDefault();
              onEnter();
              return;
            }
            const key = keyFromKeyboard(e.key);
            if (!key) return;
            e.preventDefault();
            onKey(key);
          }}
          className={cx(
            chip,
            custom ? "border-highlight bg-chip-warning-bg text-chip-warning-fg" : "border-line-strong bg-raised hover:bg-raised-high",
            // The keypad types here: chosen, so a ring, never the focus outline (ADR-403).
            active && selectedRing,
          )}
        >
          <span className="text-base font-semibold">Custom</span>
          {custom && <Money amount={tip} typed={typed} className="text-sm" />}
        </button>
      </div>
      {note && <TipNote note={note} />}
    </section>
  );
}

/** A tip over the ceiling, as a status: the colour and the words. */
export function TipNote({ note }: { note: string }) {
  return (
    <p role="status" className="flex items-center gap-2 rounded bg-chip-warning-bg px-3 py-1.5 text-sm font-semibold text-chip-warning-fg">
      <span aria-hidden="true" className="size-2 shrink-0 rounded-round bg-highlight" />
      {note}
    </p>
  );
}
