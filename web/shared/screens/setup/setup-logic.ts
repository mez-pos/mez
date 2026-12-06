// What the setup wizard knows, apart from how it is drawn
// (docs/design/screens/setup-wizard.md): its answers and their defaults, what
// each step checks before going on, and the stages that turn the answers into
// a venue this device is signed in on.

import { ApiError, type ApiClient } from "../../api";
import { starterTaxClasses, type NumberingRequest, type NumberingResponse, type SetupRequest, type SetupResponse } from "../../api-types";
import { formatWait } from "../../auth/format";
import { formatMoney } from "../../money";
import { weakPin, weakPinMessage } from "../../pin-rule";
import { GSTIN_CHECK_WORDS, GSTIN_STATE_WORDS, gstinAgrees, gstinStateKnown } from "../../gstin";
import { addressProblem, cleanAddress, cleanEmail, cleanPhone, emailProblem, phoneProblem } from "../../venue-contact";
import { setupHeaders } from "./setup-token";
import { containerLinkCommand, containerPairCommand, macLinkCommand, macPairCommand, type Place } from "./system";

export type TaxProfile = "none" | "gst_in" | "gst_in_composition" | "vat_uk" | "sales_tax_us";
export type Pricing = "inclusive" | "exclusive";

/** Everything the wizard asks, as typed. */
export interface Answers {
  readonly name: string;
  readonly legalName: string;
  /** Where the venue is, a line to a line, and how it is reached (ADR-602): each optional, as on the Venue card. */
  readonly address: string;
  readonly phone: string;
  readonly email: string;
  readonly currency: string;
  readonly timezone: string;
  readonly deviceName: string;
  readonly taxProfile: TaxProfile;
  readonly taxRegistration: string;
  /**
   * Each registration typed under another profile, by its name ("GSTIN",
   * "VAT number"): a change of profile puts the one in hand away and brings
   * back the new profile's own, so a GSTIN is never a VAT number (SET-29).
   */
  readonly keptRegistrations: Readonly<Record<string, string>>;
  /**
   * Keep a GSTIN its check digit refuses: the owner has said their
   * certificate prints it so (ES-2, ADR-603). Asked only of such a number.
   */
  readonly keepGSTIN: boolean;
  readonly pricing: Pricing;
  readonly fyStartMonth: number;
  readonly invoicePrefix: string;
  readonly ownerName: string;
  readonly pin: string;
  readonly pinAgain: string;
}

/**
 * A field as the server names it, so its refusals land where they belong.
 * `pin_again` and `invoice_prefix` are the wizard's own: the server's setup
 * takes neither.
 */
export type Field =
  | "name"
  | "legal_name"
  | "address"
  | "phone"
  | "email"
  | "currency"
  | "timezone"
  | "device_name"
  | "tax_profile"
  | "tax_registration"
  | "tax_pricing"
  | "fy_start_month"
  | "invoice_prefix"
  | "owner_name"
  | "owner_pin"
  | "pin_again";

export type Problems = Partial<Record<Field, string>>;

export const steps = [
  { key: "venue", name: "Your venue" },
  { key: "taxes", name: "Taxes and invoices" },
  { key: "you", name: "You" },
] as const;

export type StepKey = (typeof steps)[number]["key"];

/**
 * Every step the wizard shows: the questions, then what is done once the
 * venue exists and the owner is signed in. Those are not questions: they act
 * through the API as they go, and each can be skipped.
 */
export const allSteps = [
  ...steps,
  { key: "printer", name: "Printer", optional: true },
  // Asked once, here, while the owner is at the computer with time to plug a stick in (ADR-557).
  { key: "backup", name: "Backup", optional: true },
  { key: "cloud", name: "mez Cloud", optional: true },
  // Named as the step's own heading says, "Add another device" (SET-11).
  { key: "ready", name: "Another device" },
] as const;

/** The steps after the venue is made, in the order they are shown. */
export const afterSteps = ["printer", "backup", "cloud", "ready"] as const;
export type AfterStep = (typeof afterSteps)[number];

/** The step after one of those, or null after the last: the wizard is then left. */
export function nextAfter(step: AfterStep): AfterStep | null {
  return afterSteps[afterSteps.indexOf(step) + 1] ?? null;
}

/** Where one of those is among every step, for the numbered rounds. */
export function indexOfAfter(step: AfterStep): number {
  return allSteps.findIndex((s) => s.key === step);
}

const fieldsOf: Readonly<Record<StepKey, readonly Field[]>> = {
  venue: ["name", "legal_name", "address", "phone", "email", "currency", "timezone", "device_name"],
  taxes: ["tax_profile", "tax_registration", "tax_pricing", "fy_start_month", "invoice_prefix"],
  you: ["owner_name", "owner_pin", "pin_again"],
};

/** The step a field is asked on, for sending a refusal back to it. */
export function stepOf(field: string): StepKey | null {
  for (const step of steps) {
    if ((fieldsOf[step.key] as readonly string[]).includes(field)) return step.key;
  }
  return null;
}

