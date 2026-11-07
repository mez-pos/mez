// The waiter's top bar while an order is taken (W4, Phase 19 Task 19d,
// ADR-490): Back, then the order's name in the title's weight with a quiet
// line under it (the guests, the area, New order before it opens; the number
// leads the rail's head). W4's way back is to the tables; a waiter's goes to
// the order's table, or to the tables for an order with none. A dine-in
// order's name leads to the floor, where a table is picked or the party moved.
//
// On a 1024 tablet the bar shares the header with the connection, a guest's
// request, Not printed and the profile, and must not run under them (TBS-3):
// so it holds Back and the name alone, and the name gives way. How the order
// is served is not drawn here: the table says dine-in and the name says
// Takeaway, and before the order opens the rail has the choice, as the till's
// does.

import { ArrowLeftIcon, ChevronDownIcon } from "lucide-react";
import { Link } from "wouter";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { needsTable, railTitle, serviceOf } from "../register/rail-logic";
import { route } from "../shell/routes";
import { useTerminal } from "../shell/terminal-context";
import { backFromOrder, orderBarLine } from "./table-logic";

export function WaiterOrderBar() {
  const { ticket, names, floor } = useTerminal();
  const { order, orderId, opening } = ticket;
  const service = serviceOf(order, opening);
  const where = order ?? opening;
  const back = backFromOrder(where);
  const picking = needsTable(order, opening, service);
  const title = picking ? "Pick a table" : railTitle(where, service, names);

  const name = (
    <span className="flex min-w-0 flex-col text-left">
      <span className="truncate font-title text-xl leading-tight">{title}</span>
      <span className="truncate text-sm text-fg-3">{orderBarLine(where, orderId !== null, floor.data)}</span>
    </span>
  );

  return (
    <div className="flex min-w-0 flex-1 items-center gap-3">
      {/* The visible word is the start of its name (WCAG 2.5.3): "Back to the table". */}
      <Link href={back.href} aria-label={back.label} className={cx(buttonClass("secondary", "tap"), "shrink-0")}>
        <ArrowLeftIcon aria-hidden="true" size={18} className="shrink-0" />
        Back
      </Link>
      {service === "dine_in" ? (
        <Link href={route.tables} className={cx("flex min-h-tap min-w-0 items-center gap-2 rounded-button px-2 hover:bg-sunken", focusButton)}>
          {name}
          {/* What the tap does, said after the name so the name still starts it (WCAG 2.5.3). */}
          {!picking && <span className="sr-only">Change the table</span>}
          <ChevronDownIcon aria-hidden="true" size={18} className="shrink-0 text-fg-2" />
        </Link>
      ) : (
        <div className="flex min-w-0 px-2">{name}</div>
      )}
    </div>
  );
}
