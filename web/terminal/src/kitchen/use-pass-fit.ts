// Which ready tickets the dock has room for, and how each is drawn (KDS-50,
// ADR-767). Measured, not set by breakpoints: what else is in the dock, the
// names and the minutes change while the width does not.
//
// Every ticket is drawn a second time, unseen, in both its faces (the ruler,
// DockPass.tsx), so what it would take is known without drawing it that way
// first. The rule is passFit's (dock-logic.ts).

import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react";
import { passFit, type PassFace } from "./dock-logic";

/** A ready ticket, as the line is measured by. */
export interface PassEntry {
  readonly id: string;
  /** Wide and in view though the others are small: its Undo is on offer, or its tap failed. */
  readonly keep: boolean;
  /** What of its own words changes its width with no tap: its minutes' tone, or voided. */
  readonly says: string;
}

interface PassLine {
  readonly section: RefObject<HTMLElement>;
  readonly ruler: RefObject<HTMLDivElement>;
  /** Each ticket's face. One not yet measured, which is never painted, has none. */
  readonly faces: ReadonlyMap<string, PassFace>;
}

const widthOf = (el: Element | null | undefined): number => el?.getBoundingClientRect().width ?? 0;
const widthsIn = (el: Element | null): number[] => (el ? [...el.children].map(widthOf) : []);
const gapOf = (el: Element): number => parseFloat(getComputedStyle(el).columnGap) || 0;

/** The line's room: the dock's, less the pass's own heading and the least that what stands beside it takes. */
function roomIn(section: HTMLElement, box: HTMLElement): number {
  const beside = [...box.children].filter((el) => el !== section);
  const least = beside.map((el) => (parseFloat(getComputedStyle(el).minWidth) || widthOf(el)) + gapOf(box));
  return widthOf(box) - least.reduce((sum, w) => sum + w, 0) - widthOf(section.querySelector("h2")) - gapOf(section);
}

/** The button to focus where a ticket now stands: its last, or the small ticket itself, or "+7 more" when it is in that. */
function buttonOf(section: HTMLElement, id: string): HTMLElement | null {
  const at = section.querySelector<HTMLElement>(`[data-pass="${CSS.escape(id)}"]`);
  if (!at) return section.querySelector<HTMLElement>("[data-pass-more]");
  return at instanceof HTMLButtonElement ? at : ([...at.querySelectorAll("button")].at(-1) ?? null);
}

/**
 * `onMoved` is told when a ticket changed its face, or its width by itself, which slides those after it: a tap just
 * after is held (KDS-3). Not when it says "Serving" to a tap: that would hold the cook's next one.
 */
export function usePassFit(tickets: readonly PassEntry[], onMoved: () => void): PassLine {
  const section = useRef<HTMLElement>(null);
  const ruler = useRef<HTMLDivElement>(null);
  const [faces, setFaces] = useState<ReadonlyMap<string, PassFace>>(() => new Map());
  const drawn = useRef("");
  // The ticket a keyboard's focus was on as the faces changed: its button may be another element now (ADR-587).
  const focused = useRef<string | null>(null);

  const measure = () => {
    const pass = section.current;
    const box = pass?.parentElement;
    if (!pass || !box || !ruler.current) return;
    const [wideRow, smallRow, more] = [...ruler.current.children];
    const wide = widthsIn(wideRow ?? null);
    const small = widthsIn(smallRow ?? null);
    const fit = passFit({
      room: roomIn(pass, box),
      gap: wideRow ? gapOf(wideRow) : 0,
      more: widthOf(more),
      tickets: tickets.map((t, i) => ({ wide: wide[i] ?? 0, small: small[i] ?? 0, keep: t.keep })),
    });
    const key = tickets.map((t, i) => `${t.id}:${fit[i]}:${t.says}`).join(",");
    if (key === drawn.current) return;
    drawn.current = key;
    const active = document.activeElement;
    if (active && pass.contains(active) && active.matches(":focus-visible")) focused.current = active.closest<HTMLElement>("[data-pass]")?.dataset.pass ?? null;
    setFaces(new Map(tickets.map((t, i) => [t.id, fit[i] ?? "wide"])));
    onMoved();
  };

  const latest = useRef(measure);
  const key = tickets.map((t) => `${t.id}:${t.keep}`).join(",");
  // Before it is painted, so a ticket arriving is never seen first in a face it does not keep.
  useLayoutEffect(() => {
    latest.current = measure;
  });
  useLayoutEffect(() => {
    latest.current();
  }, [key]);

  useEffect(() => {
    const box = section.current?.parentElement;
    if (!box) return;
    const again = () => latest.current();
    const sizes = new ResizeObserver(again);
    sizes.observe(box);
    for (const row of ruler.current?.children ?? []) sizes.observe(row);
    // Coming next comes and goes beside it, and the dock is no wider or narrower for that.
    const beside = new MutationObserver(again);
    beside.observe(box, { childList: true });
    return () => {
      sizes.disconnect();
      beside.disconnect();
    };
  }, []);

  useLayoutEffect(() => {
    const id = focused.current;
    focused.current = null;
    const pass = section.current;
    if (id && pass && !pass.contains(document.activeElement)) buttonOf(pass, id)?.focus();
  }, [faces]);

  return { section, ruler, faces };
}
