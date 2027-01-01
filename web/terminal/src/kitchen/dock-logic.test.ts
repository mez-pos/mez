import { describe, expect, it } from "vitest";
import { passButtons, passFailed, passWord, type PassButton } from "./dock-logic";

describe("a ready ticket's buttons in the dock (ADR-752, 7)", () => {
  const works = { canRecall: true, canServe: true, voided: false, undo: false };
  it.each<[string, Partial<typeof works>, PassButton[]]>([
    ["the station serves its own pass", {}, ["serve", "recall"]],
    ["an expo serves (ADR-580)", { canServe: false }, ["recall"]],
    // For five seconds after Ready the two are Undo alone: a Served beside it was a slip's neighbour.
    ["just marked ready", { undo: true }, ["undo"]],
    ["just marked ready, where an expo serves", { undo: true, canServe: false }, ["undo"]],
    // Every dish voided on the pass: nothing to run, so nothing to serve (KDS-43, ADR-534).
    ["every dish voided", { voided: true }, ["clear"]],
    ["voided inside Ready's five seconds", { voided: true, undo: true }, ["undo"]],
    ["someone who may only look (ADR-180)", { canRecall: false, canServe: false }, []],
    ["someone who may only look, as it is marked ready", { canRecall: false, canServe: false, undo: true }, []],
  ])("%s", (_name, given, want) => {
    expect(passButtons({ ...works, ...given })).toEqual(want);
  });

  it("says its move while it is on its way, and only its own", () => {
    expect(passWord("serve", "serve")).toBe("Serving");
    expect(passWord("serve", "recall")).toBe("Served");
    expect(passWord("recall", "recall")).toBe("Recalling");
    expect(passWord("recall", null)).toBe("Recall");
    // Clear goes by the pass's recall: off the pass, and never back to the board.
    expect(passWord("clear", "recall")).toBe("Clearing");
    expect(passWord("undo", "recall")).toBe("Undo");
    expect(passWord("undo", "undo")).toBe("Undoing");
  });
});

describe("a failed tap on the pass (ADR-764)", () => {
  it("is marked on its own button alone", () => {
    expect(passFailed("serve", "serve")).toBe(true);
    expect(passFailed("recall", "serve")).toBe(false);
    expect(passFailed("undo", "undo")).toBe(true);
    // The Undo spent, Recall is in its place, and nobody tapped it.
    expect(passFailed("recall", "undo")).toBe(false);
    expect(passFailed("clear", "recall")).toBe(true);
    expect(passFailed("recall", null)).toBe(false);
  });
});
