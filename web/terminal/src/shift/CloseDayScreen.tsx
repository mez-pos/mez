// Close the day (D23, T16, T17): two steps on this screen. Count the drawer,
// blind; then the cash reconciliation, the note when one is owed, the closing
// stock, and close. The strip over them names a third, the Z-report, which the
// close issues and is the screen after this one, with its slip.
//
// The design shows the expected figure above the count. Here the count is
// blind (ADR-093): the expected figure is never on this screen until the
// server's answer to the count brings it, so step one has no figure to copy.
// Its slip of the Z-report is not drawn beside the steps: there is no report
// until the shift is closed.
//
// The count holds every till at the close, so step one says first what is
// still open, with the way to it, and the confirm says it again (TBS-2).
// Open orders are not closed with the shift: they carry into the next one,
// and the Z-report says how many (ADR-384). Close the day asks once more,
// naming every place still open with its joined tables and every table paid
// and not closed (Phase 20 Task 45a, ADR-662), and the reconcile card lays
// out how the expected figure was reached.

import { LockIcon, TriangleAlertIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { ShiftResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";
import { Button, Card, Confirm, Money, useToast } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useVenueClock } from "../../../shared/use-venue";
import { useQuietHold } from "../shell/quiet";
import { dayText, venueTime } from "../../../shared/venue-clock";
import { useDayOrders } from "../bills/use-bills";
import { useLiveFloor } from "../floor/use-live-floor";
import { closeQuestion, partLines } from "./close-question-logic";
import { BackupCloseNote } from "./BackupCloseNote";
import { CloseSteps } from "./CloseSteps";
import { ClosingStock } from "./ClosingStock";
import { stockCountOwed } from "./closing-stock-logic";
import { DrawerCounter, emptyCount, type Counted } from "./DrawerCounter";
import { carryWords, openOrders } from "./open-orders-logic";
import { OpenOrdersNote } from "./OpenOrdersNote";
import { useClosingStock } from "./use-closing-stock";
import { countRequest, facesFor, maxReason, reasonOwed, toleranceText, varianceWords } from "./shift-logic";
import type { ShiftCommands } from "./use-shift";
import { fieldClass } from "../../../shared/ui/field";

interface CloseDayScreenProps {
  shift: ShiftResponse;
  currency: string;
  commands: ShiftCommands;
  /** Back to selling: offered only before the count, after which the drawer is shut. */
  onBack: () => void;
  /** The floor's names for its tables, to say where the open orders are. */
  names: ReadonlyMap<number, string>;
  /** To the Orders screen on its Open tab: offered, like Back, only before the count. */
  onSeeOpenOrders: () => void;
  /** Told the number of the Z-report the close issued. */
  onClosed: (zReport: number) => void;
}

export function CloseDayScreen({ shift, currency, commands, onBack, names, onSeeOpenOrders, onClosed }: CloseDayScreenProps) {
  const [counted, setCounted] = useState<Counted>(emptyCount);
  const [confirming, setConfirming] = useState(false);
  // The last question before the close (ADR-662).
  const [closing, setClosing] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const toast = useToast();
  // Counting the drawer leaves the screen untouched for minutes: no update
  // of the tablet app meanwhile (ADR-422).
  useQuietHold(true);
  const stock = useClosingStock(shift.id);
  const { timezone } = useVenueClock();
  // The venue's day and clock, not the tablet's, and no internal id (TBS-17, ADR-385).
  const tradingDay = dayText(shift.trading_day);
  const opened = venueTime(shift.opened_at, timezone);
  const day = useDayOrders();
  const open = day.data ? openOrders(day.data.orders) : null;
  const carry = carryWords(open ? open.length : null);
  // The floor, for the tables joined to a party: read with the question, as the Tables screen reads it.
  const floor = useLiveFloor();
  const question = closeQuestion(day.data?.orders ?? [], floor.data?.tables ?? [], names);

  const run = async (what: () => Promise<unknown>, done?: string) => {
    setBusy(true);
    setError(null);
    try {
      await what();
      if (done) toast(done, { tone: "success" });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const request = countRequest(currency, counted.tally, counted.typed.minor);
  const rec = shift.reconciliation;
  // Step two comes in at the top, its title whole and the focus on it: the
  // count left the screen scrolled down to Submit count (ET-22).
  const scroller = useRef<HTMLElement>(null);
  const title = useRef<HTMLHeadingElement>(null);
  const checking = rec !== undefined;
  useEffect(() => {
    if (!checking) return;
    scroller.current?.scrollTo({ top: 0 });
    title.current?.focus({ preventScroll: true });
  }, [checking]);
  const blocked = rec ? reasonOwed(rec, shift.reason !== undefined) !== null || stockCountOwed(stock.sheet.data) : false;

  return (
    <div className="flex min-w-0 flex-1">
      {/* The scroll keeps clear of the sticky foot: a row the counter scrolls into sight
          lands above Submit count, not under it (TBS-15). */}
      <section ref={scroller} aria-label="Close the day" className="flex min-w-0 flex-1 scroll-pb-28 justify-center overflow-y-auto px-6 py-6 short:py-4">
        <div className={cx("flex w-full flex-col gap-5 short:gap-3", rec ? "max-w-2xl" : "max-w-3xl")}>
          <header>
            <CloseSteps at={rec ? 1 : 0} />
            {/* Each step titled by what it does (T16, T17); the steps above say it is the close. */}
            <h1 ref={title} tabIndex={-1} className="mt-4 text-title leading-tight font-title outline-none short:mt-3">
              {rec ? "Check and close" : "Count the drawer"}
            </h1>
            {/* The rail beside the steps holds the shift's facts; without room for it they are said here. */}
            <p className="mt-1 text-sm text-fg-3 lg:hidden">
              {tradingDay} · Opened {opened}
            </p>
            <p className="mt-1 text-base text-fg-2">
              {rec
                ? "Check the drawer against what was expected, then close. The Z-report follows."
                : "What the drawer should hold stays hidden until the count is in, so the count is honest."}
            </p>
          </header>

          {!rec && <OpenOrdersNote open={open} failed={day.isError} names={names} onSee={onSeeOpenOrders} />}
          {/* Named once, on the step where the day is closed, while no backup holds it (ADR-557 point 4). */}
          {rec && <BackupCloseNote />}

          {rec ? (
            <>
              <Reconciliation shift={shift} busy={busy} onExplain={(reason) => void run(() => commands.explain(shift.id, reason))} />
              {stock.sheet.data && <ClosingStock sheet={stock.sheet.data} onRecord={stock.record} />}
            </>
          ) : (
            <DrawerCounter label="Drawer count" currency={currency} value={counted} onChange={setCounted} disabled={busy} totalBeside />
          )}

          {/* Kept in sight under a long closing count: the way on, and what went wrong, stay at the foot. */}
          <div className="sticky bottom-0 -mx-1 flex flex-col gap-2 bg-canvas px-1 pb-1 pt-3">
            {error && (
              <p role="alert" className="text-base text-danger">
                {error}
              </p>
            )}
            <div className="flex flex-wrap gap-3">
              {rec ? (
                <Button variant="primary" size="charge" className="flex-1" disabled={busy || blocked} onClick={() => setClosing(true)}>
                  <LockIcon aria-hidden="true" size={19} />
                  Close the day
                </Button>
              ) : (
                <>
                  <Button size="charge" disabled={busy} onClick={onBack}>
                    Back to the order screen
                  </Button>
                  <Button variant="primary" size="charge" className="flex-1" disabled={busy} onClick={() => setConfirming(true)}>
                    Submit count
                  </Button>
                </>
              )}
            </div>
          </div>
        </div>
      </section>

      <aside aria-label="The shift" className="hidden w-rail shrink-0 flex-col gap-4 border-l border-line bg-chrome p-5 lg:flex">
        <p className="text-meta font-semibold text-fg-3 uppercase">The shift</p>
        <dl className="grid gap-3 text-base">
          <Fact label="Trading day" value={tradingDay} />
          <Fact label="Opened" value={opened} />
          <div className="flex items-baseline justify-between gap-3">
            <dt className="text-fg-2">Opening float</dt>
            <dd>
              <Money amount={shift.float} />
            </dd>
          </div>
          {!rec && (
            <div className="flex items-baseline justify-between gap-3 border-t border-line pt-3">
              <dt className="text-lg font-semibold">Counted so far</dt>
              <dd>
                {/* A typed total as it is keyed; with a table of notes nothing is typed there. */}
                <Money amount={request.total} typed={facesFor(currency).length > 0 ? null : counted.typed.decimals} variant="total" />
              </dd>
            </div>
          )}
        </dl>
      </aside>

      <Confirm
        open={confirming}
        title="Submit the count"
        confirmLabel="Submit count"
        onClose={() => setConfirming(false)}
        onConfirm={() => {
          setConfirming(false);
          void run(() => commands.count(shift.id, request));
        }}
      >
        {carry && <p className="mb-2 text-base font-semibold">{carry}</p>}
        <p className="text-base">The count can't be changed once it's in. Submit {formatMoney(request.total)}?</p>
      </Confirm>

      <Confirm
        open={closing}
        title="Close the day?"
        confirmLabel="Close the day"
        onClose={() => setClosing(false)}
        onConfirm={() => {
          setClosing(false);
          void run(async () => {
            const closed = await commands.close(shift.id);
            onClosed(closed.z_report ?? 0);
          }, "Shift closed.");
        }}
      >
        {/* Read from the day's orders and the floor as the question opens; a read that failed says the rest. */}
        {question.open && <p className="mb-2 text-base font-semibold">{question.open}</p>}
        {question.paid && <p className="mb-2 text-base font-semibold">{question.paid}</p>}
        {day.isError && <p className="mb-2 text-base">The open orders could not be read: look at Tables before closing.</p>}
        <p className="text-base">{question.then}</p>
      </Confirm>
    </div>
  );
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline justify-between gap-3">
      <dt className="text-fg-2">{label}</dt>
      <dd className="font-semibold">{value}</dd>
    </div>
  );
}

interface ReconciliationProps {
  shift: ShiftResponse;
  busy: boolean;
  onExplain: (reason: string) => void;
}

// How it came out, a word in its tint: Balanced is green again (the old green tint had turned grey).
const tones = {
  danger: "bg-chip-danger-bg text-chip-danger-fg",
  warning: "bg-chip-warning-bg text-chip-warning-fg",
  success: "bg-chip-success-bg text-chip-success-fg",
} as const;

/** The cash reconciliation card (D23): what was expected, what was counted, how it came out, and the note for it. */
function Reconciliation({ shift, busy, onExplain }: ReconciliationProps) {
  const [reason, setReason] = useState("");
  const rec = shift.reconciliation;
  if (!rec) return null;
  const words = varianceWords(rec);
  const owed = reasonOwed(rec, shift.reason !== undefined);
  const lines = partLines(rec.parts);

  return (
    <Card padding="lg" role="region" aria-label="Cash reconciliation">
      <h2 className="text-meta font-semibold text-fg-3 uppercase">Cash reconciliation</h2>
      <dl className="mt-3 grid gap-2.5 text-base">
        {/* How Expected was reached (ADR-662), or the float alone where the server gave no parts. */}
        {(lines.length > 0 ? lines : [{ label: "Opening float", sign: "" as const, amount: shift.float }]).map((l) => (
          <Figure key={l.label} label={l.label} amount={l.amount} sign={l.sign} />
        ))}
        <div className="flex items-baseline justify-between border-t border-line pt-2.5 font-semibold">
          <dt>Expected in drawer</dt>
          <dd>
            <Money amount={rec.expected} />
          </dd>
        </div>
        <Figure label="Counted" amount={rec.counted} />
      </dl>

      <div className={cx("mt-4 flex items-start gap-3 rounded p-3.5", tones[words.tone])}>
        {words.tone !== "success" && <TriangleAlertIcon aria-hidden="true" size={20} className="mt-0.5 shrink-0" />}
        <div>
          <p className="text-base font-semibold">{words.text}</p>
          <p className="text-sm text-fg">{owed ?? toleranceText(rec, shift.reason !== undefined)}</p>
        </div>
      </div>

      {shift.reason ? (
        <blockquote className="mt-4 border-l-2 border-line pl-4 text-base text-fg-2">
          <p>{shift.reason.reason}</p>
          <footer className="mt-1 text-sm text-fg-3">Saved with the count. It can't be changed.</footer>
        </blockquote>
      ) : (
        <form
          className="mt-4 flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            if (reason.trim()) onExplain(reason);
          }}
        >
          <label className="flex flex-col gap-1.5 text-sm font-semibold">
            {owed ? "Why?" : "A note on the count, if there is one"}
            <textarea
              value={reason}
              maxLength={maxReason}
              rows={3}
              onChange={(e) => setReason(e.target.value)}
              className={cx(fieldClass, "px-4 py-3 text-base font-normal")}
            />
          </label>
          <Button type="submit" disabled={busy || reason.trim() === ""} className="self-start">
            Save note
          </Button>
        </form>
      )}
    </Card>
  );
}

function Figure({ label, amount, sign = "" }: { label: string; amount: ShiftResponse["float"]; sign?: "+" | "−" | "" }) {
  return (
    <div className="flex items-baseline justify-between text-fg-2">
      <dt>{label}</dt>
      <dd className="tabular-nums">
        {sign && <span aria-hidden="true">{sign} </span>}
        <span className="sr-only">{sign === "+" ? "plus " : sign === "−" ? "less " : ""}</span>
        <Money amount={amount} />
      </dd>
    </div>
  );
}
