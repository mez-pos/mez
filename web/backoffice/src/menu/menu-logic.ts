// What the menu editor says about the menu (backoffice-menu.md). The menu is
// the server's; this picks from it, words it, and turns the item form into
// the request the server checks.

import { ApiError } from "../../../shared/api";
import type { Diet, EditorCategory, EditorCourse, EditorItem, EditorTaxClass, MenuEditor, MenuItemInput, Money } from "../../../shared/api-types";
import { amountInputText, parseAmount } from "../../../shared/money";
import { nameClash, nothingAsked, type NameAsked } from "../../../shared/same-name";

/** The items of one category, in their order. */
export function itemsOf(menu: MenuEditor, categoryId: number): EditorItem[] {
  return menu.items.filter((i) => i.category_id === categoryId);
}

/** The three views of the menu editor. */
export type MenuView = "items" | "choices" | "setup";

export const viewWords: Record<MenuView, string> = { items: "Items", choices: "Choices", setup: "Stations and courses" };

/** The view a link asked for (`/menu?view=setup`): items unless it names another. */
export function viewFromSearch(search: string): MenuView {
  const v = new URLSearchParams(search).get("view");
  return v === "choices" || v === "setup" ? v : "items";
}

/**
 * The item a link asked for (`/menu?item=12`), if the menu has it. A link from
 * the tax settings lists the items still without an HSN code; this is where
 * one opens. Anything else in the query, or an id the menu lacks, is no item.
 */
export function itemFromSearch(search: string, menu: MenuEditor): EditorItem | null {
  const raw = new URLSearchParams(search).get("item");
  if (raw === null || !/^[1-9]\d{0,15}$/.test(raw)) return null;
  const id = Number(raw);
  return menu.items.find((i) => i.id === id) ?? null;
}

/**
 * ids with the one at index moved by delta places (-1 up, +1 down), as a new
 * list. Null when it is already at that end.
 */
export function moved(ids: readonly number[], index: number, delta: -1 | 1): number[] | null {
  const to = index + delta;
  if (index < 0 || index >= ids.length || to < 0 || to >= ids.length) return null;
  const next = [...ids];
  [next[index], next[to]] = [next[to]!, next[index]!];
  return next;
}

/**
 * A tax rate, thousandths of a percent (ADR-049), as text: 5000 is "5%",
 * 2500 is "2.5%", 12375 is "12.375%". Integer arithmetic only.
 */
export function rateText(rate: number): string {
  const whole = Math.trunc(rate / 1000);
  const rest = String(rate % 1000)
    .padStart(3, "0")
    .replace(/0+$/, "");
  return rest ? `${whole}.${rest}%` : `${whole}%`;
}

/**
 * "Food, 5%", or "Water, exempt". A name that already says its rate
 * ("Restaurant 5%") is left alone rather than said twice.
 */
export function taxClassText(t: EditorTaxClass, ratesByPlace = false, taxAddedOnTop = false): string {
  // Under US sales tax a class's own rate is not charged: the place's are (ADR-602).
  const rate = t.exempt ? "exempt" : ratesByPlace ? "at the venue's rates" : rateText(t.rate);
  const named = t.name.toLowerCase().includes(rate) ? t.name : `${t.name}, ${rate}`;
  // Goods at a printed MRP, on a bill that adds tax to every other price: the
  // item's price is what the guest pays, its tax inside (ADR-684). Where every
  // price holds its tax, or US sales tax adds it, there is nothing to single out.
  return t.includes_tax && !t.exempt && !ratesByPlace && taxAddedOnTop ? `${named}, in the price` : named;
}

/**
 * Where an item is made and how it is taxed, for its row in the list (EB-9):
 * "Kitchen · Food, 5%", so a dish at the wrong station or rate is seen down
 * the list rather than one item at a time.
 */
export function itemPlaceText(
  menu: Pick<MenuEditor, "stations" | "tax_classes" | "rates_by_place"> & Partial<Pick<MenuEditor, "tax_added_on_top">>,
  item: Pick<EditorItem, "station_id" | "tax_class_id">,
): string {
  // A retired one is said so, as the editor says it: the wrong station EB-9 is about.
  const retired = (r: { active: boolean }) => (r.active ? "" : " (retired)");
  const station = menu.stations.find((s) => s.id === item.station_id);
  const cls = menu.tax_classes.find((t) => t.id === item.tax_class_id);
  return [station && station.name + retired(station), cls && taxClassText(cls, menu.rates_by_place, menu.tax_added_on_top === true) + retired(cls)]
    .filter(Boolean)
    .join(" · ");
}

