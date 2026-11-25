// "Bill to" (Phase 20 Task 36d1, ADR-633, 8; ADR-638): who the bill is to,
// taken before the payment that issues the invoice. A name; the buyer's tax
// number under the word the order sends for one, where it sends one; an
// address of a few lines. The same sheet changes the buyer or takes them
// off. Nothing is checked here: the server holds the number to its check
// digit and says what is wrong, and its words go under the box they are
// about. A bill that can no longer take a buyer says why in place of the
// boxes.
//
// As a name or a number is typed, the sheet offers the buyers the till
// remembers who start so (ADR-642, ADR-643): a tap fills the boxes, and
// names nobody until the sheet's own button is pressed. Someone who keeps
// the venue's settings may forget one from the list.

import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from "react";
import type { Buyer, OrderResponse } from "../../../shared/api-types";
import { buyerLines } from "../../../shared/buyer-lines";
import { Button, Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { fieldClass, inputClass } from "../../../shared/ui/field";
import { focusButton } from "../../../shared/ui/focus";
import {
  accessWords,
  buyerAccess,
  buyerFailure,
  buyerOf,
  draftChanged,
  draftOf,
  sameBuyer,
  type BuyerDraft,
  type BuyerFailure,
  type BuyerField,
} from "./buyer-logic";
import { forgetWords, offerDetail, offerQuery, offersShown, pickLoses } from "./buyer-offers";
import { wordsOf } from "./order-messages";
import { useBuyerOffers } from "./use-buyers";

interface BuyerSheetProps {
  order: Pick<OrderResponse, "status" | "invoiced" | "buyer" | "buyer_registration_label">;
  /** Names the buyer, or replaces the one named. Rejects as the ticket's commands do. */
  onSave: (buyer: Buyer) => Promise<void>;
  /** Takes the buyer off the bill. */
  onRemove: () => Promise<void>;
  onClose: () => void;
}

export function BuyerSheet({ order, onSave, onRemove, onClose }: BuyerSheetProps) {
  // The word the order has for a buyer's number; none where a buyer has no number (ADR-635).
  const label = order.buyer_registration_label ?? "";
  const takesNumber = label !== "";
  // The buyer the boxes were filled from, and what is in them now.
  const [base, setBase] = useState(order.buyer);
  const [draft, setDraft] = useState<BuyerDraft>(() => draftOf(order.buyer));
  const [failure, setFailure] = useState<BuyerFailure | null>(null);
  const [busy, setBusy] = useState(false);
  const formId = useId();
  const saveId = useId();
  const form = useRef<HTMLFormElement>(null);
  // The box last typed in, a name's or a number's, and what it holds: what the till is asked about.
  const [asking, setAsking] = useState<{ field: "name" | "registration"; text: string } | null>(null);
  // The offered buyer being asked about before they are forgotten, by their number.
  const [forgetting, setForgetting] = useState<string | null>(null);
  // What the boxes held before a tap on an offer replaced something typed in another box: a row
  // can arrive under a finger, so the sheet offers to put it back.
  const [undo, setUndo] = useState<BuyerDraft | null>(null);
  // Where the cursor is put next, once the sheet has drawn: the sheet's button after a pick, a box
  // after a row's own buttons have gone. Counted, so the same place twice is still asked twice.
  const [focusOn, setFocusOn] = useState<{ what: "save" | "name" | "registration"; n: number } | null>(null);

  // The order is live: another screen can name, change or take off the buyer
  // while this sheet is open. With nothing typed the boxes follow it; with
  // something typed they keep it, and the sheet says the bill moved, so a
  // Save never writes over another screen's buyer unseen.
  const moved = !sameBuyer(base, order.buyer);
  const typed = draftChanged(draft, base);
  if (moved && !typed && !busy) {
    setBase(order.buyer);
    setDraft(draftOf(order.buyer));
  }

  // Closed while a command was out (Escape, the X): its answer must not close
  // whatever sheet is open by then, nor speak into this one.
  const shown = useRef(true);
  useEffect(() => {
    shown.current = true;
    return () => {
      shown.current = false;
    };
  }, []);

  // What was refused is where the cashier types next: the box takes the focus.
  useEffect(() => {
    if (failure?.field) form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  }, [failure]);

  const refusal = accessWords(buyerAccess(order), order.buyer !== undefined);
  // Nothing is asked on a bill that takes no buyer: there are no boxes to fill.
  const remembered = useBuyerOffers(refusal === null && asking ? offerQuery(asking.text) : null);

  // A buyer picked from the list: the way on is the sheet's own button, one Enter away. Where
  // that button is shut (the bill names this buyer already), and after a row's own buttons have
  // gone, a box takes the cursor: it is never left on something that is no longer there.
  useEffect(() => {
    if (!focusOn) return;
    const save = document.getElementById(saveId);
    if (focusOn.what === "save" && save instanceof HTMLButtonElement && !save.disabled) {
      save.focus();
      return;
    }
    const box = focusOn.what === "registration" ? "registration" : "name";
    form.current?.querySelector<HTMLElement>(`[data-box="${box}"]`)?.focus();
  }, [focusOn, saveId]);

  if (refusal !== null) {
    return (
      <Sheet open onClose={onClose} title="Bill to" footer={<Button onClick={onClose}>Close</Button>}>
        <p className="text-base">{refusal}</p>
        {order.buyer && (
          <div className="mt-4 border-t border-line pt-4 text-base">
            <p className="text-sm text-fg-muted">This bill is to</p>
            <p className="font-semibold wrap-break-word">{order.buyer.name}</p>
            {buyerLines(order.buyer, label).map((line, i) => (
              <p key={i} className="text-sm text-fg-2 wrap-break-word">
                {line}
              </p>
            ))}
          </div>
        )}
      </Sheet>
    );
  }

  const changed = draftChanged(draft, order.buyer);
  const named = draft.name.trim() !== "";
  const type = (field: BuyerField, value: string) => {
    setDraft((d) => ({ ...d, [field]: value }));
    // What was refused has been typed over: its words go.
    setFailure((f) => (f?.field === field || f?.field === null ? null : f));
    if (field !== "address") setAsking({ field, text: value });
    setForgetting(null);
    setUndo(null);
  };
  const cursorTo = (what: "save" | "name" | "registration") => setFocusOn((f) => ({ what, n: (f?.n ?? 0) + 1 }));
  // Held to what the box says now: an answer can be a moment older than the typing (offersShown).
  const offers = offersShown(remembered.offers, draft, asking?.text ?? "");
  // Fills the boxes with a remembered buyer. It names nobody yet: the sheet's button does.
  const pick = (buyer: Buyer) => {
    setUndo(asking && pickLoses(draft, asking.field, buyer) ? draft : null);
    setDraft(draftOf(buyer));
    setAsking(null);
    setForgetting(null);
    setFailure(null);
    cursorTo("save");
  };
  const putBack = () => {
    if (!undo) return;
    setDraft(undo);
    setUndo(null);
    cursorTo("name");
  };
  const forget = (registration: string) => {
    setBusy(true);
    setFailure(null);
    remembered.forget(registration).then(
      () => {
        if (!shown.current) return;
        setForgetting(null);
        setBusy(false);
        cursorTo(asking?.field ?? "name");
      },
      (err: unknown) => {
        if (!shown.current) return;
        setFailure({ field: null, text: `That buyer was not forgotten. ${wordsOf(err)}` });
        setBusy(false);
      },
    );
  };
  const offered = (field: "name" | "registration") =>
    asking?.field === field && offers.length > 0 ? (
      <Offers
        offers={offers}
        label={label}
        mayForget={remembered.mayForget}
        forgetting={forgetting}
        busy={busy}
        onPick={pick}
        onAsk={(registration) => {
          setForgetting(registration);
          // Keep: the row's two buttons go, and the cursor goes back to the box.
          if (registration === null) cursorTo(field);
        }}
        onForget={forget}
      />
    ) : null;
  const run = (command: () => Promise<void>) => {
    setBusy(true);
    setFailure(null);
    command().then(
      () => {
        if (shown.current) onClose();
      },
      (err: unknown) => {
        if (!shown.current) return;
        setFailure(buyerFailure(err, takesNumber));
        setBusy(false);
      },
    );
  };
  const save = (event: FormEvent) => {
    event.preventDefault();
    if (!named || !changed || busy) return;
    run(() => onSave(buyerOf(draft)));
  };
  const under = (field: BuyerField) => (failure?.field === field ? failure.text : null);

  const footer = (
    <div className="flex flex-col gap-2">
      <p className="min-h-6 text-sm text-danger" role="status">
        {failure?.field === null ? failure.text : null}
      </p>
      <div className="flex flex-wrap gap-tap-gap *:grow">
        {order.buyer && (
          <Button size="charge" disabled={busy} onClick={() => run(onRemove)}>
            Take the buyer off
          </Button>
        )}
        <Button id={saveId} type="submit" form={formId} variant="primary" size="charge" disabled={!named || !changed || busy}>
          {order.buyer ? "Save the change" : "Bill to this buyer"}
        </Button>
      </div>
    </div>
  );

  return (
    <Sheet open onClose={onClose} title="Bill to" footer={footer} holdsForm={changed}>
      <form ref={form} id={formId} onSubmit={save} noValidate className="flex flex-col gap-4">
        {moved && typed && !busy && (
          <p role="status" className="rounded bg-chip-warning-bg px-4 py-3 text-base text-chip-warning-fg">
            {order.buyer
              ? `Another screen has since named ${order.buyer.name} on this bill. Saving puts what is typed here in their place.`
              : "Another screen has since taken the buyer off this bill. Saving names the one typed here."}
          </p>
        )}
        <Box label="Name" hint="The company or person the bill is to." problem={under("name")}>
          {(ids) => (
            <input
              {...ids}
              // The sheet is opened to type a name: the kit's way to start there (use-dialog).
              data-autofocus
              type="text"
              autoComplete="off"
              spellCheck={false}
              value={draft.name}
              onChange={(e) => type("name", e.target.value)}
              className={inputClass}
              data-box="name"
            />
          )}
        </Box>
        {offered("name")}
        {undo && (
          <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-sm text-fg-2">
            <p>The boxes were filled from an earlier invoice.</p>
            <Button variant="ghost" disabled={busy} onClick={putBack}>
              Put back what was typed
            </Button>
          </div>
        )}
        {takesNumber && (
          <Box label={label} hint="If the buyer is registered. Leave it empty for a name alone." problem={under("registration")}>
            {(ids) => (
              <input
                {...ids}
                type="text"
                autoComplete="off"
                autoCapitalize="characters"
                spellCheck={false}
                value={draft.registration}
                data-box="registration"
                onChange={(e) => type("registration", e.target.value)}
                // Kept in capitals by the server: shown as it will be kept.
                className={cx(inputClass, "uppercase")}
              />
            )}
          </Box>
        )}
        {offered("registration")}
        <Box label="Address" hint="A few short lines. May be left empty." problem={under("address")}>
          {(ids) => (
            <textarea
              {...ids}
              rows={3}
              autoComplete="off"
              value={draft.address}
              onChange={(e) => type("address", e.target.value)}
              className={cx(fieldClass, "w-full px-4 py-3")}
            />
          )}
        </Box>
      </form>
    </Sheet>
  );
}

interface OffersProps {
  offers: readonly Buyer[];
  /** The order's word for a buyer's number. */
  label: string;
  mayForget: boolean;
  /** The number of the offered buyer being asked about, or null. */
  forgetting: string | null;
  busy: boolean;
  onPick: (buyer: Buyer) => void;
  /** Asks before forgetting (a number), or takes the question back (null). */
  onAsk: (registration: string | null) => void;
  onForget: (registration: string) => void;
}

/**
 * The buyers the till remembers who start with what is typed, under the box
 * being typed in: each a button that fills the boxes. Plain buttons in the
 * order they came, reached by Tab like the rest of the sheet. Forget is
 * drawn for whoever may, and asks once more in the row before it is done.
 */
function Offers({ offers, label, mayForget, forgetting, busy, onPick, onAsk, onForget }: OffersProps) {
  const headingId = useId();
  return (
    <div className="flex flex-col gap-1.5">
      <p id={headingId} className="text-sm text-fg-muted">
        Invoiced before
      </p>
      <ul aria-labelledby={headingId} className="flex flex-col gap-1.5">
        {offers.map((buyer) => {
          const number = buyer.registration ?? "";
          return (
            <li key={number}>
              {forgetting === number ? (
                <div className="rounded border border-line-strong bg-raised px-4 py-3">
                  <p className="text-base wrap-break-word">{forgetWords(buyer)}</p>
                  <div className="mt-3 flex flex-wrap gap-tap-gap *:grow">
                    {/* The question opens with the cursor on the answer that changes nothing. */}
                    <Button autoFocus disabled={busy} onClick={() => onAsk(null)}>
                      Keep
                    </Button>
                    <Button variant="danger" disabled={busy} onClick={() => onForget(number)}>
                      Forget
                    </Button>
                  </div>
                </div>
              ) : (
                <div className="flex items-stretch gap-tap-gap">
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => onPick(buyer)}
                    className={cx(
                      "flex min-h-tap min-w-0 flex-1 flex-col justify-center rounded border border-line-strong bg-raised px-4 py-2 text-left hover:bg-raised-high disabled:opacity-40",
                      focusButton,
                    )}
                  >
                    <span className="text-base font-semibold wrap-break-word">{buyer.name}</span>
                    <span className="text-sm text-fg-2 wrap-break-word">{offerDetail(buyer, label)}</span>
                  </button>
                  {mayForget && (
                    <Button variant="ghost" disabled={busy} aria-label={`Forget ${buyer.name}, ${number}`} onClick={() => onAsk(number)}>
                      Forget
                    </Button>
                  )}
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

interface BoxIds {
  id: string;
  "aria-describedby": string;
  "aria-invalid": boolean;
}

interface BoxProps {
  label: string;
  hint: string;
  /** What the server refused about this box, in its words; shown in place of the hint. */
  problem: string | null;
  children: (ids: BoxIds) => ReactNode;
}

/** One box of the sheet: its label, the field, and under it a hint, or in its place what the server refused. */
function Box({ label, hint, problem, children }: BoxProps) {
  const id = useId();
  const noteId = `${id}-note`;
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-base font-semibold">
        {label}
      </label>
      {children({ id, "aria-describedby": noteId, "aria-invalid": problem !== null })}
      {/* Two elements, not one whose role changes: an alert is heard when it arrives, not when a line becomes one. */}
      {problem ? (
        <p key="problem" id={noteId} role="alert" className="text-sm text-danger">
          {problem}
        </p>
      ) : (
        <p key="hint" id={noteId} className="text-sm text-fg-muted">
          {hint}
        </p>
      )}
    </div>
  );
}
