import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { KitchenBoardResponse, KitchenTicketResponse } from "../../../shared/api-types";
import preset from "../../../shared/tailwind.preset";
import {
  agoText,
  allDay,
  allDayPortions,
  allVoided,
  boardColumns,
  boardLoad,
  boardPaging,
  goesOnPast,
  goesOnText,
  lastToPass,
  moreText,
  pagesInView,
  pagerSteps,
  hasAllergy,
  passAllergies,
  passLines,
  plainDish,
  stageOf,
  holdsTickets,
  comingRows,
  isBegun,
  isNewTicket,
  isLanding,
  LAND_MS,
  emptyBoardText,
  cardTone,
  lineFailure,
  voidWords,
  madeText,
  moveFailure,
  msToNextTone,
  sourceParts,
  sourceText,
  toneCheckIn,
  TONE_RECHECK_MS,
  stateWord,
  readFailure,
  readStation,
  servesOwnPass,
  staleText,
  stillOnPass,
  tapHeld,
  ticketChip,
  timerText,
  timerTone,
  toMake,
  whereParts,
  whereText,
} from "./kitchen-logic";

const ticket = (extra: Partial<KitchenTicketResponse> = {}): KitchenTicketResponse => ({
  order_id: "ord_NMRNWWW1",
  number: 142,
  ticket_seq: 3,
  round: 1,
  station: "kitchen",
  status: "fired",
  sent_at: "2026-09-28T12:00:00Z",
  channel: "counter",
  service: "dine_in",
  covers: 2,
  notes: [],
  lines: [],
  ...extra,
});

const board = (tickets: KitchenTicketResponse[]): KitchenBoardResponse => ({
  station: "kitchen",
  tickets,
  stats: { sent: 0, in_kitchen: 0, ready: 0, average_seconds: 0 },
  coming: [],
  coming_more: 0,
  recall_minutes: 30,
  warn_after_minutes: 8,
  late_after_minutes: 20,
  skip_preparing: false,
  ready_when_done: false,
  shift: "open",
});

describe("timers", () => {
  it("escalate at half the late time, then at it", () => {
    // The station's own two times (ADR-447): a kitchen's 8 and 15.
    const kitchen = { warn: 8, late: 15 };
    expect(timerTone(7 * 60_000 + 59_000, kitchen)).toBe("calm");
    expect(timerTone(8 * 60_000, kitchen)).toBe("waiting");
    expect(timerTone(15 * 60_000, kitchen)).toBe("late");
    // A bar's 3 and 6: a coffee is late long before a dosa.
    expect(timerTone(4 * 60_000, { warn: 3, late: 6 })).toBe("waiting");
    expect(timerTone(6 * 60_000, { warn: 3, late: 6 })).toBe("late");
    // A board that says otherwise still times: Late a minute at the least, Waiting half of it.
    expect(timerTone(60_000, { warn: 0, late: 0 })).toBe("late");
    expect(timerTone(10 * 60_000, { warn: 25, late: 20 })).toBe("waiting");
    expect(timerTone(9 * 60_000, { warn: Number.NaN, late: 20 })).toBe("calm");
  });
  it("read as minutes and seconds", () => {
    expect(timerText(42_000)).toBe("0:42");
    expect(timerText(425_000)).toBe("7:05");
    expect(timerText(3_729_000)).toBe("1:02:09");
    expect(timerText(-5)).toBe("0:00");
  });
});

