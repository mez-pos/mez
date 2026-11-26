// The backup, named once at the close of day (terminal-close.md, ADR-557
// point 4, ADR-561): to whoever closes, while it is off or failing, in words
// a cashier can act on. A cashier cannot set a backup, and may not read its
// settings; what they can do is tell the owner, so that is what it asks. No
// React here.

import type { BackupRiskResponse } from "../../../shared/api-types";
import { atRisk, causeAtClose, invoiceCount, salesDays, type AtRisk } from "../../../shared/backup-words";

export interface CloseBackupWords {
  readonly title: string;
  readonly line: string;
}

/** "6 days of sales and their 126 invoices are", "1 day of sales is": the counts and their verb. */
function heldNowhere(r: AtRisk): string {
  if (r.invoices > 0) return `${salesDays(r.days)} and their ${invoiceCount(r.invoices)} are`;
  return `${salesDays(r.days)} ${r.days === 1 ? "is" : "are"}`;
}

/**
 * What the close says of the backup, or null where there is nothing to say:
 * a backup that is well or starting, or an answer not read (the close does
 * not wait on it, and a cashier is not told of a read that failed).
 */
export function closeBackupWords(risk: BackupRiskResponse | undefined): CloseBackupWords | null {
  if (risk === undefined) return null;
  const counted = atRisk(risk);
  if (risk.state === "off") {
    return {
      title: "Nothing is backed up",
      line: counted
        ? `${heldNowhere(counted)} on this computer alone. Tell the owner: a backup is set in the back office, under Settings.`
        : "The venue's sales are on this computer alone. Tell the owner: a backup is set in the back office, under Settings.",
    };
  }
  if (risk.state === "failing") {
    return {
      title: "The backup is not working",
      // What they can do themselves, where mez can name the cause (ADR-660): a stick plugged back in mends it.
      line: counted ? `${heldNowhere(counted)} not in it. ${causeAtClose(risk.cause)}` : causeAtClose(risk.cause),
    };
  }
  return null;
}
