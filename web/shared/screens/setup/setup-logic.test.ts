import { describe, expect, it } from "vitest";
import { ApiError, type ApiClient } from "../../api";
import type { NumberingResponse, SetupResponse } from "../../api-types";
import { WrongDeviceKind } from "../../auth/auth-store";
import { GSTIN_CHECK_WORDS, GSTIN_STATE_WORDS } from "../../gstin";
import { weakPinMessage } from "../../pin-rule";
import {
  allSteps,
  checkStep,
  cleanPrefix,
  creatingTitle,
  currentZoneName,
  failureOf,
  finishSetup,
  firstProblem,
  gstinProblem,
  guessProfile,
  indexOfAfter,
  newAttempt,
  nextAfter,
  profileOrder,
  pricingWords,
  profiles,
  notStarted,
  offersKeepGSTIN,
  starterClassWords,
  lockedTitle,
  lockedWords,
  lostTakenWords,
  readyLead,
  settlesALostAnswer,
  takenAfterALostAnswer,
  withoutPrefix,
  prefixLimit,
  prefixProblem,
  startingAnswers,
  stepOf,
  takenWords,
  timezoneList,
  zoneOptions,
  toRequest,
  withProfile,
  type Answers,
  type Progress,
  type SetupDeps,
  type Stage,
  type TaxProfile,
} from "./setup-logic";

const filled: Answers = {
  ...startingAnswers("Asia/Kolkata"),
  name: "Filter Coffee House",
  taxRegistration: "29ABCDE1234F1ZW",
  ownerName: "Priya",
  pin: "246813",
  pinAgain: "246813",
};

const made: SetupResponse = { venue_id: "ven_1", owner_id: "stf_1", pairing_code: "ABCD-2345", expires_at: "2026-10-07T04:40:00Z" };

const numbering: NumberingResponse = {
  invoice_series: "INV",
  credit_series: "CN",
  invoice_prefix: "INV",
  credit_prefix: "CN",
  template: "{prefix}/{fy:short}/{seq:06d}",
  financial_year_start_month: 4,
  cash_rounding_step: 1,
  // Not the default, so a wizard that dropped it would be seen (ADR-548).
  cash_rounding_rule: "half_even",
  currency: "INR",
  next_invoice_no: "INV/26-27/000001",
  next_credit_no: "CN/26-27/000001",
  number_limit: 16,
  fy_locked: false,
  max_rounding_step: 100,
};

const refusal = (
  code: ConstructorParameters<typeof ApiError>[0],
  message: string,
  status: number,
  field: string | null = null,
  retryAfterMs: number | null = null,
) => new ApiError(code, message, status, field, retryAfterMs);

/** Deps that record what was asked, and fail where `fail` says. */
function deps(fail: Partial<Record<string, unknown>> = {}) {
  const calls: string[] = [];
  const bodies: Record<string, unknown> = {};
  const step = async <T>(name: string, value: T, body?: unknown): Promise<T> => {
    if (name in fail) {
      const err = fail[name];
      delete fail[name]; // a failure happens once, so a retry can pass
      throw err;
    }
    // Only what the server did is counted: a call that failed did nothing.
    calls.push(name);
    if (body !== undefined) bodies[name] = body;
    return value;
  };
  const api: ApiClient = {
    get: <T>(path: string) => step(`GET ${path}`, numbering as T),
    post: <T>(path: string, body?: unknown) => step(`POST ${path}`, made as T, body),
    put: <T>(path: string, body?: unknown) => step(`PUT ${path}`, numbering as T, body),
    del: <T>(path: string) => step(`DELETE ${path}`, undefined as T),
  };
  const d: SetupDeps = {
    api,
    token: null,
    place: "pc",
    pair: (code) => step(`pair ${code}`, undefined),
    signIn: (id, pin) => step(`signIn ${id} ${pin.length} digits`, undefined),
  };
  return { d, calls, bodies };
}

describe("startingAnswers and guessProfile", () => {
  it.each([
    ["Asia/Kolkata", "gst_in", "INR", 4],
    ["Asia/Calcutta", "gst_in", "INR", 4],
    ["Europe/London", "vat_uk", "GBP", 4],
    ["America/Chicago", "sales_tax_us", "USD", 1],
    ["Europe/Paris", "none", "INR", 1],
    ["", "none", "INR", 1],
  ])("in %s starts as %s", (zone, profile, currency, month) => {
    expect(guessProfile(zone)).toBe(profile);
    const a = startingAnswers(zone);
    expect([a.taxProfile, a.currency, a.fyStartMonth, a.timezone]).toEqual([profile, currency, month, zone]);
  });

  it("starts with a till name and the default prefix, and no PIN", () => {
    const a = startingAnswers("Asia/Kolkata");
    expect([a.deviceName, a.invoicePrefix, a.pin, a.name]).toEqual(["Counter 1", "INV", "", ""]);
  });
});

