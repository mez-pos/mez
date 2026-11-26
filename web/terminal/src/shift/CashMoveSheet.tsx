// Cash in or out (Phase 20 Task 45b, ADR-663; ET-19), from the profile menu
// while the shift is open and its drawer not yet counted. The approval
// sheet's two steps: first in or out, the amount on the pad and why; then
// who allows it, with their PIN. A cash-out over what the drawer should
// hold is refused once, in the server's words: the last button then asks
// to confirm it, and the manager's PIN goes again with `over_drawer`
// (ADR-621). Nothing here says what the drawer holds: the count at close is
// blind (ADR-095).

import { useState } from "react";
import type { CashMovementKind } from "../../../shared/api-types";
import { exponentOf, formatMoney } from "../../../shared/money";
import { NumPad, keyAmount, moneyPad, unkeyed, useToast, type Keyed } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { fieldClass } from "../../../shared/ui/field";
import { focusButton } from "../../../shared/ui/focus";
import { ApprovalSheet } from "../register/ApprovalSheet";
import { AmountField } from "../tender/AmountField";
import { cashMoveAction, cashMoveBody, cashMoveDone, cashMoveProblem, maxCashReason, overDrawerRefused } from "./cash-move-logic";
import type { ShiftCommands } from "./use-shift";

interface CashMoveSheetProps {
  shiftId: number;
  currency: string;
  commands: ShiftCommands;
  onClose: () => void;
}

/** The most a pad keys: ten lakh rupees, or as much in the venue's currency. */
const padCeiling = (exponent: number) => 1_000_000 * 10 ** exponent;

export function CashMoveSheet({ shiftId, currency, commands, onClose }: CashMoveSheetProps) {
  const exponent = exponentOf(currency);
  const [kind, setKind] = useState<CashMovementKind>("cash_out");
  const [amount, setAmount] = useState<Keyed>(unkeyed);
  const [reason, setReason] = useState("");
  // The drawer refused this cash-out once: the next press confirms it (ADR-621).
  const [confirming, setConfirming] = useState(false);
  const toast = useToast();
  const problem = cashMoveProblem(amount.minor, reason);
  const money = { minor: amount.minor, currency };

  // Anything changed after the refusal is a new cash-out, refused or not on its own.
  const change = (next: () => void) => {
    setConfirming(false);
    next();
  };

  return (
    <ApprovalSheet
      title="Cash in or out"
      permission="cash.move"
      action={cashMoveAction(kind, confirming)}
      ready={problem === null}
      problem={problem}
      onClose={onClose}
      onSubmit={async (approval) => {
        try {
          await commands.move(shiftId, cashMoveBody(kind, amount.minor, currency, reason, approval, confirming));
          toast(cashMoveDone(kind, formatMoney(money)), { tone: "success" });
        } catch (err) {
          if (overDrawerRefused(err)) setConfirming(true);
          throw err;
        }
      }}
    >
      <div className="flex flex-col gap-4">
        <div role="radiogroup" aria-label="In or out" className="grid grid-cols-2 gap-2">
          {(
            [
              ["cash_out", "Take cash out"],
              ["cash_in", "Put cash in"],
            ] as const
          ).map(([value, label]) => (
            <button
              key={value}
              type="button"
              role="radio"
              aria-checked={kind === value}
              onClick={() => change(() => setKind(value))}
              className={cx(
                "min-h-tap rounded-button border px-4 text-base font-semibold",
                focusButton,
                kind === value ? "border-accent bg-accent text-accent-fg" : "border-line-strong bg-raised hover:bg-raised-high",
              )}
            >
              {label}
            </button>
          ))}
        </div>
        <AmountField
          label="Amount"
          amount={money}
          typed={amount.decimals}
          active
          placeholder="Key the amount"
          onActivate={() => undefined}
          onKey={(k) => change(() => setAmount((a) => keyAmount(a, k, padCeiling(exponent), exponent)))}
        />
        <NumPad layout={moneyPad(exponent)} label="Amount" onKey={(k) => change(() => setAmount((a) => keyAmount(a, k, padCeiling(exponent), exponent)))} />
        <label className="flex flex-col gap-1.5 text-base font-semibold">
          What it is for
          <input
            value={reason}
            maxLength={maxCashReason}
            placeholder={kind === "cash_out" ? "Milk from the corner shop" : "Change from the bank"}
            onChange={(e) => change(() => setReason(e.target.value))}
            className={cx(fieldClass, "min-h-tap px-4 text-base font-normal")}
          />
          <span className="text-sm font-normal text-fg-3">It goes on the Z-report, with who allowed it.</span>
        </label>
      </div>
    </ApprovalSheet>
  );
}
