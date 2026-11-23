import { describe, expect, it } from "vitest";
import { sellerContact } from "./seller-contact";

describe("sellerContact", () => {
  it("is the address, the phone, then the email, as the paper prints them", () => {
    expect(sellerContact({ address: ["12, 100 Feet Road", "Bengaluru 560038"], phone: "080 4123 4567", email: "hello@bluedoor.in" })).toEqual([
      "12, 100 Feet Road",
      "Bengaluru 560038",
      "Phone 080 4123 4567",
      "hello@bluedoor.in",
    ]);
  });

  it("is nothing for a document issued without them", () => {
    expect(sellerContact({})).toEqual([]);
    expect(sellerContact({ address: [], phone: "", email: "" })).toEqual([]);
  });

  it("leaves out what is missing, and does not change the snapshot", () => {
    const address = ["Bengaluru 560038"];
    expect(sellerContact({ address, email: "hello@bluedoor.in" })).toEqual(["Bengaluru 560038", "hello@bluedoor.in"]);
    expect(sellerContact({ phone: "080 4123 4567" })).toEqual(["Phone 080 4123 4567"]);
    expect(address).toEqual(["Bengaluru 560038"]);
  });
});
