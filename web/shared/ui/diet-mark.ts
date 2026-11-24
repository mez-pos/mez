// What each dietary mark is, as data: the word it says, the shape inside its
// square and the ink it is drawn in. DietMark draws it.
//
// India's packaging marks veg with a dot in a square and non-veg with a
// triangle (FSSAI). Egg has no packet mark of its own, and FSSAI counts it as
// non-vegetarian, so it takes the non-veg ink and a ring: a dot drawn as an
// outline (ADR-623). The shape tells each mark apart without the colour, for
// anyone who cannot tell green from brick (ADR-389); a vegan dish is a
// vegetarian one and wears its mark. A Record over the generated union, so a
// mark added in Go fails the TypeScript build here until it has a look.

import type { Diet } from "../api-types";

export type DietShape = "dot" | "ring" | "triangle";

export interface DietLook {
  /** Its label, for a screen reader and on hover. */
  readonly word: string;
  readonly shape: DietShape;
  /** `success` is the veg green, `danger` the brick. */
  readonly tone: "success" | "danger";
}

export const dietLooks: Readonly<Record<Exclude<Diet, "">, DietLook>> = {
  veg: { word: "Vegetarian", shape: "dot", tone: "success" },
  vegan: { word: "Vegan", shape: "dot", tone: "success" },
  egg: { word: "Contains egg", shape: "ring", tone: "danger" },
  non_veg: { word: "Non-vegetarian", shape: "triangle", tone: "danger" },
};
