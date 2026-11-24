// Where the venue is and how it is reached (Phase 20 Task 28a, ADR-601): the
// address, phone and email of the back office's Venue card and the setup
// wizard's venue step (ADR-602), kept and checked as the server keeps and
// checks them (internal/domain/order/contact.go and the settings keys), in
// the same words, from limits the server generates. Every bill prints them,
// so the printer's characters are the rule.

import { maxAddressLineChars, maxAddressLines, maxEmailChars, maxPhoneChars, maxPhoneDigits, minPhoneDigits } from "./api-types";
import { shownCharacter, unprintable } from "./printable";

export { maxAddressLineChars, maxAddressLines };

/**
 * The spaces the server trims and splits by: Go's unicode.IsSpace. Not
 * JavaScript's \s, which takes a byte order mark (U+FEFF) for a space and a
 * next line (U+0085) for none: a pasted address with either would be kept by
 * one side and refused by the other.
 */
const goSpaces = new Set([0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x20, 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000]);

function isGoSpace(ch: string): boolean {
  const c = ch.codePointAt(0) ?? 0;
  return goSpaces.has(c) || (c >= 0x2000 && c <= 0x200a);
}

/** The words of text between its spaces, as Go's strings.Fields gives them. */
export function fields(text: string): string[] {
  const out: string[] = [];
  let word = "";
  for (const ch of text) {
    if (!isGoSpace(ch)) {
      word += ch;
      continue;
    }
    if (word !== "") out.push(word);
    word = "";
  }
  if (word !== "") out.push(word);
  return out;
}

/** An address as the server keeps it: a line for each line typed, trimmed, its runs of spaces made one, the empty lines left out. */
export function addressLines(typed: string): string[] {
  return typed
    .split(/\r\n|\r|\n/)
    .map((l) => fields(l).join(" "))
    .filter((l) => l !== "");
}

/** The address as it is sent and kept: its lines, one to a line. */
export function cleanAddress(typed: string): string {
  return addressLines(typed).join("\n");
}

/** A phone number as it is kept: trimmed, its runs of spaces made one. */
export function cleanPhone(typed: string): string {
  return fields(typed).join(" ");
}

/** An email address as it is kept: trimmed of the spaces either side, as Go's strings.TrimSpace. */
export function cleanEmail(typed: string): string {
  const chars = [...typed];
  let start = 0;
  let end = chars.length;
  while (start < end && isGoSpace(chars[start] ?? "")) start++;
  while (end > start && isGoSpace(chars[end - 1] ?? "")) end--;
  return chars.slice(start, end).join("");
}

/** What the owner is told of a phone number or an email that will not do: the server's words. */
export const PHONE_WORDS = "Enter one phone number as a guest would dial it: 6 to 15 digits, with spaces, hyphens or a + if you like.";
export const EMAIL_WORDS = "That is not an email address. It looks like hello@yourcafe.in.";

/** What is wrong with the address as typed, or null. Empty is none, and fine. */
export function addressProblem(typed: string): string | null {
  const lines = addressLines(typed);
  if (lines.length > maxAddressLines) return `Keep the address to ${maxAddressLines} lines.`;
  for (const [i, line] of lines.entries()) {
    if ([...line].length > maxAddressLineChars) {
      return `Keep line ${i + 1} of the address to ${maxAddressLineChars} characters.`;
    }
    const ch = unprintable(line);
    if (ch !== null) {
      return `Line ${i + 1} of the address has ${shownCharacter(ch)}, which the printer cannot print. Use letters, digits and common punctuation.`;
    }
  }
  return null;
}

/** Whether a phone number, as kept, is one a guest could dial: as the server's order.ValidPhone. */
export function validPhone(phone: string): boolean {
  if (phone === "" || phone.length > maxPhoneChars) return false;
  if (!/^\+?[0-9 ()-]*$/.test(phone)) return false;
  const digits = phone.replace(/[^0-9]/g, "").length;
  return digits >= minPhoneDigits && digits <= maxPhoneDigits;
}

/** What is wrong with the phone number as typed, or null. Empty is none, and fine. */
export function phoneProblem(typed: string): string | null {
  const phone = cleanPhone(typed);
  return phone === "" || validPhone(phone) ? null : PHONE_WORDS;
}

/** Whether an email address, as kept, has an address's shape: as the server's order.ValidEmail. */
export function validEmail(email: string): boolean {
  if (email === "" || [...email].length > maxEmailChars) return false;
  if (!/^[\x21-\x7e]+$/.test(email) || /[<>]/.test(email)) return false;
  const at = email.indexOf("@");
  if (at < 1 || at !== email.lastIndexOf("@")) return false;
  const domain = email.slice(at + 1);
  const dot = domain.lastIndexOf(".");
  return dot > 0 && dot < domain.length - 1 && !domain.startsWith(".");
}

/** What is wrong with the email as typed, or null. Empty is none, and fine. */
export function emailProblem(typed: string): string | null {
  const email = cleanEmail(typed);
  if (email === "") return null;
  if ([...email].length > maxEmailChars) return `Keep the email address to ${maxEmailChars} characters.`;
  return validEmail(email) ? null : EMAIL_WORDS;
}
