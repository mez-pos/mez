// What the kitchen display works out (kitchen-display.md): which tickets
// are still to make, how late each is, what each says it is for, the
// all-day counts, and which ticket Recall would bring back. The board is
// the server's (ADR-090); this only reads it.

import { ApiError } from "../../../shared/api";
import type { KitchenBoardResponse, KitchenComingResponse, KitchenTicketResponse, ShiftState, StationResponse } from "../../../shared/api-types";
import { allergyWords } from "../../../shared/allergy";
import { orderNumberText } from "../../../shared/order-number";

/** A ticket's timer: calm, then waiting from the station's warn time, then late from its late time. */
export type TimerTone = "calm" | "waiting" | "late";

/** A station's two times, in minutes since a ticket was sent (ADR-447): Waiting from warn, Late from late. */
export interface KitchenTiming {
  readonly warn: number;
  readonly late: number;
}

/**
 * The two times in milliseconds. The server keeps 1 <= warn < late; should a
 * board say otherwise, Late is a minute at the least and Waiting half of it,
 * as before stations had their own (ADR-447), so a card still times.
 */
function timingMs(t: KitchenTiming): { warn: number; late: number } {
  const late = Math.max(t.late, 1) * 60_000;
  const warn = Number.isFinite(t.warn) && t.warn >= 0 && t.warn < t.late ? t.warn * 60_000 : late / 2;
  return { warn, late };
}

export function timerTone(elapsedMs: number, timing: KitchenTiming): TimerTone {
  const { warn, late } = timingMs(timing);
  if (elapsedMs >= late) return "late";
  if (elapsedMs >= warn) return "waiting";
  return "calm";
}

/**
 * How long until a ticket's timer changes its tone: to Waiting, then to Late.
 * Null once it is late, which it stays. A card asks again only then, so it is
 * not drawn again every second to find out (TECH-19).
 */
export function msToNextTone(elapsedMs: number, timing: KitchenTiming): number | null {
  const { warn, late } = timingMs(timing);
  // A time that is not a number has no next tone: asking again at once would spin.
  if (!Number.isFinite(elapsedMs) || !Number.isFinite(late) || elapsedMs >= late) return null;
  return Math.max(0, (elapsedMs >= warn ? late : warn) - elapsedMs);
}

/** The longest a card's tone goes without the clock read again. */
export const TONE_RECHECK_MS = 15_000;

/**
 * When a card reads its tone again: a little past the next change, so a
 * timer that fires a hair early does not read the old one, and never more
 * than TONE_RECHECK_MS off. A tablet asleep, or a clock set right, moves the
 * time without a timer firing; the digits read the clock every second, and
 * the card's colour must not lag them by minutes. Null once late.
 */
export function toneCheckIn(elapsedMs: number, timing: KitchenTiming): number | null {
  const wait = msToNextTone(elapsedMs, timing);
  return wait === null ? null : Math.min(wait + 50, TONE_RECHECK_MS);
}

/**
 * A card's look on the board (Phase 19 Task 13a, ADR-444): its stage while
 * it is in time, and its time once that asks first. Its head band's ground is
 * its word's: New the card's own, Preparing blue, Waiting mustard, Late red,
 * and the card edged in red with it (ADR-752, 4).
 */
export type CardTone = "fresh" | "preparing" | "waiting" | "late";

export function cardTone(stage: "fresh" | "preparing", tone: TimerTone): CardTone {
  return tone === "calm" ? stage : tone;
}

/** The card's one word, in its head band (ADR-752, 4): "New", "Preparing", "Waiting", "Late". */
export function stateWord(stage: "fresh" | "preparing", tone: TimerTone): "New" | "Preparing" | "Waiting" | "Late" {
  if (tone === "late") return "Late";
  if (tone === "waiting") return "Waiting";
  return stage === "fresh" ? "New" : "Preparing";
}

export interface HowFar {
  readonly stage: "fresh" | "preparing";
  readonly tone: TimerTone;
  /** How many portions are made, and of how many: voided ones are neither (dishProgress). */
  readonly completed: number;
  readonly total: number;
  /** The station has no Start (ADR-451): its tickets are New until they are ready. */
  readonly skipPreparing?: boolean;
}

