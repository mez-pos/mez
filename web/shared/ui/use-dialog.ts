// Drives a native <dialog> from an `open` prop. The platform gives the rest:
// showModal() puts it in the top layer, makes the page behind it inert, moves
// focus in and back out, and turns Escape into a "cancel" event. Modal and
// Sheet are both built on this.
//
// Two things the platform does not: a dialog taken away while open (most are
// mounted only while open) gives no focus back, so this does, to where it
// was when it opened (TECH-32); and showModal() puts the focus on the first
// thing that takes it, the close X, so a field marked `data-autofocus` is
// given it then. React's own `autoFocus` runs while the dialog is still
// shut, and so does nothing (BO-46).

import { useEffect, useLayoutEffect, useRef } from "react";
import { lockScroll } from "./scroll-lock";

export function useDialog(open: boolean, onClose: () => void) {
  const ref = useRef<HTMLDialogElement>(null);
  const latest = useRef(onClose);
  // What the owner last said. The browser fires "close" a task later, even
  // for a close this hook made, so the event alone cannot say who closed it.
  const wanted = useRef(open);
  useLayoutEffect(() => {
    latest.current = onClose;
    wanted.current = open;
  });

  // Before the dialog opens: where the focus is, to give it back. Never a
  // place inside the dialog: in development React runs this twice, the second
  // time with the focus already in. Its cleanup runs as it closes (the
  // browser gives it back itself, and the focus is still inside, so this
  // does nothing) or as it is taken away open, when the focus has fallen to
  // the page with it.
  const opener = useRef<HTMLElement | null>(null);
  useEffect(() => {
    if (!open) return undefined;
    const active = document.activeElement;
    if (active instanceof HTMLElement && active !== document.body && !ref.current?.contains(active)) opener.current = active;
    return () => {
      const back = opener.current;
      const giveBack = () => {
        const now = document.activeElement;
        const fell = now === null || now === document.body || !now.isConnected;
        if (fell && back?.isConnected && !raisesKeyboard(back)) back.focus();
      };
      // At once, before a dialog opened in this one's place notes where the focus is. And again once the page has
      // settled: the guest's preact runs this before it takes the dialog away, the focus still inside it, where
      // React runs it after (TECH-39, ADR-766).
      giveBack();
      queueMicrotask(giveBack);
    };
  }, [open]);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
      dialog.querySelector<HTMLElement>("[data-autofocus]")?.focus();
    }
    if (!open && dialog.open) dialog.close();
  }, [open]);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    // Escape asks; the owner decides. Without preventDefault the dialog would
    // close itself and disagree with the `open` it was given.
    const cancel = (event: Event) => {
      event.preventDefault();
      latest.current();
    };
    // Closed some other way (a <form method="dialog">): tell the owner.
    const closed = () => {
      if (wanted.current) latest.current();
    };
    dialog.addEventListener("cancel", cancel);
    dialog.addEventListener("close", closed);
    return () => {
      dialog.removeEventListener("cancel", cancel);
      dialog.removeEventListener("close", closed);
    };
  }, []);

  // The page behind must not scroll under a finger dragging inside a sheet.
  // The hold is shared with every other open dialog (scroll-lock.ts).
  useEffect(() => {
    if (!open) return;
    return lockScroll();
  }, [open]);

  return ref;
}

/**
 * A field typed into, under a finger: focused again, it raises a tablet's
 * keyboard over the till, for a dialog its Enter opened (the search's). A
 * mouse and keyboard have it back; a finger taps it when it wants it.
 */
function raisesKeyboard(el: HTMLElement): boolean {
  const typed =
    el instanceof HTMLTextAreaElement ||
    el.isContentEditable ||
    (el instanceof HTMLInputElement && !["button", "checkbox", "radio", "submit", "reset", "range", "color", "file", "image"].includes(el.type));
  return typed && window.matchMedia("(pointer: coarse)").matches;
}
