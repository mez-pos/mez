// The behaviour of a menu that opens under its button (ProfileMenu, the order
// rail's "..."). It is a disclosure, not an ARIA menu: plain buttons, reached by
// Tab, with focus moved in on opening, returned to the button on Escape, and the
// whole thing closed by a tap elsewhere, by Tab leaving it, and after a choice.

import { useEffect, useId, useLayoutEffect, useRef, useState, type FocusEvent, type RefObject } from "react";
import { nudge } from "./keep-on-screen";

export interface Disclosure {
  open: boolean;
  toggle: () => void;
  box: RefObject<HTMLDivElement>;
  trigger: RefObject<HTMLButtonElement>;
  panel: RefObject<HTMLDivElement>;
  panelId: string;
  /** Wrap a choice: it closes the menu, gives focus back, then acts. */
  pick: (action: () => void) => () => void;
  /** For the box's onBlur: Tab leaving the box closes it. */
  leaves: (e: FocusEvent<HTMLDivElement>) => void;
}

export function shouldCloseOnBlur(open: boolean, pointerDownInside: boolean, focusInside: boolean): boolean {
  return open && !pointerDownInside && !focusInside;
}

export function useDisclosure(): Disclosure {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const pointerDownInside = useRef(false);
  const panelId = useId();

  // Before paint, it is moved sideways onto the screen where it would cross an
  // edge: hung from a button's right edge on a phone it ran off the left (BO-32).
  // Placed again as the window changes size or the phone turns while it is open.
  useLayoutEffect(() => {
    const el = panel.current;
    if (!open || !el) return undefined;
    const place = () => {
      el.style.transform = "";
      const { left, right } = el.getBoundingClientRect();
      const dx = nudge(left, right, document.documentElement.clientWidth);
      if (dx !== 0) el.style.transform = `translateX(${dx}px)`;
    };
    place();
    window.addEventListener("resize", place);
    return () => window.removeEventListener("resize", place);
  }, [open]);

  // Focus goes to the first choice when it opens, so a keyboard has somewhere to start.
  useEffect(() => {
    if (open) panel.current?.querySelector("button")?.focus();
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const pointerDown = (e: PointerEvent) => {
      pointerDownInside.current = !!box.current?.contains(e.target as Node);
      if (!pointerDownInside.current) setOpen(false);
    };
    const pointerEnd = () => {
      pointerDownInside.current = false;
    };
    const escape = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        // Its own: inside a dialog (the order's sheet held upright) one Escape
        // closes the menu, not the dialog with it.
        e.preventDefault();
        setOpen(false);
        trigger.current?.focus();
      }
    };
    document.addEventListener("pointerdown", pointerDown);
    document.addEventListener("pointerup", pointerEnd);
    document.addEventListener("pointercancel", pointerEnd);
    document.addEventListener("keydown", escape);
    return () => {
      pointerDownInside.current = false;
      document.removeEventListener("pointerdown", pointerDown);
      document.removeEventListener("pointerup", pointerEnd);
      document.removeEventListener("pointercancel", pointerEnd);
      document.removeEventListener("keydown", escape);
    };
  }, [open]);

  return {
    open,
    toggle: () => setOpen((o) => !o),
    box,
    trigger,
    panel,
    panelId,
    pick: (action) => () => {
      setOpen(false);
      trigger.current?.focus();
      action();
    },
    leaves: (e) => {
      const focusInside = box.current?.contains(e.relatedTarget) ?? false;
      if (shouldCloseOnBlur(open, pointerDownInside.current, focusInside)) setOpen(false);
    },
  };
}
