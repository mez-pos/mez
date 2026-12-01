import { describe, expect, it } from "vitest";
import {
  approvedTips,
  balanceRows,
  carriedText,
  channelName,
  creditLines,
  changeLabel,
  crossedDayText,
  differenceLine,
  differenceWords,
  methodName,
  moveLines,
  packingSold,
  rateText,
  registrationText,
  restoredText,
  reportProblem,
  staffName,
  serviceName,
  stampText,
  taxNote,
} from "./zreport-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

describe("approvedTips", () => {
  it("is the tips a manager let through over the ceiling, when there were any (ADR-261)", () => {
    expect(approvedTips({ tips_approved: { count: 2, amount: inr(14000) } })).toEqual({ count: 2, amount: inr(14000) });
    expect(approvedTips({ tips_approved: { count: 0, amount: inr(0) } })).toBeNull();
  });
  it("is nothing on a report issued before they were counted", () => {
    expect(approvedTips({})).toBeNull();
  });
});

describe("packingSold", () => {
  it("is the packing in the gross, where a bill had any (ADR-632)", () => {
    expect(packingSold({ packing: { count: 12, amount: inr(24000) } })).toEqual({ count: 12, amount: inr(24000) });
    expect(packingSold({ packing: { count: 0, amount: inr(0) } })).toBeNull();
  });
  it("is nothing on a report issued before it was counted", () => {
    expect(packingSold({})).toBeNull();
  });
});

describe("rateText", () => {
  it("writes thousandths of a percent without trailing zeros", () => {
    expect(rateText(2500)).toBe("2.5%");
    expect(rateText(9000)).toBe("9%");
    expect(rateText(8875)).toBe("8.875%");
    expect(rateText(250)).toBe("0.25%");
    expect(rateText(0)).toBe("0%");
  });
});

describe("names", () => {
  it("names channels and methods for a person", () => {
    expect(channelName("qr_table")).toBe("QR at the table");
    expect(channelName("somewhere")).toBe("Somewhere");
    expect(channelName("new_thing")).toBe("New thing");
    expect(methodName("upi")).toBe("UPI");
  });
  it("names staff from the report's own list", () => {
    const names = [{ id: 2, name: "Priya" }];
    expect(staffName(names, 2)).toBe("Priya");
    expect(staffName(names, 9)).toBe("Staff 9");
  });
});

describe("differenceWords", () => {
  it("says short, over or balanced with a tone", () => {
    expect(differenceWords(inr(0))).toEqual({ text: "Balanced", tone: "success" });
    const short = differenceWords(inr(-950));
    expect(short.tone).toBe("danger");
    expect(short.text).toMatch(/^Short .*9\.50$/);
    expect(differenceWords(inr(500)).text).toMatch(/^Over .*5\.00$/);
  });
});

describe("differenceLine", () => {
  it("is the printed slip's line: the word, and the amount beside it", () => {
    expect(differenceLine(inr(0))).toEqual({ label: "Balanced", amount: null });
    const short = differenceLine(inr(-4000));
    expect(short.label).toBe("Short");
    expect(short.amount).toMatch(/^₹?40\.00$/);
    expect(differenceLine(inr(500)).label).toBe("Over");
    expect(differenceLine(inr(500)).amount).not.toMatch(/-/);
  });
});

describe("registrationText", () => {
  it("is the venue's number under its word, the number alone without one, null with none", () => {
    expect(registrationText({ registration: "29ABCDE1234F1ZW", registration_label: "GSTIN" })).toBe("GSTIN 29ABCDE1234F1ZW");
    expect(registrationText({ registration: "29ABCDE1234F1ZW" })).toBe("29ABCDE1234F1ZW");
    expect(registrationText({})).toBeNull();
    expect(registrationText({ registration: "", registration_label: "GSTIN" })).toBeNull();
  });
});

