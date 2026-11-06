import { describe, expect, it } from "vitest";
import type { LiveFloorResponse, LiveTableResponse } from "../../../shared/api-types";
import { agoWords, cardWords, filterCounts, groupOf, groupOrder, needsYou, needWords, tableGroupOf, tableGroups, tablesShown } from "./waiter-logic";

const table = (extra: Partial<LiveTableResponse> = {}): LiveTableResponse => ({
  id: 1,
  area_id: 10,
  name: "T1",
  seats: 4,
  shape: "square",
  x: 0,
  y: 0,
  status: "free",
  covers: 0,
  orders: [],
  ...extra,
});

const floor = (tables: LiveTableResponse[]): LiveFloorResponse => ({
  grid: { columns: 6, rows: 4 },
  areas: [
    { id: 10, name: "Main", active: true },
    { id: 20, name: "Terrace", active: true },
  ],
  tables,
});

const evening = [
  table({ id: 1, name: "T1", status: "ordered", covers: 4, orders: ["a"] }),
  table({ id: 2, name: "T2" }),
  table({ id: 3, name: "T10", status: "settling", covers: 5, orders: ["b"] }),
  table({ id: 4, name: "T3", status: "seated", covers: 2, orders: ["c"] }),
  table({ id: 5, name: "P1", area_id: 20, status: "dirty" }),
];

describe("groupOf", () => {
  it("keeps a table seated apart from one that has ordered: Occupied hid which had not (TBS-11)", () => {
    expect(groupOf("seated")).toBe("seated");
    expect(groupOf("ordered")).toBe("ordered");
  });
  it("gives the other three states a group each", () => {
    expect([groupOf("free"), groupOf("settling"), groupOf("dirty")]).toEqual(["free", "paying", "clear"]);
  });
  it("says each in the till's words", () => {
    expect(groupOrder.map((g) => tableGroups[g].label)).toEqual(["Free", "Seated", "Ordered", "Paying", "To clear"]);
  });
});

describe("a table paid in full (ADR-383)", () => {
  const none = { minor: 0, currency: "INR" };
  const owed = { minor: 33000, currency: "INR" };
  it("is with the tables that ordered, never Paying, and says Paid", () => {
    const paid = table({ status: "settling", balance: none });
    expect(tableGroupOf(paid)).toBe("ordered");
    expect(cardWords(paid)).toEqual({ label: "Paid", tone: "success" });
  });
  it("leaves a table still owing under Paying, the till's word", () => {
    const paying = table({ status: "settling", balance: owed });
    expect(tableGroupOf(paying)).toBe("paying");
    expect(cardWords(paying).label).toBe("Paying");
  });
  it("is not counted as paying", () => {
    const counts = filterCounts([table({ status: "settling", balance: none }), table({ id: 2, status: "settling", balance: owed })]);
    expect(counts.paying).toBe(1);
    expect(counts.ordered).toBe(1);
  });
});

describe("filterCounts", () => {
  it("counts every table under All, and each under its group", () => {
    expect(filterCounts(evening)).toEqual({ all: 5, seated: 1, ordered: 1, paying: 1, clear: 1, free: 1 });
  });
  it("counts nothing on an empty floor", () => {
    expect(filterCounts([])).toEqual({ all: 0, seated: 0, ordered: 0, paying: 0, clear: 0, free: 0 });
  });
});

describe("tablesShown", () => {
  const names = (filter: Parameters<typeof tablesShown>[1], query = "") => tablesShown(floor(evening), filter, query).map((t) => t.name);

  it("lists area by area, and within one the way people count", () => {
    expect(names("all")).toEqual(["T1", "T2", "T3", "T10", "P1"]);
  });
  it("keeps one group", () => {
    expect(names("ordered")).toEqual(["T1"]);
    expect(names("seated")).toEqual(["T3"]);
    expect(names("paying")).toEqual(["T10"]);
  });
  it("finds a table by its number or its name, whatever the case or the spaces", () => {
    expect(names("all", "1")).toEqual(["T1", "T10", "P1"]);
    expect(names("all", " t 10 ")).toEqual(["T10"]);
    expect(names("all", "p")).toEqual(["P1"]);
  });
  it("searches within the group picked", () => {
    expect(names("ordered", "1")).toEqual(["T1"]);
    expect(names("free", "9")).toEqual([]);
  });
});

