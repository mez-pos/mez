// What the venue adds to its receipts and credit notes, with a sample receipt
// laid out at the printer's width as it is typed (backoffice-settings.md, "Receipt").

import { useState } from "react";
import type { ReceiptRequest, ReceiptResponse } from "../../../shared/api-types";
import { CheckField, Choice, Field, inputClass } from "../FormFields";
import { logoIdentity } from "./logo-logic";
import { ReceiptPaper } from "./ReceiptPaper";
import { PAPERS, paperByKey, type PaperKey } from "../paper-logic";
import {
  PREVIEW_DOCUMENTS,
  previewPaperFrom,
  receiptChanged,
  receiptFormFrom,
  receiptPreviewKey,
  receiptProblem,
  receiptProblemOf,
  toPreviewInput,
  toReceiptInput,
  type PreviewDocument,
  type ReceiptForm,
} from "./receipt-logic";
import { SectionCard } from "./SectionCard";
import { useSectionDraft } from "./use-section-draft";
import { usePreview } from "./use-preview";
import type { ReceiptApi } from "./use-shifts";

export interface ReceiptCardProps {
  receipt: ReceiptResponse;
  api: Pick<ReceiptApi, "save" | "preview">;
  onDirty: (dirty: boolean) => void;
}

export function ReceiptCard({ receipt, api, onDirty }: ReceiptCardProps) {
  const limits = { maxLines: receipt.max_lines, maxChars: receipt.max_line_chars };
  const d = useSectionDraft({
    saved: receiptFormFrom(receipt),
    changed: receiptChanged,
    check: (f) => receiptProblem(f, limits),
    send: (f) => api.save(toReceiptInput(f) satisfies ReceiptRequest).then(receiptFormFrom),
    problemOf: receiptProblemOf,
    onDirty,
  });
  const { form, busy } = d;
  const set = (patch: Partial<ReceiptForm>) => d.update((f) => ({ ...f, ...patch }));
  const [paper, setPaper] = useState(() => previewPaperFrom(receipt));
  const [shows, setShows] = useState<PreviewDocument>("invoice");

  const clientProblem = receiptProblem(form, limits);
  const preview = usePreview({
    active: true,
    input: clientProblem ? null : toPreviewInput(form, paper, shows),
    missing: clientProblem?.message ?? "",
    // A new or removed logo changes the sample: it is asked for again.
    key: `${receiptPreviewKey(form, paper, shows)}|${logoIdentity(receipt.logo)}`,
    ask: api.preview,
  });

  return (
    <SectionCard
      title="Receipt"
      saves="receipt"
      description="What the receipt and the credit note say beyond what your tax profile requires. That always prints: the name, registration, number, date, tax and total."
      dirty={d.dirty}
      busy={busy}
      saved={d.done}
      error={d.footerError}
      onSave={d.save}
      onDiscard={d.discard}
    >
      <Field
        label="Under the venue's name"
        hint={`One line per row, up to ${limits.maxLines} lines of ${limits.maxChars} characters: a website, opening hours. The address and phone are the Venue card's, and print above these. The printer prints plain letters and digits: accents print without them, and other scripts cannot be printed yet.`}
        error={d.on("header")}
      >
        {(id, aria) => (
          <textarea
            id={id}
            {...aria}
            className={`${inputClass} min-h-28 py-3`}
            rows={3}
            value={form.header}
            disabled={busy}
            spellCheck={false}
            onChange={(e) => set({ header: e.target.value })}
          />
        )}
      </Field>
      <Field label="At the bottom" hint="Thanks, the Wi-Fi password, opening hours. Same limits." error={d.on("footer")}>
        {(id, aria) => (
          <textarea
            id={id}
            {...aria}
            className={`${inputClass} min-h-28 py-3`}
            rows={3}
            value={form.footer}
            disabled={busy}
            spellCheck={false}
            onChange={(e) => set({ footer: e.target.value })}
          />
        )}
      </Field>

      <div className="flex flex-col">
        <p className="text-base font-semibold">Print</p>
        <CheckField
          label="The code at the foot"
          hint="Where guests reach the venue from outside, the e-bill's QR, so they keep the bill on their phone; otherwise the number as a barcode, so a refund can scan the guest's copy."
          checked={form.barcode}
          disabled={busy}
          onChange={(barcode) => set({ barcode })}
        />
        <CheckField
          label="The order reference"
          hint="The order's id under the date. The table number always prints."
          checked={form.orderRef}
          disabled={busy}
          onChange={(orderRef) => set({ orderRef })}
        />
        <CheckField
          label="The choices under each item"
          hint="Oat milk, extra hot, and the like."
          checked={form.modifiers}
          disabled={busy}
          onChange={(modifiers) => set({ modifiers })}
        />
      </div>

      <div className="flex flex-col gap-3 rounded border border-line bg-sunken p-4">
        <p className="text-meta font-semibold uppercase text-fg-muted">Preview</p>
        <Choice
          label="Paper"
          value={paper.key}
          options={PAPERS.map((p) => ({ value: p.key, label: p.label }))}
          onChange={(v: PaperKey) => setPaper(paperByKey(v))}
          error={null}
        />
        <Choice label="Shows" value={shows} options={PREVIEW_DOCUMENTS} onChange={(v: PreviewDocument) => setShows(v)} error={null} />
        <div aria-live="polite">
          {preview.state === "ok" && <ReceiptPaper preview={preview.value} />}
          {preview.state === "loading" && <p className="text-base text-fg-muted">Laying out a sample receipt</p>}
          {preview.state === "error" && <p className="text-base text-fg-2">No preview yet: {preview.message}</p>}
        </div>
        <p className="text-sm text-fg-muted">
          A sample bill laid out by the same code that prints a real one. The venue's name, tax details and next invoice number are real; the items and amounts
          are made up.
        </p>
      </div>
    </SectionCard>
  );
}
