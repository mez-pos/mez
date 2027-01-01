import { describe, expect, it } from "vitest";
import type { ExpoBoardResponse, ExpoOrderResponse, KitchenTicketResponse } from "../../../shared/api-types";
import {
  allUp,
  chipWord,
  expoLoad,
  expoKeyMove,
  expoStage,
  expoTone,
  type ExpoKeys,
  firstSent,
  leadOf,
  onPass,
  orderHasAllergy,
  orderKey,
  passTickets,
  readStationKind,
  servedLabel,
  servedText,
  stillToServe,
  stationLine,
  stationNames,
  topicsFor,
  upElsewhere,
  upSaid,
  upWord,
  writeStationKind,
} from "./expo-logic";

const ticket = (seq: number, station: string, status: KitchenTicketResponse["status"], sentAt = "2026-11-04T08:00:00Z"): KitchenTicketResponse =>
  ({ order_id: "ord_A", ticket_seq: seq, station, status, sent_at: sentAt, lines: [], notes: [] }) as unknown as KitchenTicketResponse;
const order = (...tickets: KitchenTicketResponse[]): ExpoOrderResponse => ({ order_id: "ord_A", tickets });
const board = (...orders: ExpoOrderResponse[]): ExpoBoardResponse =>
  ({
    station: "pass",
    orders,
    more: false,
    stations: [
      { code: "kitchen", name: "Kitchen" },
      { code: "bar", name: "Bar" },
    ],
    recall_minutes: 30,
    warn_after_minutes: 5,
    late_after_minutes: 12,
  }) as ExpoBoardResponse;
const names = stationNames(board());
const timing = { warn: 5, late: 12 };
const at = (minutes: number) => Date.parse("2026-11-04T08:00:00Z") + minutes * 60_000;

