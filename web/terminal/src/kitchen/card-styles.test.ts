import { describe, expect, it } from "vitest";
import { changedRing, pickedEdge } from "./card-styles";

const classes = (s: string) => s.split(/\s+/).filter(Boolean);

describe("a picked card's edge (EK-9, ADR-595)", () => {
  it("is the ink, a Late card's 2px edge kept, and none of the tone's own colours", () => {
    const calm = classes(pickedEdge(false));
    const late = classes(pickedEdge(true));
    expect(calm).toContain("border-fg");
    expect(late).toContain("border-fg");
    expect(late).toEqual(expect.arrayContaining(["border-2", "border-t-4"]));
    expect(calm).not.toContain("border-2");
    for (const c of [...calm, ...late]) expect(c).not.toMatch(/^border-(line|t-rule|rule)/);
    // Its ring is at the edge, 3px, not 4px in, where it crossed the name and the timer.
    expect(calm).toEqual(expect.arrayContaining(["before:inset-0", "before:ring-3"]));
  });

  it("leaves a change not yet seen its own ring, inside the pick's when both", () => {
    expect(classes(changedRing(false))).toEqual(expect.arrayContaining(["after:inset-0", "after:ring-4", "after:ring-highlight"]));
    const both = classes(changedRing(true));
    expect(both).toEqual(expect.arrayContaining(["after:inset-[3px]", "after:ring-2", "after:ring-highlight"]));
    expect(both).not.toContain("after:inset-0");
  });
});
