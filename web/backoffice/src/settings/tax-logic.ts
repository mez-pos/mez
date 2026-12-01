// The tax half of "Tax and numbering" (docs/design/screens/backoffice-settings.md):
// the venue's tax profile and its tax classes, as forms. The server checks
// everything again, and for a regime's own rules (does this GSTIN fit this
// state?) its words win; what is checked here is only what costs nothing.
// No React in this file, so all of it is tested directly.

import type { JurisdictionRate, TaxClassRequest, TaxClassResponse, TaxSettingsRequest, TaxSettingsResponse } from "../../../shared/api-types";
import { registrationLabel } from "../../../shared/tax-words";
import { problemWith, type Problem } from "./problem";
import { GSTIN_CHECK_WORDS, GSTIN_STATE_WORDS, gstinAgrees, gstinStateKnown } from "../../../shared/gstin";

/** Named in web/shared, where the guest's receipt reads it too (GST-15). */
export { registrationLabel };

export type ProfileId = "none" | "gst_in" | "gst_in_composition" | "vat_uk" | "sales_tax_us";

export const PROFILES: readonly { value: ProfileId; label: string }[] = [
  { value: "none", label: "No tax" },
  { value: "gst_in", label: "GST (India)" },
  // ADR-401: a GSTIN on every bill, and no tax on it.
  { value: "gst_in_composition", label: "GST composition scheme (India)" },
  { value: "vat_uk", label: "VAT (UK)" },
  { value: "sales_tax_us", label: "US sales tax" },
];

export type Pricing = "inclusive" | "exclusive";

export const PRICINGS: readonly { value: Pricing; label: string }[] = [
  { value: "inclusive", label: "Prices include tax" },
  { value: "exclusive", label: "Tax is added on top" },
];

/** A tax rate is thousandths of a percent (5000 is 5%); the owner types percent. */
export const MAX_RATE = 100_000;

/** "7.25", "5%" or "12" as a rate, or null for anything that is not 0% to 100% with up to three decimals. */
export function parsePercent(text: string): number | null {
  const m = /^(\d{1,3})(?:\.(\d{1,3}))?\s*%?$/.exec(text.trim());
  if (!m) return null;
  const rate = Number(m[1]) * 1000 + Number((m[2] ?? "").padEnd(3, "0"));
  return rate <= MAX_RATE ? rate : null;
}

/** A rate as the owner types it: 2500 is "2.5", 5000 is "5". */
export function percentInput(rate: number): string {
  const rest = String(rate % 1000)
    .padStart(3, "0")
    .replace(/0+$/, "");
  return rest === "" ? String(Math.trunc(rate / 1000)) : `${Math.trunc(rate / 1000)}.${rest}`;
}

/** A rate for reading: "5%", "2.5%". */
export function percentText(rate: number): string {
  return `${percentInput(rate)}%`;
}

// ---- the tax profile -----------------------------------------------------

export interface JurisdictionRow {
  name: string;
  /** Percent, as typed. */
  rate: string;
}

export interface TaxForm {
  profile: ProfileId;
  registrationId: string;
  /** Keep a new GSTIN its check digit refuses: the owner says the certificate prints it (ES-2, ADR-603). */
  keepGSTIN: boolean;
  pricing: Pricing;
  stateCode: string;
  jurisdiction: JurisdictionRow[];
}

const profileIds: readonly string[] = PROFILES.map((p) => p.value);

export function taxFormFrom(t: TaxSettingsResponse): TaxForm {
  return {
    profile: profileIds.includes(t.profile) ? (t.profile as ProfileId) : "none",
    registrationId: t.registration_id,
    keepGSTIN: false,
    pricing: t.pricing === "exclusive" ? "exclusive" : "inclusive",
    stateCode: t.state_code,
    jurisdiction: t.jurisdiction.map((j: JurisdictionRate) => ({ name: j.name, rate: percentInput(j.rate) })),
  };
}

/** Whether a profile adds tax to a price, and so asks how prices are quoted. */
export const asksPricing = (p: ProfileId): boolean => p === "gst_in" || p === "vat_uk";

/** A registration number as the server keeps it: capitals, no spaces. */
const normalRegistration = (s: string): string => s.replace(/\s+/g, "").toUpperCase();

