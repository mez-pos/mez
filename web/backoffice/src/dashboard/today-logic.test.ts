import { describe, expect, it } from "vitest";
import type { Group, Payment, SalesHour, TodayReport } from "../../../shared/api-types";
import {
  averageNote,
  billsNote,
  busiestHour,
  chartWindow,
  figures,
  hourPairs,
  hourSpan,
  lastWeekday,
  paidBy,
  salesNote,
  topDishes,
  weekdayOf,
} from "./today-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
// An hour's net sales; what the guests owed is a fifth more, tax on top, so a test reading it would see.
const cell = (hour: number, bills: number, net: number): SalesHour => ({ weekday: 4, hour, bills, net: inr(net), total: inr(Math.round(net * 1.2)) });

function sales(net: number, bills: number, covers = 0) {
  const z = inr(0);
  return { bills, gross: inr(net), discounts: z, net: inr(net), taxable: inr(net), tax: z, total: inr(net), net_of_credits: inr(net), covers };
}

function report(over: Partial<TodayReport> = {}, before: Partial<TodayReport["before"]> = {}): TodayReport {
  return {
    day: "2026-10-08",
    at: "2026-10-08T08:35:00Z",
    currency: "INR",
    sales: sales(2_042_000, 31, 72),
    payments: [],
    by_item: [],
    hours: [cell(12, 6, 400_000), cell(13, 8, 600_000)],
    before: { day: "2026-10-01", at: "2026-10-01T08:35:00Z", traded: true, sales: sales(1_689_000, 27), hours: [], ...before },
    shift: { open: null, last: null },
    ...over,
  };
}

describe("weekdayOf and lastWeekday", () => {
  it("name the weekday of a trading day", () => {
    expect(weekdayOf("2026-10-01")).toBe("Thursday");
    expect(weekdayOf("2026-10-04")).toBe("Sunday");
    expect(weekdayOf("not a day")).toBe("");
    expect(lastWeekday(report())).toBe("last Thursday");
  });
});

describe("salesNote", () => {
  const against = "last Thursday";
  it("says the change as a percentage, which way, and last week's figure", () => {
    expect(salesNote(inr(2_042_000), inr(1_689_000), against)).toEqual({ direction: "up", text: "21% up on last Thursday, ₹16,890.00" });
    expect(salesNote(inr(900_000), inr(1_000_000), against)).toEqual({ direction: "down", text: "10% down on last Thursday, ₹10,000.00" });
    expect(salesNote(inr(1_000_000), inr(1_000_000), against)).toEqual({ direction: "same", text: "Same as last Thursday, ₹10,000.00" });
  });
  it("says a difference under a whole percent as one, never as the same", () => {
    expect(salesNote(inr(1_000_100), inr(1_000_000), against)).toEqual({ direction: "up", text: "Under 1% up on last Thursday, ₹10,000.00" });
    expect(salesNote(inr(999_900), inr(1_000_000), against)).toEqual({ direction: "down", text: "Under 1% down on last Thursday, ₹10,000.00" });
  });
  it("has no percentage of nothing", () => {
    expect(salesNote(inr(50_000), inr(0), against)).toEqual({ direction: null, text: "Nothing sold by this time last Thursday" });
    expect(salesNote(inr(0), inr(0), against)).toEqual({ direction: null, text: "Nothing sold by this time last Thursday either" });
  });
});

describe("billsNote", () => {
  it("counts the difference, never a percentage of a few bills", () => {
    expect(billsNote(31, 27, "last Thursday")).toEqual({ direction: "up", text: "4 more than last Thursday" });
    expect(billsNote(26, 27, "last Thursday")).toEqual({ direction: "down", text: "1 fewer than last Thursday" });
    expect(billsNote(0, 0, "last Thursday")).toEqual({ direction: "same", text: "Same as last Thursday" });
  });
});

