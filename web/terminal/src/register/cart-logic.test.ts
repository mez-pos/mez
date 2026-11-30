import { describe, expect, it } from "vitest";
import type { LineResponse } from "../../../shared/api-types";
import { humanise } from "../../../shared/ui/timeline-entries";
import {
  removedBeforeSent,
  clearableLines,
  compReasons,
  discountAction,
  discountOff,
  discountProblem,
  discountReasons,
  discountRequest,
  lineActions,
  voidReasons,
} from "./cart-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const override = { authorised_by: "stf_MGR00001", pin: "2468" };

const line = (extra: Partial<LineResponse> = {}): LineResponse => ({
  id: 2,
  item_id: 1,
  name: "Flat white",
  qty: 1,
  unit_price: inr(21000),
  status: "active",
  course_fired: false,
  sent: false,
  done: false,
  gross: inr(21000),
  discount: inr(0),
  tax: inr(1000),
  due: inr(21000),
  credited_qty: 0,
  credited: inr(0),
  ...extra,
});

describe("lineActions", () => {
  const cases: [string, Partial<LineResponse>, Record<string, boolean>][] = [
    ["an unsent line allows everything", {}, { change: true, note: true, remove: true, void: true, comp: true, discount: true }],
    ["a sent line cannot change or be removed", { sent: true }, { change: false, remove: false, void: true, comp: true, discount: true }],
    ["a fired course cannot change", { course_fired: true }, { change: false, remove: false, void: true }],
    ["a voided line only takes a note", { status: "voided" }, { change: false, note: true, remove: false, void: false, comp: false, discount: false }],
    ["a comped line cannot be voided", { status: "comped" }, { void: false, comp: false, remove: false }],
  ];
  it.each(cases)("%s", (_, extra, want) => {
    expect(lineActions(line(extra), false)).toMatchObject(want);
  });

  it("needs a manager's void once money is on the order", () => {
    expect(lineActions(line(), true)).toMatchObject({ change: true, remove: false, void: true });
  });
});

describe("reasons", () => {
  it("are stable snake_case codes that read back as their label's meaning", () => {
    for (const r of [...voidReasons, ...compReasons, ...discountReasons]) {
      expect(r.code).toMatch(/^[a-z]+(_[a-z]+)*$/);
      expect(humanise(r.code)).toBeTruthy();
    }
    expect(new Set(voidReasons.map((r) => r.code)).size).toBe(voidReasons.length);
  });
});

describe("discountProblem", () => {
  const worth = inr(21000);
  const cases: [string, Parameters<typeof discountProblem>[0], string | null][] = [
    ["no percentage", { kind: "pct", basisPoints: 0 }, "Enter a percentage."],
    ["over 100%", { kind: "pct", basisPoints: 10001 }, "A discount can't be more than 100%."],
    ["100% is allowed", { kind: "pct", basisPoints: 10000 }, null],
    ["no amount", { kind: "amount", minor: 0 }, "Enter an amount."],
    ["more than it's worth", { kind: "amount", minor: 21001 }, "That's more than it's worth."],
    ["exactly its worth", { kind: "amount", minor: 21000 }, null],
  ];
  it.each(cases)("%s", (_, entry, want) => {
    expect(discountProblem(entry, worth)).toBe(want);
  });

  // A line of ₹210.00 already ₹150.00 off: a percentage is of its ₹210.00,
  // and the server refuses one that takes more than the ₹60.00 left.
  it("refuses a percentage that takes more than is left, as the server does", () => {
    const left = inr(6000);
    expect(discountProblem({ kind: "pct", basisPoints: 2857 }, left, worth)).toBeNull();
    expect(discountProblem({ kind: "pct", basisPoints: 2858 }, left, worth)).toBe("That's more than it's worth.");
  });

  // An order of ₹500.00 with 60% already off: another 50% is of the ₹500.00, and ₹200.00 is left.
  it("refuses an order percentage past what the order's discounts leave", () => {
    expect(discountProblem({ kind: "pct", basisPoints: 4000 }, inr(20000), inr(50000))).toBeNull();
    expect(discountProblem({ kind: "pct", basisPoints: 5000 }, inr(20000), inr(50000))).toBe("That's more than it's worth.");
  });
});

