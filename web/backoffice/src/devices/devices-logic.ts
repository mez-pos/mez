// The Devices screen's logic (docs/design/screens/backoffice-devices.md): how a
// device is described, who is in service and who was, and how a refusal reads.
// No React in this file, so all of it is tested directly.

import type { DeviceKind, DeviceRecordResponse, PairingPlaceResponse } from "../../../shared/api-types";
import type { DeviceState } from "../../../shared/ui/status";
import { venueDate, venueTime } from "../../../shared/venue-clock";
import { agoText } from "../printers/printers-logic";
import { problemWith, type Problem } from "../settings/problem";

/** A device's kind in the words staff use, never the code. */
export const kindWords: Record<DeviceKind, string> = {
  terminal: "Terminal",
  kitchen: "Kitchen display",
  back_office: "Back office",
  guest: "Guest",
};

/** The kinds a device can be paired as: a guest is a phone, not a paired device. */
export const PAIRABLE: readonly { value: Exclude<DeviceKind, "guest">; label: string }[] = [
  { value: "terminal", label: kindWords.terminal },
  { value: "kitchen", label: kindWords.kitchen },
  { value: "back_office", label: kindWords.back_office },
];

/** The server's limit on a device's name (internal/auth/devices.go). */
export const MAX_DEVICE_NAME = 64;

const DAY_MS = 24 * 60 * 60 * 1000;

/** A date as people write it, "3 Oct 2026", on the venue's clock wherever the browser is (ADR-385). */
export function dateText(iso: string, timezone: string | null): string {
  return venueDate(iso, timezone);
}

/** When a device was last heard from, in words: "Seen 12 min ago", or that it never was. */
export function lastSeenText(d: Pick<DeviceRecordResponse, "last_seen_at">, now: Date, timezone: string | null): string {
  if (!d.last_seen_at) return "Not heard from since it was paired";
  // From a day on, the date: agoText would ask the locale for it.
  if (now.getTime() - Date.parse(d.last_seen_at) >= DAY_MS) return `Seen ${dateText(d.last_seen_at, timezone)}`;
  return `Seen ${agoText(d.last_seen_at, now, timezone)}`;
}

/**
 * Under a device's name where its card is narrow (ADR-485): when it was
 * paired and when last heard from, which a wide card gives two columns.
 */
export function heardText(d: Pick<DeviceRecordResponse, "paired_at" | "last_seen_at">, now: Date, timezone: string | null): string {
  return `Paired ${dateText(d.paired_at, timezone)} · ${lastSeenText(d, now, timezone)}`;
}

/** A device heard from, but not for a day: a till in a drawer, or one that is off. */
export function isStale(d: Pick<DeviceRecordResponse, "last_seen_at">, now: Date): boolean {
  return d.last_seen_at !== undefined && now.getTime() - Date.parse(d.last_seen_at) >= DAY_MS;
}

export const revokedText = (d: Pick<DeviceRecordResponse, "revoked_at">, timezone: string | null): string =>
  d.revoked_at ? `Revoked ${dateText(d.revoked_at, timezone)}` : "Revoked";

/** The devices in service, then the revoked ones, each in the order the server sent. */
export function split(devices: readonly DeviceRecordResponse[]): { inService: DeviceRecordResponse[]; revoked: DeviceRecordResponse[] } {
  return {
    inService: devices.filter((d) => !d.revoked_at),
    revoked: devices.filter((d) => d.revoked_at),
  };
}

/** The list as the table shows it: the devices in service, then the revoked. */
export function listed(devices: readonly DeviceRecordResponse[]): DeviceRecordResponse[] {
  const { inService, revoked } = split(devices);
  return [...inService, ...revoked];
}

const MINUTE_MS = 60 * 1000;

/** Whole minutes left of the lock twenty wrong PINs on it set, rounded up; 0 when there is none, or it has passed (ADR-610). */
export function deviceLockMinutes(d: Pick<DeviceRecordResponse, "locked_until">, now: Date): number {
  if (!d.locked_until) return 0;
  const ms = Date.parse(d.locked_until) - now.getTime();
  return ms > 0 ? Math.ceil(ms / MINUTE_MS) : 0;
}