/** What a profile actually uses of the form, so a field it ignores never counts as a change. */
function effective(f: TaxForm): unknown {
  switch (f.profile) {
    case "none":
      return { profile: f.profile };
    case "gst_in":
      return { profile: f.profile, r: normalRegistration(f.registrationId), p: f.pricing, s: f.stateCode.trim() };
    case "gst_in_composition":
      return { profile: f.profile, r: normalRegistration(f.registrationId) };
    case "vat_uk":
      return { profile: f.profile, r: normalRegistration(f.registrationId), p: f.pricing };
    case "sales_tax_us":
      return { profile: f.profile, j: f.jurisdiction.map((j) => [j.name.trim(), parsePercent(j.rate) ?? j.rate.trim()]) };
  }
}

export function taxChanged(draft: TaxForm, saved: TaxForm): boolean {
  return JSON.stringify(effective(draft)) !== JSON.stringify(effective(saved));
}

export type TaxField = "profile" | "registration_id" | "pricing" | "state_code" | "jurisdiction";
const taxFields: readonly TaxField[] = ["profile", "registration_id", "pricing", "state_code", "jurisdiction"];

export const taxProblemOf = (err: unknown): Problem<TaxField> => problemWith(err, taxFields);

/**
 * Whether to offer to keep the GSTIN as typed (ADR-603): under GST or its
 * composition scheme, a new number of a GSTIN's shape that its check digit
 * refuses. The one saved is not judged again, as the server does not.
 */
export function offersKeepGSTIN(f: Pick<TaxForm, "profile" | "registrationId">, savedRegistration: string): boolean {
  if (f.profile !== "gst_in" && f.profile !== "gst_in_composition") return false;
  const r = normalRegistration(f.registrationId);
  return r !== normalRegistration(savedRegistration) && /^[0-9]{2}[0-9A-Z]{13}$/.test(r) && gstinStateKnown(r) && !gstinAgrees(r);
}

/**
 * Whether the form holds, under GST or its composition scheme, a number of a
 * GSTIN's shape whose state is none the tax engine takes (RS-9, ADR-722):
 * refused saved or new, kept or not, as the server refuses it.
 */
function gstinOfNoState(f: Pick<TaxForm, "profile" | "registrationId">): boolean {
  if (f.profile !== "gst_in" && f.profile !== "gst_in_composition") return false;
  const r = normalRegistration(f.registrationId);
  return /^[0-9]{2}[0-9A-Z]{13}$/.test(r) && !gstinStateKnown(r);
}

/** What can be refused without asking the server, in the order the form reads. `savedRegistration` is the number the server holds. */
export function taxProblem(f: TaxForm, savedRegistration = ""): Problem<TaxField> | null {
  const label = registrationLabel(f.profile);
  if (label && normalRegistration(f.registrationId) === "") {
    const where: Partial<Record<ProfileId, string>> = {
      gst_in: "invoices print it",
      gst_in_composition: "every bill shows it",
      vat_uk: "receipts print it",
    };
    return { field: "registration_id", message: `Enter the venue's ${label === "GSTIN" ? label : "VAT number"}: ${where[f.profile] ?? "receipts print it"}.` };
  }
  if (gstinOfNoState(f)) return { field: "registration_id", message: GSTIN_STATE_WORDS };
  if (offersKeepGSTIN(f, savedRegistration) && !f.keepGSTIN) return { field: "registration_id", message: GSTIN_CHECK_WORDS };
  if (f.profile === "sales_tax_us") {
    if (f.jurisdiction.length === 0) return { field: "jurisdiction", message: "Add the rate where the venue is, like CA at 7.25%." };
    if (f.jurisdiction.some((j) => j.name.trim() === "" || parsePercent(j.rate) === null)) {
      return { field: "jurisdiction", message: "Each rate needs a name and a rate from 0% to 100%." };
    }
  }
  return null;
}

/** What Save sends. US sales tax has no inclusive pricing, and the server clears what a profile does not use. */
export function toTaxInput(f: TaxForm, savedRegistration = ""): TaxSettingsRequest {
  return {
    // Only for a new number its check refuses, and only when the owner said so (ADR-603).
    ...(f.keepGSTIN && offersKeepGSTIN(f, savedRegistration) ? { keep_gstin: true } : {}),
    profile: f.profile,
    registration_id: registrationLabel(f.profile) ? f.registrationId.trim() : "",
    pricing: asksPricing(f.profile) ? f.pricing : "",
    state_code: f.profile === "gst_in" ? f.stateCode.trim() : "",
    jurisdiction: f.profile === "sales_tax_us" ? f.jurisdiction.map((j) => ({ name: j.name.trim(), rate: parsePercent(j.rate) ?? 0 })) : [],
  };
}

