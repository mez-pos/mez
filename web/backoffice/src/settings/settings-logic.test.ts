import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import {
  DEFAULT_SECTION,
  FSSAI_WORDS,
  MAX_LEGAL_NAME,
  MAX_NAME,
  SETTINGS_SECTIONS,
  asksFSSAI,
  builtSectionFor,
  relatedScreens,
  problemOf,
  timezoneNames,
  toVenueInput,
  venueChanged,
  venueFormFrom,
  venueProblem,
} from "./settings-logic";

const venue = {
  name: "Cafe",
  legal_name: "Cafe Pvt Ltd",
  currency: "INR",
  timezone: "Asia/Kolkata",
  fssai: "",
  address: "12, 100 Feet Road\nBengaluru 560038",
  phone: "080 4123 4567",
  email: "",
};

describe("the sections", () => {
  it("have distinct ids and paths under /settings", () => {
    expect(new Set(SETTINGS_SECTIONS.map((s) => s.id)).size).toBe(SETTINGS_SECTIONS.length);
    expect(new Set(SETTINGS_SECTIONS.map((s) => s.path)).size).toBe(SETTINGS_SECTIONS.length);
    for (const s of SETTINGS_SECTIONS) expect(s.path).toBe(`/settings/${s.id}`);
  });
  it("start at the venue, which is built", () => {
    expect(DEFAULT_SECTION.id).toBe("venue");
    expect(DEFAULT_SECTION.built).toBe(true);
  });
  it("name a built section by its path, and no other", () => {
    expect(builtSectionFor("/settings/venue")?.id).toBe("venue");
    expect(builtSectionFor("/settings/tax")?.id).toBe("tax");
    expect(builtSectionFor("/settings/shifts")?.id).toBe("shifts");
    expect(builtSectionFor("/settings/backup")?.id).toBe("backup");
    expect(builtSectionFor("/settings/stations")).toBeNull(); // stations and courses are in the menu
    expect(builtSectionFor("/settings/nothing")).toBeNull();
    expect(builtSectionFor("/settings")).toBeNull();
  });
});

describe("the venue form", () => {
  it("is what the server holds", () => {
    expect(venueFormFrom(venue)).toEqual({
      name: "Cafe",
      legalName: "Cafe Pvt Ltd",
      timezone: "Asia/Kolkata",
      fssai: "",
      address: "12, 100 Feet Road\nBengaluru 560038",
      phone: "080 4123 4567",
      email: "",
    });
  });
  it("sends what the server keeps, in its field names", () => {
    expect(
      toVenueInput({
        name: "  Blue Door ",
        legalName: " Blue Door LLP ",
        timezone: " Europe/London ",
        fssai: " 112 2334 4556 677 ",
        address: " 12,  100 Feet Road \r\n\r\n Bengaluru 560038\r\n",
        phone: " +91  80 4123 4567 ",
        email: " hello@bluedoor.in ",
      }),
    ).toEqual({
      name: "Blue Door",
      legal_name: "Blue Door LLP",
      timezone: "Europe/London",
      fssai: "11223344556677",
      address: "12, 100 Feet Road\nBengaluru 560038",
      phone: "+91 80 4123 4567",
      email: "hello@bluedoor.in",
    });
  });
  it("is changed only by a real difference, not by stray spaces", () => {
    const saved = venueFormFrom(venue);
    expect(venueChanged(saved, saved)).toBe(false);
    expect(venueChanged({ ...saved, name: "  Cafe  " }, saved)).toBe(false);
    expect(venueChanged({ ...saved, name: "Cafe 2" }, saved)).toBe(true);
    expect(venueChanged({ ...saved, legalName: "" }, saved)).toBe(true);
    expect(venueChanged({ ...saved, timezone: "Europe/London" }, saved)).toBe(true);
    expect(venueChanged({ ...saved, fssai: "11223344556677" }, saved)).toBe(true);
    // The certificate's spaces are not a change.
    const licensed = { ...saved, fssai: "11223344556677" };
    expect(venueChanged({ ...licensed, fssai: "112 2334 4556 677" }, licensed)).toBe(false);
    // Nor are a blank line or a doubled space the server would not keep.
    expect(venueChanged({ ...saved, address: "12, 100 Feet Road\r\n\r\nBengaluru  560038\n" }, saved)).toBe(false);
    expect(venueChanged({ ...saved, phone: " 080  4123 4567" }, saved)).toBe(false);
    expect(venueChanged({ ...saved, address: "12, 100 Feet Road" }, saved)).toBe(true);
    expect(venueChanged({ ...saved, phone: "" }, saved)).toBe(true);
    expect(venueChanged({ ...saved, email: "hello@cafe.in" }, saved)).toBe(true);
  });
  it("asks for an FSSAI number of a venue in rupees, or one that has a number to clear", () => {
    expect(asksFSSAI(venue)).toBe(true);
    expect(asksFSSAI({ ...venue, currency: "GBP" })).toBe(false);
    expect(asksFSSAI({ ...venue, currency: "GBP", fssai: "11223344556677" })).toBe(true);
  });
});

