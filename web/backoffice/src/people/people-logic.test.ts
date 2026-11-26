import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { Permission, Person, Role } from "../../../shared/api-types";
import { weakPinMessage } from "../../../shared/pin-rule";
import {
  appliesText,
  cloudEditNote,
  deactivateWords,
  sinceText,
  staffActions,
  chosenRole,
  lockedNote,
  mayGive,
  mayUnlock,
  minPinLength,
  pinFieldHint,
  pinHint,
  reachOf,
  roleChangePinHint,
  staffStateOf,
  timedLockMinutes,
  unlockWords,
  peopleSummary,
  roleChanged,
  staffRows,
  newStaffForm,
  permissionGroups,
  permissionWords,
  pinProblem,
  problemOf,
  roleFormFrom,
  staffFormFrom,
  staffInUseWords,
  staffNameInUse,
  toggled,
  toPersonInput,
  toRoleInput,
} from "./people-logic";

const manager: Permission[] = ["order.open", "payment.take", "line.void", "staff.manage", "reports.view"];
const roles: Role[] = [
  { id: 1, name: "owner", permissions: Object.keys(permissionWords) as Permission[], people: 1 },
  { id: 2, name: "manager", permissions: manager, people: 1 },
  { id: 3, name: "cashier", permissions: ["order.open", "payment.take"], people: 2 },
  { id: 4, name: "kitchen", permissions: ["kitchen.view"], people: 0 },
];

describe("the permission words", () => {
  it("put every permission in exactly one group", () => {
    const grouped = permissionGroups.flatMap((g) => g.permissions);
    expect(new Set(grouped).size).toBe(grouped.length);
    expect([...grouped].sort()).toEqual(Object.keys(permissionWords).sort());
  });
});

describe("mayGive", () => {
  it("allows only what is held", () => {
    expect(mayGive(manager, ["order.open"])).toBe(true);
    expect(mayGive(manager, manager)).toBe(true);
    expect(mayGive(manager, ["order.open", "settings.edit"])).toBe(false);
    expect(mayGive(manager, [])).toBe(true);
  });
});

describe("pinProblem", () => {
  it("wants 4 to 8 digits, typed the same twice", () => {
    expect(pinProblem("1357", "1357")).toBeNull();
    expect(pinProblem("13572468", "13572468")).toBeNull();
    expect(pinProblem("123", "123")).toMatchObject({ field: "pin" });
    expect(pinProblem("123456789", "123456789")).toMatchObject({ field: "pin" });
    expect(pinProblem("12a4", "12a4")).toMatchObject({ field: "pin" });
    expect(pinProblem("1357", "1375")).toMatchObject({ field: "again" });
  });

  it("refuses one digit repeated or a run, in the server's words (EB-10)", () => {
    for (const pin of ["0000", "1234", "9876", "12345678", "7890"]) {
      expect(pinProblem(pin, pin)).toEqual({ field: "pin", message: weakPinMessage });
    }
    expect(pinProblem("987654", "987654", 6)).toEqual({ field: "pin", message: weakPinMessage });
    // Too short for the role is said first: the longer PIN is the one asked for.
    expect(pinProblem("1234", "1234", 6)).toMatchObject({ field: "pin", message: expect.stringContaining("6 to 8 digits") });
    // A weak PIN is the PIN's problem, before whether it was typed twice the same.
    expect(pinProblem("1111", "2222")).toEqual({ field: "pin", message: weakPinMessage });
  });
});

describe("the staff form", () => {
  it("starts a new person with no role: it is chosen, never assumed (BO-13)", () => {
    expect(newStaffForm()).toEqual({ name: "", roleId: 0, pin: "", again: "" });
    expect(toPersonInput({ ...newStaffForm(), name: "Kiran", pin: "1357", again: "1357" }, true)).toEqual({
      problems: [{ field: "role_id", message: "Choose their role." }],
    });
  });
  it("sends a PIN only when adding", () => {
    const form = { ...newStaffForm(), roleId: 3, name: " Kiran ", pin: "1357", again: "1357" };
    expect(toPersonInput(form, true)).toEqual({ input: { name: "Kiran", role_id: 3, pin: "1357" } });
    expect(toPersonInput(form, false)).toEqual({ input: { name: "Kiran", role_id: 3 } });
    expect(toPersonInput({ ...form, again: "" }, true)).toMatchObject({ problems: [{ field: "again" }] });
  });
  it("flags every field an empty Add a person leaves out, not the role alone (BO-25)", () => {
    expect(toPersonInput(newStaffForm(), true)).toEqual({
      problems: [
        { field: "name", message: "Give a name." },
        { field: "role_id", message: "Choose their role." },
        { field: "pin", message: "A PIN is 4 to 8 digits." },
      ],
    });
    // Editing asks for no PIN; a name of spaces is no name.
    expect(toPersonInput({ ...newStaffForm(), name: "   ", roleId: 3 }, false)).toEqual({ problems: [{ field: "name", message: "Give a name." }] });
  });
  it("reads a person in", () => {
    expect(
      staffFormFrom({
        id: "stf_1",
        name: "Asha",
        role_id: 3,
        role_name: "cashier",
        active: true,
        since: "x",
        locked_at: null,
        locked_until: null,
        cloud: false,
      }),
    ).toEqual({
      name: "Asha",
      roleId: 3,
      pin: "",
      again: "",
    });
  });
});

