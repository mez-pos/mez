import { describe, expect, it } from "vitest";
import type { OpenOrder, OrderResponse } from "../../../shared/api-types";
import {
  amountOwed,
  billBlock,
  courseNamer,
  foldedTax,
  guestsText,
  itemsText,
  lineState,
  needsTable,
  payNote,
  railDetails,
  railTitle,
  endWithoutPay,
  endWords,
  saveParks,
  serviceLocked,
  serviceOf,
  subtotalRow,
  summaryTax,
  taxRows,
} from "./rail-logic";

const opening = (extra: Partial<OpenOrder> = {}): OpenOrder => ({ channel: "counter", covers: 0, ...extra });

describe("subtotalRow", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const totals = { subtotal: inr(8000), taxable: inr(7694) } as OrderResponse["totals"];
  const line = (price_includes_tax?: boolean) => ({ ...(price_includes_tax ? { price_includes_tax } : {}) }) as OrderResponse["lines"][number];
  it("is the subtotal, as ever, where every line's tax is added or every price holds it", () => {
    expect(subtotalRow({ lines: [line(), line()], totals }, "INR")).toEqual({ label: "Subtotal", amount: inr(8000) });
    expect(subtotalRow(undefined, "INR")).toEqual({ label: "Subtotal", amount: inr(0) });
  });
  it("is the taxable value where a line's price holds its tax and the rest add it (ADR-686)", () => {
    // A coffee at 60.00 plus 5%, water at its MRP of 20.00: 76.94 and 6.06 of tax make the 83.00.
    expect(subtotalRow({ lines: [line(), line(true)], totals }, "INR")).toEqual({ label: "Taxable value", amount: inr(7694) });
  });
});

describe("taxRows", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const totals = { tax: inr(1572) } as OrderResponse["totals"];
  const component = (name: string, rate: number, minor: number) => ({ name, rate, taxable: inr(31428), amount: inr(minor) });
  const gst = (pricing: "inclusive" | "exclusive", components = [component("CGST", 2500, 786), component("SGST", 2500, 786)]) =>
    ({ profile: "gst_in", pricing, components, taxable: inr(31428), tax: inr(1572), total: inr(33000) }) as NonNullable<OrderResponse["tax"]>;
  it("names each tax the server worked out, with its rate", () => {
    expect(taxRows({ tax: gst("exclusive"), totals }, "INR")).toEqual([
      { label: "CGST 2.5%", amount: inr(786) },
      { label: "SGST 2.5%", amount: inr(786) },
    ]);
  });
  it("says a tax is in the prices already, where it is", () => {
    expect(taxRows({ tax: gst("inclusive"), totals }, "INR")).toEqual([
      { label: "incl. CGST 2.5%", amount: inr(786) },
      { label: "incl. SGST 2.5%", amount: inr(786) },
    ]);
    expect(taxRows({ tax: gst("inclusive", []), totals }, "INR")).toEqual([{ label: "incl. Tax", amount: inr(1572) }]);
  });
  it("is one row when the server names no components", () => {
    expect(taxRows({ totals }, "INR")).toEqual([{ label: "Tax", amount: inr(1572) }]);
    const none = { components: [] } as unknown as NonNullable<OrderResponse["tax"]>;
    expect(taxRows({ tax: none, totals }, "INR")).toEqual([{ label: "Tax", amount: inr(1572) }]);
  });
  it("is zero in the venue's currency before there is an order", () => {
    expect(taxRows(undefined, "EUR")).toEqual([{ label: "Tax", amount: { minor: 0, currency: "EUR" } }]);
  });
});

