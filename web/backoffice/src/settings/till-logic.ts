// How the till draws the menu, as a form (backoffice-settings.md, "On the
// till"; ADR-430): the photo switch, and the item dialog's quick notes
// (Phase 19 Task 7). Task 9b adds the till's other settings here. The server
// checks the notes again; these checks only spare a round trip.

import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import type { Problem } from "./problem";

/** How many chips the item dialog has room for, and how long each may be: internal/domain/menu's limits. */
export const MAX_QUICK_NOTES = 4;
export const MAX_QUICK_NOTE_CHARS = 30;

export type TillField = "quick_notes";

export const tillFields: readonly TillField[] = ["quick_notes"];

export interface TillForm {
  /** "Show photos on the till". */
  photos: boolean;
  /** One box per chip, in order: "" is a box left unused. Always MAX_QUICK_NOTES long. */
  notes: readonly string[];
}

export function tillFormFrom(t: TillSettingsResponse): TillForm {
  const notes = t.quick_notes.slice(0, MAX_QUICK_NOTES);
  return { photos: t.show_photos, notes: [...notes, ...Array<string>(MAX_QUICK_NOTES - notes.length).fill("")] };
}

/** The notes as they are sent: trimmed, the empty boxes dropped, in order. */
export function quickNotesOf(notes: readonly string[]): string[] {
  return notes.map((n) => n.trim()).filter((n) => n !== "");
}

export function toTillInput(f: TillForm): TillSettingsRequest {
  return { show_photos: f.photos, quick_notes: quickNotesOf(f.notes) };
}

export function tillChanged(draft: TillForm, saved: TillForm): boolean {
  const a = quickNotesOf(draft.notes);
  const b = quickNotesOf(saved.notes);
  return draft.photos !== saved.photos || a.length !== b.length || a.some((n, i) => n !== b[i]);
}

/** A box the owner has to fix: its index, and what is wrong with it. */
export interface QuickNoteProblem {
  box: number;
  message: string;
}

/**
 * What is wrong with the boxes, or null. A note too long is named by its
 * box; so is one that repeats an earlier box, which the server would drop
 * without a word (it ignores case, as this does).
 */
export function quickNoteProblem(notes: readonly string[]): QuickNoteProblem | null {
  const seen = new Map<string, number>();
  for (const [box, raw] of notes.entries()) {
    const note = raw.trim();
    if (note === "") continue;
    if ([...note].length > MAX_QUICK_NOTE_CHARS) {
      return { box, message: `Keep quick note ${box + 1} to ${MAX_QUICK_NOTE_CHARS} characters.` };
    }
    const first = seen.get(note.toLowerCase());
    if (first !== undefined) {
      return { box, message: `Quick note ${box + 1} is the same as quick note ${first + 1}.` };
    }
    seen.set(note.toLowerCase(), box);
  }
  return null;
}

export function tillProblem(f: TillForm): Problem<TillField> | null {
  const p = quickNoteProblem(f.notes);
  return p ? { field: "quick_notes", message: p.message } : null;
}

/** What the photo switch does, for the owner choosing it. */
export function photosWords(on: boolean): string {
  return on
    ? "A dish with a photo shows it as a band across the top of its tile. The tiles are taller, so fewer dishes fit on the till's screen."
    : "Each tile shows the dish's name and its price, so the whole menu fits on the till's screen. Photos still show on guests' phones.";
}
