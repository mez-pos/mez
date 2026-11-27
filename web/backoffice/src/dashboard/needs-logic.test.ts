import { describe, expect, it } from "vitest";
import type { PrinterResponse, RestoreResponse, StockItem, WaitingOrderResponse } from "../../../shared/api-types";
import {
  backupNeed,
  fineText,
  namesText,
  needs,
  printerNeeds,
  restoreNeeds,
  rightNowText,
  soldOutNeed,
  stockNeed,
  updateNeed,
  waitName,
  waitedText,
  waitingNeeds,
  whenText,
  type Checked,
} from "./needs-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
// The clock as the screen writes it; the tests read the hour and minute in UTC.
const time = (iso: string) => {
  const d = new Date(iso);
  return `${d.getUTCHours()}:${String(d.getUTCMinutes()).padStart(2, "0")}`;
};

function printer(id: number, over: Partial<PrinterResponse> = {}): PrinterResponse {
  return {
    id,
    name: "Kitchen printer",
    transport: "tcp",
    address: "10.0.0.5:9100",
    paper_mm: 80,
    columns: 48,
    active: true,
    is_receipt: false,
    stations: ["kitchen"],
    ...over,
  };
}
const stations = [
  { code: "kitchen", name: "Kitchen" },
  { code: "bar", name: "Bar" },
];
// A printer that printed at 13:20 and failed at 13:44, still being tried.
const failing = { last_printed_at: "2026-11-05T13:20:00Z", last_failed_at: "2026-11-05T13:44:00Z", failure: "Could not reach the printer" };
const printed = { last_printed_at: "2026-11-05T13:50:00Z", last_failed_at: "2026-11-05T13:44:00Z" };

function stock(id: number, name: string, onHand: number, low: boolean, over: Partial<StockItem> = {}): StockItem {
  return {
    id,
    name,
    unit: "g",
    low_level: 1000,
    active: true,
    on_hand: onHand,
    count_at_close: false,
    low,
    cost: inr(0),
    sold_out_at_zero: false,
    none_left: onHand <= 0,
    ...over,
  };
}

describe("whenText", () => {
  const now = Date.parse("2026-11-05T14:00:00Z");
  it("gives the time alone on the venue's today, and its date on another day", () => {
    expect(whenText("2026-11-05T08:10:00Z", now, "Asia/Kolkata")).toBe("1:40 PM");
    expect(whenText("2026-10-31T18:10:00Z", now, "Asia/Kolkata")).toBe("31 Oct 2026, 11:40 PM");
  });
});

describe("namesText", () => {
  it("names one, two, or two and how many more", () => {
    expect(namesText(["Latte"])).toBe("Latte");
    expect(namesText(["Latte", "Dosa"])).toBe("Latte and Dosa");
    expect(namesText(["Latte", "Dosa", "Upma", "Vada"])).toBe("Latte, Dosa and 2 more");
  });
});

describe("printerNeeds", () => {
  it("raises a printer whose last failure is after its last print, saying what is not reaching paper since when", () => {
    const got = printerNeeds({ printers: [printer(1, failing)], stations }, time);
    expect(got).toEqual([
      {
        key: "printer-1",
        kind: "printer",
        tone: "danger",
        title: "Kitchen printer is not answering",
        line: "Kitchen tickets have not printed since 13:20. Last try at 13:44: Could not reach the printer.",
        href: "/printers",
      },
    ]);
  });
  it("tells a person to retry a job the queue gave up on, and names a printer that is not called one", () => {
    const front = printer(2, { name: "Front", stations: ["kitchen", "bar"], is_receipt: true, last_failed_at: "2026-11-05T13:44:00Z", given_up: true });
    const got = printerNeeds({ printers: [front], stations }, time);
    expect(got[0]?.title).toBe("Front printer is not answering");
    expect(got[0]?.line).toBe("Kitchen and Bar tickets and bills have never printed on it. Last try at 13:44. A job was given up: retry it in Printers.");
  });
  it("leaves out a printer that printed since it failed, one never tried, and one retired", () => {
    const printers = [printer(1, printed), printer(2), printer(3, { ...failing, active: false })];
    expect(printerNeeds({ printers, stations }, time)).toEqual([]);
  });
});

