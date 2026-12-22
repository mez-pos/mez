// The board (K1; Phase 19 Task 12a, ADR-442): one flow of the tickets to make,
// oldest first, down a column and on into the next, as many columns as the
// width holds on the `--ticket` floor (240 to 360px, tokens.md, ADR-426; held
// upright, two, Task 22b4), each card as tall as what it holds. A card is
// kept whole in its column; one taller than a column goes on into the next,
// marked "T6 · continued" where it
// picks up (Toast's CONTINUED). The columns past the screen are the next
// page: the board pages rather than scrolls, with "4 more" under it, and the
// oldest are always on the first, where an idle board goes back after a
// minute. ADR-091's three columns retire: a ticket's state is on its card.
//
// The columns are the browser's (CSS multi-column, `column-fill: auto`): it
// lays the tickets out. This only measures where they fell, to count the
// pages and where each ticket starts, to mark a ticket that continues, and to
// say when anything moved, so a tap that lands as the board reflows is not
// taken (KDS-3). Which page is shown is the board's, and so is the pager
// (BoardPager), which sits in the pass rail or on the pass strip, never under
// the tickets, where it would cost them a row (Task 12b, ADR-443).

import { ArrowLeftIcon, ArrowLeftToLineIcon, ArrowRightIcon } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { ticketId } from "./board-prefs";
import { boardPaging, moreText, pagerSteps, whereParts } from "./kitchen-logic";

/** Where a ticket that continues picks up again, in the board's box. */
interface Join {
  readonly key: string;
  readonly where: string;
  readonly left: number;
  readonly top: number;
  readonly width: number;
}

interface Measured {
  readonly pages: number;
  /** The page each ticket starts on, by its id. */
  readonly pageOf: ReadonlyMap<string, number>;
  /** The fragments of tickets that continue, on the page in view. */
  readonly joins: readonly Join[];
  /** The tickets taller than a column, by their id: they fill from where they start. */
  readonly long: ReadonlySet<string>;
  /** Where every card sits, as one string: when it changes, the board moved under a finger. */
  readonly layout: string;
  /** The height free under the fullest column on the page in view. */
  readonly room: number;
}

const unmeasured: Measured = { pages: 1, pageOf: new Map(), joins: [], long: new Set(), layout: "", room: 0 };

const sameMeasure = (a: Measured, b: Measured) =>
  a.layout === b.layout &&
  JSON.stringify([a.pages, [...a.pageOf], a.joins, [...a.long], a.room]) === JSON.stringify([b.pages, [...b.pageOf], b.joins, [...b.long], b.room]);

/** How the board pages: how many pages, the page each ticket starts on, by its id, and the room left. */
export interface Paging {
  readonly pages: number;
  readonly pageOf: ReadonlyMap<string, number>;
  /**
   * The height free under the fullest column on the page in view, in px: what the board could give up and
   * keep every card where it is (Coming next's strip, ADR-586). A column's last card drops its margin there.
   */
  readonly room: number;
}

interface TicketFlowProps {
  /** What the list is, for a screen reader: a station's tickets to make, or the expo's orders (ADR-453). */
  label?: string;
  /** A card's key, kept while the card is the same card: a ticket's, or the expo's order (ADR-454). */
  keyOf?: (t: KitchenTicketResponse) => string;
  /** The tickets to make, in the order they are made: oldest first, or a table's together. */
  tickets: readonly KitchenTicketResponse[];
  /** The page in view, counted from 0: the board's to say (it is clamped to the pages there are). */
  shown: number;
  /** Said when there is nothing to make. */
  empty: string;
  /** A ticket's card. */
  render: (t: KitchenTicketResponse) => ReactNode;
  /** The pages, when they change. */
  onPaging: (paging: Paging) => void;
  /** Any card moved: a card reflowed, a page turned, a ticket came or went. */
  onMoved: () => void;
}

