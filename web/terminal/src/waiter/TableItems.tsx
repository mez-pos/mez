// The items on a table's screen (W3, Phase 19 Task 19b, ADR-488): course by
// course, each with where it stands (Served, Ready at the pass, With the
// kitchen, To send, Held), and Fire on the next one held back, right where
// it is. The order's notes come first, each in a box, then what is still to
// send with one Send for all of it: a Send sends everything waiting, so it
// is the order's, not a course's. Lines are changed on the order screen,
// where Add to the order goes.

import { FlameIcon, SendIcon, StickyNoteIcon } from "lucide-react";
import type { LineResponse, NoteResponse, OrderResponse } from "../../../shared/api-types";
import { Button, Money } from "../../../shared/ui";
import { chipClass } from "../../../shared/ui/StatusChip";
import { courseGroups, readyLines, servedLines } from "../register/send-logic";
import { courseHeading, courseState, courseWords, lineMark, passLines, type CourseState } from "./table-logic";

interface TableItemsProps {
  order: OrderResponse;
  /** The table's food on the pass, the server's word: what the boards still show (ADR-487). */
  atPass: { readonly since: string } | undefined;
  courseName: (course: number | undefined) => string | null;
  /** The order's own notes, not a line's. */
  notes: readonly NoteResponse[];
  canFire: boolean;
  onFire: (course: number) => void;
  /** How many lines wait to be sent. */
  toSend: number;
  /** Opens the send; null where they cannot go from here. */
  onSend: (() => void) | null;
  /** Why they cannot go from here, said under the Send. */
  sendShut: string | null;
}

export function TableItems({ order, atPass, courseName, notes, canFire, onFire, toSend, onSend, sendShut }: TableItemsProps) {
  const { onPass, gone } = passLines(order, atPass);
  // Gone from the pass is taken, as the boards have it: served, not ready.
  const ready = new Set([...readyLines(order)].filter((id) => !gone.has(id)));
  const served = new Set([...servedLines(order), ...gone]);
  const groups = courseGroups(order, courseName);
  const lines = order.lines.filter((l) => l.status !== "voided");

  const row = (line: LineResponse, state: CourseState) => {
    const mark = lineMark(state, line.id, ready, served);
    const mods = (line.modifiers ?? []).map((m) => m.name).join(" · ");
    return (
      <li key={line.id} className="flex items-baseline gap-3 py-1.5">
        <span className="w-7 shrink-0 text-base tabular-nums text-fg-3">{line.qty}×</span>
        <span className="min-w-0 flex-1 leading-tight">
          <span className="block text-base font-semibold">{line.name}</span>
          {mods && <span className="block text-sm text-fg-3">{mods}</span>}
        </span>
        {mark && <span className={mark === "Ready" ? "text-sm font-semibold text-success" : "text-sm text-fg-3"}>{mark}</span>}
        <Money amount={line.gross} className="shrink-0 text-right text-base" />
      </li>
    );
  };

  return (
    <section aria-label="Items" className="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto rounded-card border border-line bg-raised shadow-card">
      {notes.length > 0 && (
        <ul aria-label="Notes" className="flex flex-col gap-2 border-b border-line p-4">
          {/* A note is a box the eye stops at, as on the kitchen's tickets. */}
          {notes.map((n) => (
            <li key={n.seq} className="flex gap-2.5 rounded-button bg-chip-warning-bg px-3 py-2.5 text-base leading-snug text-chip-warning-fg">
              <StickyNoteIcon aria-hidden="true" size={18} className="mt-0.5 shrink-0" />
              {n.text}
            </li>
          ))}
        </ul>
      )}
      {toSend > 0 && (
        // Held at the top as the items scroll: what is still to send is never out of reach.
        <div className="sticky top-0 z-10 flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-line bg-raised px-4 py-3">
          <p className="text-base">
            {toSend} {toSend === 1 ? "item" : "items"} still to send
          </p>
          <Button className="ml-auto" disabled={!onSend} onClick={onSend ?? undefined}>
            <SendIcon aria-hidden="true" size={17} className="shrink-0" />
            Send to kitchen
          </Button>
          {sendShut && <p className="basis-full text-sm text-fg-3">{sendShut}</p>}
        </div>
      )}
      {lines.length === 0 && <p className="m-auto px-6 py-12 text-center text-base text-fg-muted">Nothing ordered yet. Add to the order to start it.</p>}
      {groups.map((group) => {
        const state = courseState(group, onPass, served);
        const words = state === "none" ? null : courseWords[state];
        return (
          <section key={group.course} aria-label={group.name} className="border-b border-line px-4 py-3 last:border-b-0">
            <div className="flex min-h-tap flex-wrap items-center gap-x-2.5 gap-y-1.5">
              <h3 className="text-meta font-semibold uppercase text-fg-muted">{courseHeading(group, groups.length)}</h3>
              {words && (
                <span className={chipClass(words.tone, "row")}>
                  <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
                  {words.word}
                </span>
              )}
              {group.canFire && (
                <Button className="ml-auto" disabled={!canFire} onClick={() => onFire(group.course)}>
                  <FlameIcon aria-hidden="true" size={17} />
                  Fire {group.name}
                </Button>
              )}
            </div>
            <ul>{group.lines.map((line) => row(line, state))}</ul>
          </section>
        );
      })}
    </section>
  );
}
