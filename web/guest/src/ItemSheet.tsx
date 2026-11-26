// M03, a dish opened (docs/design/screens/guest-item.md): what it is, the
// choices it comes with, a note for the kitchen (ADR-600), how many, and Add.
// The rules for choosing are the till's own (shared/modifier-selection.ts), so
// a guest can build nothing a cashier could not: a choice sold out by its
// stock (ADR-618) keeps its row, struck, "Sold out" where its price was, and
// cannot be picked. What ran out is the kitchen's business, never said here.

import { useState } from "react";
import { allergyWords } from "../../shared/allergy";
import type { GuestItemResponse, GuestMenuResponse, ModifierGroupResponse, Money } from "../../shared/api-types";
import {
  belowZero,
  belowZeroText,
  canPick,
  firstUnmet,
  groupHint,
  groupState,
  initialSelection,
  lineTotal,
  toggle,
  toModifiers,
  type Selection,
} from "../../shared/modifier-selection";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import { dietLooks } from "../../shared/ui/diet-mark";
import { focusButton } from "../../shared/ui/focus";
import { radioGroup } from "../../shared/ui/radio-group";
import { Qty } from "../../shared/ui/Qty";
import { Sheet } from "../../shared/ui/Sheet";
import { AllergyGlyph } from "./AllergyMark";
import { MAX_QTY, groupsFor, qtyMostText, type CartLine } from "./cart-logic";
import { photoUrl } from "./menu-logic";
import { noteOf, noteProblem } from "./note-logic";
import { NoteField } from "./NoteField";

/** A tag's shape (tokens.md, Shape: chips and tags are 8px); its ground is given apart. */
const tagShape = "shrink-0 rounded-tight px-2 py-1";
/** A word about the dish, quiet: on the sunken ground. */
const tag = cx(tagShape, "bg-sunken");

interface ItemSheetProps {
  menu: GuestMenuResponse;
  item: GuestItemResponse;
  onAdd: (line: CartLine) => void;
  onClose: () => void;
  /** Why the table takes no orders now, said in place of Add (GST-16), or null while it does. */
  notOrdering?: string | null;
}

/** "+₹40.00" for a choice that costs more, "−₹10.00" for one that costs less, nothing for one that costs the same. */
export function deltaText(price: Money): string {
  if (price.minor === 0) return "";
  return price.minor > 0 ? `+${formatMoney(price)}` : formatMoney(price);
}

/**
 * Whether the sheet holds what the guest chose (GST-31, ADR-387): a choice
 * changed from where it started, or the count. A tap above it then leaves it
 * open; Close and the phone's Back still close it. A dish only looked at
 * closes on a tap, as it did.
 */
export function holdsChoices(start: Selection, now: Selection, qty: number): boolean {
  if (qty !== 1) return true;
  for (const [group, ids] of now) {
    const was = start.get(group) ?? [];
    if (ids.length !== was.length || ids.some((id) => !was.includes(id))) return true;
  }
  return false;
}

export function ItemSheet({ menu, item, onAdd, onClose, notOrdering = null }: ItemSheetProps) {
  const groups = groupsFor(menu, item);
  const [start] = useState(() => initialSelection(groups));
  const [selection, setSelection] = useState(start);
  const [qty, setQty] = useState(1);
  const [note, setNote] = useState("");

  const modifiers = toModifiers(groups, selection);
  const unmet = firstUnmet(groups, selection);
  // A choice may take money off; choices that take the dish below nothing
  // cannot be ordered, and the sheet says so before the server does (ADR-546).
  const below = unmet === null && belowZero(item.price, modifiers);
  // A note the kitchen could not take says why under it, and the dish waits for it (ADR-600).
  const noteBad = noteProblem(note) !== null;
  const add = () => {
    const kept = noteOf(note);
    onAdd({ item_id: item.id, modifier_ids: modifiers.map((m) => m.modifier_id), qty, ...(kept ? { note: kept } : {}) });
    onClose();
  };

  const footer = item.sold_out ? (
    <p className="py-2 text-center text-base font-semibold text-fg-2">Sold out for now</p>
  ) : notOrdering !== null ? (
    <p className="py-2 text-center text-base font-semibold text-fg-2">{notOrdering}</p>
  ) : (
    <div className="flex min-w-0 flex-col gap-2">
      {below && (
        <p className="text-sm text-danger" role="status">
          {belowZeroText(item.name)}
        </p>
      )}
      {/* + stops at the most: said, not left to a button that has gone grey (EG-8). Always there, so a
          screen reader hears the words when they come. */}
      <p className="text-sm text-fg-2 empty:-mb-2" role="status">
        {qty >= MAX_QTY ? qtyMostText : ""}
      </p>
      <div className="flex min-w-0 items-center gap-3">
        <Qty value={qty} onChange={setQty} bounds={{ min: 1, max: MAX_QTY }} label={item.name} />
        <Button variant="primary" className="min-w-0 flex-1" disabled={unmet !== null || below || noteBad} onClick={add}>
          {/* "Add", as on the card: the cart's words, not the order's, and short
              enough to sit beside the count on a 360 phone. A group with a long
              name ends in an ellipsis rather than push the count off (GST-12, GST-13). */}
          <span className="min-w-0 truncate">
            {unmet
              ? `Choose ${unmet.name.toLowerCase()}`
              : below
                ? "Choose others"
                : noteBad
                  ? "Change the note"
                  : `Add · ${formatMoney(lineTotal(item.price, modifiers, qty))}`}
          </span>
        </Button>
      </div>
    </div>
  );

  return (
    // Held only where it can be added: with no Add, nothing chosen is lost by a tap.
    // A note being written is held too: a stray tap above the sheet must not lose what was typed.
    <Sheet
      open
      onClose={onClose}
      title={item.name}
      footer={footer}
      holdsForm={notOrdering === null && (holdsChoices(start, selection, qty) || note.trim() !== "")}
    >
      {item.photo && <img src={photoUrl(item.photo)} alt="" className="mb-4 aspect-4/3 w-full rounded bg-sunken object-cover" />}
      <p className="text-xl font-title">{formatMoney(item.price)}</p>
      {item.description && <p className="mt-1.5 text-base text-fg-2">{item.description}</p>}
      {/* Words, each the same quiet tag: the diet mark on the card is the coloured one (tokens.md, Icons). */}
      {(item.diet || item.gluten_free || item.popular) && (
        <p className="mt-3 flex flex-wrap gap-2 text-sm font-semibold text-fg-2">
          {item.diet && <span className={tag}>{dietLooks[item.diet].word}</span>}
          {item.gluten_free && <span className={tag}>Gluten free</span>}
          {item.popular && <span className={tag}>Popular</span>}
        </p>
      )}

      {!item.sold_out &&
        groups.map((group) => <Choices key={group.id} group={group} selection={selection} onToggle={(id) => setSelection((s) => toggle(s, group, id))} />)}
      {/* After the choices, as the till's dialog has its note: what no choice says, in the guest's words. */}
      {!item.sold_out && notOrdering === null && (
        <NoteField className="mt-6" label="A note for the kitchen" placeholder="Less spicy, no onions" value={note} onChange={setNote} />
      )}
    </Sheet>
  );
}