/** What is usual under each tax profile, and what it asks for. */
export interface ProfileFacts {
  readonly label: string;
  readonly blurb: string;
  readonly currency: string | null;
  readonly fyStartMonth: number | null;
  readonly pricing: Pricing;
  /** Whether the venue may choose how prices are quoted. */
  readonly pricingChoice: boolean;
  /** The registration number it needs, or null for none. */
  readonly registration: { readonly label: string; readonly hint: string; readonly required: boolean } | null;
}

export const profiles: Readonly<Record<TaxProfile, ProfileFacts>> = {
  none: {
    label: "No tax",
    blurb: "Nothing is added and no tax lines print.",
    currency: null,
    fyStartMonth: null,
    pricing: "inclusive",
    pricingChoice: false,
    registration: null,
  },
  gst_in: {
    label: "GST, India",
    blurb: "CGST and SGST on every bill, with your GSTIN.",
    currency: "INR",
    fyStartMonth: 4,
    pricing: "inclusive",
    pricingChoice: true,
    registration: { label: "GSTIN", hint: "15 characters, the first two your state. Not registered for GST? Choose No tax above.", required: true },
  },
  // The composition scheme (ADR-401): a GSTIN on every bill, and no tax on it.
  gst_in_composition: {
    label: "GST composition, India",
    blurb: "No GST is added. Bills show your GSTIN and say you are on the scheme.",
    currency: "INR",
    fyStartMonth: 4,
    pricing: "inclusive",
    pricingChoice: false,
    registration: { label: "GSTIN", hint: "15 characters, the first two your state. Not registered for GST? Choose No tax above.", required: true },
  },
  vat_uk: {
    label: "VAT, UK",
    blurb: "VAT shown on every receipt, with your VAT number.",
    currency: "GBP",
    fyStartMonth: 4,
    pricing: "inclusive",
    pricingChoice: true,
    registration: { label: "VAT number", hint: "As it is on your VAT certificate. Not registered for VAT? Choose No tax above.", required: true },
  },
  sales_tax_us: {
    label: "Sales tax, US",
    blurb: "Tax added at the till. Your rates are set in Settings afterwards.",
    currency: "USD",
    fyStartMonth: 1,
    pricing: "exclusive",
    pricingChoice: false,
    registration: null,
  },
};

export const profileOrder: readonly TaxProfile[] = ["none", "gst_in", "gst_in_composition", "vat_uk", "sales_tax_us"];

/** Why each profile's starter class is the one it is, said after its name (ADR-602). */
const starterWhy: Readonly<Record<TaxProfile, string>> = {
  none: "nothing is added to a price",
  gst_in: "the rate most cafes and restaurants charge",
  gst_in_composition: "no GST is added under the scheme",
  vat_uk: "the standard rate on food and drink served",
  sales_tax_us: "taxed at the rates where the venue is",
};

/**
 * The tax class the venue's menu starts with under a profile, and where to
 * change it (ES-1, ADR-602): the class the server makes, by its generated
 * name, so the wizard never names one it did not.
 */
export function starterClassWords(profile: TaxProfile): string {
  const name = starterTaxClasses[profile]?.name;
  if (name === undefined) return "";
  return `Your menu starts with one tax class, ${name}: ${starterWhy[profile]}. Every dish takes it until you change it or add others in Settings, Tax and numbering.`;
}

export interface PricingWords {
  readonly inclusive: string;
  readonly exclusive: string;
}

const plainPricing: PricingWords = {
  inclusive: "The menu price is what the guest pays.",
  exclusive: "Tax goes on top of the menu price at the till.",
};

/**
 * A coffee for each tax that lets prices hold it or not, in that tax's own
 * currency and at a rate said aloud: an example, not the venue's rate, which
 * is set in Settings (ADR-400). Each rate takes its price to whole minor units.
 */
const coffees: Partial<Record<TaxProfile, { readonly currency: string; readonly minor: number; readonly percent: number; readonly tax: string }>> = {
  gst_in: { currency: "INR", minor: 19_000, percent: 5, tax: "GST" },
  vat_uk: { currency: "GBP", minor: 350, percent: 20, tax: "VAT" },
};

/**
 * What "Prices include tax" and "Tax is added" mean, as a coffee (S2: an
 * example beats a definition), where the venue's tax and currency go
 * together; said plainly anywhere else, since a guessed figure is worse than
 * none.
 */
export function pricingWords(profile: TaxProfile, currency: string): PricingWords {
  const coffee = coffees[profile];
  if (!coffee || coffee.currency !== currency) return plainPricing;
  const price = formatMoney({ minor: coffee.minor, currency });
  const tax = (coffee.minor * coffee.percent) / 100;
  // Whole minor units, or no example: never a fraction of a paisa (formatMoney refuses one).
  if (!Number.isInteger(tax)) return plainPricing;
  const billed = formatMoney({ minor: coffee.minor + tax, currency });
  return {
    inclusive: `A ${price} coffee costs the guest ${price}, the ${coffee.tax} in it.`,
    exclusive: `A ${price} coffee at ${coffee.percent}% ${coffee.tax} is ${billed} on the bill.`,
  };
}