describe("the expo's board (ADR-453)", () => {
  it("says each ticket by its station and where it is", () => {
    expect(expoStage(ticket(1, "kitchen", "fired"))).toBe("new");
    expect(expoStage(ticket(1, "kitchen", "in_progress"))).toBe("preparing");
    expect(stationLine(ticket(1, "kitchen", "ready"), names)).toBe("Kitchen · Ready");
    expect(stationLine(ticket(2, "bar", "in_progress"), names)).toBe("Bar · Preparing");
    // A station the board does not name: its code.
    expect(stationLine(ticket(3, "grill", "fired"), names)).toBe("grill · New");
  });

  it("serves what is on the pass: all of it, or the stations that are up", () => {
    const making = order(ticket(1, "kitchen", "fired"), ticket(2, "bar", "in_progress"));
    expect(servedLabel(making, names)).toBeNull();
    expect(upWord(making)).toBe("Making");
    const coffee = order(ticket(1, "kitchen", "in_progress"), ticket(2, "bar", "ready"));
    expect(servedLabel(coffee, names)).toBe("Served · Bar");
    expect(onPass(coffee).map((t) => t.ticket_seq)).toEqual([2]);
    expect(upWord(coffee)).toBe("1 of 2 up");
    const both = order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "ready"));
    expect(servedLabel(both, names)).toBe("Served");
    expect(upWord(both)).toBe("All up");
    // Two of a station's tickets up and one still made: the station is named once.
    const rounds = order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "ready"), ticket(4, "kitchen", "ready"), ticket(5, "grill", "fired"));
    expect(servedLabel(rounds, names)).toBe("Served · Kitchen + Bar");
  });

  // One word on the band, as a station's card has, and how far the order is before its source (ADR-752, 4; ADR-759).
  it.each([
    { name: "none up", up: [false, false], words: { calm: ["New", ""], waiting: ["Waiting", ""], late: ["Late", ""] } },
    { name: "one of two up", up: [true, false], words: { calm: ["Making", "1 of 2 up"], waiting: ["Waiting", "1 of 2 up"], late: ["Late", "1 of 2 up"] } },
    { name: "all up", up: [true, true], words: { calm: ["All up", ""], waiting: ["All up", ""], late: ["All up", "Late"] } },
  ] as const)("says the order's state in one word, and how far it is after it: $name", ({ up, words }) => {
    const o = order(...up.map((ready, i) => ticket(i + 1, i ? "bar" : "kitchen", ready ? "ready" : "fired")));
    for (const time of ["calm", "waiting", "late"] as const) expect([chipWord(o, time), upSaid(o, time)], time).toEqual(words[time]);
  });

  it("says New until a station starts, as the stations' own cards do (KDS-59)", () => {
    const fresh = order(ticket(1, "kitchen", "fired"), ticket(2, "bar", "fired"));
    expect([chipWord(fresh, "calm"), upWord(fresh)]).toEqual(["New", "New"]);
    const begun = order(ticket(1, "kitchen", "fired"), ticket(2, "bar", "in_progress"));
    expect([chipWord(begun, "calm"), upWord(begun)]).toEqual(["Making", "Making"]);
    // Waited on, the time speaks first, started or not.
    expect(chipWord(fresh, "late")).toBe("Late");
  });

  it("marks an order with an allergy on any of its tickets, a voided dish's not (KDS-55)", () => {
    const nut = (status: "active" | "voided") =>
      ({
        ...ticket(2, "bar", "fired"),
        lines: [{ id: 1, name: "Shake", qty: 1, status, modifiers: [{ name: "Peanuts", kind: "allergy" }] }],
      }) as unknown as KitchenTicketResponse;
    expect(orderHasAllergy(order(ticket(1, "kitchen", "fired"), nut("active")))).toBe(true);
    expect(orderHasAllergy(order(ticket(1, "kitchen", "fired"), nut("voided")))).toBe(false);
  });

  it("times a table from its first ticket, and says all up before any time", () => {
    const o = order(ticket(4, "bar", "fired", "2026-11-04T08:03:00Z"), ticket(1, "kitchen", "fired", "2026-11-04T08:00:00Z"));
    expect(firstSent(o)).toBe("2026-11-04T08:00:00Z");
    expect(leadOf(o)?.ticket_seq).toBe(4);
    expect(expoTone(o, at(2), timing)).toBe("calm");
    expect(expoTone(o, at(6), timing)).toBe("waiting");
    expect(expoTone(o, at(13), timing)).toBe("late");
    const up = order(ticket(1, "kitchen", "ready"));
    expect(expoTone(up, at(20), timing)).toBe("up");
  });

  it("says the load in orders, each in the one colour its card has (ADR-752, 9; ADR-759)", () => {
    const sent = (minute: number, status: KitchenTicketResponse["status"] = "fired") => order(ticket(1, "kitchen", status, new Date(at(minute)).toISOString()));
    const b = board(sent(0), sent(0, "ready"), sent(6), sent(11), sent(11, "ready"));
    // All up is the expo's to run, whatever its time: not among the late, so neither is it in the late reminder.
    expect(expoLoad(b, at(13), timing)).toEqual({ toServe: 5, more: false, allUp: 2, late: 1, waiting: 1 });
    expect(expoLoad({ ...b, more: true }, at(13), timing)?.more).toBe(true);
    expect(expoLoad(board(), at(13), timing)).toEqual({ toServe: 0, more: false, allUp: 0, late: 0, waiting: 0 });
    expect(expoLoad(undefined, at(13), timing)).toBeNull();
  });

  it("toasts what it served, the stations named when only some were up", () => {
    const coffee = order(ticket(1, "kitchen", "in_progress"), ticket(2, "bar", "ready"));
    expect(servedText("#0033", coffee, names)).toBe("#0033: Bar served");
    expect(servedText("T4", order(ticket(1, "kitchen", "ready")), names)).toBe("T4 served");
  });

  it("keys a card by its order, and keeps a lost Served to send again only while its tickets are up", () => {
    expect(orderKey(ticket(4, "bar", "ready"))).toBe("ord_A");
    const b = board(order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "in_progress")));
    expect(stillToServe(b, "ord_A", [1])).toBe(true);
    expect(stillToServe(b, "ord_A", [1, 2])).toBe(false);
    expect(stillToServe(b, "ord_B", [1])).toBe(false);
    expect(stillToServe(undefined, "ord_A", [1])).toBe(false);
  });

  it("hears what reaches the pass, from the first read on", () => {
    expect(passTickets(undefined)).toBeUndefined();
    const b = board(order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "fired")), order(ticket(3, "bar", "ready")));
    expect(passTickets(b)?.map((t) => t.ticket_seq)).toEqual([1, 3]);
  });

  it("listens to the venue as an expo, and to its own station otherwise", () => {
    expect(topicsFor("pass", "expo")).toEqual(["venue"]);
    expect(topicsFor("bar", "prep")).toEqual(["station:bar"]);
    expect(topicsFor("bar", null)).toEqual(["station:bar"]);
    expect(topicsFor(null, null)).toEqual([]);
  });

  it("keeps the station's kind on the device", () => {
    const kept = new Map<string, string>();
    const storage = {
      getItem: (k: string) => kept.get(k) ?? null,
      setItem: (k: string, v: string) => void kept.set(k, v),
      removeItem: (k: string) => void kept.delete(k),
    };
    expect(readStationKind(storage)).toBeNull();
    writeStationKind(storage, "expo");
    expect(readStationKind(storage)).toBe("expo");
    writeStationKind(storage, null);
    expect(readStationKind(storage)).toBeNull();
    kept.set("mez.kitchen.station_kind", "line");
    expect(readStationKind(storage)).toBeNull();
    expect(readStationKind(null)).toBeNull();
  });
});

