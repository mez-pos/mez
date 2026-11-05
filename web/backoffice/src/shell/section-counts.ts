// The counts beside the sidebar's entries (Phase 19 Task 17c1, B1): how
// many ingredients are low or out beside Inventory, how many printers are
// not answering beside Printers. Counted by the same tests as the
// dashboard's Needs attention, so the two never disagree.

import type { PrintersResponse, StockItem } from "../../../shared/api-types";
import { isNotAnswering, isShort } from "../dashboard/needs-logic";
import type { SectionId } from "./nav-logic";

export interface SectionCount {
  /** On the chip: "2 low", "1". */
  text: string;
  tone: "danger" | "warning";
  /** In words, for a screen reader: "2 ingredients low or out". */
  label: string;
}

/** The counts for whatever was read; none for a section with nothing wrong. */
export function sectionCounts(
  stock: readonly Pick<StockItem, "active" | "low" | "on_hand">[] | undefined,
  printers: Pick<PrintersResponse, "printers"> | undefined,
): Partial<Record<SectionId, SectionCount>> {
  const out: Partial<Record<SectionId, SectionCount>> = {};
  const short = (stock ?? []).filter(isShort);
  if (short.length > 0) {
    const none = short.filter((it) => it.on_hand <= 0).length;
    const n = short.length;
    out.stock = {
      text: `${n} ${none === n ? "out" : "low"}`,
      tone: none > 0 ? "danger" : "warning",
      label: `${n} ${n === 1 ? "ingredient" : "ingredients"} low or out`,
    };
  }
  const stuck = (printers?.printers ?? []).filter(isNotAnswering).length;
  if (stuck > 0) {
    out.printers = { text: String(stuck), tone: "danger", label: `${stuck} ${stuck === 1 ? "printer" : "printers"} not answering` };
  }
  return out;
}
