// What is said of a backup the same way wherever one is set: the back
// office's Settings (backoffice-settings.md, "Backup") and the wizard's step
// (setup-wizard.md, ADR-559). No React here.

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
