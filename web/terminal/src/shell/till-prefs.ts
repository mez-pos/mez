// The choices a till keeps for itself (Phase 19 Task 22a): its text size and
// night. They are the device's, as the kitchen display's are (board-prefs.ts):
// a till at the dim end of a bar is dim for whoever signs in on it, so they
// are kept on the device, not with a person. The key starts "mez.", which the
// mez app for Android tablets carries to the PC's new address (ADR-416).
//
// The size is a word on the root, `data-text-size`; tokens.css turns it into
// `--text-scale` (tokens.md, Floors), so the numbers live with the type.

import { paintSurface, type Surface, type SurfaceDoc } from "./home-screen";

/** The sizes offered, smallest first (tokens.md, Floors). */
export const textSizes = ["compact", "regular", "large"] as const;
export type TextSize = (typeof textSizes)[number];

export const textSizeLabel: Readonly<Record<TextSize, string>> = { compact: "Compact", regular: "Regular", large: "Large" };

export interface TillPrefs {
  /** How large the words are on every screen; tap targets keep their size. */
  textSize: TextSize;
  /** The night surface (tokens.md): light on dark, for a dim room. */
  night: boolean;
}

/** A till starts at Regular, the size the screens are measured at, on paper: night is a dim room's choice. */
export const defaultTillPrefs: Readonly<TillPrefs> = Object.freeze({ textSize: "regular", night: false });

export const tillPrefsKey = "mez.terminal.prefs";

const isTextSize = (v: unknown): v is TextSize => typeof v === "string" && (textSizes as readonly string[]).includes(v);

/** The choices kept on this device; anything unreadable or missing is the default, each choice on its own. */
export function readTillPrefs(storage: Pick<Storage, "getItem"> | null): Readonly<TillPrefs> {
  try {
    const raw: unknown = JSON.parse(storage?.getItem(tillPrefsKey) ?? "null");
    if (typeof raw !== "object" || raw === null) return defaultTillPrefs;
    const kept = raw as Record<string, unknown>;
    return {
      textSize: isTextSize(kept.textSize) ? kept.textSize : defaultTillPrefs.textSize,
      night: typeof kept.night === "boolean" ? kept.night : defaultTillPrefs.night,
    };
  } catch {
    return defaultTillPrefs;
  }
}

/**
 * Keeps the choices. Where storage is blocked they are kept nowhere, only drawn
 * on the page in view: a paired till never is, since its pairing is kept the
 * same way (shared/auth/storage.ts).
 */
export function writeTillPrefs(storage: Pick<Storage, "setItem"> | null, prefs: Readonly<TillPrefs>): void {
  try {
    storage?.setItem(tillPrefsKey, JSON.stringify(prefs));
  } catch {
    // Storage blocked: the choice is drawn, and kept nowhere.
  }
}

/** The surface the till's screens are drawn on. */
export const tillSurface = (prefs: Readonly<TillPrefs>): Surface => (prefs.night ? "ink" : "paper");

/** Puts the page in the till's choices: the size on the root, and night on the page and the bars around it. */
export function paintTill(doc: SurfaceDoc, prefs: Readonly<TillPrefs>): void {
  doc.documentElement.dataset.textSize = prefs.textSize;
  paintSurface(doc, tillSurface(prefs));
}
