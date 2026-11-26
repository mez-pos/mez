// The payment screen (T08, Phase 19 Task 9a, ADR-437): the order's lines and
// totals down the left, and in the middle one screen, all in view at 768:
// Cash, Card, UPI and Split as tabs; the amount, the quick amounts with the
// exact sum first, the tip row and the keypad; and in the foot the change in
// green the moment the cash covers the bill, beside the pay button. The
// three steps it had are gone. Split hands the bill out in shares, each then
// one payment (D08a). A card or UPI payment waits to be
// marked paid, and one that leaves some owed is confirmed (D08b). Complete is
// the invoice, with the paid panel on the right and New Order. ADR-156 and
// ADR-159 record what this screen draws.
//
// Every figure is the server's but the change, the part of a cash payment that
// settles the bill, and a tip offered as a percentage, which tender-logic.ts
// works out. A split comes from the server too.
//
// A tip over the venue's ceiling needs a manager (ADR-261). The primary button
// opens the approval first: cash is then sent with it; a card or UPI payment
// carries it to Mark as paid, the approval given before the machine is keyed.
// The server checks the ceiling and the PIN again, and when it asks for an
// approval the till did not know it needed, the sheet opens then.

import { useEffect, useRef, useState } from "react";
import { ApiError } from "../../../shared/api";
import type { Money as Amount, OrderResponse, Override, PaymentMethod, SplitResponse, TenderRequest } from "../../../shared/api-types";
import { Button, Money, NumPad, keyAmount, keyedOf, moneyPad, unkeyed, useToast, type Keyed, type NumKey } from "../../../shared/ui";
import { exponentOf } from "../../../shared/money";
import { keyFromKeyboard } from "../../../shared/ui/numpad-keys";
import { ArrowRightIcon } from "lucide-react";
import { useVenue } from "../../../shared/use-venue";
import { useMenu } from "../../../shared/use-menu";
import { fastCash } from "./paid-logic";
import { offersEBill } from "./ebill-logic";
import { EBillSheet } from "./EBillSheet";
import { loadUnsettled, unsettledHold, type Kept } from "./unsettled-store";
import { TicketPanels, type Panel } from "../register/TicketPanels";
import { newKey } from "../register/ticket-key";
import type { Ticket } from "../register/use-ticket";
import { AmountCard } from "./AmountCard";
import { InvoicePanel, ReprintSheet } from "./InvoicePanel";
import { PaidPanel } from "./PaidPanel";
import { ReceivedCard, RefusedCard, UncertainCard, WaitingCard, type Received } from "./PayStates";
import { offersUpiCode } from "./upi-code-logic";
import { useUpiCode } from "./use-upi-code";
import { PayTabs, type PayTab } from "./PayTabs";
import { cx } from "../../../shared/ui/cx";
import { PaySummary } from "./PaySummary";
import { useUpright } from "../shell/widths";
import { UnsentNote } from "./UnsentNote";
import { courseNamer } from "../register/rail-logic";
import { WaitsAtClose } from "./WaitsAtClose";
import { sendPlan, settlePlan, waitsAtClose } from "../register/send-logic";
import { draftFor, nextShare, payerLabel, splitStale, type PaidShares, type SplitDraft } from "./split-logic";
import { SplitPanel } from "./SplitPanel";
import { ShareStrip, SplitShares } from "./SplitShares";
import {
  afterFailure,
  approvalRefused,
  isOfferedTip,
  attemptKey,
  closesWhenPaid,
  collectOf,
  methodNames,
  payStep,
  payView,
  planTender,
  quickTenders,
  stillWithKitchen,
  tenderOutcome,
  tipApprovalAsked,
  tipNote,
  unsentWords,
  type Attempt,
} from "./tender-logic";
import { TipApprovalSheet } from "./TipApprovalSheet";
import { useApprovalCheck } from "../register/use-approvals";
import { TipCard } from "./TipCard";

interface PayScreenProps {
  order: OrderResponse;
  ticket: Ticket;
  /** "Table T4", or how the order is served. */
  title: string;
  onBack: () => void;
}

/** The most the pad types for cash or a tip: ₹10 crore, far past any bill. */
const padCeiling = 1_000_000_000;

type Field = "amount" | "tip";

