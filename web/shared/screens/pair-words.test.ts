import { describe, expect, it } from "vitest";
import { pairWords } from "./pair-words";

describe("where a pairing code comes from (SET-41, ADR-729)", () => {
  it("is the back office's Devices, as ever, anywhere but a venue's computer with nothing paired", () => {
    for (const [here, unpaired] of [
      [false, false],
      [true, false],
      [false, true],
    ] as const) {
      for (const mac of [false, true]) {
        const words = pairWords(here, unpaired, mac);
        expect(words.lead).toBe("It needs a code from the back office, once.");
        expect(words.steps[0]).toBe("In the back office, open Devices.");
      }
    }
  });

  // mez.app pairs nothing (ADR-735, 6): a Mac makes its code in Terminal, as the daemon's account (ADR-738).
  it("is mez pair in Terminal on a Mac, never the shortcut or Windows' leave", () => {
    const words = pairWords(true, true, true);
    expect(words.lead).toMatch(/nothing is paired with it yet.*This Mac makes its own code\.$/);
    expect(words.steps).toHaveLength(3);
    expect(words.steps[0]).toMatch(/Terminal.*Utilities/);
    expect(words.steps[1]).toBe("Run sudo -u _mez /Applications/mez.app/Contents/MacOS/mez pair and give your password when it asks. It prints a code.");
    expect(words.steps[2]).toMatch(/code here.*owner/);
    for (const line of [words.lead, ...words.steps]) expect(line).not.toMatch(/shortcut|desktop|Windows/);
    // Nothing points at a back office nobody can open.
    for (const step of words.steps) expect(step).not.toMatch(/back office|Devices/);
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
