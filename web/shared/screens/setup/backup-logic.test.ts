import { describe, expect, it } from "vitest";
import { ApiError, type ApiClient } from "../../api";
import type { BackupPlace, BackupResponse } from "../../api-types";
import {
  backedUpLines,
  backUp,
  backupError,
  exampleFolder,
  folderProblem,
  heldWords,
  offerOf,
  onOwnDisk,
  ownDiskWarning,
  ownDiskWords,
  placeDetail,
  placeName,
  placesError,
  refusedForCertain,
  sizeWords,
  type BackupStage,
} from "./backup-logic";

const GB = 1024 ** 3;

const place = (over: Partial<BackupPlace> = {}): BackupPlace => ({
  root: "E:\\",
  name: "KINGSTON",
  kind: "removable",
  free_bytes: 14.2 * GB,
  total_bytes: 14.9 * GB,
  folder: "E:\\mez-backup",
  same_disk: false,
  holds_backup: false,
  ...over,
});

const stick = place();
const dataDisk = place({ root: "D:\\", name: "Data", kind: "disk", folder: "D:\\mez-backup", same_disk: true });
const system = place({ root: "C:\\", name: "", kind: "disk", folder: "C:\\mez-backup", same_disk: true });

const response = (over: Partial<BackupResponse> = {}): BackupResponse => ({
  kind: "folder",
  folder: "E:\\mez-backup",
  s3: { bucket: "", path: "", region: "", endpoint: "", access_key_id: "", secret_set: false },
  status: { state: "ok" },
  restart_needed: false,
  ...over,
});

/** A server that answers the backup's two calls, records them, and fails those it is told to. */
function server(fail: Record<string, unknown> = {}, saved: BackupResponse = response()) {
  const calls: string[] = [];
  const handle = async (method: string, path: string, body?: unknown): Promise<unknown> => {
    const call = `${method} ${path}`;
    calls.push(body === undefined ? call : `${call} ${JSON.stringify(body)}`);
    if (call in fail) throw fail[call];
    return saved;
  };
  const api: ApiClient = {
    get: <T>(path: string) => handle("GET", path) as Promise<T>,
    post: <T>(path: string, body?: unknown) => handle("POST", path, body) as Promise<T>,
    put: <T>(path: string, body?: unknown) => handle("PUT", path, body) as Promise<T>,
    del: <T>(path: string) => handle("DELETE", path) as Promise<T>,
  };
  return { api, calls };
}

describe("offerOf", () => {
  it("offers what is not on the data's own disk, in the server's order, and says the rest apart", () => {
    const share = place({ root: "\\\\nas\\backups", name: "", kind: "network", folder: "\\\\nas\\backups\\mez-backup" });
    const offer = offerOf([stick, share, dataDisk, system]);
    expect(offer.choices).toEqual([stick, share]);
    expect(offer.ownDisk).toEqual([dataDisk, system]);
  });
});

describe("placeName", () => {
  it.each([
    ["Windows' label with its letter", stick, "KINGSTON (E:)"],
    ["the letter alone where there is no label", system, "C:"],
    ["a share as it is written", place({ root: "\\\\nas\\backups", name: "" }), "\\\\nas\\backups"],
    ["the mount's name on Linux, which ends its path", place({ root: "/media/joel/KINGSTON", name: "KINGSTON" }), "KINGSTON"],
    ["a label with spaces round it, trimmed", place({ name: "  BACKUP " }), "BACKUP (E:)"],
  ])("is %s", (_, p, want) => {
    expect(placeName(p)).toBe(want);
  });
});

describe("sizeWords", () => {
  it.each([
    [512 * 1024, "512 KB"],
    [820 * 1024 ** 2, "820 MB"],
    [14.2 * GB, "14.2 GB"],
    [16 * GB, "16 GB"],
    [465.8 * GB, "466 GB"],
    [1.8 * 1024 * GB, "1.8 TB"],
    [5000 * 1024 * GB, "5000 TB"],
    // A number that would show as 1,024 is a step up.
    [1023.6 * 1024, "1.0 MB"],
    [1023.96 * GB, "1.0 TB"],
    [1023.4 * GB, "1023 GB"],
  ])("says %d bytes as %s", (bytes, want) => {
    expect(sizeWords(bytes)).toBe(want);
  });
});

