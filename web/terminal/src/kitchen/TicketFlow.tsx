// The board (K1; Phase 19 Task 12a, ADR-442): one flow of the tickets to make,
// oldest first, down a column and on into the next, as many columns as the
// width holds on the `--ticket` floor (the display's own size's: 190, 236 or
// 300px, tokens.md, ADR-752), each card as tall as what it holds. A card is
// kept whole in its column; one taller than a column goes on into the next,
// marked "T6 · continued" where it picks up (Toast's CONTINUED), and "3 more
// dishes, page 2" where the end of a page cuts it, so half an order is never
// read as the whole (KDS-44, ADR-761). The columns past the screen are the
// next page: the board pages rather than scrolls, with "4 more" under it, and
// the oldest are always on the first, where an idle board goes back after a
// minute. ADR-091's three columns retire: a ticket's state is on its card.
//
// The columns are the browser's (CSS multi-column, `column-fill: auto`): it
// lays the tickets out. This only measures where they fell, to count the
// pages and where each ticket starts, to mark a ticket that goes on and where
// it continues, and to say when anything moved, so a tap that lands as the
// board reflows is not taken (KDS-3). Which page is shown is the board's, and so is the pager
// (BoardPager), which sits in the dock, never under the tickets, where it
// would cost them a row (Task 12b, ADR-443; ADR-752).

import { ArrowLeftIcon, ArrowLeftToLineIcon, ArrowRightIcon } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { ticketId } from "./board-prefs";
import { AllergyGlyph } from "./card-parts";
import { goesOnChip, goesOnQuiet } from "./card-styles";
import { GlyphWord, glyphWordPad } from "./Dock";
import type { UpElsewhere } from "./expo-logic";
import { boardPaging, goesOnPast, goesOnText, hasAllergy, moreText, pagerSteps, pagesInView, whereParts, type GoesOn } from "./kitchen-logic";

/** Where a ticket that continues picks up again, in the board's box. */
interface Join {
  readonly key: string;
  readonly where: string;
  /** The ticket carries an allergy: said again here, where its head is out of sight (KDS-55). */
  readonly allergy: boolean;
  readonly left: number;
  readonly top: number;
  readonly width: number;
}

/** The foot of a part whose ticket goes on, in the board's box. */
interface Cut {
  readonly key: string;
  readonly left: number;
  readonly bottom: number;
  readonly width: number;
  /** Said where the end of the page cuts it; null where the rest is in the next column, in view. */
  readonly past: string | null;
}

interface Measured {
  readonly pages: number;
  /** The ticket each page cuts, by the page. */
  readonly goesOn: ReadonlyMap<number, GoesOn>;
  /** The feet of the parts that go on, on the page in view. */
  readonly cuts: readonly Cut[];
  /** The page each ticket starts on, by its id. */
  readonly pageOf: ReadonlyMap<string, number>;
  /** The pages each ticket is seen on, by its id. */
  readonly pagesOf: ReadonlyMap<string, readonly number[]>;
  /** The fragments of tickets that continue, on the page in view. */
  readonly joins: readonly Join[];
  /** The tickets taller than a column, by their id: they fill from where they start. */
  readonly long: ReadonlySet<string>;
  /** Where every card sits, as one string: when it changes, the board moved under a finger. */
  readonly layout: string;
}

const unmeasured: Measured = { pages: 1, goesOn: new Map(), cuts: [], pageOf: new Map(), pagesOf: new Map(), joins: [], long: new Set(), layout: "" };

const asText = (m: Measured) => JSON.stringify([m.layout, m.pages, [...m.goesOn], m.cuts, [...m.pageOf], [...m.pagesOf], m.joins, [...m.long]]);
const sameMeasure = (a: Measured, b: Measured) => asText(a) === asText(b);

/**
 * How the board pages: how many pages, the page each ticket starts on and the pages it is seen on, by its id, and
 * the ticket each page cuts.
 */
