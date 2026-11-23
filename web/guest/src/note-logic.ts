// A guest's note for the kitchen (EG-2, ADR-600): on a dish, and on the
// order. The kitchen reads it on paper as on its screen, so it holds only
// what the kitchen's printer prints, as the server checks (escpos.Unprintable):
// printable ASCII and the characters the printer spells, which are generated
// from the server's own list, so the phone refuses as it is typed exactly
// what the venue would. One line, and at most maxGuestNote characters.

import { maxGuestNote } from "../../shared/api-types";
import { shownCharacter, unprintable } from "../../shared/printable";

export { maxGuestNote, unprintable };

/** What stops a note as typed, in words a guest can fix it by, or null when the kitchen can take it. */
export function noteProblem(text: string): string | null {
  const note = text.trim();
  if ([...note].length > maxGuestNote) return `Keep the note to ${maxGuestNote} characters.`;
  const ch = unprintable(note);
  if (ch === null) return null;
  return `The kitchen's printer cannot print ${shownCharacter(ch)}. Use letters, numbers and punctuation.`;
}

/** A note as it is sent and kept: trimmed, and "" for none, or for one the kitchen could not take (storage is not trusted). */
export function noteOf(text: unknown): string {
  if (typeof text !== "string") return "";
  const note = text.trim();
  return noteProblem(note) === null ? note : "";
}
