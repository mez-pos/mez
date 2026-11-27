import { describe, expect, it } from "vitest";
import type { GuestBillResponse } from "../../shared/api-types";
import { ApiError } from "../../shared/api";
import {
  billOutOfDate,
  billState,
  itemsLabel,
  JUST_SETTLED_MS,
  joinWords,
  justSettled,
  paidTold,
  payLine,
  summaryRows,
  tellFailure,
  upiAfter,
  upiLinkOf,
  withTold,
} from "./bill-logic";
import { UNREACHED_AFTER_MS, checkNote } from "./order-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const bill = (change: Partial<GuestBillResponse> = {}): GuestBillResponse => ({
  open: true,
  lines: [
    { name: "Flat white", qty: 2, choices: ["Oat"], amount: inr(44000) },
    { name: "Biscotti", qty: 1, choices: [], amount: inr(6000) },
  ],
  items: inr(50000),
  discounts: inr(0),
  taxable: inr(50000),
  taxes: [
    { name: "CGST", rate: 2500, amount: inr(1250) },
    { name: "SGST", rate: 2500, amount: inr(1250) },
  ],
  tax_included: false,
  total: inr(52500),
  paid: inr(0),
  balance_due: inr(52500),
  ...change,
});

describe("itemsLabel", () => {
  it("counts each dish of each line", () => {
    expect(itemsLabel(bill())).toBe("Items (3)");
    expect(itemsLabel({ lines: [] })).toBe("Items (0)");
  });
});

describe("summaryRows", () => {
  it("is the items and each tax by name and rate", () => {
    expect(summaryRows(bill())).toEqual([
      { label: "Items (3)", amount: inr(50000) },
      { label: "CGST (2.5%)", amount: inr(1250) },
      { label: "SGST (2.5%)", amount: inr(1250) },
    ]);
  });
  it("shows a discount only when there is one, as money off", () => {
    expect(summaryRows(bill({ discounts: inr(5000) }))[1]).toEqual({ label: "Discount", amount: inr(5000), minus: true });
    expect(summaryRows(bill()).some((r) => r.label === "Discount")).toBe(false);
  });
  it("says tax in the prices is included, so the rows are not added to the total", () => {
    const rows = summaryRows(bill({ tax_included: true, total: inr(50000) }));
    expect(rows[1]).toEqual({ label: "Includes CGST (2.5%)", amount: inr(1250), within: true });
    expect(rows[2]?.within).toBe(true);
  });
  it("has no tax rows for an untaxed venue", () => {
    expect(summaryRows(bill({ taxes: [] }))).toEqual([{ label: "Items (3)", amount: inr(50000) }]);
  });
  it("adds a bill with a line at its MRP up from its taxable value (ADR-686)", () => {
    // A coffee at 60.00 plus 5%, water at its MRP of 20.00 with 18% inside: 83.00, not 86.06.
    const mixed = bill({
      lines: [
        { name: "Cappuccino", qty: 1, choices: [], amount: inr(6000) },
        { name: "Water 1l", qty: 1, choices: [], amount: inr(2000), price_includes_tax: true },
      ],
      items: inr(8000),
      taxable: inr(7694),
      taxes: [
        { name: "CGST", rate: 2500, amount: inr(150) },
        { name: "SGST", rate: 2500, amount: inr(150) },
        { name: "CGST", rate: 9000, amount: inr(153) },
        { name: "SGST", rate: 9000, amount: inr(153) },
      ],
      total: inr(8300),
    });
    const rows = summaryRows(mixed);
    expect(rows.slice(0, 2)).toEqual([
      { label: "Items (2)", amount: inr(8000) },
      { label: "Taxable value", amount: inr(7694) },
    ]);
    expect(rows.slice(1).reduce((sum, r) => sum + r.amount.minor, 0)).toBe(mixed.total.minor);
    // Without such a line the rows are as they were: no taxable value.
    expect(summaryRows(bill()).some((r) => r.label === "Taxable value")).toBe(false);
  });
});

describe("billState and payLine", () => {
  const cases: [string, Partial<GuestBillResponse>, ReturnType<typeof billState>][] = [
    ["no ticket", { open: false, total: inr(0), balance_due: inr(0) }, "none"],
    ["all of it owed", {}, "due"],
    ["some of it paid", { paid: inr(20000), balance_due: inr(32500) }, "part_paid"],
    ["settled", { paid: inr(52500), balance_due: inr(0) }, "paid"],
    ["a ticket with nothing on it yet", { lines: [], items: inr(0), taxes: [], total: inr(0), balance_due: inr(0) }, "due"],
  ];
  it.each(cases)("%s", (_name, change, want) => {
    expect(billState(bill(change))).toBe(want);
  });
  it("sends a guest to staff or the counter while anything is owed, and promises no payment the phone cannot take", () => {
    expect(payLine("due")).toBe("To pay, ask a member of staff or pay at the counter.");
    expect(payLine("part_paid")).toBe(payLine("due"));
    expect(payLine("due", true)).toBe("Or pay a member of staff, or at the counter.");
    expect(payLine("paid", true)).toBe(payLine("paid"));
    expect(payLine("paid")).toContain("paid");
    expect(payLine("none")).toContain("once it is accepted");
  });
});