describe("reportProblem", () => {
  it("says why a report could not be read", () => {
    expect(reportProblem(403)).toMatch(/permission/);
    expect(reportProblem(404, 99)).toBe("There is no Z-report 99.");
    expect(reportProblem(undefined)).toMatch(/Can't reach/);
  });
});

describe("a slip's words", () => {
  it("stamps the trading day and the close", () => {
    expect(stampText("2026-10-05", "not a time", "Asia/Kolkata")).toBe("5 Oct 2026");
    // On the venue's clock, the twelve-hour way the status bar says it (ADR-385).
    expect(stampText("2026-10-05", "2026-10-05T18:02:00Z", "Asia/Kolkata")).toBe("5 Oct 2026 · closed 11:32 PM");
    expect(stampText("2026-10-05", "2026-10-05T18:02:00Z", "UTC")).toBe("5 Oct 2026 · closed 6:02 PM");
    // A close at 00:15 on 8 Nov in the 7th's trading day says its own date (BO-38).
    expect(stampText("2026-11-07", "2026-11-07T18:45:00Z", "Asia/Kolkata")).toBe("7 Nov 2026 · closed 8 Nov, 12:15 AM");
    expect(stampText("2026-12-31", "2026-12-31T18:45:00Z", "Asia/Kolkata")).toBe("31 Dec 2026 · closed 1 Jan 2027, 12:15 AM");
  });
  it("names how an order was served, and leaves another as it came", () => {
    expect(serviceName("dine_in")).toBe("Dine-in");
    expect(serviceName("takeaway")).toBe("Takeaway");
    expect(serviceName("delivery")).toBe("Delivery");
    expect(serviceName("drive_through")).toBe("drive_through");
  });
});

describe("the tax card's note", () => {
  it("says the rows are after credit notes, only when there were any", () => {
    expect(taxNote(0)).toBeNull();
    expect(taxNote(1)).toBe("After 1 credit note: the tax invoiced, less the tax credited.");
    expect(taxNote(3)).toBe("After 3 credit notes: the tax invoiced, less the tax credited.");
  });
});

describe("creditLines", () => {
  const sales = { total: inr(120000), net_of_credits: inr(101000) };
  it("is the credit notes taken off the total, and what is left, when there were any", () => {
    expect(creditLines({ sales, credit_notes: { count: 2, amount: inr(19000) } })).toEqual({
      label: "Less credit notes (2)",
      less: inr(-19000),
      net: inr(101000),
    });
  });
  it("is nothing on a shift with none", () => {
    expect(creditLines({ sales, credit_notes: { count: 0, amount: inr(0) } })).toBeNull();
  });
});

describe("carriedText", () => {
  it("says how many orders a close carried and what was still to pay (ADR-384)", () => {
    expect(carriedText({ count: 3, amount: inr(65000) })).toBe("3 · ₹650.00 to pay");
    expect(carriedText({ count: 1, amount: inr(0) })).toBe("1 · nothing to pay");
  });
  it("says none when nothing was open", () => {
    expect(carriedText({ count: 0, amount: inr(0) })).toBe("None");
  });
  it("is nothing on a report issued before they were counted", () => {
    expect(carriedText(undefined)).toBeNull();
  });
});

// Where payments and sales differ (EC-6, ADR-549).
describe("balanceRows", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const balance = (difference: number, parts?: [number, number, number, number]) => ({
    payments: inr(0),
    sales: inr(0),
    difference: inr(difference),
    ...(parts ? { parts: { rounding: inr(parts[0]), taken_on_open: inr(parts[1]), taken_earlier: inr(parts[2]), other: inr(parts[3]) } } : {}),
  });

  it("says nothing on a day that balances", () => {
    expect(balanceRows(balance(0, [0, 0, 0, 0]))).toEqual([]);
  });

  it("names Monday's 999.70: a deposit on an open table, less 30 paise of rounding", () => {
    expect(balanceRows(balance(99970, [-30, 100000, 0, 0]))).toEqual([
      { label: "Cash rounding", amount: inr(-30) },
      { label: "Taken on bills still open", amount: inr(100000) },
    ]);
  });

  it("takes off what was taken earlier, and shows what is left", () => {
    expect(balanceRows(balance(-100117 + 500, [-117, 0, 100000, 500]))).toEqual([
      { label: "Cash rounding", amount: inr(-117) },
      { label: "Taken earlier, on bills invoiced now", amount: inr(-100000) },
      { label: "Other difference", amount: inr(500) },
    ]);
  });

  it("says a report from before the parts as its one figure", () => {
    expect(balanceRows(balance(99970))).toEqual([{ label: "Payments less sales", amount: inr(99970) }]);
    expect(balanceRows(balance(0))).toEqual([]);
  });
});

