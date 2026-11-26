// What is said of a backup the same way wherever one is set or warned of:
// the back office's Settings (backoffice-settings.md, "Backup"), the wizard's
// step (setup-wizard.md, ADR-559), and what no backup holds, on the
// dashboard and the sidebar (ADR-557 point 3, ADR-560). No React here.

import type { BackupCause, BackupRiskResponse } from "./api-types";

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

// Why a backup is failing, in words someone at the venue can act on
// (ADR-660). The server names the cause in a word; these are the words for
// it, the same wherever it is said. A cause mez cannot name ("other", or
// one from a newer server than this screen) has none: the destination's own
// words are then all there is, and nothing is guessed.

const causeShorts: Readonly<Partial<Record<BackupCause, string>>> = {
  gone: "Its folder is not there: is its drive plugged in?",
  denied: "mez is not allowed to write to its folder.",
  full: "Its drive is full.",
  unreached: "Its destination is not answering.",
  key_refused: "The storage service refused the key.",
  bucket_gone: "The storage service says its bucket is not there.",
  lost: "The destination no longer holds what it was sent, and mez is sending everything again.",
  photos: "The sales are in it. The menu's photos are not.",
  quiet: "Nothing has reached it for longer than it should.",
};

const causeAdvices: Readonly<Partial<Record<BackupCause, string>>> = {
  gone: "The backup's folder is not there. Is its drive plugged in, or the computer sharing it switched on? Then mez carries on by itself within a few minutes, or at once with Back up now.",
  denied:
    "mez is not allowed to write to the backup's folder. Check who may write to it and that its drive is not write-protected, or choose another folder below.",
  full: "The backup's drive is full. Make room on it, or choose another below.",
  unreached:
    "The backup's destination did not answer. Check this computer's internet connection: mez carries on by itself within a few minutes of it being back, or at once with Back up now.",
  key_refused: "The storage service refused the key. Check the access key and its secret below, and that the key may read and write this bucket.",
  bucket_gone: "The storage service says the bucket is not there. Check its name below, or make the bucket again.",
  lost: "The destination no longer holds what mez sent it: another drive stands in its place, or its files were removed. mez is sending everything again. If this still shows in a few minutes, press Back up now.",
  photos: "The sales are backed up. The menu's photos are not: what mez was told is below.",
  quiet: "Nothing has reached the destination for longer than it should, and mez was told nothing of why. Press Back up now, and see what it says.",
};

/** A cause as one short sentence, for a line that says other things too; null where mez cannot name it. */
export function causeShort(cause: BackupCause | undefined): string | null {
  return (cause && causeShorts[cause]) ?? null;
}

/** What to do about a failing backup, for whoever may change its settings; null where mez cannot name the cause. */
export function causeAdvice(cause: BackupCause | undefined): string | null {
  return (cause && causeAdvices[cause]) ?? null;
}

/**
 * What whoever closes the day can do about it themselves, before telling
 * the owner: plug a drive back in, or nothing. A cashier may not read the
 * backup's settings, so nothing here sends them there.
 */
export function causeAtClose(cause: BackupCause | undefined): string {
  switch (cause) {
    case "gone":
      return "Its drive is not there: if it is a stick or a disk that was unplugged, plug it back in. Tell the owner either way.";
    case "full":
      return "Its drive is full. Tell the owner.";
    case "unreached":
      return "Its destination is not answering: if this computer's internet is down, it carries on when that is back. Tell the owner.";
    default:
      return "Tell the owner: the back office says why.";
  }
}
