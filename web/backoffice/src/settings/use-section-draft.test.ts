import { describe, expect, it } from "vitest";
import { followSaved } from "./use-section-draft";

// A form as a section has one, compared by value as every section's `changed` does.
interface Form {
  kind: string;
  folder: string;
}
const changed = (draft: Form, saved: Form) => draft.kind !== saved.kind || draft.folder.trim() !== saved.folder.trim();

const off: Form = { kind: "", folder: "" };
const offered: Form = { kind: "folder", folder: "D:\\mez-backup" };

describe("a draft and what is saved (ADR-694)", () => {
  it("asks nothing while what is saved has not moved, however it was built", () => {
    expect(followSaved(off, off, { ...off }, changed)).toBeNull();
    expect(followSaved({ kind: "folder", folder: "E:\\typed" }, off, { ...off }, changed)).toBeNull();
  });

  it("follows what is saved where nothing was typed: the offer taken above the form is not undone by it", () => {
    expect(followSaved(off, off, offered, changed)).toEqual({ form: offered, base: offered });
    // Typed and typed back is nothing typed.
    expect(followSaved({ kind: "", folder: "" }, off, offered, changed)).toEqual({ form: offered, base: offered });
  });

  it("keeps what was typed, and moves on what it is compared with", () => {
    const typed = { kind: "folder", folder: "E:\\elsewhere" };
    expect(followSaved(typed, off, offered, changed)).toEqual({ form: typed, base: offered });
  });

  it("after a save of its own, the draft is already what is saved", () => {
    const sent = { kind: "folder", folder: "E:\\elsewhere" };
    const next = followSaved(sent, off, { ...sent }, changed);
    expect(next?.form).toBe(sent);
    expect(changed(next!.form, next!.base)).toBe(false);
  });
});
