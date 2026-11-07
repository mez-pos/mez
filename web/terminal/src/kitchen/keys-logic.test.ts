import { describe, expect, it } from "vitest";
import { boardKey, boardTakes, keyMove, readKeyboard, writeKeyboard, type KeyBoard, type KeyFocus } from "./keys-logic";

const board = (extra: Partial<KeyBoard> = {}): KeyBoard => ({
  order: ["a", "b", "c", "d"],
  slots: ["a", "b", "c"],
  selected: null,
  lastReady: "z",
  ...extra,
});

describe("the kitchen's keys (ADR-450)", () => {
  it("picks a slot on the page in view, and nothing for an empty one", () => {
    expect(keyMove("1", board())).toEqual({ kind: "select", id: "a" });
    expect(keyMove("3", board())).toEqual({ kind: "select", id: "c" });
    expect(keyMove("4", board())).toBeNull(); // d is on the next page
    expect(keyMove("0", board())).toBeNull();
  });

  it("moves the picked ticket on Enter or Space", () => {
    expect(keyMove("Enter", board({ selected: "b" }))).toEqual({ kind: "act", id: "b" });
    expect(keyMove(" ", board({ selected: "b" }))).toEqual({ kind: "act", id: "b" });
    // Picked, then gone from the board on another screen: nothing to move, not the next one along.
    expect(keyMove("Enter", board({ selected: "gone" }))).toBeNull();
  });

  it("moves the first ticket in view with none picked, as a bump bar's one Bump key asks (KDS-31)", () => {
    expect(keyMove("Enter", board())).toEqual({ kind: "act", id: "a" });
    expect(keyMove(" ", board())).toEqual({ kind: "act", id: "a" });
    // On a later page, the first there: what the cook is looking at.
    expect(keyMove("Enter", board({ slots: ["d"] }))).toEqual({ kind: "act", id: "d" });
    expect(keyMove("Enter", board({ order: [], slots: [] }))).toBeNull();
  });

  it("moves nothing on Enter once a pick has left the board, until a new pick or Escape (KDS-38)", () => {
    // Picked T3, another display readied it: the board let go of the pick, and remembers it did.
    const lost = board({ lost: true });
    expect(keyMove("Enter", lost)).toBeNull();
    expect(keyMove(" ", lost)).toBeNull();
    // Escape says the cook has seen it; a new pick is a new pick.
    expect(keyMove("Escape", lost)).toEqual({ kind: "clear" });
    expect(keyMove("2", lost)).toEqual({ kind: "select", id: "b" });
    expect(keyMove("ArrowDown", lost)).toEqual({ kind: "select", id: "a" });
    // Nothing lost and nothing picked: Escape has nothing to let go of.
    expect(keyMove("Escape", board())).toBeNull();
  });

  it("steps through the board in its order, past the page, and stops at its ends", () => {
    expect(keyMove("ArrowRight", board())).toEqual({ kind: "select", id: "a" });
    expect(keyMove("ArrowDown", board({ selected: "c" }))).toEqual({ kind: "select", id: "d" });
    expect(keyMove("ArrowLeft", board({ selected: "b" }))).toEqual({ kind: "select", id: "a" });
    expect(keyMove("ArrowUp", board({ selected: "a" }))).toBeNull();
    expect(keyMove("ArrowRight", board({ selected: "d" }))).toBeNull();
    expect(keyMove("ArrowRight", board({ order: [], slots: [] }))).toBeNull();
  });

  it("brings back the newest on the pass, and lets go on Escape", () => {
    expect(keyMove("Backspace", board())).toEqual({ kind: "recall", id: "z" });
    expect(keyMove("Backspace", board({ lastReady: null }))).toBeNull();
    expect(keyMove("Escape", board({ selected: "a" }))).toEqual({ kind: "clear" });
    expect(keyMove("Escape", board())).toBeNull();
    expect(keyMove("q", board({ selected: "a" }))).toBeNull();
  });

  it("takes its keys, and leaves a field's, a button's and a held key's alone", () => {
    const body: KeyFocus = { field: false, button: false, onTicket: false };
    const toastButton: KeyFocus = { field: false, button: true, onTicket: false };
    const ticketButton: KeyFocus = { field: false, button: true, onTicket: true };
    const plain = { modifier: false, repeat: false };
    expect(boardTakes("Enter", body, true, plain)).toBe(true);
    expect(boardTakes("3", body, false, plain)).toBe(true);
    // A field's keys are its own.
    expect(boardTakes("1", { field: true, button: false, onTicket: false }, false, plain)).toBe(false);
    // The toast's Undo, a switch in the foot: Enter is theirs, picked or not.
    expect(boardTakes("Enter", toastButton, true, plain)).toBe(false);
    expect(boardTakes(" ", toastButton, false, plain)).toBe(false);
    // A ticket's own button, a tap's leftover focus: the pick's, if there is one.
    expect(boardTakes("Enter", ticketButton, true, plain)).toBe(true);
    expect(boardTakes("Enter", ticketButton, false, plain)).toBe(false);
    // Digits and arrows are the board's on any button.
    expect(boardTakes("2", toastButton, false, plain)).toBe(true);
    // A held key's repeats move nothing; arrows may step on.
    expect(boardTakes("Enter", body, true, { modifier: false, repeat: true })).toBe(false);
    expect(boardTakes("Backspace", body, false, { modifier: false, repeat: true })).toBe(false);
    expect(boardTakes("ArrowDown", body, true, { modifier: false, repeat: true })).toBe(true);
    // A chord is not the board's.
    expect(boardTakes("1", body, false, { modifier: true, repeat: false })).toBe(false);
  });

  it("knows its own keys", () => {
    for (const k of ["1", "9", "Enter", " ", "Backspace", "Escape", "ArrowUp"]) expect(boardKey(k), k).toBe(true);
    for (const k of ["0", "a", "Tab", "Shift"]) expect(boardKey(k), k).toBe(false);
  });

  it("keeps on the device that it has a keyboard", () => {
    const kept = new Map<string, string>();
    const storage = { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v) };
    expect(readKeyboard(storage)).toBe(false);
    writeKeyboard(storage);
    expect(readKeyboard(storage)).toBe(true);
    expect(readKeyboard(null)).toBe(false);
    expect(() =>
      writeKeyboard({
        setItem: () => {
          throw new Error("blocked");
        },
      }),
    ).not.toThrow();
  });
});
