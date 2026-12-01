// How a Z-report gives way on a phone (RB-11, Phase 20 Task 71, ADR-728):
// no figure crosses its card's edge at 360, 390 or 412 wide, with a crore's
// takings, and at 768 and wider the screen is as it was.
//
// Below 640 the chrome gives way first (tokens.md, Layout: padding steps
// down, text never does). The report keeps no side padding of its own, the
// back office's page already has 16px, and its cards step from 24px to 16px:
// 294px inside a card at 360, where it was 215 and a crore's Total, at about
// 224px, could not fit a line by itself. The till is not there below 640: it
// shows its one line (TooNarrow), the back office being the way out.
//
// The Tax card's row, wide, is one line of four: the tax's name and rate
// ("CGST 2.5%"), "on", the taxable value, and the amount of tax. Narrow it is
// two: the name and rate with the amount beside them, then "on" and the
// taxable value under them. Measured on the card, not the viewport
// (tokens.md, Layout): from 768px the back office's side nav takes 224px the
// viewport does not show, and the card is narrower at 768 than at 767. Below
// the floor a row of four does not hold a crore's figures; above it, as the
// back office is at 768 and wider, it does. The floor, 24rem, sits between
// the box at 412 (346px on a phone) and at 768 (about 400px): a change to the
// side nav's width or the shell's or the card's padding moves the box, and
// is walked at 768 again (ADR-728).
// One grid, its cells placed again below the floor: each figure is drawn
// once, so a screen reader hears each tax once at any width. The pair "on"
// and the taxable value is a box of its own there and no box above it
// (`contents`), where its two parts are the row's second and third cells.
//
// A total's row (a payment method, Expected, Total, Net sales) carries the
// large figure, which a short label cannot make room for by wrapping: where
// the two do not fit on one line, the figure goes under its label, at the
// right. A plain row needs nothing: its label wraps and its figure stays.

/** The report's own page, below 640: no side padding over the back office's. */
export const reportPage = "px-6 py-6 max-sm:px-0";

/** A card of the report, below 640: 16px inside its edge, not 24. */
export const reportCard = "max-sm:p-4";

/** The tax rows' box: the container the floor is measured on, the card's width inside its padding. */
export const taxRows = "@container flex flex-col gap-2";

/** A tax row: four cells; below the floor two columns, the amount beside the name and the taxable value under them. */
export const taxRow =
  "grid grid-cols-[1fr_auto_auto_auto] items-baseline gap-3 py-0.5 text-base text-fg-2 @max-[24rem]:grid-cols-[1fr_auto] @max-[24rem]:gap-y-0";

/** "on" and the taxable value: two cells of the row, or below the floor the row's second line, under the name. */
export const taxOn = "contents @max-[24rem]:col-span-full @max-[24rem]:row-start-2 @max-[24rem]:block";

/** The amount of tax: the row's last cell, the amounts lined up; below the floor beside the name, on the first line. */
export const taxAmount = "min-w-28 text-right @max-[24rem]:col-start-2 @max-[24rem]:row-start-1 @max-[24rem]:min-w-0";

/** A row of label and figure: a total's wraps its figure under the label where the two do not fit. */
export function figureRow(strong: boolean): string {
  return strong
    ? "flex flex-wrap items-baseline justify-between gap-x-3 py-0.5 text-base font-semibold"
    : "flex items-baseline justify-between gap-3 py-0.5 text-base text-fg-2";
}

/** A row's figure: a total's keeps to the right on a line of its own. */
export function figureAmount(strong: boolean): string {
  return strong ? "ml-auto" : "";
}
