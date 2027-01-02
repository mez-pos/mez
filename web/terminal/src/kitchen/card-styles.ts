import { cx } from "../../../shared/ui/cx";
// The classes a kitchen card is set in (tokens.md, "A kitchen card"), for a
// station's ticket (TicketCard) and the expo's order (ExpoCard, ADR-453).
//
// Every size here is the display's own (`ticket-*`, ADR-752): Compact, Regular
// or Far, the whole card together, never a size of the page's scale
// (card-styles.test.ts). Within a size the chrome gives before the type
// (KDS-27, ADR-506; EK-3, ADR-585). Each part after the first, past a column's
// foot, keeps the 40px strip at its top where "T6 · continued" is laid
// (TicketFlow.tsx); the band is pulled up into it on the first. Nothing is
// padded at the foot: the last dish has its own room, and the button is a bar
// across the card's whole width. A card with no button has `bareFoot`.
//
// A card taller than a column (`data-long`, which TicketFlow puts on its place in the flow) keeps a 32px strip at
// the foot of each part too, where the board says it goes on (KDS-44, ADR-761), so the words are never over a dish.
// Its last part has its own foot pulled down into that strip: the button (`atFoot`), or the last dish (`bareEnd`).
export const frame = "box-decoration-clone overflow-clip rounded-card border bg-raised px-ticket-pad pt-10 shadow-rest group-data-long/ticket:pb-8";

// Under the last dish of a card with nothing to press: an order with nothing up, or one only looked at (ADR-759).
export const bareFoot = "pb-1.5";
/** The last list of a card with nothing to press: on a long one, all of the foot's strip but `bareFoot`'s room. */
export const bareEnd = "group-data-long/ticket:-mb-6.5";

// What the board lays in those strips: "T6 · continued" over a part, and under one that it goes on. The one at the
// end of a page is as loud as the other, since the rest is out of sight; one whose rest is in the next column is quiet.
export const goesOnChip = "min-w-0 truncate rounded-ticket bg-highlight px-1.5 py-px text-ticket-sub font-bold text-highlight-fg";
export const goesOnQuiet = "flex items-center gap-1 text-ticket-sub font-semibold text-fg-2";

// The head band: its ground is its word's (ADR-752, 4), with a hairline under it. What a card's look
// gives it is its ground and its line's colour.
export const band = "-mx-ticket-pad -mt-10 break-inside-avoid border-b px-ticket-pad py-ticket-row-pad";

// The name, with its key before it, and the timer, on one row.
export const nameRow = "flex flex-wrap items-center gap-x-1.5";

// The name, the largest thing on the card, and the timer under it in size: which ticket is read first, from
// furthest off (ADR-752). Both bold.
export const nameFigures = "text-ticket-name font-bold leading-[1.1] tracking-[-0.02em] tabular-nums";
export const timerFigures = "text-ticket-timer font-bold leading-[1.1] tracking-[-0.01em] tabular-nums";

// Late's filled timer (ADR-752, 4): a lozenge in the light red, its digits in the page's ground, as a key's cap has
// them. Waiting is told from Late by this fill, not by the hue alone. Shorter than the name, so the row is no taller.
export const lateTimer = "rounded-ticket bg-danger px-[7px] py-px text-canvas";

// Late's 3px edge (ADR-767, 4): the card's own 1px in red, and 2px more inside it, a pseudo-element laid over the
// card: the heaviest edge a tone or a change draws, so Late is the loudest card. A wider border would take its room
// from the words, and a card turning Late could wrap a name.
// Cloned with the card where it goes on into the next column, as its other rings are, so each part has its corners.
export const lateEdge =
  "relative border-rule-danger before:pointer-events-none before:absolute before:inset-0 before:box-decoration-clone before:rounded-[calc(var(--radius-card)-1px)] before:ring-2 before:ring-inset before:ring-rule-danger";

// A card picked by the keys (ADR-450; EK-9, ADR-595): its edge in the ink, and a 3px ink ring inside the edge, a
// pseudo-element laid over the card, in Late's place. It is outside what the card says: the band's words start 5px
// in, and a ring that sat 4px in crossed the tops of the name's figures and the timer. A choice is a ring, never an
// outline, which is focus's (ADR-403). The band, its word and the timer still say Late while it is picked. A change
// not yet seen draws its mustard ring inside this one (`changedRing`).
export const pickedEdge =
  "relative border-fg before:pointer-events-none before:absolute before:inset-0 before:box-decoration-clone before:rounded-[calc(var(--radius-card)-1px)] before:ring-3 before:ring-inset before:ring-fg";

