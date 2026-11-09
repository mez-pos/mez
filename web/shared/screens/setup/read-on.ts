// A step's fields are read before it goes on (SET-18), without React. The
// step's row of buttons sticks to the foot of the window (SetupFrame), so on
// a short screen a step's last fields sit under it: the taxes step's Menu
// prices, the venue step's Currency and Time zone. An Enter in a field above
// them is Continue, and would pass them by unseen. So Continue first takes
// the owner to the first field that has not been on screen, and goes on only
// once each has.
//
// Positions are measured down the page from its top: a field's foot, and how
// far down the page has shown above the sticky row.

/** Within this many pixels a field's foot counts as shown: layout rounds. */
export const SEEN_SLACK_PX = 2;

/**
 * The first of a step's fields, in their order on the page, whose foot has
 * not been on screen yet, or null once every one has. A field that cannot be
 * measured counts as shown: this holds Continue back, and must never hold it
 * for good.
 */
export function firstUnseen(feet: readonly number[], seenTo: number): number | null {
  const at = feet.findIndex((foot) => Number.isFinite(foot) && foot > seenTo + SEEN_SLACK_PX);
  return at < 0 ? null : at;
}

/**
 * How far down the page counts as shown once the owner has been taken to a
 * field: at least its foot, so the next Continue goes on to the field after
 * it, or on. A field taller than the room above the row is shown from its
 * top and counted all the same, so no step can keep its Continue.
 */
export function seenAfterTaking(seenTo: number, foot: number): number {
  return Number.isFinite(foot) ? Math.max(seenTo, foot) : seenTo;
}