/** The currencies offered. The server takes any ISO code; these are the ones a first venue is likely to be in. */
export const currencies: readonly { code: string; name: string }[] = [
  { code: "INR", name: "Indian rupee" },
  { code: "GBP", name: "Pound sterling" },
  { code: "USD", name: "US dollar" },
  { code: "EUR", name: "Euro" },
  { code: "AED", name: "UAE dirham" },
  { code: "SGD", name: "Singapore dollar" },
  { code: "AUD", name: "Australian dollar" },
  { code: "CAD", name: "Canadian dollar" },
  { code: "LKR", name: "Sri Lankan rupee" },
  { code: "NPR", name: "Nepalese rupee" },
];

export const months = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"] as const;

/** The invoice prefix a venue starts with: the default series' code. */
export const defaultPrefix = "INV";

/** The credit notes' prefix a venue starts with, which the invoices' may not share. */
const creditPrefix = "CN";

/** The longest prefix the server keeps (settings' prefix rule). */
const maxPrefix = 8;

/**
 * The longest invoice number GST allows (GSTMaxInvoiceNo). The default
 * pattern, {prefix}/{fy:short}/{seq:06d}, writes 13 characters after the
 * prefix where the year starts in any month but January ("/26-27/000001")
 * and 10 where it starts in January ("/26/000001"): under GST that leaves a
 * prefix of 3, or 6. The pattern is changed in Settings, where its own
 * preview says what fits.
 */
const gstNumberLimit = 16;

/** What the default pattern writes after the prefix, for a financial year starting in this month. */
export function afterPrefix(fyStartMonth: number): string {
  return fyStartMonth === 1 ? "/26/000001" : "/26-27/000001";
}

/** Whether a profile's invoices are GST's, and so carry a GSTIN and a 16 character number. */
export function underGST(profile: TaxProfile): boolean {
  return profile === "gst_in" || profile === "gst_in_composition";
}

/** The longest invoice prefix the profile's numbers can carry, with the default pattern and this year. */
export function prefixLimit(profile: TaxProfile, fyStartMonth: number): number {
  return underGST(profile) ? gstNumberLimit - afterPrefix(fyStartMonth).length : maxPrefix;
}

/** A prefix as the server keeps it, and as the field shows it: trimmed, in capitals (SET-15). */
export function cleanPrefix(typed: string): string {
  return typed.trim().toUpperCase();
}

export const minOwnerPin = 6;
export const maxOwnerPin = 8;

/** The profile a venue in this time zone most likely needs. A guess to start from, shown and changeable. */
export function guessProfile(timezone: string): TaxProfile {
  if (timezone === "Asia/Kolkata" || timezone === "Asia/Calcutta") return "gst_in";
  if (timezone === "Europe/London") return "vat_uk";
  if (timezone.startsWith("America/") || timezone.startsWith("US/") || timezone === "Pacific/Honolulu") return "sales_tax_us";
  return "none";
}

/** Blank answers for a browser in `timezone`. */
export function startingAnswers(timezone: string): Answers {
  const taxProfile = guessProfile(timezone);
  const facts = profiles[taxProfile];
  return {
    name: "",
    legalName: "",
    address: "",
    phone: "",
    email: "",
    currency: facts.currency ?? "INR",
    timezone,
    deviceName: "Counter 1",
    taxProfile,
    taxRegistration: "",
    keptRegistrations: {},
    keepGSTIN: false,
    pricing: facts.pricing,
    fyStartMonth: facts.fyStartMonth ?? 1,
    invoicePrefix: defaultPrefix,
    ownerName: "",
    pin: "",
    pinAgain: "",
  };
}

/**
 * The answers after choosing a tax profile. The currency, the financial year
 * and how prices are quoted follow the profile, except any the owner has
 * already set by hand (`touched`): choosing GST must not undo a currency
 * someone picked on purpose.
 */
export function withProfile(answers: Answers, profile: TaxProfile, touched: ReadonlySet<keyof Answers>): Answers {
  const facts = profiles[profile];
  return {
    ...answers,
    ...registrationFor(answers, profile),
    taxProfile: profile,
    currency: facts.currency !== null && !touched.has("currency") ? facts.currency : answers.currency,
    fyStartMonth: facts.fyStartMonth !== null && !touched.has("fyStartMonth") ? facts.fyStartMonth : answers.fyStartMonth,
    // Where the profile leaves no choice, the choice is not the owner's to keep.
    pricing: facts.pricingChoice && touched.has("pricing") ? answers.pricing : facts.pricing,
  };
}

