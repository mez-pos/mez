// What an ingredient is made into on the menu, and whether each of those
// still sells (Phase 20 Task 32c, ADR-620): the stock page names what an
// ingredient with none left is holding up, and the form says what "Sold out
// when none is left" would do. The recipes say what uses an ingredient, by
// its id; the till's menu says whether each sells, as the till sees it.

import type { MenuResponse, RecipeBook, StockItem } from "../../../shared/api-types";
import { isSoldOut } from "../../../shared/menu";
import { canPick } from "../../../shared/modifier-selection";

/** A dish or a choice made with an ingredient, and whether it sells now. */
export interface MadeWith {
  readonly name: string;
  readonly sells: boolean;
}

const takes = (parts: readonly { stock_item_id: number }[], id: number) => parts.some((p) => p.stock_item_id === id);

/**
 * What the menu makes with an ingredient: the dishes whose own recipe takes
 * it, in the menu's order, then the choices whose recipe takes it, in their
 * groups' order, each once. One the menu no longer has (retired, or a
 * recipe left from before) is left out. A dish sells unless it is sold out,
 * by hand or by its stock; a choice, unless it is sold out by its stock.
 */
export function madeWith(stockItemId: number, recipes: RecipeBook, menu: MenuResponse, now: Date): MadeWith[] {
  const dishes = new Set(recipes.items.filter((r) => takes(r.parts, stockItemId)).map((r) => r.id));
  const choices = new Set(recipes.modifiers.filter((r) => takes(r.parts, stockItemId)).map((r) => r.id));
  const seen = new Set<number>();
  const out: MadeWith[] = menu.items.filter((it) => dishes.has(it.id)).map((it) => ({ name: it.name, sells: !isSoldOut(it, now) }));
  for (const g of menu.modifier_groups) {
    for (const m of g.modifiers) {
      if (!choices.has(m.id) || seen.has(m.id)) continue;
      seen.add(m.id);
      out.push({ name: m.name, sells: canPick(m) });
    }
  }
  return out;
}

/**
 * "Brownie", "Brownie and Latte", "Brownie, Latte and Chai", "Brownie, Latte,
 * Chai and 2 more". One past the room is named, not counted: "and 1 more"
 * takes the room a name would.
 */
export function listText(names: readonly string[], room = 3): string {
  if (names.length <= 1) return names[0] ?? "";
  if (names.length <= room + 1) return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
  return `${names.slice(0, room).join(", ")} and ${names.length - room} more`;
}

/**
 * What a row of the stock table says under an ingredient with none left:
 * what it is holding up, "Sold out: Chocolate Brownie", and what still
 * sells, "Still selling: Masala Omelette and Club Sandwich", each only when
 * there is one. The words come first, so no verb has to agree with a name.
 * An ingredient the owner has not set to sell out holds nothing up: a dish
 * made with it that is sold out by hand, or by another ingredient, is not
 * laid at its door, and only what still sells is said. Nothing for an
 * ingredient with some left, a retired one, or one the menu makes nothing
 * with.
 */
export function heldUpLines(item: Pick<StockItem, "none_left" | "sold_out_at_zero">, made: readonly MadeWith[]): string[] {
  if (!item.none_left) return [];
  const out = item.sold_out_at_zero ? made.filter((m) => !m.sells).map((m) => m.name) : [];
  const selling = made.filter((m) => m.sells).map((m) => m.name);
  return [...(out.length > 0 ? [`Sold out: ${listText(out)}`] : []), ...(selling.length > 0 ? [`Still selling: ${listText(selling)}`] : [])];
}

/**
 * What the form says under "Sold out when none is left", beyond what the
 * switch does: what the ingredient is used in, or that nothing is yet; and,
 * with none left now, what saving the switch changed does at once. Nothing
 * of the menu for an ingredient being added, which no recipe can name yet,
 * nor while the recipes or the menu are still being read (`made` null):
 * "nothing is made with it" would be a guess.
 */
export function switchLines(item: Pick<StockItem, "none_left" | "sold_out_at_zero"> | null, made: readonly MadeWith[] | null, on: boolean): string[] {
  if (item === null || made === null) return [];
  if (made.length === 0) return ["Nothing on the menu is made with it yet: give a dish a recipe with it, under Recipes."];
  const names = made.map((m) => m.name);
  const lines = [`Used in ${listText(names, 4)}.`];
  if (item.none_left && on && !item.sold_out_at_zero) lines.push("None is left now, so saving sells them out at once.");
  // What it held up comes back; a dish sold out by hand, or by another ingredient, stays so.
  if (item.none_left && !on && item.sold_out_at_zero) lines.push("None is left now, so saving puts back on sale what it held up.");
  return lines;
}