/** What a payment needs once it is known to be recorded, kept as it was sent: the order moves under it. */
interface Sent {
  body: TenderRequest;
  /** Cash to hand back. */
  change: number;
  /** The balance when it was sent. */
  due: number;
  /** The share it paid, in a split, and whose it was. */
  share: number | null;
  who: string | null;
}

/** A payment whose answer was lost: the tenders on the order before it, to tell it apart. */
interface Unsettled {
  before: readonly number[];
  sent: Sent;
}

/** What is kept across a reload while a payment's answer is lost (ADR-368): the payment, and the key that replays rather than repeats it. */
type Held = Kept<Unsettled, Attempt>;

function isHeld(value: unknown): value is Held {
  if (typeof value !== "object" || value === null) return false;
  const v = value as Partial<Held>;
  return typeof v.unsettled === "object" && v.unsettled !== null && Array.isArray(v.unsettled.before) && typeof v.unsettled.sent === "object";
}

/** A split in use: the server's shares, which are paid and how, and which is next. */
interface SplitInUse {
  split: SplitResponse;
  amountsKeyed: number;
  paid: PaidShares;
  current: number | null;
}

export function PayScreen({ order, ticket, title, onBack }: PayScreenProps) {
  const { tender } = ticket;
  const toast = useToast();
  const currency = order.currency;
  const exponent = exponentOf(currency);
  const due = order.totals.balance_due.minor;
  const [method, setMethod] = useState<PaymentMethod>("cash");
  // Null means "the balance": card and UPI follow it as it moves. The
  // amount and the tip are kept as keyed (ADR-568), so "₹12." shows as typed.
  const [enteredKeyed, setEnteredKeyed] = useState<Keyed | null>(unkeyed);
  const [tipKeyed, setTipKeyed] = useState<Keyed>(unkeyed);
  const entered = enteredKeyed === null ? null : enteredKeyed.minor;
  const tip = tipKeyed.minor;
  // A sum given, not keyed: a quick amount, a preset tip, a reset.
  const setEntered = (minor: number | null) => setEnteredKeyed(minor === null ? null : keyedOf(minor, exponent));
  const setTip = (minor: number) => setTipKeyed(keyedOf(minor, exponent));
  // The amount box takes the keyboard as the payment opens, and again after
  // a tab, a quick amount or a tip is tapped, so a key or Enter lands there,
  // never on the button just tapped (ET-9).
  const [keyboardTurn, setKeyboardTurn] = useState(1);
  const toTheAmount = () => setKeyboardTurn((n) => n + 1);
  const [reference, setReference] = useState("");
  const [field, setField] = useState<Field>("amount");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // A payment that may have been recorded holds the screen until the order
  // says, across a reload or a lock as well (ADR-368): what was held for
  // this order is taken up again, and asked about below.
  const [held] = useState(() => loadUnsettled(order.id, isHeld));
  const [attempt, setAttempt] = useState<Attempt | null>(held?.attempt ?? null);
  const [unsettled, setUnsettled] = useState<Unsettled | null>(held?.unsettled ?? null);
  const { hold: holdUnsettled, release: releaseUnsettled } = unsettledHold<Unsettled, Attempt>(order.id, setUnsettled);
  const [checking, setChecking] = useState(false);
  const [lastChange, setLastChange] = useState<number | null>(null);
  const [splitting, setSplitting] = useState(false);
  const [inUse, setInUse] = useState<SplitInUse | null>(null);
  // The split being made is kept here, so a look at the payment step does not
  // lose it. By item is the design's first mode; the server divides the lines
  // only while nothing is paid.
  const [draft, setDraft] = useState<SplitDraft>(() => ({
    kind: order.totals.net_paid.minor === 0 ? "item" : "evenly",
    ways: 2,
    amounts: [],
    payers: {},
  }));
  // When a card or UPI payment began to be taken, away from the till.
  const [waiting, setWaiting] = useState<number | null>(null);
  const [received, setReceived] = useState<Received | null>(null);
  const [panel, setPanel] = useState<Panel | null>(null);
  const [reprinting, setReprinting] = useState(false);
  const [sending, setSending] = useState(false);
  // The tip ceiling (ADR-261): null until the venue is read, and the server decides meanwhile.
  const venue = useVenue();
  // A tablet held upright (Task 22b3): the order folds into a strip above, and the pad stands under the amount.
  const upright = useUpright();
  const ceiling = venue?.tips_max_percent ?? null;
  // Send the e-bill's sheet (ADR-462), open or not.
  const [showingEBill, setShowingEBill] = useState(false);
  // The venue's till settings travel with the menu (ADR-430): Fast Cash, and Next order's seconds (ADR-438).
  const tillMenu = useMenu().data;
  const nextOrderSeconds = tillMenu?.till_next_order_seconds ?? 0;
  // Anything tapped once the bill is paid stops the countdown to the next order.
  const [stopped, setStopped] = useState(false);
  // The countdown is for a payment taken here: a paid table opened again to look or reprint is left alone.
  const [paidHere, setPaidHere] = useState(false);
  // Which payment the server asked a manager for, and the approval given for
  // which: each holds only while the method, the amount and the tip are as they were.
  const [asked, setAsked] = useState<string | null>(null);
  const [approval, setApproval] = useState<{ for: string; override: Override } | null>(null);
  const [approving, setApproving] = useState(false);
  const checkApproval = useApprovalCheck();
  const invoice = order.invoices.at(-1);

  const paid = due <= 0;
  const step = payStep(paid, splitting);
  // What the kitchen has not seen (TILL-1): a counter sale's lines go with
  // the payment that settles it (ADR-383), every course, a later one named
  // (TILL-35, ADR-509); a table's need Send now.
  const sentWithPayment = closesWhenPaid(order) && !paid;
  const settle = settlePlan(order);
  const courseName = courseNamer(tillMenu?.courses ?? []);
  const unsent = sentWithPayment
    ? unsentWords(
        settle.lines,
        true,
        settle.held.map((c) => courseName(c) ?? `Course ${c}`),
      )
    : unsentWords(sendPlan(order).waiting, false);
  const sendNow = () => {
    setSending(true);
    setError(null);
    ticket
      .send()
      .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
      .finally(() => setSending(false));
  };
  const stale = inUse !== null && splitStale(inUse.split, inUse.paid, due);
  const share = inUse && inUse.current !== null && !stale ? inUse.split.shares[inUse.current] : undefined;
  const cash = method === "cash";
  // A share is paid whole: card and UPI take exactly it, cash at least it.
  // The whole bill in cash is the balance as the venue rounds cash (ADR-377).
  const target = share ? share.amount.minor : cash && order.totals.cash_due.minor > 0 ? order.totals.cash_due.minor : due;
  const whole = share !== undefined;
  // The whole bill in cash at the rounded figure: what the rounding adds or takes off, said before payment (ET-16, ADR-576).
  const cashRounding = cash && !share && order.totals.cash_due.minor > 0 ? order.totals.cash_due.minor - due : 0;
  const amountShown = entered === null || (whole && !cash) ? target : cash ? entered : Math.min(entered, target);
  const plan = stale
    ? { amount: 0, change: 0, charge: 0, received: 0, problem: "Split the bill again before taking payment." }
    : planTender({ method, entered: amountShown, tip, due: target, whole });
  const money = (minor: number): Amount => ({ minor, currency });
  const collect = collectOf(plan, target, tip);
  const thisPayment = `${method}:${plan.amount}:${tip}`;
  const approved = approval?.for === thisPayment ? approval.override : null;
  const note = plan.problem === null ? (tipNote(tip, plan.amount, ceiling) ?? (asked === thisPayment ? "Needs a manager" : null)) : null;
  const needsManager = note !== null && approved === null;
  const view = payView({ paid, received: received !== null, waiting: waiting !== null, failed: error !== null, uncertain: unsettled !== null });
  // The venue's UPI code for the payment being waited on, for the sums on the screen and no others (ADR-656).
  const upiCode = useUpiCode({
    orderId: order.id,
    amount: plan.amount,
    tip,
    currency,
    offered: view === "waiting" && offersUpiCode(venue?.upi_code, method),
    needsManager,
  });

  const choose = (next: PaymentMethod) => {
    setMethod(next);
    setEntered(next === "cash" ? 0 : null);
    setTip(0);
    toTheAmount();
    setReference("");
    setField(next !== "cash" && whole ? "tip" : "amount");
    setError(null);
  };

  const takeSplit = (split: SplitResponse, amountsKeyed: number) => {
    // The cards stay up, now with Collect on each.
    setInUse({ split, amountsKeyed, paid: new Map(), current: 0 });
    // A tip keyed against the whole bill is not the first share's.
    setTip(0);
    setEntered(cash ? 0 : null);
    setField(cash ? "amount" : "tip");
    setError(null);
  };

  /** A key for a field, from the keypad or a keyboard. */
  const keyIn = (into: Field, k: NumKey) => {
    setError(null);
    if (into === "tip") {
      // A key onto 5%, 10% or 15% starts a custom tip afresh, from the pad or a keyboard alike.
      setTipKeyed((t) => keyAmount(isOfferedTip(t.minor, target, currency) ? unkeyed : t, k, padCeiling, exponent));
      return;
    }
    if (whole && !cash) return;
    // A card amount that is following the balance starts afresh on the first
    // digit, so a part payment is keyed, not the balance backspaced away.
    const from = enteredKeyed === null ? (k === "back" ? keyedOf(amountShown, exponent) : unkeyed) : enteredKeyed;
    setEnteredKeyed(keyAmount(from, k, cash ? padCeiling : target, exponent));
  };

  // Taken up from before a reload: the order is asked at once.
  useEffect(() => {
    if (held) void check(held.unsettled);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, as the screen appears
  }, []);

  /** A payment the server has: the bill and the split move on. */
  const recorded = (sent: Sent) => {
    const { body } = sent;
    const byCash = body.method === "cash";
    setAttempt(null);
    releaseUnsettled();
    setWaiting(null);
    // Money that leaves some owed is confirmed here; the paid panel says the rest.
    if (body.amount.minor < sent.due) {
      setReceived({
        method: body.method,
        amount: body.amount,
        tip: body.tip,
        change: money(byCash ? sent.change : 0),
        reference: body.reference ?? "",
        who: sent.who,
        left: money(sent.due - body.amount.minor),
      });
    }
    setApproval(null);
    setAsked(null);
    const paidShare = sent.share;
    if (paidShare !== null) {
      setInUse((u) => {
        if (!u) return u;
        const paidShares = new Map(u.paid).set(paidShare, body.method);
        return { ...u, paid: paidShares, current: nextShare(u.split, paidShares) };
      });
    }
    setLastChange(byCash ? sent.change : null);
    setPaidHere(true);
    setEntered(byCash ? 0 : null);
    setTip(0);
    setReference("");
    setField(!byCash && inUse ? "tip" : "amount");
  };

  /** Reads the order to see whether a payment whose answer was lost is on it. */
  const check = async (u: Unsettled) => {
    setChecking(true);
    try {
      const read = await ticket.reread();
      if (tenderOutcome(u.before, u.sent.body, read) === "recorded") {
        setError(null);
        recorded(u.sent);
      } else {
        // Not there: the failure stands, and another method may be tried.
        releaseUnsettled();
      }
    } catch {
      // Still not reached: the card says so and offers Check again.
    } finally {
      setChecking(false);
    }
  };

  /**
   * Sends the payment, with a manager's approval when one was given. A refusal
   * of the approval itself rejects when the approval sheet sent it, for the
   * sheet to say; anything else is said here, as a payment's failure always
   * is, and an approval refused at Mark as paid is asked for again.
   */
  const send = async (override: Override | null = approved, fromSheet = false, planned = plan) => {
    if (planned.problem || busy || unsettled) return;
    const ref = reference.trim();
    const body: TenderRequest = {
      method,
      amount: money(planned.amount),
      tip: money(tip),
      // The notes handed over, for the receipt's change (ADR-624).
      ...(planned.received > 0 ? { received: money(planned.received) } : {}),
      ...(!cash && ref ? { reference: ref } : {}),
      ...(override ?? {}),
    };
    const next = attemptKey(attempt, body, () => newKey());
    const sent: Sent = {
      body,
      change: cash ? planned.change : 0,
      due,
      share: inUse?.current ?? null,
      who: inUse && inUse.current !== null ? payerLabel(inUse.split.kind, inUse.current, inUse.amountsKeyed) : null,
    };
    const before = order.tenders.map((t) => t.id);
    setAttempt(next);
    setBusy(true);
    setError(null);
    try {
      await tender(body, next.key);
      recorded(sent);
    } catch (err) {
      // A refusal lets the attempt go; one that may have been recorded keeps
      // its key, method and amount until the order is read again.
      const kept = afterFailure(next, err);
      setAttempt(kept);
      if (override && approvalRefused(err)) {
        setApproval(null);
        if (fromSheet) throw err;
        setError("The manager's approval was not accepted. Approve the tip again.");
        return;
      }
      setError(err instanceof Error ? err.message : String(err));
      if (tipApprovalAsked(err)) {
        // The till did not know this tip needed a manager: it does now.
        setAsked(thisPayment);
        setApproving(true);
      }
      if (kept) {
        const u = { before, sent };
        holdUnsettled(u, kept);
        void check(u);
      }
    } finally {
      setBusy(false);
    }
  };

  // A dish on a table's bill waiting for a course nobody fired: the close asks first (TILL-52, ADR-533).
  const waits = waitsAtClose(order);
  const [askingWaits, setAskingWaits] = useState(false);
  const canComplete = !busy && plan.problem === null;
  /** The pay button: a tap, or Enter from the keyboard (ET-9). */
  const complete = () => {
    if (!canComplete) return;
    // A tip over the ceiling is approved first. Cash is in the hand; a card
    // or UPI payment is taken first, then marked paid.
    if (needsManager) setApproving(true);
    else if (cash) void send();
    else {
      setError(null);
      setWaiting(() => Date.now());
    }
  };
  // On a PC the payment takes the keyboard wherever its focus is (ET-9):
  // a digit, the point, Backspace or Delete keys the field the pad types
  // into, and Enter completes, unless a button or a box of its own has it.
  const entry = useRef<HTMLDivElement>(null);
  const keyboardOn = step === "payment" && view === "entry" && !approving && !askingWaits;
  useEffect(() => {
    if (!keyboardOn) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
      const at = e.target instanceof HTMLElement ? e.target : null;
      // A box of its own (the reference) and a sheet keep their keys; so does
      // anything outside the payment but the page itself.
      if (at && at.closest("input, textarea, select, [contenteditable], dialog, [role=dialog]")) return;
      if (at && at !== document.body && !(entry.current?.contains(at) ?? false)) return;
      if (e.key === "Enter") {
        // Held down, it is said once. On a button it presses that button
        // (a tab, a quick amount, a tip), but on a key of the pad it
        // completes: the pad's 2 tapped and Enter is not ₹2,000.
        if (e.repeat) {
          e.preventDefault();
          return;
        }
        if (at?.tagName === "BUTTON" && !at.closest("[data-numpad]")) return;
        e.preventDefault();
        complete();
        return;
      }
      const key = keyFromKeyboard(e.key);
      if (!key) return;
      e.preventDefault();
      keyIn(field, key);
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  });

  /** Next order: this order is closed (a counter sale is, by its payment), and the till starts the next one. */
  const closeOrder = (send = false) => {
    if (!send && waits.length > 0) {
      setAskingWaits(true);
      return;
    }
    setAskingWaits(false);
    setBusy(true);
    setError(null);
    // What the kitchen has not made yet, read before the close lets the order go (ET-23, ADR-669). Not
    // for a counter sale, which its payment closed: its food is still to come by design.
    const still = order.status === "closed" ? null : stillWithKitchen(order);
    ticket
      .close(send)
      .then(() => {
        if (still) toast(`${title} closed. ${still}`, { tone: "warning" });
      })
      .catch((err: unknown) => {
        // A dish waiting that this screen had not seen (another device): the same question, not the server's sentence.
        if (err instanceof ApiError && err.code === "lines_waiting") setAskingWaits(true);
        else setError(err instanceof Error ? err.message : String(err));
      })
      .finally(() => setBusy(false));
  };
  // The countdown's Next order holds the close it began with: it calls the latest, so what the kitchen
  // still has to make is read as it is at the close (ADR-669, the second reader's).
  const latestClose = useRef<() => void>(() => {});
  useEffect(() => {
    latestClose.current = () => closeOrder();
  });

  const typing = cash && amountShown > 0;
  const message = error ? { text: error, tone: "error" as const } : !paid && plan.problem ? { text: plan.problem, tone: "hint" as const } : null;
  // A payment that leaves some of the bill owed says so before it is taken.
  const short = !paid && plan.problem === null && !error ? target - plan.amount : 0;
  // Cash that covers what is owed: the change is said in the foot at every
  // size, beside the button, so it is never a scroll away (ADR-381).
  const changeDue = typing && !error && plan.problem === null && short === 0 ? money(plan.change) : null;
  // A discount or a note changes the bill: not once it is paid or invoiced.
  const open = !paid && !order.invoiced;

  return (
    <div
      className="flex min-w-0 flex-1 upright:flex-col"
      onPointerDownCapture={() => step === "complete" && setStopped(true)}
      onKeyDownCapture={() => step === "complete" && setStopped(true)}
    >
      {/* On the split tab the guests are the layout and take the width (T09): the order's lines are in their columns. */}
      {step !== "split" && (
        <PaySummary
          order={order}
          title={title}
          // Back is held while a payment's answer is out: leaving would lose
          // the question, and the next Charge would be a second payment.
          busy={busy || unsettled !== null}
          onDiscount={open ? () => setPanel({ kind: "discount", lineId: null }) : null}
          onNote={open ? () => setPanel({ kind: "note" }) : null}
          onBuyer={() => setPanel({ kind: "buyer" })}
          onBack={onBack}
          folded={upright}
        />
      )}

      {/* The work and, once paid, the paid panel beside it: a row under the order's strip when upright. */}
      <div className="flex min-h-0 min-w-0 flex-1">
        <section ref={entry} aria-label="Payment" className="flex min-w-0 flex-1 flex-col">
          {/* A paid bill has no way left to pay: "Paid in full" heads the invoice instead, and nothing wraps beside the paid panel. */}
          {step !== "complete" && (
            <div className="shrink-0 px-4 pt-4 short:pt-3 xl:px-6 xl:pt-5 2xl:px-7 2xl:pt-6">
              <PayTabs
                tab={splitting ? "split" : method}
                disabled={busy || view !== "entry"}
                onChoose={(next: PayTab) => {
                  setError(null);
                  if (next === "split") {
                    // By item is shut once anything is paid: the split opens on Equally then.
                    setDraft((d) => draftFor(d, order.totals.net_paid.minor !== 0));
                    setSplitting(true);
                    return;
                  }
                  setSplitting(false);
                  if (next !== method) choose(next);
                }}
              />
            </div>
          )}

          {step === "split" ? (
            // The split scrolls its own columns and keeps its foot where the payment's is.
            <div className="mt-5 flex min-h-0 flex-1 flex-col short:mt-3">
              {inUse ? (
                <SplitShares
                  order={order}
                  title={title}
                  split={inUse.split}
                  amountsKeyed={inUse.amountsKeyed}
                  paid={inUse.paid}
                  current={inUse.current}
                  stale={stale}
                  disabled={busy}
                  onCollect={(payer) => {
                    setInUse({ ...inUse, current: payer });
                    setEntered(cash ? 0 : null);
                    setTip(0);
                    setField(cash ? "amount" : "tip");
                    // Another share is another payment: it never reuses a failed one's key.
                    setAttempt(null);
                    setError(null);
                    setSplitting(false);
                  }}
                  onClear={() => {
                    setInUse(null);
                    setDraft((d) => draftFor(d, order.totals.net_paid.minor !== 0));
                    setEntered(cash ? 0 : null);
                    setTip(0);
                    setField("amount");
                  }}
                  backDisabled={busy || unsettled !== null}
                  onBack={onBack}
                />
              ) : (
                <SplitPanel
                  order={order}
                  title={title}
                  draft={draft}
                  onDraft={setDraft}
                  onUse={takeSplit}
                  backDisabled={busy || unsettled !== null}
                  onBack={onBack}
                />
              )}
            </div>
          ) : (
            <div
              className={cx(
                "flex min-h-0 flex-1 flex-col overflow-y-auto px-4 pb-4 short:pb-3 xl:px-6 xl:pb-5 2xl:px-7",
                step === "complete" && "pt-4 short:pt-3 xl:pt-5 2xl:pt-6",
              )}
            >
              {step === "complete" && (
                <div className="flex min-h-0 flex-1 flex-col">
                  <InvoicePanel order={order} ticket={ticket} onError={setError} />
                </div>
              )}

              {step === "payment" && view === "waiting" && waiting !== null && (
                <div className="mt-6 short:mt-3">
                  <WaitingCard
                    method={method}
                    charge={money(plan.charge)}
                    tip={money(tip)}
                    reference={reference}
                    since={waiting}
                    busy={busy}
                    code={upiCode.view}
                    onCodeAgain={upiCode.again}
                    onReference={setReference}
                    onCancel={() => setWaiting(null)}
                    onPaid={() => (needsManager ? setApproving(true) : void send())}
                  />
                </div>
              )}

              {step === "payment" && view === "refused" && (
                <div className="mt-6 short:mt-3">
                  <RefusedCard
                    method={method}
                    reason={error ?? ""}
                    busy={busy}
                    onOther={() => {
                      setWaiting(null);
                      setError(null);
                    }}
                    onRetry={() => (needsManager ? setApproving(true) : void send())}
                  />
                </div>
              )}

              {step === "payment" && view === "uncertain" && unsettled && (
                <div className="mt-6 short:mt-3">
                  <UncertainCard
                    method={unsettled.sent.body.method}
                    amount={unsettled.sent.body.amount}
                    checking={checking}
                    onCheck={() => void check(unsettled)}
                  />
                </div>
              )}

              {step === "payment" && view === "received" && received && (
                <div className="mt-6 short:mt-3">
                  <ReceivedCard
                    received={received}
                    next={inUse ? "Next share" : "Next payment"}
                    onNext={() => {
                      setReceived(null);
                      // Back to the guests' cards, to see who has paid and collect the next.
                      if (inUse) setSplitting(true);
                    }}
                  />
                </div>
              )}

              {step === "payment" && view === "entry" && (
                <>
                  {inUse && (
                    <div className="mt-5 short:mt-3">
                      <ShareStrip
                        split={inUse.split}
                        amountsKeyed={inUse.amountsKeyed}
                        paid={inUse.paid}
                        current={inUse.current}
                        stale={stale}
                        disabled={busy}
                        onShares={() => setSplitting(true)}
                      />
                    </div>
                  )}
                  {unsent && (
                    <div className="mt-4 short:mt-3">
                      <UnsentNote words={unsent} onSend={sentWithPayment ? null : sendNow} busy={busy || sending} />
                    </div>
                  )}
                  {/* The amount and the tip down one side and the pad beside them, so an odd sum is keyed with the amount in view, and nothing is a scroll away at 768.
                    Upright the column has the width: the pad stands under them (Task 22b3). */}
                  <div className="mt-4 grid grid-cols-[minmax(0,1fr)_var(--panel)] items-start gap-5 short:mt-3 upright:grid-cols-1 2xl:mt-6 2xl:gap-6">
                    <div className="flex min-w-0 flex-col gap-5 short:gap-4">
                      <AmountCard
                        method={method}
                        target={money(target)}
                        share={whole}
                        rounding={cashRounding !== 0 ? money(cashRounding) : null}
                        amount={money(amountShown)}
                        typed={enteredKeyed?.decimals ?? null}
                        active={field === "amount"}
                        keyboardTurn={keyboardTurn}
                        onEnter={complete}
                        // The tip comes out of the cash: "exact" is the bill and the tip.
                        quick={cash ? quickTenders(target + tip, currency) : []}
                        withTip={tip > 0}
                        fast={fastCash({ on: tillMenu?.till_fast_cash === true, cash, tip, blocked: stale || unsettled !== null })}
                        // Fast Cash (ADR-438): the exact sum, paid in the same tap, through the same send as Complete payment.
                        onFast={() => {
                          setEntered(target);
                          setField("amount");
                          void send(null, false, planTender({ method: "cash", entered: target, tip: 0, due: target, whole }));
                        }}
                        busy={busy}
                        onActivate={() => setField("amount")}
                        onKey={(k) => keyIn("amount", k)}
                        onQuick={(q) => {
                          setEntered(q);
                          setField("amount");
                          setError(null);
                          toTheAmount();
                        }}
                        onCustom={() => {
                          setEntered(0);
                          setField("amount");
                          setError(null);
                          toTheAmount();
                        }}
                      />
                      <TipCard
                        base={target}
                        tip={money(tip)}
                        typed={tipKeyed.decimals}
                        cash={cash}
                        note={note}
                        active={field === "tip"}
                        busy={busy}
                        onActivate={() => setField("tip")}
                        onKey={(k) => keyIn("tip", k)}
                        onEnter={complete}
                        onTip={(minor) => {
                          setTip(minor);
                          setError(null);
                          // A tip chosen sends the keyboard back to the amount; Custom keeps it for the tip.
                          if (minor > 0) toTheAmount();
                        }}
                      />
                    </div>
                    {/* The keypad the design leaves to a keyboard: a touch till has none (rule 4). Upright,
                      under the amount and the tip, no wider than its widest beside them. */}
                    <div className="rounded-card border border-line bg-raised p-4 short:p-3 upright:max-w-[27.5rem]">
                      <NumPad
                        layout={moneyPad(exponent)}
                        label={field === "tip" ? "Tip" : cash ? "Amount received" : "Amount"}
                        onKey={(k) => keyIn(field, k)}
                        disabled={busy}
                      />
                    </div>
                  </div>
                </>
              )}
            </div>
          )}

          {step === "payment" && view === "entry" && (
            <div className="flex shrink-0 items-center gap-5 border-t border-line bg-canvas px-4 py-3.5 short:py-2 xl:px-6 2xl:px-7">
              <div aria-live="polite" className="min-w-0 flex-1">
                {changeDue ? (
                  <p className="flex flex-wrap items-baseline gap-x-2.5 text-total font-semibold leading-tight text-success">
                    Change <Money amount={changeDue} variant="total" tone="success" />
                  </p>
                ) : (
                  <p
                    role={message?.tone === "error" ? "alert" : undefined}
                    className={message?.tone === "error" ? "text-base text-danger" : "text-base text-fg-muted"}
                  >
                    {message?.text}
                    {short > 0 && (
                      <>
                        A part payment: <Money amount={money(short)} /> stays owed.
                      </>
                    )}
                  </p>
                )}
              </div>
              <Button variant="primary" size="charge" disabled={!canComplete} onClick={complete}>
                {busy ? "Sending" : cash ? "Complete payment" : `Collect by ${methodNames[method]}`}
                {!busy && (
                  <>
                    <span aria-hidden="true">·</span>
                    <Money amount={money(collect)} className="text-lg" />
                    <ArrowRightIcon aria-hidden="true" size={20} />
                  </>
                )}
              </Button>
            </div>
          )}
        </section>

        {step === "complete" && (
          <PaidPanel
            order={order}
            invoice={invoice}
            change={lastChange !== null ? money(lastChange) : null}
            busy={busy}
            message={error ? { text: error, tone: "error" } : !order.invoiced ? { text: "Issue the invoice first.", tone: "hint" } : null}
            onPrintReceipt={() => {
              if (!invoice) return;
              setBusy(true);
              setError(null);
              ticket
                .printReceipt(invoice.seq)
                .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
                .finally(() => setBusy(false));
            }}
            onPrintCopy={() => setReprinting(true)}
            onSendEBill={
              invoice && offersEBill(venue?.ebills, order.invoiced)
                ? () => {
                    setStopped(true);
                    setShowingEBill(true);
                  }
                : null
            }
            unsent={unsent ? { words: unsent, onSend: sendNow, busy: sending } : null}
            nextOrderSeconds={paidHere ? nextOrderSeconds : 0}
            stopped={stopped}
            onStop={() => setStopped(true)}
            onNewOrder={() => latestClose.current()}
          />
        )}
      </div>
      {askingWaits && <WaitsAtClose lines={waits} onSend={() => closeOrder(true)} onCancel={() => setAskingWaits(false)} />}
      {step === "complete" && showingEBill && invoice && <EBillSheet orderId={order.id} seq={invoice.seq} onClose={() => setShowingEBill(false)} />}

      {approving && (
        <TipApprovalSheet
          tip={money(tip)}
          amount={money(plan.amount)}
          ceiling={ceiling}
          action={cash || waiting !== null ? "Approve and record" : "Approve"}
          // Cash, or a card already taken on the machine, goes with the
          // approval now. A card not yet taken carries it to Mark as paid:
          // the manager says yes before the machine is keyed, so the PIN and
          // the permission are checked now, a refusal said while nothing is
          // charged (ET-1, ADR-570); the server checks them again when the
          // payment is recorded.
          onSubmit={async (override) => {
            if (cash || waiting !== null) return send(override, true);
            await checkApproval("tip.approve", override);
            setApproval({ for: thisPayment, override });
            setError(null);
            setWaiting(Date.now());
          }}
          onClose={() => setApproving(false)}
        />
      )}

      {reprinting && invoice && (
        <ReprintSheet
          invoiceNo={invoice.invoice_no}
          onSubmit={(reason, approval) => ticket.reprint(invoice.seq, reason, approval)}
          onClose={() => setReprinting(false)}
        />
      )}

      <TicketPanels panel={panel} onPanel={setPanel} ticket={ticket} hasChoices={() => false} onModify={() => undefined} />
    </div>
  );
}
