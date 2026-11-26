// The frame around every signed-in screen of the terminal (T04, Phase 19
// Task 3): a 56px header and the screen. The status bar is gone: its
// connection and clock are in the header, its venue and version under the
// register's categories. Each screen fills the middle and scrolls inside
// itself, so the order's total never leaves the screen.
//
// The header carries the mark, the navigation as a segmented control (Till,
// Tables, Bills, and Menu and Reports for those who may), and at the right a
// guest's request in mustard, a print that failed, the connection, the
// venue's clock and who is signed in. Its menu holds Lock, Close the day, the
// print queue, and the device's text size and night (Task 22a, DisplaySheet).
//
// When what the bar holds is wider than the screen (a guest asking, a print
// failed, the server gone, Large text, a tablet held upright) it gives way in
// steps, least needed first, until it fits (Task 22b1, bar-fit.ts): the
// wordmark to the mark, the navigation's icons, the connection's detail, the
// room between the parts, the profile to its initials, the pills to their counts, the
// clock, the connection to its icon, and Retry to its icon. Nothing runs off
// the edge, so Lock is always reachable.
//
// A waiter's frame is T01's: an 88px bar with the tall tiles of their own
// navigation, and no status bar, on every screen they reach. Their bar says
// whether the server is there in the status bar's own words (ADR-164), beside
// the way to try it again and the "Not printed" pill.

import { ALargeSmallIcon, BanknoteIcon, BellRingIcon, DoorClosedIcon, LockIcon, PrinterIcon } from "lucide-react";
import { CashMoveSheet } from "../shift/CashMoveSheet";
import { useMemo, useRef, useState, type ReactNode } from "react";
import { useLocation } from "wouter";
import type { LiveTableResponse } from "../../../shared/api-types";
import { useAuth, useAuthStore } from "../../../shared/auth/use-auth";
import { Logo } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useRealtime } from "../../../shared/use-realtime";
import { useVenue } from "../../../shared/use-venue";
import { venueClock } from "../../../shared/venue-clock";
import { PrintQueueSheet } from "../print/PrintQueueSheet";
import { trouble } from "../print/print-queue";
import { usePrintJobs } from "../print/use-print-jobs";
import { pillLabel } from "../requests/request-logic";
import { RequestsSheet } from "../requests/RequestsSheet";
import { useRequestChime } from "../requests/use-request-chime";
import { ConnectionRetry } from "./ConnectionRetry";
import { DisplaySheet } from "./DisplaySheet";
import { folded, useBarFit } from "../../../shared/shell/bar-fit";
import { ConnectionWord } from "../../../shared/shell/ConnectionWord";
import { activeNav, activeWaiterNav, navItems } from "./nav-logic";
import { NavPills } from "./NavPills";
import { ProfileMenu, type ProfileAction } from "../../../shared/shell/ProfileMenu";
import { route } from "./routes";
import { HeaderClock } from "./HeaderClock";
import { useTerminal } from "./terminal-context";
import { LeftTicketNotice } from "./LeftTicketNotice";
import { useWaiterFrame } from "./use-waiter-frame";
import { WaiterOrderBar } from "../waiter/WaiterOrderBar";
import { WaiterBack } from "./WaiterBack";
import { WaiterNav } from "./WaiterNav";
import { focusButton } from "../../../shared/ui/focus";

/** No floor read yet: the requests sheet starts its count at two (EC-11). */
const noTables: readonly LiveTableResponse[] = [];

