import { describe, expect, it } from "vitest";
import { defaultPrefs } from "./board-prefs";
import { keyHelp, settingHelp, type KeyHelp } from "./display-help";
import { expoKeyMove } from "./expo-logic";
import { boardKeys, keyMove, type KeyMove } from "./keys-logic";

const boards = ["station", "expo"] as const;

const keysOf = (rows: readonly KeyHelp[]): string[] => rows.flatMap((r) => r.keys);

describe("keyHelp", () => {
  it.each(boards)("lists each key the %s's board takes, once, and no other", (board) => {
    expect([...keysOf(keyHelp(board, true))].sort()).toEqual([...boardKeys].sort());
  });

  // A board with one picked in its middle and one ready, so that every key has something to ask.
  const order = ["a", "b", "c"];
  const slots = ["a", "b", "c", "d", "e", "f", "g", "h", "i", "j"];
  const asks = {
    station: (key: string) => keyMove(key, { order, slots, selected: "b", lastReady: "r" }),
    expo: (key: string) => expoKeyMove(key, { order, slots, selected: "b", up: new Set(["b"]), undo: "r" }),
  };

  it.each(boards)("says of each of the %s's keys what it asks of the board", (board) => {
    for (const row of keyHelp(board, true)) {
      const kinds = new Set(row.keys.map((k) => asks[board](k)?.kind));
      expect(kinds, row.cap).toEqual(new Set<KeyMove["kind"]>([row.asks]));
    }
  });

  it.each(boards)("leaves out the keys that move a ticket for someone who may only look at the %s's board", (board) => {
    expect(keyHelp(board, false).map((r) => r.asks)).toEqual(["select", "select", "clear"]);
  });

  it("says a station's Backspace is the Undo for its five seconds, and brings one back after (ADR-765)", () => {
    const says = keyHelp("station", true).find((r) => r.asks === "recall")?.says;
    expect(says).toMatch(/^For 5 seconds after Ready, undo it\./);
    expect(says).toContain("bring back the last one sent to the pass");
  });

  it("says the expo's Backspace is the last Served's Undo, until a touch or its five seconds end it (ADR-592)", () => {
    expect(keyHelp("expo", true).find((r) => r.asks === "recall")?.says).toBe("For 5 seconds after Served, undo it, unless the screen was touched since");
  });
});

describe("settingHelp", () => {
  it.each(boards)("has a line for each of the %s's switches", (board) => {
    const lines = settingHelp(board);
    for (const pref of Object.keys(defaultPrefs) as (keyof typeof defaultPrefs)[]) expect(lines[pref], pref).toMatch(/\S/);
  });

  it("says what each board's chime is for: a station hears three things, the expo one (use-chime.ts)", () => {
    expect(settingHelp("station").sound).toMatch(/new ticket.*changed.*voided/);
    expect(settingHelp("expo").sound).toMatch(/reaches the pass/);
    expect(settingHelp("expo").sound).not.toMatch(/void|new/);
  });
});
