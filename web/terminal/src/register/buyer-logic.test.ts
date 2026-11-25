import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import { accessWords, billedToLabel, buyerAccess, buyerFailure, buyerOf, draftChanged, draftOf, invoicedWords, noBuyer, sameBuyer } from "./buyer-logic";
import { failureOf } from "./order-messages";

const acme = { name: "Acme Foods Pvt Ltd", registration: "27AAACB1234C1ZF", address: ["14 MG Road", "Pune 411001"] };

describe("buyerAccess", () => {
  const cases: [string, { status: "open" | "held" | "settling" | "closed" | "reopened"; invoiced: boolean }, string][] = [
    ["an open order", { status: "open", invoiced: false }, "edit"],
    ["a bill part paid", { status: "settling", invoiced: false }, "edit"],
    ["a bill reopened before any invoice", { status: "reopened", invoiced: false }, "edit"],
    ["an invoiced bill kept open at its table", { status: "open", invoiced: true }, "invoiced"],
    ["an invoiced bill, reopened", { status: "reopened", invoiced: true }, "invoiced"],
    ["a closed bill with its invoice", { status: "closed", invoiced: true }, "invoiced"],
    ["a bill closed at nothing", { status: "closed", invoiced: false }, "closed"],
    ["a saved order", { status: "held", invoiced: false }, "held"],
  ];
  it.each(cases)("%s", (_name, order, want) => {
    expect(buyerAccess(order)).toBe(want);
  });

  it("has words for each bill that takes no buyer, and none for one that does", () => {
    expect(accessWords("edit")).toBeNull();
    expect(accessWords("invoiced")).toBe(invoicedWords);
    expect(accessWords("invoiced", true)).toBe("This bill is invoiced. To change who it is to, credit it in full and ring it again.");
    expect(accessWords("edit", true)).toBeNull();
    expect(accessWords("held")).toBe("This order is saved. Take it up again first, then name the buyer.");
    expect(accessWords("closed")).toMatch(/closed/);
  });
});

describe("draftOf and buyerOf", () => {
  it("opens empty for a bill to nobody", () => {
    expect(draftOf(undefined)).toEqual(noBuyer);
  });

  it("opens on the buyer the order names, the address a line to a line", () => {
    expect(draftOf(acme)).toEqual({ name: "Acme Foods Pvt Ltd", registration: "27AAACB1234C1ZF", address: "14 MG Road\nPune 411001" });
    expect(draftOf({ name: "Priya Raman" })).toEqual({ name: "Priya Raman", registration: "", address: "" });
  });

  it("sends what was typed tidied: no empty line, no number or address that is not there", () => {
    expect(buyerOf({ name: "  Acme Foods Pvt Ltd ", registration: " 27aaacb1234c1zf ", address: " 14 MG Road \n\n  \nPune 411001\n" })).toEqual({
      name: "Acme Foods Pvt Ltd",
      registration: "27aaacb1234c1zf",
      address: ["14 MG Road", "Pune 411001"],
    });
    expect(buyerOf({ name: "Priya Raman", registration: "  ", address: "\n" })).toEqual({ name: "Priya Raman" });
  });

  it("sends back a number the sheet drew no box for: a changed name never drops it", () => {
    const old = { name: "Acme", registration: "27AAACB1234C1ZF" };
    expect(buyerOf({ ...draftOf(old), name: "Acme Foods" })).toEqual({ name: "Acme Foods", registration: "27AAACB1234C1ZF" });
  });

  it("does not cut what is too long or too many: the server says so under the box", () => {
    expect(buyerOf({ name: "Acme", registration: "", address: "a\nb\nc\nd" }).address).toEqual(["a", "b", "c", "d"]);
  });
});

describe("draftChanged", () => {
  it("is false for the order's own buyer as it opened, and for nothing typed on a bill to nobody", () => {
    expect(draftChanged(draftOf(acme), acme)).toBe(false);
    expect(draftChanged(noBuyer, undefined)).toBe(false);
    expect(draftChanged({ ...noBuyer, name: "  ", address: "\n" }, undefined)).toBe(false);
  });

  it("is true once a name, a number or a line differs", () => {
    expect(draftChanged({ ...draftOf(acme), name: "Acme Foods" }, acme)).toBe(true);
    expect(draftChanged({ ...draftOf(acme), registration: "" }, acme)).toBe(true);
    expect(draftChanged({ ...draftOf(acme), address: "14 MG Road" }, acme)).toBe(true);
    expect(draftChanged({ ...noBuyer, name: "P" }, undefined)).toBe(true);
    expect(draftChanged({ ...noBuyer, registration: "27AAACB1234C1ZF" }, undefined)).toBe(true);
  });

  it("does not count what the server tidies away as a change: spaces, a blank line, the number's case", () => {
    expect(draftChanged({ name: " Acme Foods Pvt Ltd ", registration: "27AAACB1234C1ZF ", address: "14 MG Road\n\nPune 411001\n" }, acme)).toBe(false);
    expect(draftChanged({ ...draftOf(acme), registration: "27aaacb1234c1zf" }, acme)).toBe(false);
    expect(draftChanged({ ...draftOf(acme), registration: "27 AAACB 1234 C1ZF" }, acme)).toBe(false);
    expect(draftChanged({ ...draftOf(acme), name: "Acme  Foods   Pvt Ltd" }, acme)).toBe(false);
    expect(draftChanged({ ...draftOf(acme), address: "14  MG Road\nPune 411001" }, acme)).toBe(false);
  });

  it("opens unchanged on a buyer whose number the order has no word for", () => {
    const old = { name: "Acme", registration: "27AAACB1234C1ZF" };
    expect(draftChanged(draftOf(old), old)).toBe(false);
  });
});

