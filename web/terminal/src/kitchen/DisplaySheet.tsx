// What this display is set to, opened from the dock: its tickets' size
// (ADR-752), the four switches that were a row on the board's foot (ADR-443;
// K2): the chime, the late reminder, a table's tickets kept together and night;
// and its station. All are set once for the
// wall the display hangs on and seldom after, so they are a tap away and take
// nothing from the tickets (ADR-752, 8). Each is the device's own
// (board-prefs.ts, ADR-381, ADR-392). The board behind changes as each is
// tapped, to be judged by eye.
//
// It is also where the board explains itself (KDS-58, ADR-767): a line under
// each switch, the keys, and what a card's two signs mean. The words are
// display-help.ts's.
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
import { AllergyGlyph, BagGlyph } from "./card-parts";
import { bagByName } from "./card-styles";
import { keyHelp, settingHelp, type BoardKind } from "./display-help";
import { readTicketSize, ticketSizes, writeTicketSize, type BoardPrefs, type TicketSize } from "./board-prefs";

interface Words {
  name: string;
  said: string;
}

// Chosen by how far off the display is read, and nothing else on the board tells a kitchen so (ADR-752).
const sizeWords: Readonly<Record<TicketSize, Words>> = {
  compact: { name: "Compact", said: "The most tickets, for a tablet at the station" },
  regular: { name: "Regular", said: "For a screen about an arm's length away" },
  far: { name: "Far", said: "The largest, for a screen read from across the kitchen" },
};

interface DisplaySheetProps {
  open: boolean;
  onClose: () => void;
  size: TicketSize;
  onSize: (size: TicketSize) => void;
  prefs: BoardPrefs;
  onPrefs: (prefs: BoardPrefs) => void;
  /** Whose board it is over. The expo's has no Group by table, its cards being a table's already (ADR-453). */
  board: BoardKind;
  /** False for someone who may only look (ADR-180): the keys that move a ticket are not theirs. */
  canWork: boolean;
  onChangeStation: () => void;
}

export function DisplaySheet({ open, onClose, size, onSize, prefs, onPrefs, board, canWork, onChangeStation }: DisplaySheetProps) {
  const says = settingHelp(board);
  return (
    <Sheet open={open} onClose={onClose} title="Display">
      <div className="grid gap-6">
        <SizeChoices chosen={size} onChoose={onSize} />
        <div role="group" aria-label="This display" className="grid gap-2">
          <p className="text-lg font-semibold">This display</p>
          <Switch {...setting} label={<SettingLabel word="Sound" says={says.sound} />} on={prefs.sound} onChange={(sound) => onPrefs({ ...prefs, sound })} />
          {/* Heard only with Sound on, so Off, and dimmed, with it off: the device keeps its own choice (ADR-448). */}
          <Switch
            {...setting}
            label={<SettingLabel word="Late reminder" says={says.lateReminder} off={!prefs.sound} />}
            on={prefs.sound && prefs.lateReminder}
            disabled={!prefs.sound}
            onChange={(lateReminder) => onPrefs({ ...prefs, lateReminder })}
          />
          {board === "station" && (
            <Switch
              {...setting}
              label={<SettingLabel word="Group by table" says={says.groupByTable} />}
              on={prefs.groupByTable}
              onChange={(groupByTable) => onPrefs({ ...prefs, groupByTable })}
            />
          )}
          <Switch {...setting} label={<SettingLabel word="Night" says={says.night} />} on={prefs.night} onChange={(night) => onPrefs({ ...prefs, night })} />
        </div>
        <ChangeStation onChange={onChangeStation} />
        {/* Below everything that can be set: it is read once. */}
        <Keys board={board} canWork={canWork} />
        <Signs />
      </div>
    </Sheet>
  );
}

/** Every switch here: a row with its state at the right, its words read at the board. */
const setting = { layout: "row", size: "lg", className: "border border-line px-4 py-2" } as const;

/** A switch's word, and under it what it does, quieter; as quiet as its word where the switch is off limits. */
function SettingLabel({ word, says, off = false }: { word: string; says: string; off?: boolean }) {
  return (
    <>
      <span className="block font-semibold">{word}</span>
      <span className={cx("block text-base", !off && "text-fg-2")}>{says}</span>
    </>
  );
}

/** Each key the board takes, and what it does. The same list is where the station is chosen, before there is a board. */
function Keys({ board, canWork }: { board: BoardKind; canWork: boolean }) {
  return (
    <section aria-label="Keys">
      <p className="text-lg font-semibold">Keys</p>
      <p className="text-base text-fg-2">
        With a keyboard or a bump bar. The first key pressed shows each {board === "expo" ? "order" : "ticket"}&apos;s number.
      </p>
      <dl className="mt-2">
        {keyHelp(board, canWork).map((k) => (
          <div key={k.cap} className={helpRow}>
            <dt className="w-32 shrink-0">
              <kbd className="inline-block rounded-tight border border-line-strong bg-raised px-2 py-0.5 font-sans text-base font-semibold whitespace-nowrap">
                {k.cap}
              </kbd>
            </dt>
            <dd className="min-w-0 text-base">{k.says}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

/** The signs on a card that have no word beside them, as large as this display's cards draw them. */
function Signs() {
  return (
    <section aria-label="Signs on a ticket">
      <p className="text-lg font-semibold">Signs on a ticket</p>
      <ul className="mt-2">
        <li className={helpRow}>
          <span aria-hidden="true" className="shrink-0">
            <BagGlyph className={bagByName} />
          </span>
          <span className="text-base">A takeaway, to be packed</span>
        </li>
        <li className={helpRow}>
          <AllergyGlyph />
          <span className="text-base">An allergy. The red box under a dish says which</span>
        </li>
      </ul>
    </section>
  );
}

const helpRow = "flex items-center gap-3 border-t border-line py-2";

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

interface SizeChoicesProps {
  chosen: TicketSize;
  onChoose: (size: TicketSize) => void;
}

/** The tickets' size: a radio group, each choice with a line on what it is for. */
function SizeChoices({ chosen, onChoose }: SizeChoicesProps) {
  return (
    <div role="radiogroup" {...radioGroup} aria-label="Ticket size" className="grid gap-2">
      <p className="text-lg font-semibold">Ticket size</p>
      {ticketSizes.map((option) => {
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
              <span className="block text-lg font-semibold">{sizeWords[option].name}</span>
              <span className="block text-base text-fg-2">{sizeWords[option].said}</span>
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