/** Under a locked device's chip: why, and how long is left. Null for one not locked. */
export function deviceLockNote(d: Pick<DeviceRecordResponse, "locked_until">, now: Date): string | null {
  const left = deviceLockMinutes(d, now);
  return left > 0 ? `Too many wrong PINs, ${left} min left` : null;
}

/** What Unlock does, in its confirm, or that the lock has run out while it was open. */
export function deviceUnlockWords(d: Pick<DeviceRecordResponse, "locked_until">, now: Date): string {
  const left = deviceLockMinutes(d, now);
  if (left === 0) return "Its lock has run out: anyone can sign in on it now.";
  return `PINs were typed wrong on it too many times, so nobody can sign in on it for another ${left} min. Unlocked, anyone can sign in on it now. If it was not your staff typing, someone was guessing: see who is at it.`;
}

/** Where a device stands, for its chip: revoked, locked by wrong PINs, quiet for a day, or in service. */
export function stateOf(d: Pick<DeviceRecordResponse, "last_seen_at" | "revoked_at" | "locked_until">, now: Date): DeviceState {
  if (d.revoked_at) return "revoked";
  if (deviceLockMinutes(d, now) > 0) return "locked";
  return isStale(d, now) ? "quiet" : "in_service";
}

/** The line under the title: "4 in service", with how many are locked, quiet and revoked when any are. */
export function devicesSummary(devices: readonly Pick<DeviceRecordResponse, "last_seen_at" | "revoked_at" | "locked_until">[], now: Date): string {
  const count = (state: DeviceState) => devices.filter((d) => stateOf(d, now) === state).length;
  const quiet = count("quiet");
  const locked = count("locked");
  const revoked = count("revoked");
  return [
    `${count("in_service") + quiet + locked} in service`,
    ...(locked > 0 ? [`${locked} locked`] : []),
    ...(quiet > 0 ? [`${quiet} quiet for a day or more`] : []),
    ...(revoked > 0 ? [`${revoked} revoked`] : []),
  ].join(", ");
}

/** "runs out in 7 min", "runs out in under a minute", or that it has run out. */
export function runsOutText(expiresAt: string, now: Date): string {
  const ms = Date.parse(expiresAt) - now.getTime();
  if (ms <= 0) return "has run out";
  const minutes = Math.ceil(ms / 60000);
  return ms < 60000 ? "runs out in under a minute" : `runs out in ${minutes} min`;
}

/**
 * Where the new device opens mez, from what came with its code (ADR-367).
 * `main` are the real adapters' addresses, shown large with their QR codes:
 * which network a tablet is on is not something the server can know, so each
 * is as likely as the next. `others` are virtual adapters' (a virtual
 * machine's, a VPN's), which a tablet is unlikely to be on, shown small. With
 * no real adapter the virtual ones are all there is.
 */
export function pairingPlaces(open: readonly PairingPlaceResponse[] | undefined): {
  main: readonly PairingPlaceResponse[];
  others: readonly PairingPlaceResponse[];
} {
  const all = open ?? [];
  const real = all.filter((p) => !p.virtual);
  return real.length > 0 ? { main: real, others: all.filter((p) => p.virtual) } : { main: all, others: [] };
}

/** The kinds of device that are tablets, which the mez app runs on (ADR-421). */
const TABLET_KINDS: readonly DeviceKind[] = ["terminal", "kitchen"];

/**
 * What the pairing modal says of the mez app for Android tablets, which the
 * PC carries when it was built with it (ADR-421): `offered`, its QR beside
 * each address's pairing QR; `typed`, its address in words, when the
 * computer's address is not known or no QR was drawn; `not_built`, that this
 * build has no app, so a tablet pairs in its browser; `none` for a back
 * office, which is a browser.
 */
export type AppOffer = "offered" | "typed" | "not_built" | "none";

export function appOffer(kind: DeviceKind, appVersion: string | undefined, main: readonly PairingPlaceResponse[]): AppOffer {
  if (!TABLET_KINDS.includes(kind)) return "none";
  if (!appVersion) return "not_built";
  return main.some((p) => p.app_url && p.app_svg) ? "offered" : "typed";
}