describe("backupNeed", () => {
  it("raises a backup that is off or failing, and nothing for one that is well", () => {
    expect(backupNeed({ status: { state: "off" } }, null, time)).toMatchObject({
      tone: "warning",
      title: "Nothing is being backed up",
      href: "/settings/backup",
    });
    expect(backupNeed({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }, null, time)).toMatchObject({
      tone: "danger",
      title: "The backup is failing",
      line: "It last had everything at 9:05. See why in Settings.",
    });
    expect(backupNeed({ status: { state: "failing" } }, null, time)?.line).toBe("It has not had everything yet. See why in Settings.");
    expect(backupNeed({ status: { state: "ok", last_synced_at: "2026-11-05T09:05:00Z" } }, null, time)).toBeNull();
    expect(backupNeed(undefined, null, time)).toBeNull();
  });

  it("says the days of sales and the invoices no backup holds, where they were counted (ADR-560)", () => {
    expect(backupNeed({ status: { state: "off" } }, { days: 4, invoices: 212, since: null }, time)).toEqual({
      key: "backup",
      kind: "backup",
      tone: "warning",
      title: "4 days of sales are not backed up",
      line: "Those sales and their 212 invoices are on this computer alone: if its disk fails, they go with it. Set it up in Settings.",
      href: "/settings/backup",
    });
    expect(backupNeed({ status: { state: "off" } }, { days: 1, invoices: 0, since: null }, time)).toMatchObject({
      title: "1 day of sales is not backed up",
      line: "Those sales are on this computer alone: if its disk fails, they go with it. Set it up in Settings.",
    });
    expect(
      backupNeed({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }, { days: 2, invoices: 1, since: "2026-11-05T09:05:00Z" }, time),
    ).toMatchObject({
      tone: "danger",
      title: "The backup is failing: 2 days of sales are not in it",
      line: "It last had everything at 9:05. Those sales and their 1 invoice are on this computer alone. See why in Settings.",
    });
  });

  it("says no time of a destination that lost what it had, whatever its status last said", () => {
    // The stick swapped for a blank one: the backup last reached it at 9:05, and it holds nothing now.
    expect(backupNeed({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }, { days: 6, invoices: 126, since: null }, time)?.line).toBe(
      "Nothing it holds now has everything. Those sales and their 126 invoices are on this computer alone. See why in Settings.",
    );
    // Not yet counted: the status's time, as before.
    expect(backupNeed({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }, null, time)?.line).toBe(
      "It last had everything at 9:05. See why in Settings.",
    );
  });

  it("takes the count's time over the status's, wherever the two differ", () => {
    const failing = { status: { state: "failing" as const, last_synced_at: "2026-11-05T09:05:00Z" } };
    expect(backupNeed(failing, { days: 1, invoices: 0, since: "2026-11-05T08:40:00Z" }, time)?.line).toBe(
      "It last had everything at 8:40. Those sales are on this computer alone. See why in Settings.",
    );
    // Off, the time is not said: there is no backup to have had it.
    expect(backupNeed({ status: { state: "off" } }, { days: 2, invoices: 5, since: "2026-11-05T08:40:00Z" }, time)?.line).toBe(
      "Those sales and their 5 invoices are on this computer alone: if its disk fails, they go with it. Set it up in Settings.",
    );
  });

  it("marks the thousands of a long count", () => {
    expect(backupNeed({ status: { state: "off" } }, { days: 1043, invoices: 21212, since: null }, time)).toMatchObject({
      title: "1,043 days of sales are not backed up",
      line: "Those sales and their 21,212 invoices are on this computer alone: if its disk fails, they go with it. Set it up in Settings.",
    });
  });

  it("keeps its place among the others, and the backup said fine only while it is well", () => {
    const backupRisk = { days: 3, invoices: 40, since: null };
    const found = needs(
      {
        backup: { status: { state: "off" } },
        backupRisk,
        stock: [stock(1, "Oat milk", 0, true)],
      },
      0,
      time,
    );
    expect(found.map((n) => n.kind)).toEqual(["backup", "stock"]);
    // A count kept from when it was off says nothing once the backup is well.
    expect(fineText({ backup: { status: { state: "ok", last_synced_at: "2026-11-05T09:05:00Z" } }, backupRisk }, [], time)).toBe("the last backup was at 9:05");
  });

  // Starting lasts until a few syncs' time has passed with no first copy, and is then failing
  // (engine.go, staleAfter): it is not warned of, or every start would flash a warning.
  it("goes the moment the backup is well, and says nothing while it is first reaching its destination", () => {
    expect(backupNeed({ status: { state: "ok" } }, { days: 4, invoices: 212, since: null }, time)).toBeNull();
    expect(backupNeed({ status: { state: "starting" } }, { days: 4, invoices: 212, since: null }, time)).toBeNull();
  });

  it("is in the list with the counts the dashboard read", () => {
    const found = needs({ backup: { status: { state: "off" } }, backupRisk: { days: 3, invoices: 40, since: null } }, 0, time);
    expect(found.map((n) => n.title)).toEqual(["3 days of sales are not backed up"]);
  });
});

