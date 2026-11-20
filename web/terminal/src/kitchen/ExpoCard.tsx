// One order on the expo's board (Phase 19 Task 14b2b2, ADR-453): what it is
// for and how long it has waited, in a head band, then its tickets, each under
// its station and where it is ("Kitchen · Preparing", "Bar · Ready"), and one
// Served that takes what is on the pass to the table (ADR-452).
//
// It is a station's card turned to the expo's question: not what to make, but
// what is ready to run. Everything up turns the band green and says ALL UP;
// some up says "1 OF 2 UP" and Served names the stations it takes ("Served ·
// Bar"), so the coffee goes before the dosa is made. Time escalates the card
// as a station's does (tokens.md), by the expo station's own minutes. The
// dishes are read-only: a dish is done at its station (ADR-449).

import { CheckIcon } from "lucide-react";
import { memo } from "react";
import type { ExpoOrderResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { Dish, Note, Timer } from "./card-parts";
import { action, chipShape, figures } from "./card-styles";
import { chipWord, expoStage, firstSent, servedLabel, stageWords, stationName, toneOf, upWord, type ExpoStage, type ExpoTone } from "./expo-logic";
import { hasAllergy, sourceParts, whereParts, whereText } from "./kitchen-logic";
import { useTimerTone } from "./use-timer-tone";

interface Look {
  /** The 4px rule along the card's top, and the card's edge. */
  card: string;
  /** The head band's ground: none while in time and still making. */
  band: string;
  /** The order's chip. */
  chip: string;
  /** The timer's digits. */
  timer: string;
}

// tokens.md, "A kitchen card", with the expo's own first: all up is green, solid on its tint, since it is
// the one thing to do now. Waiting and Late as a station's card has them.
const looks: Readonly<Record<ExpoTone, Look>> = {
  up: { card: "border-line border-t-rule-success", band: "bg-chip-success-bg", chip: "bg-success text-success-fg", timer: "" },
  calm: { card: "border-line border-t-rule-neutral", band: "", chip: "border border-line-strong text-fg-2", timer: "" },
  waiting: { card: "border-line border-t-rule-warning", band: "bg-chip-warning-bg", chip: "bg-highlight text-highlight-fg", timer: "text-highlight-text" },
  late: {
    card: "border-2 border-t-4 border-rule-danger",
    band: "bg-chip-danger-bg",
    chip: "border border-rule-danger bg-raised text-danger",
    timer: "text-danger",
  },
};

// A ticket's station and where it is: the stage's colour on its chip and on its dishes' quantities.
const stageLook: Readonly<Record<ExpoStage, { chip: string; qty: string }>> = {
  new: { chip: "bg-chip-warning-bg text-chip-warning-fg", qty: "text-highlight-text" },
  preparing: { chip: "bg-chip-info-bg text-chip-info-fg", qty: "text-info" },
  ready: { chip: "bg-chip-success-bg text-chip-success-fg", qty: "text-success" },
};

interface ExpoCardProps {
  order: ExpoOrderResponse;
  /** Each station's name, by its code. */
  names: ReadonlyMap<string, string>;
  /** The expo station's two times, in minutes (ADR-447). */
  warnAfter: number;
  lateAfter: number;
  /** This card's Served is on its way. */
  busy: boolean;
  /** A Served is on its way: one at a time. */
  disabled: boolean;
  /** Serves what is on the pass; null for someone who may only look (ADR-180). The same for every card. */
  onServe: ((order: ExpoOrderResponse) => void) | null;
}

/** An order's card. Drawn again only when it changes, or its tone does: its digits tick by themselves (TECH-19). */
export const ExpoCard = memo(function ExpoCard({ order: o, names, warnAfter, lateAfter, busy, disabled, onServe }: ExpoCardProps) {
  const lead = o.tickets[0];
  const sent = firstSent(o);
  const time = useTimerTone(sent, warnAfter, lateAfter);
  const up = upWord(o);
  const tone = toneOf(o, time);
  const look = looks[tone];
  const label = servedLabel(o, names);
  if (!lead) return null;
  const notes = lead.notes;
  const source = sourceParts(lead);

  return (
    <article
      aria-label={`${whereText(lead)}, ${up.toLowerCase()}${time === "late" ? ", late" : ""}${o.tickets.some(hasAllergy) ? ", allergy" : ""}`}
      // As a station's card: each part after the first, past a column's foot, keeps a strip for "T6 · continued".
      className={cx("box-decoration-clone overflow-clip rounded-card border border-t-4 bg-raised px-2 pb-2 pt-10 shadow-rest", look.card)}
    >
      {/* Trimmed as a station's card is, and its sender dropped on a narrow band (KDS-27, ADR-506). */}
      <header className={cx("@container -mx-2 -mt-10 break-inside-avoid px-2 pb-1.5 pt-1", look.band)}>
        <div className="flex flex-wrap items-baseline gap-x-1.5">
          <h3 className={cx("min-w-0 wrap-break-word", figures)}>{whereParts(lead).main}</h3>
          {/* The timer keeps Waiting's and Late's colour when all is up: the table has waited, and it shows. */}
          <Timer sentAt={sent} className={time === "calm" ? "" : looks[time].timer} />
        </div>
        <p className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-base leading-tight text-fg-2">
          <span className={cx(chipShape, look.chip)}>{chipWord(o, time)}</span>
          <span className="min-w-0">
            {source.what}
            {source.by && <span className="@max-[20rem]:hidden">{source.what ? ` · ${source.by}` : source.by}</span>}
          </span>
        </p>
      </header>

      {notes.length > 0 && <Note className="mt-2">{notes.join(" · ")}</Note>}

      {o.tickets.map((t) => {
        const stage = expoStage(t);
        return (
          <section key={t.ticket_seq} className="mt-2">
            <h4 className="flex break-after-avoid items-center gap-2 text-lg font-bold leading-tight">
              <span className="min-w-0 truncate">{stationName(names, t.station)}</span>
              <span className={cx(chipShape, stageLook[stage].chip)}>{stageWords[stage]}</span>
            </h4>
            <ul className="divide-y divide-line-soft">
              {t.lines.map((l) => (
                <li key={l.id} className="break-inside-avoid">
                  <Dish line={l} qtyClass={stageLook[stage].qty} onTap={null} disabled={disabled} pending={false} />
                </li>
              ))}
            </ul>
          </section>
        );
      })}

      {onServe &&
        (label ? (
          // aria-disabled, not disabled, while a Served is out: a disabled button lets go of the keyboard's focus.
          <button
            type="button"
            aria-disabled={disabled}
            onClick={() => {
              if (!disabled) onServe(o);
            }}
            className={cx(action, disabled && "opacity-50")}
          >
            <CheckIcon aria-hidden="true" size={24} strokeWidth={stroke.bold} />
            {busy ? "Serving" : label}
          </button>
        ) : (
          <p className="mt-2 break-before-avoid text-lg text-fg-3">Nothing on the pass yet</p>
        ))}
    </article>
  );
});