// A change not yet seen (ADR-446): a 2px mustard ring inside the card's edge, laid over it as a pseudo-element, and
// never heavier than Late's (KDS-51, ADR-767). On a Late card it is set 2px in, inside the red, which it is painted
// over; on a picked one 3px in, inside the pick's ink ring. So the two show at once and neither crosses the name's
// figures, which carry room of their own over them (EK-9, ADR-595).
const changedRings = {
  calm: "after:inset-0 after:ring-2",
  late: "after:inset-[2px] after:ring-2",
  picked: "after:inset-[3px] after:ring-2",
};
export function changedRing(edge: keyof typeof changedRings): string {
  return cx(
    "relative after:pointer-events-none after:absolute after:box-decoration-clone after:rounded-[inherit] after:ring-inset after:ring-highlight",
    changedRings[edge],
  );
}

// A card's key on a keyboard or a bump bar (ADR-450, EK-9): a solid cap in the ink before the name, its digit at the
// dish's size, larger than the chips under it and shorter than the name, so the row is no taller for it (ADR-506).
export const keyCap = "min-w-[1.5em] shrink-0 rounded-ticket bg-fg text-center text-ticket-dish leading-[1.3] font-bold tabular-nums text-canvas";

// An allergy's sign in the card's head (KDS-55, ADR-765): the red of its box on the dish, as tall as the key's cap and
// shorter than the name, so the row is no taller for it.
export const allergyGlyph = "block size-[1.3em] shrink-0 rounded-ticket bg-danger-fill p-[0.15em] text-ticket-dish text-danger-fg";

// A bag, for what is packed to go (KDS-53, ADR-767): outlined, since it asks for nothing until the dish is made. After
// the name it is the size of the allergy's sign. With that sign there it is after the chips, and as tall as they are:
// the two beside a counter order's number sent a late timer to a row of its own (ADR-770).
const bagShape = "block shrink-0 rounded-ticket text-fg inset-ring inset-ring-line-field";
export const bagByName = cx(bagShape, "size-[1.3em] p-[0.2em] text-ticket-dish");
export const bagByChips = cx(bagShape, "size-[calc(1.25*var(--ticket-meta)+2px)] p-0.5");

// A chip's shape: bold, in capitals, on one line. An outlined chip draws its line inside its
// box (`inset-ring`), where a border would add 2px: the chip row is one height whatever it holds. Its word is larger
// than the source after it and its line is the source's, so the larger word takes no height (KDS-54, ADR-767): at 2px
// more a chip, a rush lost a ticket at 1366.
export const chipShape =
  "shrink-0 whitespace-nowrap rounded-ticket px-1.5 py-px text-ticket-state leading-[calc(1.25*var(--ticket-meta))] font-bold uppercase tracking-[0.04em]";

// An outlined chip, on the card's own ground whatever the band's: Preparing, Waiting and Late (ADR-752, 4).
// A tint on its own tint would vanish.
const outlined = "bg-raised inset-ring";
export const chipInfo = cx(outlined, "text-chip-info-fg inset-ring-rule-info");
export const chipWaiting = cx(outlined, "text-highlight-text inset-ring-rule-warning");
export const chipLate = cx(outlined, "text-danger inset-ring-rule-danger");

// A chip that asks for nothing: New, a later send's course or ADD-ON, and the expo's order in time. New's is solid in
// the ink for its first minute (KDS-1): mustard is for what waits, has changed or asks to be pressed (ADR-767, 4).
export const chipQuiet = "text-fg-2 inset-ring inset-ring-line-strong";
export const chipNew = "bg-fg text-canvas";

// A note's box: neutral, and found by its edge and by starting with the word (ADR-767, 4).
export const noteBox = "block rounded-ticket bg-selected px-1.5 py-0.5 text-ticket-sub font-semibold leading-tight text-fg inset-ring inset-ring-line-strong";

// The card's chip row: its one word, its other chips and its source.
export const chipRow = "mt-[3px] flex flex-wrap items-center gap-x-1.5 gap-y-1 text-ticket-meta leading-tight text-fg-2";

// The source, after the chips: it takes the room they leave and is cut short, never a second line (ADR-752, 4).
export const sourceWords = "min-w-0 flex-1 basis-0 truncate";

// How many of a dish (ADR-753): a gutter at the left of every row, so every name starts on one line down the card. It
// widens for a line of ten or more.
export const quantity = "block min-w-ticket-qty shrink-0 whitespace-nowrap text-ticket-dish font-bold leading-[1.2] tabular-nums";