describe("the board", () => {
  it("holds the tablet app's update while it has a ticket, made or on the pass, or is not read", () => {
    expect(holdsTickets(undefined)).toBe(true);
    expect(holdsTickets(board([]))).toBe(false);
    expect(holdsTickets(board([ticket()]))).toBe(true);
    expect(holdsTickets(board([ticket({ status: "ready", ready_at: "2026-09-28T12:10:00Z" })]))).toBe(true);
  });

  const older = ticket({ ticket_seq: 5, sent_at: "2026-09-28T11:50:00Z" });
  const bumped = ticket({ ticket_seq: 7, status: "ready", ready_at: "2026-09-28T12:10:00Z" });
  const bumpedLater = ticket({ ticket_seq: 9, status: "ready", ready_at: "2026-09-28T12:12:00Z" });

  it("makes the fired tickets, oldest first", () => {
    expect(toMake(board([ticket(), bumped, older])).map((t) => t.ticket_seq)).toEqual([5, 3]);
    expect(toMake(undefined)).toEqual([]);
    // A ticket a cook has started is still to make: it stays on the board.
    const started = ticket({ ticket_seq: 8, status: "in_progress", sent_at: "2026-09-28T12:01:00Z", started_at: "2026-09-28T12:03:00Z" });
    expect(toMake(board([started, bumped])).map((t) => t.ticket_seq)).toEqual([8]);
    expect(allDay([{ ...started, lines: [{ id: 1, name: "Upma", qty: 2, course: 1, modifiers: [], notes: [], status: "active", done: false }] }])).toEqual([
      { name: "Upma", qty: 2 },
    ]);
  });

  it("sorts the board into new, preparing and ready", () => {
    const started = ticket({ ticket_seq: 8, status: "in_progress", sent_at: "2026-09-28T11:40:00Z", started_at: "2026-09-28T11:45:00Z" });
    const cols = boardColumns(board([ticket(), bumped, older, started, bumpedLater]));
    // To make: oldest first. On the pass too: the plate waiting longest is the one in view (EK-1).
    expect(cols.fresh.map((t) => t.ticket_seq)).toEqual([5, 3]);
    expect(cols.preparing.map((t) => t.ticket_seq)).toEqual([8]);
    expect(cols.ready.map((t) => t.ticket_seq)).toEqual([7, 9]);
    expect(boardColumns(undefined)).toEqual({ fresh: [], preparing: [], ready: [] });
    // Two put on the pass in the same second keep the order they were sent in, across orders: a ticket's seq
    // counts within its own order, so it says nothing about another's.
    const sameSecond = ticket({ order_id: "ord_OTHER111", ticket_seq: 12, status: "ready", sent_at: "2026-09-28T11:30:00Z", ready_at: "2026-09-28T12:10:00Z" });
    expect(boardColumns(board([bumped, sameSecond])).ready.map((t) => `${t.order_id}/${t.ticket_seq}`)).toEqual(["ord_OTHER111/12", "ord_NMRNWWW1/7"]);
    const sentTogether = ticket({ ticket_seq: 4, status: "ready", ready_at: "2026-09-28T12:10:00Z" });
    expect(boardColumns(board([bumped, sentTogether])).ready.map((t) => t.ticket_seq)).toEqual([4, 7]);
  });

  it("names the ticket last put on the pass, which Backspace brings back, whatever the pass's order", () => {
    expect(lastToPass([bumped, bumpedLater])?.ticket_seq).toBe(9);
    expect(lastToPass([bumpedLater, bumped])?.ticket_seq).toBe(9);
    // In the same second, the one sent later, whatever its seq in its own order.
    const sameSecond = ticket({ order_id: "ord_OTHER111", ticket_seq: 1, status: "ready", sent_at: "2026-09-28T12:05:00Z", ready_at: "2026-09-28T12:12:00Z" });
    expect(lastToPass([sameSecond, bumpedLater, bumped])?.order_id).toBe("ord_OTHER111");
    expect(lastToPass([bumpedLater, sameSecond, bumped])?.order_id).toBe("ord_OTHER111");
    expect(lastToPass([])).toBeNull();
  });

  it("says whether a Served's tickets are still on the station's pass, so a lost answer's key is kept only then", () => {
    const b = board([ticket(), bumped, bumpedLater]);
    const order = bumped.order_id;
    expect(stillOnPass(b, order, [7])).toBe(true);
    expect(stillOnPass(b, order, [7, 9])).toBe(true);
    // Still being made, or gone from the pass (served, or past the window): not on it.
    expect(stillOnPass(b, order, [3])).toBe(false);
    expect(stillOnPass(board([ticket()]), order, [7])).toBe(false);
    expect(stillOnPass(b, "another-order", [7])).toBe(false);
    expect(stillOnPass(undefined, order, [7])).toBe(false);
  });

  it("serves from a station's own pass only where no expo serves (EK-1)", () => {
    const cases: readonly { name: string; stations: readonly { kind: "prep" | "expo" }[] | undefined; want: boolean }[] = [
      { name: "a kitchen and a bar", stations: [{ kind: "prep" }, { kind: "prep" }], want: true },
      { name: "one station", stations: [{ kind: "prep" }], want: true },
      { name: "an expo in service", stations: [{ kind: "prep" }, { kind: "expo" }], want: false },
      // Until the menu is read nobody knows: the pass waits, and offers Recall alone.
      { name: "the menu not read yet", stations: undefined, want: false },
    ];
    for (const c of cases) expect(servesOwnPass(c.stations), c.name).toBe(c.want);
  });

  it("says where a ticket came from, who it is for and how it leaves (Task 13a)", () => {
    const cases: readonly { name: string; t: KitchenTicketResponse; want: string }[] = [
      { name: "a table", t: ticket({ table: "T4", table_id: 4 }), want: "#0142 · 2 guests" },
      { name: "one guest", t: ticket({ table: "T4", table_id: 4, covers: 1 }), want: "#0142 · 1 guest" },
      { name: "a table with no covers", t: ticket({ table: "T4", table_id: 4, covers: 0 }), want: "#0142" },
      // A table's order from before numbers: its table names it, and nothing more is said.
      { name: "a table from before numbers", t: ticket({ table: "T4", table_id: 4, covers: 0, number: 0 }), want: "" },
      // The name is "#0142" alone: "Counter" is said here, and covers at the counter are not.
      { name: "the counter", t: ticket(), want: "Counter" },
      { name: "a takeaway", t: ticket({ service: "takeaway", covers: 0 }), want: "Takeaway" },
      { name: "a delivery", t: ticket({ service: "delivery" }), want: "Delivery" },
      { name: "a table packed to go", t: ticket({ table: "T4", table_id: 4, service: "takeaway" }), want: "#0142 · 2 guests · Takeaway" },
      { name: "a guest's phone at a table", t: ticket({ table: "T4", table_id: 4, channel: "qr_table" }), want: "#0142 · From a phone · 2 guests" },
      // The number first, then where it came from, who it is for and how it leaves: under 20rem the end is cut.
      {
        name: "a phone's order at a table, packed to go",
        t: ticket({ table: "T4", table_id: 4, channel: "qr_table", service: "takeaway" }),
        want: "#0142 · From a phone · 2 guests · Takeaway",
      },
      { name: "a table whose number is not a day's", t: ticket({ table: "T4", table_id: 4, number: -3 }), want: "2 guests" },
      { name: "a phone, to take away", t: ticket({ channel: "web", service: "takeaway" }), want: "From a phone · Takeaway" },
      { name: "a kiosk", t: ticket({ channel: "kiosk" }), want: "Kiosk · Counter" },
      // Named "Counter" already: not twice.
      { name: "a counter order from before numbers", t: ticket({ number: 0 }), want: "" },
      // Who sent it, last (Task 13b2); a guest's phone sent it, so no one.
      { name: "sent by a waiter", t: ticket({ table: "T4", table_id: 4, sent_by: "Meera" }), want: "#0142 · 2 guests · Meera" },
      { name: "sent from the counter", t: ticket({ sent_by: "Priya" }), want: "Counter · Priya" },
    ];
    for (const c of cases) expect(sourceText(c.t), c.name).toBe(c.want);
  });

  it("keeps who sent a ticket apart, the last of its source (KDS-27)", () => {
    expect(sourceParts(ticket({ table: "T4", table_id: 4, sent_by: "Meera" }))).toEqual({ what: "#0142 · 2 guests", by: "Meera" });
    expect(sourceParts(ticket({ service: "takeaway", covers: 0, sent_by: "Priya" }))).toEqual({ what: "Takeaway", by: "Priya" });
    // A guest's phone sent it, so no one; and nothing at all for a table with no covers.
    expect(sourceParts(ticket({ table: "T4", table_id: 4, channel: "qr_table" }))).toEqual({ what: "#0142 · From a phone · 2 guests", by: null });
    expect(sourceParts(ticket({ table: "T4", table_id: 4, covers: 0, sent_by: "", number: 0 }))).toEqual({ what: "", by: null });
  });

  it("says a dish's done that did not take, naming the dish and where it goes (ADR-449)", () => {
    expect(lineFailure(new ApiError("invalid_transition", "x", 409), "Masala dosa", "T4")).toBe("Masala dosa on T4 changed on another screen.");
    expect(lineFailure(new ApiError("network", "offline"), "Masala dosa", "T4")).toContain("no answer from the server");
    expect(lineFailure(new ApiError("line_not_found", "x", 404), "Masala dosa", "T4")).toBe("Masala dosa on T4 is no longer on the board.");
    expect(lineFailure(new ApiError("internal", "x", 500), "Masala dosa", "T4")).toContain("tell the manager");
    expect(lineFailure(new Error("boom"), "Masala dosa", "T4")).toBe("Masala dosa on T4 was not marked. Tap again.");
  });

  it("says why a line was voided in a cook's words (ADR-446)", () => {
    expect(voidWords("guest_changed_mind")).toBe("changed their mind");
    expect(voidWords("wrong_item")).toBe("wrong item");
    expect(voidWords("entered_in_error")).toBe("entered in error");
    expect(voidWords("spilt_on_floor")).toBe("spilt on floor");
    expect(voidWords("")).toBeNull();
    expect(voidWords(undefined)).toBeNull();
    expect(voidWords("__")).toBeNull();
  });

  it("gives a card its stage while in time and its time once that asks first (Task 13a)", () => {
    expect(cardTone("fresh", "calm")).toBe("fresh");
    expect(cardTone("preparing", "calm")).toBe("preparing");
    expect(cardTone("fresh", "waiting")).toBe("waiting");
    expect(cardTone("preparing", "late")).toBe("late");
    expect(stateWord("fresh", "calm")).toBe("New");
    expect(stateWord("preparing", "calm")).toBe("Preparing");
    // One word (ADR-752, 4): how far the ticket is says the rest, in its source row.
    expect(stateWord("fresh", "waiting")).toBe("Waiting");
    expect(stateWord("preparing", "waiting")).toBe("Waiting");
    expect(stateWord("fresh", "late")).toBe("Late");
    expect(stateWord("preparing", "late")).toBe("Late");
  });

  it("says how far a ticket is, before its source (ADR-752, 4)", () => {
    const cases: readonly { name: string; at: Parameters<typeof madeText>[0]; want: string }[] = [
      { name: "new: its word says it", at: { stage: "fresh", tone: "calm", completed: 0, total: 3 }, want: "" },
      { name: "started", at: { stage: "preparing", tone: "calm", completed: 0, total: 3 }, want: "0 of 3 made" },
      { name: "started, one dish", at: { stage: "preparing", tone: "late", completed: 0, total: 1 }, want: "0 of 1 made" },
      { name: "late, some made", at: { stage: "preparing", tone: "late", completed: 2, total: 4 }, want: "2 of 4 made" },
      { name: "waiting, nobody has it", at: { stage: "fresh", tone: "waiting", completed: 0, total: 3 }, want: "Not started" },
      { name: "late, nobody has it", at: { stage: "fresh", tone: "late", completed: 0, total: 3 }, want: "Not started" },
      // A dish ticked before Start: it was started, whatever the ticket says.
      { name: "a dish ticked while new", at: { stage: "fresh", tone: "calm", completed: 1, total: 3 }, want: "1 of 3 made" },
      { name: "a dish ticked while new, then late", at: { stage: "fresh", tone: "late", completed: 1, total: 3 }, want: "1 of 3 made" },
      // A station that skips Preparing has no Start, so it never says one was missed (ADR-451).
      { name: "late at a bar with no Start", at: { stage: "fresh", tone: "late", completed: 0, total: 2, skipPreparing: true }, want: "0 of 2 made" },
      { name: "new at a bar with no Start", at: { stage: "fresh", tone: "calm", completed: 0, total: 2, skipPreparing: true }, want: "" },
      { name: "every dish voided", at: { stage: "preparing", tone: "calm", completed: 0, total: 0 }, want: "" },
    ];
    for (const c of cases) expect(madeText(c.at), c.name).toBe(c.want);
  });

  it("knows a ticket a cook has begun, whose Ready is blue (ADR-767, 1)", () => {
    expect(isBegun({ stage: "preparing", completed: 0 })).toBe(true);
    expect(isBegun({ stage: "fresh", completed: 0 })).toBe(false);
    // At a station with no Start the first dish made begins it (ADR-451).
    expect(isBegun({ stage: "fresh", completed: 1 })).toBe(true);
  });

  it("knows a plain dish, its name alone, which sits in the middle of its row (ADR-752, 5)", () => {
    const dosa = { notes: [], modifiers: [], status: "active" as const };
    expect(plainDish(dosa)).toBe(true);
    expect(plainDish({ ...dosa, notes: ["well done"] })).toBe(false);
    expect(plainDish({ ...dosa, modifiers: [{ name: "Hot", kind: "choice" }] })).toBe(false);
    // A void has its chip under the name.
    expect(plainDish({ ...dosa, status: "voided" })).toBe(false);
  });

  it("says how long until a timer changes its tone, and nothing once late", () => {
    // Late at 20 minutes, Waiting from 10.
    expect(msToNextTone(0, { warn: 10, late: 20 })).toBe(10 * 60_000);
    expect(msToNextTone(9 * 60_000, { warn: 10, late: 20 })).toBe(60_000);
    expect(msToNextTone(10 * 60_000, { warn: 10, late: 20 })).toBe(10 * 60_000);
    expect(msToNextTone(19 * 60_000 + 59_000, { warn: 10, late: 20 })).toBe(1000);
    expect(msToNextTone(20 * 60_000, { warn: 10, late: 20 })).toBeNull();
    // A ticket sent a moment "after" this device's clock waits the whole way, not less.
    expect(msToNextTone(-5000, { warn: 10, late: 20 })).toBe(10 * 60_000 + 5000);
    // No threshold set: a minute is late, so Waiting from half of one.
    expect(msToNextTone(0, { warn: 0, late: 0 })).toBe(30_000);
    // A time that is not a number never asks again at once.
    expect(msToNextTone(Number.NaN, { warn: 10, late: 20 })).toBeNull();
    // The station's own warn, not half its late (ADR-447): a kitchen asks at 8, then at 15.
    expect(msToNextTone(0, { warn: 8, late: 15 })).toBe(8 * 60_000);
    expect(msToNextTone(9 * 60_000, { warn: 8, late: 15 })).toBe(6 * 60_000);
    expect(msToNextTone(0, { warn: 10, late: Number.NaN })).toBeNull();
  });

  it("reads a card's tone again just past its change, and never long after the clock moved", () => {
    const cases: readonly { name: string; elapsed: number; late: number; want: number | null }[] = [
      { name: "a second before Waiting", elapsed: 9 * 60_000 + 59_000, late: 20, want: 1050 },
      { name: "a new ticket, ten minutes from Waiting", elapsed: 0, late: 20, want: TONE_RECHECK_MS },
      { name: "waiting, ten minutes from Late", elapsed: 10 * 60_000, late: 20, want: TONE_RECHECK_MS },
      { name: "exactly at Waiting", elapsed: 15 * 60_000 - 50, late: 30, want: 100 },
      { name: "late, which it stays", elapsed: 20 * 60_000, late: 20, want: null },
      { name: "a time that is not a number", elapsed: Number.NaN, late: 20, want: null },
    ];
    for (const c of cases) expect(toneCheckIn(c.elapsed, { warn: c.late / 2, late: c.late }), c.name).toBe(c.want);
  });

  it("says how long a ticket has been on the pass", () => {
    expect(agoText(30_000)).toBe("now");
    expect(agoText(4 * 60_000)).toBe("4m");
    expect(agoText(65 * 60_000)).toBe("1h 05m");
  });

  it("says where each goes", () => {
    expect(whereText(ticket({ table: "T4 + T7", table_id: 4 }))).toBe("T4 + T7");
    expect(whereText(ticket({ table_id: 4 }))).toBe("Table 4");
    expect(whereText(ticket())).toBe("Counter · #0142");
  });

  it("puts a counter order's daily number in the big type and a table whole (ADR-431)", () => {
    const cases: readonly { name: string; t: KitchenTicketResponse; lead: string | null; main: string }[] = [
      { name: "a table by name", t: ticket({ table: "T4", table_id: 4 }), lead: null, main: "T4" },
      { name: "tables joined", t: ticket({ table: "T4 + T7", table_id: 4 }), lead: null, main: "T4 + T7" },
      { name: "a table the menu has no name for", t: ticket({ table_id: 9 }), lead: null, main: "Table 9" },
      { name: "a counter order", t: ticket(), lead: "Counter", main: "#0142" },
      { name: "the day's first", t: ticket({ number: 1 }), lead: "Counter", main: "#0001" },
      // An order from before numbers is never named by its ord_ id.
      { name: "a counter order from before numbers", t: ticket({ number: 0 }), lead: null, main: "Counter" },
    ];
    for (const c of cases) {
      expect(whereParts(c.t), c.name).toEqual({ lead: c.lead, main: c.main });
      expect(whereText(c.t), c.name).toBe(c.lead ? `${c.lead} · ${c.main}` : c.main);
    }
  });
});

