// A panel that opens under its button is kept on the screen (BO-32). One hung
// from its button's right edge ran off the left of a phone: the Sales range's
// Today and This month out of reach, From showing its last 65px. Where it
// crosses an edge it is moved sideways, as little as brings it 16px in; one
// wider than the screen less those margins starts 16px from the left. One
// that crosses no edge stays where its button put it, however near.

/** How far the panel keeps from the screen's edges. */
export const screenMargin = 16;

/**
 * How far to move a panel sideways, in px, positive to the right: none where
 * it lies within `width`, else as far as brings it `margin` in from the edge
 * it crossed. `left` and `right` are its edges as drawn, from the screen's
 * left.
 */
export function nudge(left: number, right: number, width: number, margin = screenMargin): number {
  if (!(width > 0) || !(right >= left)) return 0;
  if (left >= 0 && right <= width) return 0;
  if (right - left > width - 2 * margin) return margin - left;
  if (left < 0) return margin - left;
  return width - margin - right;
}
