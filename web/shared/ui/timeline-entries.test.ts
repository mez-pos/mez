import { describe, expect, it } from "vitest";
import type { BillPrinted, OrderEvent } from "../api-types";
import { humanise, percent, percentKeyed, timelineEntries } from "./timeline-entries";

const inr = (minor: number) => ({ minor, currency: "INR" });
const at = "2026-09-21T13:05:00Z";
const base = { at, actor_id: 1, device_id: 1 };

// A whole order: opened, two lines, a void, a discount, a payment voided and
// paid again, invoiced, refunded, closed, and a copy of the invoice reprinted.
const events: OrderEvent[] = [
  { ...base, seq: 1, type: "order.opened", payload: { channel: "counter", currency: "INR", table_id: 4, covers: 2, opened_by: 1 } },
  {
    ...base,
    seq: 2,
    type: "line.added",
    payload: {
      item_id: 9,
      name: "Cappuccino",
      qty: 2,
      unit_price: inr(18_000),
      modifiers: [{ modifier_id: 1, name: "Oat milk", price: inr(4_000) }],
      course: 1,
      station: "bar",
      tax_rate: 500,
    },
  },
  {
    ...base,
    seq: 3,
    type: "line.added",
    payload: { item_id: 3, name: "Avocado toast", qty: 1, unit_price: inr(56_000), modifiers: [], course: 1, station: "kitchen", tax_rate: 500 },
  },
  { ...base, seq: 4, type: "line.qty_changed", payload: { line_id: 2, from: 2, to: 3 } },
  { ...base, seq: 5, type: "line.voided", actor_id: 2, payload: { line_id: 3, reason_code: "wrong_item", authorised_by: 1 } },
  { ...base, seq: 6, type: "discount.applied", payload: { scope: "order", kind: "pct", basis_points: 1250, reason: "Regular" } },
  { ...base, seq: 7, type: "ticket.sent", payload: { station: "bar", line_ids: [2] } },
  { ...base, seq: 8, type: "payment.tendered", payload: { method: "card", amount: inr(47_250), tip: inr(0), reference: "AUTH 1234", tendered_by: 1 } },
  { ...base, seq: 9, type: "payment.voided", payload: { payment_id: 8, reason: "Card declined after", authorised_by: 1 } },
  { ...base, seq: 10, type: "invoice.issued", payload: { invoice_no: "CAF/26-27/000042", series: "CAF", tax_snapshot: {} } },
  { ...base, seq: 11, type: "refund.issued", payload: { amount: inr(5_000), against_payment_id: 8, reason: "Cold coffee" } },
  { ...base, seq: 12, type: "order.closed", payload: { closed_by: 1 } },
  { ...base, seq: 13, type: "invoice.reprinted", payload: { invoice_no: "CAF/26-27/000042", reason: "guest_copy", authorised_by: 2 } },
  {
    ...base,
    seq: 14,
    type: "credit_note.issued",
    payload: {
      credit_no: "CN/26-27/000001",
      series: "CN",
      against_invoice_no: "CAF/26-27/000042",
      reason: "cold_food",
      authorised_by: 2,
      lines: [],
      taxable: inr(4_762),
      tax: inr(238),
      total: inr(5_000),
    },
  },
];

const names: Record<number, string> = { 1: "Asha", 2: "Ravi" };

