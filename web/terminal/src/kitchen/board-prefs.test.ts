import { describe, expect, it } from "vitest";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import {
  allDayShown,
  arrivals,
  readAllDay,
  writeAllDay,
  readTicketSize,
  readLayout,
  writeTicketSize,
  writeLayout,
  dishProgress,
  doneChip,
  madeOf,
  madeSaid,
  portions,
  changeMarks,
  lateReminderDue,
  LATE_REMINDER_MS,
  newlyChanged,
  stillOnBoard,
  defaultPrefs,
  groupByTable,
  newlyVoided,
  noArrivals,
  noteArrivals,
  prefsKey,
  readPrefs,
  surfaceOf,
  ticketId,
  ticketSizes,
  voidedKeys,
  writePrefs,
} from "./board-prefs";

const ticket = (order: string, seq: number): KitchenTicketResponse => ({
  order_id: order,
  number: seq,
  ticket_seq: seq,
  round: 1,
  station: "kitchen",
  status: "fired",
  sent_at: "2026-09-28T12:00:00Z",
  channel: "counter",
  service: "dine_in",
  covers: 2,
  notes: [],
  lines: [],
});

const holding = (value: string | null) => ({ getItem: (key: string) => (key === prefsKey ? value : null) });

describe("readPrefs", () => {
  it("starts on night, with the chime on, ungrouped (ADR-391)", () => {
    expect(readPrefs(holding(null))).toEqual(defaultPrefs);
    expect(readPrefs(null)).toEqual(defaultPrefs);
    expect(defaultPrefs).toEqual({ night: true, sound: true, groupByTable: false, lateReminder: true });
  });
  it("turns the chime on for a display that kept its choices before it was the default, and keeps the rest", () => {
    expect(readPrefs(holding('{"night":false,"sound":false,"groupByTable":true}'))).toEqual({
      night: false,
      sound: true,
      groupByTable: true,
      lateReminder: true,
    });
  });
  it("keeps sound off where it was turned off since", () => {
    expect(readPrefs(holding('{"night":true,"sound":false,"groupByTable":false,"v":2}')).sound).toBe(false);
  });
  it("is night unless paper was chosen on this device", () => {
    const cases: readonly { kept: string; night: boolean }[] = [
      { kept: "{}", night: true },
      { kept: '{"sound":true}', night: true },
      { kept: '{"night":"dark"}', night: true },
      { kept: '{"night":true}', night: true },
      { kept: '{"night":false}', night: false },
      { kept: '{"night":false,"groupByTable":true}', night: false },
    ];
    for (const c of cases) expect(readPrefs(holding(c.kept)).night, c.kept).toBe(c.night);
  });
  it("reads what was kept, and leaves a Skip preparing kept before it was the station's (ADR-451)", () => {
    expect(readPrefs(holding('{"night":true,"sound":true,"groupByTable":true,"skipPreparing":true,"v":2}'))).toEqual({
      night: true,
      sound: true,
      groupByTable: true,
      lateReminder: true,
    });
  });
  it("takes the default for anything missing or not a yes or no", () => {
    expect(readPrefs(holding('{"night":false,"sound":"loud","v":2}'))).toEqual({
      night: false,
      sound: true,
      groupByTable: false,
      lateReminder: true,
    });
    expect(readPrefs(holding('{"groupByTable":true}'))).toEqual({ night: true, sound: true, groupByTable: true, lateReminder: true });
  });
  it("takes the defaults for what it cannot read", () => {
    for (const bad of ["not json", "[]", "7", '"night"']) expect(readPrefs(holding(bad))).toEqual(defaultPrefs);
    expect(
      readPrefs({
        getItem: () => {
          throw new Error("blocked");
        },
      }),
    ).toEqual(defaultPrefs);
  });
});

describe("writePrefs", () => {
  it("keeps the choices where readPrefs finds them", () => {
    const kept = new Map<string, string>();
    writePrefs({ setItem: (k, v) => void kept.set(k, v) }, { night: true, sound: false, groupByTable: true, lateReminder: false });
    expect(readPrefs({ getItem: (k) => kept.get(k) ?? null })).toEqual({
      night: true,
      sound: false,
      groupByTable: true,
      lateReminder: false,
    });
  });
  it("does not fail a device that blocks storage", () => {
    expect(() =>
      writePrefs(
        {
          setItem: () => {
            throw new Error("blocked");
          },
        },
        defaultPrefs,
      ),
    ).not.toThrow();
  });
});

