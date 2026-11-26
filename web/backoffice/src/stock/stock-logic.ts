// What the Stock screen says about stock (backoffice-stock.md). The ledger
// and its rules are the server's (ADR-111, ADR-112); this words them and
// turns the forms into the requests the server checks.

import { ApiError } from "../../../shared/api";
import type {
  Money,
  RecipePart,
  StockItem,
  StockItemInput,
  StockMovement,
  StockMovementInput,
  StockRecorded,
  StockUnit,
  WasteReason,
} from "../../../shared/api-types";
import { amountInputText, formatMoney, parseAmount } from "../../../shared/money";
import { formatQty, parseQty, qtyInputText } from "../../../shared/stock-qty";

/** The movements a person enters; sold is the till's. */
export type HandKind = "received" | "wasted" | "counted" | "adjusted";

export const reasons: readonly { value: WasteReason; label: string }[] = [
  { value: "expired", label: "Expired" },
  { value: "spoiled", label: "Spoiled" },
  { value: "spilled", label: "Spilled" },
  { value: "dropped", label: "Dropped" },
  { value: "other", label: "Other" },
];

export const units: readonly { value: StockUnit; label: string }[] = [
  { value: "g", label: "Grams" },
  { value: "ml", label: "Millilitres" },
  { value: "each", label: "Each" },
];

/** A refusal as a form shows it: a field, a recipe row's field, or over the form. */
export interface Problem {
  field: string | null;
  row?: { index: number; field: "stock_item_id" | "qty" };
  message: string;
}

const unreadable = "Type an amount like 250 or 1.5.";
const costUnreadable = "Type a cost like 60 or 1250.50.";

export interface MovementForm {
  qty: string;
  reason: WasteReason | "";
  note: string;
  /** Receive's alone: what a kilogram, a litre or one of the delivery cost, as typed (EB-17, ADR-675). */
  cost: string;
}

export function emptyMovementForm(): MovementForm {
  return { qty: "", reason: "", note: "", cost: "" };
}

/** A form as it opens: Receive on the ingredient's cost as it stands, so a delivery at the same price is only its amount. */
export function movementFormFor(kind: HandKind, item: Pick<StockItem, "cost">): MovementForm {
  const form = emptyMovementForm();
  return kind === "received" && item.cost.minor > 0 ? { ...form, cost: amountInputText(item.cost) } : form;
}

/**
 * The request for a movement form, or the problem that stops it being sent.
 * Receive sends a cost only where it differs from the ingredient's (cost):
 * the server makes it the ingredient's from then on (ADR-675), and one sent
 * unchanged could put back a cost someone else had set since the form opened.
 * Empty or nothing keeps the cost as it is.
 */
export function toMovementInput(kind: HandKind, form: MovementForm, cost?: Money): { input: StockMovementInput } | { problem: Problem } {
  const qty = parseQty(form.qty, kind === "adjusted");
  if (qty === null) {
    return { problem: { field: "qty", message: kind === "adjusted" ? "Type a change like 500 or -500." : unreadable } };
  }
  const input: StockMovementInput = { kind, qty };
  if (kind === "wasted" && form.reason) input.reason = form.reason;
  if (form.note.trim()) input.note = form.note.trim();
  if (kind === "received" && cost && form.cost.trim() !== "") {
    const minor = parseAmount(form.cost, cost.currency);
    if (minor === null) return { problem: { field: "cost", message: costUnreadable } };
    if (minor > 0 && minor !== cost.minor) input.cost = { minor, currency: cost.currency };
  }
  return { input };
}

/**
 * The toast after Receive: what came in, and the cost when this delivery set
 * it (ADR-675). Only a cost sent is claimed: one someone else set since the
 * page was read is not this delivery's doing.
 */
export function receivedText(
  item: Pick<StockItem, "name" | "unit" | "cost">,
  r: Pick<StockRecorded, "delta" | "unit_cost">,
  sent: Pick<StockMovementInput, "cost">,
): string {
  const came = `Received ${formatQty(r.delta, item.unit)} of ${item.name}`;
  if (!sent.cost || r.unit_cost.minor !== sent.cost.minor) return `${came}.`;
  return `${came} at ${formatMoney(r.unit_cost)} / ${costMeasures[item.unit].short}, its cost from now on.`;
}

/** What a count would record against what the ledger says, or null while it cannot be read. */
export function countDelta(typed: string, onHand: number): number | null {
  const counted = parseQty(typed);
  return counted === null ? null : counted - onHand;
}

/**
 * A movement in words for the history: "Received, costed at ₹64.00 / l",
 * "Wasted: spilled", "Counted 4,700 g". Costed, not bought: a delivery with
 * no cost typed carries the cost the ingredient had (ADR-675).
 */
