// Moving a party and joining tables from the table's screen (T06): the tables
// offered, what a tap picks, what the button says, and what is asked of the
// server. The rules are the floor's (ADR-088): a party moves to a free table;
// free tables are joined to it, and a joined one is let go. In Join, a table
// with a party of its own is asked about (ADR-644, 14): its order may go
// onto this party's bill, which the till's question says and sends.

import type { LiveFloorResponse, LiveTableResponse } from "../../../shared/api-types";
import { listRows, type FloorAction } from "../floor/floor-logic";
import { cardWords } from "./waiter-logic";

export type MoveMode = "transfer" | "merge";

/**
 * A table offered in the modal: free to take, joined to this party, another
 * party's own table with its one order (which Join may ask to put on this
 * bill), or one that cannot be taken at all.
 */
export interface MoveTile {
  readonly table: LiveTableResponse;
  readonly state: "free" | "joined" | "party" | "taken";
  /** "Free · 4" (its seats, the till's word), "Joined", or how it stands: "Ordered", "To clear". */
  readonly word: string;
}

/** Every table but the party's own, area by area, "T2" before "T10". */
export function moveTiles(floor: LiveFloorResponse, party: LiveTableResponse): MoveTile[] {
  return listRows(floor, floor.areas)
    .filter((t) => t.id !== party.id)
    .map((t) => {
      if (t.joined_to === party.id) return { table: t, state: "joined", word: "Joined" };
      if (t.status === "free") return { table: t, state: "free", word: `Free · ${t.seats}` };
      // A party's own table with one order: the floor's rule for what Join may ask about (stepMode).
      const party1 = t.status !== "dirty" && !t.joined_to && t.orders.length === 1;
      return { table: t, state: party1 ? "party" : "taken", word: cardWords(t).label };
    });
}

/** Whether a tile can be picked: a free table always, a joined one only to let it go. */
export function canPick(mode: MoveMode, tile: MoveTile): boolean {
  return tile.state === "free" || (mode === "merge" && tile.state === "joined");
}

/**
 * Whether a tap on a tile asks the join's question in place of picking it: in
 * Join, a table with a party of its own. Nothing is picked and nothing is
 * sent: the question sends its own request, once it is agreed to.
 */
export function asksToJoin(mode: MoveMode, tile: MoveTile): boolean {
  return mode === "merge" && tile.state === "party";
}

/** What a tile that asks is called to someone who cannot see it is raised: its name, how it stands, and that a tap asks first. */
export function asksLabel(tile: MoveTile): string {
  return `${tile.table.name}, ${tile.word}. Asks before its order joins this bill.`;
}

/** The Join tab's line under the tabs, which says both things a tap may do. */
export const joinHint = "Choose free tables to join to this party, or a table with guests to put on this bill. Tap a joined one to let it go.";

/** The picks after a tap: one table for a transfer, any number for a merge; a second tap lets go. */
export function pickTile(mode: MoveMode, picked: readonly number[], tile: MoveTile): number[] {
  if (!canPick(mode, tile)) return [...picked];
  const id = tile.table.id;
  if (picked.includes(id)) return picked.filter((p) => p !== id);
  return mode === "transfer" ? [id] : [...picked, id];
}

const chosen = (tiles: readonly MoveTile[], picked: readonly number[], state: MoveTile["state"]) =>
  tiles.filter((t) => t.state === state && picked.includes(t.table.id)).map((t) => t.table);

/** What the button says it will do, or null while nothing is picked. */
export function moveLabel(mode: MoveMode, tiles: readonly MoveTile[], picked: readonly number[]): string | null {
  const names = (tables: readonly LiveTableResponse[]) => tables.map((t) => t.name).join(", ");
  const free = chosen(tiles, picked, "free");
  if (mode === "transfer") return free[0] ? `Move to ${free[0].name}` : null;
  const joined = chosen(tiles, picked, "joined");
  if (free.length > 0 && joined.length > 0) return `Join ${names(free)} and let go ${names(joined)}`;
  if (free.length > 0) return `Join ${names(free)}`;
  return joined.length > 0 ? `Let go ${names(joined)}` : null;
}

/** What to ask of the server, in turn. */
export function moveActions(mode: MoveMode, orderId: string, party: LiveTableResponse, tiles: readonly MoveTile[], picked: readonly number[]): FloorAction[] {
  const free = chosen(tiles, picked, "free");
  if (mode === "transfer") return free[0] ? [{ kind: "move", orderId, from: party.id, to: free[0].id }] : [];
  return [
    ...free.map((t): FloorAction => ({ kind: "join", orderId, table: t.id })),
    ...chosen(tiles, picked, "joined").map((t): FloorAction => ({ kind: "part", orderId, table: t.id })),
  ];
}
