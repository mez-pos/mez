import { describe, expect, it } from "vitest";
import { gstinAgrees, gstinCheckChar } from "./gstin";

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