describe("averageNote", () => {
  it("says the difference in money", () => {
    expect(averageNote(inr(65_871), inr(67_071), "last Thursday")).toEqual({ direction: "down", text: "₹12.00 down on last Thursday" });
    expect(averageNote(inr(65_871), inr(65_871), "last Thursday")?.text).toBe("Same as last Thursday");
  });
  it("is nothing before today's first bill, and says so where last week had none", () => {
    expect(averageNote(null, inr(60_000), "last Thursday")).toBeNull();
    expect(averageNote(inr(60_000), null, "last Thursday")).toEqual({ direction: null, text: "No bill by this time last Thursday" });
  });
});

describe("hourSpan and busiestHour", () => {
  it("write an hour as a span, the half of the day once where it is shared", () => {
    expect(hourSpan(13)).toBe("1 to 2 PM");
    expect(hourSpan(11)).toBe("11 AM to 12 PM");
    expect(hourSpan(23)).toBe("11 PM to 12 AM");
    expect(hourSpan(0)).toBe("12 to 1 AM");
  });
  it("finds the hour that took the most, the earlier in the trading day on a tie", () => {
    expect(busiestHour([cell(12, 6, 400_000), cell(13, 8, 600_000)], 4)).toBe(13);
    expect(busiestHour([cell(1, 1, 500), cell(22, 1, 500)], 4)).toBe(22);
    expect(busiestHour([cell(9, 0, 0)], 4)).toBeNull();
  });
});

describe("figures", () => {
  it("sets today beside last week, the average as net sales over the bills", () => {
    const f = figures(report(), 4);
    expect(f.net).toEqual(inr(2_042_000));
    expect(f.netNote?.text).toBe("21% up on last Thursday, ₹16,890.00");
    expect(f.billsNote?.text).toBe("4 more than last Thursday");
    expect(f.average).toEqual(inr(65_871));
    // ₹658.71 against ₹625.56 (₹16,890.00 over 27 bills).
    expect(f.averageNote?.text).toBe("₹33.15 up on last Thursday");
    expect(f.guests).toBe(72);
    expect(f.busiest).toBe("1 to 2 PM");
  });
  it("compares nothing where the venue was not trading last week", () => {
    const f = figures(report({}, { traded: false, sales: sales(0, 0) }), 4);
    expect(f.netNote).toBeNull();
    expect(f.billsNote).toBeNull();
    expect(f.averageNote).toBeNull();
    expect(f.busiest).toBe("1 to 2 PM");
  });
  it("has no average and no busiest hour before the first bill", () => {
    const f = figures(report({ sales: sales(0, 0), hours: [] }), 4);
    expect(f.average).toBeNull();
    expect(f.averageNote).toBeNull();
    expect(f.busiest).toBeNull();
    expect(f.netNote?.text).toBe("100% down on last Thursday, ₹16,890.00");
  });
});

describe("chartWindow", () => {
  it("runs 8 AM to 10 PM in a day that starts before them", () => {
    expect(chartWindow(4)).toEqual({ first: 4, last: 18 });
    expect(chartWindow(0)).toEqual({ first: 8, last: 22 });
  });
  it("starts at the day's start when that is after 8 AM, and runs the whole day when it is after 10 PM", () => {
    expect(chartWindow(12)).toEqual({ first: 0, last: 10 });
    expect(chartWindow(23)).toEqual({ first: 0, last: 23 });
  });
});

