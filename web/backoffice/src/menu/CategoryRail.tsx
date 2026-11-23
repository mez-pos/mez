// The categories card of the menu editor (D18): All items, Popular, then each
// category in register order with how many items it has, and Add a category.
// What can be done to the chosen category (rename, move, retire) sits under
// the list: the design draws no place for it, and the back office has it
// (rebuild.md, rule 4).
//
// The card is the sidebar width (`w-side`), 184px at its floor. The design's
// round "+" beside the title does not fit there, so adding is the list's last
// row, and a long name wraps rather than losing its end (TECH-17), a name of
// one long word too, inside a column held to the card (EB-3). Each row
// is 44px with the chosen one in ink, as the till's categories are, and no
// icon: the till's have none either (Phase 19 Task 18a1).

import { PlusIcon } from "lucide-react";
import { useState } from "react";
import type { MenuEditor } from "../../../shared/api-types";
import { Button, Card } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useOnMirror } from "../../../shared/use-mirror";
import { retireCategoryWords } from "../retire-logic";
import { RetireConfirm } from "../RetireConfirm";
import { scopeRows, type Scope } from "./browse-logic";
import { moved, problemOf } from "./menu-logic";
import type { MenuEditorApi } from "./use-menu-editor";
import { focusButton } from "../../../shared/ui/focus";

interface CategoryRailProps {
  menu: MenuEditor;
  scope: Scope;
  onScope: (scope: Scope) => void;
  api: MenuEditorApi;
  onAdd: () => void;
  onRename: (id: number, name: string) => void;
  /** A refusal to show above the columns. */
  onProblem: (message: string) => void;
}

// A category's row, and Add a category under them: 44px, the back office's
// list height (tokens.md), with a 15px label, the floor for anything pressed.
const row = cx("flex min-h-11 w-full items-center gap-2 rounded px-3 py-1.5 text-left text-base", focusButton);
// Add a category on one line where the rail is narrowest, 184px at 1024 and
// 1280: a little less to each side and between, and no wrapping (BO-44).
const addRow = cx(
  "mt-0.5 flex min-h-11 w-full items-center gap-1.5 whitespace-nowrap rounded px-2 py-1.5 text-left text-base font-semibold text-accent-text hover:bg-raised-high",
  focusButton,
);

export function CategoryRail({ menu, scope, onScope, api, onAdd, onRename, onProblem }: CategoryRailProps) {
  const [confirmRetire, setConfirmRetire] = useState(false);
  const [busy, setBusy] = useState(false);
  // A mirror lists the categories and changes none (ADR-330).
  const mirror = useOnMirror();
  const rows = scopeRows(menu);
  const ids = menu.categories.map((c) => c.id);
  const chosen = typeof scope === "number" ? (menu.categories.find((c) => c.id === scope) ?? null) : null;
  const index = chosen ? ids.indexOf(chosen.id) : -1;
  const count = chosen ? (rows.find((r) => r.scope === chosen.id)?.count ?? 0) : 0;

  const run = (fn: () => Promise<void>) => {
    setBusy(true);
    fn()
      .catch((err: unknown) => onProblem(problemOf(err).message))
      .finally(() => setBusy(false));
  };
  const move = (delta: -1 | 1) => {
    const next = moved(ids, index, delta);
    if (next) run(() => api.orderCategories(next));
  };

  return (
    <Card className="flex min-w-0 flex-col p-3 2xl:p-4">
      <h2 className="font-title text-xl">Categories</h2>
      {/* One column at the card's width: a grid's column otherwise grows to its longest word, and every row with it (EB-3). */}
      <ul aria-label="Categories" className="mt-3 grid grid-cols-1 gap-0.5">
        {rows.map((r) => {
          const on = r.scope === scope;
          return (
            <li key={r.scope}>
              <button
                type="button"
                aria-current={on ? "true" : undefined}
                onClick={() => onScope(r.scope)}
                className={cx(row, on ? "bg-accent font-semibold text-accent-fg" : "hover:bg-raised-high")}
              >
                <span className={cx("min-w-0 flex-1 wrap-anywhere", r.retired && !on && "text-fg-muted line-through")}>{r.name}</span>
                {r.retired && <span className={cx("text-meta font-semibold uppercase", on ? "text-accent-fg" : "text-fg-muted")}>Retired</span>}
                <span className={cx("tabular-nums", !on && "text-fg-muted")}>{r.count}</span>
              </button>
            </li>
          );
        })}
      </ul>
      {!mirror && (
        <button type="button" onClick={onAdd} className={addRow}>
          <PlusIcon aria-hidden="true" size={18} className="shrink-0" />
          Add a category
        </button>
      )}

      {chosen && !mirror && (
        <div role="group" aria-label={`${chosen.name}: actions`} className="mt-4 flex flex-wrap gap-tap-gap border-t border-line-soft pt-4">
          <Button size="md" disabled={busy} onClick={() => onRename(chosen.id, chosen.name)}>
            Rename
          </Button>
          <Button size="md" disabled={busy || index <= 0} onClick={() => move(-1)} aria-label={`Move ${chosen.name} up`}>
            <span aria-hidden="true">↑</span>
          </Button>
          <Button size="md" disabled={busy || index >= ids.length - 1} onClick={() => move(1)} aria-label={`Move ${chosen.name} down`}>
            <span aria-hidden="true">↓</span>
          </Button>
          {chosen.active ? (
            <Button size="md" variant="danger" disabled={busy} onClick={() => setConfirmRetire(true)}>
              Retire
            </Button>
          ) : (
            <Button size="md" disabled={busy} onClick={() => run(() => api.setCategoryActive(chosen.id, true))}>
              Bring back
            </Button>
          )}
        </div>
      )}

      {chosen && (
        <RetireConfirm
          words={confirmRetire ? retireCategoryWords(chosen.name, count) : null}
          onClose={() => setConfirmRetire(false)}
          onRetire={() => run(() => api.setCategoryActive(chosen.id, false))}
        />
      )}
    </Card>
  );
}
