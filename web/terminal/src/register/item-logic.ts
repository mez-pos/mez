// What the item dialog (T05, Phase 19 Task 7) says and builds, kept out of the
// component so it can be tested: each group's chip, and the kitchen note from
// the quick-note chips and what was typed.

import type { LineModifier, ModifierGroupResponse, ModifierResponse } from "../../../shared/api-types";
import { canPick, groupState, type Selection } from "../../../shared/modifier-selection";

/** A note for the kitchen is at most this long, chips and typing together. */
export const noteLength = 200;

/** Between the chips and what was typed, on the ticket. */
const joiner = ", ";

export type ChipTone = "warning" | "success" | "neutral";

/** A group's chip: what it asks, and whether it has it. */
export interface GroupChip {
  readonly text: string;
  readonly tone: ChipTone;
}

/**
 * "Required · pick 1" in mustard until it is met, then green; "Optional · up
 * to 2" quiet until something is picked, then green. An optional group is met
 * with nothing in it, so green before a pick would say nothing. A single
 * choice is taken or not, so it is "Optional" alone: "any" says more than one
 * could be (ET-15, Phase 20 Task 53).
 */
export function groupChip(group: ModifierGroupResponse, selection: Selection): GroupChip {
  const { min_select: min, max_select: max } = group;
  const { count, satisfied } = groupState(group, selection);
  if (min > 0) {
    const pick = min === max ? `pick ${min}` : `pick ${min} to ${max}`;
    return { text: `Required · ${pick}`, tone: satisfied ? "success" : "warning" };
  }
  const choices = group.modifiers.length;
  const rule = choices <= 1 ? null : max >= choices ? "any" : `up to ${max}`;
  return { text: rule ? `Optional · ${rule}` : "Optional", tone: count > 0 ? "success" : "neutral" };
}

/**
 * The groups a line being changed chooses from (ADR-618): the choices it has
 * are on sale for it whatever their stock, as the server's `menu.ForLine`
 * has them, so a line of almond milk can change its size and keep its milk,
 * or let the milk go and take it back. Any other choice is held to its mark.
 * What has run out is still said on them. A new line takes the groups as
 * they are.
 */
export function choicesForLine(groups: readonly ModifierGroupResponse[], has: readonly LineModifier[] | undefined): readonly ModifierGroupResponse[] {
  const kept = new Set((has ?? []).map((m) => m.modifier_id));
  const held = (m: ModifierResponse) => kept.has(m.id) && !canPick(m);
  return groups.map((g) => (g.modifiers.some(held) ? { ...g, modifiers: g.modifiers.map((m) => (held(m) ? { ...m, sold_out_by_stock: false } : m)) } : g));
}

/** Taps a quick note on or off; the picked ones stay in the venue's order. */
export function togglePick(picked: readonly string[], chip: string, order: readonly string[]): string[] {
  const next = picked.includes(chip) ? picked.filter((p) => p !== chip) : [...picked, chip];
  return order.filter((o) => next.includes(o));
}

/**
 * The picked chips the venue still has. A chip renamed or taken away in
 * Settings while the dialog is open leaves the screen at once; it must leave
 * the note too, or it would go to the kitchen with no way to untap it.
 */
export function livePicks(picked: readonly string[], order: readonly string[]): string[] {
  return order.filter((o) => picked.includes(o));
}

/** What was typed, cut to the room left, never splitting an emoji's two halves. */
export function fitTyped(typed: string, room: number): string {
  const cut = typed.slice(0, room);
  return /[\uD800-\uDBFF]$/.test(cut) ? cut.slice(0, -1) : cut;
}

/** The note the kitchen reads: the chips, then what was typed. Empty when neither. */
export function noteText(picked: readonly string[], typed: string): string {
  const free = typed.trim();
  return [...picked, ...(free === "" ? [] : [free])].join(joiner);
}

/** How much may be typed beside the picked chips, so the whole note fits. */
export function typingRoom(picked: readonly string[]): number {
  if (picked.length === 0) return noteLength;
  return Math.max(0, noteLength - picked.join(joiner).length - joiner.length);
}