describe("foldedTax", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const totals = { tax: inr(1572) } as OrderResponse["totals"];
  const component = (name: string, minor: number) => ({ name, rate: 2500, taxable: inr(31428), amount: inr(minor) });
  const tax = (pricing: "inclusive" | "exclusive", components: ReturnType<typeof component>[]) =>
    ({ profile: "gst_in", pricing, components, taxable: inr(31428), tax: inr(1572), total: inr(33000) }) as NonNullable<OrderResponse["tax"]>;
  const both = [component("CGST", 786), component("SGST", 786)];

  const cases: [string, Pick<OrderResponse, "tax" | "totals"> | undefined, { label: string; amount: { minor: number; currency: string } } | null][] = [
    ["inclusive GST folds into one row with the order's tax", { tax: tax("inclusive", both), totals }, { label: "incl. GST", amount: inr(1572) }],
    ["exclusive GST says no incl.", { tax: tax("exclusive", both), totals }, { label: "GST", amount: inr(1572) }],
    [
      "components that are not GST fold as Tax",
      { tax: tax("exclusive", [component("VAT", 786), component("Cess", 786)]), totals },
      { label: "Tax", amount: inr(1572) },
    ],
    ["one component has nothing to fold", { tax: tax("inclusive", [component("IGST", 1572)]), totals }, null],
    ["no components has nothing to fold", { totals }, null],
    ["no order has nothing to fold", undefined, null],
  ];
  it.each(cases)("%s", (_name, order, want) => {
    expect(foldedTax(order, "INR")).toEqual(want);
  });
});

describe("amountOwed", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  it("is the total until something is paid, then the balance", () => {
    expect(amountOwed({ total: inr(93000), paid: inr(0), balance_due: inr(93000) }, "INR")).toEqual(inr(93000));
    expect(amountOwed({ total: inr(93000), paid: inr(50000), balance_due: inr(43000) }, "INR")).toEqual(inr(43000));
  });
  it("is zero in the venue's currency before there is an order", () => {
    expect(amountOwed(undefined, "EUR")).toEqual({ minor: 0, currency: "EUR" });
  });
});

describe("serviceOf", () => {
  it("reads it off an order", () => {
    expect(serviceOf({ service: "delivery" }, opening())).toBe("delivery");
  });
  it("reads what an unopened ticket will open as", () => {
    expect(serviceOf(undefined, opening({ service: "dine_in" }))).toBe("dine_in");
    expect(serviceOf(undefined, opening({ table_id: 4 }))).toBe("dine_in");
    expect(serviceOf(undefined, opening())).toBe("takeaway");
  });
  it("lets the order win over what the ticket was opened with", () => {
    expect(serviceOf({ service: "takeaway" }, opening({ service: "dine_in" }))).toBe("takeaway");
  });
});

describe("railTitle", () => {
  const names = new Map([
    [4, "T4"],
    [7, "T7"],
  ]);
  it("names the table from the floor", () => {
    expect(railTitle({ table_id: 4 }, "dine_in", names)).toBe("Table T4");
  });
  it("names every table of a joined party", () => {
    expect(railTitle({ table_id: 4, joined: [7] }, "dine_in", names)).toBe("Table T4 + T7");
  });
  it("falls back to the number before the floor has been read", () => {
    expect(railTitle({ table_id: 9 }, "dine_in")).toBe("Table 9");
  });
  it("says how it is served with no table", () => {
    expect(railTitle({}, "dine_in")).toBe("Dine-in");
    expect(railTitle({}, "takeaway")).toBe("Takeaway");
    expect(railTitle({}, "delivery")).toBe("Delivery");
  });
});

describe("guestsText", () => {
  it("counts, singular and plural, and says nothing for nobody", () => {
    expect(guestsText(0)).toBeNull();
    expect(guestsText(1)).toBe("1 guest");
    expect(guestsText(4)).toBe("4 guests");
  });
});

describe("needsTable", () => {
  it("is a dine-in order with no table", () => {
    expect(needsTable(undefined, opening({ service: "dine_in" }), "dine_in")).toBe(true);
    expect(needsTable({}, opening(), "dine_in")).toBe(true);
  });
  it("is not once seated, or for takeaway and delivery", () => {
    expect(needsTable({ table_id: 3 }, opening(), "dine_in")).toBe(false);
    expect(needsTable(undefined, opening({ table_id: 3 }), "dine_in")).toBe(false);
    expect(needsTable(undefined, opening(), "takeaway")).toBe(false);
    expect(needsTable(undefined, opening(), "delivery")).toBe(false);
  });
});

