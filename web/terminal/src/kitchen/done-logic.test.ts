import { describe, expect, it } from "vitest";
import { doneWhen, recallable, timeOf } from "./done-logic";

describe("the done drawer (ADR-455)", () => {
  it("says when a ticket went on the pass, and whether it was served", () => {
    const ready = "2026-11-04T14:12:00Z";
    const served = "2026-11-04T14:15:00Z";
    expect(doneWhen({ ready_at: ready, served_at: served })).toBe(`Ready ${timeOf(ready)} · Served ${timeOf(served)}`);
    expect(doneWhen({ ready_at: ready })).toBe(`Ready ${timeOf(ready)} · Not served`);
    // Where nothing is served by a tap, a kitchen with no expo: when it was ready alone.
    expect(doneWhen({ ready_at: ready }, false)).toBe(`Ready ${timeOf(ready)}`);
    expect(timeOf(ready)).toMatch(/^\d{1,2}:\d{2} (AM|PM)$/);
  });

  it("recalls a ticket not served, and not one served", () => {
    expect(recallable({ status: "ready" })).toBe(true);
    expect(recallable({ status: "collected" })).toBe(false);
  });
});
