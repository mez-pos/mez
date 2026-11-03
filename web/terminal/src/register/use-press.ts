// A dish tile's events: a tap rings it up, a 400 ms hold opens its dialog
// (press.ts, ADR-430). The keyboard has both: Enter or Space is the tap, and
// Shift+Enter is the hold, as are the menu key and Shift+F10 where a keyboard
// has them, and a right-click.

import { useEffect, useState, type MouseEvent, type PointerEvent } from "react";
import { Press } from "./press";

export interface PressProps {
  onPointerDown: (e: PointerEvent) => void;
  onPointerMove: (e: PointerEvent) => void;
  onPointerUp: () => void;
  onPointerCancel: () => void;
  onPointerLeave: () => void;
  onClick: (e: MouseEvent) => void;
  onContextMenu: (e: MouseEvent) => void;
}

export function usePress(onTap: () => void, onHold: () => void): PressProps {
  // One press for the tile's life; each handler hands it this render's callbacks.
  const [press] = useState(() => new Press());
  useEffect(() => () => press.cancel(), [press]);

  return {
    onPointerDown: (e) => {
      // The main button or a finger: a right-click is the context menu's.
      if (e.isPrimary && e.button === 0) press.down(e.clientX, e.clientY, onHold);
    },
    onPointerMove: (e) => press.move(e.clientX, e.clientY),
    onPointerUp: () => press.up(),
    onPointerCancel: () => press.cancel(),
    onPointerLeave: () => press.cancel(),
    onClick: (e) => {
      // A click from the keyboard has no press before it (detail 0): the tap,
      // or with Shift the hold, for a keyboard with no menu key (a Mac's).
      if (e.detail === 0) {
        if (e.shiftKey) onHold();
        else onTap();
      } else if (press.click()) onTap();
    },
    onContextMenu: (e) => {
      // Never the browser's own menu, nor a long press's text selection, on a tile.
      e.preventDefault();
      press.contextMenu(onHold);
    },
  };
}
