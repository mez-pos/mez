// A Z-report on screen (D23), shared by the order screen's close and the back
// office. The slip of paper beside it is the design's; the sections are the
// report in full, which the design does not draw and the back office has
// (rebuild.md, rule 4). It shows the stored document as it was issued; every
// figure is the document's.

import type { ReactNode } from "react";
import type { Money as Amount, ZReportResponse } from "../api-types";
import { Button, Meta, Money } from "../ui";
import { useVenue, useVenueClock } from "../use-venue";
import { dayText, venueDateTime } from "../venue-clock";
import { cx } from "../ui/cx";
import { GroupTable, Pair, Row, Section } from "./ZTables";
import { ZPaper } from "./ZPaper";
import { taxAmount, taxOn, taxRow, taxRows } from "./layout";
import {
  approvedTips,
  packingSold,
  balanceRows,
  carriedText,
  changeLabel,
  crossedDayText,
  channelName,
  clockText,
  restoredText,
  differenceWords,
  methodName,
  moveLines,
  rateText,
  serviceName,
  staffName,
  taxNote,
} from "./zreport-logic";

interface ZReportViewProps {
  z: ZReportResponse;
  /** Beside the title: Print a copy, and the way back. */
  actions?: ReactNode;
  /** Opens another report: the one that replaced this, or the one this corrects (ADR-670). */
  onOpen?: ((number: number) => void) | undefined;
}

const negate = (a: Amount): Amount => ({ ...a, minor: -a.minor });

