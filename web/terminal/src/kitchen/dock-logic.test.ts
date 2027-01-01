import { describe, expect, it } from "vitest";
import { passButtons, passFailed, passFit, passTone, passWord, type PassButton, type PassFace } from "./dock-logic";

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

describe("how long food has stood on the pass (KDS-49, ADR-767)", () => {
  const min = (m: number) => m * 60_000;
  it.each<[string, number, ReturnType<typeof passTone>]>([
    ["just up", 0, "fresh"],
    ["a clock a little behind the server's", -2000, "fresh"],
    ["a second before five minutes", min(5) - 1000, "fresh"],
    ["as it says 5m", min(5), "cooling"],
    ["a second before ten", min(10) - 1000, "cooling"],
    ["as it says 10m", min(10), "cold"],
    ["near the end of its thirty", min(29), "cold"],
    ["a time that could not be read", Number.NaN, "fresh"],
  ])("%s", (_name, elapsed, want) => {
    expect(passTone(elapsed)).toBe(want);
  });
});

describe("what fits on the pass (KDS-50, ADR-767)", () => {
  const t = (keep = false) => ({ wide: 200, small: 60, keep });
  const many = (n: number) => Array.from({ length: n }, () => t());
  const fit = (room: number, tickets: readonly ReturnType<typeof t>[]) => passFit({ room, gap: 10, more: 90, tickets });
  const faces = (w: number, s: number, h: number): PassFace[] => [
    ...Array<PassFace>(w).fill("wide"),
    ...Array<PassFace>(s).fill("small"),
    ...Array<PassFace>(h).fill("hidden"),
  ];

  it("leaves a pass that fits as it is, to the pixel", () => {
    expect(fit(0, [])).toEqual([]);
    expect(fit(410, many(2))).toEqual(faces(2, 0, 0));
    expect(fit(409, many(2))).toEqual(faces(0, 2, 0));
  });

  it("draws them all small, with no more to say, when that is enough", () => {
    // Six at 60 and five gaps: no room is kept for a "+0 more".
    expect(fit(410, many(6))).toEqual(faces(0, 6, 0));
  });

  it("keeps the oldest, and room for how many more", () => {
    // 410 less the button's 90 and its gap is 310: four of them and three gaps.
    expect(fit(410, many(17))).toEqual(faces(0, 4, 13));
  });

  it("never passes over one to fit a shorter name after it", () => {
    expect(fit(300, [t(), { ...t(), small: 150 }, t(), ...many(5)])).toEqual(faces(0, 1, 7));
  });

  it("keeps an Undo on offer, or a tap that failed, wide and in view in its place", () => {
    const rush = [...many(16), t(true)];
    // 310 less the wide one and its gap is 100: one small.
    expect(fit(410, rush)).toEqual([...faces(0, 1, 15), "wide"]);
    expect(fit(410, [t(), t(true), ...many(15)])).toEqual([...faces(0, 1, 0), "wide", ...faces(0, 0, 15)]);
  });

  it("with more of those than fit, keeps the newest, and the rest give way", () => {
    expect(fit(410, [...many(5), t(true), t(true)])).toEqual([...faces(0, 1, 4), "hidden", "wide"]);
  });

  it("keeps one wide even where there is no room for it", () => {
    expect(fit(100, [t(), t(true)])).toEqual(["hidden", "wide"]);
  });

  it("with no room at all hides every one, and the count says so", () => {
    expect(fit(80, many(3))).toEqual(faces(0, 0, 3));
  });
});
