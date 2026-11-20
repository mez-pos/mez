// A line's removals and allergies on the till (Phase 20 Task 23b, ET-13,
// ADR-582), marked as the kitchen marks them (ADR-445, ADR-581), so the person
// taking the order sees what the cook will: a removal red with a stop sign, and
// an allergy in a chip of the danger tint, its glyph and its words in bold
// capitals, Allergy said once. Not the kitchen's solid red, which is for the
// board alone (tokens.md). Spans laid out as blocks, so a line's button can
// hold them.

import { BanIcon, TriangleAlertIcon } from "lucide-react";
import { allergyWords, type ChoiceAlert } from "../../../shared/allergy";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";

interface ChoiceMarksProps {
  alerts: readonly ChoiceAlert[];
  className?: string;
}

export function ChoiceMarks({ alerts, className }: ChoiceMarksProps) {
  if (alerts.length === 0) return null;
  return (
    <span className={cx("mt-1 flex flex-col items-start gap-1", className)}>
      {alerts.map((a, i) =>
        a.kind === "allergy" ? (
          <span
            key={i}
            className="flex max-w-full items-center gap-1 rounded-tight bg-chip-danger-bg px-1.5 py-px text-sm font-bold uppercase leading-snug text-chip-danger-fg"
          >
            <TriangleAlertIcon aria-hidden="true" size={14} strokeWidth={stroke.bold} className="shrink-0" />
            <span className="min-w-0 wrap-break-word">{allergyWords(a.name)}</span>
          </span>
        ) : (
          <span key={i} className="flex max-w-full items-center gap-1 text-sm font-semibold leading-snug text-danger">
            <BanIcon aria-hidden="true" size={14} strokeWidth={stroke.bold} className="shrink-0" />
            <span className="min-w-0 wrap-break-word">
              <span className="sr-only">Removal: </span>
              {a.name}
            </span>
          </span>
        ),
      )}
    </span>
  );
}
