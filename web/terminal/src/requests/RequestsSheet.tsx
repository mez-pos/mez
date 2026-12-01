// Guests' requests (docs/design/screens/terminal-requests.md): each order a
// phone placed at a table nobody has seated, or from a phone asking to join a
// table's open bill (ADR-262), oldest first, with what it asks for and how
// long it has waited, and Accept or Decline. What the guest wrote for the
// kitchen is read here before it is accepted (ADR-600).

import { StickyNoteIcon } from "lucide-react";
import { useEffect, useState } from "react";
import type { ChargeResolution, GuestRequestResponse, LiveTableResponse, PaidNoticeResponse, UnappliedChargeResponse } from "../../../shared/api-types";
import { Button, EmptyState, InboxIcon, Money, Qty, Sheet, useToast } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { useClock } from "../../../shared/use-clock";
import {
  ARMED_MS,
  choicesOf,
  acceptBody,
  billOptions,
  coversToAsk,
  dishCount,
  dishesText,
  gatewayName,
  methodWord,
  owesOtherwise,
  placeAtTable,
  requestHeading,
  saidAgo,
  waited,
} from "./request-logic";
import type { GuestRequests } from "./use-guest-requests";

interface RequestsSheetProps {
  guests: GuestRequests;
  /** The floor's tables: a request that opens one asks how many, from its seats (EC-11). */
  tables: readonly LiveTableResponse[];
  onClose: () => void;
  /** On to the payment screen of the ticket a notice is about. */
  onTakePayment: (orderId: string) => void;
}

export function RequestsSheet({ guests, tables, onClose, onTakePayment }: RequestsSheetProps) {
  // "4 min" moves on while the sheet is open.
  const now = useClock(15_000);
  // Once its last request or notice is answered the sheet closes, and a toast
  // says what was done: an empty sheet left over the till said nothing
  // (TILL-17, ADR-394). One that opened empty stays, to say so.
  const waiting = guests.requests.length + guests.paid.length + guests.unapplied.length;
  const [hadAny, setHadAny] = useState(waiting > 0);
  if (waiting > 0 && !hadAny) setHadAny(true);
  useEffect(() => {
    if (guests.loaded && hadAny && waiting === 0) onClose();
  }, [guests.loaded, hadAny, waiting, onClose]);

  return (
    <Sheet open onClose={onClose} title="From the tables">
      <div className="px-6 py-4">
        {!guests.loaded && !guests.error && <p className="text-base text-fg-muted">Loading the requests</p>}
        {guests.error && (
          <p role="alert" className="text-base text-danger">
            {guests.error}
          </p>
        )}
        {guests.loaded && guests.requests.length === 0 && guests.paid.length === 0 && guests.unapplied.length === 0 && (
          <EmptyState icon={<InboxIcon />} line="No table is waiting to order from a phone, and none says it has paid." />
        )}
        {guests.unapplied.length > 0 && (
          <section aria-label="Paid online, and on no bill" className="mb-5 rounded-card border border-danger bg-danger-tint p-4">
            <h3 className="text-meta font-bold uppercase text-danger">Paid online, and on no bill</h3>
            <p className="mt-1 text-sm text-fg">
              A guest's money was taken and the bill could not take it. Refund it at the payment provider, or record it on a bill by hand. Then say which, here.
            </p>
            <ol>
              {guests.unapplied.map((charge) => (
                <UnappliedRow key={charge.id} charge={charge} now={now} guests={guests} />
              ))}
            </ol>
          </section>
        )}
        {guests.paid.length > 0 && (
          <section aria-label="Say they have paid">
            <h3 className="text-meta font-bold uppercase text-fg-faint">Say they have paid</h3>
            <p className="mt-1 text-sm text-fg-muted">Nothing is paid until you record it. Check the venue's phone for the payment first.</p>
            <ol>
              {guests.paid.map((notice) => (
                <PaidRow key={notice.id} notice={notice} now={now} guests={guests} onTakePayment={onTakePayment} />
              ))}
            </ol>
          </section>
        )}
        {guests.paid.length + guests.unapplied.length > 0 && guests.requests.length > 0 && (
          <h3 className="mt-5 text-meta font-bold uppercase text-fg-faint">Want to order</h3>
        )}
        <ol>
          {guests.requests.map((request) => (
            <RequestRow key={request.id} request={request} now={now} guests={guests} tables={tables} place={placeAtTable(guests.requests, request)} />
          ))}
        </ol>
      </div>
    </Sheet>
  );
}

interface RequestRowProps {
  request: GuestRequestResponse;
  now: number;
  guests: GuestRequests;
  tables: readonly LiveTableResponse[];
  /** Where it stands among the requests waiting at its table (ET-23). */
  place: { at: number; count: number };
}

