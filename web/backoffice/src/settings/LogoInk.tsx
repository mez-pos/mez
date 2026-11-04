// The venue's logo as it prints (Phase 19 Task 16b2, ADR-468): the server's
// PNG, black dots on a transparent ground, laid as a mask over the text
// colour, so it reads as print on the paper strip in either theme and is
// exactly the dots the printer makes.

import type { CSSProperties } from "react";

interface LogoInkProps {
  /** The PNG as a data address. */
  image: string;
  /** Its size in dots, for its shape. */
  dots: number;
  rows: number;
  /** How wide it is drawn: a CSS width. */
  width: string;
  label: string;
}

export function LogoInk({ image, dots, rows, width, label }: LogoInkProps) {
  const mask = `url("${image}")`;
  const style: CSSProperties = {
    width,
    maxWidth: "100%",
    aspectRatio: `${dots} / ${rows}`,
    backgroundColor: "var(--fg)",
    maskImage: mask,
    WebkitMaskImage: mask,
    maskSize: "100% 100%",
    WebkitMaskSize: "100% 100%",
    maskRepeat: "no-repeat",
    WebkitMaskRepeat: "no-repeat",
  };
  return <div role="img" aria-label={label} className="mx-auto" style={style} />;
}
