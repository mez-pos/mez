import { describe, expect, it } from "vitest";
import { pairWords } from "./pair-words";

describe("where a pairing code comes from (SET-41, ADR-729)", () => {
  it("is the back office's Devices, as ever, anywhere but a venue's computer with nothing paired", () => {
    for (const [here, unpaired] of [
      [false, false],
      [true, false],
      [false, true],
    ] as const) {
      const words = pairWords(here, unpaired);
      expect(words.lead).toBe("It needs a code from the back office, once.");
      expect(words.steps[0]).toBe("In the back office, open Devices.");
    }
  });

  it("is the desktop shortcut, with Windows' leave, or mez pair, at the computer of a venue nothing has paired with", () => {
    const words = pairWords(true, true);
    expect(words.lead).toMatch(/nothing is paired with it yet/);
    expect(words.lead).not.toMatch(/Devices/);
    expect(words.steps).toHaveLength(3);
    expect(words.steps[0]).toMatch(/shortcut on this computer's desktop/);
    expect(words.steps[1]).toMatch(/choose Yes/);
    expect(words.steps[2]).toMatch(/owner.*mez pair/);
    // Nothing points at a back office nobody can open.
    for (const step of words.steps) expect(step).not.toMatch(/back office|Devices/);
  });
});