/** "1 Mains". */
export function courseText(c: EditorCourse): string {
  return `${c.number} ${c.name}`;
}

/** The stations an item may be made at: not an expo, which makes nothing (ADR-453). */
export function madeAt<T extends { kind: string }>(stations: readonly T[]): T[] {
  return stations.filter((s) => s.kind !== "expo");
}

/**
 * What a select may offer: the active rows, and the one already chosen even
 * if it has since been retired, so an old item's form still shows what it
 * has. The server refuses a retired choice on save, with its reason.
 */
export function choices<T extends { id: number; active: boolean }>(rows: readonly T[], current: number): T[] {
  return rows.filter((r) => r.active || r.id === current);
}

export interface ItemForm {
  name: string;
  categoryId: number;
  /** As typed, in major units: "180.50". */
  price: string;
  /** The dish's packing for one, as typed, in major units; empty for none (ADR-627). */
  packing: string;
  hsn: string;
  taxClassId: number;
  stationId: number;
  courseId: number;
  /** One line on the item's card; optional. */
  description: string;
  /** The mark on the card: none, veg, non-veg, egg or vegan. */
  diet: Diet;
  glutenFree: boolean;
  popular: boolean;
  /** What a cashier types on the till to ring it up ("fc" in "2 fc"); optional. */
  shortcode: string;
}

/** The marks, in the order the form offers them: none first, which is what an item has until someone says. */
export const dietOptions: readonly { value: Diet; label: string }[] = [
  { value: "", label: "No mark" },
  { value: "veg", label: "Veg" },
  { value: "non_veg", label: "Non-veg" },
  { value: "egg", label: "Egg" },
  { value: "vegan", label: "Vegan" },
];

/** The one row in service, where there is exactly one: there is nothing to ask. 0 where there are more, or none. */
function onlyOne(rows: readonly { id: number; active: boolean }[]): number {
  const live = rows.filter((r) => r.active);
  return live.length === 1 ? live[0]!.id : 0;
}

/**
 * A new item's form (EB-7): its category, tax class and station are the
 * owner's to choose wherever there is more than one, so none is guessed (a
 * hot chocolate once went to the Kitchen at Food 5% by being first). A
 * category the owner had in view when they pressed Add (`categoryId`) is
 * chosen; one alone in service is taken, as there is nothing to ask. The
 * course starts at the first in service: most dishes are its.
 */
export function newItemForm(menu: MenuEditor, categoryId: number | null): ItemForm {
  return {
    name: "",
    categoryId: categoryId ?? onlyOne(menu.categories),
    price: "",
    packing: "",
    hsn: "",
    taxClassId: onlyOne(menu.tax_classes),
    stationId: onlyOne(madeAt(menu.stations)),
    courseId: menu.courses.find((c) => c.active)?.id ?? 0,
    description: "",
    diet: "",
    glutenFree: false,
    popular: false,
    shortcode: "",
  };
}

export function itemFormFrom(item: EditorItem): ItemForm {
  return {
    name: item.name,
    categoryId: item.category_id,
    price: amountInputText(item.price),
    // None is an empty box, never "0.00": there is nothing to read there.
    packing: item.packing && item.packing.minor > 0 ? amountInputText(item.packing) : "",
    hsn: item.hsn,
    taxClassId: item.tax_class_id,
    stationId: item.station_id,
    courseId: item.course_id,
    description: item.description,
    diet: item.diet,
    glutenFree: item.gluten_free,
    popular: item.popular,
    shortcode: item.shortcode,
  };
}

export type ItemField =
  "name" | "category_id" | "price" | "packing" | "hsn" | "tax_class_id" | "station_id" | "course_id" | "photo" | "description" | "diet" | "shortcode";

/** A refusal as the form shows it: under its field, or over the form. */
export interface Problem {
  field: ItemField | "ids" | null;
  message: string;
}

export const unreadablePrice = "Type a price like 180 or 180.50.";

/** The packing box's own refusal: it may be left empty, which a price may not. */
export const unreadablePacking = "Type a packing price like 10 or 10.50, or leave it empty.";

/**
 * A dish's packing as typed: 0 for none (an empty box, or nothing typed as a
 * number), the minor units for an amount, null for what cannot be read.
 */
function packingMinor(typed: string, currency: string): number | null {
  return typed.trim() === "" ? 0 : parseAmount(typed, currency);
}

