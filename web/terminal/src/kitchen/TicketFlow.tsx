// The board (K1; Phase 19 Task 12a, ADR-442): one flow of the tickets to make,
// oldest first, down a column and on into the next, as many columns as the
// width holds on the `--ticket` floor (240 to 360px, tokens.md, ADR-426), each
// card as tall as what it holds. A card is kept whole in its column; one
// taller than a column goes on into the next, marked "T6 · continued" where it
// picks up (Toast's CONTINUED). The columns past the screen are the next
// page: the board pages rather than scrolls, with "4 more" under it, and the
// oldest are always on the first, where an idle board goes back after a
// minute. ADR-091's three columns retire: a ticket's state is on its card.
//
// The columns are the browser's (CSS multi-column, `column-fill: auto`): it
// lays the tickets out. This only measures where they fell, to count what is
// past the screen, to mark a ticket that continues, and to say when anything
// moved, so a tap that lands as the board reflows is not taken (KDS-3).

import { ArrowLeftIcon, ArrowRightIcon } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { ticketId } from "./board-prefs";
import { boardPaging, moreText, whereText } from "./kitchen-logic";

/** How long a board left on a later page waits, untouched, before it shows the oldest again. */
const BACK_TO_OLDEST_MS = 60_000;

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
}

const unmeasured: Measured = { pages: 1, pageOf: new Map(), joins: [], long: new Set(), layout: "" };

const sameMeasure = (a: Measured, b: Measured) =>
  a.layout === b.layout && JSON.stringify([a.pages, [...a.pageOf], a.joins, [...a.long]]) === JSON.stringify([b.pages, [...b.pageOf], b.joins, [...b.long]]);

interface TicketFlowProps {
  /** The tickets to make, in the order they are made: oldest first, or a table's together. */
  tickets: readonly KitchenTicketResponse[];
  /** The tickets that came in the last minute, which "4 more · 1 new" counts (KDS-1). */
  newIds: ReadonlySet<string>;
  /** Said when there is nothing to make. */
  empty: string;
  /** A ticket's card. */
  render: (t: KitchenTicketResponse) => ReactNode;
  /** Any card moved: a card reflowed, a page turned, a ticket came or went. */
  onMoved: () => void;
}

export function TicketFlow({ tickets, newIds, empty, render, onMoved }: TicketFlowProps) {
  const box = useRef<HTMLDivElement>(null);
  const measureRef = useRef<() => void>(() => undefined);
  const [page, setPage] = useState(0);
  const [touchedAt, setTouchedAt] = useState(0);
  const [measured, setMeasured] = useState<Measured>(unmeasured);
  // A page that is no longer there (tickets left) shows the last that is.
  const shown = Math.min(page, measured.pages - 1);
  // A page that is gone is gone: the board does not jump back to it when more tickets come.
  // Kept as it is drawn, React's way for state that follows a value.
  if (page > shown) setPage(shown);
  // The page in view, for the measure, which runs outside a render.
  const shownRef = useRef(shown);
  const beyond = tickets.filter((t) => (measured.pageOf.get(ticketId(t)) ?? 0) > shown);
  const newBeyond = beyond.filter((t) => newIds.has(ticketId(t))).length;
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
  const moved = useRef(onMoved);
  useEffect(() => {
    moved.current = onMoved;
  });
  useEffect(() => {
    if (measured.layout) moved.current();
  }, [measured.layout, shown]);

  // Left on a later page and untouched for a minute, the board shows the oldest again.
  useEffect(() => {
    if (shown === 0) return;
    const timer = setTimeout(() => setPage(0), BACK_TO_OLDEST_MS);
    return () => clearTimeout(timer);
  }, [shown, touchedAt]);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col" onPointerDownCapture={() => setTouchedAt(Date.now())}>
      <div className="relative min-h-0 flex-1">
        {tickets.length === 0 && <p className="py-10 text-center text-xl text-fg-3 short:py-6">{empty}</p>}
        <div
          ref={box}
          aria-label="Tickets to make"
          role="list"
          className="absolute inset-0 gap-x-3 overflow-hidden xl:gap-x-4"
          style={{ columnWidth: "var(--ticket)", columnFill: "auto" }}
        >
          {tickets.map((t) => {
            const id = ticketId(t);
            return (
              // Kept whole in its column. One taller than any column fills from where it starts and goes on
              // into the next: kept whole, it would leave its column empty under its head.
              <div
                key={id}
                role="listitem"
                data-ticket={id}
                data-where={whereText(t)}
                className={cx("mb-3 xl:mb-4", measured.long.has(id) ? "break-inside-auto" : "break-inside-avoid")}
              >
                {render(t)}
              </div>
            );
          })}
        </div>
        {measured.joins.map((j) => (
          // Laid in the strip the card keeps at the top of each part after its first (TicketCard.tsx).
          <span key={j.key} aria-hidden="true" className="pointer-events-none absolute flex" style={{ left: j.left, top: j.top, width: j.width }}>
            <span className="ml-4 mt-2 rounded-tight bg-highlight px-2 py-0.5 text-base font-bold text-highlight-fg">{j.where} · continued</span>
          </span>
        ))}
      </div>

      {measured.pages > 1 && (
        // Under the board, never over it: a bar over the last column would hide a ticket's button.
        <nav aria-label="Pages of tickets" className="flex shrink-0 items-center justify-end gap-3 pt-2">
          <span className="text-lg text-fg-3">
            Page {shown + 1} of {measured.pages}
          </span>
          {shown > 0 && (
            <button type="button" onClick={() => setPage(0)} className={pagerButton(false)}>
              <ArrowLeftIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              Oldest
            </button>
          )}
          {/* Wherever there is a next page: a ticket that continues past this one has its rest there. */}
          {shown < measured.pages - 1 && (
            // Mustard when something new is past the screen: it asks to be looked at (tokens.md).
            <button type="button" onClick={() => setPage(shown + 1)} className={pagerButton(newBeyond > 0)}>
              {beyond.length > 0 ? moreText(beyond.length, newBeyond) : "Next page"}
              <ArrowRightIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
            </button>
          )}
        </nav>
      )}
    </div>
  );
}

const pagerButton = (asks: boolean) =>
  cx(
    "flex min-h-tap items-center gap-2 rounded-button border px-4 text-lg font-semibold",
    focusButton,
    asks ? "border-highlight bg-highlight text-highlight-fg" : "border-line-strong bg-raised hover:bg-raised-high ink:border-fg-muted",
  );