export function TicketFlow({ label = "Tickets to make", keyOf = ticketId, tickets, shown, empty, render, onPaging, onMoved }: TicketFlowProps) {
  const box = useRef<HTMLDivElement>(null);
  const measureRef = useRef<() => void>(() => undefined);
  const [measured, setMeasured] = useState<Measured>(unmeasured);
  // The page in view, for the measure, which runs outside a render.
  const shownRef = useRef(shown);
  const longKey = [...measured.long].sort().join(",");

  // Where the browser put the tickets: read again when the board's size, its
  // tickets, their words or their classes change, and once the faces have
  // loaded. Each read first puts the page in view at its place, so a board
  // that changed width keeps whole columns.
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    let frame = 0;
    let gone = false;
    const measure = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        if (gone) return;
        const gap = parseFloat(getComputedStyle(el).columnGap) || 0;
        el.scrollLeft = shownRef.current * (el.clientWidth + gap);
        const at = el.getBoundingClientRect();
        const cards = [...el.querySelectorAll<HTMLElement>("[data-ticket]")];
        const starts = cards.map((c) => c.getBoundingClientRect().left - at.left + el.scrollLeft);
        const paging = boardPaging(starts, el.clientWidth, gap, el.scrollWidth);
        // A card in more than one column is fragments: each after the first is where it continues.
        const joins = cards.flatMap((c) =>
          [...c.getClientRects()]
            .slice(1)
            .filter((f) => f.left >= at.left - 1 && f.left < at.right - 1)
            .map((f, i) => ({
              key: `${c.dataset.ticket ?? ""}-${i}`,
              where: c.dataset.where ?? "",
              left: f.left - at.left,
              top: f.top - at.top,
              width: f.width,
            })),
        );
        // Taller than a column by what it holds, wherever it fell: its parts together, not its place.
        const long = new Set(
          cards.filter((c) => [...c.getClientRects()].reduce((sum, f) => sum + f.height, 0) > el.clientHeight + 1).map((c) => c.dataset.ticket ?? ""),
        );
        // The lowest edge of any card on the page in view: what is under it is free. Read from the box's own
        // height, not the rounded clientHeight, and rounded down: never more room than there is (ADR-586).
        const bottoms = cards.flatMap((c) =>
          [...c.getClientRects()].filter((f) => f.left >= at.left - 1 && f.left < at.right - 1).map((f) => f.bottom - at.top),
        );
        const room = Math.max(0, Math.floor(at.height - Math.max(0, ...bottoms)));
        const layout = cards
          .map((c) => {
            const r = c.getBoundingClientRect();
            return `${c.dataset.ticket ?? ""}:${Math.round(r.left - at.left + el.scrollLeft)}:${Math.round(r.top - at.top)}:${Math.round(r.height)}`;
          })
          .join("|");
        const next: Measured = {
          pages: paging.pages,
          pageOf: new Map(cards.map((c, i) => [c.dataset.ticket ?? "", paging.pageOf[i] ?? 0])),
          joins,
          long,
          layout,
          room,
        };
        setMeasured((prev) => (sameMeasure(prev, next) ? prev : next));
      });
    };
    measureRef.current = measure;
    measure();
    const sizes = new ResizeObserver(measure);
    sizes.observe(el);
    // Tickets coming and going, lines struck or added, a timer's word growing a line, a ticket
    // turned long: all of these can move a card. Unchanged readings change nothing (sameMeasure).
    const changes = new MutationObserver(measure);
    changes.observe(el, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["class"] });
    // The board's own text size (DisplaySheet.tsx) is a style on the page's main, outside this box: every card
    // changes height with it, and tickets pushed past the screen need their pager at once (ADR-743).
    const board = el.closest("main");
    if (board) changes.observe(board, { attributes: true, attributeFilter: ["style"] });
    void document.fonts.ready.then(measure);
    return () => {
      gone = true;
      cancelAnimationFrame(frame);
      sizes.disconnect();
      changes.disconnect();
    };
  }, []);

  // A page turned, or a ticket turned long and fell differently: read where everything is now.
  useLayoutEffect(() => {
    shownRef.current = shown;
    measureRef.current();
  }, [shown, measured.pages, longKey]);

  // Anything moved under a finger: the board holds taps for a moment (KDS-3).
  // And the pages, to the board, which draws the pager.
  const moved = useRef(onMoved);
  const paged = useRef(onPaging);
  useEffect(() => {
    moved.current = onMoved;
    paged.current = onPaging;
  });
  useEffect(() => {
    if (measured.layout) moved.current();
  }, [measured.layout, shown]);
  useEffect(() => {
    paged.current({ pages: measured.pages, pageOf: measured.pageOf, room: measured.room });
  }, [measured.pages, measured.pageOf, measured.room]);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <div className="relative min-h-0 flex-1">
        {tickets.length === 0 && <p className="py-10 text-center text-xl text-fg-3 short:py-6">{empty}</p>}
        <div
          ref={box}
          aria-label={label}
          role="list"
          // Upright (below 900px, Task 22b4) a ticket is under half the screen, so the board is two columns at
          // any width from 640 to 900, with about 50px to spare for a scrollbar or padding: three would need a third.
          // 12px between columns and between cards at every width, not 16 from 1280: at 1366 the cards are 3px
          // wider for it, and two to a column at 768 have 4px more to spare (KDS-27, ADR-506).
          className="absolute inset-0 gap-x-3 overflow-hidden upright:[--ticket:calc(50vw-3rem)]"
          style={{ columnWidth: "var(--ticket)", columnFill: "auto" }}
        >
          {tickets.map((t) => {
            const id = keyOf(t);
            return (
              // Kept whole in its column. One taller than any column fills from where it starts and goes on
              // into the next: kept whole, it would leave its column empty under its head.
              <div
                key={id}
                role="listitem"
                data-ticket={id}
                data-where={whereParts(t).main}
                className={cx("mb-3", measured.long.has(id) ? "break-inside-auto" : "break-inside-avoid")}
              >
                {render(t)}
              </div>
            );
          })}
        </div>
        {measured.joins.map((j) => (
          // Laid in the strip the card keeps at the top of each part after its first (TicketCard.tsx).
          <span key={j.key} aria-hidden="true" className="pointer-events-none absolute flex" style={{ left: j.left, top: j.top, width: j.width }}>
            <span className="ml-3 mt-2.5 rounded-tight bg-highlight px-2 py-0.5 text-base font-bold text-highlight-fg">{j.where} · continued</span>
          </span>
        ))}
      </div>
    </div>
  );
}