// On a row that counts, the gutter is two lines tall from the start, the number's and the minus's, so no row moves as
// the minus comes and goes (KDS-3). The minus is 4px shorter than the box, and its edge 1px up into the number's line:
// with a choice under the dish the row is then no taller than a row of one.
export const quantityOverMinus = "min-h-[calc(1.2*var(--ticket-dish)+var(--ticket-box)-5px)]";

// The minus: what is seen is a key under the number, as wide as the gutter; what takes the tap is the row's left end
// over its whole height, from the card's edge to 12px past the gutter. Its focus is drawn inside it, as the bar's is.
export const minusTap =
  "group absolute inset-y-0 -left-ticket-pad flex w-[calc(var(--ticket-pad)+var(--ticket-qty)+12px)] items-start rounded-tight pt-[calc(var(--ticket-row-pad)+1.2*var(--ticket-dish)-1px)] pl-ticket-pad -outline-offset-2 outline-focus focus-visible:outline-2";
export const minusKey =
  "flex h-[calc(var(--ticket-box)-4px)] w-ticket-qty items-center justify-center rounded-ticket border border-line-field text-ticket-sub text-fg group-hover:bg-raised-high";

// A dish's box, at its row's right end: its tick, or how many of a line are made. A line of ten or more has a wider one
// from the start, for two figures.
export const tickBox = "flex h-ticket-box shrink-0 items-center justify-center rounded-ticket border-2 text-ticket-sub font-bold leading-none tabular-nums";
export const tickBoxWidth = (of: number): string => (of >= 10 ? "w-[calc(var(--ticket-box)+8px)]" : "w-ticket-box");

// The card's one button (tokens.md): a quiet bar across its foot, a hairline over it and its word in the ink
// (ADR-752, 6), since thirteen solid ones were the brightest things on the board. On the picked card it is the
// screen's primary: what Enter does. 48px tall on Regular, 52 on Far and 44 on Compact, and clear of the last dish,
// whose row is tapped too (ADR-752, 3). Its focus is drawn inside it: the card's edge cuts what is outside.
const barShape =
  "flex min-h-ticket-act items-center justify-center gap-2 text-ticket-act font-semibold -outline-offset-4 focus-visible:outline-2 disabled:opacity-50 aria-disabled:opacity-50";
const quietBar = "bg-selected text-fg outline-focus hover:bg-raised-high aria-disabled:hover:bg-selected";
const pickedBar = "bg-accent text-accent-fg outline-current hover:bg-accent-hover aria-disabled:hover:bg-accent";
// Where a tap failed, for as long as the head says why (ADR-764): red, its glyph a warning sign, so the card is found
// from the words and it is not the colour alone that says it.
const failedBar = "bg-chip-danger-bg text-chip-danger-fg outline-focus";
// A ticket a cook has begun: its Ready is blue, which is what being made is called everywhere on the board, and which
// Waiting's and Late's bands have taken from the head (KDS-48, ADR-767).
const startedBar = "bg-chip-info-bg text-chip-info-fg outline-focus";

/** What a card's button is now. A failed tap speaks first, then the keys' pick, then that it was begun. */
export interface BarState {
  picked?: boolean;
  failed?: boolean;
  started?: boolean;
}
const actionFace = ({ picked, failed, started }: BarState) => cx(barShape, failed ? failedBar : picked ? pickedBar : started ? startedBar : quietBar);

// Where the bar sits: edge to edge, under the last dish and never in a column of its own.
const atFoot = "-mx-ticket-pad mt-ticket-gap border-t border-line-strong break-before-avoid break-inside-avoid group-data-long/ticket:-mb-8";

/** The expo's card's one button: its Served. */
export const action = (bar: BarState): string => cx(atFoot, "w-[calc(100%+2*var(--ticket-pad))]", actionFace(bar));

// A station's card sets its button in a row (TicketCard's ActionRow): for five seconds after a recall brought
// the ticket back, its Undo beside it (EK-4, ADR-587), the two sharing the bar, so the card is no taller. Undo is
// mustard, as a button is while it asks to be pressed again (tokens.md), with ink words.
export const actionRow = cx(atFoot, "flex");
export const actionInRow = (bar: BarState): string => cx("min-w-0 flex-1 whitespace-nowrap", actionFace(bar));
export const undoInRow = cx("min-w-0 flex-1 whitespace-nowrap bg-highlight text-highlight-fg outline-current", barShape);

/** A glyph on one of a card's buttons: sized by its word, so it moves with the display's size. */
export const actionGlyph = "size-[1.2em] shrink-0";
