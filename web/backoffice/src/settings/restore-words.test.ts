import { describe, expect, it } from "vitest";
import type { RestoreResponse } from "../../../shared/api-types";
import { paperText, restoreNeedLine, restoreNotice, unreadRestores } from "./restore-words";

const restore: RestoreResponse = {
  id: 1,
  restored_at: "2026-11-20T12:00:00Z",
  backup_written_at: "2026-11-20T11:59:00Z",
  invoices: { closed_series: "INV", closed_prefix: "SLC", last_no: "SLC/26-27/000060", lost_from: "SLC/26-27/000061", series: "INV2", prefix: "SL2" },
  credits: { closed_series: "CN", closed_prefix: "CN", last_no: "CN/26-27/000003", lost_from: "CN/26-27/000004", series: "CN2", prefix: "CN2" },
  template_reset: false,
  template: "{prefix}/{fy:short}/{seq:06d}",
  open_again: "2027-03-31T18:30:00Z",
};

const date = (iso: string) => ({ "2027-03-31T18:30:00Z": "1 Apr 2027" })[iso] ?? iso;

const when = (iso: string) => ({ "2026-11-20T12:00:00Z": "20 Nov 2026, 5:30 PM", "2026-11-20T11:59:00Z": "20 Nov 2026, 5:29 PM" })[iso] ?? iso;

describe("what may be on paper", () => {
  it("says where the lost numbers begin", () => {
    expect(paperText(restore)).toBe("Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004");
  });
  it("says the old year's last too, in a financial year begun since the backup's last number", () => {
    const begun = {
      ...restore,
      invoices: { ...restore.invoices, lost_from: "SLC/27-28/000001", lost_earlier: "SLC/26-27/000060" },
      credits: { ...restore.credits, lost_from: "CN/27-28/000001" },
    };
    expect(paperText(begun)).toBe("Bills from SLC/27-28/000001 (and after SLC/26-27/000060) and credit notes from CN/27-28/000001");
  });
  it("says what it can where the server did not say where they begin", () => {
    const { lost_from: _a, ...inv } = restore.invoices;
    const { lost_from: _b, ...credit } = restore.credits;
    expect(paperText({ invoices: inv, credits: credit })).toBe("Bills after SLC/26-27/000060 and credit notes after CN/26-27/000003");
    expect(paperText({ invoices: { ...inv, last_no: "" }, credits: { ...credit, last_no: "" } })).toBe("Any bill under SLC and any credit note under CN");
  });
});

describe("the restores not yet read", () => {
  it("leaves out those read, in the server's order", () => {
    const read = { ...restore, id: 2, read_at: "2026-11-20T12:05:00Z" };
    const other = { ...restore, id: 3 };
    expect(unreadRestores([other, read, restore]).map((r) => r.id)).toEqual([3, 1]);
    expect(unreadRestores(undefined)).toEqual([]);
  });
});

describe("the notice", () => {
  it("says when, what is not in mez, whose the paper is, and the numbers now", () => {
    expect(restoreNotice(restore, when, date)).toEqual({
      title: "Restored from the backup on 20 Nov 2026, 5:30 PM",
      lines: [
        "The backup was last written at 20 Nov 2026, 5:29 PM: anything sold after that is not in mez. Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004 may exist on paper only. They keep their numbers, and are in no report or tax file here: give the paper copies to your accountant.",
        "So that no number is issued twice, the restore started new series: invoices under SL2 and credit notes under CN2. You can change these prefixes below, best before the first sale, but not back to SLC or CN before 1 Apr 2027: their next numbers may be on paper.",
      ],
    });
  });
  it("says so where the backup's time is not known", () => {
    const { backup_written_at: _, ...unknown } = restore;
    expect(restoreNotice(unknown, when, date).lines[0]).toMatch(/^Anything sold after the backup was last written is not in mez\. Bills from/);
  });
  it("names the format where the restore reset it", () => {
    expect(restoreNotice({ ...restore, template_reset: true }, when, date).lines[2]).toBe(
      "The restore set the number format to {prefix}/{fy:short}/{seq:06d}: the one before could not tell new numbers from those on paper.",
    );
  });
  it("names one prefix once where both series printed it", () => {
    const one = { ...restore, credits: { ...restore.credits, closed_prefix: "SLC" } };
    expect(restoreNotice(one, when, date).lines[1]).toContain("not back to SLC before 1 Apr 2027");
  });
});

describe("the dashboard's row", () => {
  it("says what may be on paper, whose it is, and where the rest is", () => {
    expect(restoreNeedLine(restore)).toBe(
      "Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004 may exist on paper only: give them to your accountant. Tax and numbering says more.",
    );
  });
});
