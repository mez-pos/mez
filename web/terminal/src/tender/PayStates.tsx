// What a payment looks like after it is keyed (D08b): waiting while a card or
// UPI payment is taken, refused, and received.
//
// The design draws a payment gateway: a QR made for the bill, a card terminal
// that answers. The till has neither, and must not need one: a sale finishes
// with no internet. The card machine and the UPI address are the venue's own,
// so the till waits for the cashier to say the money came, and "Mark as paid"
// is what records it. So there is no terminal name and no "Retry terminal"
// here, and a refusal is the server's, not a bank's.
//
// The code a UPI wait shows (Phase 20 Task 38b, ADR-656) is not the
// gateway's: it is the venue's own address with this payment's sum, drawn by
// the server, and the till hears nothing of the payment it leads to. The
// words beside it say so, and Mark as paid is as it was.

import { ArrowRightIcon, CheckIcon, CreditCardIcon, RefreshCwIcon, SmartphoneIcon, XIcon } from "lucide-react";
import type { ReactNode } from "react";
import type { Money as Amount, PaymentMethod } from "../../../shared/api-types";
import { Button, Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useClock } from "../../../shared/use-clock";
import { elapsedClock, methodNames } from "./tender-logic";
import type { UpiCodeView } from "./upi-code-logic";
import { stroke } from "../../../shared/ui/stroke";
import { fieldClass } from "../../../shared/ui/field";

const card = "mx-auto w-full max-w-120 rounded-card border p-6 short:p-5";
const eyebrow = "text-meta font-bold uppercase";

interface WaitingCardProps {
  method: PaymentMethod;
  /** What the guest pays in all: the bill's part and the tip. */
  charge: Amount;
  tip: Amount;
  reference: string;
  /** When the wait began, in epoch milliseconds. */
  since: number;
  busy: boolean;
  /** The venue's UPI code for this payment, where there is one to show (ADR-656). */
  code: UpiCodeView;
  onCodeAgain: () => void;
  onReference: (text: string) => void;
  onCancel: () => void;
  onPaid: () => void;
}

/**
 * The code's box: a square the guest's phone reads across a counter, one
 * size while it is drawn and once it is. At 768 tall the card around it
 * gives up chrome for it (its gaps, and the field's hint, said in the
 * label), so nothing scrolls: 192px there, 224 with the height.
 */
const codeBox = "mx-auto my-4 size-56 rounded border border-line short:my-2 short:size-48";