/**
 * The registration in hand once the profile is `profile`: the same where
 * both ask the same one (GST and its composition scheme, a GSTIN), else the
 * one in hand put away under its name and the new profile's own brought
 * back, or none (SET-29).
 */
function registrationFor(answers: Answers, profile: TaxProfile): Pick<Answers, "taxRegistration" | "keptRegistrations"> {
  const was = profiles[answers.taxProfile].registration?.label;
  const now = profiles[profile].registration?.label;
  if (was === now) return { taxRegistration: answers.taxRegistration, keptRegistrations: answers.keptRegistrations };
  const kept = was === undefined ? answers.keptRegistrations : { ...answers.keptRegistrations, [was]: answers.taxRegistration };
  return { taxRegistration: now === undefined ? "" : (kept[now] ?? ""), keptRegistrations: kept };
}

const gstinLength = 15;

/**
 * What is wrong with a GSTIN as typed, in words that say what (SET-12), or
 * null for a true one: fifteen letters and digits, the first two the state's,
 * and the last the check of the rest (ES-2, ADR-603), unless the owner keeps
 * one the check refuses (`keep`); the state one the tax engine takes, kept or
 * not (RS-9, ADR-722). The server judges it again (firstrun).
 */
export function gstinProblem(typed: string, keep = false): string | null {
  const at = typed.trim();
  // Short: the hint under it says where a venue not registered for GST goes (No tax).
  if (at === "") return "Enter the venue's GSTIN.";
  if (/[^0-9A-Za-z]/.test(at)) return "A GSTIN is letters and digits only, with no spaces or dashes.";
  if (at.length !== gstinLength) return `A GSTIN is ${gstinLength} characters, and this has ${at.length}.`;
  if (!/^[0-9]{2}/.test(at)) return "A GSTIN begins with its state's two digits, such as 29 for Karnataka.";
  // A state the tax engine takes, whatever is kept (RS-9, ADR-722).
  if (!gstinStateKnown(at)) return GSTIN_STATE_WORDS;
  if (!keep && !gstinAgrees(at.toUpperCase())) return GSTIN_CHECK_WORDS;
  return null;
}

/** Whether to offer to keep the GSTIN as typed: one of the right shape that its check digit refuses. */
export function offersKeepGSTIN(a: Pick<Answers, "taxProfile" | "taxRegistration">): boolean {
  if (!underGST(a.taxProfile)) return false;
  const at = a.taxRegistration.trim();
  return gstinProblem(at, true) === null && !gstinAgrees(at.toUpperCase());
}

/** What is wrong with an invoice prefix under a profile and year, or null (SET-15). The server's checks, said before the venue is made. */
export function prefixProblem(typed: string, profile: TaxProfile, fyStartMonth: number): string | null {
  const prefix = cleanPrefix(typed);
  const limit = prefixLimit(profile, fyStartMonth);
  const tail = afterPrefix(fyStartMonth);
  if (/[{}]/.test(prefix)) return "A prefix cannot have { or } in it.";
  // Bytes, as the server counts a number's length.
  if (new TextEncoder().encode(prefix).length > limit) {
    return underGST(profile)
      ? `Keep it to ${limit} characters: under GST an invoice number is ${gstNumberLimit} at most, and what follows the prefix, ${tail}, is ${tail.length}.`
      : `Keep the prefix to ${limit} characters.`;
  }
  if (prefix === creditPrefix) return `${creditPrefix} begins every credit note's number. Choose another prefix.`;
  return null;
}

/**
 * What a step will not go on without. The server judges everything again:
 * this is here so that most refusals are said beside the field while the
 * owner is still on it, not after the last step.
 */