describe("backupNeed after a restore (ADR-694)", () => {
  const noBucket = { bucket: "", path: "", region: "", endpoint: "", access_key_id: "", secret_set: false };
  const offer = { kind: "folder" as const, folder: "D:\\mez-backup", s3: noBucket, restored_at: "2026-11-27T10:14:00Z" };

  it("says the backup is off since the restore, where it came from and that Settings backs up there again", () => {
    expect(backupNeed({ status: { state: "off" }, offer }, null, time)).toEqual({
      key: "backup",
      kind: "backup",
      tone: "warning",
      title: "Backups are off since the restore",
      line: "It was restored from D:\\mez-backup at 10:14: Settings backs up there again in one press, if the computer it came from is not selling on it.",
      href: "/settings/backup",
    });
  });

  it("counts what no backup holds since, and names a bucket as its address", () => {
    const bucket = {
      ...offer,
      kind: "s3" as const,
      folder: "",
      s3: { ...noBucket, bucket: "corner-cafe", endpoint: "https://abc.r2.cloudflarestorage.com", access_key_id: "AKID", secret_set: true },
    };
    expect(backupNeed({ status: { state: "off" }, offer: bucket }, { days: 2, invoices: 31, since: "2026-11-27T10:10:00Z" }, time)).toMatchObject({
      title: "Backups are off since the restore: 2 days of sales are not backed up",
      line:
        "Those sales and their 31 invoices are on this computer alone. It was restored from s3://corner-cafe/mez at https://abc.r2.cloudflarestorage.com at 10:14: " +
        "Settings backs up there again in one press, if the computer it came from is not selling on it.",
    });
  });

  it("goes once the backup is on, and stays off as before with no offer", () => {
    expect(backupNeed({ status: { state: "ok" }, offer }, null, time)).toBeNull();
    expect(backupNeed({ status: { state: "off" } }, null, time)?.title).toBe("Nothing is being backed up");
  });
});

describe("stockNeed", () => {
  it("gathers what is low or out into one problem, what has none left first", () => {
    const got = stockNeed([stock(1, "Idli batter", 1_500_000, true), stock(2, "Oat milk", 0, false), stock(3, "Sugar", 5000, false)]);
    expect(got).toEqual({
      key: "stock",
      kind: "stock",
      tone: "danger",
      title: "Oat milk and Idli batter are low or out",
      line: "Oat milk: none left. Idli batter: 1,500 g left.",
      href: "/stock",
    });
  });
  it("says low or out alone where all are one, and how many more Inventory has", () => {
    expect(stockNeed([stock(1, "Oat milk", 200, true)])).toMatchObject({ tone: "warning", title: "Oat milk is low" });
    const four = stockNeed([stock(1, "A", 0, true), stock(2, "B", 0, true), stock(3, "C", 0, true), stock(4, "D", 0, true)]);
    expect(four?.title).toBe("A, B and 2 more are out");
    expect(four?.line).toBe("A: none left. B: none left. And 2 more in Inventory.");
  });
  it("is nothing where nothing is short, and ignores what is retired", () => {
    expect(stockNeed([stock(1, "Sugar", 5000, false), stock(2, "Old", 0, true, { active: false })])).toBeNull();
  });
  it("says of one below zero that more was sold than received, not that none is left (EB-17)", () => {
    expect(stockNeed([stock(1, "Oat milk", -250, true)])).toMatchObject({
      tone: "danger",
      title: "Oat milk is out",
      line: "Oat milk: sold more than was received.",
    });
  });
});

