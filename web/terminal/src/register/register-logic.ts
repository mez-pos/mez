// What the register decides without React: which items a search finds, and
// what ringing an item up sends (docs/design/screens/terminal-register.md).

import type {
  AddLine,
  CategoryResponse,
  LineModifier,
  LineResponse,
  MenuItemResponse,
  ModifierGroupResponse,
  ModifierResponse,
  Money,
  ServiceType,
} from "../../../shared/api-types";
import { belowZero, canPick, lineModifier } from "../../../shared/modifier-selection";
import { dietLooks } from "../../../shared/ui/diet-mark";
import { joinNames } from "../shift/open-shift-logic";

/** Lowercase, accents stripped: "Café" and "cafe" are the same word. */
export function fold(text: string): string {
  return text.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}

const words = (text: string): string[] =>
  fold(text)
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean);

/**
 * Items whose name has a word starting with every word of the query, in menu
 * order. "fl wh" finds Flat white; "white" finds it too; an empty query finds
 * nothing, because an empty search box means "show the category". One word
 * also finds a dish whose shortcode starts with it (ADR-436): "ca" finds
 * Cappuccino by "cap".
 */
export function searchItems(items: readonly MenuItemResponse[], query: string): MenuItemResponse[] {
  const wanted = words(query);
  if (wanted.length === 0) return [];
  const one = wanted.length === 1 ? wanted[0]! : null;
  return items.filter((item) => {
    const have = words(item.name);
    if (wanted.every((w) => have.some((h) => h.startsWith(w)))) return true;
    return one !== null && item.shortcode !== "" && item.shortcode.toLowerCase().startsWith(one);
  });
}

/**
 * A group's defaults as a tap rings them, or null for a group somebody has
 * to choose in: its defaults do not meet its bounds, or one of them is sold
 * out by its stock (ADR-618), where ringing the rest would quietly leave out
 * what the plain order has.
 */
function tapDefaults(group: ModifierGroupResponse): ModifierResponse[] | null {
  const defaults = group.modifiers.filter((m) => m.is_default);
  if (defaults.length < group.min_select || defaults.length > group.max_select) return null;
  return defaults.every(canPick) ? defaults : null;
}

/**
 * The modifiers an item rings up with when nobody chooses: each group's
 * defaults. Null when a group's defaults cannot be rung as they are
 * (`tapDefaults`), which means somebody has to choose, in the item modal.
 */
export function defaultModifiers(groups: readonly ModifierGroupResponse[]): LineModifier[] | null {
  const chosen: LineModifier[] = [];
  for (const group of groups) {
    const defaults = tapDefaults(group);
    if (defaults === null) return null;
    for (const m of defaults) chosen.push(lineModifier(m));
  }
  return chosen;
}

/** How a dish's tile was pressed: a tap, or held for 400 ms (or right-clicked, or its menu key). */
export type TileTap = "tap" | "hold";

/**
 * What pressing a dish's tile does (ADR-430, retiring ADR-154's second
 * target): the modifiers to ring it up with at once, or null to open the
 * item dialog. A tap adds the defaults, the plain order in a rush, unless
 * they leave a choice open or take the dish below nothing (ADR-546), where
 * the dialog says why rather than the server refusing it; a hold always
 * opens the dialog, for a choice, a quantity or a note.
 */
export function ringsUpWith(groups: readonly ModifierGroupResponse[], tap: TileTap, price: Money): LineModifier[] | null {
  if (tap === "hold") return null;
  const defaults = defaultModifiers(groups);
  return defaults && !belowZero(price, defaults) ? defaults : null;
}

/** The groups whose defaults leave a choice open, so a tap cannot ring the dish up as it is. */
function openGroups(groups: readonly ModifierGroupResponse[]): ModifierGroupResponse[] {
  return groups.filter((g) => tapDefaults(g) === null);
}

/**
 * Whether a tile has choices a tap does not ask for: its dish has choices,
 * and every one a tap needs has a default (ET-10, ADR-575). Then a tap rings
 * it up as it is, and a hold (a right click, Shift+Enter) opens them, which
 * the tile shows; a tile that says "Pick bread" opens them on a tap anyway.
 */
export function holdsChoices(groups: readonly ModifierGroupResponse[]): boolean {
  return groups.some((g) => g.modifiers.length > 0) && openGroups(groups).length === 0;
}

/** "Bread" reads "bread" mid-sentence; "GF bread" keeps its capitals. */
function midSentence(name: string): string {
  const [first = "", second = ""] = name;
  return second !== "" && second === second.toUpperCase() && second !== second.toLowerCase() ? name : first.toLowerCase() + name.slice(1);
}

/**
 * What a tile says beside its price when a tap opens the dialog rather than
 * ringing it up (T04): "Pick bread" for the one group left open, "Pick 2
 * choices" for more. Null when the defaults will do, which is exactly when
 * defaultModifiers finds them.
 */
export function pickText(groups: readonly ModifierGroupResponse[]): string | null {
  const open = openGroups(groups);
  const [only] = open;
  if (only === undefined) return null;
  if (open.length > 1) return `Pick ${open.length} choices`;
  const name = only.name.trim();
  return name === "" ? "Pick a choice" : `Pick ${midSentence(name)}`;
}

