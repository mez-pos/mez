// A toggle or tab: the chosen one is filled in ink (tokens.md: the chosen
// item in a list or a segmented control). For filters and view switches; an
// option inside a form is a card with a radio's dot instead. One for every
// app (TECH-23, ADR-406): the till's area tabs and a waiter's table pills
// were copies. The name is the first language's; the shape is a button's.

import { cx } from "./cx";
import { focusButton } from "./focus";

const base = `flex items-center gap-2 rounded-button border text-base ${focusButton}`;

const sizes = {
  /** 32px, inside a back office row of 44 (Phase 19 Task 18c1). */
  sm: "min-h-8 px-3",
  /** 40px, the back office's. */
  md: "min-h-10 px-4",
  /** 48px, the touch floor: the till's. */
  tap: "min-h-tap px-5",
} as const;

export interface PillOptions {
  size?: keyof typeof sizes;
}

export function pillClass(on: boolean, { size = "md" }: PillOptions = {}): string {
  return cx(base, sizes[size], on ? "border-accent bg-accent font-semibold text-accent-fg" : "border-line-strong bg-raised text-fg hover:bg-raised-high");
}
