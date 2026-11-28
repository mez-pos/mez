import { describe, expect, it } from "vitest";
import type { LineResponse, LiveTableResponse, OrderResponse, TicketResponse } from "../../../shared/api-types";
import { billFigure, kitchenFigure, kitchenState, panelPrimary, panelSubline, seatedFigure } from "./panel-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const line = (id: number): LineResponse =>
  ({ id, name: `l${id}`, qty: 1, status: "active", station: "kitchen", sent: false, course_fired: false, due: inr(10000), gross: inr(10000) }) as LineResponse;

const withLine = (id: number, extra: Partial<LineResponse> = {}): LineResponse => ({ ...line(id), ...extra });

const ticket = (lineIds: number[], status: TicketResponse["status"]): TicketResponse =>
  ({ seq: 1, station: "kitchen", line_ids: lineIds, at: "2026-11-03T08:00:00Z", status }) as TicketResponse;

const order = (lines: LineResponse[], tickets: TicketResponse[] = [], totals: Partial<OrderResponse["totals"]> = {}): OrderResponse =>
  ({
    id: "ord_1",
    status: "open",
    invoiced: false,
    currency: "INR",
    lines,
    tickets,
    notes: [],
    totals: { total: inr(30000), paid: inr(0), balance_due: inr(30000), net_paid: inr(0), ...totals },
  }) as unknown as OrderResponse;

// A table seated at 1:32 PM in Kolkata, unless `since` is null: one nobody has sat at.
const table = (extra: Partial<LiveTableResponse> = {}, since: string | null = "2026-11-03T08:02:00Z"): LiveTableResponse => ({
  ...(since ? { since } : {}),
  id: 1,
  area_id: 1,
  name: "T6",
  seats: 6,
  shape: "square",
  x: 0,
  y: 0,
  status: "ordered",
  covers: 6,
  orders: ["ord_1"],
  ...extra,
});

const none = new Set<number>();
const courseName = (c: number | undefined) => (c === 2 ? "Mains" : null);

describe("kitchenState", () => {
  const o = order(
    [
      withLine(1, { sent: true }),
      withLine(2, { sent: true }),
      withLine(3, { sent: true }),
      withLine(4),
      withLine(5, { course: 2 }),
      withLine(6, { station: "" }),
      withLine(7, { status: "voided" }),
      withLine(8, { sent: true }),
    ],
    [ticket([1], "ready"), ticket([2], "in_progress"), ticket([3], "collected")],
  );
  const cases: [string, number, ReadonlySet<number>, string | null][] = [
    ["on the pass", 1, none, "Ready"],
    ["with the kitchen", 2, none, "Preparing"],
    ["taken from the pass", 3, none, "Served"],
    ["not sent", 4, none, "Not sent"],
    ["held for its course", 5, new Set([5]), "Waits for Mains"],
    ["no station makes it", 6, none, null],
    ["voided: its own chip says so", 7, none, null],
    ["sent to a station with no ticket read", 8, none, "Sent"],
  ];
  it("gives a comped dish its kitchen word: it is still made, the birthday dessert", () => {
    const comped = order([withLine(1, { status: "comped", sent: true })], [ticket([1], "ready")]);
    expect(kitchenState(comped.lines[0] as LineResponse, comped, none, courseName)?.word).toBe("Ready");
  });
  it("says Ready of a dish done ahead of its ticket, and Served once the ticket is (ADR-449)", () => {
    const o2 = order(
      [withLine(1, { sent: true, done: true }), withLine(2, { sent: true }), withLine(3, { sent: true, done: true })],
      [ticket([1, 2], "in_progress"), ticket([3], "collected")],
    );
    const word = (id: number) => kitchenState(o2.lines.find((x) => x.id === id) as LineResponse, o2, none, courseName)?.word;
    expect(word(1)).toBe("Ready");
    expect(word(2)).toBe("Preparing");
    expect(word(3)).toBe("Served");
  });
  it("says Served of a dish the boards have let go, as the waiter's table does (Task 53)", () => {
    const left = order([withLine(1, { sent: true }), withLine(2, { sent: true })], [{ ...ticket([1], "ready"), off_pass: true }, ticket([2], "ready")]);
    const word = (id: number) => kitchenState(left.lines.find((x) => x.id === id) as LineResponse, left, none, courseName)?.word;
    expect(word(1)).toBe("Served");
    expect(word(2)).toBe("Ready");
  });
  it("reads a line in two tickets by the further one", () => {
    const twice = order([withLine(1, { sent: true })], [ticket([1], "fired"), ticket([1], "ready")]);
    expect(kitchenState(twice.lines[0] as LineResponse, twice, none, courseName)?.word).toBe("Ready");
  });
  it.each(cases)("%s", (_n, id, held, want) => {
    const l = o.lines.find((x) => x.id === id);
    expect(l && kitchenState(l, o, held, courseName)?.word).toBe(want ?? undefined);
  });
});