describe("withProfile", () => {
  // A GSTIN is never a VAT number: each profile's registration is its own, kept across a change (SET-29).
  it("puts a registration away on a change of profile, and brings it back", () => {
    const gst = { ...startingAnswers("Asia/Kolkata"), taxRegistration: "29ABCDE1234F1ZW" };
    const vat = withProfile(gst, "vat_uk", new Set());
    expect(vat.taxRegistration).toBe("");
    const typedVat = { ...vat, taxRegistration: "GB123456789" };
    const back = withProfile(typedVat, "gst_in", new Set());
    expect(back.taxRegistration).toBe("29ABCDE1234F1ZW");
    expect(withProfile(back, "vat_uk", new Set()).taxRegistration).toBe("GB123456789");
    // GST and its composition scheme ask the same GSTIN.
    expect(withProfile(gst, "gst_in_composition", new Set()).taxRegistration).toBe("29ABCDE1234F1ZW");
    // No tax asks none, and keeps the GSTIN for a way back.
    const none = withProfile(gst, "none", new Set());
    expect(none.taxRegistration).toBe("");
    expect(withProfile(none, "gst_in", new Set()).taxRegistration).toBe("29ABCDE1234F1ZW");
    // What is sent is the profile's own alone.
    expect(toRequest({ ...typedVat, currency: "GBP" }).tax_registration).toBe("GB123456789");
  });

  const none = new Set<keyof Answers>();

  it("takes the profile's currency, year and pricing", () => {
    const a = withProfile(startingAnswers("Asia/Kolkata"), "sales_tax_us", none);
    expect([a.taxProfile, a.currency, a.fyStartMonth, a.pricing]).toEqual(["sales_tax_us", "USD", 1, "exclusive"]);
  });

  it("keeps a currency and a year the owner set by hand", () => {
    const start = { ...startingAnswers("Asia/Kolkata"), currency: "AED", fyStartMonth: 7 };
    const a = withProfile(start, "vat_uk", new Set<keyof Answers>(["currency", "fyStartMonth"]));
    expect([a.currency, a.fyStartMonth]).toEqual(["AED", 7]);
  });

  it("keeps a chosen pricing only where the profile lets it be chosen", () => {
    const start = { ...startingAnswers("Asia/Kolkata"), pricing: "exclusive" as const };
    const touched = new Set<keyof Answers>(["pricing"]);
    expect(withProfile(start, "vat_uk", touched).pricing).toBe("exclusive");
    expect(withProfile({ ...start, pricing: "inclusive" }, "sales_tax_us", touched).pricing).toBe("exclusive");
  });

  it("leaves the currency alone under No tax, and does not change the answers it was given", () => {
    const start = startingAnswers("Europe/London");
    const a = withProfile(start, "none", none);
    expect([a.currency, a.fyStartMonth]).toEqual(["GBP", 4]);
    expect(start.taxProfile).toBe("vat_uk");
  });
});

