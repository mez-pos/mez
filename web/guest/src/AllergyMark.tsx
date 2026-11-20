// The guest's allergy (Phase 20 Task 23c, EG-5, ADR-583), marked as the till
// and the kitchen mark it (ADR-445, ADR-581, ADR-582): the warning glyph and
// red words, by the choice's kind and never its words. Drawn here, not taken
// from an icon set, as the guest's other glyphs are: the bundle loads on 3G.

import { cx } from "../../shared/ui/cx";

/** The warning glyph, a triangle with a stop in it, in the words' own colour. Heard as nothing: the words say it. */
export function AllergyGlyph({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 24 24"
      className={cx("shrink-0", className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="2.25"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3" />
      <path d="M12 9v4M12 17h.01" />
    </svg>
  );
}

/**
 * A cart line's allergies, each in a chip of the danger tint under the
 * choices' words, so the guest sees the venue has it: "Nut allergy",
 * "Allergy: Peanuts". In the guest's own case, as the guest's tags are;
 * the kitchen's capitals are for a board read from across a pass.
 */
export function AllergyChips({ allergies }: { allergies: readonly string[] }) {
  if (allergies.length === 0) return null;
  return (
    <ul aria-label="Allergies" className="mt-1.5 flex flex-wrap gap-1.5">
      {allergies.map((words, i) => (
        <li key={i} className="flex max-w-full items-center gap-1 rounded-tight bg-chip-danger-bg px-2 py-0.5 text-sm font-bold text-chip-danger-fg">
          <AllergyGlyph className="size-3.5" />
          <span className="min-w-0 wrap-break-word">{words}</span>
        </li>
      ))}
    </ul>
  );
}
