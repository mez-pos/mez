// The order screen (T04): categories down the left, the dishes in the middle,
// the order on the right. A tap on a tile rings the dish up with its default
// choices, or opens the item dialog (D04) when a choice is open; a hold of
// 400 ms opens it always (ADR-430). The total never leaves the screen. Pay goes to /pay on the same order, the floor is /tables, a
// settled bill is /orders/:id, and with no shift open the whole terminal waits
// at /shift (ADR-148): each is a route of its own, and the order in front lives
// above them all (terminal-context). ADR-151 records what this screen draws.
//
// Below `xl` the categories fold into one row above the tiles, so a 1024x768
// tablet shows three columns, twelve dishes; the search stands in the menu's
// head at every width (ADR-430).
//
// Below 900px wide, a tablet held upright (Task 22b2, tokens.md Orientation),
// the menu takes the width and the order is a bar at the foot, the count, the
// total, Send and Pay, that never scrolls away; the rail opens from it as a
// sheet (OrderRail's `fold`). Turned sideways, the rail stands beside the menu.
//
// A waiter's is T02, the same screen rearranged (ADR-165): Popular first, and
// a rail that ends in Save and Send to Kitchen. The table and the guests are in
// the top bar (WaiterOrderBar); how it is served, before it opens, in the rail.

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useLocation } from "wouter";
import type { LineResponse, MenuItemResponse } from "../../../shared/api-types";
import { indexMenu, isSoldOut } from "../../../shared/menu";
import { useAuth } from "../../../shared/auth/use-auth";
import { backOffice } from "../shell/nav-logic";
import { EmptyState, InboxIcon, SearchField, SearchIcon, useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { route } from "../shell/routes";
import { useTerminal } from "../shell/terminal-context";
import { useWaiterFrame } from "../shell/use-waiter-frame";
import { useUpright } from "../shell/widths";
import { sameLine } from "./same-line";
import { CategorySidebar, CategoryStrip } from "./CategorySidebar";
import { TillFoot } from "./TillFoot";
import { HistorySheet } from "./HistorySheet";
import { ItemGrid } from "./ItemGrid";
import { ItemModal, type ItemChoice } from "./ItemModal";
import { choicesForLine } from "./item-logic";
import { MenuHeader } from "./MenuHeader";
import { sameModifiers } from "../../../shared/modifier-selection";
import { OrderRail } from "./OrderRail";
import { ErrorBoundary } from "../../../shared/ui/ErrorBoundary";
import { useFreshRetry } from "../../../shared/use-fresh-retry";
import { courseNamer, serviceOf } from "./rail-logic";
import {
  addLineFor,
  packingOf,
  packsFood,
  dietFilterActive,
  filterItems,
  inOrderCounts,
  itemsForView,
  noDietFilter,
  ringsUpWith,
  runOutText,
  searchItems,
  sidebarEntries,
  tileRunOut,
  type DietFilter,
  type MenuView,
  type TileTap,
} from "./register-logic";
import { TicketPanels, type Panel } from "./TicketPanels";
import { quickHint, quickMatch } from "./find-logic";
import { useMenuKeys } from "./use-menu-keys";
import { TypedQty } from "./TypedQty";
import { TicketsSheet } from "./TicketsSheet";

export function OrderScreen() {
  const auth = useAuth();
  const menu = useMenu();
  const { ticket, names } = useTerminal();
  const [, navigate] = useLocation();
  // Try again on a failed ticket reads it afresh first (TECH-8).
  const retry = useFreshRetry();
  const index = useMemo(() => (menu.data ? indexMenu(menu.data) : null), [menu.data]);
  // Once a minute, so a dish sold out yesterday is back when the trading day turns.
  const now = useClock(60_000);

  const waiter = useWaiterFrame();
  const [picked, setView] = useState<MenuView>(waiter ? "popular" : "all");
  const [query, setQuery] = useState("");
  const [diet, setDiet] = useState<DietFilter>(noDietFilter);
  const [sheet, setSheetState] = useState<SheetState | null>(null);
  const [panel, setPanelState] = useState<Panel | null>(null);
  const [ordersOpen, setOrdersOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  // Upright, the rail is a sheet, and this says whether it is open: turned
  // sideways and back, it is as it was.
  const upright = useUpright();
  const [railOpen, setRailOpen] = useState(false);
  const toast = useToast();
  const fail = (what: string) => (err: unknown) => toast(`${what}: ${err instanceof Error ? err.message : String(err)}`, { tone: "warning" });
  // One sheet at a time: opening one closes the other.
  const setSheet = (next: SheetState | null) => {
    setSheetState(next);
    if (next) setPanelState(null);
  };
  const setPanel = (next: Panel | null) => {
    setPanelState(next);
    if (next) setSheetState(null);
  };
  // Bumped to empty the search box: SearchField keeps what is typed in it.
  const [searchKey, setSearchKey] = useState(0);
  const clearSearch = () => {
    setQuery("");
    setSearchKey((k) => k + 1);
  };
  // A category chosen, from the list or the strip, empties the search.
  const choose = (next: MenuView) => {
    setView(next);
    clearSearch();
  };

  const categories = useMemo(() => index?.menu.categories ?? [], [index]);
  const items = useMemo(() => index?.menu.items ?? [], [index]);
  const entries = useMemo(() => sidebarEntries(categories, items), [categories, items]);
  // Popular is where a waiter starts (T02), on a menu that marks anything popular.
  const view = picked === "popular" && !entries.some((e) => e.view === "popular") ? "all" : picked;
  const courseName = useMemo(() => courseNamer(index?.menu.courses ?? []), [index]);
  const searching = query !== "";
  // "2 fc": a shortcode typed is that one dish, whatever the diet filter, and Enter rings it up (ADR-436).
  const match = useMemo(() => (searching ? quickMatch(items, query) : null), [items, searching, query]);
  const shown = useMemo(() => {
    if (match) return [match.item];
    const base = searching ? searchItems(items, query) : itemsForView(view, items);
    return filterItems(base, diet);
  }, [items, searching, query, view, diet, match]);
  const filtering = dietFilterActive(diet);
  const title = searching ? "Search results" : (entries.find((e) => e.view === view)?.label ?? "All items");

  // A takeaway or a delivery is rung at the price to take away: the tiles, the sheet and the command say it (ADR-627).
  const packs = packsFood(serviceOf(ticket.order, ticket.opening));

  // How many of each dish the order holds, for the badge on its tile.
  const inOrder = useMemo(() => inOrderCounts(ticket.order?.lines, ticket.pending), [ticket.order?.lines, ticket.pending]);

  const ringUp = (item: MenuItemResponse, tap: TileTap, qty = 1) => {
    if (!index) return;
    const modifiers = ringsUpWith(index.groupsFor(item), tap, item.price);
    if (!modifiers) {
      setSheet({ kind: "add", item, qty, error: null, busy: false });
      return;
    }
    const command = addLineFor(item, modifiers, { qty, packs });
    // The same dish again raises its line while the kitchen has not had it (ET-5, ADR-574).
    const same = ticket.order ? sameLine(ticket.order.lines, ticket.order.notes, command) : null;
    if (same) ticket.ringAgain(same.id, qty).catch(fail("Not added"));
    else ticket.ringUp(command);
  };

  // "/" to the search; digits typed first are how many the next dish rings up (ADR-436).
  const searchInput = useRef<HTMLInputElement>(null);
  const { typedQty, clearTypedQty } = useMenuKeys(() => searchInput.current?.focus());
  // A quantity typed for one order is not for the next one brought to the front.
  useEffect(() => clearTypedQty(), [ticket.orderId, clearTypedQty]);
  const tapTile = (item: MenuItemResponse, tap: TileTap) => {
    ringUp(item, tap, typedQty ?? 1);
    clearTypedQty();
  };
  // Enter on "2 fc": the field empties and keeps the focus, for the next code.
  const enterSearch = (typed: string): boolean => {
    const found = index ? quickMatch(items, typed) : null;
    if (!found) return false;
    // The code says how many; a quantity typed before it is spent.
    clearTypedQty();
    if (isSoldOut(found.item, new Date(now))) {
      fail("Not added")(new Error(`${found.item.name} is sold out.`));
      return true;
    }
    ringUp(found.item, "tap", found.qty);
    return true;
  };

  /**
   * Undo of a line taken off before the kitchen had it (ET-7, ADR-575): the
   * same dish rung up again, its choices, quantity, course and note, as a
   * line of its own. A dish gone from the menu cannot come back.
   */
  const restore = (line: LineResponse) => {
    const item = index?.item(line.item_id);
    if (!item) {
      fail("Not added")(new Error(`${line.name} is no longer on the menu.`));
      return;
    }
    const note = (ticket.order?.notes ?? [])
      .filter((n) => n.scope === "line" && n.line_id === line.id)
      .map((n) => n.text)
      .join("; ");
    ticket.ringUp(addLineFor(item, line.modifiers ?? [], { qty: line.qty, course: line.course ?? item.course, packs }), note);
  };

  /** The menu item behind a line the kitchen has not seen, if it has choices. */
  const editable = (line: LineResponse): MenuItemResponse | null => {
    if (!index || line.status !== "active" || line.sent || line.course_fired) return null;
    const item = index.item(line.item_id);
    return item && index.groupsFor(item).length > 0 ? item : null;
  };

  const confirm = async (state: SheetState, choice: ItemChoice) => {
    if (state.kind === "add") {
      ticket.ringUp(addLineFor(state.item, choice.modifiers, { qty: choice.qty, course: choice.course, packs }), choice.note);
      setSheet(null);
      return;
    }
    // A line being changed: each thing that differs is its own event, in turn.
    const { line } = state;
    const steps = [
      ...(sameModifiers(line.modifiers, choice.modifiers) ? [] : [() => ticket.modify(line.id, { from: line.modifiers ?? [], to: choice.modifiers })]),
      ...(choice.qty === line.qty ? [] : [() => ticket.changeQty(line.id, line.qty, choice.qty)]),
      ...(choice.note === "" ? [] : [() => ticket.addNote({ scope: "line", line_id: line.id, text: choice.note })]),
    ];
    if (steps.length === 0) {
      setSheet(null);
      return;
    }
    setSheet({ ...state, busy: true, error: null });
    let saved = 0;
    try {
      for (const step of steps) {
        await step();
        saved += 1;
      }
      setSheet(null);
    } catch (err) {
      // Once part of it is saved the modal shows an old copy of the line: close
      // it and say what is missing, so the rest is done from the line as it is.
      if (saved > 0) {
        setSheet(null);
        fail("Only part of the change was saved")(err);
      } else {
        setSheet({ ...state, busy: false, error: err instanceof Error ? err.message : String(err) });
      }
    }
  };

  return (
    <div className="flex min-w-0 flex-1 upright:flex-col">
      <CategorySidebar entries={entries} chosen={searching ? null : view} onChoose={choose} waiter={waiter} foot={waiter ? undefined : <TillFoot />} />
      {/* Each band keeps its own side padding, so a focus ring and a tile's count badge are never clipped by the scroll. */}
      <section aria-label="Menu" className="relative flex min-h-0 min-w-0 flex-1 flex-col pt-4 short:pt-3 2xl:pt-5">
        <div className="px-4 2xl:px-6">
          <MenuHeader
            title={title}
            shown={shown.length}
            search={<SearchField key={searchKey} label="Search the menu" onSearch={setQuery} onEnter={enterSearch} inputRef={searchInput} shortcut="/" />}
            filter={diet}
            onFilter={setDiet}
          />
        </div>
        <div className="mt-1 xl:hidden">
          <CategoryStrip entries={entries} chosen={searching ? null : view} onChoose={choose} />
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-4 pt-3 short:pb-3 2xl:px-6 2xl:pb-6 2xl:pt-4">
          <MenuBody
            addHref={auth.kind === "signed_in" && auth.permissions.includes("menu.edit") ? backOffice.menu : null}
            state={menu.isPending ? "loading" : menu.isError && !menu.data ? "error" : "ready"}
            empty={items.length === 0}
            shown={shown.length}
            searching={searching}
            filtering={filtering}
            query={query}
            onRetry={() => void menu.refetch()}
            onClearSearch={clearSearch}
            onClearFilter={() => setDiet(noDietFilter)}
          >
            {/* Always in the page, so a screen reader hears what Enter will do as the code is typed. */}
            <p role="status" className={match ? "mb-3 text-sm font-semibold text-fg-2" : "sr-only"}>
              {match
                ? quickHint(match, {
                    soldOut: isSoldOut(match.item, new Date(now)),
                    runOut: runOutText(tileRunOut(match.item, index?.groupsFor(match.item) ?? [])),
                  })
                : ""}
            </p>
            <ItemGrid
              items={shown}
              groupsFor={(item) => index?.groupsFor(item) ?? []}
              onTap={tapTile}
              soldOut={(item) => isSoldOut(item, new Date(now))}
              inOrder={inOrder}
              photos={index?.menu.till_photos === true}
              packs={packs}
            />
          </MenuBody>
          {!waiter && (
            <div className="mt-6 text-sm text-fg-3 xl:hidden">
              <TillFoot inline />
            </div>
          )}
        </div>
        <TypedQty qty={typedQty} onClear={clearTypedQty} />
      </section>

      {/* The ticket fails on its own: the menu beside it still rings up (TECH-8). Its frame is the rail's. */}
      <ErrorBoundary
        where="rail"
        size="region"
        resetKey={ticket.orderId ?? ""}
        onRetry={retry}
        frame={upright ? "shrink-0 border-t border-line bg-chrome p-6" : "w-rail shrink-0 border-l border-line bg-chrome p-6"}
        line="The ticket's lines are kept on the server. Try again, or reload."
      >
        <OrderRail
          ticket={ticket}
          currency={index?.menu.currency ?? "INR"}
          names={names}
          onOpenLine={(line) => setPanel({ kind: "line", lineId: line.id })}
          onRestoreLine={restore}
          onDiscountLine={(line) => setPanel({ kind: "discount", lineId: line.id })}
          onVoidLine={(line) => setPanel({ kind: "void", lineId: line.id })}
          onNote={() => setPanel({ kind: "note" })}
          onDiscount={() => setPanel({ kind: "discount", lineId: null })}
          // Only once the order is read: a panel asked for before would open by itself when it lands.
          onBuyer={() => {
            if (ticket.order) setPanel({ kind: "buyer" });
          }}
          onRemoveDiscount={(d) => setPanel({ kind: "remove_discount", seq: d.seq })}
          onOrders={() => setOrdersOpen(true)}
          onHistory={() => setHistoryOpen(true)}
          onPastBills={() => navigate(route.orders)}
          onTables={() => navigate(route.tables)}
          onPay={() => {
            if (ticket.orderId) navigate(route.pay(ticket.orderId));
          }}
          onFail={fail}
          waiter={waiter}
          courseName={courseName}
          {...(waiter ? { onSaved: () => navigate(route.waiter) } : {})}
          {...(upright ? { fold: { open: railOpen, onOpen: () => setRailOpen(true), onClose: () => setRailOpen(false) } } : {})}
        />
      </ErrorBoundary>

      {historyOpen && ticket.orderId && (
        <HistorySheet key={ticket.orderId} orderId={ticket.orderId} number={ticket.order?.number ?? 0} onClose={() => setHistoryOpen(false)} />
      )}

      {ordersOpen && (
        <TicketsSheet
          open={ticket.open}
          openError={ticket.openError}
          onRetryOpen={ticket.refetchOpen}
          currentId={ticket.orderId}
          names={names}
          onPick={(t) => {
            // A sheet about a line on the order being left must not stay open.
            setPanel(null);
            setSheet(null);
            setHistoryOpen(false);
            return t.status === "held" ? ticket.resume(t.id) : Promise.resolve(ticket.switchTo(t.id));
          }}
          onNew={(opening) => {
            setPanel(null);
            // A new order starts from the menu: upright, the order's sheet gives way to it.
            setRailOpen(false);
            ticket.startNew(opening);
          }}
          onPastBills={() => navigate(route.orders)}
          onFloor={() => navigate(route.tables)}
          onClose={() => setOrdersOpen(false)}
        />
      )}

      <TicketPanels
        panel={panel}
        onPanel={setPanel}
        ticket={ticket}
        hasChoices={(line) => editable(line) !== null}
        onModify={(line) => {
          const item = editable(line);
          if (item) setSheet({ kind: "edit", item, line, error: null, busy: false });
        }}
      />

      {sheet && index && (
        <ItemModal
          key={sheet.kind === "edit" ? `line-${sheet.line.id}` : `item-${sheet.item.id}`}
          item={sheet.item}
          // A line being changed keeps the choices it has, whatever their stock, as the server does (ADR-618).
          groups={sheet.kind === "edit" ? choicesForLine(index.groupsFor(sheet.item), sheet.line.modifiers) : index.groupsFor(sheet.item)}
          courses={index.menu.courses}
          quickNotes={index.menu.till_quick_notes}
          startQty={sheet.kind === "add" ? sheet.qty : undefined}
          line={sheet.kind === "edit" ? sheet.line : undefined}
          // A line being changed keeps the packing it was rung with, as it keeps its price.
          packing={sheet.kind === "edit" ? (sheet.line.packing?.minor ?? 0) : packingOf(sheet.item, packs)}
          error={sheet.error}
          blocked={sheet.kind === "edit" && !sheet.busy ? movedOn(sheet.line, ticket.order?.lines) : null}
          busy={sheet.busy}
          onConfirm={(choice) => void confirm(sheet, choice)}
          onClose={() => setSheet(null)}
        />
      )}
    </div>
  );
}

/**
 * Why a line being edited can no longer be saved as the modal shows it:
 * the stream has brought a newer version of it. Null while it still can.
 */
function movedOn(opened: LineResponse, lines: readonly LineResponse[] | undefined): string | null {
  const live = lines?.find((l) => l.id === opened.id);
  if (!live || live.status !== "active") return "This line has been voided or comped. Close this.";
  if (live.sent || live.course_fired) return "This has gone to the kitchen. Void it and add it again.";
  if (!sameModifiers(live.modifiers, opened.modifiers) || live.qty !== opened.qty) {
    return "This line was changed on another screen. Close this and look again.";
  }
  return null;
}

/** What the item modal is doing: ringing up a new line, or changing one. */
type SheetState =
  | { kind: "add"; item: MenuItemResponse; qty: number; error: string | null; busy: boolean }
  | { kind: "edit"; item: MenuItemResponse; line: LineResponse; error: string | null; busy: boolean };

interface MenuBodyProps {
  state: "loading" | "error" | "ready";
  empty: boolean;
  /** How many items the view, search and filters leave. */
  shown: number;
  searching: boolean;
  filtering: boolean;
  query: string;
  onRetry: () => void;
  onClearSearch: () => void;
  onClearFilter: () => void;
  /** Where the menu is edited, for someone who may; null for everyone else. */
  addHref: string | null;
  children: ReactNode;
}

function MenuBody({ state, empty, shown, searching, filtering, query, onRetry, onClearSearch, onClearFilter, addHref, children }: MenuBodyProps) {
  if (state === "loading") return <p className="py-12 text-center text-base text-fg-muted">Loading the menu</p>;
  if (state === "error") {
    return <EmptyState icon={<InboxIcon />} line="Can't reach the mez server to load the menu." action={{ label: "Try again", onClick: onRetry }} />;
  }
  if (empty) {
    return (
      <EmptyState
        icon={<InboxIcon />}
        line={addHref ? "No items on the menu yet." : "No items on the menu yet. A manager adds them in the back office, under Menu."}
        {...(addHref ? { action: { label: "Add items to the menu", href: addHref } } : {})}
      />
    );
  }
  if (shown === 0 && filtering) {
    return <EmptyState icon={<SearchIcon />} line="Nothing here matches the filters." action={{ label: "Clear filters", onClick: onClearFilter }} />;
  }
  if (shown === 0 && searching) {
    return <EmptyState icon={<SearchIcon />} line={`Nothing matches "${query}".`} action={{ label: "Clear search", onClick: onClearSearch }} />;
  }
  if (shown === 0) return <p className="py-12 text-center text-base text-fg-muted">Nothing in this category yet.</p>;
  return <>{children}</>;
}