describe("checkStep", () => {
  const zones = ["Asia/Kolkata", "Europe/London"];

  it.each<[string, Parameters<typeof checkStep>[0], Partial<Answers>, string | null]>([
    ["a filled venue", "venue", {}, null],
    ["no name", "venue", { name: "  " }, "name"],
    ["a name of 61 characters", "venue", { name: "a".repeat(61) }, "name"],
    ["a name of 60 characters in Devanagari", "venue", { name: "क".repeat(60) }, null],
    ["a legal name of 121 characters", "venue", { legalName: "a".repeat(121) }, "legal_name"],
    ["no currency", "venue", { currency: "" }, "currency"],
    ["a currency that is a word", "venue", { currency: "rupees" }, "currency"],
    ["no time zone", "venue", { timezone: "" }, "timezone"],
    ["a time zone not on the list", "venue", { timezone: "Mars/Olympus" }, "timezone"],
    ["no till name", "venue", { deviceName: " " }, "device_name"],
    // Where the venue is, in the Venue card's rules (ADR-601, ADR-602); none of it is needed.
    ["an address, a phone and an email", "venue", { address: "12, MG Road\r\n\r\nBengaluru 560001", phone: "080 4123 4567", email: "hello@fch.in" }, null],
    ["an address of four lines", "venue", { address: "a\nb\nc\nd" }, "address"],
    ["an address the printer cannot print", "venue", { address: "12 MG रोड" }, "address"],
    ["two phone numbers", "venue", { phone: "080 4123 4567 / 98450 12345" }, "phone"],
    ["an email with no domain", "venue", { email: "hello@" }, "email"],
    ["GST with its GSTIN", "taxes", {}, null],
    ["GST with a GSTIN in small letters", "taxes", { taxRegistration: "29abcde1234f1zw" }, null],
    ["GST with no GSTIN", "taxes", { taxRegistration: "" }, "tax_registration"],
    ["GST with a short GSTIN", "taxes", { taxRegistration: "29ABC" }, "tax_registration"],
    ["GST with a GSTIN that names no state", "taxes", { taxRegistration: "ABABCDE1234F1Z5" }, "tax_registration"],
    ["the composition scheme with its GSTIN", "taxes", { taxProfile: "gst_in_composition" }, null],
    ["the composition scheme with no GSTIN", "taxes", { taxProfile: "gst_in_composition", taxRegistration: "" }, "tax_registration"],
    ["the composition scheme with a VAT number", "taxes", { taxProfile: "gst_in_composition", taxRegistration: "GB123456789" }, "tax_registration"],
    ["VAT with no number", "taxes", { taxProfile: "vat_uk", taxRegistration: " " }, "tax_registration"],
    ["no tax needs no number", "taxes", { taxProfile: "none", taxRegistration: "" }, null],
    ["US sales tax needs no number", "taxes", { taxProfile: "sales_tax_us", taxRegistration: "" }, null],
    ["a financial year starting in month 13", "taxes", { fyStartMonth: 13 }, "fy_start_month"],
    ["a filled owner", "you", {}, null],
    ["no owner name", "you", { ownerName: "" }, "owner_name"],
    ["a PIN of five digits", "you", { pin: "24681", pinAgain: "24681" }, "owner_pin"],
    ["a PIN of nine digits", "you", { pin: "246813579", pinAgain: "246813579" }, "owner_pin"],
    ["a PIN with a letter", "you", { pin: "24681a", pinAgain: "24681a" }, "owner_pin"],
    ["a PIN typed differently the second time", "you", { pinAgain: "246814" }, "pin_again"],
    ["a PIN that is a run", "you", { pin: "345678", pinAgain: "345678" }, "owner_pin"],
    ["a PIN of one digit", "you", { pin: "999999", pinAgain: "999999" }, "owner_pin"],
  ])("%s", (_name, step, change, field) => {
    const problems = checkStep(step, { ...filled, ...change }, zones);
    expect(Object.keys(problems)).toEqual(field ? [field] : []);
  });

  // GST is the guess in India and VAT in the UK (guessProfile), and an owner
  // not registered for it gets out only by choosing No tax: each registration's
  // hint, always under its field, says so; the refusal is short, so a screen
  // reader does not hear the way out twice.
  // The owner's PIN is held to the rule every PIN is (EB-10), in the server's words.
  it("refuses an owner's PIN of one digit or a run, after its length", () => {
    expect(checkStep("you", { ...filled, pin: "345678", pinAgain: "345678" }, zones).owner_pin).toBe(weakPinMessage);
    expect(checkStep("you", { ...filled, pin: "1234", pinAgain: "1234" }, zones).owner_pin).toBe("Choose a PIN of 6 to 8 digits.");
  });

  it("points a venue that is not registered to No tax, in the hint", () => {
    for (const p of ["gst_in", "gst_in_composition", "vat_uk"] as const) expect(profiles[p].registration?.hint).toMatch(/Choose No tax above\.$/);
    expect(checkStep("taxes", { ...filled, taxRegistration: "" }, zones).tax_registration).toBe("Enter the venue's GSTIN.");
    expect(checkStep("taxes", { ...filled, taxProfile: "vat_uk", currency: "GBP", taxRegistration: "" }, zones).tax_registration).toBe(
      "Enter the venue's VAT number.",
    );
  });

  // What is wrong, said as what is wrong (SET-12): "29ABC" begins with two digits, and was told to.
  it.each<[string, string, string | null]>([
    ["nothing", "", "Enter the venue's GSTIN."],
    ["too short", "29ABC", "A GSTIN is 15 characters, and this has 5."],
    ["too long", "29ABCDE1234F1ZW5", "A GSTIN is 15 characters, and this has 16."],
    ["a space inside", "29ABCDE 1234F1Z", "A GSTIN is letters and digits only, with no spaces or dashes."],
    ["dashes", "29-ABCDE-1234F1Z5", "A GSTIN is letters and digits only, with no spaces or dashes."],
    ["no state first", "ABCDE1234F1Z529", "A GSTIN begins with its state's two digits, such as 29 for Karnataka."],
    ["one digit first", "2ABCDE1234F1Z5X", "A GSTIN begins with its state's two digits, such as 29 for Karnataka."],
    ["the right shape", "29ABCDE1234F1ZW", null],
    ["in small letters, with spaces round it", " 29abcde1234f1zw ", null],
    // Its check digit (ES-2, ADR-603): the audit's typo, and two characters swapped.
    ["a character wrong", "29ABCDE1234F1Z9", GSTIN_CHECK_WORDS],
    ["two characters swapped", "29ABCED1234F1ZW", GSTIN_CHECK_WORDS],
    // A state the tax engine takes (RS-9, ADR-722), before the check digit.
    ["no state's code", "99ABCDE1234F1ZP", GSTIN_STATE_WORDS],
    ["state 00, its check wrong too", "00ABCDE1234F1Z9", GSTIN_STATE_WORDS],
    ["other territory, 97", "97ABCDE1234F1ZT", null],
  ])("a GSTIN with %s", (_name, typed, says) => {
    expect(gstinProblem(typed)).toBe(says);
    for (const taxProfile of ["gst_in", "gst_in_composition"] as const) {
      expect(checkStep("taxes", { ...filled, taxProfile, taxRegistration: typed }, zones).tax_registration).toBe(says ?? undefined);
    }
  });

  it("keeps a GSTIN its check refuses only when the owner says so, and offers the box only then", () => {
    const typo = { ...filled, taxRegistration: "29ABCDE1234F1Z9" };
    expect(offersKeepGSTIN(typo)).toBe(true);
    expect(checkStep("taxes", typo, zones).tax_registration).toBe(GSTIN_CHECK_WORDS);
    expect(checkStep("taxes", { ...typo, keepGSTIN: true }, zones).tax_registration).toBeUndefined();
    expect(gstinProblem("29ABCDE1234F1Z9", true)).toBeNull();
    // Not for a true number, one of the wrong shape, or a profile that has no GSTIN.
    expect(offersKeepGSTIN(filled)).toBe(false);
    expect(offersKeepGSTIN({ ...filled, taxRegistration: "29ABC" })).toBe(false);
    expect(offersKeepGSTIN({ ...typo, taxProfile: "vat_uk" })).toBe(false);
    expect(offersKeepGSTIN({ ...typo, taxProfile: "gst_in_composition" })).toBe(true);
    // The box keeps the wrong shape no better: that is said as before.
    expect(gstinProblem("29ABC", true)).toBe("A GSTIN is 15 characters, and this has 5.");
  });

  it("keeps no GSTIN of a state that is none, and offers no box for one (RS-9, ADR-722)", () => {
    const nostate = { ...filled, taxRegistration: "99ABCDE1234F1Z9" };
    expect(offersKeepGSTIN(nostate)).toBe(false);
    expect(checkStep("taxes", { ...nostate, keepGSTIN: true }, zones).tax_registration).toBe(GSTIN_STATE_WORDS);
    expect(gstinProblem("99ABCDE1234F1ZP", true)).toBe(GSTIN_STATE_WORDS);
  });

  // Shown in capitals, kept in them, and only as long as the venue's numbers can carry: GST's
  // invoice number is 16 at most, and INV/26-27/000001 is 16; a January year's is INV/26/000001 (SET-15).
  const gstTooLong = "Keep it to 3 characters: under GST an invoice number is 16 at most, and what follows the prefix, /26-27/000001, is 13.";
  it.each<[string, string, TaxProfile, number, string | null]>([
    ["the default", "INV", "gst_in", 4, null],
    ["three letters under GST", "fch", "gst_in", 4, null],
    ["four under GST", "CAFE", "gst_in", 4, gstTooLong],
    ["four under the composition scheme", "CAFE", "gst_in_composition", 4, gstTooLong],
    ["six under GST with a January year", "CAFE01", "gst_in", 1, null],
    [
      "seven under GST with a January year",
      "CAFE012",
      "gst_in",
      1,
      "Keep it to 6 characters: under GST an invoice number is 16 at most, and what follows the prefix, /26/000001, is 10.",
    ],
    ["four with no tax", "CAFE", "none", 4, null],
    ["eight with no tax", "CAFE2026", "none", 4, null],
    ["nine with no tax", "CAFE20261", "none", 4, "Keep the prefix to 8 characters."],
    ["braces", "{x}", "none", 4, "A prefix cannot have { or } in it."],
    ["the credit notes' own", "cn", "gst_in", 4, "CN begins every credit note's number. Choose another prefix."],
    ["empty, which follows the series", "  ", "gst_in", 4, null],
  ])("an invoice prefix: %s", (_name, typed, taxProfile, fyStartMonth, says) => {
    expect(prefixProblem(typed, taxProfile, fyStartMonth)).toBe(says);
    const answers = { ...filled, taxProfile, fyStartMonth, taxRegistration: "29ABCDE1234F1ZW", invoicePrefix: typed };
    expect(checkStep("taxes", answers, zones).invoice_prefix).toBe(says ?? undefined);
  });

  it("knows how long a prefix may be, and keeps it as the server does", () => {
    const limits = [prefixLimit("gst_in", 4), prefixLimit("gst_in_composition", 4), prefixLimit("gst_in", 1), prefixLimit("none", 4), prefixLimit("vat_uk", 1)];
    expect(limits).toEqual([3, 3, 6, 8, 8]);
    expect(cleanPrefix(" fch ")).toBe("FCH");
  });

  it("takes any time zone where the browser has no list to check against", () => {
    expect(checkStep("venue", { ...filled, timezone: "Asia/Calcutta" })).toEqual({});
  });

  it("finds the first step with a problem, or none", () => {
    expect(firstProblem(filled)).toBeNull();
    expect(firstProblem({ ...filled, taxRegistration: "", ownerName: "" })?.step).toBe("taxes");
  });

  it("knows which step asks each field", () => {
    expect([stepOf("timezone"), stepOf("tax_registration"), stepOf("owner_pin"), stepOf("nonsense")]).toEqual(["venue", "taxes", "you", null]);
    // A refusal of the address from the server goes back to the venue step.
    expect([stepOf("address"), stepOf("phone"), stepOf("email")]).toEqual(["venue", "venue", "venue"]);
  });
});

