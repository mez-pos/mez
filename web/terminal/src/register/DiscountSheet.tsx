// A discount on a line or on the order: a percentage or an amount, typed on
// the pad, a reason, then a manager's approval. Keyed as it is said, as the
// pay screen keys money (ADR-568, ADR-569): 1, 0 is 10% or ₹10, and the
// point starts what comes after it, so 1, 2, the point, 5 is 12.5%. A
// keyboard keys the pad from anywhere on the sheet, and the approval's
// button says what is approved and, for a percentage, what it takes off,
// "Apply 10% discount, ₹107.00 off" (TILL-25, Phase 20 Task 46).

import { useState } from "react";
import type { DiscountRequest, Money as Amount } from "../../../shared/api-types";
import { exponentOf } from "../../../shared/money";
import { keyAmount, Money, moneyPad, NumPad, PadKeys, unkeyed, type Keyed, type NumKey } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { ApprovalSheet } from "./ApprovalSheet";
import { percentKeyed } from "../../../shared/ui/timeline-entries";
import { discountAction, discountOff, discountProblem, discountReasons, discountRequest, type DiscountEntry } from "./cart-logic";
import { ReasonPicker } from "./ReasonPicker";
import { radioGroup } from "../../../shared/ui/radio-group";
import { focusButton } from "../../../shared/ui/focus";

interface DiscountSheetProps {
  /** A line, by id and name, or the whole order. */
  target: { readonly lineId: number; readonly name: string } | "order";
  /** What the discount would come off: what is left of it after the discounts on already. */
  worth: Amount;
  /** What a percentage is taken of, as the server takes it: a line's gross, the order's gross less its line discounts. */
  base: Amount;
  onSubmit: (request: DiscountRequest) => Promise<void>;
  onClose: () => void;
}

/** A percentage's digits after the point: basis points are hundredths of a percent. */
const percentDigits = 2;

/**
 * How far the pad keys: past what a discount may be, so 1, 5, 0 on a ₹140
 * bill shows ₹150 and the sheet says why it cannot go (discountProblem),
 * where a key dropped at the ceiling made it ₹15 without a word.
 */
const keyedCeiling = { pct: 999_999, amount: 100_000_000_000 } as const;

export function DiscountSheet({ target, worth, base, onSubmit, onClose }: DiscountSheetProps) {
  const [kind, setKind] = useState<DiscountEntry["kind"]>("pct");
  const [keyed, setKeyed] = useState<Keyed>(unkeyed);
  const [reason, setReason] = useState<string | null>(null);

  const entry: DiscountEntry = kind === "pct" ? { kind, basisPoints: keyed.minor } : { kind, minor: keyed.minor };
  const problem = discountProblem(entry, worth, base) ?? (reason ? null : "Choose a reason.");
  // What a percentage takes off, for one that can be given (100% at most).
  const off = kind === "pct" && keyed.minor > 0 && keyed.minor <= 10000 ? discountOff(entry, base) : null;
  const exponent = kind === "pct" ? percentDigits : exponentOf(worth.currency);
  // Functional: keys quicker than a render must each count.
  const key = (k: NumKey) => setKeyed((v) => keyAmount(v, k, keyedCeiling[kind], exponent));

  return (
    <ApprovalSheet
      title={target === "order" ? "Discount the order" : `Discount ${target.name}`}
      permission="discount.give"
      // The approval restates what is approved and what it takes off (TILL-25): a manager reads the figure under the PIN.
      action={discountAction(entry, base)}
      ready={problem === null}
      problem={problem}
      onSubmit={(approval) =>
        onSubmit(discountRequest(target === "order" ? "order" : { lineId: target.lineId }, entry, worth.currency, reason ?? "", approval))
      }
      onClose={onClose}
    >
      <div className="flex flex-col gap-6">
        <div role="radiogroup" {...radioGroup} aria-label="Discount by" className="grid grid-cols-2 gap-tap-gap">
          {(["pct", "amount"] as const).map((k) => (
            <button
              key={k}
              type="button"
              role="radio"
              aria-checked={kind === k}
              // Pressed again (Enter on it after keying), it keeps what was keyed.
              onClick={() => {
                if (k === kind) return;
                setKind(k);
                setKeyed(unkeyed);
              }}
              className={cx(
                "min-h-tap rounded border px-4 text-base",
                focusButton,
                kind === k ? "border-accent bg-selected font-semibold text-accent-text" : "border-line bg-raised text-fg-2",
              )}
            >
              {k === "pct" ? "Percentage" : "Amount"}
            </button>
          ))}
        </div>
        <div className="flex items-baseline justify-between">
          <span className="text-sm text-fg-muted">
            Off <Money amount={worth} />
          </span>
          <span className="text-right" aria-live="polite">
            <span className="block text-xl tabular-nums">
              {kind === "pct" ? (
                percentKeyed(keyed.minor, keyed.decimals)
              ) : (
                <Money amount={{ minor: keyed.minor, currency: worth.currency }} typed={keyed.decimals} />
              )}
            </span>
            {/* What the percentage comes to, as the bill will carry it (Task 46). */}
            {off && (
              <span className="block text-sm text-fg-muted">
                <Money amount={off} /> off
              </span>
            )}
          </span>
        </div>
        <NumPad layout={moneyPad(exponent)} label="Discount" onKey={key} />
        <PadKeys onKey={key} />
        <ReasonPicker label="Why?" reasons={discountReasons} chosen={reason} onChoose={setReason} />
      </div>
    </ApprovalSheet>
  );
}