describe("the role form", () => {
  it("keeps permissions in the canonical order however they are ticked", () => {
    let form = roleFormFrom(null);
    form = toggled(form, "reports.view", true);
    form = toggled(form, "order.open", true);
    form = toggled(form, "reports.view", true);
    expect(form.permissions).toEqual(["order.open", "reports.view"]);
    form = toggled(form, "order.open", false);
    expect(toRoleInput({ ...form, name: " Barista " })).toEqual({ name: "Barista", permissions: ["reports.view"] });
  });
  it("shows a role's name as its pill says it, and sends it as it is kept (BO-24)", () => {
    const cashier: Role = { id: 4, name: "cashier", permissions: ["order.open"], people: 2 };
    const form = roleFormFrom(cashier);
    expect(form.name).toBe("Cashier");
    expect(roleChanged(cashier, form)).toBe(false);
    expect(roleChanged(cashier, { ...form, name: "cashier" })).toBe(false);
    expect(roleChanged(cashier, { ...form, name: "Head cashier" })).toBe(true);
    expect(toRoleInput(toggled(form, "payment.take", true), cashier)).toEqual({ name: "cashier", permissions: ["order.open", "payment.take"] });
    expect(toRoleInput({ ...form, name: " Head cashier " }, cashier)).toEqual({ name: "Head cashier", permissions: ["order.open"] });
    expect(toRoleInput({ ...form, name: "Cashier" })).toEqual({ name: "Cashier", permissions: ["order.open"] });
  });
  it("reads a role in without sharing its list", () => {
    const form = roleFormFrom(roles[2]!);
    form.permissions.push("line.void");
    expect(roles[2]!.permissions).toEqual(["order.open", "payment.take"]);
  });
});

describe("problemOf", () => {
  it("keeps the server's words and field", () => {
    expect(problemOf(new ApiError("role_name_taken", "Taken.", 409, "name"))).toEqual({ field: "name", message: "Taken." });
    expect(problemOf(new ApiError("beyond_your_permissions", "Beyond.", 403))).toEqual({ field: null, message: "Beyond." });
    expect(problemOf(new ApiError("forbidden", "x", 403, "staff.manage")).message).toMatch(/manage staff/);
    expect(problemOf(new Error("boom")).message).toBe("Something went wrong. Try again.");
  });
});

describe("a name in use (EB-4, ADR-607)", () => {
  const person = (id: string, name: string, active = true): Person => ({
    id,
    name,
    role_id: 3,
    role_name: "cashier",
    active,
    since: "2026-09-01T00:00:00Z",
    locked_at: null,
    locked_until: null,
    cloud: false,
  });
  const staff = [person("stf_a", "Kabir Khan"), person("stf_b", "Asha"), person("stf_c", "Old Sam", false)];
  const words = "There is already someone called Kabir Khan. On the sign-in screen and in the reports the two would read the same.";

  it("says so in the server's words, whatever the case and spaces", () => {
    expect(staffInUseWords("Kabir Khan")).toBe(words);
    expect(staffNameInUse(staff, null, "  kabir   KHAN ")).toBe(words);
    expect(staffNameInUse(staff, null, "Kabir")).toBeNull();
  });
  it("frees a deactivated person's name, and asks nothing of one saved under their own", () => {
    expect(staffNameInUse(staff, null, "old sam")).toBeNull();
    expect(staffNameInUse(staff, "stf_a", "Kabir Khan")).toBeNull();
    expect(staffNameInUse(staff, "stf_b", "kabir khan")).toBe(words);
  });
  it("refuses a name in use until the owner keeps both, and sends the yes only then", () => {
    const form = { ...newStaffForm(), roleId: 3, name: "Kabir Khan", pin: "1357", again: "1357" };
    expect(toPersonInput(form, true, roles, { inUse: words, kept: false })).toEqual({ problems: [{ field: "name", message: words }] });
    expect(toPersonInput(form, true, roles, { inUse: words, kept: true })).toEqual({
      input: { name: "Kabir Khan", role_id: 3, same_name: true, pin: "1357" },
    });
    // A yes once the clash has gone is not sent.
    expect(toPersonInput(form, false, roles, { inUse: null, kept: true })).toEqual({ input: { name: "Kabir Khan", role_id: 3 } });
    // An empty name is told it has none, not that it is in use.
    expect(toPersonInput({ ...form, name: " " }, false, roles, { inUse: words, kept: false })).toEqual({
      problems: [{ field: "name", message: "Give a name." }],
    });
  });
});

