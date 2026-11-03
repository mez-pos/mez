// A table's state in colour (D05, T01): for the waiter's cards the border, the
// soft fill, the dot, the ink of the word and a wash under the whole card; for
// the floor's tiles (T12, Phase 19 Task 11a) the look tokens.md's "Tables'
// six states" draws. The word always goes with it (tokens.md).

import type { TableStatus } from "../../../shared/api-types";
import type { ChipTone } from "../../../shared/ui";

export interface TableTone {
  readonly border: string;
  readonly fill: string;
  readonly dot: string;
  readonly ink: string;
  readonly wash: string;
}

// Written out, not built from the tone's name: Tailwind only makes the classes
// it can read whole in the source.
const tones: Readonly<Record<ChipTone, TableTone>> = {
  neutral: {
    border: "border-chip-neutral-border",
    fill: "bg-chip-neutral-bg",
    dot: "bg-chip-neutral-fg",
    ink: "text-chip-neutral-fg",
    wash: "bg-chip-neutral-bg/40",
  },
  success: {
    border: "border-chip-success-border",
    fill: "bg-chip-success-bg",
    dot: "bg-chip-success-fg",
    ink: "text-chip-success-fg",
    wash: "bg-chip-success-bg/40",
  },
  warning: {
    border: "border-chip-warning-border",
    fill: "bg-chip-warning-bg",
    dot: "bg-chip-warning-fg",
    ink: "text-chip-warning-fg",
    wash: "bg-chip-warning-bg/40",
  },
  danger: {
    border: "border-chip-danger-border",
    fill: "bg-chip-danger-bg",
    dot: "bg-chip-danger-fg",
    ink: "text-chip-danger-fg",
    wash: "bg-chip-danger-bg/40",
  },
  info: { border: "border-chip-info-border", fill: "bg-chip-info-bg", dot: "bg-chip-info-fg", ink: "text-chip-info-fg", wash: "bg-chip-info-bg/40" },
  // A table with an order on it: an ink outline, never a solid black tile (tokens.md, ADR-440).
  ink: { border: "border-fg", fill: "bg-raised", dot: "bg-fg", ink: "text-fg", wash: "bg-raised" },
};

/** The same classes by tone, for a screen that groups the states its own way (T01). */
export function toneClasses(tone: ChipTone): TableTone {
  return tones[tone];
}

/**
 * How a tile on the floor is drawn in its state (T12, ADR-440): its fill and
 * edge, the band its name sits on, the ink of its state's word and of its
 * small print, and the swatch that stands for it in the counts and the bars:
 * the tile's colours, but for Ordered, whose swatch is solid ink, since at
 * 14px an ink outline on white is hard to tell from Free's edge.
 * Free, Seated, Paying and To clear are their tints; Ordered is an ink
 * outline with an ink head band, never a solid black tile, which reads as
 * closed from across the room; Paid is a solid green with light text, never
 * the green of Free (TBS-24).
 */
export interface TableLook {
  readonly tile: string;
  /** The band the table's name sits on: Ordered's ink head. */
  readonly head: string;
  readonly word: string;
  readonly meta: string;
  readonly swatch: string;
}

const looks: Readonly<Record<TableStatus | "paid", TableLook>> = {
  free: {
    tile: "border-success/35 bg-chip-success-bg",
    head: "",
    word: "text-chip-success-fg",
    meta: "text-fg-2",
    swatch: "border-success/50 bg-chip-success-bg",
  },
  seated: {
    tile: "border-info/40 bg-chip-info-bg",
    head: "",
    word: "text-chip-info-fg",
    meta: "text-fg-2",
    swatch: "border-info/60 bg-chip-info-bg",
  },
  ordered: {
    tile: "border-fg bg-raised",
    head: "bg-fg text-raised",
    word: "text-fg",
    meta: "text-fg-2",
    swatch: "border-fg bg-fg",
  },
  settling: {
    tile: "border-highlight bg-chip-warning-bg",
    head: "",
    word: "text-chip-warning-fg",
    meta: "text-chip-warning-fg",
    swatch: "border-highlight bg-chip-warning-bg",
  },
  dirty: {
    tile: "border-line-strong bg-chip-neutral-bg",
    head: "",
    word: "text-chip-neutral-fg",
    meta: "text-fg-2",
    swatch: "border-line-strong bg-chip-neutral-bg",
  },
  paid: {
    tile: "border-success bg-success text-success-fg",
    head: "",
    word: "text-success-fg",
    meta: "text-success-fg",
    swatch: "border-success bg-success",
  },
};

/** A tile's look: a settling table with nothing owed is Paid (ADR-383). */
export function tableLook(status: TableStatus, paid = false): TableLook {
  return looks[paid && status === "settling" ? "paid" : status];
}
