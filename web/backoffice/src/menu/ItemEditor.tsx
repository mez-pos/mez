// The editor of the menu screen (D18): an item's fields in a card, with its
// photo and its tags beside it (under it on a narrower screen), and Cancel and
// Save in a bar at the editor's foot that stays in sight while the form runs
// on below the screen (ADR-381). A new item is the same form with nothing
// saved yet. A price the form cannot read is refused here; everything else is
// the server's to check, and its refusal shows under the field it is about.
//
// Left out of the design: Cost price (a dish's cost is its recipe's, ADR-189),
// "Show in online ordering" and "Happy-hour pricing" (neither exists), the
// Nutrition tab, and stock kept per menu item (stock is by ingredient, on the
// Stock screen). "Delete item" is Retire: an item with sales is never deleted.

import { useEffect, useRef, useState, type ReactNode } from "react";
import { ApiError } from "../../../shared/api";
import type { EditorItem, MenuEditor, MenuItemInput } from "../../../shared/api-types";
import { SAME_NAME_HINT, SAME_NAME_LABEL } from "../../../shared/same-name";
import type { MenuItemState } from "../../../shared/ui/status";
import { Button, Card, Money, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { OnAMirror } from "../../../shared/shell/OnAMirror";
import { useOnMirror } from "../../../shared/use-mirror";
import { useVenueClock } from "../../../shared/use-venue";
import { venueDateTime } from "../../../shared/venue-clock";
import { CheckField, Choice, Field, inputClass, type FieldAria } from "../FormFields";
import { usePermissions } from "../shell/BackOfficeShell";
import { useDraftHeld } from "../shell/leave-guard";
import { groupsChanged } from "./group-logic";
import { ItemGroupsField } from "./ItemGroupsField";
import { ItemPhotoField, type PhotoChange } from "./ItemPhotoField";
import {
  choices,
  madeAt,
  courseText,
  dietOptions,
  formChanged,
  itemNameInUse,
  MAX_SHORTCODE,
  priceChange,
  takeawayPrice,
  problemOf,
  taxClassText,
  toItemInput,
  type ItemForm,
  type Problem,
} from "./menu-logic";
import { focusButton } from "../../../shared/ui/focus";

/** The longest description the server takes, in characters (menus.MaxDescriptionLength). */
const MAX_DESCRIPTION = 140;

type Tab = "choices" | "kitchen";
const tabs: readonly { id: Tab; label: string }[] = [
  { id: "choices", label: "Choices" },
  { id: "kitchen", label: "Kitchen and tax" },
];
/** The tab a refusal's field is on, so a refusal is never out of sight. */
const tabOf: Partial<Record<NonNullable<Problem["field"]>, Tab>> = { ids: "choices", station_id: "kitchen", course_id: "kitchen" };

interface ItemEditorProps {
  menu: MenuEditor;
  /** Null for a new item. */
  item: EditorItem | null;
  /** Where a saved item stands, for the chip and the buttons beside it. */
  state: MenuItemState | null;
  /** When a sold-out item is back on sale, or null. */
  soldOutUntil: string | null;
  initial: ItemForm;
  /** Saves the item, the groups it offers in order, and what to do to its photo. */
  onSave: (input: MenuItemInput, groups: number[], photo: PhotoChange) => Promise<void>;
  onCancel: () => void;
  /** Sold out for the day, or back on sale. Only for a saved item that is not retired. */
  onSoldOut: (soldOut: boolean) => void;
  /** Retire, or bring back. Only for a saved item. */
  onActive: (active: boolean) => void;
  /** An action on the item is on its way. */
  busy: boolean;
}

export function ItemEditor({ menu, item, state, soldOutUntil, initial, onSave, onCancel, onSoldOut, onActive, busy }: ItemEditorProps) {
  const { timezone } = useVenueClock();
  const held = usePermissions();
  const [form, setForm] = useState(initial);
  const [groups, setGroups] = useState<number[]>(item?.modifier_groups ?? []);
  const [photo, setPhoto] = useState<PhotoChange>({ kind: "keep" });
  const [problem, setProblem] = useState<Problem | null>(null);
  // A name another item in use has is asked about (EB-4, ADR-606): as typed,
  // from the menu this screen holds, or when the server says so, the menu here
  // being behind. keepName is the owner's answer; any edit of the name asks again.
  const [keepName, setKeepName] = useState(false);
  const [serverInUse, setServerInUse] = useState<string | null>(null);
  const inUse = itemNameInUse(menu, item?.id ?? null, form.name) ?? serverInUse;
  const [saving, setSaving] = useState(false);
  const [tab, setTab] = useState<Tab>("choices");
  // Each refusal, counted, so the next render shows it: brought clear of the
  // sticky Save bar and focused, never left under it with only a red edge (BO-28).
  const [refusals, setRefusals] = useState(0);
  const formRef = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (refusals > 0) showRefusal(formRef.current);
  }, [refusals]);
  // On a mirror the item is read: its fields are disabled and nothing saves
  // (ADR-330). The two tabs stay live, or half the item could not be read.
  const readOnly = useOnMirror();
  const set = (patch: Partial<ItemForm>) => {
    setForm((f) => ({ ...f, ...patch }));
    setProblem(null);
    if ("name" in patch) {
      setKeepName(false);
      setServerInUse(null);
    }
  };
  const refuse = (p: Problem) => {
    setProblem(p);
    const where = p.field ? tabOf[p.field] : undefined;
    if (where) setTab(where);
    setRefusals((n) => n + 1);
  };
  const save = async () => {
    const built = toItemInput(form, menu.currency, menu.needs_hsn, { inUse, kept: keepName });
    if ("problem" in built) {
      refuse(built.problem);
      return;
    }
    setSaving(true);
    try {
      await onSave(built.input, groups, photo);
      // What was asked of the photo is done: the saved one is now the one to keep.
      setPhoto({ kind: "keep" });
      // Saved: its own name now, which is never asked about; what the server
      // said before the save is not the menu's word any more.
      setKeepName(false);
      setServerInUse(null);
    } catch (err) {
      if (err instanceof ApiError && err.code === "name_in_use") setServerInUse(err.message);
      refuse(problemOf(err));
    } finally {
      setSaving(false);
    }
  };
  const on = (field: Problem["field"]) => (problem?.field === field ? problem.message : null);
  const change = priceChange(item, form.price);
  const away = takeawayPrice(form, menu.currency);
  const waiting = busy || saving;
  const unsaved = formChanged(initial, form, menu.currency) || groupsChanged(item, groups) || photo.kind !== "keep";
  // Another item, a new one, another view or another screen asks before this is lost (BO-2, ADR-387).
  useDraftHeld(unsaved && !readOnly, item ? item.name : "the new item");
  // One live region whose words change, as a settings section's: a screen reader hears each in turn.
  const saveWords = saving ? "Saving" : unsaved ? "Unsaved changes" : "";

  return (
    <form
      ref={formRef}
      aria-label={item ? `Edit ${item.name}` : "Add a menu item"}
      // Every field is checked here and by the server, in their words, not the browser's (BO-25).
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        if (!readOnly) void save();
      }}
      className="flex min-w-0 flex-col gap-4"
    >
      {/* The photo and tags beside the fields only where the editor is wide enough for both. */}
      <div className="grid min-w-0 grid-cols-1 items-start gap-4 min-[1700px]:grid-cols-[minmax(0,1fr)_var(--side)]">
        <Card padding="lg" className="min-w-0 short:p-4">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="flex flex-wrap items-center gap-3">
              <h2 className="font-title text-xl">{readOnly ? "Menu item" : item ? "Edit menu item" : "Add menu item"}</h2>
              {state && <StatusChip status={{ kind: "menu", status: state }} />}
              {state === "sold_out" && soldOutUntil && <span className="text-sm text-fg-muted">Back on sale {venueDateTime(soldOutUntil, timezone)}</span>}
            </div>
            {item && state && !readOnly && (
              <div className="flex flex-wrap gap-tap-gap">
                {state !== "retired" && (
                  <Button size="md" disabled={waiting} onClick={() => onSoldOut(state !== "sold_out")}>
                    {state === "sold_out" ? "Back on sale" : "Sold out today"}
                  </Button>
                )}
                {state === "retired" ? (
                  <Button size="md" disabled={waiting} onClick={() => onActive(true)}>
                    Bring back
                  </Button>
                ) : (
                  <Button size="md" variant="danger" disabled={waiting} onClick={() => onActive(false)}>
                    Retire item
                  </Button>
                )}
              </div>
            )}
          </div>

          {problem && problem.field === null && (
            <p role="alert" data-refusal tabIndex={-1} className="mt-4 scroll-mt-4 text-base text-danger outline-none">
              {problem.message}
            </p>
          )}

          <fieldset disabled={readOnly} className="mt-5 grid min-w-0 gap-4 sm:grid-cols-2">
            {/* The box under the name it is about, in the name's own cell of the grid. */}
            <div className="flex min-w-0 flex-col gap-2">
              {/* Why the box is there, as the name is typed; once refused, the refusal says it. */}
              <Field label="Item name" hint={inUse !== null && on("name") === null ? inUse : undefined} error={on("name")}>
                {(id, aria) => (
                  <input id={id} {...aria} className={inputClass} value={form.name} maxLength={60} onChange={(e) => set({ name: e.target.value })} />
                )}
              </Field>
              {inUse !== null && (
                <CheckField
                  label={SAME_NAME_LABEL}
                  hint={SAME_NAME_HINT}
                  checked={keepName}
                  disabled={waiting}
                  onChange={(keep) => {
                    setKeepName(keep);
                    // Answered: the refusal that asked it has had its answer.
                    if (problem?.field === "name") setProblem(null);
                  }}
                />
              )}
            </div>
            <Field label="Category" error={on("category_id")}>
              {(id, aria) => (
                <Select id={id} {...aria} value={form.categoryId} choose="Choose a category" onChange={(categoryId) => set({ categoryId })}>
                  {choices(menu.categories, form.categoryId).map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.active ? c.name : `${c.name} (retired)`}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label={`Price, ${menu.currency}`} hint="As the order screen charges it, like 180 or 180.50." error={on("price")}>
              {(id, aria) => (
                <input
                  id={id}
                  {...aria}
                  className={cx(inputClass, "tabular-nums")}
                  value={form.price}
                  inputMode="decimal"
                  autoComplete="off"
                  onChange={(e) => set({ price: e.target.value })}
                />
              )}
            </Field>
            <Field
              label={`Packing to take away, ${menu.currency}`}
              hint="Added to this dish's price on takeaway and delivery orders, for each one sold. Leave it empty for a dish sold at its printed MRP."
              error={on("packing")}
            >
              {(id, aria) => (
                <input
                  id={id}
                  {...aria}
                  className={cx(inputClass, "tabular-nums")}
                  value={form.packing}
                  inputMode="decimal"
                  autoComplete="off"
                  onChange={(e) => set({ packing: e.target.value })}
                />
              )}
            </Field>
            <Field label="Tax class" error={on("tax_class_id")}>
              {(id, aria) => (
                <Select id={id} {...aria} value={form.taxClassId} choose="Choose a tax class" onChange={(taxClassId) => set({ taxClassId })}>
                  {menu.tax_classes
                    .filter((t) => t.active || t.id === form.taxClassId)
                    .map((t) => (
                      <option key={t.id} value={t.id}>
                        {taxClassText(t, menu.rates_by_place, menu.tax_added_on_top)}
                      </option>
                    ))}
                </Select>
              )}
            </Field>
            <Field label="Shortcode" hint="Type it on the till to ring this up, e.g. 2 fc for two. Letters and digits, up to 8." error={on("shortcode")}>
              {(id, aria) => (
                <input
                  id={id}
                  {...aria}
                  className={inputClass}
                  value={form.shortcode}
                  maxLength={MAX_SHORTCODE}
                  autoComplete="off"
                  autoCapitalize="none"
                  spellCheck={false}
                  onChange={(e) => set({ shortcode: e.target.value.toLowerCase() })}
                />
              )}
            </Field>
            {(menu.needs_hsn || form.hsn !== "" || problem?.field === "hsn") && (
              <Field
                label="HSN or SAC code"
                hint={
                  menu.needs_hsn
                    ? "Needed at this venue: every GST invoice line shows it. 4, 6 or 8 digits."
                    : "Not needed at this venue. You can leave it empty."
                }
                error={on("hsn")}
              >
                {(id, aria) => (
                  <input
                    id={id}
                    {...aria}
                    className={cx(inputClass, "tabular-nums")}
                    value={form.hsn}
                    inputMode="numeric"
                    autoComplete="off"
                    // Never cut to 8: a code typed too long is refused whole, not shortened to another (EB-8).
                    onChange={(e) => set({ hsn: e.target.value })}
                  />
                )}
              </Field>
            )}
          </fieldset>
          {away && (
            <p role="status" className="mt-4 rounded border border-line bg-sunken px-3 py-2.5 text-sm text-fg-2">
              To take away or deliver, each one is <Money amount={away.takeaway} />: <Money amount={away.eatIn} /> and <Money amount={away.packing} /> packing,
              shown as one price. Eating in stays <Money amount={away.eatIn} />.
            </p>
          )}
          {change && (
            <p role="status" className="mt-4 rounded border border-line bg-sunken px-3 py-2.5 text-sm text-fg-2">
              Orders already open keep <Money amount={change.was} />. Lines rung up after you save are <Money amount={change.now} />.
            </p>
          )}

          <fieldset disabled={readOnly} className="mt-4 min-w-0">
            <Field label="Description" error={on("description")}>
              {(id, aria) => (
                <textarea
                  id={id}
                  {...aria}
                  rows={2}
                  className={cx(inputClass, "py-3 leading-relaxed")}
                  value={form.description}
                  maxLength={MAX_DESCRIPTION}
                  onChange={(e) => set({ description: e.target.value })}
                />
              )}
            </Field>
            <p className="mt-1 text-right text-sm tabular-nums text-fg-muted">
              {form.description.length} / {MAX_DESCRIPTION}
            </p>
          </fieldset>

          {/* Two buttons that show one part or the other: plain toggles, reached by Tab like any button.
              A segmented control, the chosen part in ink (tokens.md, Focus and selection). */}
          <div role="group" aria-label="More about the item" className="mt-4 flex w-fit max-w-full flex-wrap gap-1 rounded-button bg-sunken p-1">
            {tabs.map((t) => (
              <button
                key={t.id}
                type="button"
                aria-pressed={tab === t.id}
                onClick={() => setTab(t.id)}
                className={cx(
                  cx("min-h-10 rounded-tight px-4 text-base", focusButton),
                  tab === t.id ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high",
                )}
              >
                {t.label}
              </button>
            ))}
          </div>

          <fieldset disabled={readOnly} hidden={tab !== "choices"} className="mt-4 min-w-0">
            <ItemGroupsField
              menu={menu}
              chosen={groups}
              onChange={(ids) => {
                setGroups(ids);
                setProblem(null);
              }}
              error={on("ids")}
            />
          </fieldset>
          <fieldset disabled={readOnly} hidden={tab !== "kitchen"} className="mt-4 grid min-w-0 gap-4 sm:grid-cols-2">
            <Field label="Made at" hint="Stations are set up under Stations and courses." error={on("station_id")}>
              {(id, aria) => (
                <Select id={id} {...aria} value={form.stationId} choose="Choose a station" onChange={(stationId) => set({ stationId })}>
                  {choices(madeAt(menu.stations), form.stationId).map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.active ? s.name : `${s.name} (retired)`}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
            <Field label="Course" hint="When it is sent to the kitchen." error={on("course_id")}>
              {(id, aria) => (
                <Select id={id} {...aria} value={form.courseId} onChange={(courseId) => set({ courseId })}>
                  {choices(menu.courses, form.courseId).map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.active ? courseText(c) : `${courseText(c)} (retired)`}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          </fieldset>
        </Card>

        <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-4">
          <Card>
            <ItemPhotoField
              current={item?.photo ?? ""}
              change={photo}
              onChange={(c) => {
                setPhoto(c);
                setProblem(null);
              }}
              error={on("photo")}
              tillPhotos={menu.till_photos}
              canChangeSettings={held.includes("settings.edit")}
            />
          </Card>
          <Card className="flex flex-col gap-3">
            <h3 className="text-base font-semibold">Tags</h3>
            <Choice label="Mark on the card" value={form.diet} options={dietOptions} onChange={(diet) => set({ diet })} error={on("diet")} />
            <CheckField label="Gluten free" checked={form.glutenFree} onChange={(glutenFree) => set({ glutenFree })} />
            <CheckField label="Popular" hint="For the Popular tab on the order screen." checked={form.popular} onChange={(popular) => set({ popular })} />
          </Card>
          {readOnly && <OnAMirror />}
        </fieldset>
      </div>

      {/* Sticks to the foot of the screen while the editor runs on below it, and
          rests under the editor once its end is in view: Save is never scrolled to. */}
      <div
        hidden={readOnly}
        className="sticky bottom-0 z-10 flex flex-wrap items-center justify-end gap-x-4 gap-y-2 rounded-card border border-line bg-raised px-4 py-3 shadow-card short:py-2"
      >
        <p role="status" className="mr-auto text-base text-fg-2">
          {saveWords}
        </p>
        <div className="flex gap-tap-gap">
          <Button disabled={waiting} onClick={onCancel}>
            Cancel
          </Button>
          <Button type="submit" variant="primary" disabled={waiting}>
            {saving ? "Saving" : item ? "Save changes" : "Add item"}
          </Button>
        </div>
      </div>
    </form>
  );
}

/**
 * A native select of ids. With nothing to choose it says so, and sends 0 for
 * the server to refuse. With nothing chosen yet (a new item, EB-7), it shows
 * `choose` until something is, never the first row as if it were picked.
 */
function Select({
  id,
  value,
  onChange,
  children,
  choose,
  ...aria
}: { id: string; value: number; onChange: (v: number) => void; children: ReactNode[]; choose?: string } & FieldAria) {
  return (
    <select id={id} {...aria} className={inputClass} value={value} onChange={(e) => onChange(Number(e.target.value))}>
      {children.length === 0 ? (
        <option value={0}>None set up yet</option>
      ) : (
        <>
          {value === 0 && choose && (
            <option value={0} disabled>
              {choose}
            </option>
          )}
          {children}
        </>
      )}
    </select>
  );
}

/**
 * What the editor refused, shown where it is read: the field it names, whole
 * with its words, or the words over the fields, brought to the middle of the
 * screen, clear of the Save bar stuck to its foot, and given the focus (BO-28).
 */
function showRefusal(form: HTMLFormElement | null): void {
  const control = form?.querySelector<HTMLElement>("[aria-invalid='true']") ?? null;
  const at = control ?? form?.querySelector<HTMLElement>("[data-refusal]") ?? null;
  if (at === null) return;
  const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  (at.closest<HTMLElement>("[data-field]") ?? at).scrollIntoView({ block: "center", behavior: still ? "auto" : "smooth" });
  at.focus({ preventScroll: true });
}
