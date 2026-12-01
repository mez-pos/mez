import { describe, expect, it } from "vitest";
import { gstinAgrees, gstinCheckChar, gstinStateKnown } from "./gstin";

// The server's cases (internal/domain/tax/profiles_test.go), so the screens
// and the server hold a GSTIN to the same check.
describe("gstinAgrees", () => {
  it.each([
    ["29ABCDE1234F1ZW", true],
    ["29ABCDE1234F1Z9", false],
    ["29ABCDE1234F1Z5", false],
    ["27ABCDE1234F1Z0", true],
    ["07ABCDE1234F1Z2", true],
    ["29AABCU9603R1ZJ", true],
    ["29AABCU9603R1ZX", false],
    ["29ABCED1234F1ZW", false],
    ["29abcde1234f1zw", false],
    ["29ABCDE1234F1Z", false],
    ["", false],
  ])("%s agrees: %s", (gstin, agrees) => {
    expect(gstinAgrees(gstin)).toBe(agrees);
  });
});

describe("gstinCheckChar", () => {
  it("is the character a true GSTIN ends in", () => {
    expect(gstinCheckChar("29ABCDE1234F1Z")).toBe("W");
  });

  it("answers nothing for what is not fourteen of the alphabet's characters", () => {
    for (const bad of ["29ABCDE1234F1", "29ABCDE1234F1z", "29ABCDE1234F1-"]) expect(gstinCheckChar(bad)).toBeNull();
  });
});

// The server's cases (TestGSTINStateKnown): a state the tax engine takes,
// 01 to 38 or 97, each number agreeing with its check digit (RS-9, ADR-722).
describe("gstinStateKnown", () => {
  it.each([
    ["29ABCDE1234F1ZW", true],
    ["01ABCDE1234F1ZE", true],
    ["38ABCDE1234F1ZX", true],
    ["97ABCDE1234F1ZT", true],
    ["00ABCDE1234F1ZG", false],
    ["39ABCDE1234F1ZV", false],
    ["96ABCDE1234F1ZV", false],
    ["98ABCDE1234F1ZR", false],
    ["99ABCDE1234F1ZP", false],
    ["AB", false],
    ["2", false],
    ["", false],
  ])("%s is of a state: %s", (gstin, known) => {
    expect(gstinStateKnown(gstin)).toBe(known);
  });
});