describe("upiLinkOf", () => {
  const upi = (link: string) => ({ upi: { link, address: "cafe@okbank", payee: "Cafe", amount: inr(52500) } });
  it("is the server's link when it is a UPI payment", () => {
    const link = "upi://pay?am=525.00&cu=INR&pa=cafe%40okbank";
    expect(upiLinkOf(upi(link))).toBe(link);
  });
  it("is nothing when the venue takes no UPI", () => {
    expect(upiLinkOf({})).toBeNull();
  });
  it.each(["https://example.com/pay", "javascript:alert(1)", "upi://mandate?pa=x@y", "", " upi://pay?pa=x@y"])("follows no other link: %s", (link) => {
    expect(upiLinkOf(upi(link))).toBeNull();
  });
  it("tells the guest the bill does not mark itself paid", () => {
    expect(upiAfter).toContain("show the payment to a member of staff");
  });
});

describe("telling staff", () => {
  it("never says the bill is paid because the guest said so", () => {
    expect(paidTold).toContain("Staff have been told");
    expect(paidTold).toContain("once they have seen the payment");
  });
  it("sends a guest to staff when staff cannot be told", () => {
    expect(tellFailure(new ApiError("network", "offline"))).toContain("Show them the payment yourself");
    expect(tellFailure(new ApiError("bad_response", "bad gateway", 503))).toContain("Can't reach the venue");
    expect(tellFailure(new ApiError("internal", "pq: seq 4", 500))).toBe("Staff could not be told from here. Show them the payment yourself.");
    expect(tellFailure("boom")).not.toContain("boom");
  });
  it("says so when there is nothing left to pay", () => {
    expect(tellFailure(new ApiError("nothing_to_pay", "x", 409))).toContain("nothing left to pay");
  });
});

describe("billOutOfDate (GST-39)", () => {
  const readAt = 1_800_000_000_000;
  it("says nothing while the bill is read, or is only slow", () => {
    expect(billOutOfDate(false, readAt, readAt + 60_000)).toBeNull();
  });
  it("says the bill may be out of date once a failing read leaves it twenty seconds old, in the order screen's words", () => {
    expect(billOutOfDate(true, readAt, readAt + UNREACHED_AFTER_MS - 1)).toBeNull();
    expect(billOutOfDate(true, readAt, readAt + UNREACHED_AFTER_MS)).toBe(checkNote(readAt, readAt + UNREACHED_AFTER_MS));
    expect(billOutOfDate(true, readAt, readAt + UNREACHED_AFTER_MS)).toMatch(/may be out of date/);
  });
});

describe("joinWords (GST-40)", () => {
  it("tells a phone at a table that orders that its first order lets it join", () => {
    expect(joinWords({ ordering: true }).line).toMatch(/Order from the menu and they will be asked/);
  });
  it("promises no order to a phone at a table being settled, or closed", () => {
    const settling = joinWords({ ordering: false, not_ordering: "settling" });
    expect(settling.title).toBe("Ask a member of staff for the bill");
    expect(settling.line).toMatch(/being settled/);
    const closed = joinWords({ ordering: false, not_ordering: "closed" });
    expect(closed.line).toMatch(/Ordering is closed/);
    for (const w of [settling, closed]) expect(`${w.title} ${w.line}`).not.toMatch(/Order from the menu|first order/);
  });
});

describe("withTold (GST-47)", () => {
  it("puts the venue's answer on the bill, the rest as it was", () => {
    const before = bill();
    const told = withTold(before, true);
    expect(told).toEqual({ ...before, paid_told: true });
    expect(before.paid_told).toBeUndefined();
  });
  it("takes a told bill back to untold where the venue says so", () => {
    expect(withTold(bill({ paid_told: true }), false)?.paid_told).toBe(false);
  });
  it("is the same bill where the answer changes nothing", () => {
    const told = bill({ paid_told: true });
    expect(withTold(told, true)).toBe(told);
  });
  it("marks no bill before one is read", () => {
    expect(withTold(undefined, true)).toBeUndefined();
  });
});

// EG-7, ADR-667: a table just paid is not told nothing is on its bill.
describe("justSettled", () => {
  const now = Date.UTC(2026, 10, 26, 14, 0);
  const kept = [
    { id: "bil_new", at: now - 90 * 60 * 1000 },
    { id: "bil_old", at: now - 26 * 60 * 60 * 1000 },
  ];
  it("is the newest bill this phone kept, from this sitting, once the table has none open", () => {
    expect(justSettled({ open: false }, kept, now)).toBe("bil_new");
  });
  it("is none while a bill is open, with nothing kept, or with the newest from another day", () => {
    expect(justSettled({ open: true }, kept, now)).toBeNull();
    expect(justSettled({ open: false }, [], now)).toBeNull();
    expect(justSettled({ open: false }, kept, now + JUST_SETTLED_MS)).toBeNull();
    expect(justSettled({ open: false }, kept.slice(1), now)).toBeNull();
  });
});
