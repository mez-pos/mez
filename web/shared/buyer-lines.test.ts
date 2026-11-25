import { describe, expect, it } from "vitest";
import { buyerLines, buyerRegistration } from "./buyer-lines";

const acme = { name: "Acme Foods Pvt Ltd", registration: "27AAACB1234C1ZF", address: ["14 MG Road", "Pune 411001"] };

describe("buyerRegistration", () => {
  it("is the number under the word the server sent for it", () => {
    expect(buyerRegistration(acme, "GSTIN")).toBe("GSTIN 27AAACB1234C1ZF");
    expect(buyerRegistration({ name: "Acme Ltd", registration: "GB123456789" }, "VAT No.")).toBe("VAT No. GB123456789");
  });

  it("is the number alone where no word came with it, and never a word of its own", () => {
    expect(buyerRegistration(acme, undefined)).toBe("27AAACB1234C1ZF");
    expect(buyerRegistration(acme, "")).toBe("27AAACB1234C1ZF");
  });

  it("is nothing for a buyer with no number, whatever word came", () => {
    expect(buyerRegistration({ name: "Priya Nair" }, "GSTIN")).toBeNull();
    expect(buyerRegistration({ name: "Priya Nair", registration: "" }, "GSTIN")).toBeNull();
  });
});

describe("buyerLines", () => {
  it("is the registration, then the address a line to a line, as the paper prints them", () => {
    expect(buyerLines(acme, "GSTIN")).toEqual(["GSTIN 27AAACB1234C1ZF", "14 MG Road", "Pune 411001"]);
  });

  it("is nothing under a name alone", () => {
    expect(buyerLines({ name: "Priya Nair" }, "GSTIN")).toEqual([]);
    expect(buyerLines({ name: "Priya Nair", address: [] }, undefined)).toEqual([]);
  });

  it("leaves out an empty line, and does not change the snapshot", () => {
    const address = ["14 MG Road", "  ", "Pune 411001"];
    expect(buyerLines({ name: "Priya Nair", address }, undefined)).toEqual(["14 MG Road", "Pune 411001"]);
    expect(address).toEqual(["14 MG Road", "  ", "Pune 411001"]);
  });
});
