// Who a document is billed to, as a screen shows it (Phase 20 Task 36c2,
// ADR-633, 6): the lines under the buyer's name, in the order the paper
// prints them (escpos's billedTo). The word for the number is the server's,
// sent with the document; nothing here works one out from a tax profile.

/** A buyer as a document's snapshot names them. */
export interface BilledTo {
  readonly name: string;
  readonly registration?: string;
  readonly address?: readonly string[];
}

/** "GSTIN 27AAACB1234C1ZF": the number under the word sent for it, the number alone where none was sent; null for a buyer with no number. */
export function buyerRegistration(buyer: BilledTo, label: string | undefined): string | null {
  if (!buyer.registration) return null;
  return label ? `${label} ${buyer.registration}` : buyer.registration;
}

/** The registration, then the address a line to a line; none under a name alone. */
export function buyerLines(buyer: BilledTo, label: string | undefined): string[] {
  const registration = buyerRegistration(buyer, label);
  const address = (buyer.address ?? []).filter((l) => l.trim() !== "");
  return registration === null ? address : [registration, ...address];
}
