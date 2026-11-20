// An allergy choice's words, wherever it is shown (Phase 20 Task 23, EK-2,
// ET-13, EG-5, ADR-581). A choice is an allergy by its kind, never its words
// (ADR-445); but a venue may name one for the food, "Peanuts", and a cook
// reading "PEANUTS" in red could add them. So the word Allergy is said once:
// before a name that does not say it, and not twice where it does.

const saysAllergy = /allerg/i;

/** "Nut allergy" as it is; "Peanuts" as "Allergy: Peanuts". */
export function allergyWords(name: string): string {
  const n = name.trim();
  if (n === "") return "Allergy";
  return saysAllergy.test(n) ? n : `Allergy: ${n}`;
}
