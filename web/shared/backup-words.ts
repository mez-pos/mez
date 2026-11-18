// What is said of a backup the same way wherever one is set or warned of:
// the back office's Settings (backoffice-settings.md, "Backup"), the wizard's
// step (setup-wizard.md, ADR-559), and what no backup holds, on the
// dashboard and the sidebar (ADR-557 point 3, ADR-560). No React here.

import type { BackupRiskResponse } from "./api-types";

/** What no backup holds, as the server counts it (ADR-557 point 5): trading days with sales, and invoices. */
export interface AtRisk {
  readonly days: number;
  readonly invoices: number;
  /**
   * When a backup last had everything, as far as the server counts it, or
   * null where none it can still reach does: a destination that lost what it
   * had is no copy, whatever its status last said (ADR-557 point 5).
   */
  readonly since: string | null;
}

/**
 * The counts from the server's answer, or null where there is none to say: a
 * backup that is well holds everything, and a venue that has not traded has
 * no sales to lose. An answer not yet read is null too: the words fall back
 * to what they said before they could count.
 */
export function atRisk(r: Pick<BackupRiskResponse, "state" | "days_at_risk" | "invoices_at_risk" | "last_whole_at"> | undefined): AtRisk | null {
  // A count that is not a number (a field missing from an older server) is no count.
  if (r === undefined || r.state === "ok" || !Number.isFinite(r.days_at_risk) || r.days_at_risk <= 0) return null;
  const invoices = Number.isFinite(r.invoices_at_risk) ? Math.max(0, r.invoices_at_risk) : 0;
  return { days: r.days_at_risk, invoices, since: r.last_whole_at ?? null };
}

/** A count with its thousands marked, "1,212", as the money beside it has them. */
function counted(n: number): string {
  return n.toLocaleString("en");
}

/** "1 day of sales", "4 days of sales". */
export function salesDays(days: number): string {
  return `${counted(days)} ${days === 1 ? "day" : "days"} of sales`;
}

/** "1 invoice", "1,212 invoices". */
export function invoiceCount(invoices: number): string {
  return `${counted(invoices)} ${invoices === 1 ? "invoice" : "invoices"}`;
}

/**
 * As short as the sidebar's one line has room for, beside its ?: the days
 * alone, "4 days at risk" (ADR-560). With the invoices it was cut at every
 * width, and on two lines the sidebar scrolled at 1366x768; the dashboard
 * says the invoices.
 */
export function atRiskShort(r: AtRisk): string {
  return `${counted(r.days)} ${r.days === 1 ? "day" : "days"} at risk`;
}

/** A full path as Windows or anything else writes one: a drive, a share, or a leading slash. */
const FULL_PATH = /^([A-Za-z]:[\\/]|\\\\[^\\/]+[\\/][^\\/]+|\/)/;

/** Whether a folder is written in full, from its drive, its share or the top: the server takes no other. */
export function writtenInFull(folder: string): boolean {
  return FULL_PATH.test(folder);
}

/**
 * A reason as the destination or the system gave it. It is quoted, not
 * rewritten: "mkdir E:\\backups: ..." with a capital M is nobody's sentence,
 * and the words are what someone helping will search for. Only the server's
 * own prefix is taken off, and a full stop put on.
 */
export function reasonText(reason: string): string {
  const text = reason.trim().replace(/^backup: (backing up now: )?/, "");
  if (text === "") return "none.";
  return /[.!?)]$/.test(text) ? text : `${text}.`;
}