describe("soldOutNeed", () => {
  const now = Date.parse("2026-11-05T14:00:00Z");
  const item = (id: number, name: string, until?: string, active = true) => ({ id, name, active, ...(until ? { sold_out_until: until } : {}) });
  it("names a dish sold out now, when it is back, and links straight to it", () => {
    expect(soldOutNeed([item(7, "Latte", "2026-11-05T22:30:00Z"), item(8, "Dosa")], now, time)).toEqual({
      key: "sold-out",
      kind: "sold_out",
      tone: "neutral",
      title: "Latte is sold out",
      line: "Back on sale at 22:30, or sooner from Menu.",
      href: "/menu?item=7",
    });
  });
  it("gathers several, the first back first, and links to the menu", () => {
    const got = soldOutNeed([item(7, "Latte", "2026-11-05T22:30:00Z"), item(9, "Vada", "2026-11-05T18:00:00Z")], now, time);
    expect(got?.title).toBe("Vada and Latte are sold out");
    expect(got?.line).toBe("The first is back on sale at 18:00, or sooner from Menu.");
    expect(got?.href).toBe("/menu");
  });
  it("leaves out a mark that has run out and a dish no longer on the menu", () => {
    expect(soldOutNeed([item(7, "Latte", "2026-11-05T13:00:00Z"), item(8, "Old", "2026-11-05T22:30:00Z", false)], now, time)).toBeNull();
  });
});

describe("needs and fineText", () => {
  const now = Date.parse("2026-11-05T14:00:00Z");
  const well: Checked = {
    printers: { printers: [printer(1, printed)], stations },
    backup: { status: { state: "ok", last_synced_at: "2026-11-05T13:58:00Z" } },
    stock: [stock(1, "Sugar", 5000, false)],
    menu: [{ id: 7, name: "Latte", active: true }],
  };
  it("says what was checked and is fine, where nothing is wrong", () => {
    expect(needs(well, now, time)).toEqual([]);
    expect(fineText(well, [], time)).toBe("no printer is failing, nothing is low or sold out and the last backup was at 13:58");
  });
  it("lists problems in the order they cost the venue, and leaves them out of what is fine", () => {
    const c: Checked = {
      ...well,
      printers: { printers: [printer(1, failing)], stations },
      stock: [stock(1, "Oat milk", 0, true)],
      menu: [{ id: 7, name: "Latte", active: true, sold_out_until: "2026-11-05T22:30:00Z" }],
    };
    const found = needs(c, now, time);
    expect(found.map((n) => n.kind)).toEqual(["printer", "stock", "sold_out"]);
    expect(fineText(c, found, time)).toBe("the last backup was at 13:58");
  });
  it("claims no printer answers that has not printed", () => {
    expect(fineText({ printers: { printers: [printer(1)], stations } }, [], time)).toBeNull();
  });
  it("claims nothing it did not read", () => {
    expect(fineText({}, [], time)).toBeNull();
    expect(fineText({ stock: [] }, [], time)).toBeNull();
    expect(fineText({ menu: [] }, [], time)).toBe("nothing is sold out");
    expect(fineText({ backup: { status: { state: "starting" } } }, [], time)).toBeNull();
  });
});

describe("waitName and waitedText", () => {
  it("names an order by its table, as a table named in figures is said, or by its number", () => {
    expect(waitName({ table: "3", number: 142 })).toBe("Table 3");
    expect(waitName({ table: "Patio 2", number: 142 })).toBe("Patio 2");
    expect(waitName({ number: 142 })).toBe("#0142");
    expect(waitName({ number: 0 })).toBe("An order");
  });
  it("says how long in minutes, and in hours past one", () => {
    expect(waitedText(60_000)).toBe("1 minute");
    expect(waitedText(37 * 60_000 + 59_000)).toBe("37 minutes");
    expect(waitedText(65 * 60_000)).toBe("1 h 05 min");
  });
});