describe("coming next", () => {
  const names = (course: number) => (course === 2 ? "Mains" : null);
  it("says where, which course and what is on it", () => {
    const rows = comingRows(
      [
        {
          order_id: "ord_NMRNWWW1",
          number: 41,
          service: "dine_in",
          table_id: 4,
          table: "T4",
          covers: 2,
          course: 2,
          lines: [
            { name: "Butter chicken", qty: 1 },
            { name: "Dal", qty: 2 },
          ],
        },
        { order_id: "ord_ZZZZ2222", number: 42, service: "takeaway", covers: 0, course: 3, lines: [{ name: "Kulfi", qty: 1 }] },
      ],
      names,
    );
    expect(rows).toEqual([
      { id: "ord_NMRNWWW1-2", where: "T4", course: "Mains", items: "1 × Butter chicken, 2 × Dal" },
      { id: "ord_ZZZZ2222-3", where: "#0042", course: "Course 3", items: "1 × Kulfi" },
    ]);
  });
  it("is empty when nothing is held back", () => {
    expect(comingRows([], names)).toEqual([]);
  });
});

describe("allDay", () => {
  it("counts what is still to make, most first, voids and bumped tickets aside", () => {
    const line = (name: string, qty: number, status: "active" | "voided" | "comped" = "active") => ({
      id: 1,
      name,
      qty,
      course: 1,
      modifiers: [],
      notes: [],
      status,
      done: false,
    });
    const counts = allDay([
      ticket({ lines: [line("Masala dosa", 2), line("Upma", 1), line("Idli vada", 1, "voided"), { ...line("Upma", 4), done: true }] }),
      ticket({ lines: [line("Masala dosa", 1), line("Upma", 1, "comped")] }),
      ticket({ status: "ready", lines: [line("Masala dosa", 5)] }),
    ]);
    expect(counts).toEqual([
      { name: "Masala dosa", qty: 3 },
      { name: "Upma", qty: 2 },
    ]);
  });
});

