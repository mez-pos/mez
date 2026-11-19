// Idempotency keys for the register's commands.
//
// Not crypto.randomUUID(): it exists only in a secure context, and a till
// reaching the venue's server at http://192.168.1.20 is not one. The random
// bytes behind it are available everywhere.

const hex = (b: number) => b.toString(16).padStart(2, "0");

/** 128 random bits as 32 hex characters. */
export function newKey(random: (bytes: Uint8Array<ArrayBuffer>) => Uint8Array = (b) => crypto.getRandomValues(b)): string {
  return Array.from(random(new Uint8Array(16)), hex).join("");
}

const ticketKey = "mez.terminal.ticket";

const idPattern = /^[A-Za-z0-9_]{1,64}$/;

/** Who had a ticket in front: the staff member's id and name. */
export interface Holder {
  readonly id: string;
  readonly name: string;
}

/**
 * A ticket left in front: its order, and who had it there, null for one kept
 * by an earlier build or with nobody signed in (ADR-573).
 */
export interface Remembered {
  readonly orderId: string;
  readonly by: Holder | null;
}

/**
 * What the till keeps across a reload and a lock (ADR-573): each person's
 * ticket in front, so one person's start or sale never touches another's,
 * and the last ticket anyone left, to name to whoever signs in next.
 */
export interface Kept {
  readonly fronts: ReadonlyMap<string, string>;
  readonly last: Remembered | null;
}

/** Where the tickets in front survive a reload and a lock. */
export interface TicketMemory {
  read(): Kept;
  /** The ticket in front of by is now orderId, or none. */
  write(orderId: string | null, by: Holder | null): void;
}

/** Nothing kept. */
const nothingKept: Kept = { fronts: new Map(), last: null };

/** At most this many people's tickets are kept: far past a till's staff. */
const maxFronts = 20;

/** The longest name kept, and read back: written cut to it, never refused for it. */
const maxName = 200;

/** A person as kept, or undefined for anything that is not one. */
function holderOf(v: unknown): Holder | null | undefined {
  if (v === null) return null;
  if (typeof v !== "object") return undefined;
  const { id, name } = v as { id?: unknown; name?: unknown };
  if (typeof id !== "string" || !idPattern.test(id) || typeof name !== "string" || name.length > maxName) return undefined;
  return { id, name };
}

/** What was kept, read strictly: anything else is nothing kept. */
function parseKept(raw: string): Kept {
  // A bare id: kept by a build from before ADR-573, with no one's name on it.
  if (idPattern.test(raw)) return { fronts: new Map(), last: { orderId: raw, by: null } };
  let v: unknown;
  try {
    v = JSON.parse(raw);
  } catch {
    return nothingKept;
  }
  if (typeof v !== "object" || v === null || Array.isArray(v)) return nothingKept;
  const { fronts, last } = v as { fronts?: unknown; last?: unknown };
  if (!Array.isArray(fronts) || fronts.length > maxFronts) return nothingKept;
  const map = new Map<string, string>();
  for (const pair of fronts) {
    if (!Array.isArray(pair) || pair.length !== 2) return nothingKept;
    const [who, order] = pair as unknown[];
    if (typeof who !== "string" || !idPattern.test(who) || typeof order !== "string" || !idPattern.test(order)) return nothingKept;
    map.set(who, order);
  }
  if (last === null || last === undefined) return { fronts: map, last: null };
  if (typeof last !== "object" || Array.isArray(last)) return nothingKept;
  const { order, by } = last as { order?: unknown; by?: unknown };
  const holder = holderOf(by ?? null);
  if (typeof order !== "string" || !idPattern.test(order) || holder === undefined) return nothingKept;
  return { fronts: map, last: { orderId: order, by: holder } };
}

/** What is kept after by's ticket in front becomes orderId, or none. */
export function keep(kept: Kept, orderId: string | null, by: Holder | null): Kept {
  const fronts = new Map(kept.fronts);
  const holder = by ? { id: by.id, name: by.name.slice(0, maxName) } : null;
  if (holder) {
    fronts.delete(holder.id);
    if (orderId) fronts.set(holder.id, orderId);
    // The oldest go first, past a till's staff.
    while (fronts.size > maxFronts) fronts.delete(fronts.keys().next().value!);
  }
  // A ticket in front is the last one left; another's left ticket stays named
  // when this person's goes (a blank start, a sale closed), and only their own
  // is forgotten with it.
  const last = orderId ? { orderId, by: holder } : kept.last && kept.last.by?.id !== holder?.id ? kept.last : null;
  return { fronts, last };
}

/** Session storage, or nothing where it is refused: the ticket then lives until reload. */
export function ticketMemory(storage: Pick<Storage, "getItem" | "setItem" | "removeItem"> | null): TicketMemory {
  const read = (): Kept => {
    try {
      const raw = storage?.getItem(ticketKey) ?? null;
      return raw === null ? nothingKept : parseKept(raw);
    } catch {
      return nothingKept;
    }
  };
  return {
    read,
    write: (orderId, by) => {
      try {
        const next = keep(read(), orderId, by);
        if (next.fronts.size === 0 && next.last === null) {
          storage?.removeItem(ticketKey);
          return;
        }
        const last = next.last ? { order: next.last.orderId, by: next.last.by } : null;
        storage?.setItem(ticketKey, JSON.stringify({ fronts: [...next.fronts], last }));
      } catch {
        // storage refused: the ticket is only lost on reload
      }
    },
  };
}

/**
 * What a till starts on when someone signs in (ET-11, ADR-573): their own
 * ticket in front, if they left one; and the last ticket left by someone
 * else, to name to them, unless it is the one they have back. Nobody's taps
 * land on another's order unasked; the order left stays open on the server,
 * in Open orders and at its table.
 */
export function ticketOnSignIn(kept: Kept, me: string | null): { front: string | null; left: Remembered | null } {
  const front = me === null ? null : (kept.fronts.get(me) ?? null);
  const last = kept.last;
  const left = last && (me === null || last.by?.id !== me) && last.orderId !== front ? last : null;
  return { front, left };
}
