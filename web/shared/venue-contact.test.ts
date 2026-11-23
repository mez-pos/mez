import { describe, expect, it } from "vitest";
import {
  EMAIL_WORDS,
  PHONE_WORDS,
  addressLines,
  addressProblem,
  cleanAddress,
  cleanPhone,
  emailProblem,
  phoneProblem,
  validEmail,
  validPhone,
} from "./venue-contact";

// The same cases as the server's (internal/domain/order/contact_test.go), so
// the card and the server keep and refuse alike.

describe("addressLines", () => {
  it.each([
    ["", []],
    ["  \n \r\n\t\n", []],
    ["12, MG Road", ["12, MG Road"]],
    ["12, MG Road\nIndiranagar\nBengaluru 560038", ["12, MG Road", "Indiranagar", "Bengaluru 560038"]],
    ["12, MG Road\r\nBengaluru 560038\r\n", ["12, MG Road", "Bengaluru 560038"]],
    ["12, MG Road\rBengaluru", ["12, MG Road", "Bengaluru"]],
    ["\n12, MG Road\n\n\nBengaluru\n", ["12, MG Road", "Bengaluru"]],
    ["  12,   MG  Road \t", ["12, MG Road"]],
  ])("keeps %j as %j", (typed, want) => {
    expect(addressLines(typed)).toEqual(want);
    expect(cleanAddress(typed)).toBe(want.join("\n"));
  });
});

describe("the spaces the server uses (Go's unicode.IsSpace)", () => {
  const nextLine = String.fromCodePoint(0x85);
  const noBreak = String.fromCodePoint(0xa0);
  const byteOrderMark = String.fromCodePoint(0xfeff);

  it("takes a next line and a no-break space for spaces, as the server does", () => {
    expect(addressLines(`12,${nextLine}MG${noBreak}Road`)).toEqual(["12, MG Road"]);
    expect(cleanPhone(`080${nextLine}4123${noBreak}4567`)).toBe("080 4123 4567");
    expect(emailProblem(`${nextLine}hello@bluedoor.in${noBreak}`)).toBeNull();
  });

  it("keeps a byte order mark, which the server refuses as a character the printer cannot print", () => {
    expect(addressLines(`${byteOrderMark}12, MG Road`)).toEqual([`${byteOrderMark}12, MG Road`]);
    expect(addressProblem(`${byteOrderMark}12, MG Road`)).toBe(
      "Line 1 of the address has a character, which the printer cannot print. Use letters, digits and common punctuation.",
    );
    expect(phoneProblem(`${byteOrderMark}080 4123 4567`)).toBe(PHONE_WORDS);
  });
});

describe("addressProblem", () => {
  it("takes three lines of 48, and none", () => {
    expect(addressProblem("")).toBeNull();
    expect(addressProblem(`${"x".repeat(48)}\nIndiranagar\nBengaluru 560038`)).toBeNull();
    expect(addressProblem("12, MG Road\n\n\n\nBengaluru")).toBeNull();
  });

  it("refuses in the server's words", () => {
    expect(addressProblem("a\nb\nc\nd")).toBe("Keep the address to 3 lines.");
    expect(addressProblem(`12, MG Road\n${"x".repeat(49)}`)).toBe("Keep line 2 of the address to 48 characters.");
    expect(addressProblem("१२ एमजी रोड")).toBe("Line 1 of the address has “१”, which the printer cannot print. Use letters, digits and common punctuation.");
    expect(addressProblem("12 MG\u200bRoad")).toBe(
      "Line 1 of the address has a character, which the printer cannot print. Use letters, digits and common punctuation.",
    );
  });

  it("takes what the printer spells", () => {
    expect(addressProblem("Café Lane, Shop 4")).toBeNull();
  });
});

describe("phone", () => {
  it.each([
    ["080 4123 4567", true],
    ["+91 98450 12345", true],
    ["080-41234567", true],
    ["(415) 555-0123", true],
    ["+44 20 7946 0958", true],
    ["234567", true],
    ["+123456789012345", true],
    ["", false],
    ["23456", false],
    ["1234567890123456", false],
    ["91+9845012345", false],
    ["080 4123 4567 / 98450 12345", false],
    ["080 4123 456O", false],
    ["080 4123 4567 ext 2", false],
    ["०८० ४१२३ ४५६७", false],
    ["+91 9 8 4 5 0 1 2 3 4 5 6 7", false],
  ])("%j is valid: %s", (phone, valid) => {
    expect(validPhone(cleanPhone(phone))).toBe(valid);
  });

  it("keeps spaces made one, and says what is wrong in the server's words", () => {
    expect(cleanPhone("  080   4123 4567 ")).toBe("080 4123 4567");
    expect(phoneProblem("  080   4123 4567 ")).toBeNull();
    expect(phoneProblem("")).toBeNull();
    expect(phoneProblem("call us")).toBe(PHONE_WORDS);
  });
});

describe("email", () => {
  it.each([
    ["hello@bluedoor.in", true],
    ["orders+web@mail.blue-door.co.uk", true],
    ["Hello@BlueDoor.in", true],
    [`${"a".repeat(68)}@bluedoor.in`, true],
    ["", false],
    ["hello.bluedoor.in", false],
    ["hello@blue@door.in", false],
    ["@bluedoor.in", false],
    ["hello@localhost", false],
    ["hello@.bluedoor.in", false],
    ["hello@bluedoor.", false],
    ["hello there@bluedoor.in", false],
    ["Blue Door <hello@bluedoor.in>", false],
    ["नमस्ते@bluedoor.in", false],
    [`${"a".repeat(69)}@bluedoor.in`, false],
  ])("%j is valid: %s", (email, valid) => {
    expect(validEmail(email)).toBe(valid);
  });

  it("says what is wrong in the server's words", () => {
    expect(emailProblem("  hello@bluedoor.in ")).toBeNull();
    expect(emailProblem("")).toBeNull();
    expect(emailProblem("hello@bluedoor")).toBe(EMAIL_WORDS);
    expect(emailProblem(`${"a".repeat(70)}@bluedoor.in`)).toBe("Keep the email address to 80 characters.");
  });
});
