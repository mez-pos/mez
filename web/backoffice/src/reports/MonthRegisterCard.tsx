// A month's tax register (EB-16, Phase 20 Task 48c, ADR-672): every
// invoice and credit note issued in a calendar month on the venue's clock,
// from every shift, built when asked, beside the shift's own files. What an
// accountant files a month's return from.

import { useId, useState } from "react";
import type { MonthExportResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Button, Card, useToast } from "../../../shared/ui";
import { inputClass } from "../../../shared/ui/field";
import { useVenueClock } from "../../../shared/use-venue";
import { venueDay } from "../../../shared/venue-clock";
import { saveFile } from "../save-file";
import { recentMonths } from "./zlist-logic";

export function MonthRegisterCard() {
  const store = useAuthStore();
  const toast = useToast();
  const { timezone } = useVenueClock();
  const months = recentMonths(venueDay(new Date(), timezone));
  // What was chosen; until then this month on the venue's calendar, read again once the venue is known.
  const [chosen, setMonth] = useState<string | null>(null);
  const month = chosen ?? months[0]?.value ?? "";
  const [busy, setBusy] = useState(false);
  const titleId = useId();
  const pickId = useId();

  const download = async () => {
    setBusy(true);
    try {
      const got = await store.api.get<MonthExportResponse>(`/api/v1/exports/tax-register/${encodeURIComponent(month)}`);
      saveFile(got.filename, got.text, got.content_type);
    } catch (err) {
      toast(`Couldn't make the month's register: ${err instanceof Error ? err.message : String(err)}`, { tone: "warning" });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card padding="lg" role="region" aria-labelledby={titleId} className="flex min-w-0 flex-col gap-3">
      <h2 id={titleId} className="text-base font-semibold">
        A month&apos;s tax register
      </h2>
      <p className="text-sm text-fg-2">
        Every invoice and credit note issued in the month, on the venue&apos;s calendar, from every shift: what a month&apos;s return is filed from. Each
        shift&apos;s own register is under its report.
      </p>
      <div className="flex flex-wrap items-end gap-3">
        <label htmlFor={pickId} className="flex min-w-0 flex-1 flex-col gap-1.5 text-sm font-semibold">
          Month
          <select id={pickId} className={`${inputClass} text-base font-normal`} value={month} disabled={busy} onChange={(e) => setMonth(e.target.value)}>
            {months.map((m) => (
              <option key={m.value} value={m.value}>
                {m.label}
              </option>
            ))}
          </select>
        </label>
        <Button disabled={busy || month === ""} onClick={() => void download()}>
          {busy ? "Making the file" : "Download"}
        </Button>
      </div>
    </Card>
  );
}
