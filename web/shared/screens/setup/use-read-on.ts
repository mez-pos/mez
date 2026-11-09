// Continue reads on before it goes on (SET-18; the rule is read-on.ts). The
// form remembers how far down the page has shown above its sticky row since
// the step arrived; Continue asks first whether a field is still below that,
// and if one is, scrolls it into view and gives it the focus instead.
//
// A field is the box each draws with data-field (fields.tsx). The page is the
// wizard's own scrolling main (SetupFrame), and the step's row of buttons is
// the form's last child.

import { useEffect, useRef, type RefObject } from "react";
import { firstUnseen, seenAfterTaking } from "./read-on";
import { askFoot } from "./reveal";

/**
 * Returns what the form's submit asks first: true where it took the owner to
 * a field not yet on screen, and the step stays where it is.
 */
export function useReadOn(form: RefObject<HTMLFormElement>, step: string): () => boolean {
  const seenTo = useRef(0);

  useEffect(() => {
    const page = form.current?.closest("main");
    if (!page) return;
    // The form read each time: Create's notice and back to the questions puts a new one on the same page.
    const look = () => {
      const here = form.current;
      if (here?.isConnected) seenTo.current = Math.max(seenTo.current, shownTo(here, page));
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

  return () => {
    const here = form.current;
    const page = here?.closest("main");
    if (!here || !page) return false;
    seenTo.current = Math.max(seenTo.current, shownTo(here, page));
    const fields = [...here.querySelectorAll<HTMLElement>("[data-field]")];
    const feet = fields.map((field) => footOf(field, page));
    const at = firstUnseen(feet, seenTo.current);
    const field = at === null ? undefined : fields[at];
    if (at === null || field === undefined) return false;
    seenTo.current = seenAfterTaking(seenTo.current, feet[at] ?? Number.NaN);
    // Above the row: the page keeps room for it at its foot (SetupFrame's scroll padding).
    askFoot(field);
    field.scrollIntoView({ block: "nearest" });
    focusIn(field)?.focus({ preventScroll: true });
    return true;
  };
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
