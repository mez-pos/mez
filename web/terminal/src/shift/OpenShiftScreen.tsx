// Open the shift (D02, T03): the first thing of the cashier's day. The drawer
// is counted into a float, the float is the shift's opening figure, and the
// order screen follows. The float and the button that opens with it stay in
// the card's foot, in view at any size; the shift's details and anything sold
// out sit beside it, so what matters before service is in view (ADR-150).
//
// Left out because the server cannot do them, or a rule forbids: the expected
// figure from the last close (the count is blind, ADR-094), a note for the
// manager, the shift's window, who else is on the floor, the low-stock count.

import { LockIcon, UnlockIcon } from "lucide-react";
import { useState } from "react";
import { formatMoney } from "../../../shared/money";
import { Button, Card, useToast } from "../../../shared/ui";
import { printingWords } from "../print/print-queue";
import { usePrintJobs } from "../print/use-print-jobs";
import { FloatCount, FloatTotal } from "./FloatCount";
import { countedTotal, emptyFloat, floatRequest, type FloatCounted } from "./open-shift-logic";
import { ShiftDetailsCard, ShiftStage, SoldOutCard, type DetailRow } from "./ShiftStage";
import type { ShiftCommands } from "./use-shift";

interface OpenShiftScreenProps {
  currency: string;
  open: ShiftCommands["open"];
  details: readonly DetailRow[];
  soldOut: { title: string; body: string } | null;
  /** Where the menu is changed, for someone who may; null for someone who may not. */
  menuHref: string | null;
  /** The Z-report this till's close just issued, if any. */
  lastZ: number | null;
  onViewZ: () => void;
  /** Back to the sign-in screen. */
  onCancel: () => void;
}

export function OpenShiftScreen({ currency, open, details, soldOut, menuHref, lastZ, onViewZ, onCancel }: OpenShiftScreenProps) {
  const [counted, setCounted] = useState<FloatCounted>(emptyFloat);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const toast = useToast();
  // The report prints on the receipt printer: said only where there is one (TBS-28).
  const { receiptPrinter } = usePrintJobs();

  // Null while the amount typed is not one: nothing is sent as a guessed zero.
  const float = floatRequest(currency, counted);
  const submit = async () => {
    if (!float) return;
    setBusy(true);
    setError(null);
    try {
      await open(float);
      toast(`The shift is open with ${formatMoney(float.total)}.`, { tone: "success" });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <ShiftStage
      main={
        <>
          <h1 className="text-title leading-tight font-title">Open the shift</h1>
          <p className="mt-1 text-base text-fg-2">Count the cash in the drawer before the first sale. It becomes the shift&rsquo;s opening float.</p>
          {lastZ !== null && lastZ > 0 && (
            <Card className="mt-6 flex flex-wrap items-center justify-between gap-4">
              <p className="text-base">
                <span className="font-semibold">Z-report {lastZ} issued.</span> {printingWords(receiptPrinter)}
              </p>
              <Button onClick={onViewZ}>View the report</Button>
            </Card>
          )}
          <div className="mt-5 short:mt-4">
            <FloatCount currency={currency} value={counted} onChange={setCounted} disabled={busy} />
          </div>
          {/* The foot stays in view while the notes scroll under it (ADR-381): the float and the button that
              opens with it are never below the fold (T03). It runs to the card's edges, over the padding
              ShiftStage gives the card (p-6). */}
          <div className="sticky bottom-0 -mx-6 -mb-6 mt-5 rounded-b-card border-t border-line bg-raised px-6 pt-4 pb-6 short:pt-3 short:pb-4">
            {error && (
              <p role="alert" className="mb-3 text-base text-danger">
                {error}
              </p>
            )}
            {/* One row where the total and both buttons fit; otherwise the buttons wrap under the total. */}
            <div className="flex flex-wrap items-center gap-3">
              <FloatTotal currency={currency} total={countedTotal(currency, counted)} className="grow" />
              <div className="flex grow flex-wrap gap-3">
                <Button size="charge" className="grow sm:w-40 sm:grow-0" disabled={busy} onClick={onCancel}>
                  <LockIcon aria-hidden="true" size={19} />
                  Lock
                </Button>
                {/* What it commits, in its words (T03): the figure is the one recorded. */}
                <Button variant="primary" size="charge" className="grow" disabled={busy || float === null} onClick={() => void submit()}>
                  <UnlockIcon aria-hidden="true" size={19} />
                  {float === null ? (
                    "Open the shift"
                  ) : (
                    // Shorter on a phone's width, where the whole would run past the card (it cannot wrap).
                    // One span: the button is a flex row with a gap, which would part the figure from its words.
                    <span>
                      <span className="sm:hidden">Open with</span>
                      <span className="hidden sm:inline">Open the shift with</span> {formatMoney(float.total)}
                    </span>
                  )}
                </Button>
              </div>
            </div>
          </div>
        </>
      }
      aside={
        <>
          <ShiftDetailsCard rows={details} />
          {soldOut && <SoldOutCard title={soldOut.title} body={soldOut.body} menuHref={menuHref} />}
        </>
      }
    />
  );
}