function RequestRow({ request, now, guests, tables, place }: RequestRowProps) {
  const toast = useToast();
  // A request that opens the table's ticket asks how many are sitting down:
  // guests are counted as the ticket opens, and nothing counts them after (EC-11).
  // What staff set is kept; until they set it the count follows the request
  // as it is now, so a floor read late or a row that turns to opening the
  // table never sends a stale count, or none.
  // Which bill it goes on, at a table with bills open (ADR-727, 2): the one
  // chosen first is today's, or a new bill where every bill is an earlier
  // day's. What staff pick is kept while it is still offered.
  const offered = billOptions(request, tables);
  const [picked, setPicked] = useState<string | null>(null);
  const pick = offered?.options.find((o) => o.key === (picked ?? offered.initial));
  // Picked and gone (closed, moved): nothing is chosen in its place, least of all another party's bill.
  const lostPick = offered !== null && picked !== null && pick === undefined;
  const asked = coversToAsk(request, tables, pick?.choice.kind === "new");
  const [chosen, setChosen] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Decline tells a guest no, so it is asked twice, on the button.
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const t = setTimeout(() => setArmed(false), ARMED_MS);
    return () => clearTimeout(t);
  }, [armed]);

  const heading = requestHeading(request, place, offered?.options.some((o) => o.choice.kind === "new") ?? true);
  // A toast names the table, not its place among the waiting: "Table T6: declined." (ADR-669).
  const said = requestHeading(request).title;
  const act = (answer: () => Promise<unknown>, done: string) => {
    setBusy(true);
    setError(null);
    answer()
      .then(() => toast(done, { tone: "success" }))
      .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
      .finally(() => setBusy(false));
  };

  return (
    <li className="border-b border-line-soft py-4">
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-title tracking-title text-xl text-fg-heading">{heading.title}</p>
        <p className="text-sm text-fg-muted">
          Waiting <span className="tabular-nums">{waited(request.placed_at, now)}</span>
        </p>
      </div>
      {heading.note && (
        // A bill left open on an earlier day is said in the request's own tone, and firmly (ADR-727).
        <p className={heading.caution ? "mt-1 text-sm font-semibold text-warning" : "mt-1 text-sm text-fg-2"}>{heading.note}</p>
      )}
      <ul className="mt-2">
        {request.lines.map((line, i) => (
          <li key={i} className="flex items-start justify-between gap-3 py-1 text-base">
            <span className="min-w-0">
              <span className="tabular-nums">{line.qty}</span> × {line.name}
              {choicesOf(line) && <span className="block text-sm text-fg-muted">{choicesOf(line)}</span>}
              {line.note && <span className="block text-sm text-fg-2">Note: {line.note}</span>}
            </span>
            <Money amount={line.total} className="shrink-0" />
          </li>
        ))}
      </ul>
      {/* The order's note as the table's view has it (TableOrderView): a box the eye stops at. */}
      {request.note && (
        <p className="my-2 flex items-start gap-2 rounded-card bg-highlight-tint px-3 py-2 text-sm text-fg">
          <StickyNoteIcon aria-hidden="true" size={15} className="mt-0.5 shrink-0" />
          <span>
            <span className="sr-only">Note for the order: </span>
            {request.note}
          </span>
        </p>
      )}
      <div className="mt-2 flex items-baseline justify-between gap-3 text-base font-semibold">
        <span>{dishesText(dishCount(request), guests.taxAdded)}</span>
        <Money amount={request.subtotal} />
      </div>
      {offered && (
        <div role="radiogroup" {...radioGroup} aria-label={`Which bill, Table ${request.table_name}`} className="mt-3 flex flex-wrap gap-tap-gap">
          {offered.options.map((o) => (
            <button
              key={o.key}
              type="button"
              role="radio"
              aria-checked={pick?.key === o.key}
              disabled={busy}
              onClick={() => {
                setPicked(o.key);
                setError(null);
              }}
              className={cx(
                "min-h-tap rounded border px-4 py-2 text-base",
                focusButton,
                pick?.key === o.key ? "border-accent bg-selected font-semibold text-accent-text" : "border-line-strong bg-raised text-fg",
              )}
            >
              {o.label}
            </button>
          ))}
        </div>
      )}
      {lostPick && (
        <p role="status" className="mt-2 text-sm font-semibold text-warning">
          The bill you picked is not open at the table any more. Choose again.
        </p>
      )}
      {asked !== null && (
        <div className="mt-3 flex items-center justify-between gap-4">
          <span className="text-base font-semibold">How many are sitting down?</span>
          <Qty value={chosen ?? asked} onChange={setChosen} label="Guests" bounds={{ min: 1, max: 99 }} disabled={busy} />
        </div>
      )}
      <div className="mt-3 flex gap-tap-gap">
        <Button
          variant="primary"
          disabled={busy || lostPick}
          onClick={() =>
            act(() => guests.accept(request.id, acceptBody(pick?.choice ?? null, asked === null ? null : (chosen ?? asked))), `${said}: sent to the kitchen.`)
          }
        >
          Accept and send
        </Button>
        <Button variant="ghost" disabled={busy} onClick={() => (armed ? act(() => guests.decline(request.id), `${said}: declined.`) : setArmed(true))}>
          {armed ? "Tap again to decline" : "Decline"}
        </Button>
      </div>
      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </li>
  );
}

