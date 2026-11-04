// The logo above the venue's name on paper (Phase 19 Task 16b2, ADR-468):
// what the back office checks before it sends a picture, and how it words
// the logo the server made. No React in this file.

import type { LogoResponse } from "../../../shared/api-types";

/** The largest picture the server takes (settings.MaxLogoBytes): 2 MB. */
export const MAX_LOGO_BYTES = 2 * 1024 * 1024;

/** The kinds of picture a logo is made from. */
export const LOGO_TYPES = ["image/png", "image/jpeg"] as const;

/** A thermal printer prints 8 dots to the millimetre (203 dpi). */
const DOTS_PER_MM = 8;

/**
 * Why a chosen file cannot be sent, in words, or null when it can: the
 * server would refuse it, and a phone's photo is many megabytes to send for
 * nothing over a venue's wifi.
 */
export function logoFileProblem(file: Pick<File, "type" | "size">): string | null {
  if (!(LOGO_TYPES as readonly string[]).includes(file.type)) return "Choose a PNG or a JPEG picture.";
  if (file.size > MAX_LOGO_BYTES) return "That picture is over 2 MB. A logo needs far less: save it smaller and try again.";
  return null;
}

/** How big the logo prints: "48 mm wide, 23 mm tall". */
export function logoSizeText(logo: Pick<LogoResponse, "width" | "height">): string {
  const mm = (dots: number) => Math.max(1, Math.round(dots / DOTS_PER_MM));
  return `${mm(logo.width)} mm wide, ${mm(logo.height)} mm tall`;
}

/**
 * The logo as a preview's key knows it: a new or removed logo changes the
 * sample receipt, so the preview is asked again.
 */
export function logoIdentity(logo: LogoResponse | undefined): string {
  return logo ? `${logo.width}x${logo.height}:${logo.image.length}:${logo.image.slice(-24)}` : "none";
}