/**
 * What the form's price and packing make to take away, for the note under
 * them: the price eating in, the packing, and the two together, which is
 * what a takeaway or a delivery is charged for one (ADR-627). Null where
 * there is no packing, or either box cannot be read yet.
 */
export function takeawayPrice(form: Pick<ItemForm, "price" | "packing">, currency: string): { eatIn: Money; packing: Money; takeaway: Money } | null {
  const price = parseAmount(form.price, currency);
  const packing = packingMinor(form.packing, currency);
  if (price === null || packing === null || packing === 0) return null;
  return { eatIn: { minor: price, currency }, packing: { minor: packing, currency }, takeaway: { minor: price + packing, currency } };
}

/** The longest shortcode the server keeps (menu.MaxShortcodeLength). */
export const MAX_SHORTCODE = 8;

/** What a shortcode may be, in the server's words (menu.ShortcodeRule). */
export const shortcodeRule = "A shortcode is up to 8 letters and digits, not only digits.";

/**
 * A shortcode as the server keeps it, trimmed and lowercase, or null when it
 * cannot be one. Empty is none. Only digits is refused: the till reads a run
 * of digits as a quantity, so "2 12" must not also name a dish.
 */
export function cleanShortcode(raw: string): string | null {
  const code = raw.trim().toLowerCase();
  if (code === "") return "";
  return code.length <= MAX_SHORTCODE && /^[a-z0-9]+$/.test(code) && /[a-z]/.test(code) ? code : null;
}

/** What the owner is told of an HSN or SAC code that will not do: the server's words (menus.go). */
export const hsnNeededWords = "Every item needs an HSN or SAC code of 4, 6 or 8 digits: invoices show it.";
export const hsnShapeWords = "An HSN or SAC code is 4, 6 or 8 digits. It is not needed here; you can leave it empty.";

/**
 * What is wrong with an HSN or SAC code as typed, or null: 4, 6 or 8 digits,
 * or none where the venue's invoices do not need one. Checked whole, never
 * cut to fit: a ninth digit cut off left a different code that looked right
 * (EB-8).
 */
export function hsnProblem(typed: string, needsHSN: boolean): string | null {
  const hsn = typed.trim();
  if (hsn === "") return needsHSN ? hsnNeededWords : null;
  if (/^(\d{4}|\d{6}|\d{8})$/.test(hsn)) return null;
  return needsHSN ? hsnNeededWords : hsnShapeWords;
}

/** What a new item is told until each is chosen (EB-7). */
export const chooseCategoryWords = "Choose the category it is listed under.";
export const chooseTaxClassWords = "Choose its tax class: it decides the tax on every bill it is on.";
export const chooseStationWords = "Choose where it is made: its tickets go there.";

/** The words of a category name in use, as the server says them (menus/names.go). */
export function categoryInUseWords(name: string): string {
  return `There is already a category called ${name}. On the till the two would read the same.`;
}

/** The words of an item name in use, naming the other's category, as the server says them (menus/names.go). */
export function itemInUseWords(category: string, name: string): string {
  return `${category} already has an item called ${name}. Tickets and bills print the name alone, so the two would read the same.`;
}

/**
 * The words for a category name another in use has; null when it is free
 * (EB-4, ADR-606). self is the category being renamed, null for a new one.
 */
export function categoryNameInUse(categories: readonly EditorCategory[], self: number | null, name: string): string | null {
  const other = nameClash(categories, self, name);
  return other ? categoryInUseWords(other.name) : null;
}

/**
 * The words for an item name another item in use has, in any category: a
 * ticket and a bill print the name alone (EB-4, ADR-606). Null when it is
 * free. self is the item being edited, null for a new one.
 */
export function itemNameInUse(menu: Pick<MenuEditor, "categories" | "items">, self: number | null, name: string): string | null {
  const other = nameClash(menu.items, self, name);
  if (!other) return null;
  return itemInUseWords(menu.categories.find((c) => c.id === other.category_id)?.name ?? "Another category", other.name);
}

