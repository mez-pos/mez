// The pass as a list (KDS-50, ADR-767): opened from a small ticket in the dock
// or its "+7 more", every ticket ready, oldest first, with what is in it and
// the buttons the dock had no room for. Opened from a ticket, it opens at it.
//
// As Done today does, the board closes it before a move: the move's toast, its
// Undo and an error are the board's, and a sheet would hide them.

import { useEffect, useRef } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton, selectedRing } from "../../../shared/ui/focus";
import { useClock } from "../../../shared/use-clock";
import { ticketId } from "./board-prefs";
import { PassAllergies } from "./card-parts";
import { passButtons, passWord, type PassButton } from "./dock-logic";
import { PassGlyph, passMoveOf, readyAge, ReadyFor } from "./DockPass";
import { allVoided, hasAllergy, passLines, tapHeld, whereParts, whereText } from "./kitchen-logic";
import type { Pending } from "./move-queue";
import { useNotTaken } from "./NotTaken";
import { offeredAt, type UndoOffers } from "./undo-logic";

interface PassListProps {
  /** Null while it is shut; `at` is the ticket it was opened from, null from "+7 more". */
  open: { readonly at: string | null } | null;
  onClose: () => void;
  /** The tickets on the pass, oldest first. */
  ready: readonly KitchenTicketResponse[];
  pending: ReadonlyMap<string, Pending>;
  failed: ReadonlyMap<string, Pending>;
  /** The board's, which close the list first; null as on the pass (ADR-180, ADR-452). */
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  onServe: ((t: KitchenTicketResponse) => void) | null;
  offers: UndoOffers;
}

export function PassList({ open, onClose, ...list }: PassListProps) {
  return (
    <Sheet open={open !== null} onClose={onClose} title="On the pass">
      {open && <Tickets at={open.at} onClose={onClose} {...list} />}
    </Sheet>
  );
}

const faces: Readonly<Record<PassButton, string>> = {
  serve: "bg-accent text-accent-fg hover:bg-accent-hover",
  recall: "border border-line-strong hover:bg-raised-high",
  clear: "border border-line-strong hover:bg-raised-high",
  undo: "bg-highlight text-highlight-fg",
};

function Tickets({ at, onClose, ready, pending, failed, onRecall, onServe, offers }: Omit<PassListProps, "open"> & { at: string | null }) {
  const now = useClock(15_000);
  // The sheet lies over the board's own sign.
  const notTaken = useNotTaken();
  // A ticket coming, going, or its Undo turning to Recall changes what is under a finger, and so does a dish voided:
  // its row is shorter, or its buttons are Clear. A tap inside 700 ms of it is not taken, and says so (KDS-3).
  const movedAt = useRef(0);
  const key = ready.map((t) => `${ticketId(t)}:${offeredAt(offers, ticketId(t), "pass") !== null}:${passLines(t)}`).join(",");
  useEffect(() => {
    movedAt.current = Date.now();
  }, [key]);
  // Once the sheet is up, which is after this is drawn: until then there is nowhere to scroll.
  const opened = useRef<HTMLLIElement>(null);
  useEffect(() => {
    const frame = requestAnimationFrame(() => opened.current?.scrollIntoView({ block: "nearest" }));
    return () => cancelAnimationFrame(frame);
  }, []);

  return (
    <>
      {notTaken.sign}
      {ready.length === 0 && <p className="text-lg text-fg-3">The pass is clear.</p>}
      {/* Relative: the buttons' words for a screen reader are placed from here, so those scrolled out of view stay in the
          sheet's own scroll, and do not give the dialog a second one. */}
      <ul className="relative grid gap-2">
        {ready.map((t) => {
          const id = ticketId(t);
          const { lead, main } = whereParts(t);
          const voided = allVoided(t);
          const busy = passMoveOf(pending.get(id)?.button ?? null);
          const failedAt = passMoveOf(failed.get(id)?.button ?? null);
          const onUndo = offeredAt(offers, id, "pass");
          const buttons = passButtons({ canRecall: onRecall !== null, canServe: onServe !== null, voided, undo: onUndo !== null || busy === "undo" });
          const press = (button: PassButton) => {
            if (pending.has(id) || tapHeld(movedAt.current)) notTaken.say();
            else if (button === "serve") onServe?.(t);
            else if (button === "undo") {
              onClose();
              onUndo?.();
            } else onRecall?.(t);
          };
          return (
            <li key={id} ref={id === at ? opened : undefined}>
              <article
                aria-label={`${whereText(t)}, ${voided ? "voided" : "ready"}${hasAllergy(t) ? ", allergy" : ""}`}
                className={cx("flex flex-wrap items-center gap-x-4 gap-y-2.5 rounded-card border border-line bg-raised p-3", id === at && selectedRing)}
              >
                <div className="min-w-0 flex-1 basis-56">
                  <h3 className="flex flex-wrap items-center gap-x-2.5 font-title text-title leading-tight">
                    <span>
                      {lead && <span className="text-lg text-fg-2">{lead} · </span>}
                      {main}
                    </span>
                    {voided ? <span className="text-base font-semibold text-danger">Voided</span> : <ReadyFor {...readyAge(t, now)} className="text-base" />}
                  </h3>
                  <p className="mt-1 text-lg leading-snug text-fg-2">{passLines(t)}</p>
                  <PassAllergies ticket={t} className="mt-1.5" />
                </div>
                {buttons.length > 0 && (
                  <div className="flex grow gap-tap-gap sm:grow-0">
                    {buttons.map((button, i) => (
                      // The last is one element whatever it says, as on the pass: a focus on Undo is on Recall after it (ADR-587).
                      <button
                        key={i === buttons.length - 1 ? "last" : button}
                        type="button"
                        aria-disabled={pending.has(id)}
                        onClick={() => press(button)}
                        className={cx(
                          "flex min-h-tap min-w-32 grow items-center justify-center gap-2 whitespace-nowrap rounded-button px-4 text-lg font-semibold aria-disabled:opacity-50",
                          faces[button],
                          focusButton,
                        )}
                      >
                        <PassGlyph button={button} failed={failedAt} />
                        {passWord(button, busy)}
                        <span className="sr-only"> {whereText(t)}</span>
                      </button>
                    ))}
                  </div>
                )}
              </article>
            </li>
          );
        })}
      </ul>
    </>
  );
}