export function WaitingCard({ method, charge, tip, reference, since, busy, code, onCodeAgain, onReference, onCancel, onPaid }: WaitingCardProps) {
  const now = useClock(1000);
  const byCard = method === "card";
  const Icon = byCard ? CreditCardIcon : SmartphoneIcon;
  // A code on the screen, or on its way: the card is laid out around it.
  const coded = code.kind === "shown" || code.kind === "drawing";
  // The sum itself is no longer one to pay (the bill owes less, the tip needs a manager): nothing here tells the guest to pay it.
  const stale = code.kind === "failed" && !code.again;
  return (
    <section aria-label="Waiting for payment" className={cx(card, "flex flex-col border-line bg-raised text-center")}>
      <p className={cx(eyebrow, "text-fg")}>
        {methodNames[method]} · {byCard ? "Waiting on the card machine" : "Waiting"}
      </p>
      <h2 className="mt-2.5 font-title tracking-title text-xl">{byCard ? "Insert or tap card" : coded ? "Guest scans to pay" : "Guest pays by UPI"}</h2>
      {code.kind === "shown" ? (
        <img src={code.image} alt={`The venue's UPI code for this payment, to ${code.address}`} className={codeBox} />
      ) : code.kind === "drawing" ? (
        <p role="status" className={cx(codeBox, "flex items-center justify-center bg-sunken text-base text-fg-2")}>
          Drawing the code
        </p>
      ) : (
        // With no code here the guest scans the venue's own, not this screen: the icon is a phone, not a code (TILL-23).
        <span
          aria-hidden="true"
          className="mx-auto my-5 flex size-32 items-center justify-center rounded-round border-8 border-chip-success-bg bg-selected text-accent-text short:my-3 short:size-24"
        >
          <Icon size={52} strokeWidth={stroke.large} />
        </span>
      )}
      <p>
        <Money amount={charge} variant="total" className="leading-tight" />
      </p>
      {code.kind === "shown" && (
        <p className="mt-1 text-sm break-all text-fg-2">
          To {code.payee} · {code.address}
        </p>
      )}
      {!stale && (
        <p className="mt-1.5 text-sm text-fg-muted">
          {byCard
            ? "Key this amount on the card machine."
            : coded
              ? "The guest scans and pays. The till is not told: check the phone, then mark it paid."
              : "The guest scans the venue's UPI code and pays this amount."}
          {tip.minor > 0 && (
            <>
              {" "}
              It has a tip of <Money amount={tip} /> in it.
            </>
          )}
        </p>
      )}
      {code.kind === "failed" && (
        <div className="mt-3 flex flex-col items-center gap-2">
          <p role="status" className="text-sm text-fg-2">
            {code.words}
            {stale && " Cancel, and collect again."}
          </p>
          {code.again && (
            <Button disabled={busy} onClick={onCodeAgain}>
              Try the code again
            </Button>
          )}
        </div>
      )}
      <p className="mt-3 flex items-center justify-center gap-2 text-sm font-semibold text-chip-warning-fg">
        <span aria-hidden="true" className="size-2 rounded-round bg-highlight" />
        {coded ? "Not marked paid yet" : "Waiting for payment"}
        <span aria-hidden="true">· {elapsedClock(now - since)}</span>
      </p>

      <label className={cx("mt-5 flex flex-col gap-2 text-left", coded && "short:mt-3")}>
        <span className="text-base font-semibold text-fg">
          {byCard ? "Slip reference" : "UPI transaction ID"}
          {coded && <span className="hidden font-normal text-fg-3 short:inline"> (optional)</span>}
        </span>
        <input
          value={reference}
          onChange={(e) => onReference(e.target.value)}
          disabled={busy}
          maxLength={40}
          autoComplete="off"
          spellCheck={false}
          className={cx(fieldClass, "min-h-tap px-4 text-lg")}
        />
        <span className={cx("text-sm text-fg-muted", coded && "short:hidden")}>Optional. Kept with the payment for reconciling.</span>
      </label>

      <div className={cx("mt-5 flex gap-2.5", coded && "short:mt-3")}>
        <Button disabled={busy} onClick={onCancel} className="flex-1">
          Cancel
        </Button>
        <Button variant="primary" disabled={busy} onClick={onPaid} className="flex-1">
          {busy ? "Recording" : "Mark as paid"}
        </Button>
      </div>
    </section>
  );
}

interface RefusedCardProps {
  method: PaymentMethod;
  /** Why, in the server's words or the network's. */
  reason: string;
  busy: boolean;
  onOther: () => void;
  onRetry: () => void;
}

/** The payment was not recorded. Trying again reuses its key, so it cannot be recorded twice. */
export function RefusedCard({ method, reason, busy, onOther, onRetry }: RefusedCardProps) {
  return (
    <section role="alert" aria-label="Payment not recorded" className={cx(card, "border-danger-line bg-danger-tint")}>
      <p className={cx(eyebrow, "text-danger")}>{methodNames[method]} · Not recorded</p>
      <Outcome
        mark={
          <Mark className="bg-chip-danger-bg text-danger">
            <XIcon size={24} strokeWidth={stroke.bold} />
          </Mark>
        }
        title="Payment not recorded"
      >
        {reason} Trying again sends the same payment, so it cannot be recorded twice.
      </Outcome>
      <div className="mt-5 grid gap-2.5">
        <Button variant="primary" disabled={busy} onClick={onOther}>
          Try another method
        </Button>
        <Button disabled={busy} onClick={onRetry} className="border-danger-line">
          {busy ? "Recording" : "Try again"}
        </Button>
      </div>
    </section>
  );
}

interface UncertainCardProps {
  method: PaymentMethod;
  /** What was sent: the bill's part. */
  amount: Amount;
  /** The order is being read again. */
  checking: boolean;
  onCheck: () => void;
}