interface ChoicesProps {
  group: ModifierGroupResponse;
  selection: ReturnType<typeof initialSelection>;
  onToggle: (modifierId: number) => void;
}

function Choices({ group, selection, onToggle }: ChoicesProps) {
  const chosen = selection.get(group.id) ?? [];
  const state = groupState(group, selection);
  const one = group.max_select === 1;
  const required = group.min_select > 0;
  return (
    <fieldset className="mt-6">
      <legend className="flex w-full items-center justify-between gap-3">
        <span className="text-lg font-semibold">{group.name}</span>
        {/* As the till's: mustard while a required group is unmet, since it asks; never red, since nothing failed. */}
        <span
          className={cx(tagShape, "text-sm font-semibold", required && !state.satisfied ? "bg-chip-warning-bg text-chip-warning-fg" : "bg-sunken text-fg-2")}
        >
          {groupHint(group)}
        </span>
      </legend>
      <div role={one ? "radiogroup" : "group"} aria-label={group.name} {...(one ? radioGroup : {})} className="mt-2 flex flex-col gap-2">
        {group.modifiers.map((m) => {
          const on = chosen.includes(m.id);
          // Sold out by its stock: a word and the sunken ground, as a sold-out card is, never a fade (TECH-13).
          const gone = !on && !canPick(m);
          // A full pick-several group takes no more until one is let go.
          const blocked = !on && !gone && !one && state.full;
          // An allergy, by its kind (ADR-445): the warning glyph and red words, chosen or not, Allergy said
          // once; chosen, the danger tint in place of the selected ground (EG-5, ADR-583). A removal is the
          // guest's own words, and reads as any choice.
          const allergy = m.kind === "allergy";
          return (
            <button
              key={m.id}
              type="button"
              role={one ? "radio" : "checkbox"}
              aria-checked={on}
              disabled={blocked}
              aria-disabled={gone || undefined}
              onClick={() => onToggle(m.id)}
              // Chosen as the till's choices are: an ink edge on the selected ground (ItemModal.tsx), an allergy's
              // the danger tint with a red edge.
              className={cx(
                "flex min-h-tap items-center gap-3 rounded border px-4 py-2 text-left text-base disabled:opacity-50",
                focusButton,
                on
                  ? allergy
                    ? "border-danger bg-danger-tint font-semibold"
                    : "border-accent bg-selected font-semibold"
                  : gone
                    ? "border-line bg-sunken text-fg-3"
                    : "border-line-strong bg-raised",
              )}
            >
              <span
                aria-hidden="true"
                className={cx(
                  "flex size-5 shrink-0 items-center justify-center border-2",
                  one ? "rounded-round" : "rounded-tight",
                  on ? "border-accent bg-accent" : "border-line-strong",
                )}
              >
                {on && <span className={cx("bg-accent-fg", one ? "size-2 rounded-round" : "size-2.5 rounded-[2px]")} />}
              </span>
              <span className={cx("min-w-0 flex-1 wrap-break-word", allergy && "font-semibold text-danger", gone && "line-through")}>
                {allergy && <AllergyGlyph className="mr-1.5 inline-block size-4 align-[-2px]" />}
                {allergy ? allergyWords(m.name) : m.name}
              </span>
              {gone ? (
                <span className={cx(tagShape, "bg-chip-warning-bg text-sm font-semibold text-chip-warning-fg")}>Sold out</span>
              ) : (
                <span className="shrink-0 font-semibold text-fg-2">{deltaText(m.price)}</span>
              )}
            </button>
          );
        })}
      </div>
    </fieldset>
  );
}
