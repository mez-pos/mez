import { describe, expect, it } from "vitest";
import { nudge } from "./keep-on-screen";

describe("nudge", () => {
  it("leaves a panel that is on the screen where it is, however near an edge", () => {
    expect(nudge(100, 300, 390)).toBe(0);
    expect(nudge(16, 374, 390)).toBe(0);
    // The profile menu under a button 12px in from a phone's edge.
    expect(nudge(130, 378, 390)).toBe(0);
    expect(nudge(0, 390, 390)).toBe(0);
  });

  it("brings one hung off the left of a phone back in (BO-32)", () => {
    // The Sales range on a 390 phone: 358 wide, drawn from -108.
    expect(nudge(-108, 250, 390)).toBe(124);
  });

  it("brings one off the right back in", () => {
    expect(nudge(200, 420, 390)).toBe(-46);
  });

  it("starts one wider than the screen less its margins at the left margin", () => {
    expect(nudge(-50, 400, 390)).toBe(66);
    expect(nudge(30, 400, 390)).toBe(-14);
  });

  it("does nothing with no screen or no panel to read", () => {
    expect(nudge(-10, 100, 0)).toBe(0);
    expect(nudge(Number.NaN, 100, 390)).toBe(0);
    expect(nudge(50, 10, 390)).toBe(0);
  });
});