describe("timelineEntries", () => {
  const entries = timelineEntries(events, (id) => names[id]);
  const titles = entries.map((e) => e.title);

  it("describes every event, in order", () => {
    expect(titles).toEqual([
      "Order opened",
      "2 × Cappuccino",
      "1 × Avocado toast",
      "Cappuccino: 2 → 3",
      "Voided Avocado toast",
      "12.5% off the order",
      "Sent to bar",
      "Card payment",
      "Voided card payment",
      "Invoice CAF/26-27/000042",
      "Refund",
      "Order closed",
      "Reprinted CAF/26-27/000042",
      "Credit note CN/26-27/000001",
    ]);
  });

  it("returns only the entry's own fields", () => {
    expect(Object.keys(entries[4] ?? {}).sort()).toEqual(["amount", "at", "by", "detail", "device", "seq", "title", "tone"]);
  });

  it("gives the details a person needs", () => {
    expect(entries[0]?.detail).toBe("Counter · Table 4 · 2 covers");
    expect(entries[1]?.detail).toBe("Oat milk");
    expect(entries[4]?.detail).toBe("Wrong item");
    expect(entries[6]?.detail).toBe("1 line");
  });

  it("carries amounts to render, never computed", () => {
    expect(entries[1]?.amount).toEqual(inr(18_000));
    expect(entries[8]?.amount).toEqual(inr(47_250)); // the voided payment's own amount
    expect(entries[10]?.amount).toEqual(inr(5_000));
    expect(entries[11]?.amount).toBeNull();
  });

  it("marks voids, refunds and credit notes as danger, and keeps them", () => {
    expect(entries.filter((e) => e.tone === "danger").map((e) => e.seq)).toEqual([5, 9, 11, 14]);
  });

  it("names who did it, and who authorised it when different", () => {
    expect(entries[0]?.by).toBe("Asha");
    expect(entries[4]?.by).toBe("Ravi, authorised by Asha");
    expect(timelineEntries(events)[0]?.by).toBe("Staff 1");
  });

  it("names the portion a cook marked made, where the dish has more than one (ADR-742)", () => {
    const added = events.filter((e) => e.type === "line.added" || e.type === "line.qty_changed");
    const done = (line_id: number, unit: number | undefined, yes: boolean): OrderEvent => ({
      ...base,
      seq: 20,
      type: "ticket.line_done",
      payload: { ...(unit ? { unit } : {}), ticket_seq: 7, station: "bar", line_id, done: yes },
    });
    const title = (e: OrderEvent) => timelineEntries([...added, e]).at(-1)?.title;
    expect(title(done(2, 2, true))).toBe("Cappuccino, 2 of 3, done at the bar");
    expect(title(done(2, 2, false))).toBe("Cappuccino, 2 of 3, not done after all, at the bar");
    expect(title(done(3, 1, true))).toBe("Avocado toast done at the bar");
    expect(title(done(2, undefined, true))).toBe("Cappuccino done at the bar");
  });

  it("falls back to the line id for a line it never saw", () => {
    const orphan: OrderEvent = { ...base, seq: 2, type: "line.qty_changed", payload: { line_id: 99, from: 1, to: 2 } };
    expect(timelineEntries([orphan])[0]?.title).toBe("line 99: 1 → 2");
  });
});

describe("percent", () => {
  const tests = [
    { bp: 1250, want: "12.5%" },
    { bp: 1000, want: "10%" },
    { bp: 1850, want: "18.5%" },
    { bp: 5, want: "0.05%" },
    { bp: 10000, want: "100%" },
    { bp: 1234, want: "12.34%" },
  ];
  for (const tt of tests) {
    it(`${tt.bp} basis points`, () => expect(percent(tt.bp)).toBe(tt.want));
  }
});

describe("percentKeyed", () => {
  const tests = [
    { name: "before the point, as percent", bp: 1000, typed: null, want: "10%" },
    { name: "nothing keyed", bp: 0, typed: null, want: "0%" },
    { name: "the point taken", bp: 1200, typed: 0, want: "12.%" },
    { name: "one digit after it", bp: 1250, typed: 1, want: "12.5%" },
    { name: "a zero after it, kept", bp: 1205, typed: 1, want: "12.0%" },
    { name: "past the limit, as keyed", bp: 100_000, typed: null, want: "1000%" },
    { name: "two, a zero kept as keyed", bp: 1250, typed: 2, want: "12.50%" },
    { name: "under one percent", bp: 5, typed: 2, want: "0.05%" },
    { name: "the point first", bp: 0, typed: 0, want: "0.%" },
    { name: "a hundred", bp: 10000, typed: null, want: "100%" },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(percentKeyed(tt.bp, tt.typed)).toBe(tt.want));
  }
});

