// Continue reads on before it goes on (SET-18; the rule is read-on.ts). The
// form remembers how far down the page has shown above its sticky row since
// the step arrived, and, across visits, which of each step's fields have been
// shown; Continue asks first whether a field is still unseen, and if one is,
// brings it to the top with the rest of the step under it, gives it the
// focus, and says so in the row (SET-28).
//
// A field is the box each draws with data-field, named by its label
// (fields.tsx). The page is the wizard's own scrolling main (SetupFrame), and
// the step's row of buttons is the form's last child.

import { useEffect, useRef, useState, type MutableRefObject, type RefObject } from "react";
import { firstUnseen, readOnWords, seenAfterTaking, shownKeys, type FieldAt } from "./read-on";
import { askFoot } from "./reveal";

export interface ReadOn {
  /** What the form's submit asks first: true where it took the owner to a field not yet shown, and the step stays. */
  readonly readOn: () => boolean;
  /** What the row says while it has: why the page moved, and that Continue goes on (SET-28). */
  readonly note: string | null;
  /**
   * Whether Enter at `target` goes on as from a text field: a list read-on put
   * the focus on, which the owner has not opened, touched or changed (SET-28).
   * Any other list keeps the browser's own Enter, which may be choosing from
   * it (ADR-518).
   */
  readonly goesOnFrom: (target: EventTarget | null) => boolean;
}

export function useReadOn(form: RefObject<HTMLFormElement>, step: string): ReadOn {
  const seenTo = useRef(0);
  // Each step's fields shown, by name, across visits: a step gone back to is not read again (SET-28).
  const known = useRef<ReadonlyMap<string, ReadonlySet<string>>>(new Map());
  // Whether the row's words are up: they go when the step does, as React has state follow what it is given.
  const [noted, setNoted] = useState(false);
  const [arrived, setArrived] = useState(step);
  // The list read-on last put the focus on, while the owner has done nothing with it but Tab and Enter:
  // a click, a touch, a change or any other key (Alt+Down, Space, an arrow, a letter) lets it go, so
  // an Enter that may be choosing from it is never taken as Continue, whatever a browser hands the page.
  const listAt = useRef<HTMLSelectElement | null>(null);
  const letGo = useRef<AbortController | null>(null);
  useEffect(() => () => letGo.current?.abort(), []);
  if (arrived !== step) {
    setArrived(step);
    setNoted(false);
  }

  useEffect(() => {
    const page = form.current?.closest("main");
    if (!page) return;
    // The form read each time: Create's notice and back to the questions puts a new one on the same page.
    const look = () => {
      const here = form.current;
      if (here?.isConnected) remember({ here, page, step, seenTo, known });
    };
    // A step arrives at the top of the page (use-step-arrival.ts), and shows what it shows there.
    seenTo.current = 0;
    look();
    page.addEventListener("scroll", look, { passive: true });
    window.addEventListener("resize", look);
    return () => {
      page.removeEventListener("scroll", look);
      window.removeEventListener("resize", look);
    };
  }, [form, step]);

  const readOn = () => {
    const here = form.current;
    const page = here?.closest("main");
    if (!here || !page) return false;
    const { boxes, fields, shown } = remember({ here, page, step, seenTo, known });
    const at = firstUnseen(fields, seenTo.current, shown);
    const box = at === null ? undefined : boxes[at];
    const taken = at === null ? undefined : fields[at];
    if (box === undefined || taken === undefined) return false;
    // Taken to, it counts from now on, on this visit and the next.
    if (taken.key !== "") known.current = new Map([...known.current, [step, new Set([...shown, taken.key])]]);
    seenTo.current = seenAfterTaking(seenTo.current, taken.foot);
    // At the top, the rest of the step under it; above the row, which the page keeps room for.
    askFoot(box);
    box.scrollIntoView({ block: "start" });
    const target = focusIn(box);
    target?.focus({ preventScroll: true });
    letGo.current?.abort();
    listAt.current = null;
    if (target instanceof HTMLSelectElement) {
      const done = new AbortController();
      const release = () => {
        listAt.current = null;
        done.abort();
      };
      target.addEventListener("pointerdown", release, { signal: done.signal });
      target.addEventListener("change", release, { signal: done.signal });
      target.addEventListener("keydown", (e) => e.key !== "Enter" && e.key !== "Tab" && release(), { signal: done.signal });
      letGo.current = done;
      listAt.current = target;
    }
    setNoted(true);
    return true;
  };

  const goesOnFrom = (target: EventTarget | null) => target instanceof HTMLSelectElement && listAt.current === target;

  return { readOn, note: noted ? readOnWords : null, goesOnFrom };
}

interface Memory {
  readonly here: HTMLFormElement;
  readonly page: HTMLElement;
  readonly step: string;
  readonly seenTo: MutableRefObject<number>;
  readonly known: MutableRefObject<ReadonlyMap<string, ReadonlySet<string>>>;
}

/**
 * How far the page has shown, and which of the step's fields: remembered for
 * this visit and the next. A field shown at all counts, scrolled to, typed in
 * or read on to, not only one Continue took the owner to.
 */
function remember({ here, page, step, seenTo, known }: Memory): { boxes: HTMLElement[]; fields: FieldAt[]; shown: ReadonlySet<string> } {
  seenTo.current = Math.max(seenTo.current, shownTo(here, page));
  const boxes = [...here.querySelectorAll<HTMLElement>("[data-field]")];
  const fields: FieldAt[] = boxes.map((box) => ({ key: box.dataset.field ?? "", foot: footOf(box, page) }));
  const shown = new Set([...(known.current.get(step) ?? []), ...shownKeys(fields, seenTo.current)]);
  // A new map only where the step has shown something new: this runs as the page scrolls.
  if (shown.size !== (known.current.get(step)?.size ?? 0)) known.current = new Map([...known.current, [step, shown]]);
  return { boxes, fields, shown };
}

/** How far down the page shows now, above the step's row of buttons. */
function shownTo(form: HTMLElement, page: HTMLElement): number {
  const row = form.lastElementChild;
  const covered = row instanceof HTMLElement ? row.offsetHeight : 0;
  return page.scrollTop + page.clientHeight - covered;
}

/** A field's foot, down the page from its top. */
function footOf(field: HTMLElement, page: HTMLElement): number {
  return field.getBoundingClientRect().bottom - page.getBoundingClientRect().top + page.scrollTop;
}

/** What takes the focus in a field: its input, or its chosen card, or its first. */
function focusIn(field: HTMLElement): HTMLElement | null {
  return (
    field.querySelector<HTMLElement>("input, select, textarea") ??
    field.querySelector<HTMLElement>("[role='radio'][aria-checked='true']") ??
    field.querySelector<HTMLElement>("[role='radio']")
  );
}
