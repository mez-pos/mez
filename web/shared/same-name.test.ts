import { describe, expect, it } from "vitest";
import { nameClash, sameName } from "./same-name";

// The cases of internal/domain/names: the screen and the server must agree.
describe("sameName", () => {
  it.each([
    ["Latte", "Latte", true],
    ["Latte", "latte", true],
    ["Kabir Khan", "KABIR KHAN", true],
    ["Kabir  Khan", "Kabir Khan", true],
    [" Latte ", "Latte", true],
    ["Masala chai", "masala chai", true],
    ["ÉCLAIR", "éclair", true],
    ["Latte", "Lattes", false],
    ["Iced latte", "Latte", false],
    ["KabirKhan", "Kabir Khan", false],
    ["", "", true],
  ])("%j and %j read as one: %s", (a, b, want) => {
    expect(sameName(a, b)).toBe(want);
  });
});

describe("nameClash", () => {
  const rows = [
    { id: 1, name: "Latte", active: true },
    { id: 2, name: "Mocha", active: false },
    { id: 3, name: "Flat white", active: true },
  ];
  it.each([
    ["a new one with a name in use", null, "latte", 1],
    ["a new one with a free name", null, "Cortado", null],
    ["a retired one's name is not in use", null, "Mocha", null],
    ["its own name kept, as it was saved", 1, "Latte", null],
    ["its own name in another case is still its own", 1, "LATTE", null],
    ["renamed to another's name", 3, "Latte", 1],
    ["a retired one renamed to a name in use", 2, "Flat  white", 3],
    ["one unknown to the list, renamed to a name in use", 9, "Latte", 1],
  ] as const)("%s", (_, self, name, want) => {
    expect(nameClash(rows, self, name)?.id ?? null).toBe(want);
  });

  it("asks no more of two kept with one name, saved again", () => {
    const kept = [
      { id: 1, name: "Latte", active: true },
      { id: 2, name: "Latte", active: true },
    ];
    expect(nameClash(kept, 2, "Latte")).toBeNull();
    expect(nameClash(kept, null, "Latte")?.id).toBe(1);
  });
});
