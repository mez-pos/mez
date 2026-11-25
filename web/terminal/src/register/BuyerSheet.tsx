// "Bill to" (Phase 20 Task 36d1, ADR-633, 8; ADR-638): who the bill is to,
// taken before the payment that issues the invoice. A name; the buyer's tax
// number under the word the order sends for one, where it sends one; an
// address of a few lines. The same sheet changes the buyer or takes them
// off. Nothing is checked here: the server holds the number to its check
// digit and says what is wrong, and its words go under the box they are
// about. A bill that can no longer take a buyer says why in place of the
// boxes.

import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from "react";
import type { Buyer, OrderResponse } from "../../../shared/api-types";
import { buyerLines } from "../../../shared/buyer-lines";
import { Button, Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { fieldClass, inputClass } from "../../../shared/ui/field";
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
  const form = useRef<HTMLFormElement>(null);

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
  };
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
        <Button type="submit" form={formId} variant="primary" size="charge" disabled={!named || !changed || busy}>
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
            />
          )}
        </Box>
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
                onChange={(e) => type("registration", e.target.value)}
                // Kept in capitals by the server: shown as it will be kept.
                className={cx(inputClass, "uppercase")}
              />
            )}
          </Box>
        )}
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
