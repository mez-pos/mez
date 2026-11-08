// M01, the landing (docs/design/screens/guest-landing.md): where the code on
// the table led. It says which table the guest is at and whose it is, and
// has one thing to do. The venue's name is the brand here; mez is said small
// at the foot (GST-10).

import type { GuestTableResponse } from "../../shared/api-types";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import { Logo } from "../../shared/ui/Logo";

interface LandingProps {
  table: GuestTableResponse;
  /** Ordering to collect: the guest is at no table. */
  collect?: boolean;
  onStart: () => void;
  /** Why the table takes no orders now, or null while it does (GST-16). */
  notOrdering?: string | null;
  /** To the table's bill, where this phone has one to read (GST-19); none otherwise. */
  onBill?: (() => void) | undefined;
  /** The bill is the primary, the menu after it: the table's bill is being settled. */
  billFirst?: boolean;
}

/** "Table T4" for a table named "T4", "Window table" left as it is, and "To collect" for no table. */
export function tableLabel(name: string): string {
  if (name === "") return "To collect";
  return /^table\b/i.test(name) || /\btable$/i.test(name) ? name : `Table ${name}`;
}

/**
 * What happens from here, in three steps (G1). Only what holds at every
 * venue: a table's first order from a phone waits for staff (ADR-262), and
 * the landing does not know whether the venue takes payment online, so it
 * promises the bill and not a way to pay. An order to collect is paid first.
 */
export function landingSteps(collect: boolean): readonly string[] {
  if (collect) {
    return ["Pick what you'd like from the menu.", "Pay for it here, on this phone.", "We call your code at the counter when it's ready."];
  }
  return [
    "Pick what you'd like from the menu.",
    "The staff check your first order, then the kitchen makes it.",
    "See the bill here any time, and pay when you're ready.",
  ];
}

/** "Ordering by mez", small, at the foot of the landing and the menu: the software, not the venue (GST-10). */
export function OrderingBy({ className }: { className?: string }) {
  return (
    <p className={cx("flex items-center justify-center gap-1.5 text-sm text-fg-3", className)}>
      Ordering by <Logo className="h-4" />
    </p>
  );
}

export function Landing({ table, collect = false, onStart, notOrdering = null, onBill, billFirst = false }: LandingProps) {
  const bill = billFirst && onBill !== undefined;
  return (
    // On a phone the button is at the foot, where a thumb is. On a screen wider
    // than the column the whole stands in the middle, the button under the
    // steps, not far below them (GST-14).
    <main className="mx-auto flex min-h-dvh w-full max-w-md flex-col bg-canvas px-6 pt-12 pb-[max(--spacing(8),env(safe-area-inset-bottom))] text-fg md:justify-center">
      {/* The venue's name where mez's logo was, and no claim made for it (GST-10). */}
      <h1 className="text-title leading-tight font-title">{table.venue.name}</h1>
      {/* A tag, as on the menu's bar: sunken and without an edge, so it is never taken for a button. */}
      <p className="mt-3 self-start rounded-tight bg-sunken px-3 py-1.5 text-base font-semibold">
        {collect ? "Order to collect" : `You're at ${tableLabel(table.table.name)}`}
      </p>

      {/* What happens, said once before the menu (G1). role="list": with no list style, Safari's
          VoiceOver stops calling it a list, and the numbers are hidden from it. While the table
          takes no orders, why, in their place: the steps promise an order checked by staff that
          this phone cannot place (GST-40), and the note is said before the menu (GST-16). */}
      {notOrdering !== null ? (
        <NotOrderingNote text={notOrdering} className="mt-8" />
      ) : (
        <ol role="list" aria-label="How ordering works" className="mt-8 flex flex-col gap-4">
          {landingSteps(collect).map((step, i) => (
            <li key={step} className="flex items-start gap-3 text-base text-fg-2">
              <span aria-hidden="true" className="flex size-7 shrink-0 items-center justify-center rounded-round bg-sunken text-sm font-semibold text-fg">
                {i + 1}
              </span>
              <span className="pt-0.5">{step}</span>
            </li>
          ))}
        </ol>
      )}

      <div className="mt-auto pt-10 md:mt-0">
        {bill && (
          <Button variant="primary" size="charge" className="mb-3 w-full" onClick={onBill}>
            See the table&apos;s bill
          </Button>
        )}
        <Button variant={bill ? "secondary" : "primary"} size={bill ? "tap" : "charge"} className="w-full" onClick={onStart}>
          {notOrdering === null ? "Start ordering" : "See the menu"}
          <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            className="ml-2.5 size-5"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M5 12h14M13 6l6 6-6 6" />
          </svg>
        </Button>
        {onBill && !bill && (
          <Button variant="secondary" className="mt-3 w-full" onClick={onBill}>
            See the table&apos;s bill
          </Button>
        )}
        <OrderingBy className="mt-5" />
      </div>
    </main>
  );
}

/**
 * Why the table takes no orders now (GST-16), in the warning tone: said
 * before a cart is built, and not dismissed, since it holds. In the page's
 * own order, not a live region: it is there when the page is.
 */
export function NotOrderingNote({ text, className }: { text: string; className?: string }) {
  return <p className={cx("rounded-card border border-chip-warning-border bg-chip-warning-bg p-4 text-base text-chip-warning-fg", className)}>{text}</p>;
}