describe("surfaceOf", () => {
  it("is ink at night and paper otherwise", () => {
    expect(surfaceOf({ ...defaultPrefs, night: true })).toBe("ink");
    expect(surfaceOf({ ...defaultPrefs, night: false })).toBe("paper");
  });
  it("is ink on a display that has chosen nothing", () => {
    expect(surfaceOf(readPrefs(null))).toBe("ink");
    expect(surfaceOf(defaultPrefs)).toBe("ink");
  });
});

describe("groupByTable", () => {
  it("brings an order's later tickets up beside its first", () => {
    const column = [ticket("ord_A", 3), ticket("ord_B", 3), ticket("ord_A", 6), ticket("ord_C", 3), ticket("ord_B", 5)];
    expect(groupByTable(column).map(ticketId)).toEqual(["ord_A-3", "ord_A-6", "ord_B-3", "ord_B-5", "ord_C-3"]);
  });
  it("leaves a column of single tickets as it was, and the column it was given untouched", () => {
    const column = [ticket("ord_B", 3), ticket("ord_A", 3)];
    expect(groupByTable(column).map(ticketId)).toEqual(["ord_B-3", "ord_A-3"]);
    expect(column.map(ticketId)).toEqual(["ord_B-3", "ord_A-3"]);
    expect(groupByTable([])).toEqual([]);
  });
});

describe("arrivals", () => {
  it("is nothing at the first look, however full the board", () => {
    expect(arrivals(null, [ticket("ord_A", 3)])).toEqual([]);
  });
  it("is the new tickets not seen before", () => {
    const seen = new Set(["ord_A-3"]);
    expect(arrivals(seen, [ticket("ord_A", 3), ticket("ord_A", 6), ticket("ord_B", 3)])).toEqual(["ord_A-6", "ord_B-3"]);
    expect(arrivals(seen, [ticket("ord_A", 3)])).toEqual([]);
  });
});

describe("noteArrivals", () => {
  const t = (seq: number) => ({ order_id: "ord_A", ticket_seq: seq }) as KitchenTicketResponse;
  it("notes none at the first read, then each new ticket at the time it was seen, and drops those gone (KDS-1)", () => {
    const first = noteArrivals(noArrivals, [t(1), t(2)], 1_000);
    expect(first.at.size).toBe(0);
    const second = noteArrivals(first, [t(1), t(2), t(3)], 5_000);
    expect([...second.at]).toEqual([[ticketId(t(3)), 5_000]]);
    const third = noteArrivals(second, [t(1), t(3), t(4)], 9_000);
    expect(third.at.get(ticketId(t(3)))).toBe(5_000);
    expect(third.at.get(ticketId(t(4)))).toBe(9_000);
    const fourth = noteArrivals(third, [t(1)], 12_000);
    expect(fourth.at.size).toBe(0);
    expect(second.at.size).toBe(1);
  });

  it("lands a ticket new to the board once: not one back from Preparing or the pass, but one brought back from off it (EK-8)", () => {
    const first = noteArrivals(noArrivals, [t(1)], 1_000, [t(1), t(9)]);
    expect(first.landed.size).toBe(0);
    // 2 comes: it lands, and says New.
    const second = noteArrivals(first, [t(1), t(2)], 2_000, [t(1), t(2), t(9)]);
    expect([...second.landed]).toEqual([[ticketId(t(2)), 2_000]]);
    // 2 started, then its Start undone: New again, and no second landing.
    const started = noteArrivals(second, [t(1)], 3_000, [t(1), t(2), t(9)]);
    const undone = noteArrivals(started, [t(1), t(2)], 4_000, [t(1), t(2), t(9)]);
    expect(undone.at.get(ticketId(t(2)))).toBe(4_000);
    expect(undone.landed.has(ticketId(t(2)))).toBe(false);
    // 9, on the pass at the first read, recalled to New Orders: on the board already, so it does not land.
    const recalled = noteArrivals(undone, [t(1), t(2), t(9)], 5_000, [t(1), t(2), t(9)]);
    expect(recalled.landed.has(ticketId(t(9)))).toBe(false);
    // 1 leaves the board altogether and is brought back: new to it, so it lands.
    const gone = noteArrivals(recalled, [t(2), t(9)], 6_000, [t(2), t(9)]);
    const back = noteArrivals(gone, [t(1), t(2), t(9)], 7_000, [t(1), t(2), t(9)]);
    expect(back.landed.get(ticketId(t(1)))).toBe(7_000);
  });
});

