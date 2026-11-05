import { describe, expect, it } from "vitest";
import type { PrinterResponse, StockItem } from "../../../shared/api-types";
import { backupNeed, fineText, namesText, needs, printerNeeds, rightNowText, soldOutNeed, stockNeed, whenText, type Checked } from "./needs-logic";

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
  return { id, name, unit: "g", low_level: 1000, active: true, on_hand: onHand, count_at_close: false, low, cost: inr(0), ...over };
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
    expect(backupNeed({ status: { state: "off" } }, time)).toMatchObject({ tone: "warning", title: "Nothing is being backed up", href: "/settings/backup" });
    expect(backupNeed({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }, time)).toMatchObject({
      tone: "danger",
      title: "The backup is failing",
      line: "It last had everything at 9:05. See why in Settings.",
    });
    expect(backupNeed({ status: { state: "failing" } }, time)?.line).toBe("It has not had everything yet. See why in Settings.");
    expect(backupNeed({ status: { state: "ok", last_synced_at: "2026-11-05T09:05:00Z" } }, time)).toBeNull();
    expect(backupNeed(undefined, time)).toBeNull();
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
