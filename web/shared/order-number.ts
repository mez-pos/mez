// The daily order number as every screen writes it (Phase 19 Task 5,
// ADR-431): "#0142", what the till, the kitchen and the counter call an
// order by, where the ord_ id once stood. Four figures at least, so a
// column of them reads down; the token's face and weight are the screen's
// (tokens.md: Geist 700, tabular, always ink, never boxed).

/** "#0142"; "" for an order opened before numbers existed, which a screen names by its table or its time instead. */
export function orderNumberText(n: number): string {
  if (!Number.isInteger(n) || n < 1) return "";
  return `#${String(n).padStart(4, "0")}`;
}
