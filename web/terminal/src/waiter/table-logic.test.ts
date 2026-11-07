import { describe, expect, it } from "vitest";
import type { LineResponse, LiveTableResponse } from "../../../shared/api-types";
import {
  backFromOrder,
  cardOpens,
  courseHeading,
  courseState,
  courseWords,
  detailOrder,
  lineMark,
  orderBarLine,
  passLines,
  passText,
  seatedText,
} from "./table-logic";

const table = (extra: Partial<LiveTableResponse> = {}): LiveTableResponse => ({
  id: 1,
  area_id: 10,
  name: "T1",
  seats: 4,
  shape: "square",
  x: 0,
  y: 0,
  status: "ordered",
  covers: 2,
  orders: ["ord_A"],
  ...extra,
});

const line = (id: number, extra: Partial<LineResponse> = {}): LineResponse =>
  ({ id, station: "kitchen", status: "active", sent: false, course_fired: false, ...extra }) as LineResponse;

describe("detailOrder", () => {
  it("is the one order at a table with guests", () => {
    expect(detailOrder(table())).toBe("ord_A");
    expect(detailOrder(table({ status: "seated" }))).toBe("ord_A");
    expect(detailOrder(table({ status: "settling" }))).toBe("ord_A");
  });
  it("is none for a table that is free or to clear: the floor seats and clears", () => {
    expect(detailOrder(table({ status: "free", orders: [] }))).toBeNull();
    expect(detailOrder(table({ status: "dirty", orders: [] }))).toBeNull();
  });
  it("is none for a table with several orders: the floor asks which", () => {
    expect(detailOrder(table({ orders: ["ord_A", "ord_B"] }))).toBeNull();
  });
});

describe("courseState", () => {
  const group = (state: "sent" | "served" | "waiting" | "held", lines: LineResponse[]) => ({ state, lines });
  const sent = [line(2, { sent: true }), line(3, { sent: true }), line(4, { station: "", sent: true })];
  const set = (...ids: number[]) => new Set(ids);

  it("keeps the order's own word for a course to send, held or served", () => {
    expect(courseState(group("waiting", sent), set(), set())).toBe("waiting");
    expect(courseState(group("held", sent), set(), set())).toBe("held");
    expect(courseState(group("served", sent), set(), set(2, 3))).toBe("served");
  });

  it("is with the kitchen while a dish of it is still being made", () => {
    expect(courseState(group("sent", sent), set(), set())).toBe("sent");
    expect(courseState(group("sent", sent), set(2), set())).toBe("sent");
  });

  it("is served once every dish is served or gone from the pass", () => {
    expect(courseState(group("sent", sent), set(), set(2, 3))).toBe("served");
  });

  it("is ready at the pass once every dish is up, the rest served", () => {
    expect(courseState(group("sent", sent), set(2, 3), set())).toBe("ready");
    expect(courseState(group("sent", sent), set(3), set(2))).toBe("ready");
  });

  it("leaves out what no station makes (a line with no station waits for no one)", () => {
    expect(courseState(group("sent", [line(4, { station: "", sent: true }), line(2, { sent: true })]), set(2), set())).toBe("ready");
  });

  it("has no state for a course nothing of which a station makes: no kitchen has it", () => {
    expect(courseState(group("sent", [line(4, { station: "", sent: true })]), set(), set())).toBe("none");
  });

  it("gives each state a word and a tone: good news green", () => {
    expect(courseWords.ready).toEqual({ word: "Ready at the pass", tone: "success" });
    expect(courseWords.waiting.word).toBe("To send");
    expect(courseWords.sent.word).toBe("With the kitchen");
  });
});

describe("courseHeading", () => {
  it("numbers a course and names it", () => {
    expect(courseHeading({ course: 2, name: "Dessert" }, 3)).toBe("2 · Dessert");
  });
  it("says Items for an order with no courses at all", () => {
    expect(courseHeading({ course: 0, name: "No course" }, 1)).toBe("Items");
  });
  it("says No course for the lines without one beside courses", () => {
    expect(courseHeading({ course: 0, name: "No course" }, 2)).toBe("No course");
  });
});

describe("lineMark", () => {
  const ready = new Set([2]);
  const served = new Set([3]);
  it("marks a dish ahead of its course still with the kitchen", () => {
    expect(lineMark("sent", 2, ready, served)).toBe("Ready");
    expect(lineMark("sent", 3, ready, served)).toBe("Served");
    expect(lineMark("sent", 4, ready, served)).toBeNull();
  });
  it("marks a dish already out in a course with one more to send, or held", () => {
    expect(lineMark("waiting", 2, ready, served)).toBe("Ready");
    expect(lineMark("held", 3, ready, served)).toBe("Served");
  });
  it("marks nothing where its course says it already", () => {
    expect(lineMark("ready", 2, ready, served)).toBeNull();
    expect(lineMark("served", 3, ready, served)).toBeNull();
  });
});

