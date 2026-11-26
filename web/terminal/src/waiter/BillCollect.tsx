// Collecting a payment on the waiter's bill (W5, Phase 19 Task 19c, ADR-489):
// how they are paying as four tiles (Card, UPI, Cash, and Split, which opens
// the shares), the tip with the till's own control (TipCard: 5%, 10%, 15%
// and a custom amount, a second tap taking it off), the sum to key on the
// card machine at the total's size with the tip said once, and a button
// that says what the waiter has just seen ("Card went through · mark paid").
// A share is paid whole, in one payment.
//
// The tablet has no gateway and must not need one (PayStates.tsx says why):
// the UPI address and the card machine are the venue's own, so the waiter
// says when the money has come. Cash is keyed, or one of the round sums
// tapped, and the change is said before it is taken. A tip over the venue's
// ceiling says it needs a manager (ADR-261).
//
// At a venue with a UPI address, the UPI step offers Show the code (Phase 20
// Task 38c, ADR-658): the venue's code for this share and its tip, in a
// sheet to turn to the guest. At a tap and not drawn in the column, since
// the bill opens on UPI with the tip still being chosen. The tablet hears
// nothing of the payment: the button under it is as it was.

import { BanknoteIcon, CreditCardIcon, QrCodeIcon, SplitIcon, type LucideIcon } from "lucide-react";
import { useState } from "react";
import type { Money as Amount, PaymentMethod } from "../../../shared/api-types";
import { Button, Money, NumPad, moneyPad, type NumKey } from "../../../shared/ui";
import { exponentOf } from "../../../shared/money";
import { cx } from "../../../shared/ui/cx";
import { fieldClass } from "../../../shared/ui/field";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { AmountField } from "../tender/AmountField";
import { TipCard } from "../tender/TipCard";
import { methodNames, quickShown, type TenderPlan } from "../tender/tender-logic";
import { offersUpiCode } from "../tender/upi-code-logic";
import { UpiCodeSheet } from "../tender/UpiCodeSheet";
import { billMethods, paidLabel } from "./bill-logic";

const icons: Readonly<Record<PaymentMethod, LucideIcon>> = { card: CreditCardIcon, upi: QrCodeIcon, cash: BanknoteIcon, other: BanknoteIcon };

/** A tile: the chosen one in ink, the one primary look a choice has (tokens.md). */
const tile = (on: boolean) =>
  cx(
    "flex h-18 flex-col items-center justify-center gap-1 rounded-card border text-base font-semibold disabled:opacity-40",
    focusButton,
    on ? "border-accent bg-accent text-accent-fg" : "border-line-strong bg-raised hover:bg-raised-high",
  );

const chip = "flex min-h-tap items-center justify-center rounded-button border px-3 text-base disabled:opacity-40";

interface PayTilesProps {
  method: PaymentMethod;
  /** The shares are open: Split is on. */
  splitting: boolean;
  /** Split cannot be turned off or on: a payment has begun on the shares. */
  splitShut: boolean;
  disabled: boolean;
  onMethod: (method: PaymentMethod) => void;
  onSplit: () => void;
}

/** How they are paying: the three methods, and Split, which opens the shares above the payment. */
export function PayTiles({ method, splitting, splitShut, disabled, onMethod, onSplit }: PayTilesProps) {
  return (
    <section aria-labelledby="pay-how" className="flex flex-col gap-2.5">
      <h2 id="pay-how" className="text-base font-semibold">
        How are they paying?
      </h2>
      {/* Four fixed choices, so four a row, as a keypad's keys. */}
      <div className="grid grid-cols-4 gap-2.5">
        <div role="radiogroup" {...radioGroup} aria-labelledby="pay-how" className="col-span-3 grid grid-cols-3 gap-2.5">
          {billMethods.map((m) => {
            const Icon = icons[m];
            return (
              <button
                key={m}
                type="button"
                role="radio"
                aria-checked={m === method}
                disabled={disabled}
                onClick={() => onMethod(m)}
                className={tile(m === method)}
              >
                <Icon aria-hidden="true" size={22} />
                {methodNames[m]}
              </button>
            );
          })}
        </div>
        <button type="button" aria-pressed={splitting} disabled={disabled || splitShut} onClick={onSplit} className={tile(splitting)}>
          <SplitIcon aria-hidden="true" size={22} />
          Split
        </button>
      </div>
    </section>
  );
}