describe("waitingNeeds", () => {
  const at = "2026-11-05T14:00:00Z";
  const order = (id: string, over: Partial<WaitingOrderResponse> = {}): WaitingOrderResponse => ({
    id,
    number: 142,
    table: "3",
    since: "2026-11-05T13:23:00Z",
    late: ["Kitchen"],
    cooking: [],
    at_pass: [],
    held: 0,
    ...over,
  });
  it("says a table has waited since its late ticket went in, and where the rest of it is", () => {
    const got = waitingNeeds({ at, orders: [order("a", { at_pass: ["Bar"], held: 1 })], more: false });
    expect(got).toEqual([
      {
        key: "table-a",
        kind: "table",
        tone: "danger",
        title: "Table 3 has waited 37 minutes",
        line: "Still with Kitchen; on the pass from Bar; a later course is held.",
        href: null,
      },
    ]);
  });
  it("names each station in the kitchen once, the late first", () => {
    const got = waitingNeeds({ at, orders: [order("a", { late: ["Grill"], cooking: ["Kitchen", "Grill"], held: 2 })], more: false });
    expect(got[0]?.line).toBe("Still with Grill and Kitchen; a later course is held.");
  });
  it("past three, gives the two waiting longest a row each and the rest one", () => {
    const got = waitingNeeds({ at, orders: ["a", "b", "c", "d", "e"].map((id) => order(id)), more: false });
    expect(got.map((n) => n.key)).toEqual(["table-a", "table-b", "tables-more"]);
    expect(got[2]).toMatchObject({ title: "3 more are waiting too long", count: 3 });
    expect(waitingNeeds({ at, orders: ["a", "b", "c"].map((id) => order(id)), more: false })).toHaveLength(3);
  });
  it("says so where more orders were in the kitchen than the server read", () => {
    const three = waitingNeeds({ at, orders: ["a", "b", "c"].map((id) => order(id)), more: true });
    expect(three[2]).toMatchObject({ title: "At least 1 more is waiting too long", count: 1 });
    expect(three[2]?.line).toBe("More orders are in the kitchen than are read here: each station's board shows its own.");
    expect(waitingNeeds({ at, orders: [], more: true })[0]?.title).toBe("More may be waiting too long");
    expect(fineText({ waiting: { at, orders: [], more: true } }, [], time)).toBeNull();
  });
  it("comes after a printer and before the rest, and is fine where nothing is late", () => {
    const now = Date.parse(at);
    const c: Checked = {
      printers: { printers: [printer(1, failing)], stations },
      waiting: { at, orders: [order("a")], more: false },
      stock: [stock(1, "Oat milk", 0, true)],
    };
    expect(needs(c, now, time).map((n) => n.kind)).toEqual(["printer", "table", "stock"]);
    expect(fineText({ waiting: { at, orders: [], more: false } }, [], time)).toBe("nothing is late in the kitchen");
  });
});

describe("rightNowText", () => {
  const order = (status: "open" | "paid", table: number, total: number) => ({ status, ...(table ? { table_id: table } : {}), total: inr(total) });
  it("counts the open orders, what they are worth and the tables they are on", () => {
    expect(rightNowText([order("open", 3, 120_000), order("open", 5, 80_000), order("open", 5, 20_000), order("paid", 2, 50_000)], "INR")).toBe(
      "Right now: 3 open orders worth ₹2,200.00 on 2 tables.",
    );
  });
  it("says how many are at tables where some are not, and none where none are", () => {
    expect(rightNowText([order("open", 3, 100), order("open", 0, 100)], "INR")).toBe("Right now: 2 open orders worth ₹2.00, 1 of them on 1 table.");
    expect(rightNowText([order("open", 0, 500)], "INR")).toBe("Right now: 1 open order worth ₹5.00, none at a table.");
    expect(rightNowText([order("paid", 3, 100)], "INR")).toBe("Right now: no open orders.");
  });
});

