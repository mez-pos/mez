import { describe, expect, it } from "vitest";
import type { ShiftLastClose, ShiftOpenNow } from "../../../shared/api-types";
import { closeWords, openText, shiftWhen, shiftWords } from "./shift-logic";

const tz = "Asia/Kolkata";
// Read at 10:00 AM on Tuesday 24 November, at the venue.
const now = "2026-11-24T04:30:00Z";
const inr = (minor: number) => ({ minor, currency: "INR" });

const open = (over: Partial<ShiftOpenNow> = {}): ShiftOpenNow => ({
  trading_day: "2026-11-24",
  opened_by: 3,
  opened_by_name: "Meera Iyer",
  opened_at: "2026-11-24T03:32:00Z", // 9:02 AM
  counted: false,
  ...over,
});

const last = (over: Partial<ShiftLastClose> = {}): ShiftLastClose => ({
  z_report: 14,
  trading_day: "2026-11-23",
  closed_by: 2,
  closed_by_name: "Arjun Rao",
  closed_at: "2026-11-23T18:08:00Z", // 11:38 PM on the 23rd
  expected: inr(450_000),
  counted: inr(452_000),
  variance: inr(2_000),
  ...over,
});

describe("shiftWhen", () => {
  it.each([
    { name: "today, the time alone", at: "2026-11-24T03:32:00Z", want: "9:02 AM" },
    { name: "just after midnight is today", at: "2026-11-23T18:45:00Z", want: "12:15 AM" },
    { name: "yesterday", at: "2026-11-23T18:08:00Z", want: "11:38 PM yesterday" },
    { name: "before that, with its date", at: "2026-11-21T03:32:00Z", want: "9:02 AM on 21 Nov 2026" },
    { name: "not a time", at: "not a time", want: "" },
  ])("$name", ({ at, want }) => expect(shiftWhen(at, now, tz)).toBe(want));
});

describe("openText", () => {
  it.each([
    { name: "none open", s: null, want: "No shift is open." },
    { name: "open since this morning", s: open(), want: "Shift open since 9:02 AM, opened by Meera Iyer." },
    {
      name: "left open since yesterday",
      s: open({ opened_at: "2026-11-23T03:32:00Z", trading_day: "2026-11-23" }),
      want: "Shift open since 9:02 AM yesterday, opened by Meera Iyer.",
    },
    {
      name: "counted, waiting to close",
      s: open({ counted: true }),
      want: "Shift open since 9:02 AM, opened by Meera Iyer: its drawer is counted, and it waits to be closed.",
    },
  ])("$name", ({ s, want }) => expect(openText(s, now, tz)).toBe(want));
});

describe("closeWords", () => {
  it("says when, by whom and the count against what was expected, as the Z-report has it", () => {
    expect(closeWords(last(), now, tz)).toEqual({
      text: "The last shift closed at 11:38 PM yesterday, by Arjun Rao: ₹4,520.00 counted against ₹4,500.00 expected.",
      difference: { text: "Over ₹20.00", tone: "warning" },
      reason: null,
      stop: ".",
      zReport: 14,
      zLabel: "Z-report 14",
    });
  });

  it("names the report a correction corrects, as the slip printed at the close carries that one", () => {
    const w = closeWords(last({ z_report: 16, corrects: 14 }), now, tz);
    expect([w.zReport, w.zLabel]).toEqual([16, "Z-report 16, correcting 14"]);
  });

  it.each([
    { name: "short, in danger", variance: -20_000, want: { text: "Short ₹200.00", tone: "danger" } },
    { name: "balanced", variance: 0, want: { text: "Balanced", tone: "success" } },
  ])("$name", ({ variance, want }) => {
    expect(closeWords(last({ variance: inr(variance) }), now, tz).difference).toEqual(want);
  });

  it.each([
    { name: "a reason, trimmed", reason: "  a 500 went to the bank bag ", want: "a 500 went to the bank bag", stop: "." },
    { name: "a reason with its own full stop", reason: "Change given twice.", want: "Change given twice.", stop: "" },
    { name: "a reason that asks", reason: "counted twice?", want: "counted twice?", stop: "" },
    { name: "blank is none", reason: "   ", want: null, stop: "." },
    { name: "absent is none", reason: undefined, want: null, stop: "." },
  ])("$name", ({ reason, want, stop }) => {
    const w = closeWords(reason === undefined ? last() : last({ reason }), now, tz);
    expect([w.reason, w.stop]).toEqual([want, stop]);
  });
});

describe("shiftWords", () => {
  it("says the open shift always and the last close only where there was one", () => {
    expect(shiftWords({ open: null, last: null }, now, tz)).toEqual({ open: "No shift is open.", last: null });
    const both = shiftWords({ open: open(), last: last() }, now, tz);
    expect(both.open).toBe("Shift open since 9:02 AM, opened by Meera Iyer.");
    expect(both.last?.zReport).toBe(14);
  });
});
