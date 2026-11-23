// What a receipt or kitchen printer prints (escpos.Unprintable on the
// server): printable ASCII, and the characters past it the printer spells,
// generated from the server's own list (ADR-600), so a screen refuses as it
// is typed exactly what the venue would.

import { printerSpells } from "./api-types";

/** The first character of text the printer cannot print, or null. */
export function unprintable(text: string): string | null {
  for (const ch of text) {
    const c = ch.codePointAt(0) ?? 0;
    if ((c >= 0x20 && c <= 0x7e) || printerSpells.includes(ch)) continue;
    return ch;
  }
  return null;
}

/**
 * A character as words can name it: in quotes where it shows, "a character"
 * where it does not (a second line, a space of no width), which in quotes
 * would read as nothing. The server's settings say the same (ADR-601).
 */
export function shownCharacter(ch: string): string {
  return /^[\p{L}\p{M}\p{N}\p{P}\p{S}]$/u.test(ch) ? `“${ch}”` : "a character";
}
