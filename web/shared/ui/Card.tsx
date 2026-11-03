// A raised surface: a white card on the stone canvas, one hairline and one
// faint shadow, 12px corners (tokens.md). At night the shadow resolves to
// none and the hairline carries the edge, so the same card works on both.

import type { HTMLAttributes } from "react";
import { cx } from "./cx";

export interface CardProps extends HTMLAttributes<HTMLDivElement> {
  padding?: "none" | "md" | "lg";
}

// 16px, 12 on a short screen (tokens.md, Spacing); lg is the back office's page card.
const paddings = { none: "", md: "p-4 short:p-3", lg: "p-6" } as const;

export function Card({ padding = "md", className, ...rest }: CardProps) {
  return <div className={cx("rounded-card border border-line bg-raised text-fg shadow-card", paddings[padding], className)} {...rest} />;
}
