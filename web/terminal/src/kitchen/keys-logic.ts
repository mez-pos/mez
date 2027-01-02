// The kitchen's keys (Phase 19 Task 14a2, ADR-450): a keyboard or a bump bar,
// which is a keyboard, moves the board without a wet hand on the glass. 1 to 9,
// and 0 for the tenth (a bump bar's 0 key, EK-9), pick the ticket in that slot
// on the page in view; the arrows step through
// the tickets in the board's order; Enter or Space does what the picked
// ticket's button does (Start, or Ready), and with none picked the first in
// view does, so a bump bar's one Bump key works (KDS-31); Backspace brings
// back the newest ticket on the pass; Escape lets go. The keys move whole
// tickets: a dish is done by a tap (ADR-449).

/** What a key asks of the board, by ticket id; null for a key that asks nothing now. */
export type KeyMove = { kind: "select"; id: string } | { kind: "act"; id: string } | { kind: "recall"; id: string } | { kind: "clear" };

export interface KeyBoard {
  /** The tickets to make, in the board's order. */
  readonly order: readonly string[];
  /** The first ten on the page in view, slot 1 first; the tenth is 0's. */
  readonly slots: readonly string[];
  /** The ticket picked, if any and still on the board. */
  readonly selected: string | null;
  /** The tickets whose Ready is on its way (ADR-763): with none picked, Enter is for the next. */
  readonly leaving?: ReadonlySet<string>;
  /** The newest on the pass: Backspace brings it back. */
  readonly lastReady: string | null;
  /**
   * The board let go of a pick because its ticket left (another display
   * readied it, or its last dish did): Enter moves nothing until a new pick
   * or Escape, so it never moves a ticket the cook did not mean (KDS-38).
   */
  readonly lost?: boolean;
}

/** How many slots the keys have: 1 to 9, and 0 for the tenth, as a keyboard's top row and a bump bar have them (EK-9). */
export const SLOTS = 10;

/** The key that picks a slot, 1 to 10: "1" to "9", and "0" for the tenth. What its card's key cap says; a slot past the tenth has none. */
export function slotKey(slot: number): string {
  return slot >= 1 && slot <= SLOTS ? String(slot % 10) : "";
}

/** The slot a digit key picks, 1 to 10; null for any other key. */
export function keySlot(key: string): number | null {
  if (!/^[0-9]$/.test(key)) return null;
  return key === "0" ? 10 : Number(key);
}

export function keyMove(key: string, b: KeyBoard): KeyMove | null {
  const slot = keySlot(key);
  if (slot !== null) {
    const id = b.slots[slot - 1];
    return id ? { kind: "select", id } : null;
  }
  const picked = b.selected !== null && b.order.includes(b.selected) ? b.selected : null;
  switch (key) {
    case "Enter":
    case " ": {
      if (picked) return { kind: "act", id: picked };
      // A pick whose ticket went on another screen moves nothing: the cook meant that one. The board lets
      // go of such a pick as it renders, so it says so by `lost` (KDS-38).
      if (b.selected !== null || b.lost) return null;
      // None picked: the first in view, so a bump bar's one Bump key works the board (KDS-31).
      const open = (ids: readonly string[]) => ids.find((id) => !b.leaving?.has(id)) ?? ids[0];
      const first = open(b.slots.length > 0 ? b.slots : b.order);
      return first ? { kind: "act", id: first } : null;
    }
    case "Backspace":
      return b.lastReady ? { kind: "recall", id: b.lastReady } : null;
    case "Escape":
      return picked || b.lost ? { kind: "clear" } : null;
    case "ArrowRight":
    case "ArrowDown":
      return step(b, picked, 1);
    case "ArrowLeft":
    case "ArrowUp":
      return step(b, picked, -1);
  }
  return null;
}

/** The next or the previous ticket in the board's order; with none picked, the first in view. */
function step(b: KeyBoard, picked: string | null, by: 1 | -1): KeyMove | null {
  if (picked === null) {
    const first = b.slots[0] ?? b.order[0];
    return first ? { kind: "select", id: first } : null;
  }
  const at = b.order.indexOf(picked);
  const next = b.order[Math.min(b.order.length - 1, Math.max(0, at + by))];
  return next && next !== picked ? { kind: "select", id: next } : null;
}

/** Where a key was pressed, as the board cares: in a field, on a button, and if so on a ticket's own. */
export interface KeyFocus {
  /** A field, or anything editable: its keys are its own. */
  readonly field: boolean;
  /** A button has the focus. */
  readonly button: boolean;
  /** That button is on a ticket: its Start or Ready, or a dish (where a tap on the glass leaves the focus). */
  readonly onTicket: boolean;
}

/**
 * Whether the board takes a key (ADR-450): its own keys, with no modifier,
 * and not in a field. Enter and Space on a focused button are the button's
 * (the toast's Undo, the dock's own, the pass's Recall), unless a ticket
 * is picked and the button is a ticket's own: a bump bar's Enter after a tap
 * on the glass then moves the pick, not the button the tap left focused. A
 * held key's repeats move nothing: only the arrows may repeat.
 */
export function boardTakes(key: string, focus: KeyFocus, picked: boolean, mods: { modifier: boolean; repeat: boolean }): boolean {
  if (mods.modifier || !boardKey(key) || focus.field) return false;
  const arrow = key.startsWith("Arrow");
  if (mods.repeat && !arrow) return false;
  if ((key === "Enter" || key === " ") && focus.button && !(picked && focus.onTicket)) return false;
  return true;
}

/**
 * Whether a click on a button that opens a sheet over the board came from a pointer, a mouse, a finger or a pen (EK-9,
 * ADR-598). Then the button lets the focus go before the sheet opens: the sheet gives the focus back on closing to
 * what had it, the board leaves Enter on a focused button to that button, and a bump bar's Enter would open the sheet
 * again. A key's click, or a screen reader's activation, has no pointer type, and keeps the focus to come back to.
 * Where the browser does not say the pointer's type (Safari), the click's count does.
 */
export function clickedByPointer(e: { readonly detail: number; readonly nativeEvent: Event }): boolean {
  const pointerType: unknown = (e.nativeEvent as Event & { pointerType?: unknown }).pointerType;
  if (typeof pointerType === "string") return pointerType !== "";
  return e.detail > 0;
}

/** Every key the board takes, as a browser names them: each has a line in the Display sheet (display-help.ts). */
export const boardKeys: readonly string[] = [
  ...["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"],
  ...["Enter", " ", "Backspace", "Escape", "ArrowRight", "ArrowDown", "ArrowLeft", "ArrowUp"],
];

/** Whether a key is one of the board's: the first such key shows the slots (ADR-450). */
export function boardKey(key: string): boolean {
  return boardKeys.includes(key);
}

/** Where a device keeps that it has a keyboard: a bump bar's display shows its slots from the start. */
export const keyboardKey = "mez.kitchen.keyboard";

export function readKeyboard(storage: Pick<Storage, "getItem"> | null): boolean {
  try {
    return storage?.getItem(keyboardKey) === "1";
  } catch {
    return false;
  }
}

export function writeKeyboard(storage: Pick<Storage, "setItem"> | null): void {
  try {
    storage?.setItem(keyboardKey, "1");
  } catch {
    // Blocked: the slots show until the page is reloaded.
  }
}
