// Where the venue is and how it is reached, as a document carried them
// (Phase 20 Task 28a, ADR-601): the lines a screen shows under the venue's
// names, in the order the paper prints them (escpos's seller).

/** What of a seller's snapshot says where it is and how it is reached. */
export interface SellerContact {
  readonly address?: readonly string[];
  readonly phone?: string;
  readonly email?: string;
}

/** The address a line to a line, then "Phone …", then the email; none for a document issued without them. */
export function sellerContact(seller: SellerContact): string[] {
  const lines = (seller.address ?? []).filter((l) => l.trim() !== "");
  if (seller.phone) lines.push(`Phone ${seller.phone}`);
  if (seller.email) lines.push(seller.email);
  return lines;
}
