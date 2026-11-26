// The counts beside the sidebar's entries (Phase 19 Task 17c1, B1): how
// many ingredients are out, or else low, beside Inventory, how many printers
// are not answering beside Printers. Counted by the same tests as the
// dashboard's Needs attention and the Inventory screen's line, so none of
// them disagree (EB-17, Phase 20 Task 49a).

import type { PrintersResponse, StockItem } from "../../../shared/api-types";
import { isNotAnswering } from "../dashboard/needs-logic";
import { summary, type StockSummary } from "../stock/levels-logic";
import type { SectionId } from "./nav-logic";

export interface SectionCount {
  /** On the chip: "7 out", "2 low", "1". */
  text: string;
  tone: "danger" | "warning";
  /** In words, for a screen reader: "7 ingredients out and 3 low". */
  label: string;
}

const ingredients = (n: number) => `${n} ${n === 1 ? "ingredient" : "ingredients"}`;

/** Both counts in words, the worst first: what the chip shows of them is only the first. */
function stockLabel(s: StockSummary): string {
  if (s.out === 0) return `${ingredients(s.low)} low`;
  return s.low === 0 ? `${ingredients(s.out)} out` : `${ingredients(s.out)} out and ${s.low} low`;
}

/** The counts for whatever was read; none for a section with nothing wrong. */
export function sectionCounts(
  stock: readonly Pick<StockItem, "active" | "low" | "on_hand">[] | undefined,
  printers: Pick<PrintersResponse, "printers"> | undefined,
): Partial<Record<SectionId, SectionCount>> {
  const out: Partial<Record<SectionId, SectionCount>> = {};
  const s = summary(stock ?? []);
  // The chip holds one count: what is out once any is, as the page's line says it ("7 out of stock"), never the two summed as "low".
  if (s.out + s.low > 0) {
    out.stock = {
      text: s.out > 0 ? `${s.out} out` : `${s.low} low`,
      tone: s.out > 0 ? "danger" : "warning",
      label: stockLabel(s),
    };
  }
  const stuck = (printers?.printers ?? []).filter(isNotAnswering).length;
  if (stuck > 0) {
    out.printers = { text: String(stuck), tone: "danger", label: `${stuck} ${stuck === 1 ? "printer" : "printers"} not answering` };
  }
  return out;
}
