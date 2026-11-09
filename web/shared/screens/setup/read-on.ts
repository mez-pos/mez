// A step's fields are read before it goes on (SET-18), without React. The
// step's row of buttons sticks to the foot of the window (SetupFrame), so on
// a short screen a step's last fields sit under it: the taxes step's Menu
// prices, the venue step's Currency and Time zone. An Enter in a field above
// them is Continue, and would pass them by unseen. So Continue first takes
// the owner to the first field that has not been on screen, and goes on only
// once each has.
//
// The field it takes the owner to is brought to the top, so the rest of the
// step shows with it at once, not a field a press; and a field seen on an
// earlier visit to the step is known by its name and not read again (SET-28).
// A field that comes later (the VAT number once VAT is chosen) has a name of
// its own, and is.
//
// Positions are measured down the page from its top: a field's foot, and how
// far down the page has shown above the sticky row.

/** Within this many pixels a field's foot counts as shown: layout rounds. */
export const SEEN_SLACK_PX = 2;

/** A field of a step as read-on measures it: its name (its label), and its foot down the page. */
export interface FieldAt {
  readonly key: string;
  readonly foot: number;
}

/**
 * Whether a field counts as shown at seenTo: unless its foot is measured and
 * below what has shown, it does. A foot, or a seenTo, that cannot be measured
 * never holds Continue.
 */
function isShown(field: FieldAt, seenTo: number): boolean {
  return !(Number.isFinite(field.foot) && field.foot > seenTo + SEEN_SLACK_PX);
}

/** The names of the fields shown by now, to be known on the step's next visit. A field with no name is not kept. */
export function shownKeys(fields: readonly FieldAt[], seenTo: number): string[] {
  return fields.filter((f) => f.key !== "" && isShown(f, seenTo)).map((f) => f.key);
}

/**
 * The first of a step's fields, in their order on the page, not yet shown:
 * not on screen since the step arrived, and not known from an earlier visit.
 * Null once every one has. A field that cannot be measured counts as shown:
 * this holds Continue back, and must never hold it for good.
 */
export function firstUnseen(fields: readonly FieldAt[], seenTo: number, known: ReadonlySet<string> = new Set()): number | null {
  const at = fields.findIndex((f) => !(f.key !== "" && known.has(f.key)) && !isShown(f, seenTo));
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

/** What the row says once read-on has shown the rest of a step: why the page moved, and how to go on from a list (SET-28). */
export const readOnWords = "Showing the rest of this step. Check it, then Continue.";