// ---- the items a profile still owes --------------------------------------

/** Where an item opens in the menu editor. */
export const menuItemPath = (id: number): string => `/menu?item=${id}`;

/**
 * Whether to list the items without an HSN: only while the form is still the
 * profile the server holds, since the list is what that profile owes. A draft
 * of another profile has no list until it is saved.
 */
export function showWithoutHSN(tax: Pick<TaxSettingsResponse, "profile" | "needs_hsn" | "items_without_hsn">, draft: ProfileId): boolean {
  return tax.needs_hsn && tax.items_without_hsn.length > 0 && draft === tax.profile;
}

/** The items to name on screen, and how many more there are. */
export function namedItems<T>(items: readonly T[], max = 8): { shown: T[]; more: number } {
  return { shown: items.slice(0, max), more: Math.max(0, items.length - max) };
}

// ---- tax classes -----------------------------------------------------------

export interface ClassForm {
  name: string;
  /** Percent, as typed. Ignored when exempt. */
  rate: string;
  exempt: boolean;
  /**
   * Its prices include tax on a bill that adds tax on top: goods sold at a
   * printed MRP (ADR-684). Kept as it is where the box is not offered, so
   * renaming a class never drops it; ignored when exempt.
   */
  includesTax: boolean;
}

export const emptyClassForm = (): ClassForm => ({ name: "", rate: "", exempt: false, includesTax: false });

export function classFormFrom(c: TaxClassResponse): ClassForm {
  return { name: c.name, rate: c.exempt ? "" : percentInput(c.rate), exempt: c.exempt, includesTax: c.includes_tax };
}

export type ClassField = "name" | "rate" | "includes_tax";
const classFields: readonly ClassField[] = ["name", "rate", "includes_tax"];

/**
 * Whether a class may say its prices include tax (ADR-684): only where the
 * bill adds tax on top, GST or VAT priced exclusive. Where prices hold
 * their tax already there is nothing to say, and US sales tax is always
 * added at the till.
 */
export function mrpOffered(t: Pick<TaxSettingsResponse, "profile" | "pricing">): boolean {
  return (t.profile === "gst_in" || t.profile === "vat_uk") && t.pricing === "exclusive";
}

export const classProblemOf = (err: unknown): Problem<ClassField> => problemWith(err, classFields);

export const MAX_CLASS_NAME = 40;

/** The server's own words for a class with no tax that says its prices include some (ADR-684). */
const CLASS_NO_TAX_INSIDE = "A class at 0% has no tax in its prices: charge it at a rate, or untick prices include tax.";

export function classProblem(f: ClassForm): Problem<ClassField> | null {
  const name = f.name.trim();
  if (name === "") return { field: "name", message: "Give the tax class a name, like Food or Alcohol." };
  if ([...name].length > MAX_CLASS_NAME) return { field: "name", message: `Keep the name to ${MAX_CLASS_NAME} characters.` };
  if (!f.exempt && parsePercent(f.rate) === null) return { field: "rate", message: "Enter a rate from 0% to 100%." };
  if (!f.exempt && f.includesTax && parsePercent(f.rate) === 0) return { field: "includes_tax", message: CLASS_NO_TAX_INSIDE };
  return null;
}

export function toClassInput(f: ClassForm): TaxClassRequest {
  const input: TaxClassRequest = { name: f.name.trim(), rate: f.exempt ? 0 : (parsePercent(f.rate) ?? 0), exempt: f.exempt };
  // An exempt class has no tax in its prices: the word goes only with a rate.
  return f.includesTax && !f.exempt ? { ...input, includes_tax: true } : input;
}

/**
 * A class's rate as its row says it: "5%", "Exempt", or where the server says
 * the place's rates are charged and not a class's own (US sales tax,
 * `rates_by_place`), "At the venue's rates", never a rate it does not charge.
 * Where the bill adds tax on top (`mrp`, mrpOffered), a class whose prices
 * include it says so: "18%, in the price".
 */
export function classRateText(c: Pick<TaxClassResponse, "rate" | "exempt"> & { includes_tax?: boolean }, ratesByPlace = false, mrp = false): string {
  if (c.exempt) return "Exempt";
  if (ratesByPlace) return "At the venue's rates";
  return mrp && c.includes_tax ? `${percentText(c.rate)}, in the price` : percentText(c.rate);
}