describe("readStation", () => {
  it("keeps a station code, and nothing that is not one", () => {
    const store = (v: string | null) => ({ getItem: () => v });
    expect(readStation(store("kitchen"))).toBe("kitchen");
    expect(readStation(store("<script>"))).toBeNull();
    expect(readStation(null)).toBeNull();
    expect(
      readStation({
        getItem: () => {
          throw new Error("blocked");
        },
      }),
    ).toBeNull();
  });
});

describe("a board to trust (ADR-391)", () => {
  it("says it may be out of date once the server has been silent 10 seconds (KDS-2)", () => {
    expect(staleText(null)).toBeNull();
    expect(staleText(9_999)).toBeNull();
    expect(staleText(10_000)).toBe("Not up to date: no word from the server for 10 seconds. New tickets may be missing.");
    expect(staleText(119_000)).toMatch(/for 119 seconds\./);
    expect(staleText(185_000)).toMatch(/for 3 minutes\./);
  });

  it("takes no tap for 700 ms after the board moves, so a double tap does not land on the next card (KDS-3)", () => {
    expect(tapHeld(1_000, 1_699)).toBe(true);
    expect(tapHeld(1_000, 1_700)).toBe(false);
  });

  it("says New for a minute after a ticket arrives, and never for one there at the first read (KDS-1)", () => {
    expect(isNewTicket(undefined, 5_000)).toBe(false);
    expect(isNewTicket(1_000, 60_999)).toBe(true);
    expect(isNewTicket(1_000, 61_000)).toBe(false);
  });

  it("keeps a landing frame past its fade and the clock's step, never for one there at the first read (EK-8)", () => {
    expect(isLanding(undefined, 5_000)).toBe(false);
    expect(isLanding(1_000, 1_000)).toBe(true);
    expect(isLanding(1_000, 5_499)).toBe(true);
    expect(isLanding(1_000, 5_500)).toBe(false);
    // A clock put back an hour: not landing for the hour.
    expect(isLanding(1_000, 1_000 - 3_600_000)).toBe(false);
    // The frame outlives its fade by the clock's one-second step, so it is never taken off half seen.
    const fade = /land (\d+(?:\.\d+)?)(ms|s)/.exec(preset.theme.extend.animation.land);
    const fadeMs = fade ? Number(fade[1]) * (fade[2] === "s" ? 1000 : 1) : NaN;
    expect(LAND_MS).toBeGreaterThanOrEqual(fadeMs + 1000);
  });

  it("says why an empty board is empty when no orders can come (EK-8)", () => {
    expect(emptyBoardText("open", "Nothing to make.")).toBe("Nothing to make.");
    expect(emptyBoardText(undefined, "Nothing to make.")).toBe("Nothing to make.");
    expect(emptyBoardText("none", "Nothing to make.")).toBe("No shift is open: no orders come until the till opens one.");
    expect(emptyBoardText("counted", "Nothing to make.")).toBe("The day is being closed: the drawer is counted, and no more orders come.");
  });

  it("says a failed move in the kitchen's words, never the till's (KDS-14)", () => {
    expect(moveFailure(new ApiError("network", "offline"), "T4")).toBe("T4 did not move: no answer from the server. Tap again.");
    expect(moveFailure(new ApiError("invalid_transition", "x", 409), "T4")).toBe("T4 has already moved on another screen.");
    expect(moveFailure(new ApiError("ticket_not_found", "x", 404), "Counter · NMRN")).toBe("Counter · NMRN is no longer on the board.");
    expect(moveFailure(new ApiError("forbidden", "x", 403), "T4")).toMatch(/^T4 did not move: the server refused it\./);
    expect(moveFailure(new Error("boom"), "T4")).toBe("T4 did not move. Tap again.");
    for (const err of [new ApiError("network", "x"), new Error("x")]) expect(moveFailure(err, "T4")).not.toMatch(/Not sent/);
  });

  it("says the board could not be read, and that it is trying again", () => {
    expect(readFailure(new ApiError("timeout", "x"))).toBe("The tickets could not be read: no answer from the server. Trying again.");
    expect(readFailure(new ApiError("forbidden", "x", 403))).toBe("The tickets could not be read. Trying again.");
  });
});

