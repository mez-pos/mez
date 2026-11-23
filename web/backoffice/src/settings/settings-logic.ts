// The venue settings screen's logic (docs/design/screens/backoffice-settings.md):
// which sections there are, the venue details form and its checks, and how a
// refusal reads. No React here, so all of it is tested directly.

import type { Permission, SettingsVenueResponse, VenueDetailsRequest } from "../../../shared/api-types";
import { canOpen, section } from "../shell/nav-logic";
import { addressProblem, cleanAddress, cleanEmail, cleanPhone, emailProblem, phoneProblem } from "../../../shared/venue-contact";
import { problemWith, type Problem as FieldProblem } from "./problem";

export type SettingsSectionId = "venue" | "tax" | "shifts" | "backup";

export interface SettingsSection {
  readonly id: SettingsSectionId;
  readonly label: string;
  readonly path: string;
  /** False until its task lands: shown as Soon, not a link. */
  readonly built: boolean;
}

/** The sections, in the order the rail shows them. */
export const SETTINGS_SECTIONS: readonly SettingsSection[] = [
  { id: "venue", label: "Venue", path: "/settings/venue", built: true },
  { id: "tax", label: "Tax and numbering", path: "/settings/tax", built: true },
  { id: "shifts", label: "Shifts, tips and receipt", path: "/settings/shifts", built: true },
  { id: "backup", label: "Backup", path: "/settings/backup", built: true },
];

export interface RelatedScreen {
  readonly id: "printers" | "devices" | "floor";
  readonly label: string;
  readonly path: string;
}

/**
 * The settings that are screens of their own, as the rail names them. The
 * design's rail lists "Printers & devices" and "Tables & QR codes" as
 * sections; here they are built screens, so the rail links out to them.
 * Where each goes and who may open it is the navigation's own (nav-logic.ts),
 * so the rail and the route's gate cannot disagree.
 */
const RELATED: readonly { id: RelatedScreen["id"]; label: string }[] = [
  { id: "printers", label: "Printers" },
  { id: "devices", label: "Devices" },
  { id: "floor", label: "Floor plan" },
];

/** The related screens this staff member may open. */
export function relatedScreens(held: readonly Permission[]): RelatedScreen[] {
  return RELATED.filter((r) => canOpen(section(r.id), held)).map((r) => ({ ...r, path: section(r.id).path }));
}

/** Where `/settings` and a path that is no section go. */
export const DEFAULT_SECTION = SETTINGS_SECTIONS[0]!;

/** The built section a path names, or null: an unbuilt one is not somewhere to be. */
export function builtSectionFor(path: string): SettingsSection | null {
  return SETTINGS_SECTIONS.find((s) => s.built && s.path === path) ?? null;
}

// The server's limits (internal/service/settings): a name is a label on a
// receipt, not prose. Checked here as well so the refusal is instant; the
// server checks again and its words win.
export const MAX_NAME = 60;
export const MAX_LEGAL_NAME = 120;

/** An FSSAI licence number's length (Phase 19 Task 15a), as the server holds it. */
export const FSSAI_DIGITS = 14;

/** A licence number as the server takes it: 14 ASCII digits, the licence's spaces taken out. */
const FSSAI_PATTERN = new RegExp(`^[0-9]{${FSSAI_DIGITS}}$`);

/** What the owner is told of a licence number that will not do: the server's words. */
export const FSSAI_WORDS = "An FSSAI licence number is 14 digits, as the licence prints it.";

/** The venue details as typed. */
export interface VenueForm {
  name: string;
  legalName: string;
  timezone: string;
  /** The FSSAI licence number, as typed: the certificate groups it with spaces. */
  fssai: string;
  /** Where the venue is, a line to a line, and how it is reached (Phase 20 Task 28a), as typed. */
  address: string;
  phone: string;
  email: string;
}

