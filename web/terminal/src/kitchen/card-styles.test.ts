import { describe, expect, it } from "vitest";
import * as styles from "./card-styles";
import { changedRing, pickedEdge, stageGives } from "./card-styles";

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

  it("keeps a waiting card's stage but where the row has no room for it and the source (EK-9, ADR-596)", () => {
    expect(stageGives(false, false)).toBeUndefined();
    expect(stageGives(true, false)).toBe("@max-[20rem]:hidden");
    expect(stageGives(true, true)).toBe("@max-[20rem]:hidden");
    expect(stageGives(false, true)).toBe("@max-[17rem]:hidden");
  });

  it("leaves a change not yet seen its own ring, inside the pick's when both", () => {
    expect(classes(changedRing(false))).toEqual(expect.arrayContaining(["after:inset-0", "after:ring-4", "after:ring-highlight"]));
    const both = classes(changedRing(true));
    expect(both).toEqual(expect.arrayContaining(["after:inset-[3px]", "after:ring-2", "after:ring-highlight"]));
    expect(both).not.toContain("after:inset-0");
  });
});

describe("a card's sizes (ADR-752)", () => {
  const sets = Object.entries(styles).filter((e): e is [string, string] => typeof e[1] === "string");

  it("are the display's own: no part of a card is set at a size of the page's scale", () => {
    expect(sets.length).toBeGreaterThan(5);
    for (const [name, set] of sets) {
      for (const c of classes(set)) expect(c, name).not.toMatch(/(^|:)text-(meta|sm|base|lg|xl|title|total|number|kitchen|display)$/);
    }
  });

  it("give every button on it the size's own height", () => {
    for (const set of [styles.action, styles.actionInRow, styles.undoInRow]) {
      expect(classes(set)).toEqual(expect.arrayContaining(["min-h-ticket-act", "text-ticket-act"]));
      expect(classes(set)).not.toContain("min-h-tap");
    }
  });
});
