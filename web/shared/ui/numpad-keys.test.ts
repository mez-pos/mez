import { describe, expect, it } from "vitest";
import { applyAmountKey, applyPinKey, keyAmount, keyedOf, keyFromKeyboard, unkeyed, type Keyed, type NumKey } from "./numpad-keys";

// Money keyed as it is said (ADR-568): whole rupees, the point for paise.
describe("keyAmount", () => {
  const max = 99_999_99; // ₹99,999.99
  const tests: { name: string; from?: Keyed; keys: NumKey[]; want: Keyed; exponent?: number }[] = [
    { name: "200 for a 200 rupee note is 200 rupees", keys: ["2", "0", "0"], want: { minor: 200_00, decimals: null } },
    { name: "the point starts the paise", keys: ["1", "2", "dot"], want: { minor: 12_00, decimals: 0 } },
    { name: "one digit of paise is tens of paise", keys: ["1", "2", "dot", "5"], want: { minor: 12_50, decimals: 1 } },
    { name: "two digits of paise", keys: ["4", "1", "7", "dot", "0", "3"], want: { minor: 417_03, decimals: 2 } },
    { name: "a third digit of paise is ignored", keys: ["1", "dot", "2", "3", "4"], want: { minor: 1_23, decimals: 2 } },
    { name: "a second point is ignored", keys: ["1", "dot", "5", "dot", "5"], want: { minor: 1_55, decimals: 2 } },
    { name: "paise alone", keys: ["dot", "5", "0"], want: { minor: 50, decimals: 2 } },
    { name: "leading zeros do nothing", keys: ["0", "0", "7"], want: { minor: 7_00, decimals: null } },
    { name: "back takes the last rupee digit", from: { minor: 125_00, decimals: null }, keys: ["back"], want: { minor: 12_00, decimals: null } },
    { name: "back takes the last paise digit", from: { minor: 12_55, decimals: 2 }, keys: ["back"], want: { minor: 12_50, decimals: 1 } },
    { name: "back takes the point", from: { minor: 12_00, decimals: 0 }, keys: ["back"], want: { minor: 12_00, decimals: null } },
    { name: "back to nothing", from: { minor: 12_50, decimals: 1 }, keys: ["back", "back", "back", "back"], want: unkeyed },
    { name: "back at nothing stays nothing", keys: ["back"], want: unkeyed },
    { name: "clear", from: { minor: 12_50, decimals: 1 }, keys: ["clear"], want: unkeyed },
    { name: "a digit past the maximum is ignored", from: { minor: 99_999_00, decimals: null }, keys: ["1"], want: { minor: 99_999_00, decimals: null } },
    { name: "a paise digit past the maximum is ignored", from: { minor: 99_999_90, decimals: 1 }, keys: ["9", "9"], want: { minor: 99_999_99, decimals: 2 } },
    { name: "double zero is two rupee digits", keys: ["5", "00"], want: { minor: 500_00, decimals: null } },
    { name: "double zero after the point does nothing", keys: ["5", "dot", "00"], want: { minor: 5_00, decimals: 0 } },
    { name: "a currency with no minor digits has no point", exponent: 0, keys: ["1", "dot", "5"], want: { minor: 15, decimals: null } },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const exponent = tt.exponent ?? 2;
      expect(tt.keys.reduce((k, key) => keyAmount(k, key, max, exponent), tt.from ?? unkeyed)).toEqual(tt.want);
    });
  }

  it("always comes to an integer of minor units", () => {
    let k = unkeyed;
    for (const key of ["9", "dot", "3", "back", "back", "7", "dot", "0", "5", "back"] as NumKey[]) {
      k = keyAmount(k, key, max, 2);
      expect(Number.isInteger(k.minor)).toBe(true);
    }
    expect(k).toEqual({ minor: 97_00, decimals: 1 });
  });

  it("takes a value given with its paise whole, and one without as whole rupees", () => {
    expect(keyedOf(161_70, 2)).toEqual({ minor: 161_70, decimals: 2, given: true });
    expect(keyedOf(500_00, 2)).toEqual({ minor: 500_00, decimals: null, given: true });
    expect(keyAmount(keyedOf(161_70, 2), "back", max, 2)).toEqual({ minor: 161_70, decimals: 1 });
    expect(keyedOf(1500, 0)).toEqual({ minor: 1500, decimals: null, given: true });
  });

  it("starts afresh on a digit or the point after a value given, and keeps it on back", () => {
    expect(keyAmount(keyedOf(500_00, 2), "2", max, 2)).toEqual({ minor: 2_00, decimals: null });
    expect(keyAmount(keyedOf(168_50, 2), "5", max, 2)).toEqual({ minor: 5_00, decimals: null });
    expect(keyAmount(keyedOf(168_50, 2), "dot", max, 2)).toEqual({ minor: 0, decimals: 0 });
    expect(keyAmount(keyedOf(500_00, 2), "back", max, 2)).toEqual({ minor: 50_00, decimals: null });
    expect(keyAmount(keyedOf(500_00, 2), "clear", max, 2)).toEqual(unkeyed);
  });
});