describe("starterClassWords", () => {
  it("names the class the server makes for each profile, and where to change it (ES-1, ADR-602)", () => {
    expect(starterClassWords("gst_in")).toBe(
      "Your menu starts with one tax class, GST 5%: the rate most cafes and restaurants charge. Every dish takes it until you change it or add others in Settings, Tax and numbering.",
    );
    expect(starterClassWords("vat_uk")).toContain("one tax class, VAT 20%: the standard rate on food and drink served.");
    expect(starterClassWords("sales_tax_us")).toContain("one tax class, Sales tax: taxed at the rates where the venue is.");
    expect(starterClassWords("none")).toContain("one tax class, No tax: nothing is added to a price.");
    expect(starterClassWords("gst_in_composition")).toContain("one tax class, No tax: no GST is added under the scheme.");
  });

  it("says one for every profile the wizard offers", () => {
    for (const p of profileOrder) expect(starterClassWords(p)).toMatch(/^Your menu starts with one tax class, /);
  });
});

describe("toRequest", () => {
  it("sends the answers trimmed, as a terminal", () => {
    expect(toRequest({ ...filled, name: " Filter Coffee House ", currency: "inr", legalName: " " })).toEqual({
      name: "Filter Coffee House",
      currency: "INR",
      timezone: "Asia/Kolkata",
      fy_start_month: 4,
      tax_profile: "gst_in",
      tax_registration: "29ABCDE1234F1ZW",
      tax_pricing: "inclusive",
      owner_name: "Priya",
      owner_pin: "246813",
      device_name: "Counter 1",
      device_kind: "terminal",
    });
  });

  it("sends the address, phone and email as the server keeps them, and none of them when empty", () => {
    const req = toRequest({ ...filled, address: " 12,  MG Road\r\n\r\nBengaluru 560001\r\n", phone: " 080  4123 4567 ", email: " hello@fch.in " });
    expect(req).toMatchObject({ address: "12, MG Road\nBengaluru 560001", phone: "080 4123 4567", email: "hello@fch.in" });
    const none = toRequest({ ...filled, address: " \n ", phone: " ", email: "" });
    expect("address" in none || "phone" in none || "email" in none).toBe(false);
  });

  it("sends keep_gstin only for a number its check refuses that the owner kept (ADR-603)", () => {
    expect(toRequest({ ...filled, taxRegistration: "29ABCDE1234F1Z9", keepGSTIN: true }).keep_gstin).toBe(true);
    expect("keep_gstin" in toRequest({ ...filled, taxRegistration: "29ABCDE1234F1Z9" })).toBe(false);
    // A box left ticked from a number since mended is not sent.
    expect("keep_gstin" in toRequest({ ...filled, keepGSTIN: true })).toBe(false);
  });

  it("sends a legal name only when there is one", () => {
    expect(toRequest({ ...filled, legalName: "Filter Coffee House Pvt Ltd" }).legal_name).toBe("Filter Coffee House Pvt Ltd");
  });

  it("sends no registration and no pricing where the profile has neither", () => {
    const req = toRequest({ ...filled, taxProfile: "sales_tax_us", taxRegistration: "left over from GST", pricing: "inclusive" });
    expect("tax_registration" in req || "tax_pricing" in req).toBe(false);
  });

  it("sends the composition scheme's GSTIN and no pricing: nothing is added to a price (ADR-401)", () => {
    const req = toRequest({ ...filled, taxProfile: "gst_in_composition", pricing: "exclusive" });
    expect(req.tax_profile).toBe("gst_in_composition");
    expect(req.tax_registration).toBe("29ABCDE1234F1ZW");
    expect("tax_pricing" in req).toBe(false);
  });

  it("offers the composition scheme after GST", () => {
    expect(profileOrder.indexOf("gst_in_composition")).toBe(profileOrder.indexOf("gst_in") + 1);
    expect(profiles.gst_in_composition).toMatchObject({ label: "GST composition, India", currency: "INR", fyStartMonth: 4, pricingChoice: false });
  });

  it("never sends the wizard's own fields", () => {
    expect(Object.keys(toRequest(filled)).some((k) => k === "pin_again" || k === "invoice_prefix")).toBe(false);
  });
});

