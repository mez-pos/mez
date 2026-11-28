import { describe, expect, it } from "vitest";
import type { LineResponse, OrderResponse } from "../../../shared/api-types";
import {
  boardStatus,
  courseGroups,
  heldBack,
  passMark,
  readyLines,
  sendLabel,
  sendPlan,
  sendPreview,
  servedLines,
  settlePlan,
  waitsAtClose,
  waitsWords,
} from "./send-logic";

const line = (id: number, course: number, extra: Partial<LineResponse> = {}): LineResponse =>
  ({ id, course, station: "kitchen", status: "active", sent: false, course_fired: false, ...extra }) as LineResponse;

const order = (lines: LineResponse[]): OrderResponse => ({ lines }) as unknown as OrderResponse;

describe("sendPlan", () => {
  it("fires the first course while nothing has gone", () => {
    const plan = sendPlan(order([line(2, 1), line(3, 2), line(4, 1, { station: "bar" })]));
    expect(plan).toEqual({ waiting: 2, firing: 1, next: null });
    expect(sendLabel(plan)).toBe("Send to kitchen");
  });

  it("sends what was added to a fired course, and offers the next course", () => {
    const plan = sendPlan(order([line(2, 1, { sent: true, course_fired: true }), line(3, 2), line(4, 1, { course_fired: true }), line(5, 3), line(6, 2)]));
    expect(plan).toEqual({ waiting: 1, firing: null, next: { course: 2, lines: 2 } });
  });

  it("sends lines in no course at once", () => {
    expect(sendPlan(order([line(2, 0), line(3, 2)]))).toEqual({ waiting: 2, firing: 2, next: null });
  });

  it("leaves out voided, sent and stationless lines", () => {
    const plan = sendPlan(order([line(2, 1, { status: "voided" }), line(3, 1, { sent: true, course_fired: true }), line(4, 1, { station: "" })]));
    expect(plan).toEqual({ waiting: 0, firing: null, next: null });
    expect(sendLabel(plan)).toBe("Sent");
  });

  it("says Send to kitchen, not Sent, on an order with nothing on it (TBS-10)", () => {
    expect(sendLabel(sendPlan(order([])), false)).toBe("Send to kitchen");
  });

  it("is nothing without an order", () => {
    expect(sendPlan(undefined)).toEqual({ waiting: 0, firing: null, next: null });
  });
});

describe("readyLines", () => {
  it("is the lines on tickets the kitchen has bumped", () => {
    const o = {
      lines: [],
      tickets: [
        { seq: 3, station: "bar", line_ids: [2], at: "", status: "ready" },
        { seq: 5, station: "kitchen", line_ids: [4], at: "", status: "fired" },
      ],
    } as unknown as OrderResponse;
    expect([...readyLines(o)]).toEqual([2]);
    expect(readyLines(undefined).size).toBe(0);
  });
  it("takes a dish done ahead of its ticket as ready, and not one served or voided (ADR-449)", () => {
    const o = {
      lines: [
        { id: 4, done: true, status: "active" },
        { id: 6, done: false, status: "active" },
        { id: 7, done: true, status: "voided" },
        { id: 9, done: true, status: "active" },
      ],
      tickets: [
        { seq: 5, station: "kitchen", line_ids: [4, 6, 7], at: "", status: "in_progress" },
        { seq: 8, station: "kitchen", line_ids: [9], at: "", status: "collected" },
      ],
    } as unknown as OrderResponse;
    expect([...readyLines(o)]).toEqual([4]);
  });
});

describe("boardStatus", () => {
  it("is a ticket's own status, but served where the boards have let it go (Task 53)", () => {
    expect(boardStatus({ status: "ready" })).toBe("ready");
    expect(boardStatus({ status: "ready", off_pass: true })).toBe("collected");
    expect(boardStatus({ status: "fired", off_pass: false })).toBe("fired");
    expect(boardStatus({ status: "collected" })).toBe("collected");
  });
});

