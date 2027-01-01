// Where "Not taken" is drawn (NotTaken.tsx, ADR-763): over the finger, clear of it, and whole on the screen.

export interface SignPlace {
  readonly x: number;
  readonly y: number;
}

/** From the tap to the sign's middle: a finger hides what is nearer. */
const CLEAR_OF_FINGER = 64;
/** From the sign's middle to the screen's edge: half of it, and a margin. */
const FROM_SIDE = 76;
const FROM_TOP = 32;

/** The sign's middle, for a tap at `point`; with none (what a key would have moved is not in view), the screen's middle. */
export function signPlace(point: SignPlace | null, screen: { readonly width: number; readonly height: number }): SignPlace {
  if (!point) return { x: screen.width / 2, y: screen.height / 2 };
  const above = point.y - CLEAR_OF_FINGER;
  return {
    x: Math.max(FROM_SIDE, Math.min(screen.width - FROM_SIDE, point.x)),
    y: above >= FROM_TOP ? above : point.y + CLEAR_OF_FINGER,
  };
}
