// The waiter's bill (W5, Phase 19 Task 19c, ADR-489; before it T05), at
// "/pay/:id" for whoever works from the waiter's frame: on the left what was
// had and what it comes to; on the right how they are paying (Card, UPI,
// Cash, or Split, which opens a row for each share), the tip, the sum to key
// and a button that says what happened; once nothing is owed, Paid in full
// and Close table. Print bill, or Print receipt once there is an invoice, is
// in the head.
//
// The design has no "Complete split" step: the guests are counted and Collect
// is tapped. So an equal split stays the server's live answer until a payment
// begins, and is settled from then on: what is left would divide differently.
// By item and Custom are made on the split panel the payment screen has, which
// takes the screen while it is up.
//
// Print bill before payment prints "BILL - NOT A TAX INVOICE" with no number
// (ADR-434: the invoice is still numbered when it is paid, ADR-078); once it
// is paid, Print receipt takes its place, a copy with a manager's approval.
// Left out: a QR that answers, and the Wallet tile (BillCollect.tsx). The
// UPI step shows the venue's own code for the share at a tap (ADR-658).
//
// A tip over the venue's ceiling needs a manager, as on the payment screen
// (ADR-261): the payment button opens the approval, and the payment goes with
// it. When the server asks for one the tablet did not know was needed, the
// approval opens then.

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { ArrowLeftIcon, ArrowRightIcon, CircleCheckIcon, PrinterIcon } from "lucide-react";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { useEffect, useState } from "react";
import { ApiError } from "../../../shared/api";
import { Link } from "wouter";
import type { Money as Amount, OrderResponse, Override, PaymentMethod, SplitResponse, TenderRequest } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { reportRenderError } from "../../../shared/error-report";
import { Button, Money, keyAmount, keyedOf, unkeyed, useToast, type Keyed, type NumKey } from "../../../shared/ui";
import { exponentOf } from "../../../shared/money";
import { useVenue } from "../../../shared/use-venue";
import { wordsOf } from "../register/order-messages";
import { newKey } from "../register/ticket-key";
import { orderQueryKey, type Ticket } from "../register/use-ticket";
import { ReprintSheet } from "../tender/InvoicePanel";
import { maxWays, splitStale, type SplitDraft, type TillSplit } from "../tender/split-logic";
import { SplitPanel } from "../tender/SplitPanel";
import {
  afterFailure,
  approvalRefused,
  attemptKey,
  isOfferedTip,
  methodNames,
  planTender,
  quickTenders,
  tenderOutcome,
  tipApprovalAsked,
  stillWithKitchen,
  tipNote,
  type Attempt,
} from "../tender/tender-logic";
import { TipApprovalSheet } from "../tender/TipApprovalSheet";
import { loadUnsettled, unsettledHold, type Kept } from "../tender/unsettled-store";
import { closeBlock, eachShare, shareName, shareRows, splitIsShut, tablePays, type PaidShares } from "./bill-logic";
import { BillCollect, PayTiles } from "./BillCollect";
import { BuyerSheet } from "../register/BuyerSheet";
import { BillLines } from "./BillLines";
import { BillShares } from "./BillShares";
import { backFromOrder } from "./table-logic";
import { billBlock } from "../register/rail-logic";
import { waitsAtClose } from "../register/send-logic";
import { WaitsAtClose } from "../tender/WaitsAtClose";
import { usePrintBill } from "../register/use-print-bill";

interface WaiterBillProps {
  order: OrderResponse;
  ticket: Ticket;
  /** "Table T4", or how the order is served. */
  title: string;
  /** The table is closed: back to the tables, where it is cleared. */
  onClosed: () => void;
}

/** A split whose shares no longer move: one the split panel completed, or an equal one a payment began on. */
interface Settled {
  split: SplitResponse;
  amountsKeyed: number;
}

/**
 * A payment whose answer was lost: what it was, and the tenders on the order
 * before it, to tell it apart when the order is read again.
 */