describe("newlyVoided (KDS-13)", () => {
  const line = (id: number, status: "active" | "voided") => ({ id, name: "Dosa", qty: 1, course: 1, modifiers: [], notes: [], status, done: false });
  const ticket = (order: string, lines: ReturnType<typeof line>[]) =>
    ({ order_id: order, ticket_seq: 3, lines }) as unknown as Parameters<typeof voidedKeys>[0][number];
  it("hears nothing at the first read, then each line voided since, by order and line", () => {
    const before = [ticket("ord_A", [line(2, "voided"), line(3, "active")]), ticket("ord_B", [line(2, "active")])];
    expect(newlyVoided(null, before)).toEqual([]);
    const after = [ticket("ord_A", [line(2, "voided"), line(3, "active")]), ticket("ord_B", [line(2, "voided")])];
    expect(newlyVoided(voidedKeys(before), after)).toEqual(["ord_B:2"]);
    expect(newlyVoided(voidedKeys(after), after)).toEqual([]);
  });
});

describe("the board's sounds (ADR-448)", () => {
  const t = (seq: number, changed?: number, voidedLine?: number) =>
    ({
      order_id: "ord_A",
      ticket_seq: seq,
      ...(changed ? { changed_seq: changed } : {}),
      lines: [{ id: 2, status: voidedLine === 2 ? "voided" : "active" }],
    }) as unknown as KitchenTicketResponse;

  it("hears a ticket changed since the last read, and not at the first", () => {
    expect(changeMarks([t(1), t(2, 9)])).toEqual(
      new Map([
        ["ord_A-1", 0],
        ["ord_A-2", 9],
      ]),
    );
    expect(newlyChanged(null, [t(2, 9)])).toEqual([]);
    const before = changeMarks([t(1), t(2, 9)]);
    expect(newlyChanged(before, [t(1, 12), t(2, 9)])).toEqual(["ord_A-1"]);
    expect(newlyChanged(before, [t(1), t(2, 14)])).toEqual(["ord_A-2"]);
    expect(newlyChanged(before, [t(1), t(2, 9)])).toEqual([]);
    // A ticket the board had not seen, or one recalled from the pass, came changed: not a change to hear.
    expect(newlyChanged(before, [t(1), t(2, 9), t(3, 20)])).toEqual([]);
  });

  it("hears a void only on a ticket that was on the board: a recalled one's old voids are not news", () => {
    const board = new Set(["ord_A-1"]);
    const recalled = t(2, 9, 2); // voided an hour ago, back from the pass
    expect(stillOnBoard([t(1), recalled], board).map((x) => x.ticket_seq)).toEqual([1]);
    expect(newlyVoided(voidedKeys([t(1)]), stillOnBoard([t(1), recalled], board))).toEqual([]);
    // A line voided now on a ticket that was there is news.
    expect(newlyVoided(voidedKeys([t(1)]), stillOnBoard([t(1, 12, 2)], board))).toEqual(["ord_A:2"]);
    expect(stillOnBoard([t(1), recalled], null)).toHaveLength(2);
  });

  it("reminds at once when a ticket turns late, then every minute while any is", () => {
    expect(lateReminderDue(null, 3, LATE_REMINDER_MS * 5)).toBe(false); // the first look is quiet
    expect(lateReminderDue(0, 1, 0)).toBe(true); // one just turned late
    expect(lateReminderDue(1, 2, 1000)).toBe(true); // another
    expect(lateReminderDue(2, 2, LATE_REMINDER_MS - 1)).toBe(false);
    expect(lateReminderDue(2, 2, LATE_REMINDER_MS)).toBe(true); // a minute on
    expect(lateReminderDue(2, 1, LATE_REMINDER_MS)).toBe(true); // one went, one is still late
    expect(lateReminderDue(1, 0, LATE_REMINDER_MS * 3)).toBe(false); // none late
    expect(lateReminderDue(null, 0, 0)).toBe(false);
    expect(lateReminderDue(0, 0, LATE_REMINDER_MS * 10)).toBe(false); // a long quiet spell rings nothing
  });
});

