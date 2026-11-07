// The head of the table's panel (T12, Phase 19 Task 11b, ADR-441): the table's
// name, its state as a chip with one line of who is there and since when, and,
// for a table with an order, three figures (how long the party has sat, the
// bill, the kitchen). Below xl it carries the way to close the panel, which
// lies over the floor there, or upright under it (Task 22b4), taking its height.

import { XIcon } from "lucide-react";
import type { ReactNode } from "react";
import type { LiveTableResponse } from "../../../shared/api-types";
import { StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { tablePaid } from "../../../shared/ui/status";
import type { FigureTone } from "./panel-logic";

export interface PanelHeadProps {
  /** "Table T4", or "Table T4 + T7" for a party over joined tables. */
  title: string;
  table: LiveTableResponse;
  /** "6 guests · seated 1:32 PM". */
  subline: string;
  /** Lets go of the table: below xl, that gives the floor back its room. */
  onClose: () => void;
  /** The order's More actions, beside the name. */
  more?: ReactNode;
  /** The figures, or the way back to the table's other orders. */
  children?: ReactNode;
}

export function PanelHead({ title, table: t, subline, onClose, more, children }: PanelHeadProps) {
  return (
    <header className="border-b border-line px-5 pb-4 pt-4 short:pb-3 short:pt-3">
      <div className="flex items-center gap-2">
        <h2 className="min-w-0 flex-1 truncate font-title text-title leading-tight">{title}</h2>
        {more}
        {/* Over the floor, the panel hides tables: this gives them back. Beside it, there is nothing to uncover. */}
        <button
          type="button"
          onClick={onClose}
          // Not "Close the table": that would sound like settling it.
          aria-label="Show the whole floor"
          className={cx(
            "flex size-tap shrink-0 items-center justify-center rounded-button border border-line bg-raised hover:bg-raised-high xl:hidden",
            focusButton,
          )}
        >
          <XIcon aria-hidden="true" size={20} />
        </button>
      </div>
      {/* The chip on the line under the name, so a joined party's name keeps its room at 1024. */}
      <div className="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1">
        <StatusChip status={{ kind: "table", status: t.status, paid: tablePaid(t) }} />
        <span className="text-sm text-fg-3">{subline}</span>
      </div>
      {children}
    </header>
  );
}

const figureTones: Readonly<Record<FigureTone, { box: string; label: string }>> = {
  plain: { box: "bg-canvas text-fg", label: "text-fg-3" },
  warning: { box: "bg-chip-warning-bg text-chip-warning-fg", label: "" },
  info: { box: "bg-chip-info-bg text-chip-info-fg", label: "" },
  success: { box: "bg-chip-success-bg text-chip-success-fg", label: "" },
  danger: { box: "bg-chip-danger-bg text-chip-danger-fg", label: "" },
};

export interface PanelFigure {
  readonly label: string;
  readonly value: ReactNode;
  readonly tone: FigureTone;
}

/**
 * Three figures across: a label over what it comes to, in its state's tint
 * when it has one (T12). The middle one is the bill, the widest figure, so it
 * takes more of the row: "₹12,345.00" and "Preparing" both fit a 320px panel at 1024.
 */
export function PanelFigures({ figures }: { figures: readonly PanelFigure[] }) {
  return (
    <dl className="mt-3 grid grid-cols-[1fr_1.25fr_1fr] gap-2 short:mt-2">
      {figures.map((f) => {
        const tone = figureTones[f.tone];
        return (
          <div key={f.label} className={cx("min-w-0 rounded-card px-2 py-2 short:py-1.5", tone.box)}>
            <dt className={cx("truncate text-sm", tone.label)}>{f.label}</dt>
            <dd className="mt-0.5 truncate font-title text-base tabular-nums leading-tight">{f.value}</dd>
          </div>
        );
      })}
    </dl>
  );
}