export interface Paging {
  readonly pages: number;
  readonly pageOf: ReadonlyMap<string, number>;
  readonly pagesOf: ReadonlyMap<string, readonly number[]>;
  readonly goesOn: ReadonlyMap<number, GoesOn>;
}

/** A board not yet measured: one page. */
export const onePage: Paging = { pages: 1, pageOf: new Map(), pagesOf: new Map(), goesOn: new Map() };

/** The blocks a card is never cut inside: its head, its note and each dish. */
const WHOLE_BLOCKS = "header, header + span, li";
/** The most a cut can swallow: the margin over an expo's station, which a column does not draw at its top. */
const MARGIN_AT_CUT = 8;

/**
 * How tall a card would be in one piece: its parts together, less what is there only because it is cut, the strips
 * and the room a dish that did not fit left over each foot. With those in, a card once cut would stay cut in a
 * column that has room for it. Never less than it is, or it would be made whole, not fit, and be cut again for ever.
 */
function heldHeight(place: HTMLElement): number {
  const parts = [...place.getClientRects()];
  const sum = parts.reduce((total, part) => total + part.height, 0);
  const card = place.firstElementChild;
  if (parts.length < 2 || !card) return sum;
  const style = getComputedStyle(card);
  const [over, under] = [parseFloat(style.paddingTop), parseFloat(style.paddingBottom)];
  const blocks = [...card.querySelectorAll(WHOLE_BLOCKS)].map((b) => b.getBoundingClientRect());
  return parts.slice(0, -1).reduce((total, part) => {
    const inPart = blocks.filter((b) => b.left >= part.left - 1 && b.left < part.right).map((b) => b.bottom);
    const unused = inPart.length > 0 ? Math.max(0, part.bottom - under - Math.max(...inPart)) : 0;
    return total - over - under - unused + MARGIN_AT_CUT;
  }, sum);
}

/** The feet of a long card's parts that are on the page in view and go on, as the page's own box sees them. */
function cutsOf(place: HTMLElement, at: DOMRect, past: string): Cut[] {
  // Not yet known to be long, its parts have no strip to say it in: it is measured again once they have.
  if (place.dataset.long === undefined) return [];
  const parts = [...place.getClientRects()];
  return parts.slice(0, -1).flatMap((part, i) => {
    if (part.left < at.left - 1 || part.left >= at.right - 1) return [];
    const restInView = (parts[i + 1]?.left ?? 0) < at.right - 1;
    return [
      {
        key: `${place.dataset.ticket ?? ""}-${i}`,
        left: part.left - at.left,
        bottom: part.bottom - at.top,
        width: part.width,
        past: restInView ? null : past,
      },
    ];
  });
}