describe("the staff and roles screen", () => {
  const person = (id: string, name: string, role_id: number, active = true): Person => ({
    id,
    name,
    role_id,
    role_name: "",
    active,
    since: "2026-09-01T00:00:00Z",
    locked_at: null,
    locked_until: null,
    cloud: false,
  });
  const staff = [person("a", "Priya", 1), person("b", "Kabir", 2), person("c", "Rohan", 2), person("d", "Old Sam", 2, false)];

  it("counts the people, and the deactivated apart", () => {
    expect(peopleSummary(staff)).toBe("3 people · 1 deactivated");
    expect(peopleSummary(staff.slice(0, 1))).toBe("1 person");
    expect(peopleSummary([])).toBe("0 people");
  });
  it("lists the active staff, and the deactivated last when asked", () => {
    expect(staffRows(staff, false).map((p) => p.name)).toEqual(["Priya", "Kabir", "Rohan"]);
    expect(staffRows(staff, true).map((p) => p.name)).toEqual(["Priya", "Kabir", "Rohan", "Old Sam"]);
  });
  it("says who a role applies to, from the active staff", () => {
    expect(appliesText(staff, { id: 2, people: 3 })).toBe("Applies to Kabir and Rohan.");
    expect(appliesText(staff, { id: 1, people: 1 })).toBe("Applies to Priya.");
    expect(appliesText(staff, { id: 9, people: 0 })).toBe("Nobody has this role yet.");
    expect(appliesText([person("z", "Old Sam", 9, false)], { id: 9, people: 1 })).toBe("Held only by deactivated staff, so it cannot be deleted.");
    const many = ["A", "B", "C", "D", "E"].map((n) => person(n, n, 3));
    expect(appliesText(many.slice(0, 3), { id: 3, people: 3 })).toBe("Applies to A, B and C.");
    expect(appliesText(many, { id: 3, people: 5 })).toBe("Applies to A, B, C and 2 more.");
  });
  it("knows when a role's form differs from what is saved", () => {
    const role: Role = { id: 2, name: "Waiter", permissions: ["order.open", "order.edit"], people: 2 };
    expect(roleChanged(role, { name: "Waiter", permissions: ["order.edit", "order.open"] })).toBe(false);
    expect(roleChanged(role, { name: " Waiter ", permissions: ["order.open", "order.edit"] })).toBe(false);
    expect(roleChanged(role, { name: "Server", permissions: ["order.open", "order.edit"] })).toBe(true);
    expect(roleChanged(role, { name: "Waiter", permissions: ["order.open"] })).toBe(true);
    expect(roleChanged(role, { name: "Waiter", permissions: ["order.open", "order.edit", "payment.take"] })).toBe(true);
  });
  it("keeps the role asked for, falls back to the first, and to none", () => {
    const roles: Role[] = [
      { id: 1, name: "Owner", permissions: [], people: 1 },
      { id: 2, name: "Waiter", permissions: [], people: 2 },
    ];
    expect(chosenRole(roles, 2)?.name).toBe("Waiter");
    expect(chosenRole(roles, 99)?.name).toBe("Owner");
    expect(chosenRole(roles, null)?.name).toBe("Owner");
    expect(chosenRole([], 1)).toBeNull();
  });
});

