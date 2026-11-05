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
    expect(backupNote(backup({ status: { state: "ok", last_synced_at: "2026-11-05T16:26:00Z" } }), when)).toEqual({
      tone: "success",
      title: "Backed up at 16:26",
      line: "To D:\\mez-backups",
    });
    const s3 = backup({
      kind: "s3",
      s3: { bucket: "cafe-copies", path: "", region: "", endpoint: "", access_key_id: "", secret_set: true },
      status: { state: "starting" },
    });
    expect(backupNote(s3, when)).toEqual({ tone: "info", title: "Starting the backup", line: "To S3, cafe-copies" });
  });

  it("raises a venue with no backup, and one failing, each in words", () => {
    expect(backupNote(backup({ kind: "", status: { state: "off" } }), when)).toMatchObject({ tone: "warning", title: "Not backed up" });
    const failing = backupNote(backup({ status: { state: "failing", last_synced_at: "2026-11-05T09:05:00Z", error: "disk full" } }), when);
    expect(failing).toEqual({ tone: "danger", title: "Not backing up", line: "Last had everything at 9:05" });
    expect(backupNote(backup({ status: { state: "failing" } }), when).line).toBe("See why in Settings");
  });

  it("says a state it does not know as it came", () => {
    const odd = backupNote(backup({ status: { state: "paused" as BackupResponse["status"]["state"] } }), when);
    expect(odd).toMatchObject({ tone: "warning", title: "Backup: paused" });
  });
});