interface BillCollectProps {
  /** The order's id, "ord_...". */
  orderId: string;
  /** Whether the venue's UPI code can be shown for a payment: the venue's `upi_code`, once read (ADR-656). */
  venueUpiCode: boolean | undefined;
  /** Whose share, or null for a bill nobody shares. */
  from: string | null;
  /** The share: what this payment settles of the bill. */
  target: Amount;
  method: PaymentMethod;
  /** Cash handed over, in minor units. */
  entered: number;
  /** How many minor digits of the cash were keyed after the point (ADR-568). */
  enteredTyped: number | null;
  tip: number;
  /** The same of a custom tip. */
  tipTyped: number | null;
  reference: string;
  plan: TenderPlan;
  /** "Over 50%: needs a manager" for a tip over the venue's ceiling, or null. */
  note: string | null;
  /** Exact first, then the round sums above it. Cash only. */
  quick: readonly number[];
  busy: boolean;
  /** Why the last try was not recorded. */
  error: string | null;
  /**
   * The last try was sent and its answer lost: it may have been recorded.
   * The method and the amount stay as they were sent until the order says.
   */
  uncertain: boolean;
  /** The order is being read again to see. */
  checking: boolean;
  onCheck: () => void;
  onEntered: (minor: number) => void;
  onKey: (key: NumKey) => void;
  onTip: (minor: number) => void;
  /** A key typed into a custom tip. */
  onTipKey: (key: NumKey) => void;
  onReference: (text: string) => void;
  onSend: () => void;
}