export function movementText(m: StockMovement, unit: StockUnit): string {
  switch (m.kind) {
    case "received":
      return m.unit_cost.minor > 0 ? `Received, costed at ${formatMoney(m.unit_cost)} / ${costMeasures[unit].short}` : "Received";
    case "wasted":
      return m.reason ? `Wasted: ${m.reason}` : "Wasted";
    case "counted":
      return m.counted === undefined ? "Counted" : `Counted ${formatQty(m.counted, unit)}`;
    case "adjusted":
      return "Corrected";
    case "sold":
      return "Sold";
  }
}

export interface ItemForm {
  name: string;
  unit: StockUnit;
  low: string;
  /** Counted, blind, as each shift closes (ADR-114). */
  countAtClose: boolean;
  /** What a kilogram, a litre or one of it costs, as typed; empty for not known (ADR-124). */
  cost: string;
  /**
   * While none is left, what uses it is sold out (ADR-618). Carried through an edit as the
   * item has it, so changing a name does not turn it off.
   */
  soldOutAtZero: boolean;
}

/** What a cost is quoted for, by the item's unit: in full for the form, short for a table. */
export const costMeasures: Readonly<Record<StockUnit, { full: string; short: string }>> = {
  g: { full: "a kilogram", short: "kg" },
  ml: { full: "a litre", short: "l" },
  each: { full: "one", short: "each" },
};

export function emptyItemForm(): ItemForm {
  return { name: "", unit: "g", low: "", countAtClose: false, cost: "", soldOutAtZero: false };
}

export function itemFormFrom(it: StockItem): ItemForm {
  return {
    name: it.name,
    unit: it.unit,
    low: it.low_level === 0 ? "" : qtyInputText(it.low_level),
    countAtClose: it.count_at_close,
    cost: it.cost.minor === 0 ? "" : amountInputText(it.cost),
    soldOutAtZero: it.sold_out_at_zero,
  };
}

/** The request for an item form; an empty low-stock level is none, an empty cost not known. */
export function toItemInput(form: ItemForm, currency: string): { input: StockItemInput } | { problem: Problem } {
  const low = form.low.trim() === "" ? 0 : parseQty(form.low);
  if (low === null) return { problem: { field: "low_level", message: unreadable } };
  const cost = form.cost.trim() === "" ? 0 : parseAmount(form.cost, currency);
  if (cost === null) return { problem: { field: "cost", message: costUnreadable } };
  return {
    input: {
      name: form.name.trim(),
      unit: form.unit,
      low_level: low,
      count_at_close: form.countAtClose,
      cost: { minor: cost, currency },
      sold_out_at_zero: form.soldOutAtZero,
    },
  };
}

/** What a recipe takes, in words: "Beans 18 g, Milk 200 ml"; empty for none. */
export function recipeText(parts: readonly RecipePart[], stock: ReadonlyMap<number, StockItem>): string {
  return parts
    .map((p) => {
      const it = stock.get(p.stock_item_id);
      return it ? `${it.name} ${formatQty(p.qty, it.unit)}` : `Unknown ${p.qty / 1000}`;
    })
    .join(", ");
}

/** A recipe as its row says it: what it uses, or that it tracks no ingredients, never "Nothing" (BO-9). */
export function recipeLine(parts: readonly RecipePart[], stock: ReadonlyMap<number, StockItem>): string {
  return recipeText(parts, stock) || "No ingredients tracked";
}

export interface RecipeRow {
  key: string;
  stockItemId: number;
  qty: string;
}

let rows = 0;

export function newRecipeRow(stockItemId = 0): RecipeRow {
  rows += 1;
  return { key: `row-${rows}`, stockItemId, qty: "" };
}

export function recipeRowsFrom(parts: readonly RecipePart[]): RecipeRow[] {
  return parts.map((p) => ({ key: `part-${p.stock_item_id}`, stockItemId: p.stock_item_id, qty: qtyInputText(p.qty) }));
}

/** The parts for a recipe form, or the row whose amount cannot be read. */
export function toParts(form: readonly RecipeRow[]): { parts: RecipePart[] } | { problem: Problem } {
  const parts: RecipePart[] = [];
  for (const [index, r] of form.entries()) {
    const qty = parseQty(r.qty);
    if (qty === null) return { problem: { field: null, row: { index, field: "qty" }, message: unreadable } };
    parts.push({ stock_item_id: r.stockItemId, qty });
  }
  return { parts };
}

const rowField = /^parts\.(\d+)\.(stock_item_id|qty)$/;

export function problemOf(err: unknown): Problem {
  if (err instanceof ApiError) {
    if (err.unreachable) return { field: null, message: "Can't reach the mez server. Check this computer's connection." };
    if (err.code === "forbidden") return { field: null, message: "Only someone who can manage stock can do this." };
    const row = rowField.exec(err.field ?? "");
    if (row) return { field: null, row: { index: Number(row[1]), field: row[2] as "stock_item_id" | "qty" }, message: err.message };
    return { field: err.field, message: err.message };
  }
  return { field: null, message: "Something went wrong. Try again." };
}
