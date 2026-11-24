import { describe, expect, it } from "vitest";
import { weakPin, weakPinAsTyped, weakPinMessage } from "./pin-rule";

// The table internal/auth/pin_test.go's TestWeakPIN holds the server to.
const weak = [
  "0000",
  "1111",
  "999999",
  "00000000",
  "1234",
  "123456",
  "12345678",
  "3456",
  "0123",
  "4321",
  "987654",
  "98765432",
  "6543",
  "7890",
  "567890",
  "8901",
  "0987",
  "109876",
];
const strong = ["2468", "1235", "1243", "1122", "1212", "0001", "1000", "2580", "13579", "246813", "482913", "98765431", "1233", "9899"];

describe("weakPin", () => {
  it.each(weak)("refuses %s: one digit repeated or a run", (pin) => {
    expect(weakPin(pin)).toBe(true);
  });
  it.each(strong)("takes %s", (pin) => {
    expect(weakPin(pin)).toBe(false);
  });
});

describe("weakPinAsTyped", () => {
  it("says nothing before a PIN is four digits: 111 is on its way to anything", () => {
    expect(weakPinAsTyped("")).toBeNull();
    expect(weakPinAsTyped("1")).toBeNull();
    expect(weakPinAsTyped("123")).toBeNull();
  });
  it("says why from the fourth digit, and stops when the next one breaks the run", () => {
    expect(weakPinAsTyped("1234")).toBe(weakPinMessage);
    expect(weakPinAsTyped("12345")).toBe(weakPinMessage);
    expect(weakPinAsTyped("12346")).toBeNull();
    expect(weakPinAsTyped("0000")).toBe(weakPinMessage);
  });
  it("waits for the role's shortest PIN: a manager's 1234 is on its way to six digits", () => {
    expect(weakPinAsTyped("1234", 6)).toBeNull();
    expect(weakPinAsTyped("12345", 6)).toBeNull();
    expect(weakPinAsTyped("123456", 6)).toBe(weakPinMessage);
    expect(weakPinAsTyped("1234", 4)).toBe(weakPinMessage);
  });
  it("leaves a PIN with something but digits in it to the form's own rule", () => {
    expect(weakPinAsTyped("12a4")).toBeNull();
  });
  it("is the server's words", () => {
    expect(weakPinMessage).toBe("One digit repeated, or a run such as 1234, is the first PIN anyone tries. Choose another.");
  });
});