describe("changeLabel (EB-12, ADR-670)", () => {
  it("says a correction's changes in the report's words", () => {
    expect(changeLabel({ kind: "sales", name: "taxable" })).toBe("Taxable value");
    expect(changeLabel({ kind: "sales", name: "net_of_credits" })).toBe("Net sales");
    expect(changeLabel({ kind: "category", name: "Coffee" })).toBe("Coffee, by category");
    expect(changeLabel({ kind: "channel", name: "qr_table" })).toBe("QR at the table, by channel");
    expect(changeLabel({ kind: "staff", name: "Ravi" })).toBe("Ravi, by staff");
    expect(changeLabel({ kind: "service", name: "takeaway" })).toBe("Takeaway, by how it was served");
    expect(changeLabel({ kind: "item", name: "Masala Chai" })).toBe("Masala Chai, by item");
    expect(changeLabel({ kind: "payment", name: "upi" })).toBe("UPI payments");
    expect(changeLabel({ kind: "tips", name: "" })).toBe("Tips, apart from sales");
  });
});

// EB-13, ADR-671: a shift past the trading day's start says why Sales reads its days apart.
describe("crossedDayText", () => {
  const clock = { timezone: "Asia/Kolkata", dayStart: 4 * 60 };
  it("says a shift ran into the next trading day, and where Sales puts those bills", () => {
    // 18 Nov's shift, closed at 4:31 AM IST on the 19th.
    const words = crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T23:01:00Z" }, clock);
    expect(words).toMatch(/^This shift ran past 4:00 AM into /);
    expect(words).toMatch(/bills invoiced after 4:00 AM are on 19 Nov there, not 18 Nov\.$/);
  });
  it("says nothing of a shift closed within its day, past midnight but before the start", () => {
    // 1:47 AM IST on the 19th is still 18 Nov's trading day.
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T20:17:00Z" }, clock)).toBeNull();
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T12:00:00Z" }, clock)).toBeNull();
  });
  it("counts a close at the very start as the new day, as the server does, and says a start's own hour", () => {
    // 4:00 AM IST on the 19th exactly.
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T22:30:00Z" }, clock)).toMatch(/^This shift ran past 4:00 AM/);
    const midnight = { timezone: "Asia/Kolkata", dayStart: 0 };
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T20:17:00Z" }, midnight)).toMatch(/^This shift ran past midnight into /);
    const halfFive = { timezone: "Asia/Kolkata", dayStart: 5 * 60 + 30 };
    // 5:45 AM IST on the 19th: past a 5:30 start.
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-19T00:15:00Z" }, halfFive)).toMatch(/ran past 5:30 AM/);
    // 4:45 AM IST: before a 5:30 start, still the 18th.
    expect(crossedDayText({ trading_day: "2026-11-18", closed_at: "2026-11-18T23:15:00Z" }, halfFive)).toBeNull();
  });
});