describe("serviceLocked", () => {
  it("locks once the order exists", () => {
    expect(serviceLocked(null)).toBe(false);
    expect(serviceLocked("ord_1")).toBe(true);
  });
});

describe("courseNamer", () => {
  const name = courseNamer([
    { number: 1, name: "Starter" },
    { number: 2, name: "Main Course" },
  ]);
  it("names a line's course by its number", () => {
    expect(name(1)).toBe("Starter");
    expect(name(2)).toBe("Main Course");
  });
  it("says a course the menu no longer has by its number", () => {
    expect(name(5)).toBe("Course 5");
  });
  it("says nothing for a line with no course", () => {
    expect(name(undefined)).toBeNull();
    expect(name(0)).toBeNull();
  });
});

describe("saveParks", () => {
  it("parks a cashier's order, table or not, as Save Order always has", () => {
    expect(saveParks(false, { table_id: 4 })).toBe(true);
    expect(saveParks(false, {})).toBe(true);
  });
  it("leaves a waiter's table order open: it is kept at its table already", () => {
    expect(saveParks(true, { table_id: 4 })).toBe(false);
  });
  it("parks a waiter's order with no table, so it is found again under Orders", () => {
    expect(saveParks(true, {})).toBe(true);
  });
});

describe("railDetails", () => {
  // 08:02 UTC is 1:32 PM in Kolkata.
  const at = "2026-11-03T08:02:00Z";
  const tz = "Asia/Kolkata";
  const cases: [string, Parameters<typeof railDetails>, string][] = [
    // A table's order is always dine-in (ADR-146): its title says where, so its line does not say how.
    ["a table's order", [2, at, tz], "1:32 PM · 2 guests"],
    ["one guest", [1, at, tz], "1:32 PM · 1 guest"],
    ["a takeaway, which its title already names", [0, at, tz], "1:32 PM"],
    ["a table seated with nothing rung up yet", [4, undefined, tz], "4 guests"],
    ["a counter ticket not yet opened", [0, undefined, tz], ""],
  ];
  it.each(cases)("%s", (_name, args, want) => {
    expect(railDetails(...args)).toBe(want);
  });
});

describe("itemsText", () => {
  const line = (qty: number, status: "active" | "voided" | "comped" = "active") => ({ qty, status });
  it("counts the bill's lines, a comped one too, a voided one not, as Send and the payment screen do", () => {
    expect(itemsText([line(2), line(1), line(1, "comped"), line(3, "voided"), line(1)])).toBe("4 items");
    expect(itemsText([line(3)])).toBe("1 item");
    expect(itemsText([line(2, "voided")])).toBe("No items");
    expect(itemsText(undefined)).toBe("No items");
  });
});

describe("payNote", () => {
  const counter = { channel: "counter" as const };
  const table = { channel: "counter" as const, table_id: 4 };
  it("says why Pay is shut, first", () => {
    expect(payNote(counter, 2, "Resume this order to pay it.")).toBe("Resume this order to pay it.");
  });
  it("says a counter sale's payment sends what waits (ADR-383)", () => {
    expect(payNote(counter, 1, null)).toBe("Paying sends 1 item to the kitchen.");
    expect(payNote(counter, 3, null)).toBe("Paying sends 3 items to the kitchen.");
  });
  it("names a later course the payment sends with them (TILL-35, ADR-509)", () => {
    expect(payNote(counter, 2, null, ["Dessert"])).toBe("Paying sends 2 items to the kitchen, Dessert too.");
    expect(payNote(table, 2, null, ["Dessert"])).toBeNull();
  });
  it("says nothing when Pay sends nothing: a table's order, or nothing waiting", () => {
    expect(payNote(table, 2, null)).toBeNull();
    expect(payNote(counter, 0, null)).toBeNull();
    expect(payNote(undefined, 0, null)).toBeNull();
  });
});