export function checkStep(step: StepKey, a: Answers, timezones: readonly string[] = []): Problems {
  const problems: Problems = {};
  if (step === "venue") {
    if (a.name.trim() === "") problems.name = "Give the venue a name.";
    else if ([...a.name.trim()].length > 60) problems.name = "Keep the name to 60 characters.";
    if ([...a.legalName.trim()].length > 120) problems.legal_name = "Keep the name on invoices to 120 characters.";
    // The Venue card's rules and words, which the server's are too (ADR-601).
    const address = addressProblem(a.address);
    if (address !== null) problems.address = address;
    const phone = phoneProblem(a.phone);
    if (phone !== null) problems.phone = phone;
    const email = emailProblem(a.email);
    if (email !== null) problems.email = email;
    if (!/^[A-Za-z]{3}$/.test(a.currency.trim())) problems.currency = "Choose a currency.";
    if (a.timezone.trim() === "") problems.timezone = "Choose the venue's time zone.";
    else if (timezones.length > 0 && !timezones.includes(a.timezone.trim())) problems.timezone = "Choose a time zone from the list, such as Asia/Kolkata.";
    if (a.deviceName.trim() === "") problems.device_name = "Give this till a name.";
  }
  if (step === "taxes") {
    const facts = profiles[a.taxProfile];
    const registration = a.taxRegistration.trim();
    const gstin = underGST(a.taxProfile) ? gstinProblem(registration, a.keepGSTIN) : null;
    if (gstin !== null) {
      problems.tax_registration = gstin;
    } else if (facts.registration?.required && registration === "") {
      problems.tax_registration = `Enter the venue's ${facts.registration.label}.`;
    }
    if (!Number.isInteger(a.fyStartMonth) || a.fyStartMonth < 1 || a.fyStartMonth > 12) problems.fy_start_month = "Choose a month.";
    const prefix = prefixProblem(a.invoicePrefix, a.taxProfile, a.fyStartMonth);
    if (prefix !== null) problems.invoice_prefix = prefix;
  }
  if (step === "you") {
    if (a.ownerName.trim() === "") problems.owner_name = "Enter your name.";
    if (!/^\d*$/.test(a.pin)) problems.owner_pin = "A PIN is digits only.";
    else if (a.pin.length < minOwnerPin || a.pin.length > maxOwnerPin) problems.owner_pin = `Choose a PIN of ${minOwnerPin} to ${maxOwnerPin} digits.`;
    else if (weakPin(a.pin)) problems.owner_pin = weakPinMessage;
    else if (a.pinAgain !== a.pin) problems.pin_again = "The two PINs are not the same.";
  }
  return problems;
}

/** The first step with something wrong on it, and what, or null when the answers can be sent. */
export function firstProblem(a: Answers, timezones: readonly string[] = []): { step: StepKey; problems: Problems } | null {
  for (const step of steps) {
    const problems = checkStep(step.key, a, timezones);
    if (Object.keys(problems).length > 0) return { step: step.key, problems };
  }
  return null;
}

/** The answers as POST /api/v1/setup takes them. */
export function toRequest(a: Answers): SetupRequest {
  const facts = profiles[a.taxProfile];
  const legal = a.legalName.trim();
  const registration = facts.registration ? a.taxRegistration.trim() : "";
  // Kept as the server keeps them, and left out when empty, as the legal name is.
  const address = cleanAddress(a.address);
  const phone = cleanPhone(a.phone);
  const email = cleanEmail(a.email);
  return {
    name: a.name.trim(),
    ...(legal !== "" ? { legal_name: legal } : {}),
    ...(address !== "" ? { address } : {}),
    ...(phone !== "" ? { phone } : {}),
    ...(email !== "" ? { email } : {}),
    currency: a.currency.trim().toUpperCase(),
    timezone: a.timezone.trim(),
    fy_start_month: a.fyStartMonth,
    tax_profile: a.taxProfile,
    ...(registration !== "" ? { tax_registration: registration } : {}),
    // Sent only where it was a choice: otherwise the profile's own stands.
    ...(facts.pricingChoice ? { tax_pricing: a.pricing } : {}),
    // Only for a number the check refuses, and only when the owner said so.
    ...(a.keepGSTIN && offersKeepGSTIN(a) ? { keep_gstin: true } : {}),
    owner_name: a.ownerName.trim(),
    owner_pin: a.pin,
    device_name: a.deviceName.trim(),
    device_kind: "terminal",
  };
}

/** The stages of Create, in order. Each is done once; a failure resumes at its own stage. */
export type Stage = "create" | "pair" | "sign_in" | "prefix" | "done";

export const stageWords: Readonly<Record<Stage, string>> = {
  create: "Creating the venue",
  pair: "Pairing this till",
  sign_in: "Signing you in",
  prefix: "Setting the invoice prefix",
  done: "Done",
};

/** How far Create has got. `made` is what the server answered when it made the venue. */
export interface Progress {
  readonly stage: Stage;
  readonly made: SetupResponse | null;
}

export const notStarted: Progress = { stage: "create", made: null };

/**
 * Going on without the invoice prefix, where only it is left: the venue
 * exists and the owner is signed in, so the steps after Create follow as they
 * would have, the backup's among them (SET-45, ADR-559). The prefix is
 * Settings' to set. Anywhere else, nothing changes.
 */
export function withoutPrefix(p: Progress): Progress {
  return p.stage === "prefix" && p.made !== null ? { ...p, stage: "done" } : p;
}

/** What Create needs of the app: the client, and the auth store's pairing and sign-in. */
export interface SetupDeps {
  readonly api: ApiClient;
  /** The setup token this tab holds, or null (ADR-270). */
  readonly token: string | null;
  /**
   * This tab's Create, the same on every try of it (`newAttempt`): a try whose
   * answer was lost is answered again, and another tab's is not (SET-27).
   */
  readonly attempt?: string;
  /** Where the server runs (`placeOf`): a refusal for the setup token is said in that place's words (ADR-738, ADR-739). */
  readonly place: Place;
  pair(code: string): Promise<void>;
  signIn(staffId: string, pin: string): Promise<void>;
}