describe("an order all up on another page (KDS-45, ADR-762)", () => {
  const pages = new Map([
    ["first", [0]],
    ["cut", [0, 1]],
    ["second", [1]],
    ["third", [2]],
    ["fourth", [3, 4]],
  ]);
  const all = [...pages.keys()];

  it("is all up only with every ticket of it on the pass", () => {
    expect(allUp(order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "ready")))).toBe(true);
    expect(allUp(order(ticket(1, "kitchen", "ready"), ticket(2, "bar", "in_progress")))).toBe(false);
    expect(allUp(order())).toBe(false);
  });

  it("is past the page or before it, and never one in view", () => {
    expect(upElsewhere(all, pages, 0)).toEqual({ oldest: 0, back: 0, past: 3 });
    // On the second page the cut one is still in view, and the way to the first is Oldest.
    expect(upElsewhere(all, pages, 1)).toEqual({ oldest: 1, back: 0, past: 2 });
  });

  it("is under the button that leads to it: Oldest for the first page, Back for one between", () => {
    expect(upElsewhere(all, pages, 2)).toEqual({ oldest: 2, back: 1, past: 1 });
    expect(upElsewhere(all, pages, 4)).toEqual({ oldest: 2, back: 2, past: 0 });
  });

  it("is not said before the board has measured where it is", () => {
    expect(upElsewhere(["new"], pages, 0)).toEqual({ oldest: 0, back: 0, past: 0 });
  });
});

describe("the expo's keys (EK-6, ADR-592)", () => {
  // Four orders in the board's order; B and D have something on the pass, A and C are still cooking.
  const keys = (over: Partial<ExpoKeys> = {}): ExpoKeys => ({
    order: ["A", "B", "C", "D"],
    slots: ["A", "B", "C"],
    selected: null,
    up: new Set(["B", "D"]),
    undo: null,
    ...over,
  });

  it("picks by slot, steps by arrow and lets go, as a station's board does", () => {
    expect(expoKeyMove("2", keys())).toEqual({ kind: "select", id: "B" });
    expect(expoKeyMove("4", keys())).toBeNull(); // no fourth slot on the page
    expect(expoKeyMove("0", keys())).toBeNull(); // nor a tenth
    const ten = Array.from({ length: 11 }, (_, i) => `O${i + 1}`);
    expect(expoKeyMove("0", keys({ order: ten, slots: ten.slice(0, 10) }))).toEqual({ kind: "select", id: "O10" });
    expect(expoKeyMove("ArrowDown", keys())).toEqual({ kind: "select", id: "A" });
    expect(expoKeyMove("ArrowRight", keys({ selected: "C" }))).toEqual({ kind: "select", id: "D" });
    expect(expoKeyMove("Escape", keys({ selected: "C" }))).toEqual({ kind: "clear" });
  });

  it("serves the picked order with Enter or Space", () => {
    expect(expoKeyMove("Enter", keys({ selected: "D" }))).toEqual({ kind: "act", id: "D" });
    expect(expoKeyMove(" ", keys({ selected: "B" }))).toEqual({ kind: "act", id: "B" });
  });

  it("with none picked, serves the first in view with something on the pass, so a bump bar's Bump key works", () => {
    expect(expoKeyMove("Enter", keys())).toEqual({ kind: "act", id: "B" });
    // Nothing up on the page in view: the first up on the board, as a station's Enter falls back to its order.
    expect(expoKeyMove("Enter", keys({ slots: ["A", "C"] }))).toEqual({ kind: "act", id: "B" });
    expect(expoKeyMove("Enter", keys({ up: new Set() }))).toBeNull();
    // One whose Served is on its way is passed over (ADR-763); with no other, it is that one, and one tap.
    expect(expoKeyMove("Enter", keys({ up: new Set(["B", "D"]), leaving: new Set(["B"]) }))).toEqual({ kind: "act", id: "D" });
    expect(expoKeyMove("Enter", keys({ up: new Set(["B"]), leaving: new Set(["B"]) }))).toEqual({ kind: "act", id: "B" });
    // A pick let go because its order left moves nothing (KDS-38).
    expect(expoKeyMove("Enter", keys({ lost: true }))).toBeNull();
  });

  it("makes Backspace the last Served's Undo while it is offered, and nothing after", () => {
    expect(expoKeyMove("Backspace", keys({ undo: "ord_9" }))).toEqual({ kind: "recall", id: "ord_9" });
    expect(expoKeyMove("Backspace", keys())).toBeNull();
    // A pick lost to another screen does not keep the Undo from its key.
    expect(expoKeyMove("Backspace", keys({ undo: "ord_9", lost: true }))).toEqual({ kind: "recall", id: "ord_9" });
  });

  it("takes Space as Enter, steps back with the left and up arrows, and lets a lost pick go with Escape", () => {
    expect(expoKeyMove(" ", keys())).toEqual({ kind: "act", id: "B" });
    expect(expoKeyMove("ArrowUp", keys({ selected: "C" }))).toEqual({ kind: "select", id: "B" });
    expect(expoKeyMove("ArrowLeft", keys({ selected: "A" }))).toBeNull(); // the first has none before it
    expect(expoKeyMove("Escape", keys({ lost: true }))).toEqual({ kind: "clear" });
    expect(expoKeyMove("Escape", keys())).toBeNull();
    // A new pick after one was lost is served as any pick is.
    expect(expoKeyMove("Enter", keys({ selected: "D", lost: true }))).toEqual({ kind: "act", id: "D" });
  });
});