describe("hourPairs", () => {
  it("draws a day that starts at noon from noon, never nothing", () => {
    expect(hourPairs([], [], "INR", 12, null).pairs.map((p) => p.hour)).toEqual([12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22]);
  });

  it("sets the bars by net sales, as the headline is, not by what the guests owed", () => {
    const pair = hourPairs([cell(13, 1, 100_000)], [], "INR", 4, null).pairs.find((p) => p.hour === 13);
    expect(pair?.today).toEqual(inr(100_000));
  });

  it("runs from 8 AM to 10 PM on two days with nothing sold", () => {
    const chart = hourPairs([], [], "INR", 4, null);
    expect(chart.pairs.map((p) => p.hour)).toEqual([8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22]);
    expect(chart.pairs.every((p) => p.todayPercent === 0 && p.beforePercent === 0)).toBe(true);
  });

  it("sets both days against one round top, last week's evening included", () => {
    const chart = hourPairs([cell(13, 3, 340_000)], [cell(13, 2, 200_000), cell(20, 4, 380_000)], "INR", 4, 14);
    expect(chart.top).toBe(400_000);
    expect(chart.pairs.find((p) => p.hour === 13)).toMatchObject({ todayPercent: 85, beforePercent: 50, todayBills: 3, beforeBills: 2 });
    expect(chart.pairs.find((p) => p.hour === 20)).toMatchObject({ todayPercent: 0, today: null, beforePercent: 95 });
  });

  it("marks the hour still running", () => {
    const chart = hourPairs([cell(14, 1, 10_000)], [], "INR", 4, 14);
    expect(chart.pairs.filter((p) => p.now).map((p) => p.hour)).toEqual([14]);
    expect(hourPairs([], [], "INR", 4, null).pairs.some((p) => p.now)).toBe(false);
  });

  it("widens for a bill on either day outside 8 AM to 10 PM, in the trading day's order", () => {
    const hours = hourPairs([cell(6, 1, 100)], [cell(1, 1, 100)], "INR", 4, null).pairs.map((p) => p.hour);
    expect(hours[0]).toBe(6);
    expect(hours.slice(-4)).toEqual([22, 23, 0, 1]);
  });

  it("gives a small sale a bar that can be seen", () => {
    expect(hourPairs([cell(9, 1, 100), cell(13, 1, 400_000)], [], "INR", 4, null).pairs.find((p) => p.hour === 9)?.todayPercent).toBe(1);
  });
});

describe("topDishes", () => {
  const group = (key: string, name: string, qty: number, total: number): Group => {
    const z = inr(0);
    return { key, name, qty, gross: z, discounts: z, net: inr(total), tax: z, total: inr(Math.round(total * 1.2)) };
  };
  it("orders by what each took, then by how many sold, each bar against the best", () => {
    const rows = topDishes(
      [group("1", "Filter coffee", 24, 144_000), group("2", "Masala dosa", 14, 196_000), group("3", "Cappuccino", 10, 190_000), group("4", "Gone", 0, 0)],
      5,
    );
    expect(rows.map((r) => r.name)).toEqual(["Masala dosa", "Cappuccino", "Filter coffee"]);
    expect(rows.map((r) => r.percent)).toEqual([100, 97, 73]);
  });
  it("keeps to its limit", () => {
    expect(topDishes([group("1", "A", 1, 300), group("2", "B", 1, 200), group("3", "C", 1, 100)], 2)).toHaveLength(2);
  });
});

describe("paidBy", () => {
  const paid = (method: Payment["method"], net: number): Payment => ({ method, count: 1, taken: inr(net), voided: inr(0), refunded: inr(0), net: inr(net) });
  it("lists the ways guests paid, the most first, each a share of the whole", () => {
    const rows = paidBy([paid("cash", 633_000), paid("upi", 960_000), paid("card", 449_000)]);
    expect(rows.map((r) => [r.name, r.percent])).toEqual([
      ["UPI", 47],
      ["Cash", 31],
      ["Card", 22],
    ]);
    expect(rows.reduce((s, r) => s + r.width, 0)).toBeCloseTo(100);
  });
  it("leaves out a method that came to nothing", () => {
    expect(paidBy([paid("cash", 0), paid("upi", 100)]).map((r) => r.method)).toEqual(["upi"]);
  });
  it("gives no share where a refund left a method below nothing", () => {
    const rows = paidBy([paid("cash", -500), paid("upi", 1000)]);
    expect(rows.every((r) => r.percent === null && r.width === 0)).toBe(true);
  });
});
