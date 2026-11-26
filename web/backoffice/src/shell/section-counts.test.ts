import { describe, expect, it } from "vitest";
import { sectionCounts } from "./section-counts";

const item = (on_hand: number, low: boolean, active = true) => ({ active, low, on_hand });
// Failing: its last failure, at 13:44, after its last print at 13:20; well: printed since.
const printer = (state: "done" | "failed" | "dead", active = true) => ({
  active,
  last_printed_at: "2026-11-05T13:20:00Z",
  ...(state === "done" ? {} : { last_failed_at: "2026-11-05T13:44:00Z" }),
});

describe("the sidebar's counts (Task 17c1)", () => {
  it("counts what is low beside Inventory, in the warning tone", () => {
    expect(sectionCounts([item(200, true), item(5000, false)], undefined)).toEqual({
      stock: { text: "1 low", tone: "warning", label: "1 ingredient low" },
    });
  });

  it("shows what is out once any is, as the page's line counts it, and says both to a screen reader (EB-17)", () => {
    // Seven out and three low read "10 low" here where the page said "3 low · 7 out of stock".
    const seven = [...Array.from({ length: 7 }, () => item(0, true)), ...Array.from({ length: 3 }, () => item(200, true))];
    expect(sectionCounts(seven, undefined).stock).toEqual({ text: "7 out", tone: "danger", label: "7 ingredients out and 3 low" });
    expect(sectionCounts([item(0, false), item(-50, true)], undefined).stock).toEqual({ text: "2 out", tone: "danger", label: "2 ingredients out" });
    expect(sectionCounts([item(-50, false), item(200, true, false)], undefined).stock?.label).toBe("1 ingredient out");
  });

  it("counts the printers not answering beside Printers", () => {
    const printers = [printer("failed"), printer("dead"), printer("done"), printer("dead", false)];
    expect(sectionCounts(undefined, { printers: printers as never }).printers).toEqual({ text: "2", tone: "danger", label: "2 printers not answering" });
  });

  it("has no count for a section with nothing wrong, or nothing read", () => {
    expect(sectionCounts([item(5000, false), item(0, true, false)], { printers: [printer("done")] as never })).toEqual({});
    expect(sectionCounts(undefined, undefined)).toEqual({});
  });
});
