// The item dialog (T05, Phase 19 Task 7, ADR-435): what was tapped, across the
// middle of the order screen, up to 720px wide and no photo pane. One line at
// the top: the name, the description, the price. Each group of choices is a
// row, its name and a chip that says what it asks ("Required · pick 1") and
// turns green once it has it, then its options as 48px rows, three across,
// with what they add. The course as a segmented control, the venue's quick
// notes as chips above the note, and along the bottom how many, Cancel and
// "Add to order · ₹370.00". A dish with three groups fits 768 high with
// nothing to scroll. Its defaults are chosen for a new line; a line being
// changed shows its own choices and quantity. The button stays shut until
// every required group is met, and says which is not (ADR-153), and while
// the choices take the dish below nothing, and says that (ADR-546). A
// choice sold out by its stock is hatched with the word, as a sold-out tile
// is, and cannot be picked; one whose stock has only run out says so in
// mustard and can (ADR-618), as the dish says its own under its name.

import { BanIcon, CheckIcon, PlusIcon, TriangleAlertIcon } from "lucide-react";
import { useId, useState } from "react";
import { allergyWords } from "../../../shared/allergy";
import type { CourseResponse, LineModifier, LineResponse, MenuItemResponse, ModifierGroupResponse } from "../../../shared/api-types";
import { Button, CloseIcon, Money, Qty, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { radioGroup } from "../../../shared/ui/radio-group";
import { useDialog } from "../../../shared/ui/use-dialog";
import { DietMark } from "../../../shared/ui/DietMark";
import {
  belowZero,
  belowZeroText,
  canPick,
  firstUnmet,
  groupState,
  initialSelection,
  lineTotal,
  toggle,
  toModifiers,
  type GroupState,
} from "../../../shared/modifier-selection";
import { stroke } from "../../../shared/ui/stroke";
import { fieldClass } from "../../../shared/ui/field";
import { fitTyped, groupChip, livePicks, noteText, togglePick, typingRoom, type ChipTone, type GroupChip } from "./item-logic";
import { focusButton } from "../../../shared/ui/focus";
import { hatched } from "./hatched";
import { runOutText } from "./register-logic";

/** What the dialog hands back: the line as the person wants it. */
export interface ItemChoice {
  modifiers: LineModifier[];
  qty: number;
  course: number;
  /** For the kitchen, about this line: the quick notes, then what was typed. Empty when neither. */
  note: string;
}

interface ItemModalProps {
  item: MenuItemResponse;
  groups: readonly ModifierGroupResponse[];
  /** The venue's courses. The course is chosen only for a new line, and only when there is more than one. */
  courses: readonly CourseResponse[];
  /** The venue's quick notes, in its order (Settings, On the till). */
  quickNotes: readonly string[];
  /** The line being changed; absent for a new one. */
  line?: LineResponse | undefined;
  /** How many a new line starts at: a quantity typed before the tap (ADR-436). */
  startQty?: number | undefined;
  /**
   * The packing in one's price, in minor units (ADR-627): the dish's on a
   * takeaway or a delivery, the line's own for a line being changed, 0
   * eating in. Shown in the price and the total; never part of the floor.
   */
  packing?: number;
  /** Why the last attempt was refused, from the server. */
  error?: string | null;
  /** Why saving cannot work now, seen before trying: the line moved on. */
  blocked?: string | null;
  busy?: boolean;
  onConfirm: (choice: ItemChoice) => void;
  onClose: () => void;
}

/** One order line holds at most this many of an item from the dialog; more is a second line. */
const qtyBounds = { min: 1, max: 99 } as const;

// A chip is read, never tapped: the meta caps, 8px corners (StatusChip's look).
const chipTones: Record<ChipTone, string> = {
  warning: "bg-chip-warning-bg text-chip-warning-fg",
  success: "bg-chip-success-bg text-chip-success-fg",
  neutral: "bg-chip-neutral-bg text-chip-neutral-fg",
};

// Every control in the dialog is a 48px target; a chosen one is the selected tint and an ink edge.
const tile = cx("flex min-h-tap items-center border text-left text-base", focusButton);
const tileOn = "border-accent bg-selected text-accent-text";
// A removal or an allergy chosen (ET-13, ADR-582): the danger tint and its edge, as the line will be marked.
const tileOnAlert = "border-danger bg-danger-tint text-danger";
const tileOff = "border-line bg-raised text-fg hover:bg-raised-high";
// Sold out by its stock (ADR-618): the sold-out tile's stripes, no hover, every word at full contrast.
const tileGone = cx("cursor-not-allowed border-line text-fg-3", hatched);

export function ItemModal({
  item,
  groups,
  courses,
  quickNotes,
  line,
  startQty,
  packing = 0,
  error,
  blocked,
  busy = false,
  onConfirm,
  onClose,
}: ItemModalProps) {
  const ref = useDialog(true, onClose);
  const titleId = useId();
  const editing = line !== undefined;
  const [selection, setSelection] = useState(() => initialSelection(groups, line ? (line.modifiers ?? []) : undefined));
  const [qty, setQty] = useState(line?.qty ?? startQty ?? 1);
  const [course, setCourse] = useState(line?.course ?? item.course);
  const [picked, setPicked] = useState<readonly string[]>([]);
  const [typed, setTyped] = useState("");

  const chosen = toModifiers(groups, selection);
  const unmet = firstUnmet(groups, selection);
  // A line being changed keeps the price it was rung at, whatever the menu's
  // is now: its figure and its floor are worked from that, as the server does (ADR-546).
  const unit = line?.unit_price ?? item.price;
  // The floor is the dish and its choices: packing is not price to give away.
  const below = belowZero(unit, chosen);
  const rung = { minor: unit.minor + packing, currency: unit.currency };
  const shut = unmet !== null || below || busy || Boolean(blocked);
  // A chip tapped after a long note leaves less room: the note is cut to fit, never sent over.
  // Only the chips the venue still has (a rename in Settings can land while this is open).
  const live = livePicks(picked, quickNotes);
  const room = typingRoom(live);
  const typedToFit = fitTyped(typed, room);
  const runOut = runOutText(item.run_out);

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      className="m-auto flex max-h-[calc(100dvh-2rem)] w-full max-w-[min(45rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-sheet bg-raised p-0 text-fg shadow-modal"
    >
      <div className="flex items-center gap-3 border-b border-line py-3 pl-6 pr-3">
        <DietMark diet={item.diet} />
        <div className="flex min-w-0 flex-1 items-baseline gap-3">
          <h2 id={titleId} className="shrink-0 text-xl font-semibold">
            {item.name}
          </h2>
          {item.description && <p className="min-w-0 truncate text-sm text-fg-muted">{item.description}</p>}
          {runOut && <p className="min-w-0 shrink-0 truncate text-sm font-semibold text-highlight-text">{runOut}</p>}
        </div>
        <Money amount={rung} className="shrink-0 text-xl font-semibold" />
        <button
          type="button"
          aria-label="Close"
          onClick={onClose}
          className={cx("flex size-tap shrink-0 items-center justify-center rounded-round text-fg hover:bg-raised-high", focusButton)}
        >
          <CloseIcon />
        </button>
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-6 py-4">
        {groups.map((group) => (
          <GroupPicker
            key={group.id}
            group={group}
            picked={selection.get(group.id) ?? []}
            state={groupState(group, selection)}
            chip={groupChip(group, selection)}
            onTap={(id) => setSelection((s) => toggle(s, group, id))}
          />
        ))}

        {!editing && courses.length > 1 && <CoursePicker courses={courses} value={course} onChange={setCourse} />}

        <div className="flex flex-col gap-2">
          {quickNotes.length > 0 && (
            <div role="group" aria-label="Quick notes" className="flex flex-wrap gap-2">
              {quickNotes.map((chip) => {
                const on = live.includes(chip);
                return (
                  <button
                    key={chip}
                    type="button"
                    aria-pressed={on}
                    onClick={() => setPicked((p) => togglePick(p, chip, quickNotes))}
                    className={cx(tile, "gap-1.5 rounded-pill px-4", on ? cx(tileOn, "font-semibold") : tileOff)}
                  >
                    {on && <CheckIcon aria-hidden="true" size={15} strokeWidth={stroke.bold} />}
                    {chip}
                  </button>
                );
              })}
            </div>
          )}
          <input
            type="text"
            aria-label="Note for the kitchen"
            value={typedToFit}
            onChange={(e) => setTyped(e.target.value)}
            maxLength={room}
            placeholder="Note for the kitchen: well done, serve after mains"
            // Controls are 16px on every surface (tokens.css), so no size here.
            className={cx(fieldClass, "h-tap px-4 placeholder:text-fg-muted")}
          />
        </div>
      </div>

      <div className="border-t border-line px-6 pb-4 pt-2">
        <p className="min-h-5 pb-2 text-sm" role="status">
          {blocked ? (
            <span className="text-danger">{blocked}</span>
          ) : error ? (
            <span className="text-danger">{error}</span>
          ) : unmet ? (
            <span className="text-fg-muted">Choose {unmet.name.toLowerCase()} to carry on.</span>
          ) : below ? (
            <span className="text-danger">{belowZeroText(item.name)}</span>
          ) : null}
        </p>
        <div className="flex items-center gap-3">
          <Qty value={qty} onChange={setQty} bounds={qtyBounds} label={item.name} className="shrink-0" />
          <Button size="charge" className="shrink-0" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            size="charge"
            className="min-w-0 flex-1"
            disabled={shut}
            onClick={() => onConfirm({ modifiers: chosen, qty, course, note: noteText(live, typedToFit) })}
          >
            {!editing && <PlusIcon aria-hidden="true" size={19} strokeWidth={stroke.bold} />}
            <span>{editing ? "Save changes" : "Add to order"}</span>
            <span aria-hidden="true">·</span>
            <Money amount={lineTotal(rung, chosen, qty)} />
          </Button>
        </div>
      </div>
    </dialog>
  );
}