describe("passMark", () => {
  it("says a table's food on the pass as one word, changed by either half (Task 53)", () => {
    const at = { since: "2026-11-17T14:34:38Z", dishes: 1 };
    expect(passMark(undefined)).toBe("");
    expect(passMark(at)).not.toBe("");
    expect(passMark({ ...at })).toBe(passMark(at));
    expect(passMark({ ...at, dishes: 2 })).not.toBe(passMark(at));
    expect(passMark({ ...at, since: "2026-11-17T14:40:00Z" })).not.toBe(passMark(at));
  });
});

describe("a ticket the boards have let go (Task 53)", () => {
  const o = {
    lines: [{ id: 2, done: false, status: "active" }],
    tickets: [
      { seq: 3, station: "kitchen", line_ids: [2], at: "", status: "ready", off_pass: true },
      { seq: 5, station: "bar", line_ids: [4], at: "", status: "ready" },
    ],
  } as unknown as OrderResponse;
  it("is served, not ready, as the boards show it", () => {
    expect([...readyLines(o)]).toEqual([4]);
    expect([...servedLines(o)]).toEqual([2]);
  });
  it("leaves a course served once all of it is served or let go", () => {
    const course = {
      lines: [line(2, 1, { sent: true, course_fired: true }), line(4, 1, { sent: true, course_fired: true })],
      tickets: o.tickets,
    } as unknown as OrderResponse;
    expect(courseGroups(course, () => "Mains")[0]?.state).toBe("sent");
    const both = { ...course, tickets: o.tickets.map((t) => ({ ...t, off_pass: true })) };
    expect(courseGroups(both, () => "Mains")[0]?.state).toBe("served");
  });
});

describe("servedLines", () => {
  it("is the lines on tickets taken from the pass to the guest (ADR-452)", () => {
    const o = {
      lines: [{ id: 2, done: false, status: "active" }],
      tickets: [
        { seq: 3, station: "bar", line_ids: [2], at: "", status: "collected" },
        { seq: 5, station: "kitchen", line_ids: [4], at: "", status: "ready" },
        { seq: 6, station: "kitchen", line_ids: [8], at: "", status: "fired" },
      ],
    } as unknown as OrderResponse;
    expect([...servedLines(o)]).toEqual([2]);
    expect(servedLines(undefined).size).toBe(0);
  });
  it("leaves out a line also on a ticket still made or on the pass: that ticket is what the guest waits for", () => {
    const o = {
      lines: [],
      tickets: [
        { seq: 3, station: "kitchen", line_ids: [2, 4], at: "", status: "collected" },
        { seq: 7, station: "kitchen", line_ids: [4], at: "", status: "fired" },
      ],
    } as unknown as OrderResponse;
    expect([...servedLines(o)]).toEqual([2]);
    // Picked up by a cook, or on the pass: the same.
    for (const status of ["in_progress", "ready"]) {
      const again = {
        lines: [],
        tickets: [
          { ...o.tickets[0], status: "collected" },
          { ...o.tickets[1], status },
        ],
      } as unknown as OrderResponse;
      expect([...servedLines(again)], status).toEqual([2]);
    }
  });
});

describe("sendPreview", () => {
  const ids = (lines: readonly LineResponse[]) => lines.map((l) => l.id);

  it("lists what one Send would send, in the order's order, and counts what stays", () => {
    const preview = sendPreview(order([line(2, 2), line(3, 1), line(4, 0), line(5, 3), line(6, 1)]));
    expect(ids(preview.going)).toEqual([3, 4, 6]);
    expect(preview).toMatchObject({ gone: 0, held: 2 });
  });

  it("sends only what was added to a course already fired, once one has gone", () => {
    const preview = sendPreview(order([line(2, 1, { sent: true, course_fired: true }), line(3, 1, { course_fired: true }), line(4, 2), line(5, 0)]));
    expect(ids(preview.going)).toEqual([3, 5]);
    expect(preview).toMatchObject({ gone: 1, held: 1 });
  });

  it("does not count a voided line as with the kitchen, or a stationless one as going", () => {
    const preview = sendPreview(order([line(2, 1, { sent: true, status: "voided" }), line(3, 1, { station: "" }), line(4, 1)]));
    expect(ids(preview.going)).toEqual([4]);
    expect(preview).toMatchObject({ gone: 0, held: 0 });
  });

  it("agrees with the plan about how many go", () => {
    const orders = [
      order([line(2, 1), line(3, 2), line(4, 1, { station: "bar" })]),
      order([line(2, 1, { sent: true, course_fired: true }), line(3, 2), line(4, 1, { course_fired: true }), line(5, 3)]),
      order([line(2, 0), line(3, 2)]),
      order([]),
    ];
    for (const o of orders) expect(sendPreview(o).going).toHaveLength(sendPlan(o).waiting);
    expect(sendPreview(undefined)).toEqual({ going: [], gone: 0, held: 0 });
  });
});