describe("what is refused before asking the server", () => {
  const ok = venueFormFrom(venue);
  it("lets a good form through, with no legal name", () => {
    expect(venueProblem(ok)).toBeNull();
    expect(venueProblem({ ...ok, legalName: "" })).toBeNull();
  });
  it("refuses no name, and a name that is only spaces", () => {
    expect(venueProblem({ ...ok, name: "" })).toEqual({ field: "name", message: "Give the venue a name." });
    expect(venueProblem({ ...ok, name: "   " })?.field).toBe("name");
  });
  it("counts characters, not bytes", () => {
    expect(venueProblem({ ...ok, name: "a".repeat(MAX_NAME) })).toBeNull();
    expect(venueProblem({ ...ok, name: "a".repeat(MAX_NAME + 1) })?.field).toBe("name");
    // 60 Devanagari letters are 180 bytes and 60 characters.
    expect(venueProblem({ ...ok, name: "स".repeat(MAX_NAME) })).toBeNull();
    // An emoji is two UTF-16 units and one character.
    expect(venueProblem({ ...ok, name: "\u{1F600}".repeat(MAX_NAME) })).toBeNull();
    expect(venueProblem({ ...ok, legalName: "a".repeat(MAX_LEGAL_NAME + 1) })?.field).toBe("legal_name");
  });
  it("refuses no timezone", () => {
    expect(venueProblem({ ...ok, timezone: " " })).toEqual({ field: "timezone", message: "Choose a timezone, like Asia/Kolkata." });
  });
  it("takes an FSSAI number of 14 digits, spaced or not, or none", () => {
    expect(venueProblem({ ...ok, fssai: "11223344556677" })).toBeNull();
    expect(venueProblem({ ...ok, fssai: "112 2334 4556 677" })).toBeNull();
    expect(venueProblem({ ...ok, fssai: "  " })).toBeNull();
  });
  it("refuses an FSSAI number that is not 14 digits, in the server's words", () => {
    for (const bad of ["1122334455667", "112233445566778", "1122334455667A", "29ABCDE1234F1ZW", "11223-344556677"]) {
      expect(venueProblem({ ...ok, fssai: bad })).toEqual({ field: "fssai", message: FSSAI_WORDS });
    }
  });
  it("refuses an address, a phone or an email under its own field, in the server's words", () => {
    expect(venueProblem({ ...ok, address: "a\nb\nc\nd" })).toEqual({ field: "address", message: "Keep the address to 3 lines." });
    expect(venueProblem({ ...ok, phone: "call us" })?.field).toBe("phone");
    expect(venueProblem({ ...ok, email: "hello@" })?.field).toBe("email");
    expect(venueProblem({ ...ok, address: "", phone: "", email: "" })).toBeNull();
  });
  it("reports the first problem, name before the rest, as the server does", () => {
    const bad = { name: "", legalName: "a".repeat(MAX_LEGAL_NAME + 1), timezone: "", fssai: "1", address: "a\nb\nc\nd", phone: "x", email: "x" };
    expect(venueProblem(bad)?.field).toBe("name");
    expect(venueProblem({ ...ok, fssai: "1", address: "a\nb\nc\nd", phone: "x" })?.field).toBe("fssai");
    expect(venueProblem({ ...ok, address: "a\nb\nc\nd", phone: "x", email: "x" })?.field).toBe("address");
    expect(venueProblem({ ...ok, phone: "x", email: "x" })?.field).toBe("phone");
  });
});

describe("a failed request", () => {
  it("puts the server's words under the field they are about", () => {
    expect(problemOf(new ApiError("invalid_setting", "That is not a timezone name.", 422, "timezone"))).toEqual({
      field: "timezone",
      message: "That is not a timezone name.",
    });
    expect(problemOf(new ApiError("invalid_setting", "Give the venue a name.", 422, "name")).field).toBe("name");
    expect(problemOf(new ApiError("invalid_setting", "Too long.", 422, "legal_name")).field).toBe("legal_name");
  });
  it("puts a refusal about no field of this form in the footer", () => {
    expect(problemOf(new ApiError("venue_not_found", "No such venue.", 404))).toEqual({ field: null, message: "No such venue." });
    expect(problemOf(new ApiError("invalid_setting", "x", 422, "currency")).field).toBeNull();
  });
  it("says what a missing permission means", () => {
    expect(problemOf(new ApiError("forbidden", "x", 403, "settings.edit")).message).toMatch(/change the venue's settings/);
  });
  it("says when the server cannot be reached, and keeps the words plain for anything else", () => {
    expect(problemOf(new ApiError("network", "fetch failed")).message).toMatch(/Can't reach the mez server/);
    expect(problemOf(new ApiError("timeout", "slow")).message).toMatch(/Can't reach the mez server/);
    expect(problemOf(new Error("boom"))).toEqual({ field: null, message: "Something went wrong. Try again." });
  });
});

describe("the timezone suggestions", () => {
  it("are the browser's list when it has one", () => {
    expect(timezoneNames({ supportedValuesOf: () => ["Asia/Kolkata", "UTC"] })).toEqual(["Asia/Kolkata", "UTC"]);
  });
  it("fall back to a short list where it has none, or it throws", () => {
    for (const intl of [
      {},
      { supportedValuesOf: () => [] },
      {
        supportedValuesOf: () => {
          throw new RangeError("no");
        },
      },
    ]) {
      const names = timezoneNames(intl);
      expect(names).toContain("Asia/Kolkata");
      expect(names.length).toBeGreaterThan(5);
    }
  });
});

describe("the screens the rail links out to", () => {
  it("lists those the staff member may open", () => {
    expect(relatedScreens(["settings.edit", "device.manage"]).map((r) => r.path)).toEqual(["/printers", "/devices", "/floor"]);
    expect(relatedScreens(["settings.edit"]).map((r) => r.id)).toEqual(["printers", "floor"]);
    expect(relatedScreens([])).toEqual([]);
  });
});
