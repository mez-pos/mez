// What the Display sheet says of the board (KDS-58, ADR-767, 7): a line for
// each switch, and the keys, a station's and the expo's. Here and not in the
// sheet, so a test holds the words to the code: each key the board takes is
// listed once (keys-logic.ts), by what it asks for.

import type { BoardPrefs } from "./board-prefs";
import type { KeyMove } from "./keys-logic";

/** Whose board the sheet is over: the two read some keys, and hear some things, differently (ADR-453, ADR-592). */
export type BoardKind = "station" | "expo";

const settings: Readonly<Record<BoardKind, Readonly<Record<keyof BoardPrefs, string>>>> = {
  station: {
    sound: "A chime for a new ticket, and its own notes for a changed one and a voided dish",
    lateReminder: "Three low notes as a ticket turns late, then every minute. Needs Sound",
    groupByTable: "A table's tickets stand together, where its oldest one is",
    night: "Dark, for a dim kitchen",
  },
  expo: {
    sound: "A chime when food reaches the pass",
    lateReminder: "Three low notes as an order turns late, then every minute. Needs Sound",
    // Not offered there: its cards are a table's already.
    groupByTable: "Each card is a whole order already",
    night: "Dark, for a dim kitchen",
  },
};

/** A line under each switch: what it does, as the code does it. */
export function settingHelp(board: BoardKind): Readonly<Record<keyof BoardPrefs, string>> {
  return settings[board];
}

export interface KeyHelp {
  /** What is drawn as the key's cap. */
  readonly cap: string;
  /** The keys it stands for, as a browser names them. */
  readonly keys: readonly string[];
  /** What they ask of the board. */
  readonly asks: KeyMove["kind"];
  readonly says: string;
}

const digits = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"];

interface KeyWords {
  readonly pick: string;
  readonly act: string;
  readonly step: string;
  readonly back: string;
  readonly letGo: string;
}

const words: Readonly<Record<BoardKind, KeyWords>> = {
  station: {
    pick: "Pick the ticket with that number. 0 is the tenth",
    act: "What the picked ticket's button says: Start, Ready or Clear. With none picked, the first on the screen",
    step: "The next ticket, or the one before",
    back: "For 5 seconds after Ready, undo it. After that, bring back the last one sent to the pass, or clear it if it was voided",
    letGo: "Let go of the picked ticket",
  },
  expo: {
    pick: "Pick the order with that number. 0 is the tenth",
    act: "Serve what the picked order has on the pass. With none picked, the first with food there",
    step: "The next order, or the one before",
    back: "For 5 seconds after Served, undo it, unless the screen was touched since",
    letGo: "Let go of the picked order",
  },
};

/** The keys a keyboard or a bump bar works the board with. Someone who may only look (ADR-180) has those that move nothing. */
export function keyHelp(board: BoardKind, canWork: boolean): readonly KeyHelp[] {
  const w = words[board];
  const rows: readonly KeyHelp[] = [
    { cap: "1 to 9, 0", keys: digits, asks: "select", says: w.pick },
    { cap: "Enter or Space", keys: ["Enter", " "], asks: "act", says: w.act },
    { cap: "Arrows", keys: ["ArrowRight", "ArrowDown", "ArrowLeft", "ArrowUp"], asks: "select", says: w.step },
    { cap: "Backspace", keys: ["Backspace"], asks: "recall", says: w.back },
    { cap: "Escape", keys: ["Escape"], asks: "clear", says: w.letGo },
  ];
  return canWork ? rows : rows.filter((r) => r.asks === "select" || r.asks === "clear");
}
