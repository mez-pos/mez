// Who sent a ticket, as its card says it (KDS-53, ADR-767): a first name, which is what is called across a kitchen
// and is short enough to stand before the order's number. No React here, so all of it is tested directly.

import type { KitchenTicketResponse } from "../../../shared/api-types";

interface Parts {
  readonly full: string;
  /** The name they are called by: the first word that is more than an initial or a title ("K. Ramesh" is Ramesh). */
  readonly first: string;
  /** The first letter of their other name, the last of them; "" with none. */
  readonly initial: string;
}

const letters = (word: string) => word.replace(/[^\p{L}\p{M}\p{N}]/gu, "");
// Written before a name and never called: "Md. Irfan" is Irfan.
const titles = /^(md|mohd|mr|mrs|ms|dr)$/i;
/** More than one letter, whatever signs the letter carries ("கே." is an initial), and not a title. */
const isCalled = (word: string) => (word.match(/[\p{L}\p{N}]/gu) ?? []).length > 1 && !titles.test(letters(word));

function partsOf(full: string): Parts {
  const words = full.trim().split(/\s+/);
  const at = words.findIndex(isCalled);
  if (at < 0) return { full, first: words.join(" "), initial: "" };
  const other = words.filter((_, i) => i !== at).at(-1) ?? "";
  // A letter with its marks: a vowel sign alone is not one.
  const [initial = ""] = letters(other).match(/^.\p{M}*/u) ?? [];
  return { full, first: words[at] ?? full, initial: initial.toUpperCase() };
}

const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

/**
 * Everyone who sent a ticket on the board, by their whole name: their first name; with their initial where another on
 * the board has the same first name; and whole where that is the same too.
 */
export function senderNames(tickets: readonly Pick<KitchenTicketResponse, "sent_by">[]): ReadonlyMap<string, string> {
  const people = [...new Set(tickets.flatMap((t) => t.sent_by || []))].map(partsOf);
  const withInitial = (p: Parts) => [p.first, p.initial].filter(Boolean).join(" ");
  return new Map(
    people.map((p) => {
      const others = people.filter((o) => o !== p && same(o.first, p.first));
      if (others.length === 0) return [p.full, p.first];
      return [p.full, others.some((o) => same(withInitial(o), withInitial(p))) ? p.full.trim() : withInitial(p)];
    }),
  );
}
