// The wizard's backup step (setup-wizard.md, ADR-557 point 2, ADR-559): the
// places on this computer a backup can go, said in an owner's words, and the
// one chosen tried with a write and a first copy. No React here. The server
// checks the folder again and tries it before it keeps it; the checks here
// only say sooner what it would refuse.

import { ApiError, type ApiClient } from "../../api";
import type { BackupPlace, BackupPlaceKind, BackupPlacesResponse, BackupResponse } from "../../api-types";
import { reasonText, writtenInFull } from "../../backup-words";
import { notAnswering } from "./setup-logic";

// The server tries a folder before it keeps it (15 seconds for one that does
// not answer, and 5 more to stop the old backup), and gives "back up now" 30:
// the client's usual ten would give up on both, as the back office's does not.
const SAVE_TIMEOUT_MS = 40_000;
const NOW_TIMEOUT_MS = 45_000;

/** What the step offers to pick, and the places on the data's own disk, said apart and not offered. */
export interface Offer {
  readonly choices: readonly BackupPlace[];
  readonly ownDisk: readonly BackupPlace[];
}

/**
 * The places as the step offers them, in the server's order (sticks first).
 * One on the disk mez's data is on is no copy of it: a backup there goes when
 * the disk does, and a tap must not set one the warnings then stop counting.
 */
export function offerOf(places: readonly BackupPlace[]): Offer {
  return { choices: places.filter((p) => !p.same_disk), ownDisk: places.filter((p) => p.same_disk) };
}

/** A drive's root as it is said: E: and not E:\, a path as it is. */
function rootWords(root: string): string {
  return /^[A-Za-z]:[\\/]$/.test(root) ? root.slice(0, 2) : root;
}

/**
 * A place by its name: Windows' label with its letter ("KINGSTON (E:)"), the
 * letter alone where it has none, and on Linux and a Mac, where the name is
 * the last part of where it is mounted, that name.
 */
export function placeName(p: BackupPlace): string {
  const name = p.name.trim();
  const root = rootWords(p.root);
  if (name === "") return root;
  return root.endsWith(name) ? name : `${name} (${root})`;
}

const kindWords: Readonly<Record<BackupPlaceKind, string>> = {
  removable: "USB stick or card",
  disk: "Another disk",
  network: "Network drive",
};

/** A size as Windows' Explorer says it, so the owner sees the number they know: 1,024 to a step. */
export function sizeWords(bytes: number): string {
  const units = ["KB", "MB", "GB", "TB"] as const;
  const shown = (size: number) => (size >= 100 || Number.isInteger(size) ? Math.round(size).toString() : size.toFixed(1));
  let size = bytes / 1024;
  let unit = 0;
  // A step up where the number shown would reach 1,024: 1,023.6 KB is 1.0 MB, not 1024 KB.
  while (Number(shown(size)) >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit += 1;
  }
  return `${shown(size)} ${units[unit]}`;
}

/** What a place is, how much room it has, and the folder the backup would go in. */
export function placeDetail(p: BackupPlace): string {
  const kind = kindWords[p.kind] ?? "A drive";
  // Room is said only where the drive said it: 0 of 0 is "would not say", not "full".
  const room = p.total_bytes > 0 ? `${sizeWords(p.free_bytes)} free of ${sizeWords(p.total_bytes)}` : null;
  return [kind, room, p.folder].filter((part): part is string => part !== null).join(" · ");
}

/**
 * A folder that has a mez backup in it already: another venue's, or this
 * computer's before it was set up again. Nothing at a destination is deleted
 * (ADR-276): a new backup there starts a run of its own beside the old.
 */
export function heldWords(p: BackupPlace): string | null {
  return p.holds_backup ? "This folder has a mez backup in it already. That one stays, and this venue's goes beside it." : null;
}

/** Why the data's own disk is not offered, naming each such place, or null where there is none. */
export function ownDiskWords(own: readonly BackupPlace[]): string | null {
  if (own.length === 0) return null;
  const names = own.map(placeName);
  const listed = names.length === 1 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1] ?? ""}`;
  const verb = names.length === 1 ? "is" : "are";
  return `Not offered: ${listed} ${verb} on the same disk as mez's data, so a backup there would go with it if the disk failed.`;
}

