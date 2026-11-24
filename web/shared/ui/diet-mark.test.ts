import { describe, expect, it } from "vitest";
import { dietLooks } from "./diet-mark";

describe("dietLooks", () => {
  it("draws veg and vegan as the green dot, and non-veg as the brick triangle (ADR-389)", () => {
    expect(dietLooks.veg).toEqual({ word: "Vegetarian", shape: "dot", tone: "success" });
    expect(dietLooks.vegan).toEqual({ word: "Vegan", shape: "dot", tone: "success" });
    expect(dietLooks.non_veg).toEqual({ word: "Non-vegetarian", shape: "triangle", tone: "danger" });
  });

  it("never lets egg pass for veg, by shape or by colour (ADR-623)", () => {
    const egg = dietLooks.egg;
    expect(egg.word).toBe("Contains egg");
    for (const veg of [dietLooks.veg, dietLooks.vegan]) {
      expect(egg.shape).not.toBe(veg.shape);
      expect(egg.tone).not.toBe(veg.tone);
    }
  });

  it("tells egg from non-veg by shape, the colour being the same", () => {
    expect(dietLooks.egg.tone).toBe(dietLooks.non_veg.tone);
    expect(dietLooks.egg.shape).not.toBe(dietLooks.non_veg.shape);
  });
});
