// The waiter's home (W1, Phase 19 Task 19a, ADR-487): a working screen, with
// no greeting, no script and no promo card. What needs a waiter now comes
// first, three cards at most: food on the pass, a guest's phone asking to
// order, a table to clear, each one tap from its table. Under them every
// table as the till's floor draws it, in the till's words and fills, so a
// table is one thing on the till and the tablet; a segmented control of the
// till's groups narrows them, and a search finds one by name. The foot holds
// the orders still open and a new order.
//
// A card with guests at it leads to the table's own screen; a free table is
// seated and one to clear is cleared right here (ADR-171); a table with
// several orders is the floor's. A phone asking to order opens the frame's
// requests sheet, where every request is answered (TerminalShell).

import { ChevronRightIcon, ConciergeBellIcon, PlusIcon, SearchIcon, SmartphoneIcon, SparklesIcon, type LucideIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Link, useLocation } from "wouter";
import { useAuth } from "../../../shared/auth/use-auth";
import type { LiveTableResponse } from "../../../shared/api-types";
import { Button, Confirm, EmptyState, InboxIcon, SearchField, useToast } from "../../../shared/ui";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { TableTile } from "../floor/FloorPlan";
import { partyTable, seatTakenWords } from "../floor/floor-logic";
import { segmentClass, segmentTrack } from "../floor/segment";
import { failureOf, wordsOf } from "../register/order-messages";
import { backOffice } from "../shell/nav-logic";
import { route } from "../shell/routes";
import { useTerminal } from "../shell/terminal-context";
import { SeatTable } from "./SeatTable";
import { cardOpens } from "./table-logic";
import { filterCounts, groupOrder, needsYou, needWords, tableGroups, tablesShown, type Need, type NeedKind, type TableFilter } from "./waiter-logic";

// Each need's icon in its own ink, bare (tokens.md: no icon in a tinted
// circle or square): good news green, mustard for a guest asking, the quiet
// ink for a chore.
const needIcons: Readonly<Record<NeedKind, { icon: LucideIcon; ink: string }>> = {
  pass: { icon: ConciergeBellIcon, ink: "text-success" },
  phone: { icon: SmartphoneIcon, ink: "text-highlight-text" },
  clear: { icon: SparklesIcon, ink: "text-fg-3" },
};

