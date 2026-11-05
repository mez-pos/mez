// One of the four figures along the top of the dashboard (Phase 19 Task
// 17b, B1): what it is, the figure, and a line under it. No icon in a
// tinted round: the number is the thing.

import { ClockIcon, MinusIcon, TrendingDownIcon, TrendingUpIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Card } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import type { Note } from "./today-logic";

interface FigureProps {
  label: string;
  /** The figure, or the words in its place while it is read. */
  children: ReactNode;
  note?: ReactNode;
}

export function Figure({ label, children, note }: FigureProps) {
  return (
    <Card padding="md" className="flex min-w-0 flex-col gap-1">
      <p className="text-sm text-fg-2">{label}</p>
      <div className="text-total font-bold leading-tight">{children}</div>
      {note && <div className="text-sm text-fg-2">{note}</div>}
    </Card>
  );
}

const trends = {
  up: { icon: TrendingUpIcon, ink: "text-success" },
  down: { icon: TrendingDownIcon, ink: "text-danger" },
  same: { icon: MinusIcon, ink: "text-fg-muted" },
} as const;

/** A figure beside last week's: an arrow and the words, which say the direction themselves. Never the colour alone. */
export function ChangeLine({ note }: { note: Note }) {
  const trend = note.direction ? trends[note.direction] : null;
  return (
    <span className="flex items-start gap-1.5">
      {trend && <trend.icon aria-hidden="true" size={14} strokeWidth={stroke.bold} className={cx("mt-0.5 shrink-0", trend.ink)} />}
      <span>{note.text}</span>
    </span>
  );
}

/** The busiest hour so far, under the guests. */
export function BusiestLine({ span }: { span: string }) {
  return (
    <span className="flex items-start gap-1.5">
      <ClockIcon aria-hidden="true" size={14} className="mt-0.5 shrink-0 text-fg-muted" />
      <span>Busiest hour: {span}</span>
    </span>
  );
}
