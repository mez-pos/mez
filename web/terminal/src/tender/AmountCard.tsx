// The amount (T08, Phase 19 Task 9a, ADR-437): what is to be collected, what
// was handed over, and for cash the sums a guest is likely to hand over, the
// exact sum first. Card and UPI have no change: there the amount follows the
// balance, and the payment is taken on the venue's own machine or code after
// Collect (PayStates.tsx). The change is said in the foot, in green, the
// moment the cash covers the bill (TILL-4), so it is not repeated here.

import type { Money as Amount, PaymentMethod } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import type { NumKey } from "../../../shared/ui/numpad-keys";
import { AmountField } from "./AmountField";
import { quickShown } from "./tender-logic";
import { focusButton } from "../../../shared/ui/focus";

interface AmountCardProps {
  method: PaymentMethod;
  /** The balance, or the share of it being paid. */
  target: Amount;
  /** A split share is being paid: card and UPI take exactly it. */
  share: boolean;
  /**
   * What the venue's cash rounding adds to the balance (less than nothing
   * when it takes off), when the whole bill is paid in cash; null otherwise
   * (ET-16, ADR-576).
   */
  rounding?: Amount | null;
  amount: Amount;
  /** How many minor digits were keyed after the point (ADR-568). */
  typed: number | null;
  active: boolean;
  /** Takes the keyboard as it appears, and each time this moves on (ET-9). */
  keyboardTurn: number;
  /** Enter from the keyboard: the pay button's action. */
  onEnter: () => void;
  /** Exact first, then the round sums above it, in minor units. Cash only. */
  quick: readonly number[];
  /** A tip is chosen: the exact sum is the bill and the tip, and says so. */
  withTip: boolean;
  /** Fast Cash (ADR-438): the exact sum pays at once, in one tap. */
  fast: boolean;
  onFast: () => void;
  busy: boolean;
  onActivate: () => void;
  onKey: (key: NumKey) => void;
  onQuick: (minor: number) => void;
  /** Clears the amount for one that is none of the quick ones. */
  onCustom: () => void;
}

const chip = cx("flex min-h-tap flex-col items-center justify-center rounded-button border px-2 text-base leading-tight disabled:opacity-40", focusButton);
const chipOn = "border-accent bg-selected font-semibold text-accent-text";
const chipOff = "border-line-strong bg-raised font-semibold hover:bg-raised-high";

export function AmountCard(props: AmountCardProps) {
  const {
    method,
    target,
    share,
    rounding = null,
    amount,
    typed,
    active,
    keyboardTurn,
    onEnter,
    quick,
    withTip,
    fast,
    onFast,
    busy,
    onActivate,
    onKey,
    onQuick,
    onCustom,
  } = props;
  const cash = method === "cash";
  const money = (minor: number): Amount => ({ minor, currency: target.currency });
  const shown = quickShown(quick, 4);

  return (
    <section aria-label="Amount" className="flex flex-col gap-3">
      <div className="flex items-baseline justify-between gap-4">
        <span className="text-base text-fg-2">{share ? "This share" : "Amount to collect"}</span>
        <Money amount={target} className="text-total font-semibold leading-none tabular-nums" />
      </div>
      {rounding && rounding.minor !== 0 && (
        // Why the amount to collect is not the bill's total, said before the cash is taken (ET-16).
        <p className="-mt-2 flex items-baseline justify-between gap-4 text-sm text-fg-3">
          <span>Cash rounding</span>
          <span className="tabular-nums">
            {rounding.minor > 0 ? "+" : ""}
            <Money amount={rounding} />
          </span>
        </p>
      )}

      <AmountField
        label={cash ? "Amount received" : "Amount"}
        amount={amount}
        typed={typed}
        active={active}
        keyboardTurn={keyboardTurn}
        onEnter={onEnter}
        placeholder={cash ? "Enter amount" : undefined}
        disabled={busy || (share && !cash)}
        onActivate={onActivate}
        onKey={onKey}
      />

      {cash ? (
        <div role="group" aria-label="Quick amounts" className="grid grid-cols-[repeat(auto-fill,minmax(6.5rem,1fr))] gap-2">
          {shown.map((q, i) => {
            const on = amount.minor === q;
            const exact = i === 0;
            if (exact && fast) {
              return (
                // Fast Cash: the bill to the rupee, paid in this tap, in ink as the pay button is.
                <button
                  key={q}
                  type="button"
                  disabled={busy}
                  onClick={onFast}
                  className={cx(chip, "border-accent bg-accent font-semibold text-accent-fg hover:bg-accent-hover")}
                >
                  <span className="text-meta font-semibold uppercase">Pay exact</span>
                  <Money amount={money(q)} />
                </button>
              );
            }
            return (
              <button key={q} type="button" aria-pressed={on} disabled={busy} onClick={() => onQuick(q)} className={cx(chip, on ? chipOn : chipOff)}>
                {/* The exact sum first, named: the commonest cash is the bill to the rupee. */}
                {exact && <span className="text-meta font-semibold uppercase text-fg-muted">{withTip ? "Exact + tip" : "Exact"}</span>}
                <Money amount={money(q)} />
              </button>
            );
          })}
          <button type="button" disabled={busy} onClick={onCustom} className={cx(chip, chipOff)}>
            Custom
          </button>
        </div>
      ) : (
        <p className="text-sm text-fg-muted">
          {method === "card"
            ? "Collect, take it on the card machine, then mark it paid."
            : method === "upi"
              ? "Collect, let the guest pay by UPI, then mark it paid."
              : "Collect, take the payment, then mark it paid."}
        </p>
      )}
    </section>
  );
}