export function BillCollect(props: BillCollectProps) {
  const { orderId, venueUpiCode, from, target, method, entered, enteredTyped, tip, tipTyped, reference, plan, note, quick, error, uncertain, checking } = props;
  const padLayout = moneyPad(exponentOf(target.currency));
  const { onCheck, onEntered, onKey, onTip, onTipKey, onReference, onSend } = props;
  // Nothing is changed while a payment that may have been recorded is unresolved.
  const busy = props.busy || uncertain;
  // The keypad types into one field at a time: the cash handed over, or a custom tip.
  const [pad, setPad] = useState<"cash" | "tip" | null>(null);
  // The venue's UPI code for this payment, shown to the guest or not (ADR-658).
  const [showingCode, setShowingCode] = useState(false);
  const codeOffered = offersUpiCode(venueUpiCode, method);
  const money = (minor: number): Amount => ({ minor, currency: target.currency });
  const cash = method === "cash";
  const who = from ?? "the guest";

  return (
    <section aria-label="Collect" className="flex flex-col gap-4">
      {from && (
        <h2 className="text-base font-semibold">
          Collecting <Money amount={target} /> from {from}
        </h2>
      )}

      <TipCard
        base={target.minor}
        tip={money(tip)}
        typed={tipTyped}
        cash={cash}
        note={note}
        active={pad === "tip"}
        busy={busy}
        onActivate={() => setPad("tip")}
        onKey={onTipKey}
        onTip={(minor) => {
          setPad(null);
          onTip(minor);
        }}
      />
      {pad === "tip" && <NumPad layout={padLayout} label="Tip" onKey={onTipKey} disabled={busy} />}

      <div className="flex flex-col gap-3 rounded-card border border-line bg-raised p-5 shadow-card">
        {cash ? (
          <>
            <AmountField
              label="Cash received"
              amount={money(entered)}
              typed={enteredTyped}
              active={pad === "cash"}
              placeholder="Tap an amount, or here to key one"
              disabled={busy}
              onActivate={() => setPad("cash")}
              onKey={onKey}
            />
            <div role="group" aria-label="Quick amounts" className="grid grid-cols-4 gap-2">
              {quickShown(quick, 4).map((q) => (
                <button
                  key={q}
                  type="button"
                  aria-pressed={entered === q}
                  disabled={busy}
                  onClick={() => {
                    // A sum tapped is the cash's: the keypad stops typing into the tip.
                    setPad((p) => (p === "tip" ? null : p));
                    onEntered(q);
                  }}
                  className={cx(
                    chip,
                    focusButton,
                    entered === q ? "border-accent bg-accent font-semibold text-accent-fg" : "border-line-strong bg-raised hover:bg-raised-high",
                  )}
                >
                  <Money amount={money(q)} />
                </button>
              ))}
            </div>
            {pad === "cash" && <NumPad layout={padLayout} label="Cash received" onKey={onKey} disabled={busy} />}
            <p aria-live="polite" className="flex items-baseline justify-between gap-3 text-base text-fg-2">
              Change to return
              <Money amount={money(plan.problem === null ? plan.change : 0)} variant="heading" />
            </p>
          </>
        ) : (
          <>
            <p className="text-base text-fg-2">{method === "upi" ? `Show the venue's UPI code to ${who}` : "Key this on the card machine"}</p>
            {/* The number to key, in big type: the largest thing on the screen. */}
            <Money amount={money(plan.charge)} variant="total" className="self-start leading-tight" />
            {tip > 0 && (
              <p className="text-sm text-fg-2">
                The tip of <Money amount={money(tip)} /> is in it, and is kept apart from the bill on the invoice.
              </p>
            )}
            {codeOffered &&
              (note !== null ? (
                // No code for a sum nobody may record yet: the approval is asked with the payment (ADR-261).
                <p className="text-sm text-fg-2">A tip over the venue's limit gets no code here: {who} scans the venue's own.</p>
              ) : (
                <Button disabled={busy || plan.problem !== null} onClick={() => setShowingCode(true)} className="self-start">
                  <QrCodeIcon aria-hidden="true" size={18} />
                  Show the code
                </Button>
              ))}
            <label className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <span className="text-base font-semibold">
                {method === "upi" ? "UPI transaction ID" : "Slip reference"} <span className="font-normal text-fg-3">(optional)</span>
              </span>
              <input
                value={reference}
                onChange={(e) => onReference(e.target.value)}
                disabled={busy}
                maxLength={40}
                autoComplete="off"
                spellCheck={false}
                className={cx(fieldClass, "min-h-tap min-w-0 flex-1 px-4 text-base")}
              />
            </label>
          </>
        )}

        {uncertain ? (
          <p role="alert" className="rounded-button bg-chip-warning-bg p-3 text-base text-chip-warning-fg">
            The payment may have been recorded.{" "}
            {checking ? "Checking..." : "The server could not be reached to check. Take nothing else for this share until it answers."}
          </p>
        ) : error ? (
          <p role="alert" className="text-base text-danger">
            {error} Trying again sends the same payment, so it cannot be recorded twice.
          </p>
        ) : (
          plan.problem && cash && entered > 0 && <p className="text-sm text-fg-3">{plan.problem}</p>
        )}
      </div>

      {/* Held at the foot of the bill's column as it scrolls: in a split of three on the tablet the
          shares, the tip and the keypad pushed it below the fold for every guest (ET-12, ADR-576). */}
      <div className="sticky bottom-0 bg-canvas pb-1 pt-2">
        {uncertain ? (
          <Button variant="primary" size="charge" disabled={checking} onClick={onCheck} className="w-full">
            {checking ? "Checking" : "Check again"}
          </Button>
        ) : (
          <Button variant="primary" size="charge" disabled={busy || plan.problem !== null} onClick={onSend} className="w-full">
            {busy ? "Recording" : error ? "Try again" : paidLabel(method)}
          </Button>
        )}
      </div>
      {showingCode && codeOffered && (
        <UpiCodeSheet
          orderId={orderId}
          amount={money(plan.amount)}
          tip={tip}
          who={who}
          needsManager={note !== null}
          settling={busy}
          onClose={() => setShowingCode(false)}
        />
      )}
    </section>
  );
}
