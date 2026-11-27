// What the back office says of a restore (Phase 20 Task 42a2b, ADR-690):
// the venue was brought back from its backup, from when, which numbers
// may be on paper only, and the series it numbers in now. Said until
// someone who may change the settings has read it. No React in this file.

import type { RestoreResponse, RestoredSeriesResponse } from "../../../shared/api-types";

/** The restores nobody has read yet, the latest first, as the server lists them. */
export function unreadRestores(restores: readonly RestoreResponse[] | undefined): RestoreResponse[] {
  return (restores ?? []).filter((r) => !r.read_at);
}

/**
 * Which numbers of one kind may be on paper only, from where the server
 * says they begin: "bills from SLC/26-27/000061", and in a financial year
 * begun since the backup's last number, "bills after SLC/26-27/000060 or
 * from SLC/27-28/000001". A server that did not say: after the last in the
 * backup, or any of a series that had issued none.
 */
function onPaper(s: RestoredSeriesResponse, one: string, many: string): string {
  if (s.lost_from) return s.lost_earlier ? `${many} after ${s.lost_earlier} or from ${s.lost_from}` : `${many} from ${s.lost_from}`;
  return s.last_no ? `${many} after ${s.last_no}` : `any ${one} under ${s.closed_prefix}`;
}

/** "Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004": what may be on paper only, as a sentence's start. */
export function paperText(r: Pick<RestoreResponse, "invoices" | "credits">): string {
  const text = `${onPaper(r.invoices, "bill", "bills")} and ${onPaper(r.credits, "credit note", "credit notes")}`;
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** "SLC or CN", "SLC": the prefixes the restore closed, for "not back to". */
function closedPrefixes(r: Pick<RestoreResponse, "invoices" | "credits">): string {
  const a = r.invoices.closed_prefix;
  const b = r.credits.closed_prefix;
  return a.toUpperCase() === b.toUpperCase() ? a : `${a} or ${b}`;
}

/** The Needs attention row's line: what may be on paper, whose it is, and where the rest is said. */
export function restoreNeedLine(r: Pick<RestoreResponse, "invoices" | "credits">): string {
  return `${paperText(r)} may exist on paper only: give them to your accountant. Tax and numbering says more.`;
}

/** The notice on Tax and numbering, in full. */
export interface RestoreNotice {
  /** "Restored from the backup on 20 Nov 2026, 5:30 PM". */
  readonly title: string;
  /** Each a paragraph: what is not in mez, the numbers now, and the format where it was reset. */
  readonly lines: readonly string[];
}

/**
 * The notice for one restore. `when` writes an instant in the venue's words,
 * "20 Nov 2026, 5:30 PM", and `date` its day, "1 Apr 2027". Said as what the
 * restore did, so it stays true however long it waits to be read.
 */
export function restoreNotice(r: RestoreResponse, when: (iso: string) => string, date: (iso: string) => string): RestoreNotice {
  const written = r.backup_written_at
    ? `The backup was last written at ${when(r.backup_written_at)}: anything sold after that is not in mez.`
    : "Anything sold after the backup was last written is not in mez.";
  const lines = [
    `${written} ${paperText(r)} may exist on paper only. They keep their numbers, and are in no report or tax file here: give the paper copies to your accountant.`,
    `So that no number is issued twice, the restore started new series: invoices under ${r.invoices.prefix} and credit notes under ${r.credits.prefix}. ` +
      `You can change these prefixes below, best before the first sale, but not back to ${closedPrefixes(r)} before ${date(r.open_again)}: their next numbers may be on paper.`,
  ];
  if (r.template_reset) {
    lines.push(`The restore set the number format to ${r.template}: the one before could not tell new numbers from those on paper.`);
  }
  return { title: `Restored from the backup on ${when(r.restored_at)}`, lines };
}
