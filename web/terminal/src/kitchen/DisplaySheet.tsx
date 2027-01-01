// How this display draws its board: the tickets' layout (ADR-743) and their
// size (ADR-752). Set once for the wall it hangs on and seldom after, so both
// are a tap away in the foot, with what else the display is set to, and not in
// the head, where at 1024 the two took All day's dishes off the row (ADR-443).
// The board behind changes as each is tapped, to be judged by eye.

import { CheckIcon } from "lucide-react";
import { useState } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { stroke } from "../../../shared/ui/stroke";
import { boardLayouts, readTicketSize, ticketSizes, writeTicketSize, type BoardLayout, type TicketSize } from "./board-prefs";

interface Words {
  name: string;
  said: string;
}

const layoutWords: Readonly<Record<BoardLayout, Words>> = {
  Paged: { name: "Paged", said: "A page at a time, the pass beside it" },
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
}

export function DisplaySheet({ open, onClose, layout, size, onSize }: DisplaySheetProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Display">
      <div className="grid gap-6">
        {layout && <Choices title="Ticket layout" options={boardLayouts} words={layoutWords} chosen={layout.chosen} onChoose={layout.onChoose} />}
        <Choices title="Ticket size" options={ticketSizes} words={sizeWords} chosen={size} onChoose={onSize} />
      </div>
    </Sheet>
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