describe("summaryTax", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const totals = { tax: inr(4190) } as OrderResponse["totals"];
  const component = (name: string, rate: number, minor: number) => ({ name, rate, taxable: inr(83810), amount: inr(minor) });
  const tax = (pricing: "inclusive" | "exclusive", components: ReturnType<typeof component>[]) =>
    ({ profile: "gst_in", pricing, components, taxable: inr(83810), tax: inr(4190), total: inr(88000) }) as NonNullable<OrderResponse["tax"]>;
  it("names GST as one beside the count, as T04 draws it", () => {
    const gst = tax("inclusive", [component("CGST", 2500, 2095), component("SGST", 2500, 2095)]);
    expect(summaryTax({ tax: gst, totals }, "INR")).toEqual({ label: "incl. GST", amount: inr(4190) });
  });
  it("names a single tax with its rate", () => {
    const vat = tax("inclusive", [component("VAT", 20000, 4190)]);
    expect(summaryTax({ tax: vat, totals }, "INR")).toEqual({ label: "incl. VAT 20%", amount: inr(4190) });
  });
  it("names a tax the server gives no parts of, rather than leave it out", () => {
    expect(summaryTax({ totals }, "INR")).toEqual({ label: "Tax", amount: inr(4190) });
  });
  it("names nothing for a venue that charges none", () => {
    expect(summaryTax({ totals: { tax: inr(0) } as OrderResponse["totals"] }, "INR")).toBeNull();
    expect(summaryTax(undefined, "INR")).toBeNull();
  });
});

describe("lineState", () => {
  const tz = "Asia/Kolkata";
  const line = (id: number, extra: Partial<{ sent: boolean; status: "active" | "voided" | "comped"; station: string }> = {}) => ({
    id,
    sent: false,
    status: "active" as const,
    station: "kitchen",
    ...extra,
  });
  const tickets = [
    { line_ids: [1, 2], at: "2026-11-03T08:04:00Z" },
    { line_ids: [3], at: "2026-11-03T08:20:00Z" },
  ];
  const cases: [string, Parameters<typeof lineState>, ReturnType<typeof lineState>][] = [
    ["sent, with when its ticket went (T04)", [line(2, { sent: true }), tickets, false, tz], { word: "Sent 1:34 PM", tone: "quiet" }],
    ["the first ticket that took it", [line(3, { sent: true }), tickets, false, tz], { word: "Sent 1:50 PM", tone: "quiet" }],
    ["sent with no ticket to say when", [line(9, { sent: true }), tickets, false, tz], { word: "Sent", tone: "quiet" }],
    ["not sent yet", [line(4), tickets, false, tz], { word: "Not sent", tone: "waiting" }],
    ["held for a course still to be fired, which Send does not take", [line(5), tickets, false, tz, "Dessert"], { word: "Waits for Dessert", tone: "quiet" }],
    // Quiet: mustard is the till's to act on, as Not sent is, and a dish being made asks nothing of it.
    ["a cook has started it", [line(1, { sent: true }), [{ line_ids: [1], at: "", status: "in_progress" }], false, tz], { word: "Preparing", tone: "quiet" }],
    ["on the pass", [line(1, { sent: true }), tickets, true, tz], { word: "Ready", tone: "ready" }],
    ["served from the pass (ADR-452)", [line(1, { sent: true }), tickets, false, tz, null, true], { word: "Served", tone: "quiet" }],
    ["voided or comped say so elsewhere", [line(1, { sent: true, status: "voided" }), tickets, false, tz], null],
    // A bottled drink with no station never goes to a kitchen: "Not sent" would wait for ever.
    ["a line no station makes says nothing", [line(6, { station: "" }), tickets, false, tz], null],
  ];
  it.each(cases)("%s", (_name, args, want) => {
    expect(lineState(...args)).toEqual(want);
  });
});