/**
 * What goes on the end of this computer's address for a new device to open
 * mez, when mez could not tell the address (BO-37): the port the server
 * listens on, or, as a last resort where it did not say, the one this page
 * was opened on. A device types the address with no scheme, so a browser
 * opens it over http: only 80 goes unwritten, "" then.
 */
export function portToType(serverPort: string | undefined, pagePort: string): string {
  const port = serverPort || pagePort || "80";
  return port === "80" ? "" : `:${port}`;
}

/** The address without its scheme, as a person types it into a browser's bar. */
export function typedAddress(url: string): string {
  return url.replace(/^https?:\/\//, "");
}

/** A time of day on the venue's clock, "5:42 PM": when a code stops working, when a report went. */
export function timeText(iso: string, timezone: string | null): string {
  return venueTime(iso, timezone);
}

export type PairField = "name" | "kind";
const pairFields: readonly PairField[] = ["name", "kind"];

export const pairProblemOf = (err: unknown): Problem<PairField> => problemWith(err, pairFields);

/** What can be refused in a name before asking: none given, or too long. */
export function nameProblem(name: string): Problem<"name"> | null {
  const n = name.trim();
  if (n === "" || [...n].length > MAX_DEVICE_NAME) {
    return { field: "name", message: `A name of 1 to ${MAX_DEVICE_NAME} characters is needed.` };
  }
  return null;
}

/** A failed request as words, for the line under a card's heading. */
export const actionProblemOf = (err: unknown): string => problemWith(err, []).message;

/** The toast after a waiting code is cancelled (EB-18, Phase 20 Task 49d, ADR-677). */
export function cancelledText(name: string): string {
  return `Cancelled the code for ${name}: it pairs nothing now.`;
}

/**
 * What a device is, under its name. The one mez Cloud signs the owner in on
 * (ADR-323) is a back office nobody holds, and saying "Back office" of it
 * would send an owner looking for a laptop.
 */
export function kindText(d: Pick<DeviceRecordResponse, "kind" | "cloud">): string {
  return d.cloud ? "Your mez Cloud account's way in. Nobody holds it" : kindWords[d.kind];
}

/** What a row's menu can offer, in the order shown. */
export type DeviceAction = "unlock" | "rename" | "revoke";

/**
 * A row's menu: none for a revoked device. Unlock first while wrong PINs
 * hold it locked (ADR-610), and never from away: a guesser outside the room
 * is what the lock is against, and the server refuses it there. No Revoke
 * on the device in use; no Rename from away (ADR-308), and none for mez
 * Cloud's, which is known by its name on this screen and in the guide.
 * None at all on a mirror, which changes nothing (ADR-330).
 */
export function deviceActions(
  d: Pick<DeviceRecordResponse, "revoked_at" | "this" | "cloud" | "locked_until">,
  away: boolean,
  now: Date,
  mirror = false,
): DeviceAction[] {
  if (d.revoked_at || mirror) return [];
  return [
    ...(!away && deviceLockMinutes(d, now) > 0 ? (["unlock"] as const) : []),
    ...(away || d.cloud ? [] : (["rename"] as const)),
    ...(d.this ? [] : (["revoke"] as const)),
  ];
}

/** What revoking a device does, said before it is done, and the word on the button. */
export function revokeWords(d: Pick<DeviceRecordResponse, "cloud">): { body: string; confirm: string } {
  return d.cloud
    ? {
        body: "The back office can no longer be opened from your mez Cloud account, and anyone signed in that way is signed out at once. Guests' orders and the backup carry on. Pairing to mez Cloud again, here at the venue, turns it back on.",
        confirm: "Shut mez Cloud's sign-in",
      }
    : {
        body: "It stops working at once and shows the pairing screen. Orders it took stay as they are. To use it again it needs a new code.",
        confirm: "Revoke device",
      };
}

/** What is said once a device has been revoked. */
export function revokedToast(d: Pick<DeviceRecordResponse, "name" | "cloud">): string {
  return d.cloud ? "mez Cloud's sign-in is shut." : `${d.name} revoked.`;
}
