import { describe, expect, it } from "vitest";
import { allergyWords } from "./allergy";

describe("an allergy's words", () => {
  it("says Allergy once, before a name that does not say it", () => {
    const cases: readonly { name: string; want: string }[] = [
      { name: "Nut allergy", want: "Nut allergy" },
      { name: "ALLERGIC TO SHELLFISH", want: "ALLERGIC TO SHELLFISH" },
      { name: "Gluten Allergy", want: "Gluten Allergy" },
      // Set as an allergy and named for the food: never read as the food to add.
      { name: "Peanuts", want: "Allergy: Peanuts" },
      { name: "Dairy free", want: "Allergy: Dairy free" },
      { name: "  Sesame ", want: "Allergy: Sesame" },
      { name: "", want: "Allergy" },
    ];
    for (const c of cases) expect(allergyWords(c.name), c.name).toBe(c.want);
  });
});
