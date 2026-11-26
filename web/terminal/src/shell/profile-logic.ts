// What the till's profile menu offers about the shift: Cash in or out
// (ADR-663), Close the day, and for someone who cannot close an open shift
// a word on who can (ET-22, Phase 20 Task 45c). A cashier used to find no
// Close the day and nothing to say why.

export interface ShiftMenu {
  /** Close the day: `shift.manage`, with a shift to close. */
  readonly close: boolean;
  /** Cash in or out: `payment.take`, a shift open and its drawer not yet counted. */
  readonly moveCash: boolean;
  /** Said at the menu's foot to someone who cannot close an open shift; null otherwise. */
  readonly note: string | null;
}

export const closeNote = "A manager closes the day: ask one to sign in on this till.";

export function shiftMenu(permissions: readonly string[], shift: { readonly counted: boolean } | null | undefined): ShiftMenu {
  const open = shift !== null && shift !== undefined;
  const close = open && permissions.includes("shift.manage");
  return {
    close,
    moveCash: open && !shift.counted && permissions.includes("payment.take"),
    note: open && !close ? closeNote : null,
  };
}
