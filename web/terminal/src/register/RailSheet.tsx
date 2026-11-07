// The order rail as a sheet (Phase 19 Task 22b2): below 900px wide, a tablet
// held upright, the rail leaves the menu the width and opens from the bar at
// the screen's foot, down the right-hand side at its widest (400px), over the
// menu. It is the rail itself, its head, lines and foot; the kit's Sheet would
// put a second head over it. A tap on the scrim, Escape or the rail's Close
// shut it. The sheets the rail opens (a line, a discount, a note) open over
// it, as each is a modal of its own, opened after it.

import type { MouseEvent, ReactNode } from "react";
import { useDialog } from "../../../shared/ui/use-dialog";

interface RailSheetProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
}

export function RailSheet({ open, onClose, children }: RailSheetProps) {
  const ref = useDialog(open, onClose);
  // The rail fills the dialog, so a click whose target is the dialog itself landed on the scrim.
  const scrimClick = (event: MouseEvent<HTMLDialogElement>) => {
    if (event.target === event.currentTarget) onClose();
  };
  return (
    <dialog
      ref={ref}
      aria-label="Order"
      onClick={scrimClick}
      className="m-0 ml-auto h-dvh max-h-none w-[25rem] max-w-full bg-transparent p-0 text-fg shadow-modal"
    >
      {open && children}
    </dialog>
  );
}
