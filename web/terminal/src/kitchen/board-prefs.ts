// The choices a kitchen display keeps for itself (the Display sheet): espresso
// night, the chime for a new ticket, and whether a table's tickets are kept
// together. They are the device's, like its station: a display on a wall has
// nobody signed in to keep them for. How tickets move (Skip preparing, Ready
// with the last dish) is the station's, on its board (KDS-20, ADR-451): a
// screen moved from the bar to the kitchen does not take the bar's way with it.

import type { KitchenTicketResponse } from "../../../shared/api-types";

export interface BoardPrefs {
  /** Espresso night (D11): the dark ground, for a dim pass. */
  night: boolean;
  /** A chime when a new ticket arrives. */
  sound: boolean;
  /** A table's tickets sit together in each column. */
  groupByTable: boolean;
  /** While any ticket is late, three low notes every minute, with sound on (ADR-448). */
  lateReminder: boolean;
}

/**
 * A display starts on espresso night, with its chime on, in the order tickets
 * were sent. Night is the kitchen's surface (tokens.md): a bright screen over
 * a hot pass is the wrong tool. A silent board loses tickets, so sound is on
 * until a kitchen turns it off (ADR-381, ADR-391, over ADR-177).
 */
export const defaultPrefs: BoardPrefs = { night: true, sound: true, groupByTable: false, lateReminder: true };

export const prefsKey = "mez.kitchen.prefs";

/**
 * Written with the choices. Choices kept before it (ADR-391) had sound off
 * because that was the default, not because anyone chose it: read, they keep
 * their night and grouping and take the new default for sound.
 */
export const prefsVersion = 2;

/** The choices kept on this device; anything unreadable or missing is the default. A Skip preparing kept before it was the station's is left unread. */
export function readPrefs(storage: Pick<Storage, "getItem"> | null): BoardPrefs {
  try {
    const raw: unknown = JSON.parse(storage?.getItem(prefsKey) ?? "null");
    if (typeof raw !== "object" || raw === null) return defaultPrefs;
    const kept = raw as Record<string, unknown>;
    const flag = (key: keyof BoardPrefs) => (typeof kept[key] === "boolean" ? kept[key] : defaultPrefs[key]);
    const sound = kept.v === prefsVersion ? flag("sound") : defaultPrefs.sound;
    return { night: flag("night"), sound, groupByTable: flag("groupByTable"), lateReminder: flag("lateReminder") };
  } catch {
    return defaultPrefs;
  }
}

/** Keeps the choices. A device that blocks storage keeps them until it reloads. */
export function writePrefs(storage: Pick<Storage, "setItem"> | null, prefs: BoardPrefs): void {
  try {
    storage?.setItem(prefsKey, JSON.stringify({ ...prefs, v: prefsVersion }));
  } catch {
    // Storage blocked: the choice lasts until the page is reloaded.
  }
}

/** The surface a choice of night puts the page on (tokens.md). */
export function surfaceOf(prefs: BoardPrefs): "ink" | "paper" {
  return prefs.night ? "ink" : "paper";
}

/**
 * A column with each order's tickets together: an order takes the place of
 * its first ticket, and its later ones follow it. A table sent to twice is
 * then plated as one. The order of the column is otherwise kept.
 */
export function groupByTable(tickets: readonly KitchenTicketResponse[]): KitchenTicketResponse[] {
  const firstAt = new Map<string, number>();
  tickets.forEach((t, i) => {
    if (!firstAt.has(t.order_id)) firstAt.set(t.order_id, i);
  });
  return tickets
    .map((t, i) => ({ t, i }))
    .sort((a, b) => (firstAt.get(a.t.order_id) ?? 0) - (firstAt.get(b.t.order_id) ?? 0) || a.i - b.i)
    .map(({ t }) => t);
}

/** A ticket's name on this board: its order and its number on it. */
export const ticketId = (t: Pick<KitchenTicketResponse, "order_id" | "ticket_seq">): string => `${t.order_id}-${t.ticket_seq}`;

/**
 * The new tickets that were not on the board at the last look. Null before
 * the first look: a display that has just been turned on does not chime for
 * a board that was already full.
 */
export function arrivals(seen: ReadonlySet<string> | null, fresh: readonly KitchenTicketResponse[]): string[] {
  if (seen === null) return [];
  return fresh.map(ticketId).filter((id) => !seen.has(id));
}

/** When each ticket in New Orders arrived, as far as this board has seen: none for those there at its first read. */
export interface Arrived {
  readonly seen: ReadonlySet<string> | null;
  readonly at: ReadonlyMap<string, number>;
  /**
   * When each ticket in New Orders first came to the board, for its landing (EK-8, ADR-594): one back from
   * Preparing or the pass (an Undo, a Recall) was on the board at the last read, and does not land again.
   */
  readonly landed: ReadonlyMap<string, number>;
  /** Every ticket on the board at the last read, in any column. */
  readonly onBoard: ReadonlySet<string>;
}

export const noArrivals: Arrived = { seen: null, at: new Map(), landed: new Map(), onBoard: new Set() };

