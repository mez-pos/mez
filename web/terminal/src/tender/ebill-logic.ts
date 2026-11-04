// Send the e-bill (Phase 19 Task 15d2b, ADR-462): whether the paid panel
// offers it, and the QR the server drew as an image the till can show. No
// React in this file.

/** How long the e-bill stays on the till's screen before the sheet closes itself: the guest has scanned it by then. */
export const EBILL_SHOWN_MS = 60_000;

/** Whether the paid panel offers the e-bill: the venue's reach a guest's phone from outside, and the bill is invoiced. */
export function offersEBill(venueEBills: boolean | undefined, invoiced: boolean): boolean {
  return venueEBills === true && invoiced;
}

/**
 * The server's SVG as an image's address. An <img> never runs what an SVG
 * carries, so the drawing is shown and nothing in it is trusted.
 */
export function svgImage(svg: string): string {
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
}