describe("station layout and dish progress", () => {
  it("keeps a layout across visits and falls back to the paged board", () => {
    const values = new Map<string, string>();
    const storage = {
      getItem: (key: string) => values.get(key) ?? null,
      setItem: (key: string, value: string) => {
        values.set(key, value);
      },
    };
    expect(readLayout(storage)).toBe("Paged");
    for (const layout of ["Cards", "Lanes", "Paged"] as const) {
      writeLayout(storage, layout);
      expect(readLayout(storage)).toBe(layout);
    }
    expect(readLayout({ getItem: () => "unexpected" })).toBe("Paged");
    expect(readLayout(null)).toBe("Paged");
  });

  it("keeps a ticket size across visits, and starts on Regular (ADR-752)", () => {
    const values = new Map<string, string>();
    const storage = { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => void values.set(key, value) };
    expect(readTicketSize(storage)).toBe("regular");
    for (const size of ticketSizes) {
      writeTicketSize(storage, size);
      expect(readTicketSize(storage)).toBe(size);
    }
    const refuses = () => {
      throw new Error("storage is off");
    };
    expect(readTicketSize({ getItem: refuses })).toBe("regular");
    expect(() => writeTicketSize({ setItem: refuses }, "far")).not.toThrow();
    expect(readTicketSize(null)).toBe("regular");
  });

  it("reads a dish size kept before it, or anything else, as Regular", () => {
    // What ADR-743 kept in the same place: a per cent of the board's own size.
    const kept = new Map([["mez.kitchen.font", "130"]]);
    const storage = { getItem: (key: string) => kept.get(key) ?? null, setItem: (key: string, value: string) => void kept.set(key, value) };
    expect(readTicketSize(storage)).toBe("regular");
    // The choice takes its place, so nothing is left behind to be read again.
    writeTicketSize(storage, "compact");
    expect([...kept]).toEqual([["mez.kitchen.font", "compact"]]);
    for (const other of ["", "0", "75", "100", "Regular", "huge"]) expect(readTicketSize({ getItem: () => other }), other).toBe("regular");
  });

  it("keeps All day open or shut once a cook has said, and until then goes by the screen (ADR-752, 9)", () => {
    const values = new Map<string, string>();
    const storage = { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => void values.set(key, value) };
    expect(readAllDay(storage)).toBeNull();
    for (const open of [true, false]) {
      writeAllDay(storage, open);
      expect(readAllDay(storage)).toBe(open);
    }
    expect(readAllDay({ getItem: () => "yes" })).toBeNull();
    expect(readAllDay(null)).toBeNull();
    const refuses = () => {
      throw new Error("storage is off");
    };
    expect(readAllDay({ getItem: refuses })).toBeNull();
    expect(() => writeAllDay({ setItem: refuses }, true)).not.toThrow();

    // Nobody has said: open where the screen has the width for it. Said: as said, on any screen.
    expect([allDayShown(null, true), allDayShown(null, false)]).toEqual([true, false]);
    expect([allDayShown(false, true), allDayShown(true, false)]).toEqual([false, true]);
  });

  it("draws a line of two or more as one row with its count (ADR-753)", () => {
    const chai = { id: 7, name: "Chai", qty: 12, course: 1, notes: [], modifiers: [], status: "active" as const, done: false };
    const row = (patch: object, ready = false) => {
      const rows = portions([{ ...chai, ...patch }], ready);
      expect(rows).toHaveLength(1);
      const [r] = rows;
      return { of: r?.of, qty: r?.qty, unit: r?.unit, done: r?.done, row: r?.row, ...r?.count };
    };
    expect(row({})).toEqual({ of: 12, qty: 12, unit: 1, done: false, row: "7-all", made: 0, next: 1, last: null, total: false });
    // Ticked in any order: the next is the first still to make, and the one taken back the last made.
    expect(row({ done_units: [1, 2, 5] })).toMatchObject({ made: 3, next: 3, last: 5, unit: 3, done: false });
    expect(row({ done_units: [1, 2, 5] }).row).toBe("7-all");
    expect(row({ done: true })).toMatchObject({ made: 12, next: null, last: 12, done: true });
    // On the pass, and of a voided line, only how many there are.
    expect(row({ done_units: [1, 2] }, true)).toMatchObject({ made: 0, next: null, last: null, total: true, done: false });
    expect(row({ status: "voided", done_units: [1] })).toMatchObject({ next: null, last: null, total: true });
    // Two are the first that is one row, and one of a dish has no count: it is ticked.
    expect(row({ qty: 2, done_units: [1] })).toEqual({ of: 2, qty: 2, unit: 2, done: false, row: "7-all", made: 1, next: 2, last: 1, total: false });
    expect(row({ qty: 2, done_units: [1, 2] })).toMatchObject({ made: 2, next: null, last: 2, done: true });
    expect(portions([{ ...chai, qty: 1 }])).toEqual([{ ...chai, qty: 1, unit: 1, of: 1, done: false, count: null, row: "7-1" }]);
    expect(dishProgress({ lines: [{ ...chai, done_units: [1, 2, 5] }] })).toEqual({ completed: 3, total: 12 });
  });

  it("counts each portion, excludes voids and reflects undo", () => {
    const line = { id: 1, name: "Soup", qty: 2, course: 1, notes: [], modifiers: [], status: "active" as const, done: true };
    const lines = [line, { ...line, id: 2, done: false }, { ...line, id: 3, status: "voided" as const }];
    expect(dishProgress({ lines })).toEqual({ completed: 2, total: 4 });
    expect(dishProgress({ lines: [{ ...line, done: false, done_units: [2] }] })).toEqual({ completed: 1, total: 2 });
    // On the pass the ticket is made, whichever dishes were ticked first.
    expect(portions([{ ...line, done: false, done_units: [2] }, line, { ...line, qty: 1 }], true).map((l) => l.done)).toEqual([false, false, false]);
    line.done = false;
    expect(dishProgress({ lines })).toEqual({ completed: 0, total: 4 });
  });

  // Two soups: what the row's box holds, what a screen reader hears after the name, and the chip where there is no box.
  it.each([
    { name: "none made", patch: {}, box: "none", said: ", 0 of 2 made", chip: null },
    { name: "one made", patch: { done_units: [2] }, box: "some", said: ", 1 of 2 made", chip: "1 done" },
    { name: "both made", patch: { done: true }, box: "all", said: ", 2 of 2 made", chip: "Done" },
    { name: "voided with one made", patch: { status: "voided" as const, done_units: [1] }, box: "none", said: "", chip: null },
    { name: "on the pass", patch: { done: true }, ready: true, box: "none", said: "", chip: null },
    // One of a dish is a box to tick, which says itself whether it is.
    { name: "one of a dish", patch: { qty: 1 }, box: "none", said: "", chip: null },
    { name: "one of a dish, made", patch: { qty: 1, done: true }, box: "all", said: "", chip: "Done" },
    { name: "one of a dish, voided once made", patch: { qty: 1, done: true, status: "voided" as const }, box: "none", said: "", chip: null },
  ])("says how many of a row are made: $name (ADR-753)", ({ patch, ready = false, box, said, chip }) => {
    const soup = { id: 1, name: "Soup", qty: 2, course: 1, notes: [], modifiers: [], status: "active" as const, done: false };
    const [row] = portions([{ ...soup, ...patch }], ready);
    if (!row) throw new Error("no row");
    expect(madeOf(row)).toBe(box);
    expect(madeSaid(row)).toBe(said);
    expect(doneChip(row)).toBe(chip);
  });
});