describe("finishSetup", () => {
  const host = "localhost:7777";

  it("makes the venue, pairs, signs in, and leaves a default prefix alone", async () => {
    const { d, calls, bodies } = deps();
    const stages: Stage[] = [];
    const out = await finishSetup(d, filled, notStarted, host, (p) => stages.push(p.stage));

    expect(out).toEqual({ progress: { stage: "done", made }, failure: null });
    expect(calls).toEqual(["POST /api/v1/setup", "pair ABCD-2345", "signIn stf_1 6 digits", "GET /api/v1/settings/numbering"]);
    expect(bodies["POST /api/v1/setup"]).toEqual(toRequest(filled));
    expect(stages).toEqual(["create", "pair", "pair", "sign_in", "sign_in", "prefix", "prefix", "done"]);
  });

  it("sets a prefix that was changed, in capitals, and nothing else about numbering", async () => {
    const { d, calls, bodies } = deps();
    await finishSetup(d, { ...filled, invoicePrefix: " fch " }, notStarted, host);

    expect(calls.at(-1)).toBe("PUT /api/v1/settings/numbering");
    expect(bodies["PUT /api/v1/settings/numbering"]).toEqual({
      invoice_series: "INV",
      credit_series: "CN",
      invoice_prefix: "FCH",
      credit_prefix: "CN",
      template: "{prefix}/{fy:short}/{seq:06d}",
      financial_year_start_month: 4,
      cash_rounding_step: 1,
      cash_rounding_rule: "half_even",
    });
  });

  // A try whose answer was lost is answered again for the same attempt, and only for it (SET-27).
  it("names its attempt, the same on every try, where it has one", async () => {
    const named = deps();
    await finishSetup({ ...named.d, attempt: "a1b2" }, filled, notStarted, host);
    expect(named.bodies["POST /api/v1/setup"]).toEqual({ ...toRequest(filled), attempt: "a1b2" });
    const unnamed = deps();
    await finishSetup(unnamed.d, filled, notStarted, host);
    expect(unnamed.bodies["POST /api/v1/setup"]).toEqual(toRequest(filled));
    expect(newAttempt()).toMatch(/^[0-9a-f]{32}$/);
    expect(newAttempt()).not.toBe(newAttempt());
  });

  it("asks nothing about numbering when the prefix is left empty", async () => {
    const { d, calls } = deps();
    await finishSetup(d, { ...filled, invoicePrefix: "  " }, notStarted, host);
    expect(calls).toHaveLength(3);
  });

  it("leaves the default alone when it is typed in small letters", async () => {
    const { d, calls } = deps();
    await finishSetup(d, { ...filled, invoicePrefix: "inv" }, notStarted, host);
    expect(calls.at(-1)).toBe("GET /api/v1/settings/numbering");
  });

  it.each<[string, string, Stage]>([
    ["making the venue", "POST /api/v1/setup", "create"],
    ["pairing", "pair ABCD-2345", "pair"],
    ["signing in", "signIn stf_1 6 digits", "sign_in"],
    ["reading the numbering", "GET /api/v1/settings/numbering", "prefix"],
  ])("stops where %s fails, and trying again carries on from there", async (_name, call, stage) => {
    const { d, calls } = deps({ [call]: new ApiError("network", "the server could not be reached") });
    const first = await finishSetup(d, filled, notStarted, host);

    expect(first.progress.stage).toBe(stage);
    expect(first.failure?.kind).toBe("retry");
    expect(first.progress.made).toEqual(stage === "create" ? null : made);

    const again = await finishSetup(d, filled, first.progress, host);
    expect(again).toEqual({ progress: { stage: "done", made }, failure: null });
    // The venue is made once and the code redeemed once, however many tries it took.
    expect(calls.filter((c) => c === "POST /api/v1/setup")).toHaveLength(1);
    expect(calls.filter((c) => c.startsWith("pair "))).toHaveLength(1);
    expect(calls.filter((c) => c.startsWith("signIn "))).toHaveLength(1);
  });

  it("does nothing when everything is already done", async () => {
    const { d, calls } = deps();
    const done: Progress = { stage: "done", made };
    expect(await finishSetup(d, filled, done, host)).toEqual({ progress: done, failure: null });
    expect(calls).toEqual([]);
  });

  it("fails, and does not pair, when asked to resume with no venue", async () => {
    const { d, calls } = deps();
    const out = await finishSetup(d, filled, { stage: "pair", made: null }, host);
    expect(out.failure).not.toBeNull();
    expect(calls).toEqual([]);
  });
});