describe("ticketChip (KDS-12)", () => {
  const line = { id: 1, name: "Dosa", qty: 1, course: 1, modifiers: [], notes: [], status: "active" as const, done: false };
  const named = (n: number) => (n === 2 ? "Mains" : null);
  it("says nothing for an order's first send at the station", () => {
    expect(ticketChip({ round: 1, lines: [line] }, named)).toBeNull();
  });
  it("says Add-on for a later send of the same course", () => {
    expect(ticketChip({ round: 2, lines: [line] }, named)).toBe("Add-on");
  });
  it("names a later course, by its name or its number", () => {
    expect(ticketChip({ round: 2, lines: [{ ...line, course: 2 }] }, named)).toBe("Mains");
    expect(ticketChip({ round: 1, lines: [{ ...line, course: 3 }] }, named)).toBe("Course 3");
  });
  it("reads the course of the lines still to make, not of one voided", () => {
    expect(ticketChip({ round: 1, lines: [line, { ...line, id: 2, course: 2, status: "voided" as const }] }, named)).toBeNull();
  });
});

describe("the flowing board (Phase 19 Task 12a)", () => {
  it("knows a ticket's stage from its status: New until a cook has it", () => {
    expect(stageOf(ticket({ status: "fired" }))).toBe("fresh");
    expect(stageOf(ticket({ status: "in_progress" }))).toBe("preparing");
  });

  // Columns of 240 with 12 between: a 1022px board is a page of four, its pitch 1034.
  it("pages the board by its width: a ticket starting past the screen is on the next page", () => {
    const paging = boardPaging([0, 0, 252, 504, 756, 1034, 1286], 1022, 12, 2056);
    expect(paging.pages).toBe(2);
    expect(paging.pageOf).toEqual([0, 0, 0, 0, 0, 1, 1]);
  });
  it("holds a board that fits on one page, and is sure of a ticket a pixel off its column", () => {
    expect(boardPaging([0, 251.6], 1022, 12, 1022)).toEqual({ pages: 1, pageOf: [0, 0] });
    expect(boardPaging([1033.4], 1022, 12, 2056).pageOf).toEqual([1]);
  });
  it("counts a short last page: one column past the screen is a page, never lost", () => {
    // Four columns of 246.5 on a 1022px board; a fifth holds one ticket, its right edge at 1280.5.
    const paging = boardPaging([0, 258.5, 517, 775.5, 1034], 1022, 12, 1280.5);
    expect(paging.pages).toBe(2);
    expect(paging.pageOf).toEqual([0, 0, 0, 0, 1]);
  });
  it("knows every page a ticket is seen on, one cut by the end of a page on both (KDS-45)", () => {
    expect(pagesInView([[0], [756, 1034], [2068]], 1022, 12, 3090)).toEqual([[0], [0, 1], [2]]);
    // A pixel off its column is still its column.
    expect(pagesInView([[1033.4]], 1022, 12, 2056)).toEqual([[1]]);
  });
  it("counts what a short last page still shows of the page before: it scrolls only as far as there is board", () => {
    // Five columns: the second page is scrolled to 252, so it shows all but the first.
    expect(pagesInView([[0], [252], [756], [1034]], 1022, 12, 1274)).toEqual([[0], [0, 1], [0, 1], [1]]);
  });
  it("sees everything on a board it cannot measure: one page", () => {
    expect(pagesInView([[0], [500]], 0, 12, 0)).toEqual([[0], [0]]);
  });

  // The same board: columns at 0, 252, 504 and 756, and the next page's at 1034, 1286, 1538 and 1790.
  const dish = (left: number, count = 1) => ({ left, count });
  it("says which ticket a page ends in the middle of, and how many of its dishes are past it (KDS-44)", () => {
    const cut = { where: "T6", parts: [756, 1034], dishes: [dish(756), dish(756), dish(1034, 3), dish(1034)] };
    const whole = { where: "T7", parts: [1286], dishes: [dish(1286)] };
    expect([...goesOnPast([cut, whole], 1022, 12)]).toEqual([[0, { where: "T6", dishes: 4 }]]);
  });
  it("says nothing of a ticket that goes on into a column of the same page", () => {
    expect(goesOnPast([{ where: "T6", parts: [252, 504], dishes: [dish(252), dish(504)] }], 1022, 12).size).toBe(0);
  });
  it("says it on each page a very long ticket is cut at, with what is left there", () => {
    const long = { where: "T6", parts: [756, 1034, 1286, 1538, 1790, 2068], dishes: [dish(756), dish(1034), dish(1790, 2), dish(2068, 5)] };
    expect([...goesOnPast([long], 1022, 12)]).toEqual([
      [0, { where: "T6", dishes: 8 }],
      [1, { where: "T6", dishes: 5 }],
    ]);
  });
  it("is sure of a part measured a pixel off its column, and of a board it cannot measure", () => {
    expect([...goesOnPast([{ where: "T6", parts: [756, 1033.4], dishes: [dish(1033.4)] }], 1022, 12)]).toEqual([[0, { where: "T6", dishes: 1 }]]);
    expect(goesOnPast([{ where: "T6", parts: [0, 500], dishes: [dish(500)] }], 0, 12).size).toBe(0);
  });
  it("says at the cut how many dishes are left and on which page, and that it goes on when all left are voided", () => {
    expect(goesOnText(3, 2)).toBe("3 more dishes, page 2");
    expect(goesOnText(1, 3)).toBe("1 more dish, page 3");
    expect(goesOnText(0, 2)).toBe("Goes on, page 2");
  });
  it("never pages a board it cannot measure", () => {
    expect(boardPaging([0, 500], 0, 12, 0)).toEqual({ pages: 1, pageOf: [0, 0] });
  });

  // A rush is pages; from the third, a step back one page as well as all the way (EK-3, ADR-584).
  it.each([
    [0, 1, { oldest: false, back: false, next: false }],
    [0, 3, { oldest: false, back: false, next: true }],
    // On the second page Oldest is the step back: one move, one button.
    [1, 3, { oldest: true, back: false, next: true }],
    [2, 5, { oldest: true, back: true, next: true }],
    [4, 5, { oldest: true, back: true, next: false }],
    // A page past the last, as the board shrinks under it, steps back and never on.
    [6, 5, { oldest: true, back: true, next: false }],
  ])("on page %i (counted from 0) of %i, offers %o", (shown, pages, want) => {
    expect(pagerSteps(shown, pages)).toEqual(want);
  });

  it("says how many tickets are past the screen, and how many of them are new", () => {
    expect(moreText(4, 0)).toBe("4 more");
    expect(moreText(1, 1)).toBe("1 more · new");
    expect(moreText(4, 0, 2)).toBe("4 more · 2 changed");
    expect(moreText(4, 1, 1)).toBe("4 more · 1 new · 1 changed");
    expect(moreText(1, 0, 1)).toBe("1 more · changed");
    expect(moreText(4, 1)).toBe("4 more · 1 new");
    // On the expo, how many of them are all up (KDS-45).
    expect(moreText(3, 0, 0, 1)).toBe("3 more · 1 all up");
    expect(moreText(1, 0, 0, 1)).toBe("1 more · all up");
  });
});