describe("whom a viewer may reach (EB-19, as the server's mayReach and ErrPeerPIN)", () => {
  const owner = permissionGroups.flatMap((g) => g.permissions);
  const cashier: Permission[] = ["order.open", "payment.take"];
  it("reaches nobody whose role holds more than the viewer", () => {
    expect(reachOf(manager, owner, false)).toEqual({ all: false, pin: false });
  });
  it("reaches a peer, but sets no PIN for one", () => {
    expect(reachOf(manager, manager, false)).toEqual({ all: true, pin: false });
  });
  it("sets a PIN for someone who holds less, and for the viewer", () => {
    expect(reachOf(manager, cashier, false)).toEqual({ all: true, pin: true });
    expect(reachOf(manager, manager, true)).toEqual({ all: true, pin: true });
  });
  it("lets one who holds everything set another such person's PIN: there is nobody above to ask", () => {
    expect(reachOf(owner, owner, false)).toEqual({ all: true, pin: true });
  });
  it("reaches nobody whose role it cannot find, as the server refuses them", () => {
    expect(reachOf(owner, undefined, false)).toEqual({ all: false, pin: false });
  });
});

describe("a role's switches, there and back", () => {
  it("is no change when a switch is turned on and off again", () => {
    const role: Role = { id: 4, name: "waiter", permissions: ["order.edit", "order.open"], people: 2 };
    const on = toggled(roleFormFrom(role), "payment.take", true);
    expect(roleChanged(role, on)).toBe(true);
    expect(roleChanged(role, toggled(on, "payment.take", false))).toBe(false);
  });
});

describe("a PIN long enough for the role (ADR-260)", () => {
  // The PIN typed first, then the rule (EB-18).
  const short = "4 digits: a PIN for a role that manages staff, devices or settings is 6 to 8 digits.";
  it("wants six digits for a role that manages staff, devices or settings", () => {
    expect(minPinLength(manager)).toBe(6);
    expect(minPinLength(["device.manage"])).toBe(6);
    expect(minPinLength(["settings.edit", "order.open"])).toBe(6);
    expect(minPinLength(["order.open", "payment.take", "reports.view", "menu.edit"])).toBe(4);
    expect(minPinLength([])).toBe(4);
  });
  it("words the shorter PIN apart from one of the wrong form", () => {
    expect(pinProblem("1357", "1357", 6)).toEqual({ field: "pin", message: short });
    expect(pinProblem("135791", "135791", 6)).toBeNull();
    expect(pinProblem("12a4", "12a4", 6)).toEqual({
      field: "pin",
      message: "Digits only: a PIN for a role that manages staff, devices or settings is 6 to 8 digits.",
    });
    // The role's own rule, short or long: the hint that said it is not shown beside the error.
    expect(pinProblem("12", "12", 6)).toEqual({
      field: "pin",
      message: "2 digits: a PIN for a role that manages staff, devices or settings is 6 to 8 digits.",
    });
    expect(pinProblem("", "", 6)).toEqual({ field: "pin", message: "A PIN for a role that manages staff, devices or settings is 6 to 8 digits." });
    expect(pinHint(4)).toBe("4 to 8 digits.");
    expect(pinHint(6)).toBe("6 to 8 digits: this role manages staff, devices or settings.");
  });
  it("says what was typed before the rule, so the rule is not the hint said again (EB-18)", () => {
    expect(pinProblem("12", "12")).toEqual({ field: "pin", message: "2 digits: a PIN is 4 to 8 digits." });
    expect(pinProblem("1", "1")).toEqual({ field: "pin", message: "1 digit: a PIN is 4 to 8 digits." });
    expect(pinProblem("1 34", "1 34")).toEqual({ field: "pin", message: "Digits only: a PIN is 4 to 8 digits." });
    expect(pinProblem("123456789", "123456789")).toEqual({ field: "pin", message: "9 digits: a PIN is 4 to 8 digits." });
    // Nothing typed is the rule alone.
    expect(pinProblem("", "")).toEqual({ field: "pin", message: "A PIN is 4 to 8 digits." });
    expect(pinFieldHint(4, null)).toBe("4 to 8 digits.");
    expect(pinFieldHint(4, "2 digits: a PIN is 4 to 8 digits.")).toBeUndefined();
  });
  it("checks a new person's PIN against the role chosen", () => {
    const form = { name: "Rohan", roleId: 2, pin: "1357", again: "1357" };
    expect(toPersonInput(form, true, roles)).toEqual({ problems: [{ field: "pin", message: short }] });
    expect(toPersonInput({ ...form, roleId: 3 }, true, roles)).toEqual({ input: { name: "Rohan", role_id: 3, pin: "1357" } });
    expect(toPersonInput({ ...form, pin: "135791", again: "135791" }, true, roles)).toMatchObject({ input: { pin: "135791" } });
  });
  it("asks for a longer PIN when someone moves to a role that needs one", () => {
    expect(roleChangePinHint(roles, 3, 2)).toBe("This role needs a PIN of 6 digits or more. Ask them to set a 6-digit PIN.");
    expect(roleChangePinHint(roles, 2, 1)).toBeNull();
    expect(roleChangePinHint(roles, 2, 3)).toBeNull();
    expect(roleChangePinHint(roles, 3, 3)).toBeNull();
    expect(roleChangePinHint(roles, 3, 99)).toBeNull();
  });
});

