import { describe, expect, it } from "vitest";
import type { BackupRiskResponse } from "../../../shared/api-types";
import { closeBackupWords } from "./backup-close-logic";

const risk = (over: Partial<BackupRiskResponse>): BackupRiskResponse => ({ state: "off", days_at_risk: 0, invoices_at_risk: 0, ...over });

describe("closeBackupWords", () => {
  it("names a backup that is off, with the days and invoices it does not hold", () => {
    expect(closeBackupWords(risk({ days_at_risk: 6, invoices_at_risk: 126 }))).toEqual({
      title: "Nothing is backed up",
      line: "6 days of sales and their 126 invoices are on this computer alone. Tell the owner: a backup is set in the back office, under Settings.",
    });
  });

  it("says the days alone where no invoice is among them, and 1 day as one", () => {
    expect(closeBackupWords(risk({ days_at_risk: 1, invoices_at_risk: 0 }))?.line).toBe(
      "1 day of sales is on this computer alone. Tell the owner: a backup is set in the back office, under Settings.",
    );
    expect(closeBackupWords(risk({ state: "failing", days_at_risk: 3, invoices_at_risk: 0 }))?.line).toBe(
      "3 days of sales are not in it. Tell the owner: the back office says why.",
    );
    expect(closeBackupWords(risk({ days_at_risk: 1, invoices_at_risk: 1 }))?.line).toMatch(/^1 day of sales and their 1 invoice are on/);
  });

  it("names a backup that is failing, with what is not in it", () => {
    expect(closeBackupWords(risk({ state: "failing", days_at_risk: 2, invoices_at_risk: 31, last_whole_at: "2026-11-17T16:00:00Z" }))).toEqual({
      title: "The backup is not working",
      line: "2 days of sales and their 31 invoices are not in it. Tell the owner: the back office says why.",
    });
  });

  it("still asks for the owner where nothing was counted", () => {
    expect(closeBackupWords(risk({}))?.line).toBe(
      "The venue's sales are on this computer alone. Tell the owner: a backup is set in the back office, under Settings.",
    );
    expect(closeBackupWords(risk({ state: "failing" }))?.line).toBe("Tell the owner: the back office says why.");
  });

  it("says nothing of a backup that is well or starting, or of an answer not read", () => {
    expect(closeBackupWords(risk({ state: "ok" }))).toBeNull();
    expect(closeBackupWords(risk({ state: "starting", days_at_risk: 3 }))).toBeNull();
    expect(closeBackupWords(undefined)).toBeNull();
  });

  it("marks the thousands of a long count", () => {
    expect(closeBackupWords(risk({ days_at_risk: 1043, invoices_at_risk: 21212 }))?.line).toMatch(/^1,043 days of sales and their 21,212 invoices are/);
  });
});

describe("closeBackupWords with a cause (ADR-660)", () => {
  it("tells whoever closes to plug the drive back in where the folder is gone", () => {
    expect(closeBackupWords(risk({ state: "failing", cause: "gone", days_at_risk: 2, invoices_at_risk: 31 }))).toEqual({
      title: "The backup is not working",
      line: "2 days of sales and their 31 invoices are not in it. Its drive is not there: if it is a stick or a disk that was unplugged, plug it back in. Tell the owner either way.",
    });
    expect(closeBackupWords(risk({ state: "failing", cause: "gone" }))?.line).toBe(
      "Its drive is not there: if it is a stick or a disk that was unplugged, plug it back in. Tell the owner either way.",
    );
  });

  it("says a full drive and a destination not answering, and otherwise only to tell the owner", () => {
    expect(closeBackupWords(risk({ state: "failing", cause: "full" }))?.line).toBe("Its drive is full. Tell the owner.");
    expect(closeBackupWords(risk({ state: "failing", cause: "unreached" }))?.line).toMatch(/^Its destination is not answering/);
    for (const cause of ["denied", "key_refused", "bucket_gone", "lost", "photos", "quiet", "other"] as const) {
      expect(closeBackupWords(risk({ state: "failing", cause }))?.line, cause).toBe("Tell the owner: the back office says why.");
    }
  });

  it("says nothing of a cause for a backup that is off: there is none", () => {
    expect(closeBackupWords(risk({ state: "off", cause: "gone" }))?.line).toMatch(/Tell the owner: a backup is set in the back office/);
  });
});