describe("passLines", () => {
  const tickets = [
    { status: "ready", ready_at: "2026-11-06T17:20:00Z", line_ids: [2, 3] },
    { status: "ready", ready_at: "2026-11-06T16:40:00Z", line_ids: [6] },
    { status: "in_progress", line_ids: [4] },
    { status: "collected", line_ids: [5] },
  ] as unknown as Parameters<typeof passLines>[0]["tickets"];
  const shape = (p: ReturnType<typeof passLines>) => ({ onPass: [...p.onPass], gone: [...p.gone] });

  it("is the lines of a bumped ticket the boards still show, from the table's own at_pass (ADR-487)", () => {
    expect(shape(passLines({ tickets }, { since: "2026-11-06T17:20:00Z" }))).toEqual({ onPass: [2, 3], gone: [6] });
  });
  it("is none on the pass, every bumped one gone, for a table whose pass the boards have let go", () => {
    expect(shape(passLines({ tickets }, undefined))).toEqual({ onPass: [], gone: [2, 3, 6] });
  });
  it("is never a dish done on a ticket still being made (ADR-449), nor one served", () => {
    const p = passLines({ tickets }, { since: "2026-11-06T16:00:00Z" });
    expect(p.onPass.has(4) || p.gone.has(4) || p.onPass.has(5) || p.gone.has(5)).toBe(false);
  });
});

describe("seatedText", () => {
  it("says who is at the table and since when, in the venue's time", () => {
    expect(seatedText(4, "2026-10-05T13:44:00Z", "Asia/Kolkata")).toBe("4 guests · seated 7:14 PM");
    expect(seatedText(1, "2026-10-05T13:44:00Z", "Asia/Kolkata")).toBe("1 guest · seated 7:14 PM");
  });
  it("leaves out what it does not know", () => {
    expect(seatedText(0, "2026-10-05T13:44:00Z", "Asia/Kolkata")).toBe("seated 7:14 PM");
    expect(seatedText(3, undefined, "Asia/Kolkata")).toBe("3 guests");
  });
});

describe("passText", () => {
  it("says since when, and how many dishes", () => {
    expect(passText({ since: "2026-10-05T14:18:00Z", dishes: 2 }, "Asia/Kolkata")).toBe("Ready since 7:48 PM · 2 dishes");
    expect(passText({ since: "2026-10-05T14:18:00Z", dishes: 1 }, "Asia/Kolkata")).toBe("Ready since 7:48 PM · 1 dish");
  });
});

describe("cardOpens", () => {
  it("opens the table's own screen for a table with one order", () => {
    expect(cardOpens(table())).toBe("detail");
    expect(cardOpens(table({ status: "seated" }))).toBe("detail");
  });
  it("seats a free table and clears one to clear, where the waiter stands", () => {
    expect(cardOpens(table({ status: "free", orders: [] }))).toBe("seat");
    expect(cardOpens(table({ status: "dirty", orders: [] }))).toBe("clear");
  });
  it("leaves a table with several orders, or none where one should be, to the floor", () => {
    expect(cardOpens(table({ orders: ["ord_A", "ord_B"] }))).toBe("floor");
    expect(cardOpens(table({ orders: [] }))).toBe("floor");
  });
});

describe("backFromOrder", () => {
  it("goes back to the table's own screen for an order at a table", () => {
    expect(backFromOrder({ table_id: 4 })).toEqual({ href: "/waiter/table/4", label: "Back to the table" });
  });
  it("goes back to the tables for an order with no table", () => {
    expect(backFromOrder({})).toEqual({ href: "/waiter", label: "Back to the tables" });
  });
});

describe("orderBarLine", () => {
  const floor = (areas: string[]) => ({
    areas: areas.map((name, i) => ({ id: 10 + i, name, active: true })),
    tables: [table({ id: 4, area_id: 11 })],
  });
  it("says the guests and the area: the rail's head has the order's number", () => {
    expect(orderBarLine({ table_id: 4, covers: 4 }, true, floor(["Inside", "Terrace"]))).toBe("4 guests · Terrace");
  });
  it("leaves the area out where the floor has one", () => {
    expect(orderBarLine({ table_id: 4, covers: 1 }, true, { ...floor(["Floor"]), tables: [table({ id: 4, area_id: 10 })] })).toBe("1 guest");
  });
  it("counts only the areas in use", () => {
    const shut = {
      ...floor(["Inside", "Terrace"]),
      areas: [
        { id: 10, name: "Inside", active: false },
        { id: 11, name: "Terrace", active: true },
      ],
    };
    expect(orderBarLine({ table_id: 4, covers: 2 }, true, shut)).toBe("2 guests");
  });
  it("is a new order before the order opens", () => {
    expect(orderBarLine({ table_id: 4, covers: 4 }, false, floor(["Inside", "Terrace"]))).toBe("4 guests · Terrace · New order");
    expect(orderBarLine({ covers: 0 }, false, floor(["Inside", "Terrace"]))).toBe("New order");
  });
  it("is nothing for an open counter order, and waits for a floor it has not read", () => {
    expect(orderBarLine({ covers: 0 }, true, floor(["Inside", "Terrace"]))).toBe("");
    expect(orderBarLine({ table_id: 4, covers: 3 }, true, undefined)).toBe("3 guests");
  });
});
