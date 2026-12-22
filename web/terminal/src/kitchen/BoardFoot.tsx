// The foot of the kitchen's board (K1, K2; Phase 19 Task 12b, ADR-443): what
// this display is set to, on one row 56px tall (48 on a short screen), at 1024
// as at 1920. Change station and Done today (the drawer of tickets gone from
// the pass, ADR-455), Display (the tickets' layout and the dishes' size,
// ADR-743), then toggles that each say their state as a word,
// "Sound On" (K2): the chime, a table's tickets kept together, the late
// reminder, and night, which is on until a bright kitchen turns it off. Each
// is the device's own choice (board-prefs.ts, ADR-381, ADR-392). On a
// terminal, Lock at the right. Held upright (below 900px, Task 22b4) the row
// wraps to two: at 800 it ran past the screen's edge, Night and Lock with it.
//
// The word, in its colour, is the state, never the command: "Sound off" on a
// button read as "turn the sound off" (KDS-16), so the label is the thing and
// On or Off follows it.
//
// Left out, and why. Settings: a display has one setting besides these, its
// station, so the button says that. Auto advance: nothing here moves a ticket
// on its own, and a ticket that left the board unmade would be a lost dish.
// Mark all complete: no ticket is "complete" on this board (a ready one waits
// to be collected, ADR-090), and one tap that clears a pass has no undo.

import { HistoryIcon, LayoutGridIcon, LockIcon, Settings2Icon } from "lucide-react";
import { useEffect, useState } from "react";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { Switch } from "../../../shared/ui/Switch";
import type { BoardPrefs } from "./board-prefs";
import { clickedByPointer } from "./keys-logic";

/** Who is at the board, on a terminal they signed in on (ADR-179). */
export interface SignedIn {
  name: string;
  /** Signs them out: the terminal goes back to the sign-in screen. */
  onLock: () => void;
  /** They may move tickets (kitchen.work, ADR-180); without it the board is to look at. */
  canWork: boolean;
}

interface BoardFootProps {
  prefs: BoardPrefs;
  onPrefs: (prefs: BoardPrefs) => void;
  onChangeStation: () => void;
  /** Absent on the wall display, which nobody signs in on. */
  signedIn?: SignedIn | undefined;
  /** Group by table is offered: not on the expo's board, whose cards are a table's already (ADR-453). */
  groupable?: boolean;
  /** Opens the done drawer (ADR-455); absent where there is none. */
  onDone?: (() => void) | undefined;
  /** Opens the display's layout and text size (ADR-743). */
  onDisplay: () => void;
}

// The one shape every item in the foot has but its give: each keeps its width, but Lock (lockShape).
// 17px, read from two metres (EK-9, ADR-596): the row's height is its 48px taps', so its words grow in place. Under
// 1280 each item pads 8px a side, not 12: at 1024 the words' 2px more took Change station armed 16px past the row,
// and the padding gives back 48 (ADR-455's spare was 26).
const base = cx("inline-flex min-h-tap items-center gap-2 whitespace-nowrap rounded-button px-2 text-lg font-semibold xl:px-3", focusButton);
const shape = cx(base, "shrink-0");
const plain = cx(shape, "hover:bg-raised-high");
// Lock gives way when the row is full, its name cut and never the row (ADR-448): Change station armed at 1024
// is 89px wider, past the row's spare 26 (ADR-455). Its own shape: cx joins and does not merge, so a
// shrink-0 from the shared shape beside its shrink would hold it.
const lockShape = cx(base, "ml-auto min-w-0 shrink border border-line-strong hover:bg-raised-high");
// Under 1280 the row's words have no glyph but Lock's: at 1024 the three glyphs' 81px are Display and Lock's word.
/** The toggles: the kit's switch, its state as a word (K2), "Sound On". */
const toggle = "shrink-0 rounded-button px-2 hover:bg-raised-high xl:px-3";

export function BoardFoot({ prefs, onPrefs, onChangeStation, signedIn, groupable = true, onDone, onDisplay }: BoardFootProps) {
  // Leaving the board for the choice of station takes a second tap: a wet
  // hand brushing the foot does not take the tickets off the screen (KDS-15).
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const timer = setTimeout(() => setArmed(false), 4000);
    return () => clearTimeout(timer);
  }, [armed]);
  return (
    // A minimum, not a height: a 48px control and the 1px edge are 49, and a fixed 48 would scroll.
    <footer className="flex min-h-14 shrink-0 items-center gap-1 border-t border-line bg-chrome px-3 short:min-h-12 upright:flex-wrap upright:py-1 xl:gap-2 xl:px-4">
      <button
        type="button"
        onClick={() => {
          if (!armed) return setArmed(true);
          setArmed(false);
          onChangeStation();
        }}
        className={armed ? cx(shape, "bg-highlight text-highlight-fg") : plain}
      >
        <Settings2Icon aria-hidden="true" size={19} className="max-xl:hidden" />
        {armed ? "Tap again to change station" : "Change station"}
      </button>
      {onDone && (
        <button
          type="button"
          onClick={(e) => {
            // Opened by a tap, the drawer gives the focus back to the page when it closes, not to this button:
            // a bump bar's Enter then is the board's Bump, not the drawer opened again (EK-9, ADR-598). Opened by
            // a key or a screen reader, the focus comes back here.
            if (clickedByPointer(e)) e.currentTarget.blur();
            onDone();
          }}
          className={plain}
        >
          <HistoryIcon aria-hidden="true" size={19} className="max-xl:hidden" />
          Done today
        </button>
      )}
      {/* Gone for the four seconds Change station is armed, 89px wider: the row at 1024 holds one or the other. */}
      <button
        type="button"
        onClick={(e) => {
          if (clickedByPointer(e)) e.currentTarget.blur();
          onDisplay();
        }}
        className={cx(plain, armed && "max-xl:hidden")}
      >
        <LayoutGridIcon aria-hidden="true" size={19} className="max-xl:hidden" />
        Display
      </button>
      <Switch layout="word" size="lg" className={toggle} label="Sound" on={prefs.sound} onChange={(sound) => onPrefs({ ...prefs, sound })} />
      {groupable && (
        <Switch
          layout="word"
          size="lg"
          className={toggle}
          label="Group by table"
          on={prefs.groupByTable}
          onChange={(groupByTable) => onPrefs({ ...prefs, groupByTable })}
        />
      )}
      {/* Heard only with Sound on, so Off, and dimmed, with it off: the device keeps its own choice (ADR-448). */}
      <Switch
        layout="word"
        size="lg"
        className={toggle}
        label="Late reminder"
        on={prefs.sound && prefs.lateReminder}
        disabled={!prefs.sound}
        onChange={(lateReminder) => onPrefs({ ...prefs, lateReminder })}
      />
      <Switch layout="word" size="lg" className={toggle} label="Night" on={prefs.night} onChange={(night) => onPrefs({ ...prefs, night })} />
      {signedIn && (
        // The one item that gives way at 1024: a long name is cut, never the row (ADR-448).
        <button type="button" onClick={signedIn.onLock} aria-label={`Lock, ${signedIn.name}`} className={lockShape}>
          <LockIcon aria-hidden="true" size={19} className="shrink-0" />
          <span className="truncate">Lock · {signedIn.name}</span>
        </button>
      )}
    </footer>
  );
}