describe("placeDetail", () => {
  it("says what it is, its room and the folder", () => {
    expect(placeDetail(stick)).toBe("USB stick or card · 14.2 GB free of 14.9 GB · E:\\mez-backup");
  });
  it("leaves out room a drive did not say, rather than call it full", () => {
    expect(placeDetail(place({ kind: "network", free_bytes: 0, total_bytes: 0 }))).toBe("Network drive · E:\\mez-backup");
  });
  it("says a disk is another disk", () => {
    expect(placeDetail(place({ kind: "disk", free_bytes: 100 * GB, total_bytes: 931.5 * GB }))).toBe("Another disk · 100 GB free of 932 GB · E:\\mez-backup");
  });
});

describe("heldWords", () => {
  it("says a folder holding a backup keeps it, and has nothing to say of one that does not", () => {
    expect(heldWords(place({ holds_backup: true }))).toMatch(/already\. That one stays, and this venue's goes beside it\.$/);
    expect(heldWords(stick)).toBeNull();
  });
});

describe("ownDiskWords", () => {
  it.each([
    ["none", [], null],
    ["one", [dataDisk], "Not offered: Data (D:) is on the same disk as mez's data, so a backup there would go with it if the disk failed."],
    ["two", [dataDisk, system], "Not offered: Data (D:) and C: are on the same disk as mez's data, so a backup there would go with it if the disk failed."],
    [
      "three",
      [dataDisk, system, place({ root: "F:\\", name: "", same_disk: true })],
      "Not offered: Data (D:), C: and F: are on the same disk as mez's data, so a backup there would go with it if the disk failed.",
    ],
  ])("names %s", (_, own, want) => {
    expect(ownDiskWords(own)).toBe(want);
  });
});

describe("folderProblem", () => {
  it.each([
    ["", "Type the folder to back up to."],
    ["   ", "Type the folder to back up to."],
    ["mez-backup", "Write the folder in full, starting from the drive or the share: E:\\mez-backup, not mez-backup."],
    ["E:mez", "Write the folder in full, starting from the drive or the share: E:\\mez-backup, not mez-backup."],
    ["E:\\mez-backup", null],
    ["e:/mez-backup", null],
    ["\\\\nas\\backups\\cafe", null],
    ["/media/usb/mez-backup", null],
    [" E:\\mez-backup ", null],
  ])("%j: %s", (typed, want) => {
    expect(folderProblem(typed)).toBe(want);
  });
});

describe("onOwnDisk", () => {
  const places = [stick, dataDisk, system];
  it.each([
    ["a folder on a drive on the data's disk", "D:\\backups\\mez", dataDisk],
    ["in either case and with either slash", "d:/Backups", dataDisk],
    ["the drive's top itself", "C:\\", system],
    ["a folder on the stick", "E:\\mez-backup", null],
    ["a drive not listed", "G:\\mez-backup", null],
    ["a share", "\\\\nas\\backups", null],
  ])("finds %s", (_, typed, want) => {
    expect(onOwnDisk(typed, places)).toBe(want);
  });
  it("does not take one path for another that only begins with it", () => {
    const own = place({ root: "/mnt/data", name: "data", same_disk: true });
    expect(onOwnDisk("/mnt/database/x", [own])).toBeNull();
    expect(onOwnDisk("/mnt/data/x", [own])).toBe(own);
  });
  it("keeps Linux's case, where two names that differ in it are two folders", () => {
    const own = place({ root: "/mnt/Data", name: "Data", same_disk: true });
    expect(onOwnDisk("/mnt/data/x", [own])).toBeNull();
  });
  it("takes the place mounted deepest over the folder, as the system finds a path's drive", () => {
    const own = place({ root: "/srv", name: "srv", same_disk: true });
    const inside = place({ root: "/srv/backup", name: "backup", kind: "disk", same_disk: false });
    expect(onOwnDisk("/srv/backup/mez", [own, inside])).toBeNull();
    expect(onOwnDisk("/srv/backup/mez", [inside, own])).toBeNull();
    expect(onOwnDisk("/srv/other", [inside, own])).toBe(own);
    const stickInside = place({ root: "D:\\sticks\\usb", name: "", same_disk: false });
    expect(onOwnDisk("d:\\sticks\\USB\\mez", [dataDisk, stickInside])).toBeNull();
  });
  it("counts the top of the filesystem as a place like any other, under whatever is mounted deeper", () => {
    const top = place({ root: "/", name: "", same_disk: true });
    const usb = place({ root: "/media/usb", name: "usb", same_disk: false });
    expect(onOwnDisk("/home/pos/backup", [top, usb])).toBe(top);
    expect(onOwnDisk("/media/usb/x", [top, usb])).toBeNull();
  });
  it("compares a share written with forward slashes as Windows does, without case", () => {
    const share = place({ root: "\\\\NAS\\Backups", name: "", kind: "network", same_disk: true });
    expect(onOwnDisk("//nas/backups/mez", [share])).toBe(share);
  });
  it("warns in the place's name", () => {
    expect(ownDiskWarning(dataDisk)).toBe(
      "Data (D:) is on the same disk as mez's data: a backup there goes with it if the disk fails. A USB stick or another disk is safer.",
    );
  });
});

describe("exampleFolder", () => {
  it("writes the example as this computer writes a folder", () => {
    expect(exampleFolder([stick])).toBe("E:\\mez-backup");
    expect(exampleFolder([])).toBe("E:\\mez-backup");
    expect(exampleFolder([place({ root: "/media/joel/KINGSTON" })])).toBe("/media/usb/mez-backup");
  });
});

describe("backUp", () => {
  const stages = () => {
    const seen: BackupStage[] = [];
    return { seen, on: (s: BackupStage) => seen.push(s) };
  };

  it("keeps the folder, then copies to it", async () => {
    const { api, calls } = server();
    const s = stages();
    await expect(backUp(api, "E:\\mez-backup", null, s.on)).resolves.toEqual({ kind: "copied", folder: "E:\\mez-backup" });
    expect(calls).toEqual([
      'PUT /api/v1/settings/backup {"kind":"folder","folder":"E:\\\\mez-backup","s3":{"bucket":"","path":"","region":"","endpoint":"","access_key_id":"","secret_access_key":""}}',
      "POST /api/v1/settings/backup/now",
    ]);
    expect(s.seen).toEqual(["trying", "copying"]);
  });

  it("only copies again to a folder this step kept already", async () => {
    const { api, calls } = server();
    const s = stages();
    await backUp(api, "E:\\mez-backup", "E:\\mez-backup", s.on);
    expect(calls).toEqual(["POST /api/v1/settings/backup/now"]);
    expect(s.seen).toEqual(["copying"]);
  });

  it("keeps a new folder where an earlier one was kept", async () => {
    const { api, calls } = server();
    await backUp(api, "F:\\mez-backup", "E:\\mez-backup", () => {});
    expect(calls[0]).toMatch(/^PUT /);
  });

  it("asks for no copy where the copying starts at the next start", async () => {
    const { api, calls } = server({}, response({ restart_needed: true }));
    await expect(backUp(api, "E:\\mez-backup", null, () => {})).resolves.toEqual({ kind: "later", folder: "E:\\mez-backup" });
    expect(calls).toHaveLength(1);
  });

  it("says a first copy that did not go in the reason it was given, with the folder kept", async () => {
    const { api } = server({ "POST /api/v1/settings/backup/now": new ApiError("backup_failed", "backup: backing up now: disk full", 502) });
    await expect(backUp(api, "E:\\mez-backup", null, () => {})).resolves.toEqual({
      kind: "not_copied",
      folder: "E:\\mez-backup",
      why: "The reason it was given: disk full.",
    });
  });

  // Once the folder is kept, nothing the copy does is thrown: the step must not lose that it is kept.
  it.each([
    ["not answered in time, as maybe still going", new ApiError("timeout", "timed out"), "mez did not answer in time, and the copy may still be going."],
    ["with mez not reached", new ApiError("network", "failed to fetch"), "mez did not answer. Check that it is still running on this computer."],
    ["refused inside the server", new ApiError("internal", "boom", 500), "The server refused: boom."],
    ["failing as nothing from the server", new Error("x"), "Something went wrong."],
  ])("says a copy %s, with the folder kept", async (_, err, why) => {
    const { api } = server({ "POST /api/v1/settings/backup/now": err });
    await expect(backUp(api, "E:\\mez-backup", null, () => {})).resolves.toEqual({ kind: "not_copied", folder: "E:\\mez-backup", why });
  });

  it("throws a folder refused, having asked for no copy", async () => {
    const refused = new ApiError("backup_unusable", "open E:\\mez-backup\\mez-backup.txt: Access is denied.", 422);
    const { api, calls } = server({ "PUT /api/v1/settings/backup": refused });
    await expect(backUp(api, "E:\\mez-backup", null, () => {})).rejects.toBe(refused);
    expect(calls).toHaveLength(1);
  });

  it("throws a save not answered, having asked for no copy", async () => {
    const lost = new ApiError("timeout", "timed out");
    const { api, calls } = server({ "PUT /api/v1/settings/backup": lost });
    await expect(backUp(api, "E:\\mez-backup", null, () => {})).rejects.toBe(lost);
    expect(calls).toHaveLength(1);
  });
});

describe("refusedForCertain", () => {
  it.each([
    ["a folder that could not be written to", new ApiError("backup_unusable", "x", 422), true],
    ["a folder refused by the server's check", new ApiError("invalid_setting", "x", 422, "folder"), true],
    ["a person who may not", new ApiError("forbidden", "x", 403), true],
    ["no answer in time, which may have gone through", new ApiError("timeout", "t"), false],
    ["mez not reached", new ApiError("network", "n"), false],
    ["a failure inside the server, anywhere along the way", new ApiError("internal", "x", 500), false],
    ["what is not the server's", new Error("x"), false],
  ])("is %s: %s", (_, err, want) => {
    expect(refusedForCertain(err)).toBe(want);
  });
});

describe("backupError", () => {
  const host = "localhost:7777";
  it.each([
    [
      "a folder that could not be written to, the folder's, in its reason",
      new ApiError("backup_unusable", "the backup destination cannot be written to: mkdir E:\\x: Access is denied", 422),
      {
        message:
          "mez could not write there, so it was not kept. The reason it was given: the backup destination cannot be written to: mkdir E:\\x: Access is denied.",
        folder: true,
      },
    ],
    [
      "a folder refused by the server's own check, under the field",
      new ApiError("invalid_setting", "the folder D:\\mez\\b is inside the data directory, and would be lost with it", 422, "folder"),
      { message: "the folder D:\\mez\\b is inside the data directory, and would be lost with it", folder: true },
    ],
    ["another setting refused, not the folder's", new ApiError("invalid_setting", "No.", 422, "kind"), { message: "No.", folder: false }],
    [
      "mez not reached",
      new ApiError("network", "failed"),
      { message: "mez did not answer at localhost:7777. Check that it is still running on this computer, then try again.", folder: false },
    ],
    [
      "no answer in time, as safe to try again",
      new ApiError("timeout", "t"),
      { message: expect.stringMatching(/^mez did not answer in time\. Try again/), folder: false },
    ],
    [
      "a person who may not",
      new ApiError("forbidden", "no", 403),
      { message: expect.stringMatching(/^You are not allowed to set the backup\./), folder: false },
    ],
    ["a mez with no backup", new ApiError("backup_unavailable", "none", 404), { message: "This mez has no backup to set. Skip this step.", folder: false }],
    ["anything else, in the server's words", new ApiError("internal", "boom", 500), { message: "The server refused: boom", folder: false }],
    ["what is not the server's", new Error("x"), { message: "Something went wrong. Try again.", folder: false }],
  ])("says %s", (_, err, want) => {
    expect(backupError(err, host)).toEqual(want);
  });

  it("says the places could not be listed, and that a folder can still be typed", () => {
    expect(placesError(new ApiError("internal", "boom", 500), host)).toBe("The server refused: boom A folder can still be typed below.");
    expect(placesError(new ApiError("timeout", "t"), host)).toBe(
      "mez did not answer at localhost:7777. Check that it is still running on this computer, then try again.",
    );
  });
});

describe("backedUpLines", () => {
  it("tells a stick's owner to leave it in", () => {
    expect(backedUpLines({ kind: "copied", folder: "E:\\mez-backup" }, stick)).toEqual([
      "The venue is copied to E:\\mez-backup, and each change is copied there as it is made.",
      "Leave the stick in. While it is out nothing is copied, and the back office says so.",
      "To change where it goes, the back office has it under Settings, Backup.",
    ]);
  });
  it("tells a network drive's owner what happens while it is away", () => {
    expect(backedUpLines({ kind: "copied", folder: "\\\\nas\\b" }, place({ kind: "network" }))[1]).toMatch(/^While that drive cannot be reached/);
  });
  it("says nothing of a stick for a folder typed", () => {
    expect(backedUpLines({ kind: "copied", folder: "G:\\b" }, null)).toHaveLength(2);
  });
  it("says a copy that did not go, and that it is kept and tried", () => {
    expect(backedUpLines({ kind: "not_copied", folder: "E:\\b", why: "The reason it was given: disk full." }, stick)).toEqual([
      "E:\\b is kept, but the first copy did not go. The reason it was given: disk full.",
      "mez keeps trying while it runs, and the back office says how it is doing.",
    ]);
  });
  it("says a copy that waits for the next start", () => {
    expect(backedUpLines({ kind: "later", folder: "E:\\b" }, stick)).toEqual(["Kept. mez starts copying to E:\\b the next time it starts."]);
  });
});
