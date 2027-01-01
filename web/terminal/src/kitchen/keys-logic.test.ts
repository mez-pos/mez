import { describe, expect, it } from "vitest";
import {
  boardKey,
  boardTakes,
  clickedByPointer,
  keyMove,
  keySlot,
  readKeyboard,
  SLOTS,
  slotKey,
  writeKeyboard,
  type KeyBoard,
  type KeyFocus,
} from "./keys-logic";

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
    expect(keyMove("0", board())).toBeNull(); // no tenth on this page
  });

  it("picks the tenth with 0, as a bump bar's 0 key and a keyboard's top row have it, and the arrows beyond (EK-9)", () => {
    const ten = Array.from({ length: 12 }, (_, i) => `t${i + 1}`);
    const full = board({ order: ten, slots: ten.slice(0, SLOTS) });
    expect(SLOTS).toBe(10);
    expect(keyMove("9", full)).toEqual({ kind: "select", id: "t9" });
    expect(keyMove("0", full)).toEqual({ kind: "select", id: "t10" });
    // The eleventh has no key of its own: the arrows reach it.
    expect(keyMove("ArrowDown", board({ ...full, selected: "t10" }))).toEqual({ kind: "select", id: "t11" });
    // Each slot's cap says the key that picks it, and back again.
    expect([1, 9, 10, 11, 0].map(slotKey)).toEqual(["1", "9", "0", "", ""]);
    expect(["1", "9", "0", "a", "10"].map(keySlot)).toEqual([1, 9, 10, null, null]);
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
    // One whose Ready is on its way is passed over: the next Bump is the next ticket's (ADR-763).
    expect(keyMove("Enter", board({ leaving: new Set(["a"]) }))).toEqual({ kind: "act", id: "b" });
    // A page where every one is on its way: the first, which is one tap already, and never a page not in view.
    expect(keyMove("Enter", board({ slots: ["a"], leaving: new Set(["a"]) }))).toEqual({ kind: "act", id: "a" });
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
    // The toast's Undo, a button in the dock: Enter is theirs, picked or not.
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
    // A chord is not the board's: Ctrl+0 is the browser's own zoom.
    expect(boardTakes("1", body, false, { modifier: true, repeat: false })).toBe(false);
    expect(boardTakes("0", body, false, { modifier: true, repeat: false })).toBe(false);
    // 0 is the board's, but not in a field.
    expect(boardTakes("0", body, false, { modifier: false, repeat: false })).toBe(true);
    expect(boardTakes("0", { field: true, button: false, onTicket: false }, false, { modifier: false, repeat: false })).toBe(false);
  });

  it("tells a pointer's click from a key's or a screen reader's, so a sheet opened by a tap gives the focus back to the page (EK-9)", () => {
    const click = (detail: number, pointerType?: string) => ({
      detail,
      nativeEvent: pointerType === undefined ? new Event("click") : Object.assign(new Event("click"), { pointerType }),
    });
    expect(clickedByPointer(click(1, "touch"))).toBe(true);
    expect(clickedByPointer(click(1, "mouse"))).toBe(true);
    expect(clickedByPointer(click(1, "pen"))).toBe(true);
    // Enter or Space on the button, or a screen reader's activation, whatever its count says.
    expect(clickedByPointer(click(0, ""))).toBe(false);
    expect(clickedByPointer(click(1, ""))).toBe(false);
    // Where the browser says no pointer's type: the click's count.
    expect(clickedByPointer(click(1))).toBe(true);
    expect(clickedByPointer(click(0))).toBe(false);
  });

  it("knows its own keys", () => {
    for (const k of ["1", "9", "0", "Enter", " ", "Backspace", "Escape", "ArrowUp"]) expect(boardKey(k), k).toBe(true);
    for (const k of ["a", "Tab", "Shift", "-"]) expect(boardKey(k), k).toBe(false);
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
