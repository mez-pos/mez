// One order on the expo's board (Phase 19 Task 14b2b2, ADR-453): what it is
// for and how long it has waited, in a head band, then its tickets, each under
// its station and where it is ("Kitchen · Preparing", "Bar · Ready"), and one
// Served that takes what is on the pass to the table (ADR-452).
//
// It is a station's card turned to the expo's question: not what to make, but
// what is ready to run. Everything up turns the band green and says ALL UP;
// some up says "1/2 up" before its source, and Served names the stations it
// takes ("Served · Bar"), so the coffee goes before the dosa is made. Time
// escalates the card as a station's does (tokens.md), by the expo station's
// own minutes. The dishes are read-only: a dish is done at its station
// (ADR-449). With nothing up there is nothing to press, and the card ends with
// its last dish (ADR-759).

import { CheckIcon, TriangleAlertIcon } from "lucide-react";
import { memo } from "react";
import type { ExpoOrderResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { portions } from "./board-prefs";
import { CardName, Dish, Note, Source } from "./card-parts";
import {
  action,
  actionGlyph,
  band,
  bareEnd,
  bareFoot,
  chipLate,
  chipQuiet,
  chipRow,
  chipShape,
  chipWaiting,
  frame,
  lateEdge,
  lateTimer,
  pickedEdge,
} from "./card-styles";
import {
  chipWord,
  expoStage,
  firstSent,
  orderHasAllergy,
  servedLabel,
  stageWords,
  stationName,
  toneOf,
  upSaid,
  upWord,
  type ExpoStage,
  type ExpoTone,
} from "./expo-logic";
import { slotKey } from "./keys-logic";
import { isTakeaway, sourceText, ticketChip, whereParts, whereText } from "./kitchen-logic";
import { useTimerTone } from "./use-timer-tone";

interface Look {
  /** The card's edge. */
  card: string;
  /** The head band's ground, none while in time and still making, and the line under it. */
  band: string;
  /** The order's chip. */
  chip: string;
  /** The timer's digits. */
  timer: string;
}

// tokens.md, "A kitchen card", with the expo's own first: all up is green, solid on its tint, since it is
// the one thing to do now. Waiting and Late as a station's card has them.
const looks: Readonly<Record<ExpoTone, Look>> = {
  up: { card: "border-rule-success/30", band: "border-rule-success/30 bg-chip-success-bg", chip: "bg-success text-success-fg", timer: "" },
  calm: { card: "border-line", band: "border-line", chip: chipQuiet, timer: "" },
  waiting: { card: "border-rule-warning/30", band: "border-rule-warning/30 bg-chip-warning-bg", chip: chipWaiting, timer: "text-highlight-text" },
  late: { card: lateEdge, band: "border-rule-danger/30 bg-chip-danger-bg", chip: chipLate, timer: lateTimer },
};

// A ticket's station and where it is: the stage's colour on its chip.
const stageLook: Readonly<Record<ExpoStage, { chip: string }>> = {
  new: { chip: chipQuiet },
  preparing: { chip: "bg-chip-info-bg text-chip-info-fg" },
  ready: { chip: "bg-chip-success-bg text-chip-success-fg" },
};

interface ExpoCardProps {
  order: ExpoOrderResponse;
  /** Each station's name, by its code. */
  names: ReadonlyMap<string, string>;
  /** Who sent its first ticket, as this board calls them (senderNames); empty for a guest's phone. */
  by: string;
  /** The expo station's two times, in minutes (ADR-447). */
  warnAfter: number;
  lateAfter: number;
  /** This order's Served is on its way, sent or waiting its turn (ADR-763). */
  busy: boolean;
  /** Its Served failed in the last seconds (ADR-764). */
  failed: boolean;
  /** Serves what is on the pass; null for someone who may only look (ADR-180). The same for every card. */
  onServe: ((order: ExpoOrderResponse) => void) | null;
  /** A later course's name by its number, for a ticket's chip (KDS-12); null where the menu names none. The same for every card. */
  courseName: (course: number) => string | null;
  /** Its slot, 1 to 10 (the tenth on 0), when the device has a keyboard and it is on the page in view (EK-6, ADR-592); 0 with no key. */
  slot?: number | null;
  /** Picked by the keys: Enter or Space serves it. */
  selected?: boolean;
}

/** An order's card. Drawn again only when it changes, or its tone does: its digits tick by themselves (TECH-19). */
export const ExpoCard = memo(function ExpoCard({
  order: o,
  names,
  by,
  warnAfter,
  lateAfter,
  busy,
  failed,
  onServe,
  courseName,
  slot = null,
  selected = false,
}: ExpoCardProps) {
  const lead = o.tickets[0];
  const sent = firstSent(o);
  const time = useTimerTone(sent, warnAfter, lateAfter);
  const up = upWord(o);
  const tone = toneOf(o, time);
  const look = looks[tone];
  const label = servedLabel(o, names);
  if (!lead) return null;
  const notes = lead.notes;
  // Each ticket's later course or add-on, said in the card's name as a station's card says its chip.
  const laters = o.tickets.flatMap((t) => ticketChip(t, courseName) ?? []);
  // Nothing to press: nothing of it is up, or someone who may only look.
  const bare = !(onServe && label);

  return (
    <article
      aria-label={`${whereText(lead)}, ${up.toLowerCase()}${time === "calm" ? "" : `, ${time}`}${orderHasAllergy(o) ? ", allergy" : ""}${isTakeaway(lead) ? ", takeaway" : ""}${laters.map((c) => `, ${c}`).join("")}${slot ? `, key ${slotKey(slot)}` : ""}${selected ? ", picked" : ""}`}
      // As a station's card: each part after the first, past a column's foot, keeps a strip for "T6 · continued",
      // and each before the last one at its foot, where the board says it goes on.
      // Picked by the keys: its edge in the ink and a ring inside it, as a station's card is picked (EK-9).
      className={cx(frame, bare && bareFoot, selected ? pickedEdge : look.card)}
    >
      <header className={cx(band, look.band)}>
        {/* The timer keeps Waiting's and Late's colour when all is up: the table has waited, and it shows. */}
        <CardName
          name={whereParts(lead).main}
          slot={slot}
          sentAt={sent}
          timer={time === "calm" ? "" : looks[time].timer}
          allergy={orderHasAllergy(o)}
          takeaway={isTakeaway(lead)}
        />
        <p className={chipRow}>
          <span className={cx(chipShape, look.chip)}>{chipWord(o, time)}</span>
          <Source far={upSaid(o, time)} from={sourceText(lead, by)} allergy={orderHasAllergy(o)} takeaway={isTakeaway(lead)} />
        </p>
      </header>

      {notes.length > 0 && <Note className="mt-1.5">{notes.join(" · ")}</Note>}

      {o.tickets.map((t, i) => {
        const stage = expoStage(t);
        // A later course or a later send to the station, as the station's own card says it (KDS-12, EK-6).
        const later = ticketChip(t, courseName);
        return (
          <section key={t.ticket_seq} className="mt-2">
            <h4 className="flex break-after-avoid items-center gap-2 text-ticket-dish font-bold leading-tight">
              <span className="min-w-0 truncate">{stationName(names, t.station)}</span>
              <span className={cx(chipShape, stageLook[stage].chip)}>{stageWords[stage]}</span>
              {later && <span className={cx(chipShape, chipQuiet)}>{later}</span>}
            </h4>
            <ul className={cx("divide-y divide-line", bare && i === o.tickets.length - 1 && bareEnd)}>
              {portions(t.lines, stage === "ready").map((l) => (
                <li key={l.row} data-dishes={l.status === "voided" ? 0 : l.qty} className="break-inside-avoid">
                  <Dish line={l} onTap={null} onPass={stage === "ready"} />
                </li>
              ))}
            </ul>
          </section>
        );
      })}

      {onServe && label && (
        // aria-disabled, not disabled, while a Served is out: a disabled button lets go of the keyboard's focus.
        <button type="button" aria-disabled={busy} onClick={() => onServe(o)} className={action({ picked: selected, failed })}>
          {failed ? (
            <TriangleAlertIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
          ) : (
            <CheckIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
          )}
          {busy ? "Serving" : label}
        </button>
      )}
    </article>
  );
});