describe("discountOff and discountAction", () => {
  const bill = inr(107000);
  it("says what a percentage takes off, rounded as the server rounds (TILL-25, Task 46)", () => {
    expect(discountOff({ kind: "pct", basisPoints: 1000 }, bill)).toEqual(inr(10700));
    expect(discountOff({ kind: "pct", basisPoints: 1250 }, inr(9999))).toEqual(inr(1250));
    expect(discountAction({ kind: "pct", basisPoints: 1000 }, bill)).toBe("Apply 10% discount, ₹107.00 off");
    expect(discountAction({ kind: "pct", basisPoints: 1250 }, inr(9999))).toBe("Apply 12.5% discount, ₹12.50 off");
  });
  it("says an amount as keyed, and a percentage with nothing yet to take off by its rate alone", () => {
    expect(discountOff({ kind: "amount", minor: 1250 }, bill)).toEqual(inr(1250));
    expect(discountAction({ kind: "amount", minor: 1250 }, bill)).toBe("Apply ₹12.50 discount");
    expect(discountAction({ kind: "pct", basisPoints: 0 }, bill)).toBe("Apply 0% discount");
    expect(discountAction({ kind: "pct", basisPoints: 15000 }, bill)).toBe("Apply 150% discount");
  });
});

describe("discountRequest", () => {
  it("builds a line percentage", () => {
    expect(discountRequest({ lineId: 2 }, { kind: "pct", basisPoints: 1000 }, "INR", "regular", override)).toEqual({
      ...override,
      scope: "line",
      line_id: 2,
      kind: "pct",
      basis_points: 1000,
      reason: "regular",
    });
  });

  it("builds an order amount, in the order's currency", () => {
    expect(discountRequest("order", { kind: "amount", minor: 5000 }, "INR", "complaint", override)).toEqual({
      ...override,
      scope: "order",
      kind: "amount",
      amount: inr(5000),
      reason: "complaint",
    });
  });
});

describe("clearableLines", () => {
  const tender = (status: "captured" | "voided") => ({ status }) as never;
  it("takes every line the kitchen has not seen, and leaves the rest", () => {
    const lines = [line({ id: 1 }), line({ id: 2, sent: true }), line({ id: 3, course_fired: true }), line({ id: 4, status: "voided" }), line({ id: 5 })];
    expect(clearableLines({ lines, tenders: [] }).map((l) => l.id)).toEqual([1, 5]);
  });
  it("takes nothing once money is on the order: that is a manager's void", () => {
    expect(clearableLines({ lines: [line()], tenders: [tender("captured")] })).toEqual([]);
    expect(clearableLines({ lines: [line()], tenders: [tender("voided")] })).toHaveLength(1);
  });
  it("takes nothing from no order", () => {
    expect(clearableLines(undefined)).toEqual([]);
  });
});

// A line taken off before the kitchen had it folds to one row with Undo (ET-7, ADR-575).
describe("removedBeforeSent", () => {
  const line = (extra: Partial<{ status: "active" | "voided" | "comped"; reason_code: string; sent: boolean; course_fired: boolean }>) => ({
    status: "voided" as const,
    reason_code: "entered_in_error",
    sent: false,
    course_fired: false,
    ...extra,
  });
  it("is a line voided as entered in error that never went to the kitchen", () => {
    expect(removedBeforeSent(line({}))).toBe(true);
  });
  it("stays one after a send fires its course: the kitchen never had it (RT-2)", () => {
    // In 41d's lab two Cold Brews taken off read so after T3's send.
    expect(removedBeforeSent(line({ course_fired: true }))).toBe(true);
  });
  it("is not a void after the kitchen had it, for any reason", () => {
    expect(removedBeforeSent(line({ sent: true }))).toBe(false);
    expect(removedBeforeSent(line({ sent: true, course_fired: true }))).toBe(false);
  });
  it("is not a void for another reason, nor a line standing or comped", () => {
    expect(removedBeforeSent(line({ reason_code: "wrong_item" }))).toBe(false);
    expect(removedBeforeSent(line({ status: "active" }))).toBe(false);
    expect(removedBeforeSent(line({ status: "comped" }))).toBe(false);
  });
});