describe("humanise", () => {
  it("turns a code into words", () => expect(humanise("wrong_item")).toBe("Wrong item"));
  it("returns nothing for nothing", () => expect(humanise("")).toBeNull());
});

describe("timelineEntries: a line changed before the kitchen had it", () => {
  it("says what it was and what it is", () => {
    const [, , changed, emptied] = timelineEntries(
      [
        events[0]!,
        events[1]!,
        {
          ...base,
          seq: 3,
          type: "line.modified",
          payload: { line_id: 2, from: [{ modifier_id: 1, name: "Oat milk", price: inr(4_000) }], to: [{ modifier_id: 2, name: "Dairy", price: inr(0) }] },
        },
        { ...base, seq: 4, type: "line.modified", payload: { line_id: 2, from: [{ modifier_id: 2, name: "Dairy", price: inr(0) }], to: [] } },
      ],
      (id) => names[id],
    );
    expect(changed).toMatchObject({ title: "Changed Cappuccino", detail: "Oat milk → Dairy" });
    expect(emptied).toMatchObject({ detail: "Dairy → nothing" });
  });
});

describe("timelineEntries: hold and resume", () => {
  it("has words for both", () => {
    const [, held, resumed] = timelineEntries(
      [events[0]!, { ...base, seq: 2, type: "order.held", payload: {} }, { ...base, seq: 3, type: "order.resumed", payload: {} }],
      (id) => names[id],
    );
    expect(held).toMatchObject({ title: "Put on hold", tone: "warning" });
    expect(resumed).toMatchObject({ title: "Taken off hold" });
  });
});

describe("timelineEntries: who the bill is to (ADR-633)", () => {
  it("names a registered buyer with their number, a guest by name alone, and says when one is taken off", () => {
    const [, company, guest, cleared] = timelineEntries(
      [
        events[0]!,
        {
          ...base,
          seq: 2,
          type: "buyer.set",
          payload: { name: "Acme Foods Pvt Ltd", registration: "27AAACB1234C1ZF", address: ["14 MG Road", "Pune 411001"] },
        },
        { ...base, seq: 3, type: "buyer.set", payload: { name: "Priya Nair" } },
        { ...base, seq: 4, type: "buyer.cleared", payload: {} },
      ],
      (id) => names[id],
    );
    expect(company).toMatchObject({ title: "Bill to Acme Foods Pvt Ltd", detail: "27AAACB1234C1ZF", amount: null });
    expect(guest).toMatchObject({ title: "Bill to Priya Nair", detail: null });
    expect(cleared).toMatchObject({ title: "Buyer taken off the bill", detail: null });
  });
});

describe("timelineEntries: the bill before payment", () => {
  it("says a bill was printed, that it is not a tax invoice, and for how much (ADR-434)", () => {
    // Only the total is read; the rest of the bill's prices are the invoice's shape.
    const prices = { total: inr(47_250) } as unknown as BillPrinted["prices"];
    const [, bill] = timelineEntries([events[0]!, { ...base, seq: 2, type: "bill.printed", payload: { prices } }], (id) => names[id]);
    expect(bill).toMatchObject({ title: "Bill printed", detail: "Not a tax invoice", amount: inr(47_250) });
  });
});

describe("timelineEntries: a receipt printed on asking", () => {
  it("says so, with the invoice's number (ADR-438)", () => {
    const [, printed] = timelineEntries(
      [events[0]!, { ...base, seq: 2, type: "receipt.printed", payload: { invoice_no: "CAF/26-27/000042" } }],
      (id) => names[id],
    );
    expect(printed).toMatchObject({ title: "Receipt printed", detail: "CAF/26-27/000042" });
  });
});