interface GroupPickerProps {
  group: ModifierGroupResponse;
  picked: readonly number[];
  state: GroupState;
  chip: GroupChip;
  onTap: (modifierId: number) => void;
}

/** One group: its name and chip, then a radio row each where one is chosen, a checkbox row each where several may be. */
function GroupPicker({ group, picked, state, chip, onTap }: GroupPickerProps) {
  const single = group.max_select === 1;
  return (
    <fieldset>
      <legend className="flex w-full items-center gap-3">
        <span className="text-base font-semibold">{group.name}</span>
        <span className={cx("rounded-tight px-2 py-1 text-meta font-semibold uppercase", chipTones[chip.tone])}>
          {chip.text}
          {/* Green is colour alone: a screen reader hears it met in words. */}
          {chip.tone === "success" && <span className="sr-only">, done</span>}
        </span>
      </legend>
      <div role={single ? "radiogroup" : "group"} aria-label={group.name} {...(single ? radioGroup : {})} className="mt-2 grid grid-cols-3 gap-2">
        {group.modifiers.map((m) => {
          const on = picked.includes(m.id);
          // Sold out by its stock, and not one this line has (`choicesForLine`): not to be picked.
          const gone = !on && !canPick(m);
          const full = !on && !gone && !single && state.full;
          const runOut = gone ? null : runOutText(m.run_out);
          // A removal or an allergy, by its kind (ADR-445): its glyph and red words, chosen or not, so it does
          // not read as any other choice (ET-13, ADR-582); an allergy says Allergy once.
          const alert = m.kind === "removal" || m.kind === "allergy" ? m.kind : null;
          const AlertIcon = alert === "allergy" ? TriangleAlertIcon : BanIcon;
          return (
            <button
              key={m.id}
              type="button"
              role={single ? "radio" : "checkbox"}
              aria-checked={on}
              aria-disabled={full || gone}
              onClick={() => onTap(m.id)}
              className={cx(tile, "gap-2.5 rounded-button px-3", on ? (alert ? tileOnAlert : tileOn) : gone ? tileGone : tileOff, full && "opacity-40")}
            >
              <span
                aria-hidden="true"
                className={cx(
                  "flex size-5 shrink-0 items-center justify-center border-2",
                  single ? "rounded-round" : "rounded-[6px]",
                  on ? (single ? "border-accent" : "border-accent bg-accent text-accent-fg") : "border-line-strong",
                )}
              >
                {on && (single ? <span className="size-2.5 rounded-round bg-accent" /> : <CheckIcon size={14} strokeWidth={stroke.bold} />)}
              </span>
              {/* What it adds goes under the name: beside it, "Hazelnut syrup" was cut in a 218px column. A long name wraps to two lines, so two that differ at the end still read apart. A removal or an allergy is never cut: "Allergy: Tree nuts (almond, cashew)" takes three lines at 1024, and its last word is the allergen. */}
              <span className="flex min-w-0 flex-1 flex-col leading-tight">
                <span
                  className={cx(
                    "break-words",
                    !alert && "line-clamp-2",
                    on && "font-semibold",
                    alert && "font-semibold text-danger",
                    alert === "allergy" && "font-bold",
                    gone && "line-through",
                  )}
                >
                  {alert && <AlertIcon aria-hidden="true" size={16} strokeWidth={stroke.bold} className="mr-1 inline-block align-[-2px]" />}
                  {alert === "removal" && <span className="sr-only">Removal: </span>}
                  {alert === "allergy" ? allergyWords(m.name) : m.name}
                </span>
                {gone ? (
                  // The word in place of its price, as a sold-out tile has it beside its own: it is what a cashier tells the guest.
                  <StatusChip status={{ kind: "menu", status: "sold_out" }} className="mt-1 self-start px-1.5 py-0.5" />
                ) : (
                  m.price.minor !== 0 && (
                    <span className={cx("flex items-baseline text-sm", on ? "text-accent-text" : "text-fg-muted")}>
                      {/* One that takes off prints its own minus (ADR-546): "−₹20.00". */}
                      {m.price.minor > 0 && "+"}
                      <Money amount={m.price} />
                    </span>
                  )
                )}
                {runOut && <span className="text-sm font-semibold text-highlight-text">{runOut}</span>}
              </span>
            </button>
          );
        })}
      </div>
    </fieldset>
  );
}

interface CoursePickerProps {
  courses: readonly CourseResponse[];
  value: number;
  onChange: (course: number) => void;
}

/** The course as a segmented control on one row, its label beside it. */
function CoursePicker({ courses, value, onChange }: CoursePickerProps) {
  const labelId = useId();
  return (
    <div className="flex items-center gap-4">
      <span id={labelId} className="text-base font-semibold">
        Course
      </span>
      <div role="radiogroup" aria-labelledby={labelId} {...radioGroup} className="flex flex-1 rounded-pill bg-sunken p-1">
        {courses.map((c) => {
          const on = c.number === value;
          return (
            <button
              key={c.id}
              type="button"
              role="radio"
              aria-checked={on}
              onClick={() => onChange(c.number)}
              className={cx(
                cx("flex min-h-tap flex-1 items-center justify-center whitespace-nowrap rounded-pill px-3 text-base", focusButton),
                on ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high",
              )}
            >
              {c.name}
            </button>
          );
        })}
      </div>
    </div>
  );
}