describe("a hard lock (ADR-260)", () => {
  const now = new Date("2026-10-03T10:00:00Z");
  const base: Person = {
    id: "a",
    name: "Asha",
    role_id: 3,
    role_name: "cashier",
    active: true,
    since: "2026-09-01T00:00:00Z",
    locked_at: null,
    locked_until: null,
    cloud: false,
  };
  const locked = (at: string, extra: Partial<Person> = {}): Person => ({ ...base, locked_at: at, ...extra });

  it("puts the lock in the state chip, after a deactivation", () => {
    expect(staffStateOf(base, now)).toBe("active");
    expect(staffStateOf(locked("2026-10-03T09:48:00Z"), now)).toBe("locked");
    expect(staffStateOf(locked("2026-10-03T09:48:00Z", { active: false }), now)).toBe("off");
    expect(staffStateOf({ ...base, active: false }, now)).toBe("off");
  });
  it("says why and when", () => {
    expect(lockedNote(base, now, "Asia/Kolkata")).toBeNull();
    expect(lockedNote(locked("2026-10-03T09:59:40Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, just now");
    expect(lockedNote(locked("2026-10-03T09:48:00Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, 12 min ago");
    expect(lockedNote(locked("2026-10-03T07:00:00Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, 3 h ago");
    expect(lockedNote(locked("2026-10-01T12:00:00Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, on 1 Oct 2026");
  });
  it("offers Unlock for someone else who is locked", () => {
    expect(mayUnlock(locked("2026-10-03T09:48:00Z"), "b", now)).toBe(true);
    expect(mayUnlock(locked("2026-10-03T09:48:00Z"), "a", now)).toBe(false);
    expect(mayUnlock(base, "b", now)).toBe(false);
    expect(mayUnlock(locked("2026-10-03T09:48:00Z", { active: false }), "b", now)).toBe(true);
  });
});

describe("the lock five wrong PINs set (EB-15)", () => {
  const now = new Date("2026-10-03T10:00:00Z");
  const base: Person = {
    id: "a",
    name: "Asha",
    role_id: 3,
    role_name: "cashier",
    active: true,
    since: "2026-09-01T00:00:00Z",
    locked_at: null,
    locked_until: null,
    cloud: false,
  };
  const until = (at: string, extra: Partial<Person> = {}): Person => ({ ...base, locked_until: at, ...extra });

  it("counts the minutes left, rounded up, and none once it has passed", () => {
    expect(timedLockMinutes(base, now)).toBe(0);
    expect(timedLockMinutes(until("2026-10-03T10:12:00Z"), now)).toBe(12);
    expect(timedLockMinutes(until("2026-10-03T10:11:01Z"), now)).toBe(12);
    expect(timedLockMinutes(until("2026-10-03T10:00:20Z"), now)).toBe(1);
    expect(timedLockMinutes(until("2026-10-03T10:00:00Z"), now)).toBe(0);
    expect(timedLockMinutes(until("2026-10-03T09:58:00Z"), now)).toBe(0);
  });
  it("is a lock in the chip while it lasts, and not after", () => {
    expect(staffStateOf(until("2026-10-03T10:12:00Z"), now)).toBe("locked");
    expect(staffStateOf(until("2026-10-03T09:58:00Z"), now)).toBe("active");
    expect(staffStateOf(until("2026-10-03T10:12:00Z", { active: false }), now)).toBe("off");
  });
  it("says why and how long is left, in the screen's own short units", () => {
    expect(lockedNote(until("2026-10-03T10:12:00Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, 12 min left");
    expect(lockedNote(until("2026-10-03T10:00:20Z"), now, "Asia/Kolkata")).toBe("Too many wrong PINs, 1 min left");
    expect(lockedNote(until("2026-10-03T09:58:00Z"), now, "Asia/Kolkata")).toBeNull();
  });
  it("offers Unlock while it lasts, for someone else", () => {
    expect(mayUnlock(until("2026-10-03T10:12:00Z"), "b", now)).toBe(true);
    expect(mayUnlock(until("2026-10-03T10:12:00Z"), "a", now)).toBe(false);
    expect(mayUnlock(until("2026-10-03T09:58:00Z"), "b", now)).toBe(false);
    expect(staffActions(until("2026-10-03T10:12:00Z"), "b", now)).toEqual(["unlock", "edit", "pin", "deactivate"]);
  });
  it("says in the confirm what Unlock does to each lock", () => {
    expect(unlockWords(until("2026-10-03T10:12:00Z"), now)).toBe(
      "Their PIN was typed wrong too many times, so they cannot sign in for another 12 min. Unlocked, they can sign in now with the PIN they have. If it was not them typing, give them a new PIN as well.",
    );
    expect(unlockWords({ ...base, locked_at: "2026-10-03T09:48:00Z" }, now)).toMatch(
      /^Their PIN was typed wrong too many times, so they were signed out and cannot sign in\./,
    );
    expect(unlockWords(until("2026-10-03T09:58:00Z"), now)).toBe("Their lock has run out: they can sign in now with the PIN they have.");
  });
});

describe("the person mez Cloud signs in as (ADR-323)", () => {
  const priya: Person = {
    id: "stf_1",
    name: "Priya",
    role_id: 1,
    role_name: "owner",
    active: true,
    since: "2026-09-01T00:00:00Z",
    locked_at: null,
    locked_until: null,
    cloud: false,
  };
  const account: Person = { ...priya, id: "stf_2", name: "Priya Menon", since: "2026-10-12T06:17:21Z", cloud: true };
  const now = new Date("2026-10-13T10:00:00Z");

  it("is said to be that, under the name", () => {
    expect(sinceText(account, "Asia/Kolkata")).toBe("Signs in from mez Cloud · Since 12 Oct 2026");
    expect(sinceText(priya, "Asia/Kolkata")).toBe("Since 1 Sep 2026");
    // Added at 01:30 in Kolkata: that day, not the one before in UTC (BO-4).
    expect(sinceText({ ...priya, since: "2026-10-01T20:00:00Z" }, "Asia/Kolkata")).toBe("Since 2 Oct 2026");
  });

  it("is offered no new PIN: they have none, and the server gives none", () => {
    expect(staffActions(account, priya.id, now)).toEqual(["edit", "deactivate"]);
    expect(staffActions({ ...account, active: false }, priya.id, now)).toEqual(["edit", "bring-back"]);
    // A mirror changes nobody: there is nothing to offer.
    expect(staffActions(account, priya.id, now, true)).toEqual([]);
    expect(staffActions({ ...account, active: false }, priya.id, now, true)).toEqual([]);
    // Opened from mez Cloud, the row is your own: no Deactivate either.
    expect(staffActions(account, account.id, now)).toEqual(["edit"]);
  });

  it("offers nothing on someone whose role holds what the viewer does not, as the server refuses it (EB-19)", () => {
    expect(staffActions(priya, "stf_9", now, false, { all: false, pin: false })).toEqual([]);
    // A peer: everything but a new PIN, which only someone who holds more may set.
    expect(staffActions(priya, "stf_9", now, false, { all: true, pin: false })).toEqual(["edit", "deactivate"]);
  });

  it("leaves everyone else's menu as it was", () => {
    expect(staffActions(priya, "stf_9", now)).toEqual(["edit", "pin", "deactivate"]);
    expect(staffActions(priya, priya.id, now)).toEqual(["edit", "pin"]);
    expect(staffActions({ ...priya, locked_at: "2026-10-03T09:00:00Z" }, "stf_9", now)).toEqual(["unlock", "edit", "pin", "deactivate"]);
    expect(staffActions({ ...priya, active: false }, "stf_9", now)).toEqual(["edit", "bring-back"]);
  });

  it("says what deactivating them shuts, before it is done", () => {
    const words = deactivateWords(account);
    expect(words).toContain("who your mez Cloud account signs in as");
    expect(words).toContain("signed out now");
    expect(words).toContain("Guests' orders and the backup are not affected");
    expect(deactivateWords(priya)).toBe(
      "They leave the sign-in screen and are signed out now. Their name stays on everything they did. You can bring them back.",
    );
  });

  it("is explained over the form that edits them, and nobody else's", () => {
    expect(cloudEditNote(account)).toContain("They have no PIN");
    expect(cloudEditNote(priya)).toBeNull();
    expect(cloudEditNote(null)).toBeNull();
  });
});
