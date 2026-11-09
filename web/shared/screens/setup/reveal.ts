// An answer from the server, shown where it can be seen (SET-10, SET-20).
// The button that asked goes busy while it waits, and a disabled or replaced
// button lets the focus fall to the page: a keyboard is then lost, and a
// screen reader reads from the top. So when the answer comes it is scrolled
// into view, above the step's sticky row (the page keeps room for it), and
// takes the focus if nothing else holds it.

/** What the wizard's page listens for (SetupFrame, useFoot): measure the step's row of buttons now. */
export const footAsked = "setup:measure-foot";

/**
 * Asks the page to keep the room at its foot as tall as the step's row is
 * now, before anything is scrolled into view: the answer that is about to be
 * shown can have grown the row (three buttons where there were two), and only
 * the step drew it, not the page.
 */
export function askFoot(from: Element): void {
  from.dispatchEvent(new Event(footAsked, { bubbles: true }));
}

/** Whether the focus has fallen out of anything the owner could act on. */
function focusLost(): boolean {
  const active = document.activeElement;
  if (active === null || active === document.body || !active.isConnected) return true;
  return active instanceof HTMLButtonElement && active.disabled;
}

/**
 * Brings what answered into view and, where the focus fell to the page,
 * gives it the focus. An element that is no field or button wants
 * tabIndex -1 to take it.
 */
export function reveal(el: HTMLElement | null): void {
  if (el === null) return;
  askFoot(el);
  el.scrollIntoView({ block: "nearest" });
  if (focusLost()) el.focus({ preventScroll: true });
}

/**
 * A field refused, shown with what is wrong with it: what is brought clear of
 * the row is the whole field, its label, its control and the words under it,
 * not the control alone, which left the words under the row (SET-26). The
 * control takes the focus.
 */
export function revealField(control: HTMLElement | null): void {
  if (control === null) return;
  const field = control.closest<HTMLElement>("[data-field]") ?? control;
  askFoot(field);
  field.scrollIntoView({ block: "nearest" });
  control.focus({ preventScroll: true });
}