interface Unsettled {
  before: readonly number[];
  body: TenderRequest;
  payer: number;
  from: string;
  /** Cash to hand back, or null for card and UPI. */
  change: number | null;
}

/** What is kept across a reload while a payment's answer is lost (ADR-368, ADR-376): the payment and the key that replays it. */
type Held = Kept<Unsettled, Attempt>;

function isHeld(value: unknown): value is Held {
  if (typeof value !== "object" || value === null) return false;
  const v = value as Partial<Held>;
  return typeof v.unsettled === "object" && v.unsettled !== null && Array.isArray(v.unsettled.before) && typeof v.unsettled.body === "object";
}

/** The most the keypad types for cash: ₹10 crore, far past any bill. */
const padCeiling = 1_000_000_000;

const nobodyPaid: PaidShares = new Map();

export function WaiterBill({ order, ticket, title, onClosed }: WaiterBillProps) {
  const store = useAuthStore();
  const toast = useToast();
  const bill = usePrintBill(ticket, (err: unknown) => toast(`Couldn't print the bill: ${wordsOf(err)}`, { tone: "warning" }));
  const currency = order.currency;
  const money = (minor: number): Amount => ({ minor, currency });
  const due = order.totals.balance_due.minor;
  const [draft, setDraft] = useState<SplitDraft>({ kind: "evenly", ways: 1, amounts: [], payers: {} });
  const [making, setMaking] = useState(false);
  // Split is chosen on its tile: the shares open above the payment.
  const [splitting, setSplitting] = useState(false);
  const [settled, setSettled] = useState<Settled | null>(null);
  const [paid, setPaid] = useState<PaidShares>(nobodyPaid);
  const [picked, setPicked] = useState<number | null>(null);
  const [method, setMethod] = useState<PaymentMethod>("upi");
  // Keyed as it is said (ADR-568): whole rupees, the point for paise.
  const exponent = exponentOf(currency);
  const [enteredKeyed, setEnteredKeyed] = useState<Keyed>(unkeyed);
  const [tipKeyed, setTipKeyed] = useState<Keyed>(unkeyed);
  const entered = enteredKeyed.minor;
  const tip = tipKeyed.minor;
  const setEntered = (minor: number) => setEnteredKeyed(keyedOf(minor, exponent));
  const setTip = (minor: number) => setTipKeyed(keyedOf(minor, exponent));
  const [reference, setReference] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // A payment that may have been recorded holds the share until the order
  // says, across a reload as well (ADR-376): what was held for this order
  // is taken up again and asked about below.
  const [held] = useState(() => loadUnsettled(order.id, isHeld));
  const [attempt, setAttempt] = useState<Attempt | null>(held?.attempt ?? null);
  const [unsettled, setUnsettled] = useState<Unsettled | null>(held?.unsettled ?? null);
  const { hold: holdUnsettled, release: releaseUnsettled } = unsettledHold<Unsettled, Attempt>(order.id, setUnsettled);
  // Checking from the start when a payment's answer was lost before a reload: the order is asked at once, below.
  const [checking, setChecking] = useState(() => held !== null);
  const [change, setChange] = useState<number | null>(null);
  const [reprinting, setReprinting] = useState(false);
  const [buying, setBuying] = useState(false);
  // The tip ceiling (ADR-261): null until the venue is read, and the server decides meanwhile.
  const venue = useVenue();
  const ceiling = venue?.tips_max_percent ?? null;
  // Which payment the server asked a manager for: it holds while the method, amount and tip do.
  const [asked, setAsked] = useState<string | null>(null);
  const [approving, setApproving] = useState(false);

  // The equal split, asked again whenever the guests or the order move, as the
  // split panel asks. The last answer stays up, dimmed, while the next comes.
  const request = { kind: "evenly" as const, ways: draft.ways };
  const live = useQuery({
    queryKey: [...orderQueryKey(order.id), "split", order.last_seq, request],
    queryFn: ({ signal }) => store.api.post<SplitResponse>(`/api/v1/orders/${encodeURIComponent(order.id)}/split`, request, { signal }),
    enabled: due > 0 && !settled && !making,
    staleTime: Infinity,
    retry: false,
    placeholderData: keepPreviousData,
  });
  const settling = !settled && (live.isPlaceholderData || live.isFetching);
  const split = settled?.split ?? (due > 0 ? live.data : undefined);
  const amountsKeyed = settled?.amountsKeyed ?? 0;
  const stale = settled !== null && due > 0 && splitStale(settled.split, new Set(paid.keys()), due);
  const collecting = split && !stale && due > 0 ? tablePays(split, paid, picked) : null;
  const share = split?.shares.find((s) => s.payer === collecting);
  const target = share?.amount.minor ?? 0;
  const cash = method === "cash";
  const plan = planTender({ method, entered: cash ? entered : target, tip, due: target, whole: true });
  const thisPayment = `${method}:${plan.amount}:${tip}`;
  const note = plan.problem === null ? (tipNote(tip, plan.amount, ceiling) ?? (asked === thisPayment ? "Needs a manager" : null)) : null;
  const invoice = order.invoices.at(-1);
  const block = closeBlock(order);
  // While money is owed the rows say why the table stays open; any other reason is said.
  const closeNote = due > 0 ? null : block;

  /** A new payment: nothing keyed for the last one carries over. */
  const fresh = () => {
    setEntered(0);
    setTip(0);
    setReference("");
    setAttempt(null);
    setError(null);
  };

  const letGo = () => {
    setSettled(null);
    setPaid(nobodyPaid);
    setPicked(null);
    setDraft({ ...draft, kind: "evenly" });
    fresh();
  };

  /** A payment the server has: its share is paid and the next is collected. */
  const recorded = (u: Unsettled) => {
    setPaid((p) => new Map(p).set(u.payer, u.body.method));
    setPicked(null);
    setChange(u.change);
    releaseUnsettled();
    setAsked(null);
    fresh();
    toast(`${methodNames[u.body.method]} payment recorded · ${u.from}`);
  };

  /** Reads the order to see whether a payment whose answer was lost is on it. */
  const ask = (u: Unsettled): Promise<void> =>
    ticket
      .reread()
      .then(
        (read) => {
          // Not there: the failure stands, and another method may be tried.
          if (tenderOutcome(u.before, u.body, read) === "recorded") recorded(u);
          else releaseUnsettled();
        },
        () => {
          // Still not reached: the share says so and offers Check again.
        },
      )
      // A throw in the answer's handling is a bug: told to the server, not dropped.
      .catch((err: unknown) => reportRenderError("pay", err, null))
      .finally(() => setChecking(false));

  /** Check again: the same question, said to be under way. */
  const check = (u: Unsettled) => {
    setChecking(true);
    return ask(u);
  };

  // Taken up from before a reload: the order is asked at once, already checking.
  useEffect(() => {
    if (held) void ask(held.unsettled);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, as the screen appears
  }, []);

  /**
   * Sends the payment, with a manager's approval for its tip when one was
   * given. A refusal of the approval itself rejects, for the approval sheet
   * to say; anything else is said on the share, as always.
   */

  const send = async (override: Override | null = null) => {
    if (!split || collecting === null || plan.problem || busy || unsettled) return;
    const ref = reference.trim();
    const body: TenderRequest = {
      method,
      amount: money(plan.amount),
      tip: money(tip),
      // The notes handed over, for the receipt's change (ADR-624).
      ...(plan.received > 0 ? { received: money(plan.received) } : {}),
      ...(!cash && ref ? { reference: ref } : {}),
      ...(override ?? {}),
    };
    const next = attemptKey(attempt, body, () => newKey());
    const from = shareName(split.kind, collecting, amountsKeyed, split.shares.length);
    const sent: Unsettled = { before: order.tenders.map((t) => t.id), body, payer: collecting, from, change: cash ? plan.change : null };
    setAttempt(next);
    setBusy(true);
    setError(null);
    // Settled before the money goes, and it stays so if the answer is lost: a
    // payment recorded unseen must not have its share divided again.
    if (!settled) setSettled({ split, amountsKeyed: 0 });
    try {
      await ticket.tender(body, next.key);
      recorded(sent);
    } catch (err) {
      // A refusal lets the attempt go; one that may have been recorded keeps
      // its key, method and amount until the order is read again.
      const kept = afterFailure(next, err);
      setAttempt(kept);
      if (override && approvalRefused(err)) throw err;
      setError(wordsOf(err));
      if (tipApprovalAsked(err)) {
        // The tablet did not know this tip needed a manager: it does now.
        setAsked(thisPayment);
        setApproving(true);
      }
      if (kept) {
        holdUnsettled(sent, kept);
        void check(sent);
      }
    } finally {
      setBusy(false);
    }
  };

  // A dish on the bill waiting for a course nobody fired: Close table asks first (TILL-52, ADR-533).
  const waits = waitsAtClose(order);
  const [askingWaits, setAskingWaits] = useState(false);

  const close = (send = false) => {
    if (!send && waits.length > 0) {
      setAskingWaits(true);
      return;
    }
    setAskingWaits(false);
    setBusy(true);
    setError(null);
    // What the kitchen has not made yet, read before the close lets the order go (ET-23, ADR-669).
    const still = stillWithKitchen(order);
    ticket
      .close(send)
      .then(() => {
        if (still) toast(`${title} closed. ${still}`, { tone: "warning" });
        else toast(`${title} closed`);
        onClosed();
      })
      .catch((err: unknown) => {
        // A dish waiting that this screen had not seen (another device): the same question, not the server's sentence.
        if (err instanceof ApiError && err.code === "lines_waiting") setAskingWaits(true);
        else setError(wordsOf(err));
        setBusy(false);
      });
  };

  const openPanel = (kind: TillSplit) => {
    if (kind === "evenly") return;
    setDraft({ ...draft, kind, ways: Math.max(2, Math.min(draft.ways, kind === "item" ? maxWays - 1 : maxWays)) });
    setMaking(true);
  };

  if (making) {
    return (
      // The split draws its own sides and its foot along the bottom, as on the till.
      <div className="flex min-w-0 flex-1 flex-col pt-4">
        <SplitPanel
          order={order}
          title={title}
          draft={draft}
          onDraft={setDraft}
          backDisabled={busy}
          backLabel="Back to the bill"
          onUse={(made, keyed) => {
            setSettled({ split: made, amountsKeyed: keyed });
            setPaid(nobodyPaid);
            setPicked(null);
            setMaking(false);
            fresh();
          }}
          onBack={() => {
            setDraft({ ...draft, kind: "evenly" });
            setMaking(false);
          }}
        />
      </div>
    );
  }

  const back = backFromOrder(order);
  const each = split && (settled?.split.kind ?? "evenly") === "evenly" ? eachShare(split) : null;
  const methods = [...new Set(order.tenders.filter((t) => t.status !== "voided").map((t) => methodNames[t.method]))].join(" + ");
  // The shares show while Split is chosen, while guests are counted, and once a split is settled.
  const showSplit = splitting || draft.ways > 1 || (settled !== null && settled.split.shares.length > 1);
  const from = share && split && split.shares.length > 1 ? shareName(split.kind, share.payer, amountsKeyed, split.shares.length) : null;
  const toggleSplit = () => {
    // Off is the whole bill again; on starts at two guests. A whole bill
    // settled for a payment the server refused is let go first (splitIsShut).
    letGo();
    setSplitting(!showSplit);
    setDraft({ ...draft, kind: "evenly", ways: showSplit ? 1 : Math.max(2, draft.ways) });
  };

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3 px-5 py-4 short:py-3">
      <header className="flex flex-wrap items-center gap-3">
        {unsettled ? (
          // Held while a payment's answer is out: leaving would lose the
          // question, and the next payment would be a second one.
          <span role="link" aria-disabled="true" className={cx(buttonClass("secondary", "tap"), "opacity-40")}>
            <ArrowLeftIcon aria-hidden="true" size={18} className="shrink-0" />
            <span className="sr-only">Back to </span>
            {order.table_id ? title : "Tables"}
          </span>
        ) : (
          <Link href={back.href} className={buttonClass("secondary", "tap")}>
            <ArrowLeftIcon aria-hidden="true" size={18} className="shrink-0" />
            <span className="sr-only">Back to </span>
            {order.table_id ? title : "Tables"}
          </Link>
        )}
        <h1 className="font-title text-title leading-tight">The bill</h1>
        <div className="ml-auto">
          {invoice ? (
            <Button disabled={busy} onClick={() => setReprinting(true)}>
              <PrinterIcon aria-hidden="true" size={18} className="shrink-0" />
              Print receipt
            </Button>
          ) : (
            <Button disabled={busy || billBlock(order, ticket.pending.length, bill.printing) !== null} onClick={bill.print}>
              <PrinterIcon aria-hidden="true" size={18} className="shrink-0" />
              Print the bill
            </Button>
          )}
        </div>
      </header>

      <div className="flex min-h-0 flex-1 gap-4">
        <BillLines
          order={order}
          collect={due > 0 && share ? share.amount : null}
          tip={money(due > 0 ? tip : 0)}
          from={from}
          working={settling}
          busy={busy || unsettled !== null}
          onBuyer={() => setBuying(true)}
        />

        <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-y-auto">
          {due > 0 && (
            <>
              <PayTiles
                method={method}
                splitting={showSplit}
                splitShut={splitIsShut(settled?.split.shares.length ?? null, order.totals.net_paid.minor)}
                disabled={busy || unsettled !== null}
                onMethod={(next) => {
                  setMethod(next);
                  fresh();
                }}
                onSplit={toggleSplit}
              />
              {showSplit && (
                <BillShares
                  kind={settled?.split.kind ?? "evenly"}
                  fixed={settled !== null}
                  partPaid={order.totals.net_paid.minor !== 0}
                  ways={settled ? settled.split.shares.length : draft.ways}
                  rows={split ? shareRows(split, amountsKeyed, paid, collecting) : []}
                  each={each !== null ? money(each) : null}
                  settling={settling}
                  disabled={busy || unsettled !== null}
                  onWays={(ways) => {
                    setDraft({ ...draft, ways });
                    setPicked(null);
                    fresh();
                  }}
                  onMode={openPanel}
                  onChange={letGo}
                  onCollect={(payer) => {
                    setPicked(payer);
                    fresh();
                  }}
                />
              )}
              {!split && (
                <p role={live.isError ? "alert" : undefined} className={live.isError ? "text-base text-danger" : "text-base text-fg-muted"}>
                  {live.isError ? wordsOf(live.error) : "Working it out"}
                </p>
              )}
              {stale && (
                <div role="alert" className="rounded-card bg-danger-tint p-4 text-base text-danger">
                  <p>The bill changed after it was split, or money was taken elsewhere. Split what is left again.</p>
                  <Button disabled={busy || unsettled !== null} onClick={letGo} className="mt-3">
                    Split it again
                  </Button>
                </div>
              )}
              {change !== null && change > 0 && (
                <p
                  aria-live="polite"
                  className="flex items-baseline justify-between gap-3 rounded-card border border-chip-success-border bg-chip-success-bg px-4 py-3 text-base text-chip-success-fg"
                >
                  Change to return from the last payment
                  <Money amount={money(change)} variant="heading" />
                </p>
              )}
              {share && split && (
                <BillCollect
                  // A new method starts with nothing keyed and the keypad put away.
                  key={method}
                  orderId={order.id}
                  venueUpiCode={venue?.upi_code}
                  from={from}
                  target={share.amount}
                  method={method}
                  entered={entered}
                  enteredTyped={enteredKeyed.decimals}
                  tip={tip}
                  tipTyped={tipKeyed.decimals}
                  reference={reference}
                  plan={plan}
                  note={note}
                  // The tip comes out of the cash: "exact" is the share and the tip.
                  quick={cash ? quickTenders(target + tip, currency) : []}
                  busy={busy || settling}
                  error={error}
                  uncertain={unsettled !== null}
                  checking={checking}
                  onCheck={() => {
                    if (unsettled) void check(unsettled);
                  }}
                  onEntered={(minor) => {
                    setEntered(minor);
                    setError(null);
                  }}
                  onKey={(k: NumKey) => {
                    setEnteredKeyed((e) => keyAmount(e, k, padCeiling, exponent));
                    setError(null);
                  }}
                  onTip={(minor) => {
                    setTip(minor);
                    setError(null);
                  }}
                  onTipKey={(k: NumKey) => {
                    // A key typed onto one of the offered tips starts afresh, as on the payment screen.
                    setTipKeyed((t) => keyAmount(isOfferedTip(t.minor, target, currency) ? unkeyed : t, k, padCeiling, exponent));
                    setError(null);
                  }}
                  onReference={setReference}
                  // A tip over the ceiling is approved first, and the payment goes with it.
                  onSend={() => (note !== null ? setApproving(true) : void send())}
                />
              )}
            </>
          )}

          {due <= 0 && (
            <section
              aria-live="polite"
              className="flex flex-1 flex-col items-center justify-center gap-3 rounded-card border border-line bg-raised p-6 text-center shadow-card"
            >
              {/* The tick stands bare, in the good news green: no icon in a circle (tokens.md). */}
              <CircleCheckIcon aria-hidden="true" size={40} className="text-success" />
              <h2 className="font-title text-title">Paid in full</h2>
              <p className="text-base text-fg-2">{[methods, invoice ? `Invoice ${invoice.invoice_no}` : null].filter(Boolean).join(" · ")}</p>
              {order.totals.tips.minor > 0 && (
                <p className="text-sm text-fg-3">
                  Tips, apart from the bill <Money amount={order.totals.tips} />
                </p>
              )}
              {change !== null && change > 0 && (
                <div className="rounded-card border border-chip-success-border bg-chip-success-bg px-6 py-4 text-chip-success-fg">
                  <p className="text-base">Change to return</p>
                  <Money amount={money(change)} variant="total" className="leading-tight" />
                </div>
              )}
              <p className="text-sm text-fg-3">The receipt went to the print queue with the payment.</p>
              {error && (
                <p role="alert" className="text-base text-danger">
                  {error}
                </p>
              )}
              <Button
                variant="primary"
                size="charge"
                disabled={busy || block !== null}
                onClick={() => close()}
                aria-describedby={closeNote ? "close-note" : undefined}
                className="mt-2 w-full max-w-sm"
              >
                {busy && block === null ? "Closing" : order.table_id ? "Close table" : "Close order"}
                <ArrowRightIcon aria-hidden="true" size={19} />
              </Button>
              {closeNote && (
                <p id="close-note" className="text-sm text-fg-3">
                  {closeNote}
                </p>
              )}
            </section>
          )}
        </div>
      </div>

      {approving && (
        <TipApprovalSheet
          tip={money(tip)}
          amount={money(plan.amount)}
          ceiling={ceiling}
          action="Approve and record"
          onSubmit={(override) => send(override)}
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
      {buying && <BuyerSheet order={order} onSave={ticket.setBuyer} onRemove={ticket.clearBuyer} onClose={() => setBuying(false)} />}
      {askingWaits && <WaitsAtClose lines={waits} onSend={() => close(true)} onCancel={() => setAskingWaits(false)} />}
    </div>
  );
}