/** What is wrong with a folder typed, before it is sent, or null where the server is to judge it. */
export function folderProblem(typed: string): string | null {
  const folder = typed.trim();
  if (folder === "") return "Type the folder to back up to.";
  if (!writtenInFull(folder)) return "Write the folder in full, starting from the drive or the share: E:\\mez-backup, not mez-backup.";
  return null;
}

/** A path compared as the drive it is on compares it: Windows' without case, and with either slash. */
function comparable(path: string): string {
  const windows = /^([A-Za-z]:|\\\\|\/\/)/.test(path);
  const slashed = windows ? path.replace(/\\/g, "/").toLowerCase() : path;
  return slashed.endsWith("/") ? slashed : `${slashed}/`;
}

/**
 * The place on mez's own disk that a folder typed is on, if any: the place
 * mounted deepest over it, as the system finds a path's drive, so a stick
 * mounted inside a folder of the data's disk is the stick. Typed is the
 * owner's own choice, and it is warned and still tried; it is not refused.
 */
export function onOwnDisk(typed: string, places: readonly BackupPlace[]): BackupPlace | null {
  const folder = comparable(typed.trim());
  let deepest: BackupPlace | null = null;
  for (const p of places) {
    const root = comparable(p.root);
    if (folder.startsWith(root) && (deepest === null || root.length > comparable(deepest.root).length)) deepest = p;
  }
  return deepest?.same_disk === true ? deepest : null;
}

/** The warning under a folder typed on mez's own disk. */
export function ownDiskWarning(p: BackupPlace): string {
  return `${placeName(p)} is on the same disk as mez's data: a backup there goes with it if the disk fails. A USB stick or another disk is safer.`;
}

/** The example the folder field shows, in the way this computer writes a folder. */
export function exampleFolder(places: readonly BackupPlace[]): string {
  return places.some((p) => p.root.startsWith("/")) ? "/media/usb/mez-backup" : "E:\\mez-backup";
}

/** How far a try has got, for the words while it works. */
export type BackupStage = "trying" | "copying";

/**
 * What came of a try that kept the folder. Not keeping it is thrown, as the
 * server's ApiError: once it is kept, nothing the copy does is thrown, so the
 * step never loses that a folder is kept.
 */
export type BackedUp =
  /** Kept, and the first copy is there. */
  | { readonly kind: "copied"; readonly folder: string }
  /** Kept, and copying starts when mez next starts (a backup that was running cannot be swapped live). */
  | { readonly kind: "later"; readonly folder: string }
  /** Kept, and the first copy did not go: mez goes on trying, and says so. `why` is a sentence. */
  | { readonly kind: "not_copied"; readonly folder: string; readonly why: string };

/** Why the first copy did not go, as a sentence after "Kept, but the first copy did not go." */
function copyFailure(err: unknown): string {
  if (!(err instanceof ApiError)) return "Something went wrong.";
  switch (err.code) {
    case "backup_failed":
      return `The reason it was given: ${reasonText(err.message)}`;
    case "timeout":
      return "mez did not answer in time, and the copy may still be going.";
    case "network":
      return "mez did not answer. Check that it is still running on this computer.";
    default:
      return `The server refused: ${reasonText(err.message)}`;
  }
}

/**
 * Whether a save refused leaves the server as it was, for certain: it said
 * no before it kept anything. A save not answered (no answer in time, mez not
 * reached), or failing inside the server, may have gone through, and what the
 * server keeps is then not known here.
 */
export function refusedForCertain(err: unknown): boolean {
  // A 4xx is a refusal before anything was kept; a 5xx may have been anywhere along the way.
  return err instanceof ApiError && err.status !== null && err.status >= 400 && err.status < 500;
}

const noBucket = { bucket: "", path: "", region: "", endpoint: "", access_key_id: "", secret_access_key: "" };