describe("billBlock", () => {
  const line = { status: "active" as const };
  const order = (extra: Partial<{ status: OrderResponse["status"]; invoiced: boolean; lines: { status: "active" | "voided" }[] }> = {}) => ({
    status: "open" as OrderResponse["status"],
    invoiced: false,
    lines: [line],
    ...extra,
  });
  const cases: [string, Parameters<typeof billBlock>, string | null][] = [
    ["an open order with something on it prints", [order(), 0], null],
    ["part paid still prints, for the rest", [order({ status: "settling" }), 0], null],
    ["nothing on it", [order({ lines: [] }), 0], "Nothing to print yet."],
    ["every line voided", [order({ lines: [{ status: "voided" }] }), 0], "Nothing to print yet."],
    ["no order", [undefined, 0], "Nothing to print yet."],
    ["a line still being added", [order(), 1], "Wait for every item to be added."],
    ["on hold", [order({ status: "held" }), 0], "Resume this order to print its bill."],
    ["paid and invoiced: the invoice is the paper", [order({ invoiced: true }), 0], "Paid: reprint the invoice from Bills."],
    ["closed", [order({ status: "closed", invoiced: true }), 0], "This order is closed."],
    ["one print already out: a double tap prints one bill", [order(), 0, true], "Printing the bill."],
  ];
  it.each(cases)("%s", (_name, args, want) => {
    expect(billBlock(...args)).toBe(want);
  });
});

describe("endWithoutPay", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  // A counter sale every line of which was taken off: what a cashier is left with after the bin.
  const emptied = (extra: Partial<OrderResponse> = {}, totals: Partial<OrderResponse["totals"]> = {}): OrderResponse =>
    ({
      status: "open",
      channel: "counter",
      invoiced: false,
      lines: [{ status: "voided" }],
      tenders: [],
      totals: { total: inr(0), paid: inr(0), net_paid: inr(0), balance_due: inr(0), ...totals },
      ...extra,
    }) as unknown as OrderResponse;
  const lines = (...statuses: string[]) => ({ lines: statuses.map((status) => ({ status })) }) as unknown as Partial<OrderResponse>;
  const tenders = (...statuses: string[]) => ({ tenders: statuses.map((status, id) => ({ id, status })) }) as unknown as Partial<OrderResponse>;
  const cases: [string, OrderResponse | undefined, number, "remove" | "close" | null][] = [
    ["a counter sale emptied by its bins: removed", emptied(), 0, "remove"],
    ["one with nothing on it ever: removed", emptied(lines()), 0, "remove"],
    ["a staff meal, every line comped: closed", emptied(lines("comped", "comped")), 0, "close"],
    ["one dish comped, one taken off: closed", emptied(lines("comped", "voided")), 0, "close"],
    ["its only payment voided, then emptied: removed", emptied(tenders("voided")), 0, "remove"],
    ["its payment given back in full, then emptied: removed (TILL-53)", emptied(tenders("refunded"), { paid: inr(5000) }), 0, "remove"],
    ["no order yet", undefined, 0, null],
    ["a line still being added", emptied(), 1, null],
    ["a line still on it: Pay", emptied(lines("active", "comped")), 0, null],
    ["a payment on it that stands", emptied(tenders("captured")), 0, null],
    ["money taken and kept", emptied({}, { paid: inr(5000), net_paid: inr(5000) }), 0, null],
    ["saved: resumed first", emptied({ status: "held" }), 0, null],
    ["being paid", emptied({ status: "settling" }), 0, null],
    ["closed already", emptied({ status: "closed" }), 0, null],
    ["reopened for a correction", emptied({ status: "reopened" }), 0, null],
    ["invoiced", emptied({ invoiced: true }), 0, null],
    ["at a table: Guests left lets it go", emptied({ table_id: 6 }), 0, null],
    ["a guest's order from their phone", emptied({ channel: "web" }), 0, null],
  ];
  it.each(cases)("%s", (_name, order, pending, want) => {
    expect(endWithoutPay(order, pending)).toBe(want);
  });
});

describe("endWords", () => {
  it("removes an emptied order", () => {
    expect(endWords("remove", 0)).toEqual({ button: "Remove order", menu: "Remove this order", sentence: "Nothing is left on this order.", done: "removed" });
  });
  it.each([
    [0, "Nothing to pay: it is all given away."],
    [1, "Nothing to pay. Closing sends 1 item to the kitchen."],
    [3, "Nothing to pay. Closing sends 3 items to the kitchen."],
  ])("closes a staff meal with %i still to send", (toSend, sentence) => {
    expect(endWords("close", toSend)).toEqual({ button: "Close order", menu: "Close this order", sentence, done: "closed" });
  });
});