describe("sameBuyer", () => {
  it("tells the buyer another screen named from the one this sheet opened on", () => {
    expect(sameBuyer(acme, { ...acme })).toBe(true);
    expect(sameBuyer(undefined, undefined)).toBe(true);
    expect(sameBuyer(acme, undefined)).toBe(false);
    expect(sameBuyer(acme, { ...acme, name: "Acme Foods" })).toBe(false);
    expect(sameBuyer(acme, { ...acme, address: ["14 MG Road"] })).toBe(false);
    expect(sameBuyer({ name: "Priya Raman" }, { name: "Priya Raman", registration: "27AAACB1234C1ZF" })).toBe(false);
  });
});

describe("buyerFailure", () => {
  // As the ticket's queue rejects: the till's words, the server's refusal as the cause.
  const refused = (code: string, message: string, field: string | null, status = 422) => {
    const cause = new ApiError(code as never, message, status, field);
    return new Error(failureOf(cause), { cause });
  };

  it("puts the server's words under the box they are about", () => {
    expect(
      buyerFailure(refused("buyer_registration_invalid", "That number does not look right. Check it with the buyer and key it again.", "registration"), true),
    ).toEqual({
      field: "registration",
      text: "That number does not look right. Check it with the buyer and key it again.",
    });
    expect(buyerFailure(refused("buyer_name_invalid", "Give the buyer's name: up to 100 characters, on one line.", "name"), true).field).toBe("name");
    expect(buyerFailure(refused("buyer_address_invalid", "The address is up to 3 lines of 48 characters.", "address"), true).field).toBe("address");
    expect(buyerFailure(refused("buyer_is_seller", "That is this venue's own number, not the buyer's.", "registration"), true).field).toBe("registration");
    expect(buyerFailure(refused("buyer_registration_not_taken", "A buyer has no tax number at this venue.", "registration"), true).field).toBe("registration");
  });

  it("goes by the code, not by the field the server sent with it", () => {
    expect(buyerFailure(refused("buyer_name_invalid", "Give the buyer's name.", null), true).field).toBe("name");
    expect(buyerFailure(refused("buyer_address_invalid", "The address is up to 3 lines.", "somewhere"), true).field).toBe("address");
  });

  it("says a number's refusal at the foot when the sheet drew no box for a number", () => {
    expect(buyerFailure(refused("buyer_registration_not_taken", "A buyer has no tax number at this venue.", "registration"), false)).toEqual({
      field: null,
      text: "A buyer has no tax number at this venue.",
    });
    expect(buyerFailure(refused("buyer_name_invalid", "Give the buyer's name.", "name"), false).field).toBe("name");
  });

  it("says why an invoiced bill takes no buyer, and what to do", () => {
    expect(buyerFailure(refused("order_invoiced", "db: in transaction: order is invoiced", "buyer.set", 409), true)).toEqual({
      field: null,
      text: invoicedWords,
    });
  });

  it("never shows the server's insides: another refusal is in the till's words, under no box", () => {
    const got = buyerFailure(refused("invalid_buyer", "order: invalid buyer: projecting", null), true);
    expect(got.field).toBeNull();
    expect(got.text).toBe("The server refused this buyer. Check the name, the number and the address.");
    expect(buyerFailure(refused("no_buyer", "order: no buyer", "buyer.cleared", 409), true)).toEqual({
      field: null,
      text: "Nobody is named on this bill any more.",
    });
    expect(buyerFailure(refused("order_held", "held", "buyer.set", 409), true)).toEqual({ field: null, text: "This order is saved. Resume it to carry on." });
  });

  it("shows no message of a code it does not know, a buyer's or not, and puts it under no box", () => {
    expect(buyerFailure(refused("forbidden", "no", "name", 403), true).field).toBeNull();
    const unknown = buyerFailure(refused("buyer_something_new", "tax: internal: projecting buyer", "name"), true);
    expect(unknown).toEqual({ field: null, text: "The server refused this. Check the order and try again." });
  });

  it("says a lost answer in the queue's own words", () => {
    expect(buyerFailure(new Error("Not sent: the server can't be reached.", { cause: new ApiError("network", "fetch failed") }), true)).toEqual({
      field: null,
      text: "Not sent: the server can't be reached.",
    });
  });
});

describe("billedToLabel", () => {
  it("is the row's own words in the order that reads: who, their number, then Change", () => {
    expect(billedToLabel(acme, "GSTIN 27AAACB1234C1ZF", true)).toBe("Billed to Acme Foods Pvt Ltd, GSTIN 27AAACB1234C1ZF. Change");
    expect(billedToLabel({ name: "Priya Raman" }, null, true)).toBe("Billed to Priya Raman. Change");
  });

  it("does not offer a change on a bill that takes none", () => {
    expect(billedToLabel(acme, "GSTIN 27AAACB1234C1ZF", false)).toBe("Billed to Acme Foods Pvt Ltd, GSTIN 27AAACB1234C1ZF");
  });

  it("holds every word the row shows, so it answers to them when spoken", () => {
    const label = billedToLabel(acme, "GSTIN 27AAACB1234C1ZF", true);
    for (const shown of ["Billed to", "Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF", "Change"]) expect(label).toContain(shown);
  });
});