describe("restoredText (ADR-691)", () => {
  const when = (iso: string) => ({ "2026-11-20T12:00:00Z": "20 Nov 2026, 5:30 PM", "2026-11-20T11:59:00Z": "20 Nov 2026, 5:29 PM" })[iso] ?? iso;
  const restore = {
    at: "2026-11-20T12:00:00Z",
    backup_written_at: "2026-11-20T11:59:00Z",
    invoices: { from: "SLC/26-27/000061" },
    credits: { from: "CN/26-27/000004" },
  };
  it("says when, what the report leaves out, and which numbers may be on paper only", () => {
    expect(restoredText(restore, when)).toBe(
      "At 20 Nov 2026, 5:30 PM. Sales after the backup was last written, at 20 Nov 2026, 5:29 PM, are not in this report, nor their cash in Expected. Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004 may be on paper only: give them to the accountant.",
    );
  });
  it("says it of a backup of unknown time, a year begun since, and numbers it could not work out", () => {
    const { backup_written_at: _, ...unknown } = restore;
    expect(restoredText({ ...unknown, invoices: { from: "SLC/27-28/000001", earlier: "SLC/26-27/000060" }, credits: {} }, when)).toBe(
      "At 20 Nov 2026, 5:30 PM. Sales after the backup was last written are not in this report, nor their cash in Expected. Bills after SLC/26-27/000060 or from SLC/27-28/000001 may be on paper only: give them to the accountant.",
    );
    expect(restoredText({ ...restore, invoices: {}, credits: {} }, when)).toMatch(
      / Bills and credit notes printed before the restore may be on paper only: give them to the accountant\.$/,
    );
  });
});

describe("moveLines", () => {
  const names = [
    { id: 2, name: "Arjun Mehta" },
    { id: 3, name: "Meera Iyer" },
  ];
  // 09:05 and 14:40 on the venue's clock, Kolkata.
  const cashIn = { kind: "cash_in" as const, amount: inr(50000), reason: "Change from the bank", by: 3, authorised_by: 2, at: "2026-11-18T03:35:00Z" };
  const cashOut = { kind: "cash_out" as const, amount: inr(12050), reason: "Milk from the corner shop", by: 2, authorised_by: 2, at: "2026-11-18T09:10:00Z" };

  it("says which way and when, the amount out below zero, what for and who, in the paper's words (RT-19)", () => {
    expect(moveLines(cashIn, names, "Asia/Kolkata")).toEqual({
      head: "In at 9:05 AM",
      amount: inr(50000),
      reason: "Change from the bank",
      who: "By Meera Iyer, allowed by Arjun Mehta",
    });
    expect(moveLines(cashOut, names, "Asia/Kolkata")).toEqual({
      head: "Out at 2:40 PM",
      amount: inr(-12050),
      reason: "Milk from the corner shop",
      who: "By and allowed by Arjun Mehta",
    });
  });

  it("names whoever the report has no name for as the paper does, and no one where none allowed it", () => {
    expect(moveLines({ ...cashIn, by: 9, authorised_by: 0 }, names, "Asia/Kolkata").who).toBe("By Staff 9");
    expect(moveLines({ ...cashIn, by: 9 }, names, "Asia/Kolkata").who).toBe("By Staff 9, allowed by Arjun Mehta");
  });

  it("takes one person by who they are, not by name: two staff called Priya are two", () => {
    const priyas = [
      { id: 2, name: "Priya" },
      { id: 4, name: "Priya" },
    ];
    expect(moveLines({ ...cashOut, by: 4, authorised_by: 2 }, priyas, "Asia/Kolkata").who).toBe("By Priya, allowed by Priya");
    expect(moveLines({ ...cashOut, by: 2, authorised_by: 2 }, priyas, "Asia/Kolkata").who).toBe("By and allowed by Priya");
  });

  it("says which way alone where the time cannot be read, and midnight as the clock does", () => {
    expect(moveLines({ ...cashIn, at: "not a time" }, names, "Asia/Kolkata").head).toBe("In");
    expect(moveLines({ ...cashOut, at: "2026-11-18T18:40:00Z" }, names, "Asia/Kolkata").head).toBe("Out at 12:10 AM");
  });
});
