// How the till draws the menu, as a form (backoffice-settings.md, "On the
// till"; ADR-430). One switch today: Tasks 7 and 9b add the till's other
// settings here.

import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";

export interface TillForm {
  /** "Show photos on the till". */
  photos: boolean;
}

export function tillFormFrom(t: TillSettingsResponse): TillForm {
  return { photos: t.show_photos };
}

export function toTillInput(f: TillForm): TillSettingsRequest {
  return { show_photos: f.photos };
}

export function tillChanged(draft: TillForm, saved: TillForm): boolean {
  return draft.photos !== saved.photos;
}

/** What the photo switch does, for the owner choosing it. */
export function photosWords(on: boolean): string {
  return on
    ? "A dish with a photo shows it as a band across the top of its tile. The tiles are taller, so fewer dishes fit on the till's screen."
    : "Each tile shows the dish's name and its price, so the whole menu fits on the till's screen. Photos still show on guests' phones.";
}
