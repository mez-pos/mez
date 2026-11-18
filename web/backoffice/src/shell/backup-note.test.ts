import { describe, expect, it } from "vitest";
import type { BackupResponse } from "../../../shared/api-types";
import { backupNote } from "./backup-note";

const at = (h: number, m: number) => `${h}:${String(m).padStart(2, "0")}`;
const when = (d: Date) => at(d.getUTCHours(), d.getUTCMinutes());

const backup = (over: Partial<BackupResponse> & { status: BackupResponse["status"] }): BackupResponse => ({
  kind: "folder",
  folder: "D:\\mez-backups",
  s3: { bucket: "", path: "", region: "", endpoint: "", access_key_id: "", secret_set: false },
  restart_needed: false,
  ...over,
});

describe("the backup at the sidebar's foot (Task 17a)", () => {
  it("says when it last had everything, and where it goes", () => {
    expect(backupNote(backup({ status: { state: "ok", last_synced_at: "2026-11-05T16:26:00Z" } }), null, when)).toEqual({
      tone: "success",
      title: "Backed up at 16:26",
      line: "To D:\\mez-backups",
    });
    const s3 = backup({
      kind: "s3",
      s3: { bucket: "cafe-copies", path: "", region: "", endpoint: "", access_key_id: "", secret_set: true },
      status: { state: "starting" },
    });
    expect(backupNote(s3, null, when)).toEqual({ tone: "info", title: "Starting the backup", line: "To S3, cafe-copies" });
  });

  it("raises a venue with no backup, and one failing, each in words", () => {
    expect(backupNote(backup({ kind: "", status: { state: "off" } }), null, when)).toMatchObject({ tone: "warning", title: "Not backed up" });
    const failing = backupNote(backup({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z", error: "disk full" } }), null, when);
    expect(failing).toEqual({ tone: "danger", title: "Not backing up", line: "Last had everything at 9:05" });
    expect(backupNote(backup({ status: { state: "failing" } }), null, when).line).toBe("See why in Settings");
  });

  it("says under it what no backup holds, where that was counted (ADR-560)", () => {
    const lost = { days: 4, invoices: 212, since: null };
    expect(backupNote(backup({ kind: "", status: { state: "off" } }), lost, when)).toEqual({
      tone: "warning",
      title: "Not backed up",
      line: "4 days at risk",
    });
    const failing = backupNote(backup({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }), { days: 1, invoices: 0, since: null }, when);
    expect(failing).toEqual({ tone: "danger", title: "Not backing up", line: "1 day at risk" });
    // Well, it says where the copies go, whatever was counted before.
    expect(backupNote(backup({ status: { state: "ok", last_synced_at: "2026-11-05T16:26:00Z" } }), lost, when).line).toBe("To D:\\mez-backups");
  });

  it("says a count only of a backup off or failing, and says nothing of a count where there is none", () => {
    const lost = { days: 4, invoices: 212, since: null };
    expect(backupNote(backup({ status: { state: "starting" } }), lost, when)).toEqual({
      tone: "info",
      title: "Starting the backup",
      line: "To D:\\mez-backups",
    });
    expect(backupNote(backup({ kind: "", status: { state: "off" } }), null, when).line).toBe("Set it up in Settings");
    // Failing with a count, the days take the line's room from when it last had everything: the dashboard says that.
    expect(backupNote(backup({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z" } }), lost, when).line).toBe("4 days at risk");
  });

  it("says a state it does not know as it came", () => {
    const odd = backupNote(backup({ status: { state: "paused" as BackupResponse["status"]["state"] } }), null, when);
    expect(odd).toMatchObject({ tone: "warning", title: "Backup: paused" });
  });
});