export function ZReportView({ z, actions, onOpen }: ZReportViewProps) {
  const r = z.report;
  const d = z.drawer;
  const who = (id: number) => staffName(z.names, id);
  const diff = differenceWords(d.variance);
  const venue = useVenue();
  const clock = useVenueClock();
  const { timezone } = clock;
  // A shift that ran into the next trading day: why the Sales report reads its days differently (EB-13, ADR-671).
  const crossed = crossedDayText(z.shift, clock);
  // A report issued before these were counted has neither (ADR-184, ADR-188).
  const byService = r.by_service ?? [];
  const tipsBy = r.tips_by ?? [];
  const approved = approvedTips(r);
  const packing = packingSold(r);
  const carried = carriedText(z.carried);
  const corrects = z.corrects ?? 0;
  const replacedBy = z.replaced_by ?? 0;
  const changes = z.changes ?? [];
  const moves = d.moves ?? [];
  // Counted at seating; a report from before guests were counted has none (ADR-184).
  const covers: unknown = r.sales.covers;
  const guests = typeof covers === "number" && covers > 0 ? covers : null;

  return (
    <article
      aria-label={`Z-report ${z.number}`}
      className="mx-auto grid w-full max-w-6xl grid-cols-1 items-start gap-4 xl:grid-cols-[minmax(0,1fr)_var(--aside)]"
    >
      <div className="flex min-w-0 flex-col gap-4">
        <header className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 className="font-title text-title leading-tight">Z-report {z.number}</h1>
            <Meta
              className="mt-1"
              items={[
                dayText(z.shift.trading_day),
                `Opened ${clockText(z.shift.opened_at, timezone)}, closed ${clockText(z.shift.closed_at, timezone)}`,
                `Closed by ${who(z.shift.closed_by)}`,
              ]}
            />
          </div>
          {actions && <div className="flex flex-wrap gap-tap-gap">{actions}</div>}
        </header>
        {crossed && (
          <p role="note" className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
            {crossed}
          </p>
        )}
        {/* Restored from the backup during the shift: what it leaves out, and why the drawer may be over (ADR-691). */}
        {(z.restored ?? []).map((x) => (
          <p key={x.at} role="note" className="rounded border border-warning px-4 py-3 text-base">
            <span className="font-semibold">Restored from the backup.</span> {restoredText(x, (iso) => venueDateTime(iso, timezone))}
          </p>
        ))}
        {/* Corrected since: the shift's figures stand in the newer report (EB-12, ADR-670). */}
        {replacedBy > 0 && (
          <div role="note" className="flex flex-wrap items-center justify-between gap-3 rounded border border-warning px-4 py-3 text-base">
            <p>
              <span className="font-semibold">Replaced by Z-report {replacedBy}.</span> A correction: the shift&apos;s figures stand there now.
            </p>
            {onOpen && <Button onClick={() => onOpen(replacedBy)}>Open Z-report {replacedBy}</Button>}
          </div>
        )}
        {corrects > 0 && (
          <div role="note" className="rounded border border-warning px-4 py-3 text-base">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <p>
                <span className="font-semibold">Corrects Z-report {corrects}.</span> {z.reason}
              </p>
              {onOpen && <Button onClick={() => onOpen(corrects)}>Open Z-report {corrects}</Button>}
            </div>
            {/* What it changed against the report it corrects, figure by figure (ADR-670). */}
            {changes.length === 0 ? (
              <p className="mt-2 text-sm text-fg-2">No sales, category, channel, staff, item, payment or tip figure changed.</p>
            ) : (
              <section aria-label="What changed" className="mt-2">
                <dl className="flex flex-col gap-1 text-sm">
                  {changes.map((c, i) => (
                    <div key={`${c.kind}-${c.name}-${i}`} className="flex flex-wrap items-baseline justify-between gap-x-3">
                      <dt className="text-fg-2">{changeLabel(c)}</dt>
                      <dd className="tabular-nums">
                        <Money amount={c.was} tone="muted" /> <span className="text-fg-muted">to</span> <Money amount={c.now} />
                      </dd>
                    </div>
                  ))}
                </dl>
              </section>
            )}
          </div>
        )}

        <Section title="Sales">
          <Pair label="Bills" value={String(r.sales.bills)} />
          {guests !== null && <Pair label="Guests" value={String(guests)} />}
          <Row label="Gross" amount={r.sales.gross} />
          {packing && <Row label="Of which packing" count={packing.count} amount={packing.amount} tone="muted" />}
          <Row label="Discounts" count={r.discounts.count} amount={negate(r.sales.discounts)} />
          <Row label="Net" amount={r.sales.net} />
          <Row label="Taxable value" amount={r.sales.taxable} />
          <Row label="Tax" amount={r.sales.tax} />
          <Row label="Total" amount={r.sales.total} strong />
          {r.credit_notes.count > 0 && (
            <>
              <Row label="Less credit notes" count={r.credit_notes.count} amount={negate(r.credit_notes.amount)} />
              <Row label="Net sales" amount={r.sales.net_of_credits} strong />
            </>
          )}
          <Pair label="Invoices issued" value={String(r.invoices.count)} />
          {r.invoices.count > 0 && <Pair label="First to last" value={`${r.invoices.first ?? ""} to ${r.invoices.last ?? ""}`} />}
          {/* Not closed with the shift: they went on into the next one (ADR-384). */}
          {carried && <Pair label="Open orders carried" value={carried} />}
        </Section>

        {r.taxes.length > 0 && (
          <Section title="Tax">
            {/* Narrow, a row's taxable value goes under its name (RB-11, ADR-728). */}
            <div className={taxRows}>
              {r.taxes.map((t) => (
                <div key={`${t.name}-${t.rate}`} className={taxRow}>
                  <span>
                    {t.name} {rateText(t.rate)}
                  </span>
                  <span className={taxOn}>
                    <span className="text-sm text-fg-muted">on</span> <Money amount={t.taxable} tone="muted" />
                  </span>
                  <Money amount={t.amount} className={taxAmount} />
                </div>
              ))}
            </div>
            {taxNote(r.credit_notes.count) && <p className="mt-2 text-sm text-fg-muted">{taxNote(r.credit_notes.count)}</p>}
          </Section>
        )}

        <GroupTable title="By category" groups={r.by_category} unit="Units" />
        <GroupTable title="By channel" groups={r.by_channel} unit="Bills" name={(g) => channelName(g.key)} />
        <GroupTable title="By how it was served" groups={byService} unit="Bills" name={(g) => serviceName(g.key)} />
        <GroupTable title="By staff" groups={r.by_staff} unit="Bills" />
        <GroupTable title="By item" groups={r.by_item} unit="Units" fold={10} />

        <Section title="Payments">
          {r.payments.map((p) => (
            <div key={p.method} className="border-b border-line py-1 last:border-b-0">
              <Row label={methodName(p.method)} count={p.count} amount={p.net} strong />
              {p.voided.minor > 0 && <Row label="Voided" amount={negate(p.voided)} tone="muted" />}
              {p.refunded.minor > 0 && <Row label="Refunded" amount={negate(p.refunded)} tone="muted" />}
            </div>
          ))}
          {r.payments.length === 0 && <p className="text-base text-fg-muted">No payments in this shift.</p>}
          <Row label="Tips, apart from sales" amount={r.tips} />
          {tipsBy.map((t) => (
            <Row key={t.staff_id} label={`Tips on payments taken by ${who(t.staff_id)}`} count={t.count} amount={t.amount} tone="muted" />
          ))}
          {approved && <Row label="Of them, approved by a manager over the ceiling" count={approved.count} amount={approved.amount} tone="muted" />}
          {/* Where payments and sales differ, each part on its own line (EC-6, ADR-549). */}
          {balanceRows(r.balance).map((row) => (
            <Row key={row.label} label={row.label} amount={row.amount} />
          ))}
        </Section>

        <Section title="Exceptions">
          <Row label="Comps" count={r.comps.count} amount={r.comps.amount} />
          <Row label="Voids" count={r.voids.count} amount={r.voids.amount} />
          {r.removed.map((t) => (
            <Row key={t.staff_id} label={`Removed in error by ${who(t.staff_id)}`} count={t.count} amount={t.amount} />
          ))}
          <Row label="Credit notes" count={r.credit_notes.count} amount={r.credit_notes.amount} />
          <Row label="Refunds" count={r.refunds.count} amount={r.refunds.amount} />
          <Pair label="Reprints" value={String(r.reprints)} />
        </Section>

        <Section title="Cash drawer">
          <Row label="Float" amount={d.float} />
          <Row label="Cash in" amount={d.cash_in} />
          <Row label="Cash out" amount={negate(d.cash_out)} />
          <Row label="Cash taken" amount={d.sales.taken} />
          {d.sales.voided.minor > 0 && <Row label="Cash voided" amount={negate(d.sales.voided)} />}
          {d.sales.refunded.minor > 0 && <Row label="Cash refunded" amount={negate(d.sales.refunded)} />}
          <Row label="Expected" amount={d.expected} strong />
          <Row label={`Counted by ${who(d.counted_by)}`} amount={d.counted} />
          <p
            className={cx(
              "border-t border-line pt-2 text-lg font-semibold",
              diff.tone === "danger" && "text-danger",
              diff.tone === "warning" && "text-warning",
              diff.tone === "success" && "text-success",
            )}
          >
            {diff.text}
          </p>
          {d.reason && <blockquote className="border-l-2 border-line pl-4 text-base text-fg-2">{d.reason}</blockquote>}
        </Section>

        {/* Each cash in and out the drawer's two sums make, in the paper's words (RT-19, Phase 20 Task 66).
            A report issued before they were kept has none, and says its sums alone. */}
        {moves.length > 0 && (
          <Section title="Cash in and out">
            <ul className="flex flex-col">
              {moves.map((m, i) => {
                const l = moveLines(m, z.names, timezone);
                return (
                  <li key={`${m.at}-${i}`} className="border-b border-line py-1 last:border-b-0">
                    <Row label={l.head} amount={l.amount} />
                    <p className="text-base break-words">{l.reason}</p>
                    <p className="text-sm text-fg-2">{l.who}</p>
                  </li>
                );
              })}
            </ul>
          </Section>
        )}
      </div>
      <ZPaper z={z} venueName={venue?.name ?? null} className="xl:sticky xl:top-0" />
    </article>
  );
}