export function venueFormFrom(v: SettingsVenueResponse): VenueForm {
  return {
    name: v.name,
    legalName: v.legal_name,
    timezone: v.timezone,
    fssai: v.fssai,
    address: v.address,
    phone: v.phone,
    email: v.email,
  };
}

/** A licence number without the spaces the certificate prints it with, as the server keeps it. */
export function cleanFSSAI(s: string): string {
  return s.replace(/ /g, "");
}

/** What Save sends: kept as the server keeps it, trimmed and the address a line to a line. */
export function toVenueInput(form: VenueForm): VenueDetailsRequest {
  return {
    name: form.name.trim(),
    legal_name: form.legalName.trim(),
    timezone: form.timezone.trim(),
    fssai: cleanFSSAI(form.fssai.trim()),
    address: cleanAddress(form.address),
    phone: cleanPhone(form.phone),
    email: cleanEmail(form.email),
  };
}

/** Whether the draft differs from what the server has, ignoring what the server would not keep (stray spaces, blank lines). */
export function venueChanged(draft: VenueForm, saved: VenueForm): boolean {
  const a = toVenueInput(draft);
  const b = toVenueInput(saved);
  return (Object.keys(a) as (keyof VenueDetailsRequest)[]).some((k) => a[k] !== b[k]);
}

/**
 * Whether the card asks for an FSSAI number: a venue that trades in rupees,
 * or one that already has a number, which can then be cleared.
 */
export function asksFSSAI(v: SettingsVenueResponse): boolean {
  return v.currency === "INR" || v.fssai !== "";
}

export type VenueField = "name" | "legal_name" | "timezone" | "fssai" | "address" | "phone" | "email";

export type Problem = FieldProblem<VenueField>;

/** What can be refused without asking the server. */
export function venueProblem(form: VenueForm): Problem | null {
  const input = toVenueInput(form);
  const count = (s: string) => [...s].length;
  if (input.name === "") return { field: "name", message: "Give the venue a name." };
  if (count(input.name) > MAX_NAME) return { field: "name", message: `Keep the name to ${MAX_NAME} characters.` };
  if (count(input.legal_name) > MAX_LEGAL_NAME) {
    return { field: "legal_name", message: `Keep the legal name to ${MAX_LEGAL_NAME} characters.` };
  }
  if (input.timezone === "") return { field: "timezone", message: "Choose a timezone, like Asia/Kolkata." };
  const fssai = cleanFSSAI(form.fssai.trim());
  if (fssai !== "" && !FSSAI_PATTERN.test(fssai)) return { field: "fssai", message: FSSAI_WORDS };
  // In the server's order: the FSSAI number, then where the venue is and how it is reached.
  const contact: readonly [VenueField, string | null][] = [
    ["address", addressProblem(form.address)],
    ["phone", phoneProblem(form.phone)],
    ["email", emailProblem(form.email)],
  ];
  for (const [field, message] of contact) {
    if (message !== null) return { field, message };
  }
  return null;
}

const venueFields: readonly VenueField[] = ["name", "legal_name", "timezone", "fssai", "address", "phone", "email"];

/** A failed request as words, and the field to put them under. */
export const problemOf = (err: unknown): Problem => problemWith(err, venueFields);

/** Zone names for the timezone field's suggestions: the browser's own list when it has one. */
export function timezoneNames(intl: { supportedValuesOf?: (key: "timeZone") => string[] } = Intl as never): string[] {
  try {
    const names = intl.supportedValuesOf?.("timeZone") ?? [];
    if (names.length > 0) return names;
  } catch {
    // An older browser: fall through to the short list.
  }
  return FALLBACK_ZONES;
}

const FALLBACK_ZONES = [
  "Asia/Kolkata",
  "Asia/Dubai",
  "Asia/Singapore",
  "Asia/Colombo",
  "Asia/Kathmandu",
  "Europe/London",
  "Europe/Paris",
  "America/New_York",
  "America/Chicago",
  "America/Los_Angeles",
  "Australia/Sydney",
  "UTC",
];