describe("timelineEntries: where the party sits", () => {
  it("words a move, a seating, a join and a part", () => {
    const [, moved, seated, joined, parted] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.table_changed", payload: { from: 4, to: 7 } },
        { ...base, seq: 3, type: "order.table_changed", payload: { from: 0, to: 3 } },
        { ...base, seq: 4, type: "order.tables_joined", payload: { tables: [8, 9, 10] } },
        { ...base, seq: 5, type: "order.tables_parted", payload: { tables: [9] } },
      ],
      (id) => names[id],
    );
    expect(moved).toMatchObject({ title: "Moved from table 4 to 7" });
    expect(seated).toMatchObject({ title: "Seated at table 3" });
    expect(joined).toMatchObject({ title: "Joined tables 8, 9 and 10" });
    expect(parted).toMatchObject({ title: "Let go table 9" });
  });

  it("words the guests counted again, and a table counted for the first time (ADR-644)", () => {
    const [, more, fewer, first] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.covers_changed", payload: { from: 2, to: 5 } },
        { ...base, seq: 3, type: "order.covers_changed", payload: { from: 5, to: 1 } },
        { ...base, seq: 4, type: "order.covers_changed", payload: { from: 0, to: 3 } },
      ],
      (id) => names[id],
    );
    expect(more).toMatchObject({ title: "Guests: 2 → 5", tone: "neutral", amount: null });
    expect(fewer).toMatchObject({ title: "Guests: 5 → 1" });
    expect(first).toMatchObject({ title: "Guests counted: 3" });
  });
});

describe("timelineEntries: two parties, one bill (ADR-644)", () => {
  const dish = { item_id: 9, name: "Filter coffee", qty: 2, unit_price: inr(6_000), modifiers: [], course: 1, station: "bar", tax_rate: 500 };

  it("says where an order's dishes went, by the bill's number", () => {
    const [, joined, old] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.joined_into", payload: { order: "ord_STAYS001", number: 142 } },
        { ...base, seq: 3, type: "order.joined_into", payload: { order: "ord_STAYS001" } },
      ],
      (id) => names[id],
    );
    expect(joined).toMatchObject({ title: "Joined bill #0142", detail: "Its dishes are on that bill now. This order is over.", tone: "neutral", amount: null });
    // A bill from before orders had numbers is not called "#0000".
    expect(old).toMatchObject({ title: "Joined another table's bill" });
  });

  it("says what a bill took in: the order, each dish at its price, and its ticket where it stood", () => {
    const [, took, carried, comped, sent, served] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.took_in", payload: { order: "ord_GOES0001", number: 143 } },
        {
          ...base,
          seq: 3,
          type: "line.carried",
          payload: { ...dish, modifiers: [{ modifier_id: 1, name: "Less sugar", price: inr(0) }], from_order: "ord_GOES0001", from_line: 2 },
        },
        {
          ...base,
          seq: 4,
          type: "line.carried",
          payload: { ...dish, name: "Brownie", qty: 1, from_order: "ord_GOES0001", from_line: 3, comp: { reason_code: "birthday", authorised_by: 2 } },
        },
        {
          ...base,
          seq: 5,
          type: "ticket.carried",
          payload: { station: "bar", line_ids: [3], from_order: "ord_GOES0001", from_seq: 4, sent_at: at, status: "in_progress" },
        },
        {
          ...base,
          seq: 6,
          type: "ticket.carried",
          payload: { station: "kitchen", line_ids: [4], from_order: "ord_GOES0001", from_seq: 5, sent_at: at, status: "collected", served_at: at },
        },
      ],
      (id) => names[id],
    );
    expect(took).toMatchObject({ title: "Took in order #0143", detail: null });
    expect(carried).toMatchObject({ title: "2 × Filter coffee", detail: "Less sugar · from #0143", amount: inr(6_000), tone: "neutral" });
    expect(comped).toMatchObject({ title: "1 × Brownie", detail: "from #0143 · comped there: Birthday" });
    expect(comped?.by).toContain(names[2]);
    expect(sent).toMatchObject({ title: "The bar's ticket came with #0143", detail: "Started" });
    expect(served).toMatchObject({ title: "The kitchen's ticket came with #0143", detail: "Served" });
  });

  it("names a carried dish in what happens to it after", () => {
    const [, , , voided] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.took_in", payload: { order: "ord_GOES0001" } },
        { ...base, seq: 3, type: "line.carried", payload: { ...dish, from_order: "ord_GOES0001", from_line: 2 } },
        { ...base, seq: 4, type: "line.voided", payload: { line_id: 3, reason_code: "wrong_item", authorised_by: 1 } },
      ],
      (id) => names[id],
    );
    expect(voided?.title).toContain("Filter coffee");
    // With no number to call the order by, the dish says only that it came from another order.
    const [, took, carried] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "order.took_in", payload: { order: "ord_GOES0001" } },
        { ...base, seq: 3, type: "line.carried", payload: { ...dish, from_order: "ord_GOES0001", from_line: 2 } },
      ],
      (id) => names[id],
    );
    expect(took).toMatchObject({ title: "Took in another table's order" });
    expect(carried).toMatchObject({ detail: "from another table's order" });
  });
});