export function TerminalShell({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const store = useAuthStore();
  const [path, navigate] = useLocation();
  const { shift, guests, ticket, requestsOpen, setRequestsOpen, floor } = useTerminal();
  const venue = useVenue();
  const queue = usePrintJobs();
  const [printOpen, setPrintOpen] = useState(false);
  const [displayOpen, setDisplayOpen] = useState(false);
  const [cashOpen, setCashOpen] = useState(false);
  // One list for the chime: a table asking to order and a table saying it
  // has paid both need a person, and their ids never collide.
  const calling = useMemo(() => [...guests.requests, ...guests.paid, ...guests.unapplied], [guests.requests, guests.paid, guests.unapplied]);
  useRequestChime(calling, guests.loaded);
  const waiter = useWaiterFrame();
  const live = useRealtime().status.state === "live";
  const bar = useRef<HTMLElement>(null);
  useBarFit(bar);
  if (auth.kind !== "signed_in") return null; // the Gate never lets this happen

  const failing = trouble(queue.jobs);
  const asking = guests.requests.length;
  const paying = guests.paid.length;
  // Money a gateway took that is on no bill: the pill is in danger for it.
  const stray = guests.unapplied.length;
  const waiting = asking + paying + stray;
  // Closing the shift needs shift.manage and a shift to close.
  const canCloseShift = auth.permissions.includes("shift.manage") && Boolean(shift.shift);
  // Cash in or out needs payment.take, an open shift and a drawer not yet counted (ADR-663); a manager allows each.
  const canMoveCash = auth.permissions.includes("payment.take") && Boolean(shift.shift) && !shift.shift?.counted;
  const account: ProfileAction[] = [
    { icon: LockIcon, label: "Lock", onClick: () => void store.signOut() },
    ...(canMoveCash ? [{ icon: BanknoteIcon, label: "Cash in or out", onClick: () => setCashOpen(true) }] : []),
    ...(canCloseShift ? [{ icon: DoorClosedIcon, label: "Close the day", onClick: () => navigate(route.shiftClose) }] : []),
    { icon: PrinterIcon, label: "Print queue", onClick: () => setPrintOpen(true) },
    { icon: ALargeSmallIcon, label: "Text size and night", onClick: () => setDisplayOpen(true) },
  ];

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-canvas text-fg">
      {/* Another person's ticket left in front at the last lock, named once (ADR-573). */}
      <LeftTicketNotice />
      <header
        ref={bar}
        className={cx(
          "flex shrink-0 items-center gap-4 border-b border-line bg-chrome",
          waiter ? "h-22 px-5 short:h-18 2xl:gap-6 2xl:px-7" : "h-14 px-4 2xl:gap-6 2xl:px-6",
        )}
      >
        {/* A waiter's frame carries the mark alone (W1, W6): the wordmark beside four
            tall tiles was squeezed to 18px at 1024. The mark gives way before the
            profile runs off the screen, never below 20px tall: 32px wide (tokens.md, Logo; ADR-490). */}
        {waiter ? (
          <Logo variant="mark" className="h-9 min-w-8" />
        ) : (
          <>
            <Logo variant="full" className={cx("h-7 shrink-0", folded.logo)} />
            <Logo variant="mark" className="hidden h-7 shrink-0 fit-logo:block" />
          </>
        )}
        {waiter && path === route.order ? (
          // Taking an order, the bar is the order's: where, and how many (W4).
          <WaiterOrderBar />
        ) : waiter && path.startsWith(`${route.waiter}/table/`) ? (
          <WaiterBack />
        ) : waiter && path.startsWith("/pay/") ? null : waiter ? ( // The bill carries its own way back (T05).
          <WaiterNav active={activeWaiterNav(path)} onPrintQueue={() => setPrintOpen(true)} />
        ) : (
          <NavPills
            items={navItems(auth.permissions)}
            active={activeNav(path)}
            // Lines still being added, or refused and waiting, live in memory
            // alone: a page load to the back office would drop them unsaid.
            mayLeave={() =>
              ticket.pending.length === 0 ||
              window.confirm(`${ticket.pending.length} item(s) are still being added to the order and would be lost. Leave anyway?`)
            }
          />
        )}
        {/* Below xl the cluster gives way to the bar beside it (TBS-3): tighter, and the
            connection, while it is Online, is its icon alone. Anything else keeps its word. */}
        <div className="ml-auto flex shrink-0 items-center gap-3 whitespace-nowrap xl:gap-5 fit-room:gap-2">
          {waiter && <ConnectionWord brief className={cx("text-sm", folded.connection, live && "max-xl:w-4 max-xl:overflow-hidden")} />}
          <ConnectionRetry />
          {waiting > 0 && (
            <button
              type="button"
              onClick={() => setRequestsOpen(true)}
              aria-label={`${waiting} ${pillLabel(asking, paying, stray)}, waiting`}
              // A guest asking is mustard, the colour that asks; money on no bill is red (tokens.md).
              className={cx(
                cx("inline-flex min-h-tap items-center gap-2 rounded-button px-4 text-base font-semibold", focusButton),
                stray > 0 ? "bg-danger-tint text-danger" : "bg-highlight-tint text-highlight-text",
              )}
            >
              <BellRingIcon aria-hidden="true" size={18} />
              <span className="tabular-nums">{waiting}</span>
              <span className={folded.pills}>{pillLabel(asking, paying, stray)}</span>
            </button>
          )}
          {failing > 0 && (
            <button
              type="button"
              onClick={() => setPrintOpen(true)}
              aria-label={`Print queue: ${failing} not printed`}
              className={cx("inline-flex min-h-tap items-center gap-2 rounded-button bg-danger-tint px-4 text-base font-semibold text-danger", focusButton)}
            >
              <PrinterIcon aria-hidden="true" size={18} />
              <span className={folded.pills}>Not printed</span>
              <span className="tabular-nums">{failing}</span>
            </button>
          )}
          {/* The status bar's connection and clock, folded in (T04). While Online, below xl, the word gives way to its icon. */}
          {!waiter && <ConnectionWord className={cx("text-sm", folded.connection, live && "max-xl:w-4 max-xl:overflow-hidden")} />}
          {!waiter && <HeaderClock clock={venueClock(venue)} className={cx("border-l border-line pl-3 xl:pl-5", folded.clock)} />}
          <ProfileMenu name={auth.staff.name} role={auth.staff.role} actions={account} />
        </div>
      </header>
      <main className="flex min-h-0 flex-1">{children}</main>
      {printOpen && <PrintQueueSheet queue={queue} onClose={() => setPrintOpen(false)} />}
      {displayOpen && <DisplaySheet onClose={() => setDisplayOpen(false)} />}
      {/* Cash in or out (ADR-663): in the float's currency, which is the drawer's. */}
      {cashOpen && shift.shift && (
        <CashMoveSheet shiftId={shift.shift.id} currency={shift.shift.float.currency} commands={shift.commands} onClose={() => setCashOpen(false)} />
      )}
      {requestsOpen && (
        <RequestsSheet
          guests={guests}
          tables={floor.data?.tables ?? noTables}
          onClose={() => setRequestsOpen(false)}
          onTakePayment={(orderId) => {
            setRequestsOpen(false);
            navigate(route.pay(orderId));
          }}
        />
      )}
    </div>
  );
}