describe("courseGroups", () => {
  const name = (course: number | undefined) => (course ? `Course ${course}` : null);
  const shape = (o: OrderResponse) => courseGroups(o, name).map((g) => [g.name, g.state, g.canFire, g.lines.map((l) => l.id)]);

  it("groups the lines by course in course order, lines with no course first", () => {
    expect(shape(order([line(2, 2), line(3, 1), line(4, 0), line(5, 1)]))).toEqual([
      ["No course", "waiting", false, [4]],
      ["Course 1", "waiting", false, [3, 5]],
      ["Course 2", "held", false, [2]],
    ]);
  });

  it("says a course is with the kitchen once all of it has gone, and offers the next one to fire", () => {
    const o = order([line(2, 1, { sent: true, course_fired: true }), line(3, 2), line(4, 3)]);
    expect(shape(o)).toEqual([
      ["Course 1", "sent", false, [2]],
      ["Course 2", "held", true, [3]],
      ["Course 3", "held", false, [4]],
    ]);
  });

  it("says a course is served once every dish a station makes was taken to the table (ADR-452)", () => {
    const sent = { sent: true, course_fired: true };
    const o = {
      lines: [line(2, 1, sent), line(3, 1, { ...sent, station: "" }), line(4, 2, sent), line(5, 2, sent)],
      tickets: [
        { seq: 6, station: "kitchen", line_ids: [2, 4], at: "", status: "collected" },
        { seq: 7, station: "kitchen", line_ids: [5], at: "", status: "ready" },
      ],
    } as unknown as OrderResponse;
    // A bottled drink in course 1 is no station's: the dosa served serves the course. Course 2 has one on the pass.
    expect(shape(o)).toEqual([
      ["Course 1", "served", false, [2, 3]],
      ["Course 2", "sent", false, [4, 5]],
    ]);
  });

  it("says a fired course is waiting again when something is added to it", () => {
    const o = order([line(2, 1, { sent: true, course_fired: true }), line(3, 1, { course_fired: true })]);
    expect(shape(o)).toEqual([["Course 1", "waiting", false, [2, 3]]]);
  });

  it("leaves out voided lines, and a course with nothing left in it", () => {
    expect(shape(order([line(2, 1, { status: "voided" }), line(3, 2)]))).toEqual([["Course 2", "waiting", false, [3]]]);
    expect(courseGroups(undefined, name)).toEqual([]);
  });

  it("reads a line with nowhere to go as with the kitchen: there is nothing to send", () => {
    expect(shape(order([line(2, 0, { station: "" })]))).toEqual([["No course", "sent", false, [2]]]);
  });
});

describe("heldBack", () => {
  it("is the lines a Send leaves for a course to be fired", () => {
    // Course 1 has gone: course 2 and 3 wait to be fired; a line added to course 1 goes with Send.
    const fired = order([line(2, 1, { sent: true, course_fired: true }), line(3, 2), line(4, 1, { course_fired: true }), line(5, 3), line(6, 2)]);
    expect([...heldBack(fired)].sort()).toEqual([3, 5, 6]);
  });
  it("leaves out the first course while nothing has gone, since Send fires it", () => {
    expect([...heldBack(order([line(2, 1), line(3, 2)]))]).toEqual([3]);
  });
  it("holds nothing in no course, nor without an order", () => {
    expect(heldBack(order([line(2, 0)])).size).toBe(0);
    expect(heldBack(undefined).size).toBe(0);
  });
});