interface TicketFlowProps {
  /** What the list is, for a screen reader: a station's tickets to make, or the expo's orders (ADR-453). */
  label?: string;
  /** A card's key, kept while the card is the same card: a ticket's, or the expo's order (ADR-454). */
  keyOf?: (t: KitchenTicketResponse) => string;
  /** Whether a card carries an allergy: its ticket's, or any of the expo's order. */
  allergyOf?: (t: KitchenTicketResponse) => boolean;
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

export function TicketFlow({
  label = "Tickets to make",
  keyOf = ticketId,
  allergyOf = hasAllergy,
  tickets,
  shown,
  empty,
  render,
  onPaging,
  onMoved,
}: TicketFlowProps) {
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
              allergy: c.dataset.allergy !== undefined,
              left: f.left - at.left,
              top: f.top - at.top,
              width: f.width,
            })),
        );
        const long = new Set(cards.filter((c) => heldHeight(c) > el.clientHeight + 1).map((c) => c.dataset.ticket ?? ""));
        const fromFirst = (r: DOMRect) => r.left - at.left + el.scrollLeft;
        const parts = cards.map((c) => [...c.getClientRects()].map(fromFirst));
        const seenOn = pagesInView(parts, el.clientWidth, gap, el.scrollWidth);
        const goesOn = goesOnPast(
          cards.map((c, i) => ({
            where: c.dataset.where ?? "",
            parts: parts[i] ?? [],
            dishes: [...c.querySelectorAll<HTMLElement>("[data-dishes]")].map((d) => ({
              left: fromFirst(d.getBoundingClientRect()),
              count: Number(d.dataset.dishes),
            })),
          })),
          el.clientWidth,
          gap,
        );
        const past = goesOnText(goesOn.get(shownRef.current)?.dishes ?? 0, shownRef.current + 2);
        const layout = cards
          .map((c) => {
            const r = c.getBoundingClientRect();
            return `${c.dataset.ticket ?? ""}:${Math.round(r.left - at.left + el.scrollLeft)}:${Math.round(r.top - at.top)}:${Math.round(r.height)}`;
          })
          .join("|");
        const next: Measured = {
          pages: paging.pages,
          goesOn,
          cuts: cards.flatMap((c) => cutsOf(c, at, past)),
          pageOf: new Map(cards.map((c, i) => [c.dataset.ticket ?? "", paging.pageOf[i] ?? 0])),
          pagesOf: new Map(cards.map((c, i) => [c.dataset.ticket ?? "", seenOn[i] ?? []])),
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
    // The display's ticket size (DisplaySheet.tsx) is a word on the page's main, outside this box: every card
    // changes height with it, and tickets pushed past the screen need their pager at once (ADR-743, ADR-752).
    const board = el.closest("main");
    if (board) changes.observe(board, { attributes: true, attributeFilter: ["data-ticket-size"] });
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
    paged.current({ pages: measured.pages, pageOf: measured.pageOf, pagesOf: measured.pagesOf, goesOn: measured.goesOn });
  }, [measured.pages, measured.pageOf, measured.pagesOf, measured.goesOn]);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <div className="relative min-h-0 flex-1">
        {tickets.length === 0 && <p className="py-10 text-center text-xl text-fg-3 short:py-6">{empty}</p>}
        <div
          ref={box}
          aria-label={label}
          role="list"
          // As many columns as the display's size leaves room for, upright too: at 640 wide, the narrowest
          // board there is, still two on Far. 8px between columns and between cards at every width (ADR-754).
          className="absolute inset-0 gap-x-2 overflow-hidden"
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
                data-allergy={allergyOf(t) ? "" : undefined}
                data-long={measured.long.has(id) ? "" : undefined}
                className={cx("group/ticket mb-2", measured.long.has(id) ? "break-inside-auto" : "break-inside-avoid")}
              >
                {render(t)}
              </div>
            );
          })}
        </div>
        {measured.joins.map((j) => (
          // Laid in the strip the card keeps at the top of each part after its first (TicketCard.tsx).
          <span key={j.key} aria-hidden="true" className="pointer-events-none absolute flex" style={{ left: j.left, top: j.top, width: j.width }}>
            <span className="mr-3 ml-3 mt-2.5 flex min-w-0 items-center gap-1.5">
              <span className="min-w-0 truncate rounded-tight bg-highlight px-2 py-0.5 text-base font-bold text-highlight-fg">{j.where} · continued</span>
              {j.allergy && <AllergyGlyph />}
            </span>
          </span>
        ))}
        {measured.cuts.map((c) => (
          // Laid in the strip the card keeps at the foot of each part (card-styles.ts). A screen reader reads the
          // ticket whole, wherever it is cut.
          <span
            key={c.key}
            aria-hidden="true"
            className="pointer-events-none absolute flex h-8 -translate-y-full items-center px-ticket-pad"
            style={{ left: c.left, top: c.bottom, width: c.width }}
          >
            {c.past !== null ? (
              <span className={goesOnChip}>{c.past}</span>
            ) : (
              <span className={goesOnQuiet}>
                Goes on
                <ArrowRightIcon strokeWidth={stroke.bold} className="size-[1.1em]" />
              </span>
            )}
          </span>
        ))}
      </div>
    </div>
  );
}

