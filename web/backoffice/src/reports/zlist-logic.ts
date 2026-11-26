// The words beside the Z-report chosen in the list (Phase 19 Task 18c1, R2):
// its tips, pooled or not. Every figure is the server's.

import type { TipPoolResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";

/**
 * What the shift's tips came to and whether they are pooled; `at` says
 * when, on the venue's clock. Kept by whoever took them is recorded, not
 * pooled: nothing is shared (Phase 19 Task 18c2).
 */
export function tipsLine(pool: Pick<TipPoolResponse, "rule" | "pooled" | "total" | "pooled_at">, at: (iso: string) => string): string {
  if (pool.total.minor === 0) return "No tips were taken in this shift.";
  const kept = pool.rule === "kept";
  const total = kept ? `${formatMoney(pool.total)} in tips, each keeping their own` : `${formatMoney(pool.total)} in tips`;
  const done = kept ? "recorded" : "pooled";
  if (!pool.pooled) return `${total}, not ${done} yet.`;
  return pool.pooled_at ? `${total}, ${done} ${at(pool.pooled_at)}.` : `${total}, ${done}.`;
}

/** What the way to the shift's tips says: to pool or record them, or to see them where that is done or not done here. */
export function tipsAction(pool: Pick<TipPoolResponse, "rule" | "pooled">, away: boolean): string {
  const kept = pool.rule === "kept";
  if (pool.pooled) return kept ? "See the tips" : "See the pool";
  // From away tips are read, not pooled (ADR-308).
  if (away) return "See the tips";
  return kept ? "Record the tips" : "Pool the tips";
}

/** The most a correction's reason may hold: the server's MaxReasonLength (ADR-670). */
export const maxCorrectionReason = 500;

/** Why a correction cannot be issued with this reason yet, or null (EB-12, ADR-670). */
export function correctionProblem(reason: string): string | null {
  const said = reason.trim();
  if (said === "") return "Say why the report is corrected: it is kept with the correction.";
  if ([...said].length > maxCorrectionReason) return `Keep it to ${maxCorrectionReason} characters.`;
  return null;
}

/**
 * Whether a report may be corrected from the back office: by someone who
 * may close a shift, and only the shift's newest report, the one its
 * figures stand in (ADR-670); at the venue, since a correction prints and
 * the server takes none from away (ADR-672).
 */
export function canCorrect(permissions: readonly string[], z: { readonly replaced_by?: number }, away = false): boolean {
  return !away && permissions.includes("shift.manage") && (z.replaced_by ?? 0) === 0;
}

/** What a row of the list says of a correction or a report corrected since: "Corrects 11", "Replaced by 12". */
export function correctionNote(z: { readonly corrects?: number; readonly replaced_by?: number }): string | null {
  if ((z.replaced_by ?? 0) > 0) return `Replaced by ${z.replaced_by}`;
  if ((z.corrects ?? 0) > 0) return `Corrects ${z.corrects}`;
  return null;
}

const monthNames = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

/** One of a month's tax files: its path under /api/v1/exports, its name and what it is. */
export interface MonthFile {
  path: "tax-register" | "hsn-summary" | "b2c-summary";
  label: string;
  /** Its name inside a sentence: "tax register", "HSN summary". */
  inSentence: string;
  what: string;
}

/**
 * A month's tax files for this venue (ADR-672, ADR-680, ADR-681): the tax
 * register for every venue, and for one that files GSTR-1 the HSN summary
 * and the B2C summary, its Tables 12 and 7, offered only there rather than
 * refused after the click.
 */
export function monthFiles(gstr1: boolean): MonthFile[] {
  const register: MonthFile = { path: "tax-register", label: "Tax register", inSentence: "tax register", what: "Each invoice and credit note, by its rates." };
  if (!gstr1) return [register];
  return [
    register,
    {
      path: "hsn-summary",
      label: "HSN summary",
      inSentence: "HSN summary",
      what: "The month added up by HSN or SAC and rate, sales to registered buyers apart, as GSTR-1's Table 12 asks: for your accountant to enter.",
    },
    {
      path: "b2c-summary",
      label: "B2C summary",
      inSentence: "B2C summary",
      what: "Sales to buyers with no GSTIN, net of their credit notes, by place of supply and rate, as GSTR-1's Table 7 asks: for your accountant to enter.",
    },
  ];
}

/**
 * The months a month's tax register is offered for (EB-16, ADR-672): this
 * one, on the venue's calendar, and the n - 1 before it, newest first:
 * { value: "2026-11", label: "November 2026" }. today is "2026-11-26".
 */
export function recentMonths(today: string, n = 13): { value: string; label: string }[] {
  const [y, m] = today.split("-").map(Number) as [number, number];
  if (!Number.isInteger(y) || !Number.isInteger(m) || m < 1 || m > 12) return [];
  return Array.from({ length: n }, (_, i) => {
    const at = y * 12 + (m - 1) - i;
    const year = Math.floor(at / 12);
    const month = (at % 12) + 1;
    return { value: `${year}-${String(month).padStart(2, "0")}`, label: `${monthNames[month - 1]} ${year}` };
  });
}