describe("settlePlan (TILL-35, ADR-509)", () => {
  it("counts every line still to go, the later course among them", () => {
    // Coffee in course 1 and a tart in course 2, nothing sent: Send takes the coffee alone.
    const coffeeAndTart = order([line(2, 1, { station: "bar" }), line(3, 2)]);
    expect(sendPlan(coffeeAndTart).waiting).toBe(1);
    expect(settlePlan(coffeeAndTart)).toEqual({ lines: 2, held: [2] });
  });

  it("counts the later courses once each, ascending, after the first has gone", () => {
    const o = order([line(2, 1, { sent: true, course_fired: true }), line(3, 3), line(4, 2), line(5, 3), line(6, 1, { course_fired: true })]);
    expect(settlePlan(o)).toEqual({ lines: 4, held: [2, 3] });
  });

  it("names no course when Send would take everything", () => {
    expect(settlePlan(order([line(2, 0), line(3, 2)]))).toEqual({ lines: 2, held: [] });
  });

  it("leaves out voided, sent and stationless lines, and an empty order", () => {
    expect(settlePlan(order([line(2, 1, { sent: true, course_fired: true }), line(3, 2, { status: "voided" }), line(4, 2, { station: "" })]))).toEqual({
      lines: 0,
      held: [],
    });
    expect(settlePlan(undefined)).toEqual({ lines: 0, held: [] });
  });
});

describe("waitsAtClose", () => {
  // A table's ticket: the coffee sent with course 1 fired, the tart and the brownie waiting for course 2.
  const line = (id: number, extra: Partial<LineResponse>): LineResponse =>
    ({ id, name: `dish ${id}`, qty: 1, status: "active", station: "kitchen", course: 1, sent: false, course_fired: false, ...extra }) as LineResponse;
  const ticket = (lines: LineResponse[], extra: Partial<OrderResponse> = {}) => ({ table_id: 6, lines, ...extra }) as unknown as OrderResponse;
  const coffee = line(1, { sent: true, course_fired: true });
  const tart = line(2, { course: 2 });
  const cases: [string, OrderResponse | undefined, number[]][] = [
    ["a dessert never fired", ticket([coffee, tart]), [2]],
    ["the dessert fired and sent", ticket([coffee, line(2, { course: 2, sent: true, course_fired: true })]), []],
    ["nothing fired yet: Send would take course 1, so only the dessert waits", ticket([line(1, {}), line(2, { course: 2 })]), [2]],
    ["a dessert comped: given away, not waited on", ticket([coffee, line(2, { course: 2, status: "comped" })]), []],
    ["a dessert voided", ticket([coffee, line(2, { course: 2, status: "voided" })]), []],
    ["a counter sale: its close sends its own (ADR-532)", { lines: [coffee, tart] } as unknown as OrderResponse, []],
    ["no order", undefined, []],
  ];
  it.each(cases)("%s", (_name, order, ids) => {
    expect(waitsAtClose(order).map((l) => l.id)).toEqual(ids);
  });
});

describe("waitsWords", () => {
  const line = (name: string, course: number, qty = 1) => ({ name, course, qty }) as LineResponse;
  const named = (c: number | undefined) => (c === 2 ? "Dessert" : null);
  it("names the course and the dish", () => {
    expect(waitsWords([line("Lemon tart", 2)], named)).toEqual({
      title: "Dessert hasn't gone to the kitchen",
      body: "Lemon tart is on the bill and was never sent. Send it now, or Cancel to keep the bill open and send it when asked.",
      confirm: "Send it and close",
    });
  });
  it("lists several, with their quantities", () => {
    const words = waitsWords([line("Lemon tart", 2, 2), line("Brownie", 2)], named);
    expect(words.title).toBe("Dessert hasn't gone to the kitchen");
    expect(words.body).toBe(
      "2 × Lemon tart and Brownie are on the bill and were never sent. Send them now, or Cancel to keep the bill open and send them when asked.",
    );
    expect(words.confirm).toBe("Send them and close");
  });
  it("still asks when the server saw a dish this screen did not", () => {
    expect(waitsWords([], named)).toEqual({
      title: "A dish hasn't gone to the kitchen",
      body: "A dish on the bill was never sent. Send it now, or Cancel to keep the bill open and send it when asked.",
      confirm: "Send it and close",
    });
  });
  it("says dishes when they are more than one course's", () => {
    expect(waitsWords([line("Soup", 3), line("Tart", 2)], named).title).toBe("Some dishes haven't gone to the kitchen");
  });
});