/**
 * Keeps the folder (the server writes a note there first, and refuses one it
 * cannot write to) and makes the first copy. `kept` is the folder an earlier
 * try in this step kept already: trying again there only copies again.
 */
export async function backUp(api: ApiClient, folder: string, kept: string | null, onStage: (stage: BackupStage) => void): Promise<BackedUp> {
  if (kept !== folder) {
    onStage("trying");
    const saved = await api.put<BackupResponse>("/api/v1/settings/backup", { kind: "folder", folder, s3: noBucket }, { timeoutMs: SAVE_TIMEOUT_MS });
    if (saved.restart_needed) return { kind: "later", folder };
  }
  onStage("copying");
  try {
    await api.post<BackupResponse>("/api/v1/settings/backup/now", undefined, { timeoutMs: NOW_TIMEOUT_MS });
    return { kind: "copied", folder };
  } catch (err) {
    return { kind: "not_copied", folder, why: copyFailure(err) };
  }
}

/** A refusal, and whether it is the folder's: said under the field where it was typed. */
export interface StepProblem {
  readonly message: string;
  readonly folder: boolean;
}

/** Why the folder was not kept, or the copy not asked for, in words. */
export function backupError(err: unknown, host: string): StepProblem {
  if (!(err instanceof ApiError)) return { message: "Something went wrong. Try again.", folder: false };
  switch (err.code) {
    case "backup_unusable":
      return { message: `mez could not write there, so it was not kept. The reason it was given: ${reasonText(err.message)}`, folder: true };
    case "invalid_setting":
      return { message: err.message, folder: err.field === "folder" };
    case "timeout":
      // A save is the same however often it is sent: trying again is safe whether or not it went.
      return { message: "mez did not answer in time. Try again: if the folder was kept, trying again keeps it once more.", folder: false };
    case "network":
      return { message: notAnswering(host), folder: false };
    case "forbidden":
      return { message: "You are not allowed to set the backup. Skip this step: the owner sets it in the back office, under Settings.", folder: false };
    case "backup_unavailable":
      return { message: "This mez has no backup to set. Skip this step.", folder: false };
    default:
      return { message: `The server refused: ${err.message}`, folder: false };
  }
}

/** Why the places could not be listed. A folder can still be typed. */
export function placesError(err: unknown, host: string): string {
  if (err instanceof ApiError && err.unreachable) return notAnswering(host);
  const { message } = backupError(err, host);
  return `${message} A folder can still be typed below.`;
}

/** Lists the places a backup can go. The server gives each three seconds to answer. */
export async function findPlaces(api: ApiClient): Promise<readonly BackupPlace[]> {
  const found = await api.get<BackupPlacesResponse>("/api/v1/settings/backup/places");
  return found.places;
}

/**
 * What Skip means, said before it is taken (ADR-557 point 2): the sales
 * stay on this computer alone, the warnings carry it from here, and mez
 * Cloud, the next step, keeps a backup instead.
 */
export const skipWords =
  "Without a backup, the venue's sales, invoices, menu and settings are on this computer alone: if its disk fails, or it is stolen, they go with it. Until one is set, the back office says how many days of sales no backup holds. A mez Cloud account keeps one away from this computer: that is the next step.";

/** What the owner is told once the folder is kept, line by line. */
export function backedUpLines(done: BackedUp, place: BackupPlace | null): readonly string[] {
  if (done.kind === "later") return [`Kept. mez starts copying to ${done.folder} the next time it starts.`];
  if (done.kind === "not_copied") {
    return [`${done.folder} is kept, but the first copy did not go. ${done.why}`, "mez keeps trying while it runs, and the back office says how it is doing."];
  }
  const lines = [`The venue is copied to ${done.folder}, and each change is copied there as it is made.`];
  if (place?.kind === "removable") lines.push("Leave the stick in. While it is out nothing is copied, and the back office says so.");
  if (place?.kind === "network") lines.push("While that drive cannot be reached nothing is copied, and the back office says so.");
  lines.push("To change where it goes, the back office has it under Settings, Backup.");
  return lines;
}
