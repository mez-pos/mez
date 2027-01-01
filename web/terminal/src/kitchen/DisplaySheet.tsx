// What this display is set to, opened from the dock: its tickets' size
// (ADR-752), the four switches that were a row on the board's foot (ADR-443;
// K2): the chime, the late reminder, a table's tickets kept together and night;
// its tickets' layout (ADR-743); and its station. All are set once for the
// wall the display hangs on and seldom after, so they are a tap away and take
// nothing from the tickets (ADR-752, 8). Each is the device's own
// (board-prefs.ts, ADR-381, ADR-392). The board behind changes as each is
// tapped, to be judged by eye.
//
// Left out, and why. Auto advance: nothing here moves a ticket on its own, and
// a ticket that left the board unmade would be a lost dish. Mark all complete:
// no ticket is "complete" on this board (a ready one waits to be collected,
// ADR-090), and one tap that clears a pass has no undo.

import { CheckIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { stroke } from "../../../shared/ui/stroke";
import { Switch } from "../../../shared/ui/Switch";
import { boardLayouts, readTicketSize, ticketSizes, writeTicketSize, type BoardLayout, type BoardPrefs, type TicketSize } from "./board-prefs";

interface Words {
  name: string;
  said: string;
}

const layoutWords: Readonly<Record<BoardLayout, Words>> = {
  Paged: { name: "Paged", said: "A page at a time, the pass under it" },
  Lanes: { name: "Lanes", said: "New, Preparing and Ready side by side" },
  Cards: { name: "Cards", said: "Every ticket on one page that scrolls" },
};

// Chosen by how far off the display is read, and nothing else on the board tells a kitchen so (ADR-752).
const sizeWords: Readonly<Record<TicketSize, Words>> = {
  compact: { name: "Compact", said: "The most tickets, for a tablet at the station" },
  regular: { name: "Regular", said: "For a screen about an arm's length away" },
  far: { name: "Far", said: "The largest, for a screen read from across the kitchen" },
};

interface DisplaySheetProps {
  open: boolean;
  onClose: () => void;
  /** The station board's layout; the expo's has one, and does not ask. */
  layout?: { chosen: BoardLayout; onChoose: (layout: BoardLayout) => void };
  size: TicketSize;
  onSize: (size: TicketSize) => void;
  prefs: BoardPrefs;
  onPrefs: (prefs: BoardPrefs) => void;
  /** Group by table is offered: not on the expo's board, whose cards are a table's already (ADR-453). */
  groupable?: boolean;
  onChangeStation: () => void;
}

export function DisplaySheet({ open, onClose, layout, size, onSize, prefs, onPrefs, groupable = true, onChangeStation }: DisplaySheetProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Display">
      <div className="grid gap-6">
        <Choices title="Ticket size" options={ticketSizes} words={sizeWords} chosen={size} onChoose={onSize} />
        <div role="group" aria-label="This display" className="grid gap-2">
          <p className="text-lg font-semibold">This display</p>
          <Switch {...setting} label="Sound" on={prefs.sound} onChange={(sound) => onPrefs({ ...prefs, sound })} />
          {/* Heard only with Sound on, so Off, and dimmed, with it off: the device keeps its own choice (ADR-448). */}
          <Switch
            {...setting}
            label="Late reminder"
            on={prefs.sound && prefs.lateReminder}
            disabled={!prefs.sound}
            onChange={(lateReminder) => onPrefs({ ...prefs, lateReminder })}
          />
          {groupable && <Switch {...setting} label="Group by table" on={prefs.groupByTable} onChange={(groupByTable) => onPrefs({ ...prefs, groupByTable })} />}
          <Switch {...setting} label="Night" on={prefs.night} onChange={(night) => onPrefs({ ...prefs, night })} />
        </div>
        {layout && <Choices title="Ticket layout" options={boardLayouts} words={layoutWords} chosen={layout.chosen} onChoose={layout.onChoose} />}
        <ChangeStation onChange={onChangeStation} />
      </div>
    </Sheet>
  );
}

/** Every switch here: a row with its state at the right, its words read at the board. */
const setting = { layout: "row", size: "lg", className: "border border-line px-4" } as const;

/** How long Change station waits for its second tap. */
const ARMED_MS = 4000;

/**
 * Leaving the board for the choice of station takes a second tap: a wet hand
 * does not take the tickets off the screen (KDS-15). Armed is this button's
 * own, so a sheet closed and opened again asks afresh.
 */
function ChangeStation({ onChange }: { onChange: () => void }) {
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const timer = setTimeout(() => setArmed(false), ARMED_MS);
    return () => clearTimeout(timer);
  }, [armed]);
  return (
    <button
      type="button"
      onClick={() => {
        if (!armed) return setArmed(true);
        setArmed(false);
        onChange();
      }}
      className={cx(
        "min-h-tap rounded-button border px-4 text-lg font-semibold",
        focusButton,
        armed ? "border-highlight bg-highlight text-highlight-fg" : "border-line-strong bg-raised hover:bg-raised-high",
      )}
    >
      {armed ? "Tap again to change station" : "Change station"}
    </button>
  );
}

interface ChoicesProps<T extends string> {
  title: string;
  options: readonly T[];
  words: Readonly<Record<T, Words>>;
  chosen: T;
  onChoose: (option: T) => void;
}

/** One thing the display is set to: a radio group, each choice with a line on what it is for. */
function Choices<T extends string>({ title, options, words, chosen, onChoose }: ChoicesProps<T>) {
  return (
    <div role="radiogroup" {...radioGroup} aria-label={title} className="grid gap-2">
      <p className="text-lg font-semibold">{title}</p>
      {options.map((option) => {
        const on = chosen === option;
        return (
          <button
            key={option}
            type="button"
            role="radio"
            aria-checked={on}
            onClick={() => onChoose(option)}
            className={cx(
              "flex min-h-tap items-center gap-3 rounded border px-4 py-2 text-left",
              focusButton,
              on ? "border-accent bg-selected" : "border-line-strong bg-raised hover:bg-raised-high",
            )}
          >
            <span className="min-w-0 flex-1">
              <span className="block text-lg font-semibold">{words[option].name}</span>
              <span className="block text-base text-fg-2">{words[option].said}</span>
            </span>
            {/* A tick on the chosen one, its room kept on the rest: a border's colour alone is lost across a dim kitchen. */}
            <CheckIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} className={cx("shrink-0", !on && "invisible")} />
          </button>
        );
      })}
    </div>
  );
}

interface TicketSizeChoice {
  /** For the board's `main`, as `data-ticket-size`: every `--ticket-*` token under it is the size's (ticket-sizes.css). */
  size: TicketSize;
  /** Keeps it on this device. */
  setSize: (size: TicketSize) => void;
}

/** This display's ticket size. */
export function useTicketSize(): TicketSizeChoice {
  const [size, setSize] = useState(() => readTicketSize(browserStorage("local")));
  return {
    size,
    setSize: (next) => {
      setSize(next);
      writeTicketSize(browserStorage("local"), next);
    },
  };
}
