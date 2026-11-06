// Colour and a word, always (tokens.md). Takes a status from one of the
// vocabularies in status.ts, never free text. 8px corners and the word in
// the meta caps: a chip is read, never tapped.

import { chipSpec, type ChipStatus, type ChipTone } from "./status";
import { cx } from "./cx";

const tones: Record<ChipTone, string> = {
  neutral: "bg-chip-neutral-bg border-chip-neutral-border text-chip-neutral-fg",
  success: "bg-chip-success-bg border-chip-success-border text-chip-success-fg",
  warning: "bg-chip-warning-bg border-chip-warning-border text-chip-warning-fg",
  danger: "bg-chip-danger-bg border-chip-danger-border text-chip-danger-fg",
  info: "bg-chip-info-bg border-chip-info-border text-chip-info-fg",
  // An outline in ink: a table with an order on it (ADR-440). Ink fills only what is chosen.
  ink: "bg-raised border-fg text-fg",
};

// A solid fill, for the one state that must never read as its tint's neighbour:
// a table paid in full beside a free one (TBS-24).
const solidTones: Partial<Record<ChipTone, string>> = {
  success: "bg-success border-success text-success-fg",
};

// The chip's padding, chosen and never added beside it (`cx` joins, it does
// not merge). `row` fits under a name in a 44px row of the back office.
const sizes = { md: "px-2 py-1", row: "px-1.5 py-0" } as const;

const shape = "inline-flex items-center gap-1.5 whitespace-nowrap rounded-tight border text-meta font-semibold uppercase";

/**
 * A chip's look in a tone, for a word that is not a status of status.ts (the
 * backup's state, whose words are its own). Put a dot before the word, as
 * StatusChip does: a colour is never alone.
 */
export function chipClass(tone: ChipTone, size: keyof typeof sizes = "md"): string {
  return cx(shape, sizes[size], tones[tone]);
}

export interface StatusChipProps {
  status: ChipStatus;
  size?: keyof typeof sizes;
  className?: string;
}

export function StatusChip({ status, size = "md", className }: StatusChipProps) {
  const { tone, word, struck, solid } = chipSpec(status);
  return (
    <span className={cx(shape, sizes[size], (solid && solidTones[tone]) || tones[tone], className)}>
      <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
      <span className={struck ? "line-through" : undefined}>{word}</span>
    </span>
  );
}