/** The request for a form, or the problem that stops it being sent, the first field's first. */
export function toItemInput(
  form: ItemForm,
  currency: string,
  needsHSN = false,
  asked: NameAsked = nothingAsked,
): { input: MenuItemInput } | { problem: Problem } {
  // In the server's words (menus.go): the browser's own bubble said it in its own (BO-25).
  if (form.name.trim() === "") return { problem: { field: "name", message: "Give it a name." } };
  if (asked.inUse !== null && !asked.kept) return { problem: { field: "name", message: asked.inUse } };
  if (form.categoryId === 0) return { problem: { field: "category_id", message: chooseCategoryWords } };
  const minor = parseAmount(form.price, currency);
  if (minor === null) return { problem: { field: "price", message: unreadablePrice } };
  const packing = packingMinor(form.packing, currency);
  if (packing === null) return { problem: { field: "packing", message: unreadablePacking } };
  if (form.taxClassId === 0) return { problem: { field: "tax_class_id", message: chooseTaxClassWords } };
  const shortcode = cleanShortcode(form.shortcode);
  if (shortcode === null) return { problem: { field: "shortcode", message: shortcodeRule } };
  const hsn = hsnProblem(form.hsn, needsHSN);
  if (hsn !== null) return { problem: { field: "hsn", message: hsn } };
  // On the Kitchen and tax tab, which a refusal opens.
  if (form.stationId === 0) return { problem: { field: "station_id", message: chooseStationWords } };
  return {
    input: {
      category_id: form.categoryId,
      name: form.name.trim(),
      price: { minor, currency },
      // A save is the whole dish: with none sent, the dish has none (ADR-628).
      ...(packing > 0 ? { packing: { minor: packing, currency } } : {}),
      hsn: form.hsn.trim(),
      tax_class_id: form.taxClassId,
      station_id: form.stationId,
      course_id: form.courseId,
      description: form.description.trim(),
      diet: form.diet,
      gluten_free: form.glutenFree,
      popular: form.popular,
      shortcode,
      // Only an answer the owner gave: nothing asked, nothing sent.
      ...(asked.kept && asked.inUse !== null ? { same_name: true } : {}),
    },
  };
}

/**
 * The price change an edit would make, for the notice under the price: what
 * open tickets keep and what new lines ring up at. Null for a new item, an
 * unchanged price, or one the form cannot read yet.
 */
export function priceChange(saved: EditorItem | null, typed: string): { was: Money; now: Money } | null {
  if (!saved) return null;
  const minor = parseAmount(typed, saved.price.currency);
  if (minor === null || minor === saved.price.minor) return null;
  return { was: saved.price, now: { minor, currency: saved.price.currency } };
}

/**
 * Whether the form says something the saved item does not (for a new item,
 * the blank form it opened with): the editor's "Unsaved changes". Compared as
 * the server would keep it, so spaces at either end, "180" against "180.00"
 * and "FC" against "fc" are no change, and a price that cannot be read yet is one.
 */
export function formChanged(saved: ItemForm, typed: ItemForm, currency: string): boolean {
  const kept = (key: keyof ItemForm, value: ItemForm[keyof ItemForm]) => {
    if (typeof value !== "string") return value;
    if (key === "price") return parseAmount(value, currency) ?? value.trim();
    // An empty box and a zero are both none.
    if (key === "packing") return packingMinor(value, currency) ?? value.trim();
    return key === "shortcode" ? value.trim().toLowerCase() : value.trim();
  };
  return (Object.keys(saved) as (keyof ItemForm)[]).some((key) => kept(key, saved[key]) !== kept(key, typed[key]));
}

const itemFields: readonly string[] = [
  "name",
  "category_id",
  "price",
  "packing",
  "hsn",
  "tax_class_id",
  "station_id",
  "course_id",
  "ids",
  "photo",
  "description",
  "diet",
  "shortcode",
];

/**
 * The toast for a new item saved without some of what was asked (ADR-108):
 * what did not save and, where the server said why (a group that would take
 * the dish below nothing, ADR-546), its words; else to set them again.
 */
export function savedWithout(name: string, missing: readonly string[], why: string | null): string {
  const what = `${name} is saved, but ${missing.join(" and ")} did not.`;
  return why ? `${what} ${why}` : `${what} Set them again and save.`;
}

export function problemOf(err: unknown): Problem {
  if (err instanceof ApiError) {
    if (err.unreachable) return { field: null, message: "Can't reach the mez server. Check this computer's connection." };
    if (err.code === "forbidden") return { field: null, message: "Only someone who can edit the menu can do this." };
    if (err.code === "menu_order_stale") {
      return { field: null, message: "The menu changed on another screen. It has been reloaded; move it again." };
    }
    const field = itemFields.includes(err.field ?? "") ? (err.field as Problem["field"]) : null;
    return { field, message: err.message };
  }
  return { field: null, message: "Something went wrong. Try again." };
}
