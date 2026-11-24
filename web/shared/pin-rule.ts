// A PIN anyone would try (Phase 20 Task 30a, EB-10): the rule
// internal/auth/pin.go's WeakPIN keeps, here so a form says so as the PIN is
// typed. The server holds the same rule and is the one that refuses, where a
// PIN is set; a PIN set before the rule still signs in.

/** The refusal, in the words the server says it in (internal/service/people). */
export const weakPinMessage = "One digit repeated, or a run such as 1234, is the first PIN anyone tries. Choose another.";

/** How far b is above a, counted round the ten digits: 1 for one up, 9 for one down. */
function step(a: string, b: string): number {
  return (b.charCodeAt(0) - a.charCodeAt(0) + 10) % 10;
}

/**
 * Whether a PIN of digits is one digit repeated (0000) or a run up or down
 * (1234, 98765). The 0 counts as coming after the 9, as on a keyboard's top
 * row, so 7890 is a run too.
 */
export function weakPin(pin: string): boolean {
  if (pin.length < 2) return false;
  const first = step(pin[0]!, pin[1]!);
  if (first !== 0 && first !== 1 && first !== 9) return false;
  for (let i = 2; i < pin.length; i++) {
    if (step(pin[i - 1]!, pin[i]!) !== first) return false;
  }
  return true;
}

/**
 * Why the PIN as typed so far will be refused, or null. Said from the role's
 * shortest PIN on (four, or six for a role that manages staff, devices or
 * settings), and of digits only: before that a PIN is on its way to anything,
 * and a manager's 1234 is told it is too short on Save, as the server says,
 * not that it is a run.
 */
export function weakPinAsTyped(pin: string, shortest = 4): string | null {
  return pin.length >= shortest && /^\d+$/.test(pin) && weakPin(pin) ? weakPinMessage : null;
}