interface BoardPagerProps {
  pages: number;
  shown: number;
  /** Tickets that start past the page in view, and how many of them came in the last minute. */
  beyond: number;
  newBeyond: number;
  /** Of them, how many changed since they were sent, unseen (ADR-446). */
  changedBeyond?: number;
  onOldest: () => void;
  /** One page back, offered from the third page (EK-3, ADR-584). */
  onBack: () => void;
  onNext: () => void;
  /** Stacked in the rail, or in a row on the strip. */
  layout: "rail" | "strip";
}

/**
 * The board's pages: "Page 1 of 3", Oldest from a later page, Back one page
 * from the third (EK-3, ADR-584: in a rush of five pages Oldest alone lost the
 * page just left), and "4 more" ("4 more · 1 new" in mustard, KDS-1), or Next
 * page when only the rest of a long ticket is there. Left to right as the
 * board runs: the oldest, a page back, on. In the pass rail from 1280px and on
 * the pass strip below, so it costs the tickets nothing (Task 12b).
 */
export function BoardPager({ pages, shown, beyond, newBeyond, changedBeyond = 0, onOldest, onBack, onNext, layout }: BoardPagerProps) {
  const steps = pagerSteps(shown, pages);
  // A page turned from the keyboard keeps the focus in the pager: Back is gone on the second page, Oldest on
  // the first and the next on the last, and a lost focus would send a keyboard back to the top (ADR-584). Not
  // after a tap: there the focus falls away as before, so a bump bar's Enter moves the picked ticket, not a page.
  const nav = useRef<HTMLElement>(null);
  const fromKeys = useRef(false);
  const step = (go: () => void) => (e: MouseEvent<HTMLButtonElement>) => {
    // A button pressed by Enter or Space clicks with no count of clicks.
    fromKeys.current = e.detail === 0;
    go();
  };
  // Every render, so a press that turned nothing is let go at the next, and never moves a later focus.
  useLayoutEffect(() => {
    if (!fromKeys.current) return;
    fromKeys.current = false;
    const el = nav.current;
    if (el && !el.contains(document.activeElement)) el.querySelector<HTMLButtonElement>("button")?.focus();
  });
  return (
    <nav
      ref={nav}
      aria-label="Pages of tickets"
      className={cx("flex shrink-0 items-center gap-2", layout === "rail" ? "flex-wrap rounded-card border border-line bg-chrome p-3" : "")}
    >
      <span className={cx("text-lg text-fg-3", layout === "rail" ? "basis-full" : "whitespace-nowrap")}>
        Page {shown + 1} of {pages}
      </span>
      {steps.oldest && (
        // All the way back: the arrow to its line, so it is not read as the step beside it.
        <button type="button" onClick={step(onOldest)} className={pagerButton(false)}>
          <ArrowLeftToLineIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
          Oldest
        </button>
      )}
      {steps.back && (
        <button type="button" onClick={step(onBack)} className={pagerButton(false)}>
          <ArrowLeftIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
          Back
        </button>
      )}
      {/* Wherever there is a next page: a ticket that continues past this one has its rest there. */}
      {steps.next && (
        // Mustard when something new, or changed and unseen, is past the screen: it asks to be looked at (tokens.md).
        <button type="button" onClick={step(onNext)} className={cx(pagerButton(newBeyond + changedBeyond > 0), layout === "rail" && "flex-1 justify-center")}>
          {beyond > 0 ? moreText(beyond, newBeyond, changedBeyond) : "Next page"}
          <ArrowRightIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
        </button>
      )}
    </nav>
  );
}

const pagerButton = (asks: boolean) =>
  cx(
    "flex min-h-tap shrink-0 items-center gap-2 whitespace-nowrap rounded-button border px-4 text-lg font-semibold",
    focusButton,
    asks ? "border-highlight bg-highlight text-highlight-fg" : "border-line-strong bg-raised hover:bg-raised-high ink:border-fg-muted",
  );