/**
 * How many of each dish the order holds, for the count on its tile: every
 * line not voided (a comped one is still on the table), and every tap still
 * on its way to the server, which the rail shows at once. A tap the server
 * refused is not counted: the rail shows it as Not added.
 */
export function inOrderCounts(
  lines: readonly Pick<LineResponse, "item_id" | "qty" | "status">[] | undefined,
  pending: readonly { readonly status: "adding" | "failed"; readonly command: Pick<AddLine, "item_id" | "qty"> }[],
): ReadonlyMap<number, number> {
  const counts = new Map<number, number>();
  const add = (item: number, qty: number) => counts.set(item, (counts.get(item) ?? 0) + qty);
  for (const l of lines ?? []) if (l.status !== "voided") add(l.item_id, l.qty);
  for (const p of pending) if (p.status === "adding") add(p.command.item_id, p.command.qty);
  return counts;
}

/**
 * Whether an order served this way is rung at the price to take away: its
 * food leaves, so a dish's packing is in its price (ADR-627). Never dine-in.
 * The server prices the line; this is so the till shows what it will.
 */
export function packsFood(service: ServiceType): boolean {
  return service !== "dine_in";
}

/** The packing in one of the dish's price on such an order, in minor units: the dish's where the food leaves, nothing eating in. */
export function packingOf(item: Pick<MenuItemResponse, "packing">, packs: boolean): number {
  return packs ? Math.max(item.packing?.minor ?? 0, 0) : 0;
}

/** What one of the dish is rung at before its choices: its price, with its packing where the food leaves. */
export function priceToRing(item: Pick<MenuItemResponse, "price" | "packing">, packs: boolean): Money {
  return { minor: item.price.minor + packingOf(item, packs), currency: item.price.currency };
}

/**
 * The AddLine command for an item, with its snapshot facts copied: one of it
 * on its own course, unless the item modal chose how many and which course.
 * `packs` is whether the order is rung at the price to take away: the
 * command then says the dish's packing, which the server reads from its own
 * menu and the till uses to tell this ring from a line rung at another.
 */
export function addLineFor(
  item: MenuItemResponse,
  modifiers: readonly LineModifier[],
  chosen: { qty?: number; course?: number; packs?: boolean } = {},
): AddLine {
  const packing = packingOf(item, chosen.packs === true);
  return {
    item_id: item.id,
    name: item.name,
    qty: chosen.qty ?? 1,
    unit_price: item.price,
    modifiers: [...modifiers],
    course: chosen.course ?? item.course,
    station: item.station,
    tax_rate: item.tax_rate,
    ...(item.hsn ? { hsn: item.hsn } : {}),
    ...(item.tax_exempt ? { tax_exempt: true } : {}),
    ...(item.price_includes_tax ? { price_includes_tax: true } : {}),
    ...(packing > 0 ? { packing: { minor: packing, currency: item.price.currency } } : {}),
  };
}

/**
 * The stock a dish's plain order uses that has none left (ADR-618): its own
 * recipe's, and its default choices', in name order, each once. A default
 * sold out by its stock is here too: it is why the tile asks for a pick.
 */
export function tileRunOut(item: Pick<MenuItemResponse, "run_out">, groups: readonly ModifierGroupResponse[]): string[] {
  const names = new Set(item.run_out ?? []);
  for (const g of groups) for (const m of g.modifiers) if (m.is_default) for (const n of m.run_out ?? []) names.add(n);
  return [...names].sort((a, b) => a.localeCompare(b, undefined, { sensitivity: "base" }));
}

/**
 * What a tile or a choice says of the stock it uses that has none left
 * (ADR-618): "None left: Bread slices", "None left: Milk and Eggs". The
 * names are the venue's stock items as the owner wrote them, one or many
 * ("Bread slices"), so no verb has to agree with them; the words come
 * first, so a long list cut on a narrow tile loses a name, never what it
 * says. It still rings up: the ledger is not the shelf, and the cashier can
 * see the shelf. Null when nothing has run out.
 */
export function runOutText(names: readonly string[] | undefined): string | null {
  if (!names || names.length === 0) return null;
  return `None left: ${joinNames(names)}`;
}

/** What a tile shows beside its name and price, for its label. */
export interface TileState {
  /** "Pick bread", or null when a tap rings the dish up. */
  readonly pick: string | null;
  /** Choices a tap does not ask for, opened by a hold (ADR-575). */
  readonly holds?: boolean;
  /** "None left: Bread slices", or null (`runOutText`). */
  readonly runOut?: string | null;
  /** How many the order in front holds. */
  readonly inOrder: number;
  readonly soldOut: boolean;
}

/**
 * What a dish's tile is called for a screen reader, what the tile shows in
 * the order it shows it: the name first, then the price and its marks,
 * "Club sandwich, ₹320.00, non-vegetarian, pick bread, 2 on the order",
 * where reading it out once began with "Popular Vegetarian" (TILL-14,
 * ADR-393), and what has run out under the name, "none left: Bread slices".
 * Sold out says so and nothing else, by hand or by its stock alike.
 */
