// The mark beside a dish's name (D03, D16), as India's packaging marks it
// (FSSAI): a square with a dot for veg and vegan, in green; a square with a
// triangle for non-veg, in brick; and a square with a ring for egg, in brick,
// as FSSAI counts egg non-vegetarian (ADR-623). The shape tells them apart
// without the colour, for anyone who cannot tell green from brick (GST-1,
// TILL-15, ADR-389). The word is its label, for a screen reader and on hover.
// What each mark is lives in diet-mark.ts, tested.

import type { Diet } from "../api-types";
import { cx } from "./cx";
import { dietLooks, type DietShape } from "./diet-mark";

export function DietMark({ diet, className = "mt-1" }: { diet: Diet | undefined; className?: string }) {
  if (!diet) return null;
  const look = dietLooks[diet];
  return (
    <svg
      role="img"
      aria-label={look.word}
      viewBox="0 0 16 16"
      className={cx("block size-4 shrink-0", look.tone === "danger" ? "text-danger" : "text-success", className)}
    >
      <title>{look.word}</title>
      <rect x="1" y="1" width="14" height="14" rx="2" fill="none" stroke="currentColor" strokeWidth="2" />
      <Inner shape={look.shape} />
    </svg>
  );
}

// The ring's hole is about 5px across at 16px, wider than the dot is solid,
// so the two read apart at a glance.
function Inner({ shape }: { shape: DietShape }) {
  switch (shape) {
    case "triangle":
      return <path d="M8 4.25 11.75 11.25H4.25Z" fill="currentColor" />;
    case "ring":
      return <circle cx="8" cy="8" r="3.5" fill="none" stroke="currentColor" strokeWidth="1.75" />;
    case "dot":
      return <circle cx="8" cy="8" r="3" fill="currentColor" />;
  }
}