/**
 * The arrivals once New Orders reads `fresh` at `now`, the board holding `board` (every column): the new ones
 * noted, the ones gone from it dropped (KDS-1, ADR-391). A new one that was not on the board at all lands
 * (EK-8): one back in New Orders says New again, and does not land twice.
 */
export function noteArrivals(prev: Arrived, fresh: readonly KitchenTicketResponse[], now: number, board: readonly KitchenTicketResponse[] = fresh): Arrived {
  const ids = new Set(fresh.map(ticketId));
  const at = new Map([...prev.at].filter(([id]) => ids.has(id)));
  const landed = new Map([...prev.landed].filter(([id]) => ids.has(id)));
  for (const id of arrivals(prev.seen, fresh)) {
    at.set(id, now);
    if (!prev.onBoard.has(id)) landed.set(id, now);
  }
  return { seen: ids, at, landed, onBoard: new Set(board.map(ticketId)) };
}

/** Each voided line on the board, by its order and line: a line's id is its order's own (KDS-13). */
export function voidedKeys(tickets: readonly KitchenTicketResponse[]): Set<string> {
  const keys = new Set<string>();
  for (const t of tickets) for (const l of t.lines) if (l.status === "voided") keys.add(`${t.order_id}:${l.id}`);
  return keys;
}

/** The lines voided since the board was last read; none at the first read, whatever it holds (ADR-392). */
export function newlyVoided(seen: ReadonlySet<string> | null, tickets: readonly KitchenTicketResponse[]): string[] {
  if (seen === null) return [];
  return [...voidedKeys(tickets)].filter((k) => !seen.has(k));
}

/**
 * Each ticket on the board and its last change since it was sent, 0 for none
 * (ADR-446): every ticket, so a first change is told from a ticket not seen.
 */
export function changeMarks(tickets: readonly KitchenTicketResponse[]): Map<string, number> {
  return new Map(tickets.map((t) => [ticketId(t), t.changed_seq ?? 0]));
}

/**
 * The tickets changed since the board was last read (ADR-448): a line voided
 * or noted, or the order noted, after it was sent. Not one the board had not
 * seen before (a ticket recalled from the pass comes back as it is); none at
 * the first read. The board plays a void's fall over a change's knock.
 */
export function newlyChanged(seen: ReadonlyMap<string, number> | null, tickets: readonly KitchenTicketResponse[]): string[] {
  if (seen === null) return [];
  return tickets
    .filter((t) => {
      const before = seen.get(ticketId(t));
      return before !== undefined && (t.changed_seq ?? 0) > before;
    })
    .map(ticketId);
}

/**
 * The tickets that were on the board at its last read (`before`, their ids):
 * a ticket recalled from the pass comes back with lines voided an hour ago,
 * which are not news (ADR-448). All of them at the first read, whose sounds
 * are kept back anyway.
 */
export function stillOnBoard(tickets: readonly KitchenTicketResponse[], before: ReadonlySet<string> | null): KitchenTicketResponse[] {
  return before === null ? [...tickets] : tickets.filter((t) => before.has(ticketId(t)));
}

/** How often the late reminder sounds while any ticket is late (ADR-448). */
export const LATE_REMINDER_MS = 60_000;

/**
 * Whether the late reminder is due (ADR-448): at once when a ticket has just
 * turned late (more are late than at the last look), then every minute while
 * any is. Not at the first look (`before` null): a display turned on to a late
 * board waits its minute, as it waits a new ticket's chime.
 */
export function lateReminderDue(before: number | null, late: number, sinceLastMs: number): boolean {
  if (before === null || late === 0) return false;
  return late > before || sinceLastMs >= LATE_REMINDER_MS;
}

/**
 * How a station's tickets are laid out on this display (ADR-743): the paged flow with the pass in its dock, a lane
 * a stage, or every ticket on one screen that scrolls. The device's own choice, as the rest under Display are.
 */
export const boardLayouts = ["Paged", "Lanes", "Cards"] as const;
export type BoardLayout = (typeof boardLayouts)[number];

export function readLayout(storage: Pick<Storage, "getItem"> | null): BoardLayout {
  try {
    const value = storage?.getItem("mez.kitchen.layout");
    return boardLayouts.find((layout) => layout === value) ?? "Paged";
  } catch {
    return "Paged";
  }
}

export function writeLayout(storage: Pick<Storage, "setItem"> | null, layout: BoardLayout) {
  try {
    storage?.setItem("mez.kitchen.layout", layout);
  } catch {
    // The current session can still switch layouts.
  }
}

/**
 * The size of a ticket's card on this display (ADR-752), every part of it together: chosen for how far off the
 * display is read, so it is the display's own. Each is a set of `--ticket-*` tokens (ticket-sizes.css).
 */
export const ticketSizes = ["compact", "regular", "far"] as const;
export type TicketSize = (typeof ticketSizes)[number];

/** Where ADR-743's dish size was kept, a per cent ("130"): no size now, so a display that kept one starts on Regular. */
const TICKET_SIZE_KEY = "mez.kitchen.font";

