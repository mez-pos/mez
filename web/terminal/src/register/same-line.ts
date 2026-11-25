// The line a tap of the same dish raises, rather than ringing it up again
// (ET-5, ADR-574): two taps on a mango lassi are "2 × Mango Lassi" on the
// rail, the kitchen's ticket and the bill, not two lines of one. Only a line
// nothing has happened to yet: the kitchen has not had it, and it carries
// nothing a second one would not (a note, a discount, a credit).

import type { AddLine, LineModifier, LineResponse, NoteResponse } from "../../../shared/api-types";

/** A line's choices as one comparable value: each by id and price, in any order, each as often as chosen. */
function choicesKey(modifiers: readonly LineModifier[] | undefined): string {
  return (modifiers ?? [])
    .map((m) => `${m.modifier_id}:${m.price.minor}:${m.price.currency}:${m.kind ?? ""}`)
    .sort()
    .join("|");
}

/** The packing in a unit's price, as one comparable value: none is nothing in any currency. */
function packingKey(packing: { readonly minor: number; readonly currency: string } | undefined): string {
  return packing && packing.minor > 0 ? `${packing.minor}:${packing.currency}` : "";
}

/**
 * The last line on the order a tap of command's dish raises: active, not
 * sent and its course not fired, the same dish at the same price, with the
 * same packing in it (ADR-627: a takeaway rung before the menu's packing
 * changed keeps its own, so a ring after it is a line of its own), the
 * same choices and course, with no note, discount or credit of its own. Null
 * when there is none, and the tap rings up a line of its own.
 */
export function sameLine(lines: readonly LineResponse[], notes: readonly NoteResponse[], command: AddLine): LineResponse | null {
  const noted = new Set(notes.filter((n) => n.scope === "line" && n.line_id !== undefined).map((n) => n.line_id));
  const want = choicesKey(command.modifiers);
  for (let i = lines.length - 1; i >= 0; i--) {
    const l = lines[i]!;
    if (
      l.status === "active" &&
      !l.sent &&
      !l.course_fired &&
      l.item_id === command.item_id &&
      l.unit_price.minor === command.unit_price.minor &&
      l.unit_price.currency === command.unit_price.currency &&
      packingKey(l.packing) === packingKey(command.packing) &&
      (l.course ?? 0) === (command.course ?? 0) &&
      l.discount.minor === 0 &&
      l.credited_qty === 0 &&
      !noted.has(l.id) &&
      choicesKey(l.modifiers) === want
    ) {
      return l;
    }
  }
  return null;
}