interface PaidRowProps {
  notice: PaidNoticeResponse;
  now: number;
  guests: GuestRequests;
  onTakePayment: (orderId: string) => void;
}

/**
 * A table whose guest says they have paid by UPI (ADR-218). It is a message:
 * Take payment leads to the ticket, where the payment is recorded as any
 * other, and No payment found puts the message away and changes nothing.
 */
function PaidRow({ notice, now, guests, onTakePayment }: PaidRowProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Putting it away tells nobody the guest was wrong, but it does stop the
  // terminal saying so: asked twice, on the button.
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const t = setTimeout(() => setArmed(false), ARMED_MS);
    return () => clearTimeout(t);
  }, [armed]);

  const putAway = () => {
    setBusy(true);
    setError(null);
    guests
      .seen(notice.id)
      .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
      .finally(() => setBusy(false));
  };

  return (
    <li className="border-b border-line-soft py-4">
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-title tracking-title text-xl text-fg-heading">Table {notice.table_name}</p>
        <p className="text-sm tabular-nums text-fg-muted">{saidAgo(notice.told_at, now)}</p>
      </div>
      <div className="mt-2 flex items-baseline justify-between gap-3 text-base font-semibold">
        <span>Says paid by UPI</span>
        <Money amount={notice.amount} />
      </div>
      {owesOtherwise(notice) && (
        <div className="mt-1 flex items-baseline justify-between gap-3 text-base text-highlight-text">
          <span>The table owes now</span>
          <Money amount={notice.due} />
        </div>
      )}
      <div className="mt-3 flex gap-tap-gap">
        <Button variant="primary" disabled={busy} onClick={() => onTakePayment(notice.order_id)}>
          Take payment
        </Button>
        <Button variant="ghost" disabled={busy} onClick={() => (armed ? putAway() : setArmed(true))}>
          {armed ? "Tap again: no payment" : "No payment found"}
        </Button>
      </div>
      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </li>
  );
}

/**
 * Money a payment gateway took that no bill could (ADR-223). Nothing here
 * moves it: the refund is made at the provider, and a payment kept is
 * recorded on a bill as any other. These two buttons only say which was
 * done, by whom, so it stops being in front of everyone.
 */
function UnappliedRow({ charge, now, guests }: { charge: UnappliedChargeResponse; now: number; guests: GuestRequests }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Either answer takes it off every terminal for good: asked twice.
  const [armed, setArmed] = useState<ChargeResolution | null>(null);
  useEffect(() => {
    if (armed === null) return;
    const t = setTimeout(() => setArmed(null), ARMED_MS);
    return () => clearTimeout(t);
  }, [armed]);

  const say = (how: ChargeResolution) => {
    if (armed !== how) {
      setArmed(how);
      return;
    }
    setBusy(true);
    setError(null);
    guests
      .resolve(charge.id, how)
      .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
      .finally(() => setBusy(false));
  };

  return (
    <li className="border-b border-danger/30 py-3 last:border-b-0">
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-title tracking-title text-xl text-fg-heading">Table {charge.table_name}</p>
        <p className="text-sm tabular-nums text-fg-2">{saidAgo(charge.at, now).replace(/^Said /, "")}</p>
      </div>
      <div className="mt-1 flex items-baseline justify-between gap-3 text-base font-semibold">
        <span>Paid by {methodWord(charge.method)}</span>
        <Money amount={charge.amount} />
      </div>
      <p className="mt-1 text-base text-fg">{charge.problem}</p>
      <p className="mt-1 text-sm text-fg-2">
        {gatewayName(charge.gateway)} payment <span className="break-all">{charge.reference || charge.gateway_id}</span>
      </p>
      <div className="mt-3 flex flex-wrap gap-tap-gap">
        <Button disabled={busy} onClick={() => say("refunded")}>
          {armed === "refunded" ? "Tap again: refunded" : "I refunded it"}
        </Button>
        <Button disabled={busy} onClick={() => say("recorded")}>
          {armed === "recorded" ? "Tap again: recorded" : "I recorded it on a bill"}
        </Button>
      </div>
      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </li>
  );
}