describe("the pass (Phase 19 Task 12a)", () => {
  it("lists what a ready ticket holds on one line, a voided dish left out", () => {
    const t = ticket({
      status: "ready",
      lines: [
        { id: 1, name: "Avocado toast", qty: 1, course: 0, status: "active", modifiers: [], notes: [], done: false },
        { id: 2, name: "Egg bhurji toast", qty: 2, course: 0, status: "active", modifiers: [], notes: [], done: false },
        { id: 3, name: "Upma", qty: 1, course: 0, status: "voided", modifiers: [], notes: [], done: false },
      ],
    });
    expect(passLines(t)).toBe("1× Avocado toast · 2× Egg bhurji toast");
  });

  it("names each dish that carries an allergy, so the plate goes to the right guest (EK-2)", () => {
    const nut = { name: "Nut allergy", kind: "allergy" as const };
    const t = ticket({
      status: "ready",
      lines: [
        {
          id: 1,
          name: "Masala Dosa",
          qty: 1,
          course: 0,
          status: "active",
          modifiers: [{ name: "Hot" }, nut, { name: "No onion", kind: "removal" }],
          notes: [],
          done: false,
        },
        { id: 2, name: "Idli Vada", qty: 2, course: 0, status: "active", modifiers: [{ name: "Medium" }], notes: [], done: false },
        // Set as an allergy and named for the food: the board says Allergy before it.
        { id: 3, name: "Upma", qty: 1, course: 0, status: "active", modifiers: [nut, { name: "Peanuts", kind: "allergy" }], notes: [], done: false },
        // Voided: not made, so not run.
        { id: 4, name: "Pongal", qty: 1, course: 0, status: "voided", modifiers: [nut], notes: [], done: false },
      ],
    });
    expect(passAllergies(t)).toEqual([
      { dish: "Masala Dosa", allergies: ["Nut allergy"] },
      { dish: "Upma", allergies: ["Nut allergy", "Allergy: Peanuts"] },
    ]);
    expect(passAllergies(ticket({ lines: [] }))).toEqual([]);
    // The same allergy twice on one dish (two groups offer it) is said once.
    const twice = ticket({
      lines: [
        { id: 1, name: "Upma", qty: 1, course: 0, status: "active", modifiers: [nut, { name: "NUT ALLERGY ", kind: "allergy" }], notes: [], done: false },
      ],
    });
    expect(passAllergies(twice)).toEqual([{ dish: "Upma", allergies: ["Nut allergy"] }]);
    // Whether any dish to run carries one: the dock's mark and the cards' names.
    expect(hasAllergy(t)).toBe(true);
    expect(hasAllergy(ticket({ lines: [{ id: 4, name: "Pongal", qty: 1, course: 0, status: "voided", modifiers: [nut], notes: [], done: false }] }))).toBe(
      false,
    );
    expect(hasAllergy(ticket({ lines: [] }))).toBe(false);
  });
});

