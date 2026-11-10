// How the bill is paid (T08, Phase 19 Task 9a, ADR-437): Cash, Card, UPI and
// Split as one row of tabs across the top of the payment. It takes the place
// of the three steps (Payment, Split bill, Complete) and of the method tiles
// under them: Split is a fourth way to pay, not a step, and a paid bill shows
// no tabs at all, the invoice says so.

import { BanknoteIcon, CreditCardIcon, QrCodeIcon, SplitIcon, type LucideIcon } from "lucide-react";
import type { PaymentMethod } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { radioGroup } from "../../../shared/ui/radio-group";
import { methodNames } from "./tender-logic";
import { focusButton } from "../../../shared/ui/focus";

export type PayTab = PaymentMethod | "split";

// The design draws a Wallet tile too: no wallet is a payment method here.
const tabs: readonly { tab: PayTab; label: string; icon: LucideIcon }[] = [
  { tab: "cash", label: methodNames.cash, icon: BanknoteIcon },
  { tab: "card", label: methodNames.card, icon: CreditCardIcon },
  { tab: "upi", label: methodNames.upi, icon: QrCodeIcon },
  { tab: "split", label: "Split", icon: SplitIcon },
];

interface PayTabsProps {
  tab: PayTab;
  disabled: boolean;
  onChoose: (tab: PayTab) => void;
}

export function PayTabs({ tab, disabled, onChoose }: PayTabsProps) {
  return (
    // A segmented control, as the dialog's course is: one radio group, the arrow keys move along it.
    <div role="radiogroup" {...radioGroup} aria-label="How it is paid" className="grid grid-cols-4 gap-1 rounded-pill bg-sunken p-1">
      {tabs.map(({ tab: t, label, icon: Icon }) => {
        const on = t === tab;
        return (
          <button
            key={t}
            type="button"
            role="radio"
            aria-checked={on}
            disabled={disabled}
            onClick={() => onChoose(t)}
            className={cx(
              cx("flex min-h-tap items-center justify-center gap-2 rounded-pill text-base disabled:opacity-40", focusButton),
              on ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high",
            )}
          >
            <Icon aria-hidden="true" size={18} />
            {label}
          </button>
        );
      })}
    </div>
  );
}
