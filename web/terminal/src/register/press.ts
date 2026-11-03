// A tile pressed is a tap or a hold (ADR-430): a tap rings the dish up, and a
// hold of 400 ms opens its dialog. One target per tile, where ADR-154 drew a
// second, the round "+". This is the press without React, so it can be
// tested with fake timers; use-press.ts wires it to a button's events.

/** How long a press is held before it opens the dialog: Android's long press is 400 to 500 ms. */
export const HOLD_MS = 400;

/** How far a finger may drift before the press is a scroll and not a hold: a fingertip's wobble. */
export const SLOP_PX = 10;

export class Press {
  private timer: ReturnType<typeof setTimeout> | null = null;
  private origin: { readonly x: number; readonly y: number } | null = null;
  // The hold fired during this press, so the click that ends it is not a tap.
  private held = false;

  /** A finger or the main mouse button goes down on the tile; onHold runs if it stays there 400 ms. */
  down(x: number, y: number, onHold: () => void): void {
    this.cancel();
    this.held = false;
    this.origin = { x, y };
    this.timer = setTimeout(() => {
      this.timer = null;
      this.origin = null;
      this.held = true;
      onHold();
    }, HOLD_MS);
  }

  /** The finger moves: past the slop, it is scrolling the grid. */
  move(x: number, y: number): void {
    if (this.origin && Math.hypot(x - this.origin.x, y - this.origin.y) > SLOP_PX) this.cancel();
  }

  /** Let go: no hold now. Whether it held is kept for the click that follows. */
  up(): void {
    this.end();
  }

  /** The browser took the press over (a scroll), or the pointer left the tile. */
  cancel(): void {
    this.end();
  }

  /**
   * The press is over. A hold it fired is kept until the click that ends the
   * press, which the browser sends in the same task as the release, and then
   * forgotten: when the dialog opens under a mouse, the tile sees the pointer
   * leave and never that click, and a hold kept for good would swallow the
   * next right-click or menu key on any tile.
   */
  private end(): void {
    this.clearTimer();
    this.origin = null;
    if (this.held) setTimeout(() => (this.held = false), 0);
  }

  /** The click that ends a press: true when it is a tap, false when the hold already took it. */
  click(): boolean {
    const tap = !this.held;
    this.held = false;
    this.cancel();
    return tap;
  }

  /**
   * A right-click, the keyboard's menu key, or a long press's own context
   * menu: the hold, unless this press has fired it already.
   */
  contextMenu(onHold: () => void): void {
    this.cancel();
    if (!this.held) onHold();
  }

  private clearTimer(): void {
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
  }
}