export function WaiterHome() {
  const auth = useAuth();
  const floorHref = auth.kind === "signed_in" && auth.permissions.includes("settings.edit") ? backOffice.floor : null;
  const { floor, ticket, names, wanting, guests, setRequestsOpen } = useTerminal();
  const [, navigate] = useLocation();
  const [filter, setFilter] = useState<TableFilter>("all");
  const [query, setQuery] = useState("");
  const [searching, setSearching] = useState(false);
  const searchRef = useRef<HTMLInputElement>(null);
  const [asking, setAsking] = useState<{ kind: "seat" | "clear"; table: LiveTableResponse } | null>(null);
  const toast = useToast();
  // "4 min ago" and a table's minutes move on each half minute.
  const now = useClock(30_000);
  useEffect(() => {
    if (searching) searchRef.current?.focus();
  }, [searching]);
  if (auth.kind !== "signed_in") return null; // the Gate never lets this happen

  const data = floor.data;
  const tables = data?.tables ?? [];
  const counts = filterCounts(tables);
  const shown = data ? tablesShown(data, filter, query) : [];
  const needs = needsYou(tables, guests.requests);
  const lateAfter = ticket.open?.late_after_minutes ?? 20;
  const active = ticket.open?.orders.length ?? 0;

  const openTable = (table: LiveTableResponse) => {
    // A table joined to a party stands for the party's own table.
    const party = partyTable(table, tables);
    const opens = cardOpens(party);
    if (opens === "detail") navigate(route.waiterTable(party.id));
    else if (opens === "floor") navigate(route.table(table.id));
    else setAsking({ kind: opens, table: party });
  };
  const answer = (need: Need) => (need.kind === "phone" ? setRequestsOpen(true) : openTable(need.table));

  const body = () => {
    if (floor.loading) return <p className="py-12 text-center text-base text-fg-muted">Loading the tables</p>;
    if (!data) return <EmptyState icon={<InboxIcon />} line={failureOf(floor.error)} action={{ label: "Try again", onClick: floor.refetch }} />;
    if (tables.length === 0) {
      return (
        <EmptyState
          icon={<InboxIcon />}
          line={floorHref ? "No tables yet." : "No tables yet. A manager lays out the floor in the back office, under Floor plan."}
          {...(floorHref ? { action: { label: "Lay out the floor", href: floorHref } } : {})}
        />
      );
    }
    if (shown.length === 0) return <EmptyState icon={<InboxIcon />} line={query ? `No table matches "${query}".` : "No tables here right now."} />;
    return (
      // The register tile's floor: four across at 1024, five at 1366 (tokens.md, Layout).
      <ul aria-label="Tables" className="grid grid-cols-[repeat(auto-fill,minmax(var(--tile),1fr))] gap-3">
        {shown.map((t) => (
          <li key={t.id} className="flex h-31 short:h-30">
            <TableTile table={t} now={now} lateAfter={lateAfter} names={names} wants={wanting.has(t.id)} onTap={() => openTable(t)} />
          </li>
        ))}
      </ul>
    );
  };

  return (
    <div className="flex min-w-0 flex-1 flex-col">
      <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto overflow-x-hidden px-5 py-4 short:py-3">
        {/* The waiter's home named for a screen reader, as the till's nav names it (TECH-27). */}
        <h1 className="sr-only">Tables</h1>
        <div className="flex flex-wrap items-center gap-3">
          <div role="radiogroup" {...radioGroup} aria-label="Show tables" className={cx("flex flex-wrap", segmentTrack)}>
            {(["all", ...groupOrder] as const).map((f) => (
              <button key={f} type="button" role="radio" aria-checked={filter === f} onClick={() => setFilter(f)} className={segmentClass(filter === f)}>
                {f === "all" ? "All" : tableGroups[f].label}
                <span className={cx("tabular-nums", filter === f ? "opacity-80" : "text-fg-3")}>{counts[f]}</span>
              </button>
            ))}
          </div>
          {searching || query ? (
            <div
              className="ml-auto w-64 max-w-full"
              onBlur={(e) => {
                // Left empty, it folds back to its icon.
                if (!e.currentTarget.contains(e.relatedTarget) && searchRef.current?.value === "") setSearching(false);
              }}
            >
              <SearchField label="Search table number" onSearch={setQuery} debounceMs={100} inputRef={searchRef} />
            </div>
          ) : (
            <button
              type="button"
              aria-label="Search the tables"
              onClick={() => setSearching(true)}
              className={cx(buttonClass("secondary", "tap"), "ml-auto px-0")}
            >
              <SearchIcon aria-hidden="true" size={20} />
            </button>
          )}
        </div>

        {needs.length > 0 && (
          <ul aria-label="Needs you" className="grid grid-cols-[repeat(auto-fit,minmax(var(--tile),1fr))] gap-3">
            {needs.map((need) => {
              const words = needWords(need, now);
              const { icon: Icon, ink } = needIcons[need.kind];
              return (
                <li key={`${need.kind}-${need.table.id}`} className="flex">
                  <button
                    type="button"
                    onClick={() => answer(need)}
                    className={cx(
                      "flex min-h-16 w-full items-center gap-3 rounded-card border border-line bg-raised px-4 py-2.5 text-left shadow-card hover:bg-raised-high",
                      focusButton,
                    )}
                  >
                    <Icon aria-hidden="true" size={22} strokeWidth={stroke.large} className={cx("shrink-0", ink)} />
                    <span className="min-w-0 flex-1 leading-tight">
                      <span className="block truncate text-base font-semibold">{words.title}</span>
                      <span className="mt-0.5 block truncate text-sm text-fg-2">{words.line}</span>
                    </span>
                    <ChevronRightIcon aria-hidden="true" size={20} className="shrink-0 text-fg-muted" />
                  </button>
                </li>
              );
            })}
          </ul>
        )}

        <div>{body()}</div>
      </div>

      {asking?.kind === "seat" && (
        <SeatTable
          key={asking.table.id}
          table={asking.table}
          onClose={() => setAsking(null)}
          onSeat={async (covers, thenOrder) => {
            // Seating puts the party's order in front, as on the floor (ADR-158).
            // Seated at another till first (EC-10, ADR-578): the tables are
            // read again behind the sheet, which says so in its own words.
            await ticket.seat({ channel: "counter", table_id: asking.table.id, covers }).catch(async (err: unknown) => {
              if (seatTakenWords(err, asking.table.name)) await floor.refresh();
              throw err;
            });
            if (thenOrder) navigate(route.order);
            else {
              await floor.refresh();
              setAsking(null);
            }
          }}
        />
      )}
      <Confirm
        open={asking?.kind === "clear"}
        onClose={() => setAsking(null)}
        onConfirm={() => {
          const table = asking?.table;
          setAsking(null);
          if (table) floor.clear(table.id).catch((err: unknown) => toast(`Couldn't clear ${table.name}: ${wordsOf(err)}`, { tone: "warning" }));
        }}
        title={`Clear Table ${asking?.table.name ?? ""}?`}
        confirmLabel="Clear table"
      >
        The guests have paid and gone. Clear it once it is laid again, and it is free.
      </Confirm>

      <footer className="flex shrink-0 items-center gap-3 border-t border-line bg-chrome px-5 py-3 short:py-2.5">
        <Link href={route.orders} className={buttonClass("secondary", "tap")}>
          Open orders
          <span className="tabular-nums text-fg-3">{active}</span>
        </Link>
        <Button
          variant="primary"
          size="charge"
          className="ml-auto"
          onClick={() => {
            // A fresh order in front; the order screen asks for its table and how it is served.
            ticket.startNew({ channel: "counter", covers: 0 });
            navigate(route.order);
          }}
        >
          <PlusIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
          New order
        </Button>
      </footer>
    </div>
  );
}
