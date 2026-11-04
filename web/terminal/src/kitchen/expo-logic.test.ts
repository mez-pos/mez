import { describe, expect, it } from "vitest";
import type { ExpoBoardResponse, ExpoOrderResponse, KitchenTicketResponse } from "../../../shared/api-types";
import {
  chipWord,
  expoStage,
  expoTone,
  firstSent,
  lateOrders,
  leadOf,
  onPass,
  orderKey,
  passTickets,
  readStationKind,
  servedLabel,
  servedText,
  stillToServe,
  stationLine,
  stationNames,
  topicsFor,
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

  it("says the order's state and its time on one chip, all up first", () => {
    const making = order(ticket(1, "kitchen", "fired"), ticket(2, "bar", "ready"));
    expect(chipWord(making, "calm")).toBe("1 of 2 up");
    expect(chipWord(making, "waiting")).toBe("Waiting · 1 of 2 up");
    expect(chipWord(order(ticket(1, "kitchen", "fired")), "late")).toBe("Late · Making");
    const up = order(ticket(1, "kitchen", "ready"));
    expect(chipWord(up, "calm")).toBe("All up");
    expect(chipWord(up, "waiting")).toBe("All up");
    expect(chipWord(up, "late")).toBe("All up · Late");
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
    expect(lateOrders(board(o, up), at(13), timing)).toBe(1);
    expect(lateOrders(undefined, at(13), timing)).toBeNull();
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