export function cardLabel(item: Pick<MenuItemResponse, "name" | "diet" | "gluten_free">, price: string, tile: TileState): string {
  if (tile.soldOut) return `${item.name}, sold out`;
  const diet = item.diet ? dietLooks[item.diet].word.toLowerCase() : null;
  const marks = [
    price,
    diet,
    item.gluten_free ? "gluten free" : null,
    tile.pick?.toLowerCase() ?? null,
    tile.holds && !tile.pick ? "hold for choices" : null,
    tile.runOut ? midSentence(tile.runOut) : null,
    tile.inOrder > 0 ? `${tile.inOrder} on the order` : null,
  ];
  return [item.name, ...marks].filter(Boolean).join(", ");
}

/** The dietary filters on the order screen; any combination may be on. */
export interface DietFilter {
  readonly veg: boolean;
  readonly nonVeg: boolean;
  readonly egg: boolean;
  readonly vegan: boolean;
  readonly glutenFree: boolean;
}

export const noDietFilter: DietFilter = { veg: false, nonVeg: false, egg: false, vegan: false, glutenFree: false };

export function dietFilterActive(f: DietFilter): boolean {
  return f.veg || f.nonVeg || f.egg || f.vegan || f.glutenFree;
}

/** Each filter's word, in the order the pills stand: egg beside non-veg, whose ink its mark shares. */
export const dietLabels: Readonly<Record<keyof DietFilter, string>> = { veg: "Veg", nonVeg: "Non-veg", egg: "Egg", vegan: "Vegan", glutenFree: "Gluten free" };

/** The filters on besides Veg, whose toggle stands beside the Diet button and says its own state. */
function beyondVeg(f: DietFilter): (keyof DietFilter)[] {
  return (Object.keys(dietLabels) as (keyof DietFilter)[]).filter((key) => key !== "veg" && f[key]);
}

/** Whether the Diet button has anything to say: a filter on that Veg only does not show. */
export function dietBeyondVeg(f: DietFilter): boolean {
  return beyondVeg(f).length > 0;
}

/**
 * What the Diet button beside Veg only says, with the five filters behind
 * it: "Diet" when the others are off, the filter's word with one, how many
 * with more. Veg is left to its toggle, so the two never say the same thing
 * in ink side by side (ADR-430).
 */
export function dietSummary(f: DietFilter): string {
  const on = beyondVeg(f);
  const [only] = on;
  if (only === undefined) return "Diet";
  return on.length === 1 ? `Diet: ${dietLabels[only]}` : `Diet: ${on.length} on`;
}

/**
 * The items a filter lets through. Veg, Non-veg, Egg and Vegan add up; Gluten
 * free narrows whatever they leave. Nothing on shows all. Veg takes a vegan
 * dish too: it wears the same green mark, and "Veg only" hiding it would tell
 * a cashier the kitchen has less for a vegetarian than it has (ADR-430). Egg
 * is neither Veg nor Non-veg: a vegetarian is never shown it, and a guest who
 * eats egg asks for Veg and Egg (ADR-623).
 */
export function filterItems(items: readonly MenuItemResponse[], f: DietFilter): MenuItemResponse[] {
  const diets = f.veg || f.nonVeg || f.egg || f.vegan;
  return items.filter((item) => {
    if (f.glutenFree && !item.gluten_free) return false;
    if (!diets) return true;
    const veg = item.diet === "veg" || item.diet === "vegan";
    return (f.veg && veg) || (f.nonVeg && item.diet === "non_veg") || (f.egg && item.diet === "egg") || (f.vegan && item.diet === "vegan");
  });
}

/** The items marked popular, in menu order: the sidebar's Popular. */
export function popularItems(items: readonly MenuItemResponse[]): MenuItemResponse[] {
  return items.filter((item) => item.popular);
}

/** What the order screen's menu is showing: everything, the popular items, or one category. */
export type MenuView = "all" | "popular" | number;

/** A place in the category list or strip: its name and how many dishes it holds. No icon: a guess from the name told nobody anything (ADR-430). */
export interface SidebarEntry {
  readonly view: MenuView;
  readonly label: string;
  readonly count: number;
}

/** All Items, Popular when anything is popular, then each category in menu order. */
export function sidebarEntries(categories: readonly CategoryResponse[], items: readonly MenuItemResponse[]): SidebarEntry[] {
  const popular = popularItems(items).length;
  return [
    { view: "all", label: "All items", count: items.length },
    ...(popular > 0 ? [{ view: "popular" as const, label: "Popular", count: popular }] : []),
    ...categories.map((c) => ({
      view: c.id,
      label: c.name,
      count: items.filter((i) => i.category_id === c.id).length,
    })),
  ];
}

/** The items a view shows, in menu order. */
export function itemsForView(view: MenuView, items: readonly MenuItemResponse[]): MenuItemResponse[] {
  if (view === "all") return [...items];
  if (view === "popular") return popularItems(items);
  return items.filter((i) => i.category_id === view);
}
