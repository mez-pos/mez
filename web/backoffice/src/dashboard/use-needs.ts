// What Needs attention reads (Phase 19 Tasks 17c1 and 17c2): the printers
// and the backup for whoever holds settings.edit, the orders waiting too
// long for order.open, the stock for stock.manage, the menu's sold-out
// marks for menu.edit, and a newer mez and a restore not yet read for
// settings.edit (ADR-659, ADR-690). Each problem is shown to whoever may
// fix it; a part nobody here may read is neither a problem nor fine.

import type { Permission } from "../../../shared/api-types";
import { RELEASE_REFRESH_MS, useServerRelease } from "../../../shared/use-venue";
import { atRisk } from "../../../shared/backup-words";
import { useRestores } from "../settings/use-restores";
import { useStockItems } from "../stock/use-stock";
import { fineText, needs, whenText, type Checked, type Need } from "./needs-logic";
import { useBackupRisk, useBackupStatus, useMenuMarks, usePrinterList, useWaiting } from "./use-dashboard";

export interface NeedsState {
  /** Whether this role reads any part of it: no card where it reads none. */
  visible: boolean;
  found: Need[];
  fine: string | null;
  /** A part is still on its way. */
  reading: boolean;
  /** The parts that could not be read, as a sentence's object: "the printers". */
  unread: string[];
  retry: () => void;
}

export function useNeeds(held: readonly Permission[], now: number, timezone: string | null): NeedsState {
  const canSettings = held.includes("settings.edit");
  const canStock = held.includes("stock.manage");
  const canMenu = held.includes("menu.edit");
  const canOrders = held.includes("order.open");
  const printers = usePrinterList(canSettings);
  const backup = useBackupStatus(canSettings);
  // What no backup holds, read only while it is not well (ADR-560). Not a part of its own: unread, the row says what it said before.
  const risk = useBackupRisk(backup.data, canSettings);
  const stock = useStockItems(canStock);
  const menu = useMenuMarks(canMenu);
  const waiting = useWaiting(canOrders);
  const restores = useRestores(canSettings);
  const health = useServerRelease(RELEASE_REFRESH_MS);

  const parts = [
    { held: canSettings, query: printers, name: "the printers" },
    { held: canSettings, query: backup, name: "the backup" },
    { held: canSettings, query: restores, name: "whether the venue was restored" },
    { held: canStock, query: stock, name: "the stock" },
    { held: canMenu, query: menu, name: "the menu" },
    { held: canOrders, query: waiting, name: "the kitchen" },
  ].filter((p) => p.held);

  // A part keeps its figures through a read that failed after, so a problem
  // seen stays shown; but it is unread, and nothing is called fine meanwhile.
  const checked: Checked = {
    ...(canSettings && printers.data ? { printers: printers.data } : {}),
    ...(canSettings && backup.data ? { backup: backup.data, backupRisk: atRisk(risk.data) } : {}),
    ...(canStock && stock.data ? { stock: stock.data.items } : {}),
    ...(canMenu && menu.data ? { menu: menu.data.items } : {}),
    ...(canOrders && waiting.data ? { waiting: waiting.data } : {}),
    ...(canSettings && restores.data ? { restores: restores.data.restores } : {}),
    ...(canSettings && health ? { release: health } : {}),
  };
  const time = (iso: string) => whenText(iso, now, timezone);
  const found = needs(checked, now, time);
  const failed = parts.filter((p) => p.query.isError);
  return {
    visible: parts.length > 0,
    found,
    fine: fineText(checked, found, time),
    reading: parts.some((p) => p.query.isPending),
    unread: failed.map((p) => p.name),
    retry: () => failed.forEach((p) => void p.query.refetch()),
  };
}
