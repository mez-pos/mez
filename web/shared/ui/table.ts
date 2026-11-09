// The back office's tables (Phase 19 Task 18a1; the redesign's "44px table
// rows with 13px cells"): headers in the 12px meta, cells at 13px, every
// row at least 44px, the back office's mouse-and-keyboard height (tokens.md,
// Touch sizing). DataTable draws with these, and so does a screen's own
// table. Back office only, like DataTable, so not in ui/index.ts.

/** The table: its cells at 13px; the root sets the figures tabular. */
export const tableClass = "w-full border-collapse text-sm";

/**
 * A header cell: the uppercase meta in the quiet ink, right-aligned over a
 * number. The alignment is chosen here, never added beside it: `cx` joins
 * classes without merging them, and two alignments would race.
 */
export function headCellClass(align: "left" | "right" = "left"): string {
  return `whitespace-nowrap px-3 py-2.5 text-meta font-semibold uppercase text-fg-muted ${align === "right" ? "text-right" : "text-left"}`;
}

/**
 * A head cell of a table that sorts: its heads are tapped, so they are
 * labels at 15px, not 12px meta, which is never tapped (tokens.md, BO-43);
 * one that does not sort beside them reads the same.
 */
export function labelHeadCellClass(align: "left" | "right" = "left"): string {
  return `whitespace-nowrap px-3 py-2.5 text-base font-semibold text-fg-muted ${align === "right" ? "text-right" : "text-left"}`;
}

/** A body row: 44px at least, a soft rule under it. A cell of two lines grows it. */
export const rowClass = "h-11 border-b border-line-soft last:border-b-0";

/** A body cell, in the middle of its row unless the row says `align-top`. */
export const cellClass = "px-3 py-1.5";

/** A number, an amount or a time: right-aligned (tokens.md). */
export const numericClass = "text-right tabular-nums";
