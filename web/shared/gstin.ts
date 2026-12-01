// A GSTIN's check digit (ES-2, ADR-603): GST's mod-36 check, as the server
// holds a new number to it (tax.GSTINAgrees). One that fails is almost always
// a typo that would print on every invoice; the owner may keep it by saying
// their certificate prints it so. The setup wizard and the tax card both ask
// with these words.

import { gstinCheckWords, gstinStateWords } from "./api-types";

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ";

/**
 * The character that ends a GSTIN whose first fourteen are `first14`: each
 * character's place in the alphabet times 1 or 2 by turns from the left, each
 * product summed as its quotient and remainder by 36, the check what brings
 * the sum to a multiple of 36. Null when `first14` is not fourteen of those.
 */
export function gstinCheckChar(first14: string): string | null {
  if (first14.length !== 14) return null;
  let sum = 0;
  for (let i = 0; i < first14.length; i++) {
    const v = alphabet.indexOf(first14.charAt(i));
    if (v < 0) return null;
    const p = v * (1 + (i % 2));
    sum += Math.floor(p / 36) + (p % 36);
  }
  return alphabet.charAt((36 - (sum % 36)) % 36);
}

/** Whether a GSTIN, as the server keeps it (capitals, no spaces), has its shape and agrees with its check digit. */
export function gstinAgrees(gstin: string): boolean {
  if (!/^[0-9]{2}[0-9A-Z]{13}$/.test(gstin)) return false;
  return gstinCheckChar(gstin.slice(0, 14)) === gstin.charAt(14);
}

/** What the owner is told of a GSTIN its check refuses: the server's words, generated from them so the two cannot drift. */
export const GSTIN_CHECK_WORDS = gstinCheckWords;

/**
 * Whether a GSTIN begins with a code the tax engine takes as a state's, 01 to
 * 38 or 97 (RS-9, ADR-722), as the server holds a venue's to (tax.GSTINStateKnown):
 * a venue whose does not can price no sale, and no certificate prints one, so
 * nothing keeps it as a check digit may be kept.
 */
export function gstinStateKnown(gstin: string): boolean {
  if (!/^[0-9]{2}/.test(gstin)) return false;
  const state = Number(gstin.slice(0, 2));
  return (state >= 1 && state <= 38) || state === 97;
}

/** What the owner is told of a GSTIN of no state: the server's words, generated from them. */
export const GSTIN_STATE_WORDS = gstinStateWords;

/** The box that keeps such a number, and what it does. */
export const KEEP_GSTIN_LABEL = "Keep it: my GST certificate prints this GSTIN";
export const KEEP_GSTIN_HINT = "Only if the certificate says so. A typo here prints on every invoice.";