describe("applyAmountKey, for counts", () => {
  const max = 99_999_99; // ₹99,999.99
  const tests: { name: string; minor: number; keys: NumKey[]; want: number }[] = [
    { name: "digits shift in from the right", minor: 0, keys: ["1", "2", "5", "0"], want: 1250 },
    { name: "double zero", minor: 0, keys: ["4", "00"], want: 400 },
    { name: "leading zeros do nothing", minor: 0, keys: ["0", "0", "7"], want: 7 },
    { name: "back drops the last digit", minor: 1250, keys: ["back"], want: 125 },
    { name: "back at zero stays zero", minor: 0, keys: ["back"], want: 0 },
    { name: "clear", minor: 1250, keys: ["clear"], want: 0 },
    { name: "a digit past the maximum is ignored", minor: 99_999_99, keys: ["1"], want: 99_999_99 },
    { name: "double zero past the maximum is ignored", minor: 1_000_000, keys: ["00"], want: 1_000_000 },
    { name: "the point means nothing in a count", minor: 12, keys: ["dot", "3"], want: 123 },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(tt.keys.reduce((minor, key) => applyAmountKey(minor, key, max), tt.minor)).toBe(tt.want);
    });
  }

  it("always yields an integer", () => {
    let minor = 0;
    for (const key of ["9", "back", "3", "00", "back", "7"] as NumKey[]) {
      minor = applyAmountKey(minor, key, max);
      expect(Number.isInteger(minor)).toBe(true);
    }
  });
});

describe("applyPinKey", () => {
  const tests: { name: string; pin: string; keys: NumKey[]; want: string }[] = [
    { name: "appends", pin: "", keys: ["2", "4", "6", "8"], want: "2468" },
    { name: "stops at the maximum", pin: "1234", keys: ["5", "6"], want: "12345" },
    { name: "back", pin: "246", keys: ["back"], want: "24" },
    { name: "clear", pin: "246", keys: ["clear"], want: "" },
    { name: "double zero is not a PIN key", pin: "1", keys: ["00"], want: "1" },
    { name: "the point is not a PIN key", pin: "1", keys: ["dot"], want: "1" },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(tt.keys.reduce((pin, key) => applyPinKey(pin, key, 5), tt.pin)).toBe(tt.want);
    });
  }
});

describe("keyFromKeyboard", () => {
  const tests = [
    { key: "7", want: "7" },
    { key: "Backspace", want: "back" },
    { key: "Delete", want: "clear" },
    { key: ".", want: "dot" },
    { key: "Escape", want: null },
    { key: "a", want: null },
    { key: "Enter", want: null },
  ];
  for (const tt of tests) {
    it(tt.key, () => expect(keyFromKeyboard(tt.key)).toBe(tt.want));
  }
});