describe("updateNeed (ADR-659)", () => {
  const newer = { version: "0.2.0-beta.5", url: "https://github.com/mez-pos/mez/releases/tag/v0.2.0-beta.5" };

  it("says a newer mez is out, what this computer runs, and sends the owner to Settings", () => {
    expect(updateNeed({ version: "v0.2.0-beta.4", newer })).toEqual({
      key: "update",
      kind: "update",
      tone: "neutral",
      title: "mez v0.2.0-beta.5 is out",
      line: "This computer runs 0.2.0-beta.4. Settings links to what changed. Upgrade outside service hours, with the backup checked first.",
      href: "/settings",
    });
  });

  it("promises no link to what changed where Settings will show none", () => {
    const line = updateNeed({ version: "v0.2.0-beta.4", newer: { version: "0.2.0-beta.5" } })?.line;
    expect(line).toBe("This computer runs 0.2.0-beta.4. Upgrade outside service hours, with the backup checked first.");
  });

  it("says nothing where no newer release was named, which is not the same as up to date", () => {
    expect(updateNeed({ version: "v0.2.0-beta.4" })).toBeNull();
    expect(updateNeed(undefined)).toBeNull();
  });

  it("comes last among the problems, after the menu, and is never fine", () => {
    const c: Checked = { release: { version: "v0.2.0-beta.4", newer }, menu: [{ id: 1, name: "Chai", active: true, sold_out_until: "2099-01-01T00:00:00Z" }] };
    const found = needs(c, Date.parse("2026-11-26T06:00:00Z"), (iso) => iso);
    expect(found.map((n) => n.kind)).toEqual(["sold_out", "update"]);
    expect(fineText({ release: { version: "v0.2.0-beta.4" } }, [], (iso) => iso)).toBeNull();
  });
});

describe("backupNeed with a cause (ADR-660)", () => {
  it("says the cause in a sentence, and sends the owner to Settings for what to do", () => {
    expect(backupNeed({ status: { state: "failing", cause: "gone", last_synced_at: "2026-11-05T09:05:00Z" } }, null, time)?.line).toBe(
      `It last had everything at ${time("2026-11-05T09:05:00Z")}. Its folder is not there: is its drive plugged in? Settings says what to do.`,
    );
    expect(backupNeed({ status: { state: "failing", cause: "full" } }, null, time)?.line).toBe(
      "It has not had everything yet. Its drive is full. Settings says what to do.",
    );
  });

  it("says to see why in Settings where mez cannot name the cause, as before", () => {
    expect(backupNeed({ status: { state: "failing", cause: "other" } }, null, time)?.line).toBe("It has not had everything yet. See why in Settings.");
    expect(backupNeed({ status: { state: "failing" } }, null, time)?.line).toBe("It has not had everything yet. See why in Settings.");
  });
});

describe("restoreNeeds (ADR-690)", () => {
  const restore: RestoreResponse = {
    id: 4,
    restored_at: "2026-11-20T12:00:00Z",
    backup_written_at: "2026-11-20T11:59:00Z",
    invoices: { closed_series: "INV", closed_prefix: "SLC", last_no: "SLC/26-27/000060", lost_from: "SLC/26-27/000061", series: "INV2", prefix: "SL2" },
    credits: { closed_series: "CN", closed_prefix: "CN", last_no: "", lost_from: "CN/26-27/000001", series: "CN2", prefix: "CN2" },
    template_reset: false,
    template: "{prefix}/{fy:short}/{seq:06d}",
    open_again: "2027-03-31T18:30:00Z",
  };

  it("says a restore nobody has read, and opens Tax and numbering", () => {
    expect(restoreNeeds([restore], time)).toEqual([
      {
        key: "restore-4",
        kind: "restored",
        tone: "warning",
        title: "The venue was restored from its backup",
        line: "Restored at 12:00. Bills from SLC/26-27/000061 and credit notes from CN/26-27/000001 may exist on paper only: give them to your accountant. Tax and numbering says more.",
        href: "/settings/tax",
      },
    ]);
  });

  it("says nothing of one read", () => {
    expect(restoreNeeds([{ ...restore, read_at: "2026-11-20T12:10:00Z" }], time)).toEqual([]);
  });

  it("comes after the kitchen and before the backup", () => {
    const c: Checked = {
      restores: [restore],
      backup: { status: { state: "off" } },
      waiting: {
        at: "2026-11-20T12:30:00Z",
        more: false,
        orders: [{ id: "ord_1", number: 7, table: "3", since: "2026-11-20T12:00:00Z", late: ["Kitchen"], cooking: [], at_pass: [], held: 0 }],
      },
    };
    expect(needs(c, Date.parse("2026-11-20T12:30:00Z"), time).map((n) => n.kind)).toEqual(["table", "restored", "backup"]);
  });
});