/** The size kept on this device, or Regular where there is none or it is no size offered. */
export function readTicketSize(storage: Pick<Storage, "getItem"> | null): TicketSize {
  try {
    const stored = storage?.getItem(TICKET_SIZE_KEY);
    return ticketSizes.find((size) => size === stored) ?? "regular";
  } catch {
    return "regular";
  }
}

export function writeTicketSize(storage: Pick<Storage, "setItem"> | null, size: TicketSize) {
  try {
    storage?.setItem(TICKET_SIZE_KEY, size);
  } catch {
    // The current session keeps the size.
  }
}

/** Where All day's panel, open or shut, is kept: the display's own, as its ticket size is. */
const ALL_DAY_KEY = "mez.kitchen.allday";

/** Whether a cook here opened All day's panel or shut it, or null where nobody has yet. */
export function readAllDay(storage: Pick<Storage, "getItem"> | null): boolean | null {
  try {
    const stored = storage?.getItem(ALL_DAY_KEY);
    return stored === "open" ? true : stored === "shut" ? false : null;
  } catch {
    return null;
  }
}

export function writeAllDay(storage: Pick<Storage, "setItem"> | null, open: boolean): void {
  try {
    storage?.setItem(ALL_DAY_KEY, open ? "open" : "shut");
  } catch {
    // Storage blocked: the choice lasts until the page is reloaded.
  }
}

/** All day is open as it was left, and where nobody has touched it, open on a screen wide enough to spare the column (ADR-752, 9). */
export function allDayShown(kept: boolean | null, wide: boolean): boolean {
  return kept ?? wide;
}

/** How many portions a ticket has to make, and how many are made: a voided dish is neither. */
export function dishProgress(ticket: Pick<KitchenTicketResponse, "lines">) {
  let total = 0;
  let completed = 0;
  for (const line of ticket.lines) {
    if (line.status === "voided") continue;
    total += line.qty;
    completed += line.done ? line.qty : (line.done_units?.length ?? 0);
  }
  return { total, completed };
}

type DishLine = KitchenTicketResponse["lines"][number];

/**
 * A line of this many or more is one row with a count, and a shorter one a row a portion: two, so a line of the
 * order is a row whatever its number (ADR-753, over ADR-749's five).
 */
export const COUNTED_FROM = 2;

/** The count of a line of two or more, on its one row. */
export interface PortionCount {
  /** How many are made; 0 where none is said to be (`total`). */
  made: number;
  /** The portion a tap marks made, the first still to make, or null with none left. */
  next: number | null;
  /** The portion taken back, the last made, or null with none made. */
  last: number | null;
  /** Only how many there are is said, not how many are made: on the pass, and of a voided line. */
  total: boolean;
}

/**
 * A row of a ticket: one portion of a dish, which of them it is, from 1, and of how many; or, with `count`, a
 * whole line of two or more. `row` tells its rows apart for React, and stays as a line's portions are ticked.
 */
export type Portion = DishLine & { unit: number; of: number; count: PortionCount | null; row: string };

/**
 * A ticket's dishes, a line of the order a row (ADR-753): one of a dish is ticked, and two or more are one row with
 * its count, ticked up a portion a tap, each portion numbered from 1 as the server numbers them (ADR-742). On the
 * pass (`ready`) none is marked done: the ticket is, and its dishes with it, ticked first or not, so a mark on some
 * would read as the rest still to make.
 */
export function portions(lines: readonly DishLine[], ready = false): Portion[] {
  return lines.flatMap((line): Portion[] => {
    const completed = new Set(line.done_units);
    const made = (unit: number) => !ready && (line.done || completed.has(unit));
    const units = Array.from({ length: line.qty }, (_, index) => index + 1);
    if (line.qty >= COUNTED_FROM) {
      const done = units.filter(made);
      const next = units.find((unit) => !made(unit)) ?? null;
      const total = ready || line.status === "voided";
      const count: PortionCount = { made: done.length, next: total ? null : next, last: total ? null : (done.at(-1) ?? null), total };
      return [{ ...line, unit: next ?? line.qty, of: line.qty, done: done.length === line.qty, count, row: `${line.id}-all` }];
    }
    return units.map((unit) => ({ ...line, qty: 1, unit, of: line.qty, done: made(unit), count: null, row: `${line.id}-${unit}` }));
  });
}

/** How many of a row are made: what its box shows. None where nothing is said to be made, on the pass or voided. */
export function madeOf(l: Portion): "none" | "some" | "all" {
  if (l.status === "voided" || l.count?.total) return "none";
  if (l.done) return "all";
  return l.count && l.count.made > 0 ? "some" : "none";
}

/** What a screen reader hears after a counted row's name, ", 1 of 3 made"; one of a dish is a box that says itself. */
export function madeSaid(l: Portion): string {
  return l.count && !l.count.total ? `, ${l.count.made} of ${l.of} made` : "";
}

/** The chip beside a name where there is no box, for someone who may only look: "Done", or "1 done" of a few. */
export function doneChip(l: Portion): string | null {
  const made = madeOf(l);
  if (made === "none") return null;
  return made === "all" ? "Done" : `${l.count?.made ?? 0} done`;
}