describe("failureOf", () => {
  const host = "localhost:7777";

  it("sends a refused answer back to its field, as a sentence", () => {
    const f = failureOf("create", refusal("invalid_setup", 'timezone "Mars/Olympus": unknown time zone', 422, "timezone"), host);
    expect(f).toEqual({ kind: "field", field: "timezone", message: 'Timezone "Mars/Olympus": unknown time zone.' });
  });

  it("offers a retry for a refused answer that names no field the wizard asks", () => {
    expect(failureOf("create", refusal("invalid_setup", "the first device: too long", 422, "device_kind"), host).kind).toBe("retry");
  });

  it.each<[string, Stage, unknown, string]>([
    ["a venue someone else made", "create", refusal("already_set_up", "This venue is already set up.", 409), "taken"],
    ["a venue made without its code", "create", refusal("setup_no_code", "no code", 500), "no_code"],
    ["a browser that is not at the machine", "create", refusal("setup_not_here", "not here", 403), "retry"],
    ["a browser without the setup token", "create", refusal("setup_locked", "locked", 403), "locked"],
    ["too many tries", "create", refusal("rate_limited", "slow down", 429, null, 42_000), "retry"],
    ["a server that cannot be reached", "pair", new ApiError("timeout", "no answer"), "retry"],
    ["a code that has expired", "pair", refusal("invalid_pairing_code", "not valid", 400, "code"), "no_code"],
    ["a code for another kind of device", "pair", new WrongDeviceKind("kitchen", "terminal"), "no_code"],
    ["a sign-in the server refused", "sign_in", refusal("internal", "internal error", 500), "retry"],
    ["a prefix the server will not take", "prefix", refusal("invalid_setting", "Use capitals and digits.", 422, "invoice_prefix"), "prefix"],
    ["a prefix that could not be saved", "prefix", refusal("internal", "internal error", 500), "retry"],
    ["something that is not the server's", "create", new TypeError("x is undefined"), "retry"],
  ])("%s", (_name, stage, err, kind) => {
    const f = failureOf(stage, err, host);
    expect(f.kind).toBe(kind);
    expect(f.message).not.toBe("");
  });

  // Create sent and not answered: the venue may be made, so its answers are not offered back to
  // change, and Try again goes on with them (SET-36). A refusal the server did answer leaves them open.
  it("keeps Create's answers when Create was not answered, and only then", () => {
    for (const err of [new ApiError("network", "unreachable"), new ApiError("timeout", "no answer")]) {
      const f = failureOf("create", err, host);
      expect(f.kind).toBe("retry");
      expect(f.unanswered).toBe(true);
      expect(f.message).toMatch(/does not know whether the venue was made/);
      expect(f.message).toContain(host);
    }
    expect(failureOf("pair", new ApiError("network", "unreachable"), host).unanswered).toBeUndefined();
    expect(failureOf("create", refusal("rate_limited", "slow down", 429, null, 42_000), host).unanswered).toBeUndefined();
    expect(failureOf("create", refusal("internal", "internal error", 500), host).unanswered).toBeUndefined();
  });

  // The Windows installer has Open mez now to tick; a Mac's package opens setting up by itself,
  // and its link is root's to print (ADR-736, 8; ADR-738). Not said, the words are Windows', as before.
  it("says where setting up starts again in the server's system's words", () => {
    const windows = "Run the mez installer again and leave Open mez now ticked on its last page";
    expect(lockedWords("pc")).toContain(windows);
    expect(failureOf("create", refusal("setup_locked", "locked", 403), host).message).toBe(lockedWords("pc"));
    const mac = lockedWords("mac");
    expect(mac).toMatch(/^For the venue's safety, setting up starts from the installer\./);
    expect(mac).toContain("Open the mez package again");
    expect(mac).toContain("run sudo /Applications/mez.app/Contents/MacOS/mez setup-link and open the link it prints");
    expect(mac).not.toMatch(/ticked|Open mez now/);
    expect(failureOf("create", refusal("setup_locked", "locked", 403), host, "mac").message).toBe(mac);
  });

  // No installer in a container: the link is printed by a command where Docker is, and any browser may open it (ADR-739).
  it("says how to get the setup link in a container, never the installer", () => {
    const words = lockedWords("container");
    expect(words).toBe(
      "For the venue's safety, setting up starts from its setup link. On the computer Docker runs on, in the folder with mez's compose file, run docker compose exec mez /mez setup-link and open the link it prints.",
    );
    expect(words).not.toMatch(/installer|package|ticked|sudo/);
    expect(failureOf("create", refusal("setup_locked", "locked", 403), host, "container").message).toBe(words);
    expect(lockedTitle("container")).toBe("Open the setup link to set up");
    for (const place of ["pc", "mac"] as const) expect(lockedTitle(place)).toBe("Open mez from the installer to set up");
  });

  it("says where setting up starts in a Mac's words when the deps say it is one", async () => {
    const { d } = deps({ "POST /api/v1/setup": refusal("setup_locked", "locked", 403) });
    const out = await finishSetup({ ...d, place: "mac" }, filled, notStarted, host);
    expect(out.failure).toEqual({ kind: "locked", message: lockedWords("mac"), field: null });
    const again = deps({ "POST /api/v1/setup": refusal("setup_locked", "locked", 403) }).d;
    const inAContainer = await finishSetup({ ...again, place: "container" }, filled, notStarted, host);
    expect(inAContainer.failure).toEqual({ kind: "locked", message: lockedWords("container"), field: null });
  });

  // A browser that is not at the computer is told nothing of its system (ADR-738).
  it("sends a browser elsewhere to the computer in words that hold on each system", () => {
    for (const place of ["pc", "mac"] as const) {
      const words = failureOf("create", refusal("setup_not_here", "not here", 403), host, place).message;
      expect(words).toBe("The venue is set up on the computer mez runs on. Open mez there, from the mez icon or at localhost.");
    }
  });

  // In a container any browser may ask but one through a proxy, the relay or another site's page (ADR-739).
  it("sends a browser refused in a container to the link as it is printed", () => {
    const f = failureOf("create", refusal("setup_not_here", "not here", 403), host, "container");
    expect(f.kind).toBe("retry");
    expect(f.message).toBe(
      "The venue is set up from its setup link, opened straight at mez, not through a proxy. Open the link docker compose exec mez /mez setup-link prints.",
    );
  });

  it("says how long to wait, and where the server is", () => {
    expect(failureOf("create", refusal("rate_limited", "slow down", 429, null, 42_000), host).message).toContain("0:42");
    expect(failureOf("create", new ApiError("network", "unreachable"), host).message).toContain(host);
  });

  // The wizard is on the server's own computer: a lost answer is mez to look at there, not this
  // device's network (SET-21); and a venue made without this tab says where a code comes from (SET-16).
  it("says to look at mez on this computer when it did not answer, and how to pair when the venue is made", () => {
    const lost = failureOf("pair", new ApiError("network", "unreachable"), host).message;
    expect(lost).toBe("mez did not answer at localhost:7777. Check that it is still running on this computer, then try again.");
    expect(lost).not.toMatch(/network/);
    const taken = failureOf("create", refusal("already_set_up", "This venue is already set up.", 409), host);
    expect(taken).toEqual({ kind: "taken", message: takenWords, field: null });
    expect(takenWords).toMatch(/mez pair/);
  });

  it("says the venue is ready when only the prefix failed", () => {
    expect(failureOf("prefix", refusal("invalid_setting", "Use capitals and digits.", 422), host).message).toMatch(/venue is ready.*Use capitals and digits\./);
  });
});

// The heading over a stage of Create that stopped (SET-42): a Create not answered is headed as what
// happened, not as a failure, the venue being most often made; the rest as they were.
describe("creatingTitle", () => {
  const host = "localhost:7777";
  it.each([
    ["Create sent and not answered", failureOf("create", new ApiError("network", "unreachable"), host), false, "No answer from mez"],
    ["Create timed out", failureOf("create", new ApiError("timeout", "no answer"), host), false, "No answer from mez"],
    ["Create refused by a fault the server answered", failureOf("create", refusal("internal", "internal error", 500), host), false, "That did not work"],
    ["Create refused for too many tries", failureOf("create", refusal("rate_limited", "slow down", 429, null, 42_000), host), false, "That did not work"],
    ["the setup token missing", failureOf("create", refusal("setup_locked", "locked", 403), host), false, "Open mez from the installer to set up"],
    ["pairing not answered, the venue made", failureOf("pair", new ApiError("network", "unreachable"), host), true, "The venue is created"],
    ["only the prefix", failureOf("prefix", refusal("invalid_setting", "Use capitals.", 422), host), true, "Almost there"],
  ])("%s", (_name, failure, created, title) => {
    expect(creatingTitle(failure, created)).toBe(title);
  });

  // A container has no installer (ADR-739): the token missing is headed by its link there, and nothing else changes.
  it("heads the setup token missing in a container by its link", () => {
    const locked = failureOf("create", refusal("setup_locked", "locked", 403), host, "container");
    expect(creatingTitle(locked, false, "container")).toBe("Open the setup link to set up");
    expect(creatingTitle(locked, false, "mac")).toBe("Open mez from the installer to set up");
    const prefix = failureOf("prefix", refusal("invalid_setting", "Use capitals.", 422), host, "container");
    expect(creatingTitle(prefix, true, "container")).toBe("Almost there");
  });

  it("never heads a Create not answered as a failure, which its own words say is not known", () => {
    const lost = failureOf("create", new ApiError("network", "unreachable"), host);
    expect(lost.message).toMatch(/does not know whether the venue was made/);
    expect(creatingTitle(lost, false)).not.toMatch(/did not work/);
    // Nor in the words it heads: a screen reader says the heading, then the words, one after the other.
    expect(lost.message.toLowerCase().startsWith(creatingTitle(lost, false).toLowerCase())).toBe(false);
  });
});

// A lost answer settled (SET-41, ADR-729): the page that could not say whether the venue was made says
// it was, with these answers, before the steps after Create, whether the try was answered again or made it.
describe("a lost answer settled", () => {
  const host = "localhost:7777";
  const lost = failureOf("create", new ApiError("network", "unreachable"), host);
  const madeNow: Progress = { stage: "done", made };

  it.each([
    ["this tab's Create unanswered, then made", lost, notStarted, madeNow, true],
    ["unanswered, then made and stopped at pairing", lost, notStarted, { stage: "pair", made } as Progress, true],
    ["unanswered, and unanswered again", lost, notStarted, notStarted, false],
    ["the first try, nothing lost before it", null, notStarted, madeNow, false],
    ["a refusal the server answered", failureOf("create", refusal("internal", "internal error", 500), host), notStarted, madeNow, false],
    [
      "a lost answer at pairing, the venue made before it",
      failureOf("pair", new ApiError("network", "unreachable"), host),
      { stage: "pair", made } as Progress,
      madeNow,
      false,
    ],
  ])("%s", (_name, before, from, after, settles) => {
    expect(settlesALostAnswer(before, from, after)).toBe(settles);
  });

  const taken = failureOf("create", refusal("already_set_up", "This venue is already set up.", 409), host);
  it.each([
    ["this tab's Create unanswered, then told the venue is set up", lost, notStarted, taken, true],
    ["a second tab, with no lost Create of its own", null, notStarted, taken, false],
    ["unanswered, then refused for another reason", lost, notStarted, failureOf("create", refusal("internal", "internal error", 500), host), false],
    ["unanswered, then answered", lost, notStarted, null, false],
    ["unanswered, from a stage after Create", lost, { stage: "pair", made } as Progress, taken, false],
  ])("told it is set up after its own lost answer: %s", (_name, before, from, after, lostThenTaken) => {
    expect(takenAfterALostAnswer(before, from, after)).toBe(lostThenTaken);
  });

  it("says a venue was made here, perhaps with these answers, and points to the shortcut, where a second tab is told as ever", () => {
    expect(lostTakenWords("pc")).toBe(
      "A venue was made on this computer before mez stopped answering, perhaps with these answers, and this page cannot carry on with it. Open mez from its shortcut on this computer's desktop: where nothing is paired with the venue yet, it pairs this computer. Then sign in as the venue's owner.",
    );
    expect(lostTakenWords("pc")).not.toBe(takenWords);
  });

  // mez.app pairs nothing (ADR-735, 6): on a Mac the code is made in Terminal, as the daemon's account (ADR-738).
  it("points a Mac to mez pair in Terminal, never to a shortcut", () => {
    const words = lostTakenWords("mac");
    expect(words).toMatch(/^A venue was made on this Mac before mez stopped answering, perhaps with these answers/);
    expect(words).toContain("run sudo -u _mez /Applications/mez.app/Contents/MacOS/mez pair in Terminal");
    expect(words).toMatch(/Pair this device.*owner/);
    expect(words).not.toMatch(/shortcut|desktop|Windows/);
  });

  // No shortcut and no computer of mez's own in a container: the code is made by a command where Docker is (ADR-739).
  it("points a container to mez pair in the container, never to a shortcut or this computer", () => {
    const words = lostTakenWords("container");
    expect(words).toMatch(/^A venue was made before mez stopped answering, perhaps with these answers/);
    expect(words).toContain("run docker compose exec mez /mez pair on the computer Docker runs on");
    expect(words).toMatch(/Pair this device.*owner/);
    expect(words).not.toMatch(/shortcut|desktop|Windows|this computer|this Mac|sudo/);
  });

  it("leads the steps after Create with it, and only then", () => {
    expect(readyLead(false)).toBe("Your venue is ready. Four things more, if you have them to hand.");
    expect(readyLead(true)).toBe(
      "Your venue is made, with the answers you gave before mez stopped answering, and it is ready. Four things more, if you have them to hand.",
    );
  });
});

describe("currentZoneName", () => {
  it("gives a renamed zone its present name and leaves the rest alone", () => {
    expect([currentZoneName("Asia/Calcutta"), currentZoneName("Europe/London"), currentZoneName("")]).toEqual(["Asia/Kolkata", "Europe/London", ""]);
  });
});

describe("zoneOptions", () => {
  const at = new Date("2026-01-15T12:00:00Z");

  it("names a zone by its city, its time's name and its offset, the IANA name kept as the value (SET-8)", () => {
    const [kolkata] = zoneOptions(["Asia/Kolkata"], at);
    expect(kolkata?.value).toBe("Asia/Kolkata");
    expect(kolkata?.label).toMatch(/^Kolkata · .+ \(GMT\+5:30\)$/);
    expect(zoneOptions(["America/Argentina/Buenos_Aires"], at)[0]?.label).toMatch(/^Buenos Aires · /);
  });

  it("lists by city, so typing a city's first letters in the list finds it", () => {
    expect(zoneOptions(["Europe/London", "Asia/Kolkata", "America/New_York"], at).map((o) => o.value)).toEqual([
      "Asia/Kolkata",
      "Europe/London",
      "America/New_York",
    ]);
  });

  it("names a zone the browser does not know by its city alone", () => {
    expect(zoneOptions(["Not/A_Zone"], at)).toEqual([{ value: "Not/A_Zone", label: "A Zone" }]);
  });
});

describe("timezoneList", () => {
  it("holds the browser's own zone, even one the list spells another way", () => {
    const zones = timezoneList("Asia/Calcutta");
    if (zones.length > 0) expect(zones).toContain("Asia/Calcutta");
    expect(timezoneList("")).not.toContain("");
  });
});

describe("the steps after the venue is made", () => {
  it("are the printer, the backup, mez Cloud and more devices, in that order, and the last leaves", () => {
    expect(allSteps.map((s) => s.name)).toEqual(["Your venue", "Taxes and invoices", "You", "Printer", "Backup", "mez Cloud", "Another device"]);
    expect(nextAfter("printer")).toBe("backup");
    expect(nextAfter("backup")).toBe("cloud");
    expect(nextAfter("cloud")).toBe("ready");
    expect(nextAfter("ready")).toBeNull();
  });

  it("are numbered after the questions", () => {
    expect(indexOfAfter("printer")).toBe(3);
    expect(indexOfAfter("backup")).toBe(4);
    expect(indexOfAfter("cloud")).toBe(5);
    expect(indexOfAfter("ready")).toBe(6);
  });

  it("follow a refused prefix, where only it was left, and nothing else (SET-45)", () => {
    const made = { venue_id: 1 } as unknown as NonNullable<Progress["made"]>;
    expect(withoutPrefix({ stage: "prefix", made })).toEqual({ stage: "done", made });
    expect(withoutPrefix({ stage: "sign_in", made })).toEqual({ stage: "sign_in", made });
    expect(withoutPrefix({ stage: "prefix", made: null })).toEqual({ stage: "prefix", made: null });
    expect(withoutPrefix(notStarted)).toBe(notStarted);
  });

  it("say which can be passed over before they are reached", () => {
    expect(allSteps.filter((s) => "optional" in s && s.optional).map((s) => s.key)).toEqual(["printer", "backup", "cloud"]);
  });
});

describe("pricingWords", () => {
  // An example beats a definition (S2), but only where it is the venue's own:
  // its tax and its currency, the rate said, never one guessed for it.
  it("shows a coffee under GST in rupees", () => {
    expect(pricingWords("gst_in", "INR")).toEqual({
      inclusive: "A ₹190.00 coffee costs the guest ₹190.00, the GST in it.",
      exclusive: "A ₹190.00 coffee at 5% GST is ₹199.50 on the bill.",
    });
  });

  it("shows a coffee under VAT in pounds", () => {
    expect(pricingWords("vat_uk", "GBP")).toEqual({
      inclusive: "A £3.50 coffee costs the guest £3.50, the VAT in it.",
      exclusive: "A £3.50 coffee at 20% VAT is £4.20 on the bill.",
    });
  });

  it("says it plainly where the currency is not the tax's own, or there is no choice", () => {
    const plain = { inclusive: "The menu price is what the guest pays.", exclusive: "Tax goes on top of the menu price at the till." };
    expect(pricingWords("gst_in", "USD")).toEqual(plain);
    expect(pricingWords("vat_uk", "INR")).toEqual(plain);
    expect(pricingWords("sales_tax_us", "USD")).toEqual(plain);
    expect(pricingWords("none", "INR")).toEqual(plain);
  });
});