describe("the load, in the head (ADR-752, 9)", () => {
  const now = Date.parse("2026-09-24T10:00:00Z");
  const sent = (minutes: number, extra: Partial<KitchenTicketResponse> = {}) => ticket({ sent_at: new Date(now - minutes * 60_000).toISOString(), ...extra });
  const timing = { warn: 8, late: 15 };
  const dish = (status: "active" | "voided") => ({ id: 1, name: "Upma", qty: 1, course: 1, modifiers: [], notes: [], status, done: false });

  it.each<[string, KitchenTicketResponse[], ReturnType<typeof boardLoad>]>([
    ["nothing to make", [], { toMake: 0, late: 0, waiting: 0 }],
    ["each ticket by its own timer, at the very minute", [sent(0), sent(7.9), sent(8), sent(14.9), sent(15), sent(40)], { toMake: 6, late: 2, waiting: 2 }],
    ["new and started alike", [sent(9), sent(9, { status: "in_progress" })], { toMake: 2, late: 0, waiting: 2 }],
    ["one on the pass is made", [sent(20), sent(20, { status: "ready" })], { toMake: 1, late: 1, waiting: 0 }],
    // Nothing to make on it, so it is no load, and its card is calm (KDS-43, ADR-533).
    ["every dish voided", [sent(20, { lines: [dish("voided")] }), sent(1, { lines: [dish("voided"), dish("active")] })], { toMake: 1, late: 0, waiting: 0 }],
  ])("%s", (_name, tickets, want) => {
    expect(boardLoad(tickets, now, timing)).toEqual(want);
  });

  it("counts a dish's portions over the whole day's list", () => {
    expect(allDayPortions([])).toBe(0);
    expect(
      allDayPortions([
        { name: "Masala dosa", qty: 6 },
        { name: "Upma", qty: 2 },
      ]),
    ).toBe(8);
  });
});

describe("allVoided", () => {
  const lines = (...statuses: string[]) => ({ lines: statuses.map((status) => ({ status })) }) as unknown as Pick<KitchenTicketResponse, "lines">;
  it.each([
    ["every dish voided: nothing to make", lines("voided", "voided"), true],
    ["one dish still to make", lines("voided", "active"), false],
    ["a comped dish is still made", lines("voided", "comped"), false],
    ["no lines at all", lines(), false],
  ])("%s", (_name, ticket, want) => {
    expect(allVoided(ticket)).toBe(want);
  });
});