describe("timelineEntries: the pass", () => {
  it("words a bump and a recall", () => {
    const [, bumped, recalled] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "ticket.bumped", payload: { ticket_seq: 5, station: "kitchen" } },
        { ...base, seq: 3, type: "ticket.recalled", payload: { ticket_seq: 5, station: "kitchen" } },
      ],
      (id) => names[id],
    );
    expect(bumped).toMatchObject({ title: "Ready at the kitchen", tone: "success" });
    expect(recalled).toMatchObject({ title: "Recalled at the kitchen", tone: "warning" });
  });
  it("says a ticket was served from the pass, and put back on it (ADR-452)", () => {
    const [, served, back] = timelineEntries(
      [
        events[0]!,
        { ...base, seq: 2, type: "ticket.served", payload: { ticket_seq: 5, station: "bar", served: true } },
        { ...base, seq: 3, type: "ticket.served", payload: { ticket_seq: 5, station: "bar", served: false } },
      ],
      (id) => names[id],
    );
    expect(served).toMatchObject({ title: "Served from the bar", tone: "success" });
    expect(back).toMatchObject({ title: "Back on the pass at the bar", tone: "warning" });
  });
});

describe("timelineEntries: the device", () => {
  const devices: Record<number, string> = { 1: "Counter 1" };
  it("names the till an event came from, and leaves out one it cannot name", () => {
    const [opened, added] = timelineEntries(
      [events[0]!, { ...events[1]!, device_id: 9 }],
      (id) => names[id],
      (id) => devices[id],
    );
    expect(opened).toMatchObject({ by: "Asha", device: "Counter 1" });
    expect(added?.device).toBeNull();
  });

  it("has no device without a resolver", () => {
    expect(timelineEntries(events.slice(0, 1))[0]?.device).toBeNull();
  });
});

describe("timelineEntries: a counter sale and a coded reason", () => {
  it("leaves out zero covers, and words a discount's reason code", () => {
    const [opened, discounted] = timelineEntries([
      { ...base, seq: 1, type: "order.opened", payload: { channel: "counter", currency: "INR", covers: 0, opened_by: 1 } },
      { ...base, seq: 2, type: "discount.applied", payload: { scope: "order", kind: "pct", basis_points: 1000, reason: "manager_call" } },
    ]);
    expect(opened?.detail).toBe("Counter");
    expect(discounted).toMatchObject({ title: "10% off the order", detail: "Manager call" });
  });

  it("words the reason codes the till sends for a refund, a payment void and a reopen", () => {
    const entries = timelineEntries([
      { ...base, seq: 1, type: "payment.tendered", payload: { method: "card", amount: inr(5_000), tip: inr(0), tendered_by: 1 } },
      { ...base, seq: 2, type: "order.reopened", payload: { reason: "payment_not_taken", authorised_by: 1 } },
      { ...base, seq: 3, type: "payment.voided", payload: { payment_id: 1, reason: "payment_not_taken", authorised_by: 1 } },
      { ...base, seq: 4, type: "refund.issued", payload: { amount: inr(5_000), against_payment_id: 1, reason: "cold_or_late" } },
    ]);
    expect(entries.map((e) => e.detail).slice(1)).toEqual(["Payment not taken", "Payment not taken", "Cold or late"]);
  });
});
