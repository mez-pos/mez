import { describe, expect, it } from "vitest";
import { draftOf, noBuyer } from "./buyer-logic";
import { MAX_OFFER_CHARS, MIN_OFFER_CHARS, forgetWords, offerDetail, offerQuery, offersShown, pickLoses, startsWithTyped } from "./buyer-offers";

const acme = { name: "Acme Foods Pvt Ltd", registration: "27AAACB1234C1ZF", address: ["14 MG Road", "Pune 411001"] };
const traders = { name: "Acme Traders", registration: "29AABCT1234C1ZS" };

describe("offerQuery", () => {
  it("asks once two characters are typed, as the server answers nobody for fewer", () => {
    expect(MIN_OFFER_CHARS).toBe(2);
    expect(offerQuery("ac")).toBe("ac");
    expect(offerQuery("27")).toBe("27");
  });

  it("asks nothing for nothing, a letter, or spaces", () => {
    for (const typed of ["", " ", "a", " a ", "  "]) expect(offerQuery(typed)).toBeNull();
  });

  it("counts characters as a person does, not as the machine stores them", () => {
    // One emoji is two units to the machine and one character to a person.
    expect("😀".length).toBe(2);
    expect(offerQuery("😀")).toBeNull();
    expect(offerQuery("😀a")).toBe("😀a");
    expect(offerQuery("é")).toBeNull();
    expect(offerQuery("éc")).toBe("éc");
  });

  it("asks with the spaces a cashier leaves tidied away", () => {
    expect(offerQuery("  Acme   Foods ")).toBe("Acme Foods");
    expect(offerQuery(" 27 aaacb ")).toBe("27 aaacb");
  });

  it("asks nothing past the longest a name can be", () => {
    expect(offerQuery("a".repeat(MAX_OFFER_CHARS))).not.toBeNull();
    expect(offerQuery("a".repeat(MAX_OFFER_CHARS + 1))).toBeNull();
  });
});

describe("startsWithTyped", () => {
  it("is the server's rule: the start of the name in either case, or of the number as kept", () => {
    expect(startsWithTyped(acme, "ac")).toBe(true);
    expect(startsWithTyped(acme, "ACME foods")).toBe(true);
    expect(startsWithTyped(acme, "27")).toBe(true);
    expect(startsWithTyped(acme, "27 aaacb")).toBe(true);
  });

  it("is not a middle, another start, or too little", () => {
    expect(startsWithTyped(acme, "Foods")).toBe(false);
    expect(startsWithTyped(acme, "zz")).toBe(false);
    expect(startsWithTyped(acme, "29")).toBe(false);
    expect(startsWithTyped(acme, "a")).toBe(false);
    expect(startsWithTyped(acme, "")).toBe(false);
  });

  it("holds for a buyer with no number", () => {
    expect(startsWithTyped({ name: "Priya Raman" }, "pr")).toBe(true);
    expect(startsWithTyped({ name: "Priya Raman" }, "27")).toBe(false);
  });
});

describe("offersShown", () => {
  it("offers who the till was given, in the order given", () => {
    expect(offersShown([acme, traders], { ...noBuyer, name: "ac" }, "ac")).toEqual([acme, traders]);
  });

  it("never shows an older answer under what is typed now", () => {
    // The list for "acme" is still in hand for a moment after the box says something else.
    expect(offersShown([acme, traders], { ...noBuyer, name: "zz" }, "zz")).toEqual([]);
    expect(offersShown([acme, traders], { ...noBuyer, registration: "29" }, "29")).toEqual([traders]);
    expect(offersShown([acme, traders], { ...noBuyer, name: "acme t" }, "acme t")).toEqual([traders]);
    expect(offersShown([acme, traders], { ...noBuyer, name: "a" }, "a")).toEqual([]);
  });

  it("does not offer the buyer the boxes already hold: picked, there is nothing left to pick", () => {
    expect(offersShown([acme, traders], draftOf(acme), "Acme")).toEqual([traders]);
    // As a cashier would have it after tidying: the same buyer still.
    expect(offersShown([acme], { name: " Acme Foods Pvt Ltd ", registration: "27aaacb1234c1zf", address: "14 MG Road\nPune 411001\n" }, "Acme")).toEqual([]);
  });

  it("still offers a buyer the boxes hold only in part", () => {
    expect(offersShown([acme], { ...draftOf(acme), address: "" }, "Acme")).toEqual([acme]);
  });

  it("is nobody for nobody", () => {
    expect(offersShown([], { ...noBuyer, name: "zz" }, "zz")).toEqual([]);
  });
});

describe("offerDetail", () => {
  it("is the number under the order's word for it, then where they are", () => {
    expect(offerDetail(acme, "GSTIN")).toBe("GSTIN 27AAACB1234C1ZF · 14 MG Road");
  });

  it("is the number alone for a buyer with no address, and with no word sent", () => {
    expect(offerDetail(traders, "GSTIN")).toBe("GSTIN 29AABCT1234C1ZS");
    expect(offerDetail(traders, undefined)).toBe("29AABCT1234C1ZS");
    expect(offerDetail(traders, "")).toBe("29AABCT1234C1ZS");
    expect(offerDetail({ ...traders, address: [] }, "GSTIN")).toBe("GSTIN 29AABCT1234C1ZS");
    expect(offerDetail({ ...traders, address: ["  "] }, "GSTIN")).toBe("GSTIN 29AABCT1234C1ZS");
  });
});

describe("pickLoses", () => {
  it("is false when only the box being typed in holds anything", () => {
    expect(pickLoses({ ...noBuyer, name: "ac" }, "name", acme)).toBe(false);
    expect(pickLoses({ ...noBuyer, registration: "27" }, "registration", acme)).toBe(false);
  });

  it("is true when another box holds what the picked buyer does not", () => {
    expect(pickLoses({ name: "ac", registration: "", address: "22 Church Street" }, "name", acme)).toBe(true);
    expect(pickLoses({ name: "Priya Raman", registration: "27", address: "" }, "registration", acme)).toBe(true);
    expect(pickLoses({ name: "ac", registration: "29AABCT1234C1ZS", address: "" }, "name", acme)).toBe(true);
  });

  it("is false when the other boxes already say what the picked buyer does", () => {
    expect(pickLoses({ name: "ac", registration: "27aaacb1234c1zf", address: "14 MG Road\nPune 411001" }, "name", acme)).toBe(false);
  });
});

describe("forgetWords", () => {
  it("says who, and that their invoices stay", () => {
    expect(forgetWords(acme)).toBe("Forget Acme Foods Pvt Ltd? The till stops offering them. Their invoices stay as they are.");
  });
});
