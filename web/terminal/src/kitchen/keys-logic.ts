// The kitchen's keys (Phase 19 Task 14a2, ADR-450): a keyboard or a bump bar,
// which is a keyboard, moves the board without a wet hand on the glass. 1 to 9
// pick the ticket in that slot on the page in view; the arrows step through
// the tickets in the board's order; Enter or Space does what the picked
// ticket's button does (Start, or Ready); Backspace brings back the newest
// ticket on the pass; Escape lets go. The keys move whole tickets: a dish is
// done by a tap (ADR-449).

/** What a key asks of the board, by ticket id; null for a key that asks nothing now. */
export type KeyMove = { kind: "select"; id: string } | { kind: "act"; id: string } | { kind: "recall"; id: string } | { kind: "clear" };

export interface KeyBoard {
  /** The tickets to make, in the board's order. */
  readonly order: readonly string[];
  /** The first nine on the page in view, slot 1 first. */
  readonly slots: readonly string[];
  /** The ticket picked, if any and still on the board. */
  readonly selected: string | null;
  /** The newest on the pass: Backspace brings it back. */
  readonly lastReady: string | null;
}

/** How many slots the keys have: 1 to 9. */
export const SLOTS = 9;

export function keyMove(key: string, b: KeyBoard): KeyMove | null {
  if (/^[1-9]$/.test(key)) {
    const id = b.slots[Number(key) - 1];
    return id ? { kind: "select", id } : null;
  }
  const picked = b.selected !== null && b.order.includes(b.selected) ? b.selected : null;
  switch (key) {
    case "Enter":
    case " ":
      return picked ? { kind: "act", id: picked } : null;
    case "Backspace":
      return b.lastReady ? { kind: "recall", id: b.lastReady } : null;
    case "Escape":
      return picked ? { kind: "clear" } : null;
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
 * (the toast's Undo, the foot's switches, the rail's Recall), unless a ticket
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

/** Whether a key is one of the board's: the first such key shows the slots (ADR-450). */
export function boardKey(key: string): boolean {
  return /^[1-9]$/.test(key) || ["Enter", " ", "Backspace", "Escape", "ArrowRight", "ArrowDown", "ArrowLeft", "ArrowUp"].includes(key);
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