/** A name for one tab's Create, random and its own: the same on each try of it. */
export function newAttempt(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

/**
 * What to do about a failed stage.
 *   field    a refused answer: go back to its step
 *   retry    nothing lasting went wrong: the same stage can be tried again
 *   taken    a venue already exists, and this wizard did not make it
 *   no_code  our venue exists but this device has no code that pairs it
 *   prefix   all done but the prefix, which the server refused
 *   locked   this browser does not hold the setup token: trying again cannot help
 */
export type FailureKind = "field" | "retry" | "taken" | "no_code" | "prefix" | "locked";

/**
 * What to do when the wizard is open in a browser that does not hold the
 * setup token. On a Mac the package opens setting up by itself when it ends,
 * with nothing to tick, and the link's command needs `sudo` (ADR-736, 8). In
 * a container there is no installer: the link is printed by a command run
 * where Docker is, and any browser that opens it may set the venue up
 * (ADR-739).
 */
export function lockedWords(place: Place): string {
  switch (place) {
    case "mac":
      return `For the venue's safety, setting up starts from the installer. Open the mez package again (the .pkg file mez was installed from): when it ends, it opens setting up in your browser. Or, in Terminal, run ${macLinkCommand} and open the link it prints. If you started mez yourself, use the setup link it printed.`;
    case "container":
      return `For the venue's safety, setting up starts from its setup link. On the computer Docker runs on, in the folder with mez's compose file, run ${containerLinkCommand} and open the link it prints.`;
    case "pc":
      return "For the venue's safety, setting up starts from the installer. Run the mez installer again and leave Open mez now ticked on its last page. If you started mez yourself, use the setup link it printed, or run mez setup-link.";
  }
}

/** The heading over the locked words: a container has no installer to open mez from. */
export function lockedTitle(place: Place): string {
  return place === "container" ? "Open the setup link to set up" : "Open mez from the installer to set up";
}

export interface Failure {
  readonly kind: FailureKind;
  readonly message: string;
  readonly field: Field | null;
  /**
   * Create was sent and no answer came: the venue may have been made with
   * these answers, so they are not offered back to change. Try again goes on
   * with them, answered as the first was where it was made (SET-27, SET-36).
   */
  readonly unanswered?: true;
}

export interface Outcome {
  readonly progress: Progress;
  readonly failure: Failure | null;
}

/**
 * Runs Create from wherever `from` says it had got to, reporting each stage
 * as it starts. It never throws: a failure comes back with the stage it
 * stopped at, so trying again makes no second venue and redeems no code twice.
 */
export async function finishSetup(
  deps: SetupDeps,
  answers: Answers,
  from: Progress,
  host: string,
  onStage: (p: Progress) => void = () => {},
): Promise<Outcome> {
  let progress = from;
  const at = (next: Progress) => {
    progress = next;
    onStage(next);
  };
  try {
    if (progress.stage === "create") {
      at(progress);
      const body: SetupRequest = { ...toRequest(answers), ...(deps.attempt ? { attempt: deps.attempt } : {}) };
      const made = await deps.api.post<SetupResponse>("/api/v1/setup", body, { headers: setupHeaders(deps.token) });
      at({ stage: "pair", made });
    }
    const made = progress.made;
    if (!made) throw new Error("setup: a stage after create with no venue");
    if (progress.stage === "pair") {
      at(progress);
      await deps.pair(made.pairing_code);
      at({ stage: "sign_in", made });
    }
    if (progress.stage === "sign_in") {
      at(progress);
      await deps.signIn(made.owner_id, answers.pin);
      at({ stage: "prefix", made });
    }
    if (progress.stage === "prefix") {
      at(progress);
      await setPrefix(deps.api, answers.invoicePrefix);
      at({ stage: "done", made });
    }
    return { progress, failure: null };
  } catch (err) {
    return { progress, failure: failureOf(progress.stage, err, host, deps.place) };
  }
}

/** Sets the invoice prefix, when it is not the one the venue has. Everything else about numbering is left as it stands. */
async function setPrefix(api: ApiClient, wanted: string): Promise<void> {
  // In capitals, as the field shows it and the server keeps it (SET-15).
  const prefix = cleanPrefix(wanted);
  if (prefix === "") return;
  const now = await api.get<NumberingResponse>("/api/v1/settings/numbering");
  if (now.invoice_prefix === prefix) return;
  const body: NumberingRequest = {
    invoice_series: now.invoice_series,
    credit_series: now.credit_series,
    invoice_prefix: prefix,
    credit_prefix: now.credit_prefix,
    template: now.template,
    financial_year_start_month: now.financial_year_start_month,
    cash_rounding_step: now.cash_rounding_step,
    cash_rounding_rule: now.cash_rounding_rule,
  };
  await api.put<NumberingResponse>("/api/v1/settings/numbering", body);
}

const noCode = "The venue is set up, but this till has no code to pair with. On this computer, run mez pair and enter the code it prints.";

/**
 * What a tab is told when the venue was made without it: from another tab,
 * by mez setup, or by a try whose answer never came back (SET-16). Where
 * the code comes from is said, since nobody may be signed in to make one.
 */
export const takenWords =
  "This venue has been set up already. Pair this device to use it, with a code from Devices in the back office, or from mez pair on this computer.";

/**
 * Whether a run of Create settled what a lost answer left unknown: this
 * tab's own Create was sent and not answered (SET-36), the run went from
 * Create again, and the venue is made now. Answered again as it was, after
 * a restart too (SET-41, ADR-729), or made by this try where the first never
 * reached the venue: made with these answers either way.
 */
export function settlesALostAnswer(before: Failure | null, from: Progress, after: Progress): boolean {
  return before?.unanswered === true && from.stage === "create" && after.made !== null;
}

/**
 * Whether a run of Create was told the venue is set up after this tab's own
 * Create went unanswered: a venue was made here, perhaps by that Create, and
 * this page cannot carry on with it (its answer past its day, a device paired
 * since, or nothing kept). Not a second tab, which sent no lost Create of its
 * own and is told as ever (SET-16, ADR-729).
 */
export function takenAfterALostAnswer(before: Failure | null, from: Progress, after: Failure | null): boolean {
  return before?.unanswered === true && from.stage === "create" && after?.kind === "taken";
}

/**
 * What a tab told Already set up after its own lost answer is told, and where
 * to go (ADR-729, 2). On a Mac mez.app pairs nothing (ADR-735, 6): the code is
 * made in Terminal (ADR-738). In a container there is no shortcut and no
 * computer of mez's own: the code is made by a command where Docker is
 * (ADR-739).
 */
export function lostTakenWords(place: Place): string {
  switch (place) {
    case "mac":
      return `A venue was made on this Mac before mez stopped answering, perhaps with these answers, and this page cannot carry on with it. To pair this Mac, run ${macPairCommand} in Terminal, then choose Pair this device and type the code it prints. Then sign in as the venue's owner.`;
    case "container":
      return `A venue was made before mez stopped answering, perhaps with these answers, and this page cannot carry on with it. To pair this device, run ${containerPairCommand} on the computer Docker runs on, in the folder with mez's compose file, then choose Pair this device and type the code it prints. Then sign in as the venue's owner.`;
    case "pc":
      return "A venue was made on this computer before mez stopped answering, perhaps with these answers, and this page cannot carry on with it. Open mez from its shortcut on this computer's desktop: where nothing is paired with the venue yet, it pairs this computer. Then sign in as the venue's owner.";
  }
}

/**
 * The lead over the steps after Create. Where a lost answer was settled it
 * says first what the page could not: the venue is made, with these answers.
 */
export function readyLead(settled: boolean): string {
  const more = "Four things more, if you have them to hand.";
  return settled ? `Your venue is made, with the answers you gave before mez stopped answering, and it is ready. ${more}` : `Your venue is ready. ${more}`;
}

/**
 * The server did not answer. The wizard is on the server's own computer, so
 * what to look at is mez there, not this device's network (SET-21).
 */
export function notAnswering(host: string): string {
  return `mez did not answer at ${host}. Check that it is still running on this computer, then try again.`;
}

/**
 * Create sent and not answered: whether the venue was made is not known
 * here, and trying again goes on with these answers either way (SET-36).
 */
export function createNotAnswered(host: string): string {
  return `mez did not answer at ${host}, so this page does not know whether the venue was made. Check that mez is still running on this computer, then try again: it goes on with these answers either way.`;
}

/**
 * The heading over a stage of Create that stopped. A Create sent and not
 * answered is headed as what happened: no answer came from mez, and whether the
 * venue was made is not known here (SET-42), where "That did not work" said
 * it failed, and the venue was most often made. A venue made without this
 * tab is not headed here: Already set up says it (SET-16).
 */
export function creatingTitle(failure: Failure, created: boolean, place: Place = "pc"): string {
  if (failure.kind === "locked") return lockedTitle(place);
  if (failure.kind === "prefix") return "Almost there";
  if (created) return "The venue is created";
  if (failure.unanswered) return "No answer from mez";
  return "That did not work";
}

/**
 * A failed stage, in words for the owner, and what the wizard should offer.
 * `place` is where the server said it runs (ADR-738, ADR-739); not said, the
 * words are as they were.
 */
export function failureOf(stage: Stage, err: unknown, host: string, place: Place = "pc"): Failure {
  const retry = (message: string): Failure => ({ kind: "retry", message, field: null });
  if (!(err instanceof ApiError)) {
    // WrongDeviceKind, or anything unforeseen. After the venue exists, the way on is a fresh code.
    return stage === "pair" ? { kind: "no_code", message: noCode, field: null } : retry("Something went wrong. Try again.");
  }
  if (err.unreachable) {
    // Create's answer not heard: its answers are not offered back to change (SET-36).
    return stage === "create" ? { kind: "retry", message: createNotAnswered(host), field: null, unanswered: true } : retry(notAnswering(host));
  }
  if (err.code === "rate_limited") {
    return retry(
      err.retryAfterMs !== null ? `Too many tries. Wait ${formatWait(err.retryAfterMs)} and try again.` : "Too many tries. Wait a minute and try again.",
    );
  }
  switch (stage) {
    case "create":
      switch (err.code) {
        case "invalid_setup": {
          const field = err.field !== null && stepOf(err.field) !== null ? (err.field as Field) : null;
          return { kind: field ? "field" : "retry", message: sentence(err.message), field };
        }
        case "already_set_up":
          return { kind: "taken", message: takenWords, field: null };
        case "setup_no_code":
          return { kind: "no_code", message: noCode, field: null };
        case "setup_locked":
          return { kind: "locked", message: lockedWords(place), field: null };
        case "setup_not_here":
          // In a container any browser may ask but one through a proxy or another site's page (ADR-739).
          if (place === "container") {
            return retry(`The venue is set up from its setup link, opened straight at mez, not through a proxy. Open the link ${containerLinkCommand} prints.`);
          }
          // Not this computer: told nothing of its system, so in words that hold on each (ADR-738).
          return retry("The venue is set up on the computer mez runs on. Open mez there, from the mez icon or at localhost.");
        default:
          return retry(`The server refused: ${err.message}`);
      }
    case "pair":
      // The code lasts ten minutes and works once: one that fails will not work on a second try.
      return err.code === "invalid_pairing_code" ? { kind: "no_code", message: noCode, field: null } : retry(`The server refused: ${err.message}`);
    case "prefix":
      return err.code === "invalid_setting" || err.code === "number_taken"
        ? { kind: "prefix", message: `The venue is ready, but the invoice prefix was not set. ${err.message} You can change it in Settings.`, field: null }
        : retry(`The venue is ready, but the invoice prefix was not set: ${err.message}`);
    default:
      return retry(`The server refused: ${err.message}`);
  }
}

/** The server's refusals begin in lower case, as Go errors do. Under a field they read as a sentence. */
function sentence(message: string): string {
  const text = message.trim();
  if (text === "") return "That cannot be used.";
  const first = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(first) ? first : `${first}.`;
}

/** The IANA zones this browser knows, with `current` among them. Empty where the browser cannot say. */
export function timezoneList(current: string): readonly string[] {
  const intl = Intl as typeof Intl & { supportedValuesOf?: (key: string) => string[] };
  let zones: string[] = [];
  try {
    zones = intl.supportedValuesOf?.("timeZone") ?? [];
  } catch {
    zones = [];
  }
  if (zones.length === 0) return [];
  return zones.includes(current) || current === "" ? zones : [current, ...zones];
}

/** One way to name a zone at a moment, or "" where the browser cannot. */
function zoneName(zone: string, style: "longGeneric" | "shortOffset", at: Date, locale: string): string {
  try {
    const parts = new Intl.DateTimeFormat(locale, { timeZone: zone, timeZoneName: style }).formatToParts(at);
    return parts.find((p) => p.type === "timeZoneName")?.value ?? "";
  } catch {
    return "";
  }
}

/**
 * The zones as an owner reads them: "Kolkata · India Standard Time
 * (GMT+5:30)", the IANA name kept as the value (SET-8). Listed by city, so
 * typing a city's first letters in the list finds it. A zone the browser
 * cannot name is said by its city alone.
 */
export function zoneOptions(zones: readonly string[], at: Date = new Date(), locale = "en"): { value: string; label: string }[] {
  return zones
    .map((zone) => {
      const city = (zone.split("/").pop() ?? zone).replaceAll("_", " ");
      const generic = zoneName(zone, "longGeneric", at, locale);
      const offset = zoneName(zone, "shortOffset", at, locale);
      const words = generic !== "" && generic !== offset ? ` · ${generic}` : "";
      return { value: zone, label: `${city}${words}${offset !== "" ? ` (${offset})` : ""}` };
    })
    .sort((a, b) => a.label.localeCompare(b.label, locale));
}

// Chrome still reports a few zones by the names they had before they were
// renamed. Both names work; the one an owner recognises is offered.
const renamedZones: Readonly<Record<string, string>> = {
  "Asia/Calcutta": "Asia/Kolkata",
  "Asia/Katmandu": "Asia/Kathmandu",
  "Asia/Rangoon": "Asia/Yangon",
  "Asia/Saigon": "Asia/Ho_Chi_Minh",
};

/** A zone by the name it has now. */
export function currentZoneName(zone: string): string {
  return renamedZones[zone] ?? zone;
}

/** The time zone this browser is in, or empty where it cannot say. */
export function browserTimezone(): string {
  try {
    return currentZoneName(Intl.DateTimeFormat().resolvedOptions().timeZone ?? "");
  } catch {
    return "";
  }
}