interface BoardPagerProps {
  pages: number;
  shown: number;
  /** The ticket the end of this page cuts, whose rest is on the next: "T6" (KDS-44). */
  rest: string | null;
  /** Tickets that start past the page in view, and how many of them came in the last minute. */
  beyond: number;
  newBeyond: number;
  /** Of them, how many changed since they were sent, unseen (ADR-446). */
  changedBeyond?: number;
  /** The expo's orders all up on a page not in view, by the button that leads to them (KDS-45). */
  up?: UpElsewhere;
  onOldest: () => void;
  /** One page back, offered from the third page (EK-3, ADR-584). */
  onBack: () => void;
  onNext: () => void;
}

/**
 * The board's pages: "Page 1 of 3", Oldest from a later page, Back one page
 * from the third (EK-3, ADR-584: in a rush of five pages Oldest alone lost the
 * page just left), and "4 more" ("4 more · 1 new" in mustard, KDS-1). Where the
 * page cuts a ticket it says that first, "Rest of T6 · 4 more", or "Rest of
 * T6" alone (KDS-44, ADR-761): "4 more" counts only other tickets. Upright
 * "T6 · 4 more", the words before it said to a screen reader. On the expo's
 * board an order all up out of view is said on the button that leads to it, in
 * mustard: "3 more · 1 all up", "Oldest · 1 all up" (KDS-45, ADR-762). Left to right as the
 * board runs: the oldest, a page back, on. In the dock, where under 1280px the two
 * steps back have their word under the arrow (KDS-58, ADR-771).
 */
export function BoardPager({ pages, shown, rest, beyond, newBeyond, changedBeyond = 0, up = noneUp, onOldest, onBack, onNext }: BoardPagerProps) {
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
    <nav ref={nav} aria-label="Pages of tickets" className="flex shrink-0 items-center gap-2 upright:gap-1.5">
      <span className="text-sm whitespace-nowrap text-fg-3">
        <span className="upright:sr-only">Page </span>
        {shown + 1} of {pages}
      </span>
      {steps.oldest && (
        // All the way back: the arrow to its line, so it is not read as the step beside it.
        <button type="button" onClick={step(onOldest)} className={cx(pagerButton(up.oldest > 0), glyphWordPad)}>
          <GlyphWord glyph={<ArrowLeftToLineIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />}>Oldest</GlyphWord>
          <UpThere up={up.oldest} />
        </button>
      )}
      {steps.back && (
        <button type="button" onClick={step(onBack)} className={cx(pagerButton(up.back > 0), glyphWordPad)}>
          <GlyphWord glyph={<ArrowLeftIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />}>Back</GlyphWord>
          <UpThere up={up.back} />
        </button>
      )}
      {steps.next && (
        // Mustard when something new, changed and unseen, or all up is past the screen: it asks to be looked at (tokens.md).
        <button type="button" onClick={step(onNext)} className={cx(pagerButton(newBeyond + changedBeyond + up.past > 0), "px-3")}>
          {rest !== null && (
            <span>
              <span className={beyond > 0 ? "upright:sr-only" : undefined}>Rest of </span>
              <span className="inline-block max-w-[6em] truncate align-bottom upright:max-w-[4em]">{rest}</span>
              {beyond > 0 && " ·"}
            </span>
          )}
          {beyond > 0 && moreText(beyond, newBeyond, changedBeyond, up.past)}
          {rest === null && beyond === 0 && "Next page"}
          <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
        </button>
      )}
    </nav>
  );
}

const noneUp: UpElsewhere = { oldest: 0, back: 0, past: 0 };

/** How many all up a step back leads to, beside its arrow and its word. */
function UpThere({ up }: { up: number }) {
  if (up === 0) return null;
  return (
    <span>
      <span aria-hidden="true" className="max-xl:hidden">
        ·{" "}
      </span>
      {up} all up
    </span>
  );
}

const pagerButton = (asks: boolean) =>
  cx(
    "flex min-h-tap min-w-tap shrink-0 items-center justify-center gap-1.5 whitespace-nowrap rounded-button border text-base font-semibold",
    focusButton,
    asks ? "border-highlight bg-highlight text-highlight-fg" : "border-line-strong bg-raised hover:bg-raised-high ink:border-fg-muted",
  );
