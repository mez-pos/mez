// A closed shift's export files (zreport.md, ADR-104): the tax register, the
// ledger entries (ADR-673) and the day's sales, each saved from the server as a CSV
// file. Under a report, and beside the day chosen in the list (R2, Phase 19
// Task 18c1): a row each, its name, what it holds, the file and Download.

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { ExportFileResponse, ExportKind, ExportResponse, ExportsResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Button, useToast } from "../../../shared/ui";
import { saveFile } from "../save-file";

const kinds: Readonly<Record<ExportKind, { title: string; what: string }>> = {
  tax_register: { title: "Tax register", what: "Every invoice, then every credit note, in number order, by the columns your tax regime reports." },
  // Named for what it is (EB-16, ADR-673): a CSV Tally does not open as it stands.
  tally: {
    title: "Ledger entries",
    what: "Each invoice and credit note as its debit and credit lines by ledger: what was received, sales by rate, each tax, the round-off. Money taken apart from an invoice, a deposit on a bill still open or a payment voided and taken again, is a voucher of its own. A spreadsheet your accountant maps into Tally's import, not a file Tally opens itself.",
  },
  sales: {
    title: "Day's sales",
    what: "One row per invoice or credit note, with what it was paid by, and a row for money taken on a bill still open or paid in an earlier shift.",
  },
};

/** A size a person reads: "12.4 KB". */
export function sizeText(bytes: number): string {
  if (bytes < 1024) return `${bytes} bytes`;
  return `${(Math.round((bytes / 1024) * 10) / 10).toString()} KB`;
}

/**
 * A file's row, by where the panel is (RB-11, ADR-728). Under a report, a
 * card of its own: below the floor the Tax card's rows give way at, measured
 * on the list, Download goes under the words, and the file's name wraps where
 * it must with its size whole after it. Beside the day chosen, a narrow panel
 * at every width: the name is shortened, never the size.
 */
export const fileRow = {
  report: {
    list: "@container flex flex-col",
    words: "min-w-0 flex-1 leading-tight @max-[24rem]:basis-full",
    file: "text-sm text-fg-2 wrap-anywhere",
    size: "whitespace-nowrap",
  },
  panel: {
    list: "flex flex-col",
    words: "min-w-0 flex-1 leading-tight",
    file: "flex min-w-0 text-sm text-fg-2",
    name: "truncate",
    size: "shrink-0 whitespace-pre",
  },
} as const;

interface ExportsPanelProps {
  shiftId: number;
  /** Its heading's level: 2 under a report, 3 inside the day's panel. */
  level?: 2 | 3;
}

export function ExportsPanel({ shiftId, level = 2 }: ExportsPanelProps) {
  const Heading = level === 2 ? "h2" : "h3";
  const store = useAuthStore();
  const toast = useToast();
  const [busy, setBusy] = useState<number | null>(null);
  const files = useQuery({
    queryKey: ["exports", shiftId],
    queryFn: ({ signal }) => store.api.get<ExportsResponse>(`/api/v1/shift/${shiftId}/exports`, { signal }),
    staleTime: Infinity,
  });

  const download = async (f: ExportFileResponse) => {
    setBusy(f.id);
    try {
      const got = await store.api.get<ExportResponse>(`/api/v1/exports/${f.id}`);
      saveFile(got.filename, got.text, got.content_type);
    } catch (err) {
      toast(`Couldn't download ${f.filename}: ${err instanceof Error ? err.message : String(err)}`, { tone: "warning" });
    } finally {
      setBusy(null);
    }
  };

  return (
    // Inside the day's panel a rule parts it from the tips above; under a report it is a card of its own.
    <section aria-label="Exports" className={level === 3 ? "flex min-w-0 flex-col gap-2 border-t border-line pt-4" : "flex min-w-0 flex-col gap-2"}>
      <Heading className={level === 2 ? "font-title text-xl" : "text-base font-semibold"}>Exports</Heading>
      {files.isPending && <p className="text-sm text-fg-muted">Loading the files</p>}
      {files.isError && <p className="text-sm text-danger">Can't reach the mez server to list the files.</p>}
      {files.data?.files.length === 0 && (
        <p className="text-sm text-fg-muted">This shift has no export files. Shifts closed before exports existed have none.</p>
      )}
      {files.data && files.data.files.length > 0 && (
        <ul className={level === 2 ? fileRow.report.list : fileRow.panel.list}>
          {files.data.files.map((f) => (
            <li key={f.id} className="flex min-h-11 flex-wrap items-center justify-between gap-x-4 gap-y-1 border-b border-line-soft py-1.5 last:border-b-0">
              <div className={level === 2 ? fileRow.report.words : fileRow.panel.words}>
                <p className="text-sm font-semibold">{kinds[f.kind].title}</p>
                {/* What a file holds is said under a report; in the day's narrow panel the name and the file say enough. */}
                {level === 2 && <p className="text-sm text-fg-muted">{kinds[f.kind].what}</p>}
                {level === 2 ? (
                  <p className={fileRow.report.file}>
                    {f.filename} <span className={fileRow.report.size}>· {sizeText(f.size)}</span>
                  </p>
                ) : (
                  <p className={fileRow.panel.file}>
                    <span className={fileRow.panel.name}>{f.filename}</span>
                    <span className={fileRow.panel.size}>
                      {" · "}
                      {sizeText(f.size)}
                    </span>
                  </p>
                )}
              </div>
              <Button size="sm" disabled={busy === f.id} onClick={() => void download(f)}>
                Download
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
