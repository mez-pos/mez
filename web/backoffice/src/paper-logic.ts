// A printer's line (Phase 19 Task 15b2, ADR-458): the paper it takes and how
// many characters a line holds, the three a cafe's printers print. The
// printers form chooses one for a printer and the receipt preview lays its
// sample out at one, from this one list, so the two never disagree. No
// React in this file.

/** One of the three lines, as a form's choice names it. */
export type PaperKey = "80-48" | "80-42" | "58-32";

export interface Paper {
  key: PaperKey;
  /** What the server calls the paper, paper_mm. */
  mm: 80 | 58;
  /** What it calls the line, columns: the characters it holds. */
  columns: 48 | 42 | 32;
  label: string;
}

const P80: Paper = { key: "80-48", mm: 80, columns: 48, label: "80mm, 48 characters" };
const P80x42: Paper = { key: "80-42", mm: 80, columns: 42, label: "80mm, 42 characters" };
const P58: Paper = { key: "58-32", mm: 58, columns: 32, label: "58mm, 32 characters" };

export const PAPERS: readonly Paper[] = [P80, P80x42, P58];

/** The usual line: 80mm at 48, as every printer was before it could be chosen. */
export const DEFAULT_PAPER: Paper = P80;

/** The line a printer is set to, from what the server holds; anything else reads as its paper's usual. */
export function paperOf(mm: number, columns: number | undefined): Paper {
  if (mm === 58) return P58;
  return columns === 42 ? P80x42 : P80;
}

/** The line a choice names; an unknown key is the usual. */
export function paperByKey(key: string): Paper {
  return PAPERS.find((p) => p.key === key) ?? DEFAULT_PAPER;
}

/** A printer's line in a table cell: "80mm, 42 characters". */
export const paperText = (mm: number, columns: number | undefined): string => paperOf(mm, columns).label;
