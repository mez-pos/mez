// The one focus rule (TECH-12, ADR-403), as tokens.md draws it since
// ADR-425: a 2px ring, 2px outside the edge, in the focus colour (blue on
// paper, mustard at night). Every pressable thing, a button, a tile, a row,
// a link, a radio, takes focusButton; every field takes focusField, the same
// ring, so a keyboard's place looks one way wherever it is.
//
// Selection is never drawn with these: a chosen tile, option or table is an
// ink ring inside its edge (selectedRing), so a keyboard's place and a choice
// can both be seen at once and never be mistaken for each other.
//
// A filled button whose outline would sit on its own fill takes
// `outline-current` instead, the colour of its label.

/** A button's focus: a 2px ring in the focus colour, 2px off its edge. */
export const focusButton = "outline-offset-2 outline-focus focus-visible:outline-2";

/** A field's focus: the same ring as a button's (tokens.md, Focus and selection). */
export const focusField = "outline-offset-2 outline-focus focus-visible:outline-2";

/** A chosen tile, option or table: a 2px ink ring inside its edge, apart from focus. */
export const selectedRing = "ring-2 ring-inset ring-fg";