/**
 * A payment was sent and the answer lost: the server may have recorded it.
 * Nothing else can be taken until the order says whether it did, so the
 * method and the amount stay as they were sent and no other is offered.
 */
export function UncertainCard({ method, amount, checking, onCheck }: UncertainCardProps) {
  return (
    <section role="alert" aria-label="Payment may have been recorded" className={cx(card, "border-chip-warning-border bg-chip-warning-bg")}>
      <p className={cx(eyebrow, "text-chip-warning-fg")}>
        {methodNames[method]} · <Money amount={amount} />
      </p>
      <Outcome
        mark={
          <Mark className="bg-highlight text-highlight-fg">
            <RefreshCwIcon size={22} strokeWidth={stroke.bold} className={checking ? "motion-safe:animate-spin" : undefined} />
          </Mark>
        }
        title="The payment may have been recorded"
      >
        {checking ? "Checking..." : "The server could not be reached to check. Take nothing else for this bill until it answers."}
      </Outcome>
      <Button variant="primary" disabled={checking} onClick={onCheck} className="mt-5 w-full">
        {checking ? "Checking" : "Check again"}
      </Button>
    </section>
  );
}

/** A payment just taken that leaves some of the bill owed. */
export interface Received {
  method: PaymentMethod;
  /** What it settled of the bill. */
  amount: Amount;
  tip: Amount;
  /** Cash to hand back. */
  change: Amount;
  reference: string;
  /** Whose share it was, in a split. */
  who: string | null;
  /** What the bill still owes after it. */
  left: Amount;
}

interface ReceivedCardProps {
  received: Received;
  /** "Next share", or "Next payment". */
  next: string;
  onNext: () => void;
}

export function ReceivedCard({ received, next, onNext }: ReceivedCardProps) {
  const { method, amount, tip, change, reference, who, left } = received;
  const facts = [who ? `${who}'s share` : null, reference ? `${method === "upi" ? "UPI ref" : "Ref"} ${reference}` : null].filter(Boolean);
  return (
    <section aria-label="Payment received" aria-live="polite" className={cx(card, "border-line bg-raised")}>
      <p className={cx(eyebrow, "text-chip-success-fg")}>{methodNames[method]} · Confirmed</p>
      <Outcome
        mark={
          <Mark className="bg-accent text-accent-fg">
            <CheckIcon size={24} strokeWidth={stroke.bold} />
          </Mark>
        }
        title={
          <>
            <Money amount={amount} variant="heading" /> received
          </>
        }
      >
        {facts.join(" · ")}
        {tip.minor > 0 && (
          <span className="block">
            And a tip of <Money amount={tip} />, apart from the bill.
          </span>
        )}
      </Outcome>
      {change.minor > 0 && (
        <div className="mt-4 rounded-card border border-chip-success-border bg-chip-success-bg/50 px-5 py-3.5">
          <p className="text-base text-fg-2">Change to return</p>
          <Money amount={change} variant="total" tone="accent" className="block text-left leading-tight" />
        </div>
      )}
      <p className="mt-4 rounded bg-selected p-3.5 text-sm text-fg">
        <Money amount={left} className="font-bold" /> is still owed on this bill.
      </p>
      <Button variant="primary" onClick={onNext} className="mt-4 w-full">
        {next}
        <ArrowRightIcon aria-hidden="true" size={17} />
      </Button>
    </section>
  );
}

function Mark({ className, children }: { className: string; children: ReactNode }) {
  return (
    <span aria-hidden="true" className={cx("flex size-12 shrink-0 items-center justify-center rounded-round", className)}>
      {children}
    </span>
  );
}

function Outcome({ mark, title, children }: { mark: ReactNode; title: ReactNode; children: ReactNode }) {
  return (
    <div className="mt-4 flex gap-3.5">
      {mark}
      <div className="min-w-0">
        <h2 className="font-title tracking-title text-xl">{title}</h2>
        <p className="mt-1 text-base text-fg">{children}</p>
      </div>
    </div>
  );
}
