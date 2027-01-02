import { describe, expect, it } from "vitest";
import * as styles from "./card-styles";
import { action, actionInRow, changedRing, lateEdge, pickedEdge } from "./card-styles";

const classes = (s: string) => s.split(/\s+/).filter(Boolean);

describe("a picked card's edge (EK-9, ADR-595)", () => {
  it("is the ink, and none of the tone's own colours", () => {
    const edge = classes(pickedEdge);
    expect(edge).toContain("border-fg");
    for (const c of edge) expect(c).not.toMatch(/^border-(line|t-|rule)/);
    // Its ring is at the edge, 3px, not 4px in, where it crossed the name and the timer.
    expect(edge).toEqual(expect.arrayContaining(["before:inset-0", "before:ring-3"]));
  });

  it("leaves a change not yet seen its own ring, inside the pick's when both", () => {
    expect(classes(changedRing("calm"))).toEqual(expect.arrayContaining(["after:inset-0", "after:ring-2", "after:ring-highlight"]));
    const both = classes(changedRing("picked"));
    expect(both).toEqual(expect.arrayContaining(["after:inset-[3px]", "after:ring-2", "after:ring-highlight"]));
    expect(both).not.toContain("after:inset-0");
  });
});

describe("a Late card's edge (ADR-752, 4)", () => {
  it("is drawn over the card's own 1px, so it is as wide inside as a calm one", () => {
    const edge = classes(lateEdge);
    expect(edge).toEqual(expect.arrayContaining(["border-rule-danger", "before:inset-0", "before:ring-2", "before:ring-rule-danger"]));
    for (const set of [styles.frame, lateEdge, pickedEdge]) expect(set).not.toMatch(/\bborder(-[trblxy])?-[0-9]/);
  });

  it("stays 3px under a change not yet seen, whose ring starts inside it (ADR-767, 4)", () => {
    const ring = classes(changedRing("late"));
    expect(ring).toEqual(expect.arrayContaining(["after:inset-[2px]", "after:ring-2", "after:ring-highlight"]));
    expect(ring).not.toContain("after:inset-0");
  });
});

describe("a card's button (ADR-752, 6)", () => {
  it("is a quiet bar, and the solid primary on the picked card alone", () => {
    for (const of of [action, actionInRow]) {
      expect(classes(of({}))).toContain("bg-selected");
      expect(classes(of({}))).not.toContain("bg-accent");
      expect(classes(of({ picked: true }))).toEqual(expect.arrayContaining(["bg-accent", "text-accent-fg"]));
      expect(classes(of({ picked: true }))).not.toContain("bg-selected");
    }
  });

  it("is blue once its ticket is started, but never over a failed tap or the pick (ADR-767, 1)", () => {
    expect(classes(actionInRow({ started: true }))).toEqual(expect.arrayContaining(["bg-chip-info-bg", "text-chip-info-fg"]));
    expect(classes(actionInRow({ started: true }))).not.toContain("bg-selected");
    expect(classes(actionInRow({ started: false }))).not.toContain("bg-chip-info-bg");
    expect(classes(actionInRow({ started: true, picked: true }))).toContain("bg-accent");
    expect(classes(actionInRow({ started: true, failed: true }))).toContain("bg-chip-danger-bg");
    for (const over of [{ picked: true }, { failed: true }]) expect(classes(actionInRow({ started: true, ...over }))).not.toContain("bg-chip-info-bg");
  });

  it("draws its focus inside itself, where the card's edge does not cut it", () => {
    for (const set of [action({}), action({ picked: true }), actionInRow({}), actionInRow({ picked: true }), styles.undoInRow]) {
      expect(classes(set)).toContain("-outline-offset-4");
      expect(classes(set)).toContain("focus-visible:outline-2");
    }
  });
});

describe("what is mustard on a card (ADR-767, 4)", () => {
  it("is not New, nor a note", () => {
    for (const set of [styles.chipQuiet, styles.chipNew, styles.noteBox]) expect(set).not.toMatch(/highlight|warning/);
  });

  it("is Waiting, a change not yet seen, an Undo, and that a ticket goes on", () => {
    for (const set of [styles.chipWaiting, changedRing("calm"), styles.undoInRow, styles.goesOnChip]) expect(set).toMatch(/highlight|warning/);
  });
});

describe("a card's chips (KDS-54, ADR-767)", () => {
  it("have a word larger than the source's in a line of the source's, so the row is no taller for it", () => {
    expect(classes(styles.chipShape)).toEqual(expect.arrayContaining(["text-ticket-state", "leading-[calc(1.25*var(--ticket-meta))]", "py-px"]));
    expect(classes(styles.chipRow)).toEqual(expect.arrayContaining(["text-ticket-meta", "leading-tight"]));
  });
});

describe("a card longer than a column (KDS-44, ADR-761)", () => {
  it("keeps a strip at each part's foot, and pulls its own foot down into the last one's", () => {
    const strip = (set: string) => classes(set).filter((c) => c.startsWith("group-data-long/ticket:"));
    expect(strip(styles.frame)).toEqual(["group-data-long/ticket:pb-8"]);
    for (const set of [action({}), styles.actionRow]) expect(strip(set)).toEqual(["group-data-long/ticket:-mb-8"]);
    // With nothing to press, all of the 8 but the 1.5 under its last dish.
    expect(classes(styles.bareFoot)).toEqual(["pb-1.5"]);
    expect(strip(styles.bareEnd)).toEqual(["group-data-long/ticket:-mb-6.5"]);
  });
});

describe("a card's sizes (ADR-752)", () => {
  const sets = [
    ...Object.entries(styles).filter((e): e is [string, string] => typeof e[1] === "string"),
    ...[false, true].flatMap((picked): [string, string][] => [
      ["action", action({ picked })],
      ["actionInRow", actionInRow({ picked })],
    ]),
  ];

  it("are the display's own: no part of a card is set at a size of the page's scale", () => {
    expect(sets.length).toBeGreaterThan(5);
    for (const [name, set] of sets) {
      for (const c of classes(set)) expect(c, name).not.toMatch(/(^|:)text-(meta|sm|base|lg|xl|title|total|number|kitchen|display)$/);
    }
  });

  it("give every button on it the size's own height", () => {
    for (const set of [action({}), action({ picked: true }), actionInRow({}), actionInRow({ picked: true }), styles.undoInRow]) {
      expect(classes(set)).toEqual(expect.arrayContaining(["min-h-ticket-act", "text-ticket-act"]));
      expect(classes(set)).not.toContain("min-h-tap");
    }
  });
});