/** A cook has it: it was started, or a dish of it is made, which begins it at a station with no Start (ADR-451). */
export function isBegun({ stage, completed }: Pick<HowFar, "stage" | "completed">): boolean {
  return stage === "preparing" || completed > 0;
}

/**
 * How far a ticket is, first in its source row (ADR-752, 4): "2 of 4 made" once a cook has it, and "Not
 * started" where Waiting or Late has taken New's place in the band. Nothing while it is New, which says it. A
 * dish ticked before Start counts as having it; and a station with no Start never says one was missed.
 */
export function madeText({ stage, tone, completed, total, skipPreparing = false }: HowFar): string {
  if (total === 0) return "";
  const begun = isBegun({ stage, completed });
  if (!begun && tone === "calm") return "";
  return begun || skipPreparing ? `${completed} of ${total} made` : "Not started";
}

/** A dish that is its name alone, no choice, note or VOID under it: it sits in the middle of its row (ADR-752, 5). */
export function plainDish(l: Pick<KitchenTicketResponse["lines"][number], "modifiers" | "notes" | "status">): boolean {
  return l.status !== "voided" && l.modifiers.length === 0 && l.notes.length === 0;
}

/** "0:42", "7:05", "1:02:09": minutes and seconds, hours when it comes to that. */
export function timerText(elapsedMs: number): string {
  const total = Math.max(0, Math.floor(elapsedMs / 1000));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = String(total % 60).padStart(2, "0");
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${s}` : `${m}:${s}`;
}

/** In the kitchen: new on the board, or picked up by a cook (ADR-175). Not yet on the pass. */
export function inKitchen(t: KitchenTicketResponse): boolean {
  return t.status === "fired" || t.status === "in_progress";
}

/**
 * Whether the board holds tickets: an order still open, made or on the pass,
 * which the tablet app does not update over (ADR-422). A board not yet read
 * may hold some.
 */
export function holdsTickets(board: KitchenBoardResponse | undefined): boolean {
  return board === undefined || board.tickets.length > 0;
}

/** The tickets still to make, oldest first. */
export function toMake(board: KitchenBoardResponse | undefined): KitchenTicketResponse[] {
  return (board?.tickets ?? []).filter(inKitchen).sort((a, b) => Date.parse(a.sent_at) - Date.parse(b.sent_at) || a.ticket_seq - b.ticket_seq);
}

/**
 * The board's three columns (D10, ADR-175): new tickets nobody has started,
 * those a cook is making, and those on the pass. All three are oldest first:
 * the first two as they should be made, and the pass with the plate waiting
 * longest on top, since a full pass hid it under the newest (EK-1, ADR-580).
 */
export interface BoardColumns {
  fresh: KitchenTicketResponse[];
  preparing: KitchenTicketResponse[];
  ready: KitchenTicketResponse[];
}

export function boardColumns(board: KitchenBoardResponse | undefined): BoardColumns {
  const making = toMake(board);
  const ready = (board?.tickets ?? []).filter((t) => t.status === "ready").sort(byPassed);
  return { fresh: making.filter((t) => t.status === "fired"), preparing: making.filter((t) => t.status === "in_progress"), ready };
}

/**
 * Which went on the pass first; at the same moment, the one sent first, and then by order and ticket, so the
 * order is the same on every screen (a ticket's seq counts within its own order, and says nothing of another's).
 */
function byPassed(a: KitchenTicketResponse, b: KitchenTicketResponse): number {
  return (
    Date.parse(a.ready_at ?? a.sent_at) - Date.parse(b.ready_at ?? b.sent_at) ||
    Date.parse(a.sent_at) - Date.parse(b.sent_at) ||
    a.order_id.localeCompare(b.order_id) ||
    a.ticket_seq - b.ticket_seq
  );
}

/**
 * The ticket put on the pass last, which Backspace brings back (ADR-450). Found, not the pass's first: the
 * pass lists the oldest first (EK-1).
 */
export function lastToPass(ready: readonly KitchenTicketResponse[]): KitchenTicketResponse | null {
  return ready.reduce<KitchenTicketResponse | null>((last, t) => (last === null || byPassed(t, last) > 0 ? t : last), null);
}

/** Whether the board, as read, has every one of these tickets of the order on its pass: a lost Served's key is kept only then. */
export function stillOnPass(board: KitchenBoardResponse | undefined, orderId: string, seqs: readonly number[]): boolean {
  const up = new Set((board?.tickets ?? []).filter((t) => t.order_id === orderId && t.status === "ready").map((t) => t.ticket_seq));
  return seqs.every((s) => up.has(s));
}

/**
 * Whether a station's own pass serves its tickets (EK-1, ADR-580): only where no expo station is in service,
 * since an expo serves what it sees (ADR-452) and a cook clearing the pass would take plates from under it.
 * Not before the menu is read: Served would come and go as it loads.
 */
export function servesOwnPass(stations: readonly Pick<StationResponse, "kind">[] | undefined): boolean {
  return stations !== undefined && !stations.some((s) => s.kind === "expo");
}

/** Where a ticket stands: new, being made, or on the pass. */
export type CardStage = "fresh" | "preparing" | "ready";

/** A ticket on the board's stage: New until a cook has it (ADR-175). */
export function stageOf(t: Pick<KitchenTicketResponse, "status">): "fresh" | "preparing" {
  return t.status === "in_progress" ? "preparing" : "fresh";
}

/**
 * The board's pages (Phase 19 Task 12a): the tickets flow down one column and
 * on into the next, and the columns past the screen's width are the next
 * page, at the same pitch (a page's width and one gap). Which page each ticket
 * starts on, from where the columns put it, and how many pages there are. A
 * board not yet measured is one page.
 */
export function boardPaging(starts: readonly number[], pageWidth: number, gap: number, contentWidth: number): { pages: number; pageOf: number[] } {
  const pitch = pageWidth + gap;
  if (pageWidth <= 0) return { pages: 1, pageOf: starts.map(() => 0) };
  // Up, never to the nearest: one column past the screen is a page of its own,
  // or its tickets would be past the edge with no way to them. The slack is a
  // fraction of a column, for widths measured to a fraction of a pixel.
  const pages = Math.max(1, Math.ceil((contentWidth + gap) / pitch - 0.02));
  // A pixel of slack: a column's start is measured to a fraction.
  return { pages, pageOf: starts.map((x) => Math.min(pages - 1, Math.max(0, Math.floor((x + 1) / pitch)))) };
}

/** A ticket where the browser put it: each of its parts and of its dishes, by its left edge from the first page's. */
export interface LaidTicket {
  readonly where: string;
  readonly parts: readonly number[];
  /** A row, and how many dishes it stands for: as "2 of 4 made" counts them, and none when voided. */
  readonly dishes: readonly { readonly left: number; readonly count: number }[];
}

/** A ticket cut by the end of a page: whose it is, and how many of its dishes are past the page. */
export interface GoesOn {
  readonly where: string;
  readonly dishes: number;
}

/**
 * The ticket each page ends in the middle of, by the page (KDS-44, ADR-761): one taller than a column, its rest on
 * the next page. At most one a page, since the tickets are one flow. One that goes on into a column of the same
 * page is not cut: the rest is beside it.
 */
export function goesOnPast(tickets: readonly LaidTicket[], pageWidth: number, gap: number): ReadonlyMap<number, GoesOn> {
  if (pageWidth <= 0) return new Map();
  // A pixel of slack, as boardPaging's.
  const pageAt = (left: number) => Math.floor((left + 1) / (pageWidth + gap));
  return new Map(
    tickets.flatMap(({ where, parts, dishes }) => {
      const pages = parts.map(pageAt);
      const last = Math.max(...pages);
      return [...new Set(pages)]
        .filter((page) => page < last)
        .map((page): [number, GoesOn] => [page, { where, dishes: dishes.reduce((sum, d) => sum + (pageAt(d.left) > page ? d.count : 0), 0) }]);
    }),
  );
}

/** What a ticket cut by the end of a page says at the cut; the page is counted from 1, as the pager counts it. */
export function goesOnText(dishes: number, page: number): string {
  return dishes > 0 ? `${dishes} more ${dishes === 1 ? "dish" : "dishes"}, page ${page}` : `Goes on, page ${page}`;
}

/**
 * The pages each ticket is seen on, any part of it, from where each of its parts is (KDS-45, ADR-762). A last page
 * with columns to spare scrolls only as far as there is board, so it still shows some of the page before: a ticket
 * there starts on that page and is in view on both.
 */
export function pagesInView(tickets: readonly (readonly number[])[], pageWidth: number, gap: number, contentWidth: number): number[][] {
  if (pageWidth <= 0) return tickets.map(() => [0]);
  const { pages } = boardPaging([], pageWidth, gap, contentWidth);
  const furthest = Math.max(0, contentWidth - pageWidth);
  const views = Array.from({ length: pages }, (_, page) => Math.min(page * (pageWidth + gap), furthest));
  // A pixel of slack, as boardPaging's.
  return tickets.map((parts) => views.flatMap((from, page) => (parts.some((left) => left >= from - 1 && left < from + pageWidth - 1) ? [page] : [])));
}

/** "4 more", "4 more · 1 new": the tickets past the screen, and how many of them just came (KDS-1). */
export function moreText(count: number, fresh: number, changed = 0, up = 0): string {
  const parts = [`${count} more`];
  if (fresh > 0) parts.push(count === 1 ? "new" : `${fresh} new`);
  // Changed since it was sent and not yet seen (ADR-446): as asking as a new one.
  if (changed > 0) parts.push(count === 1 ? "changed" : `${changed} changed`);
  // The expo's: all its food is on the pass, going cold (KDS-45).
  if (up > 0) parts.push(count === 1 ? "all up" : `${up} all up`);
  return parts.join(" · ");
}

/** Which of the pager's moves a page offers. */
export interface PagerSteps {
  /** All the way back, to the oldest: from any page but the first. */
  readonly oldest: boolean;
  /** One page back: from the third page on. On the second it is Oldest, and one move has one button. */
  readonly back: boolean;
  /** On to the next page, where there is one. */
  readonly next: boolean;
}

/**
 * The pager's moves on the page in view, counted from 0, of so many (EK-3,
 * ADR-584): a rush is three to five pages, and from the third, Oldest alone
 * lost the page just left. A page past the last, as the board shrinks under
 * it, steps back and never on.
 */
export function pagerSteps(shown: number, pages: number): PagerSteps {
  return { oldest: shown > 0, back: shown > 1, next: shown < pages - 1 };
}

/** What a ticket on the pass holds, on one line: "1× Avocado toast · 2× Egg bhurji toast". */
export function passLines(t: Pick<KitchenTicketResponse, "lines">): string {
  return t.lines
    .filter((l) => l.status !== "voided")
    .map((l) => `${l.qty}× ${l.name}`)
    .join(" · ");
}

/** A dish on the pass that carries an allergy, and the allergies' words (EK-2, ADR-581). */
export interface PassAllergy {
  readonly dish: string;
  readonly allergies: readonly string[];
}

/**
 * The dishes on a ticket that carry an allergy, for the pass and Done today (EK-2, ADR-581): the plate a
 * runner must not hand to the wrong guest. A voided dish is not made, and is not run. One allergy offered by
 * two groups is said once.
 */
export function passAllergies(t: Pick<KitchenTicketResponse, "lines">): PassAllergy[] {
  return t.lines
    .filter((l) => l.status !== "voided")
    .map((l) => {
      const words = l.modifiers.filter((m) => m.kind === "allergy").map((m) => allergyWords(m.name));
      return { dish: l.name, allergies: words.filter((w, i) => words.findIndex((x) => x.toLowerCase() === w.toLowerCase()) === i) };
    })
    .filter((a) => a.allergies.length > 0);
}

/** Whether a dish to run on the ticket carries an allergy: the dock's mark, and each card's name to a screen reader. */
export function hasAllergy(t: Pick<KitchenTicketResponse, "lines">): boolean {
  return t.lines.some((l) => l.status !== "voided" && l.modifiers.some((m) => m.kind === "allergy"));
}

/**
 * Why a line was voided, as the kitchen reads it on its chip, "VOID · changed
 * their mind" (Phase 19 Task 13b2, ADR-446): the till's reasons in a cook's
 * words, and any other code as its words. Null for none.
 */
export function voidWords(code: string | undefined): string | null {
  const words: Readonly<Record<string, string>> = {
    wrong_item: "wrong item",
    entered_twice: "entered twice",
    entered_in_error: "entered in error",
    guest_changed_mind: "changed their mind",
    kitchen_error: "kitchen error",
    walked_out: "walked out",
  };
  if (!code) return null;
  return words[code] ?? (code.replace(/_+/g, " ").trim() || null);
}

/** How a ticket leaves the pass, when that is not to a table it was ordered at. */
const leavesAs = { takeaway: "Takeaway", delivery: "Delivery" } as const;

/** Where an order came from, when not the till: a guest's phone, or a kiosk. */
const cameFrom: Partial<Readonly<Record<KitchenTicketResponse["channel"], string>>> = {
  qr_table: "From a phone",
  web: "From a phone",
  kiosk: "Kiosk",
};

/**
 * The card's source, in its chip row after the chips (Phase 19 Task 13a):
 * where the order came from, who it is for, how it leaves, and who sent it
 * (Task 13b2). "From a phone · 4 guests", "Counter · Meera", "Takeaway". "Counter" says here what the name no
 * longer does: the name is the daily number alone ("#0142"), which then holds
 * its row with the timer on a 240px card. An order from before numbers is
 * already named "Counter", and is not said twice. The card adds when it was
 * placed, where it has the room.
 */
export function sourceText(t: KitchenTicketResponse): string {
  const { what, by } = sourceParts(t);
  return [what, by].filter(Boolean).join(" · ");
}

/**
 * The same, with who sent it apart: the last part of the row, which is cut
 * short where the band has no room (ADR-752). `by` is null when no one did: a
 * guest's phone.
 */
export function sourceParts(t: KitchenTicketResponse): { what: string; by: string | null } {
  const atTable = Boolean(t.table || t.table_id);
  // A table's card is named by its table; its daily number comes first here, as its paper has both (EK-9).
  const number = atTable ? orderNumberText(t.number) : null;
  const guests = atTable && t.covers > 0 ? `${t.covers} ${t.covers === 1 ? "guest" : "guests"}` : null;
  const leaves = t.service === "dine_in" ? (atTable || t.number <= 0 ? null : "Counter") : leavesAs[t.service];
  return { what: [number, cameFrom[t.channel] ?? null, guests, leaves].filter(Boolean).join(" · "), by: t.sent_by || null };
}

/** "now", "2m", "1h 05m": how long ago, for a ticket on the pass. */
export function agoText(elapsedMs: number): string {
  const minutes = Math.max(0, Math.floor(elapsedMs / 60_000));
  if (minutes === 0) return "now";
  return minutes < 60 ? `${minutes}m` : `${Math.floor(minutes / 60)}h ${String(minutes % 60).padStart(2, "0")}m`;
}

export interface ComingRow {
  /** The order and its course: a list key. */
  id: string;
  /** "T4", or a counter order's daily number alone, "#0142", as its card has it: in the panel's column "Counter" cut the number off. */
  where: string;
  /** "Mains", or "Course 2" for a course the menu no longer names. */
  course: string;
  /** "1 × Butter chicken, 2 × Dal". */
  items: string;
}

/**
 * Coming next (ADR-181): the courses held back for this station, as the
 * server lists them, worded. Which course it is tells a cook what the
 * waiter will fire; the dishes tell them what to have ready.
 */
export function comingRows(coming: readonly KitchenComingResponse[], courseName: (course: number) => string | null): ComingRow[] {
  return coming.map((c) => ({
    id: `${c.order_id}-${c.course}`,
    where: whereParts(c).main,
    course: courseName(c.course) ?? `Course ${c.course}`,
    items: c.lines.map((l) => `${l.qty} × ${l.name}`).join(", "),
  }));
}

type Where = Pick<KitchenTicketResponse, "table" | "table_id" | "number">;

export interface WhereParts {
  /** "Counter" for a counter order, said smaller; null for a table. */
  lead: string | null;
  /** What a runner reads first: "T4", "T4 + T7", "Table 4", or the order's daily number, "#0142". */
  main: string;
}

/**
 * Where a ticket goes, in the card's two sizes. A counter order's daily
 * number is what tells two of them apart and what the counter calls
 * (ADR-431), so it takes the big type and "Counter" the smaller: the pair
 * then fits a 1024 display's column on one line (ADR-381). One from before
 * numbers is just "Counter": never its ord_ id.
 */
export function whereParts(t: Where): WhereParts {
  if (t.table) return { lead: null, main: t.table };
  if (t.table_id) return { lead: null, main: `Table ${t.table_id}` };
  const number = orderNumberText(t.number);
  return number ? { lead: "Counter", main: number } : { lead: null, main: "Counter" };
}

/**
 * Whether every dish on a ticket was voided after it was sent (KDS-43,
 * ADR-533): nothing to make. It stays on the board, calm, its button Clear,
 * so the cancel is seen before it goes; it never turns Late, and the late
 * reminder does not count it.
 */
export function allVoided(t: Pick<KitchenTicketResponse, "lines">): boolean {
  return t.lines.length > 0 && t.lines.every((l) => l.status === "voided");
}

/** What a station has on its hands, in tickets (ADR-752, 9): how many to make, and of them how many late and waiting. */
export interface BoardLoad {
  readonly toMake: number;
  readonly late: number;
  readonly waiting: number;
}

/**
 * The load now, by the station's own two times: each ticket in the kitchen is calm, Waiting or Late as its card
 * is, never two of them. One whose every dish was voided has nothing to make, so it is none of these (KDS-43,
 * ADR-533). The late reminder goes by the same count (ADR-448).
 */
export function boardLoad(tickets: readonly KitchenTicketResponse[], now: number, timing: KitchenTiming): BoardLoad {
  const tones = tickets.filter((t) => inKitchen(t) && !allVoided(t)).map((t) => timerTone(now - Date.parse(t.sent_at), timing));
  return { toMake: tones.length, late: tones.filter((t) => t === "late").length, waiting: tones.filter((t) => t === "waiting").length };
}

/** Where a ticket goes: "T4", "T4 + T7", or "Counter · #0142" for a counter order. */
export function whereText(t: Where): string {
  const { lead, main } = whereParts(t);
  return lead ? `${lead} · ${main}` : main;
}

export interface AllDay {
  readonly name: string;
  readonly qty: number;
}

/** How many of each dish are still to make, most first, then by name: not a voided one, nor one done (ADR-449). */
export function allDay(tickets: readonly KitchenTicketResponse[]): AllDay[] {
  const counts = new Map<string, number>();
  for (const t of tickets) {
    if (!inKitchen(t)) continue;
    for (const l of t.lines) {
      if (l.status === "voided" || l.done) continue;
      counts.set(l.name, (counts.get(l.name) ?? 0) + l.qty - (l.done_units?.length ?? 0));
    }
  }
  return [...counts].map(([name, qty]) => ({ name, qty })).sort((a, b) => b.qty - a.qty || a.name.localeCompare(b.name));
}

/** Every portion still to make, over the whole of All day. */
export function allDayPortions(counts: readonly AllDay[]): number {
  return counts.reduce((sum, c) => sum + c.qty, 0);
}

/** Where the station chosen on this device is kept: a display stays on its station. */
export const stationKey = "mez.kitchen.station";

export function readStation(storage: Pick<Storage, "getItem"> | null): string | null {
  try {
    const v = storage?.getItem(stationKey) ?? null;
    return v && /^[a-z0-9_-]{1,40}$/.test(v) ? v : null;
  } catch {
    return null;
  }
}

/** How long the board may go without the server before it says it may be out of date (KDS-2, ADR-391). */
export const STALE_AFTER_MS = 10_000;

/**
 * What the board says once the server has been silent for STALE_AFTER_MS or
 * more: a board that looks live while it is not loses tickets. Null while it
 * is live, or silent for less.
 */
export function staleText(downForMs: number | null): string | null {
  if (downForMs === null || downForMs < STALE_AFTER_MS) return null;
  const seconds = Math.floor(downForMs / 1000);
  const minutes = Math.floor(seconds / 60);
  const how = seconds < 120 ? `${seconds} seconds` : `${minutes} minutes`;
  return `Not up to date: no word from the server for ${how}. New tickets may be missing.`;
}

/** How long after the board moves its buttons take no tap (KDS-3, ADR-391). */
export const HOLD_AFTER_MOVE_MS = 700;

/** A tap this soon after the board moved is a double tap landing on the card that slid under it. */
export function tapHeld(movedAt: number, now: number = Date.now()): boolean {
  return now - movedAt < HOLD_AFTER_MOVE_MS;
}

/** How long a card says New after it arrives (KDS-1, ADR-391). */
export const NEW_FOR_MS = 60_000;

/** Whether a ticket that arrived at `arrivedAt` still says New. One there when the board was first read never does. */
export function isNewTicket(arrivedAt: number | undefined, now: number): boolean {
  return arrivedAt !== undefined && now - arrivedAt < NEW_FOR_MS;
}

/**
 * How long a ticket's landing frame stays on its card (EK-8, ADR-594): its fade (`animate-land`, 3 s in
 * tailwind.preset.ts) and a second more, since the board's clock steps each second and the arrival is noted at
 * its last step. Faded out, the frame waits unseen to be taken off; taken off early, it would vanish half seen.
 */
export const LAND_MS = 4500;

/**
 * Whether a ticket that came to the board at `landedAt` is landing: once, as it comes; one there at the first
 * read never is. A clock put back does not hold a frame on.
 */
export function isLanding(landedAt: number | undefined, now: number): boolean {
  if (landedAt === undefined) return false;
  const age = now - landedAt;
  return age >= 0 && age < LAND_MS;
}

/**
 * What an empty board says (EK-8, ADR-594): `otherwise` while the venue takes orders, and why nothing
 * comes while it does not, since a ticket is sent only in an open shift whose drawer is not counted.
 */
export function emptyBoardText(shift: ShiftState | undefined, otherwise: string): string {
  if (shift === "none") return "No shift is open: no orders come until the till opens one.";
  if (shift === "counted") return "The day is being closed: the drawer is counted, and no more orders come.";
  return otherwise;
}

/** A move that did not go through, in the kitchen's words: where the ticket goes, and what to do (KDS-14, ADR-391). */
export function moveFailure(err: unknown, where: string): string {
  if (err instanceof ApiError) {
    if (err.unreachable) return `${where} did not move: no answer from the server. Tap again.`;
    if (err.code === "invalid_transition") return `${where} has already moved on another screen.`;
    if (err.code === "ticket_not_found") return `${where} is no longer on the board.`;
    return `${where} did not move: the server refused it. Tap again, or tell the manager.`;
  }
  return `${where} did not move. Tap again.`;
}

/**
 * A dish's done that did not take, in the kitchen's words, naming the dish
 * and where it goes (ADR-449): "Masala dosa on T4 changed on another
 * screen."
 */
export function lineFailure(err: unknown, dish: string, where: string): string {
  if (err instanceof ApiError) {
    if (err.unreachable) return `${dish} on ${where} was not marked: no answer from the server. Tap again.`;
    // The same answer for a dish already marked and a ticket already gone to the pass: both happened elsewhere.
    if (err.code === "invalid_transition") return `${dish} on ${where} changed on another screen.`;
    if (err.code === "ticket_not_found" || err.code === "line_not_found" || err.code === "line_not_active")
      return `${dish} on ${where} is no longer on the board.`;
    return `${dish} on ${where} was not marked: the server refused it. Tap again, or tell the manager.`;
  }
  return `${dish} on ${where} was not marked. Tap again.`;
}

/** The board could not be read, in the kitchen's words: it reads again by itself (KDS-14). */
export function readFailure(err: unknown): string {
  if (err instanceof ApiError && err.unreachable) return "The tickets could not be read: no answer from the server. Trying again.";
  return "The tickets could not be read. Trying again.";
}

/**
 * What tells a later send from an order's first at the station (KDS-12,
 * ADR-392): its course, when that is a later one ("Mains", "Course 2"), or
 * "Add-on" for a later send of the same course. Nothing for the first.
 */
export function ticketChip(t: Pick<KitchenTicketResponse, "round" | "lines">, courseName: (course: number) => string | null): string | null {
  const course = Math.max(0, ...t.lines.filter((l) => l.status !== "voided").map((l) => l.course));
  if (course > 1) return courseName(course) ?? `Course ${course}`;
  return t.round > 1 ? "Add-on" : null;
}
