import { describe, expect, it } from "vitest";
import { allergyWords, choiceParts } from "./allergy";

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

describe("a line's choices, the plain ones apart from a removal or an allergy", () => {
  it("draws the plain ones together and each removal or allergy apart (ADR-445)", () => {
    expect(choiceParts([])).toEqual({ plain: "", alerts: [] });
    expect(choiceParts([{ name: "Extra chutney" }, { name: "Ghee", kind: "choice" }])).toEqual({ plain: "Extra chutney, Ghee", alerts: [] });
    expect(choiceParts([{ name: "Extra chutney" }, { name: "No onion", kind: "removal" }, { name: "Ghee" }, { name: "Nut allergy", kind: "allergy" }])).toEqual(
      {
        plain: "Extra chutney, Ghee",
        alerts: [
          { name: "No onion", kind: "removal" },
          { name: "Nut allergy", kind: "allergy" },
        ],
      },
    );
    // By its kind, never its words: a choice called "No onion" is a plain choice.
    expect(choiceParts([{ name: "No onion" }]).alerts).toEqual([]);
    // The till's own separator, where its quiet line joins them with notes and a course.
    expect(choiceParts([{ name: "Oat" }, { name: "Large" }], " · ").plain).toBe("Oat · Large");
  });
});
