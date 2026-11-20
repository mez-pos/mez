// A removal and an allergy, wherever a line's choices are shown: the
// kitchen's card and pass, the till's dialog, rail and Send (Phase 20 Task 23,
// EK-2, ET-13, EG-5, ADR-581, ADR-582). A choice is a removal or an allergy by
// its kind, never its words (ADR-445); but a venue may name an allergy for the
// food, "Peanuts", and a cook reading "PEANUTS" in red could add them. So the
// word Allergy is said once: before a name that does not say it, and not twice
// where it does.

import type { ModifierKind } from "./api-types";

const saysAllergy = /allerg/i;

/** "Nut allergy" as it is; "Peanuts" as "Allergy: Peanuts". */
export function allergyWords(name: string): string {
  const n = name.trim();
  if (n === "") return "Allergy";
  return saysAllergy.test(n) ? n : `Allergy: ${n}`;
}

/** A choice that must not be missed: a removal or an allergy, by its kind and never its words (ADR-445). */
export interface ChoiceAlert {
  readonly name: string;
  readonly kind: "removal" | "allergy";
}

/**
 * A line's choices as a card or a line draws them (Phase 19 Task 13b1): the plain ones together, "Extra
 * chutney, Ghee" (or joined as the caller's line joins its parts), and each removal or allergy apart, in the
 * order the line has them.
 */
export function choiceParts(
  modifiers: readonly { readonly name: string; readonly kind?: ModifierKind }[],
  join = ", ",
): { plain: string; alerts: ChoiceAlert[] } {
  const alerts: ChoiceAlert[] = [];
  const plain: string[] = [];
  for (const m of modifiers) {
    if (m.kind === "removal" || m.kind === "allergy") alerts.push({ name: m.name, kind: m.kind });
    else plain.push(m.name);
  }
  return { plain: plain.join(join), alerts };
}