describe("kitchenFigure", () => {
  it("says what is not sent first", () => {
    expect(kitchenFigure(order([withLine(1), withLine(2, { sent: true })], [ticket([2], "fired")]), none)).toEqual({
      label: "Not sent",
      value: "1 item",
      tone: "warning",
    });
  });
  it("then what the kitchen is making, then what is ready", () => {
    expect(kitchenFigure(order([withLine(1, { sent: true }), withLine(2, { sent: true })], [ticket([1], "fired"), ticket([2], "ready")]), none)).toEqual({
      label: "Preparing",
      value: "1 item",
      tone: "info",
    });
    expect(kitchenFigure(order([withLine(1, { sent: true }), withLine(2, { sent: true })], [ticket([1, 2], "ready")]), none)).toEqual({
      label: "Ready",
      value: "2 items",
      tone: "success",
    });
  });
  it("counts what the boards have let go as served, not ready (Task 53)", () => {
    const lines = [withLine(1, { sent: true }), withLine(2, { sent: true })];
    expect(kitchenFigure(order(lines, [{ ...ticket([1], "ready"), off_pass: true }, ticket([2], "ready")]), none)).toEqual({
      label: "Ready",
      value: "1 item",
      tone: "success",
    });
    expect(kitchenFigure(order(lines, [{ ...ticket([1, 2], "ready"), off_pass: true }]), none)).toEqual({ label: "Kitchen", value: "Served", tone: "plain" });
  });
  it("counts a comped dish with the rest: it goes to the kitchen too", () => {
    expect(kitchenFigure(order([withLine(1, { status: "comped", sent: true })], [ticket([1], "fired")]), none)).toEqual({
      label: "Preparing",
      value: "1 item",
      tone: "info",
    });
  });
  it("names a course held back, then a kitchen with nothing left to do", () => {
    // The starters have gone and been served; the mains wait to be fired.
    const mains = order([withLine(1, { course: 1, course_fired: true, sent: true }), withLine(2, { course: 2 })], [ticket([1], "collected")]);
    expect(kitchenFigure(mains, new Set([2]))).toEqual({ label: "Held back", value: "1 item", tone: "plain" });
    expect(kitchenFigure(order([withLine(1, { sent: true })], [ticket([1], "collected")]), none)).toEqual({
      label: "Kitchen",
      value: "Served",
      tone: "plain",
    });
    expect(kitchenFigure(order([]), none)).toEqual({ label: "Kitchen", value: "None yet", tone: "plain" });
    expect(kitchenFigure(order([withLine(1, { station: "" })]), none)).toEqual({ label: "Kitchen", value: "None", tone: "plain" });
  });
});

describe("billFigure", () => {
  it("is the bill, then what is still owed, then paid", () => {
    expect(billFigure(order([withLine(1)]))).toEqual({ label: "Bill", amount: inr(30000), tone: "plain" });
    expect(billFigure(order([withLine(1)], [], { paid: inr(10000), balance_due: inr(20000) }))).toEqual({
      label: "Still owed",
      amount: inr(20000),
      tone: "plain",
    });
    expect(billFigure(order([withLine(1)], [], { paid: inr(30000), balance_due: inr(0) }))).toEqual({ label: "Paid", amount: inr(30000), tone: "success" });
  });
});

describe("seatedFigure", () => {
  const now = Date.parse("2026-11-03T08:19:00Z");
  it("is how long the party has sat, in red once they are late", () => {
    expect(seatedFigure(table(), now, 20)).toEqual({ label: "Seated", value: "17m", tone: "plain" });
    // Red and a word: a late party says Late, not only in colour.
    expect(seatedFigure(table(), now, 15)).toEqual({ label: "Late", value: "17m", tone: "danger" });
    expect(seatedFigure(table({}, null), now, 15)).toEqual({ label: "Seated", value: "Just now", tone: "plain" });
    // The tile's rule: a table paid in full is never late, whatever the clock says.
    expect(seatedFigure(table({ status: "settling", balance: inr(0) }), now, 15)).toEqual({ label: "Seated", value: "17m", tone: "plain" });
  });
});

describe("panelSubline", () => {
  it("says who is at the table and since when, in the venue's time", () => {
    expect(panelSubline(table(), "Asia/Kolkata")).toBe("6 guests · seated 1:32 PM");
    expect(panelSubline(table({ covers: 0 }), "Asia/Kolkata")).toBe("No guest count · seated 1:32 PM");
  });
  it("gives a free table's seats, and when a table to clear was left", () => {
    expect(panelSubline(table({ status: "free", covers: 0 }, null), "Asia/Kolkata")).toBe("6 seats");
    expect(panelSubline(table({ status: "dirty", covers: 0, seats: 1 }), "Asia/Kolkata")).toBe("1 seat · left 1:32 PM");
  });
});

describe("panelPrimary", () => {
  const owing = order([withLine(1)]);
  const settling = { ...owing, status: "settling" } as OrderResponse;
  it("adds to the order while the party eats", () => {
    expect(panelPrimary(owing)).toBe("add");
  });
  it("takes the payment once the order is being paid, whatever else is at its table", () => {
    expect(panelPrimary(settling)).toBe("pay");
  });
  it("finishes a paid order still open", () => {
    expect(panelPrimary({ ...order([withLine(1)], [], { paid: inr(30000), balance_due: inr(0) }), status: "settling" } as OrderResponse)).toBe("finish");
  });
  it("adds to a saved order, which Add brings back, and to one with nothing on it", () => {
    expect(panelPrimary({ ...settling, status: "held" } as OrderResponse)).toBe("add");
    expect(panelPrimary({ ...order([]), status: "settling" } as OrderResponse)).toBe("add");
  });
});