describe("needsYou", () => {
  const at = (m: number) => new Date(Date.UTC(2026, 10, 6, 14, m)).toISOString();
  const pass = (id: number, name: string, m: number, dishes: number) =>
    table({ id, name, status: "ordered", covers: 2, orders: ["o"], at_pass: { since: at(m), dishes } });
  const dirty = (id: number, name: string, m: number) => table({ id, name, status: "dirty", since: at(m) });
  const asks = (table_id: number, m: number) => ({ table_id, placed_at: at(m) });
  const said = (tables: LiveTableResponse[], requests: { table_id: number; placed_at: string }[] = []) =>
    needsYou(tables, requests).map((n) => `${n.kind} ${n.table.name}`);

  it("is nothing on a quiet floor: tables free, seated and ordering, no food up, no phone asking", () => {
    expect(
      said([table({ id: 2, name: "T2" }), table({ id: 4, name: "T4", status: "seated", covers: 2 }), table({ id: 1, name: "T1", status: "ordered" })]),
    ).toEqual([]);
  });

  it("takes a table to clear with no time on it as nothing to date", () => {
    expect(said([table({ id: 5, name: "P1", status: "dirty" })])).toEqual([]);
  });

  it("puts food on the pass first, then a phone, then a table to clear", () => {
    expect(said([dirty(5, "T5", 10), table({ id: 4, name: "T4", status: "seated", covers: 2 }), pass(3, "T3", 20, 2)], [asks(4, 25)])).toEqual([
      "pass T3",
      "phone T4",
      "clear T5",
    ]);
  });

  it("puts the longest waiting first within each", () => {
    expect(said([pass(3, "T3", 20, 2), pass(6, "T6", 12, 1), dirty(5, "T5", 9), dirty(7, "T7", 3)])).toEqual(["pass T6", "clear T7", "pass T3"]);
  });

  it("gives each kind a card before any has a second: food left on the pass never hides a guest asking", () => {
    const left = [pass(1, "T1", 1, 1), pass(2, "T2", 2, 1), pass(3, "T3", 3, 1)];
    expect(said([...left, table({ id: 4, name: "T4", status: "seated", covers: 2 })], [asks(4, 25)])).toEqual(["pass T1", "phone T4", "pass T2"]);
  });

  it("fills from the next of each kind when one has run out", () => {
    expect(said([pass(1, "T1", 1, 1), dirty(5, "T5", 2), dirty(6, "T6", 3), dirty(7, "T7", 4)])).toEqual(["pass T1", "clear T5", "clear T6"]);
  });

  it("shows three at most", () => {
    expect(needsYou([pass(1, "T1", 1, 1), pass(2, "T2", 2, 1), pass(3, "T3", 3, 1), pass(4, "T4", 4, 1)], [])).toHaveLength(3);
  });

  it("dates a phone's ask from its first request, and shows the table once", () => {
    const needs = needsYou([table({ id: 4, name: "T4", status: "seated", covers: 2 })], [asks(4, 30), asks(4, 21)]);
    expect(needs).toHaveLength(1);
    expect(needs[0]?.since).toBe(at(21));
  });

  it("takes a table with no dishes on the pass as having nothing there", () => {
    expect(said([table({ id: 3, name: "T3", status: "ordered", at_pass: { since: at(1), dishes: 0 } })])).toEqual([]);
  });
});

describe("needWords", () => {
  const now = Date.UTC(2026, 10, 6, 14, 30);
  const since = (m: number) => new Date(now - m * 60_000).toISOString();
  it("says the table, what it wants and since when", () => {
    const t3 = table({ name: "T3", status: "ordered" });
    expect(needWords({ kind: "pass", table: t3, since: since(1), dishes: 2 }, now)).toEqual({ title: "T3 · At the pass", line: "Ready 1 min ago · 2 dishes" });
    expect(needWords({ kind: "pass", table: t3, since: since(0), dishes: 1 }, now).line).toBe("Ready just now · 1 dish");
    expect(needWords({ kind: "phone", table: table({ name: "T4" }), since: since(3), dishes: 0 }, now)).toEqual({
      title: "T4 · A phone wants to order",
      line: "Asked 3 min ago",
    });
    expect(needWords({ kind: "clear", table: table({ name: "T5" }), since: since(4), dishes: 0 }, now)).toEqual({
      title: "T5 · Ready to clear",
      line: "Guests left 4 min ago",
    });
  });
});

describe("agoWords", () => {
  const now = Date.UTC(2026, 10, 6, 14, 30);
  const ago = (ms: number) => agoWords(new Date(now - ms).toISOString(), now);
  it("is in minutes, then hours", () => {
    expect(ago(20_000)).toBe("just now");
    expect(ago(60_000)).toBe("1 min ago");
    expect(ago(59 * 60_000)).toBe("59 min ago");
    expect(ago(60 * 60_000)).toBe("1 h ago");
    expect(ago(150 * 60_000)).toBe("2 h ago");
  });
  it("never says a time to come", () => {
    expect(ago(-90_000)).toBe("just now");
  });
});
