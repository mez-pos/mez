// A closed shift's tips (docs/design/screens/tips.md): who shares them,
// their hours when the rule needs them, each share as the server works it
// out, and pooling once. Every share on screen is the server's. The tables
// are the back office's (44px rows, 13px cells); a row with an hours field
// in it is 52px, the field's 40 and the cell's padding (Phase 19 Task 18c1).

import { useState } from "react";
import type { TipPoolResponse } from "../../../shared/api-types";
import { Button, Confirm, EmptyState, InboxIcon, Meta, Money, useToast } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { AtTheVenue } from "../../../shared/shell/AtTheVenue";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { clockText } from "../../../shared/zreport/zreport-logic";
import { membersOf, poolWords, ruleWords, startingRows, tipProblem, type Row } from "./tips-logic";
import { useTipPreview, useTips } from "./use-tips";
import { fieldClass } from "../../../shared/ui/field";
import { cellClass, headCellClass, numericClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";

// The tables sit in the page's column and line up with its words: no inset at either end.
const edge = "first:pl-0 last:pr-0";

interface TipsScreenProps {
  shiftId: number;
  onBack: () => void;
}

export function TipsScreen({ shiftId, onBack }: TipsScreenProps) {
  const { pool, staff, commit } = useTips(shiftId);
  const away = useAway();
  const back = (
    <Button variant="ghost" onClick={onBack}>
      The Z-report
    </Button>
  );
  if (pool.isPending || staff.isPending) return <p className="text-base text-fg-muted">Loading the tips</p>;
  if (pool.isError || staff.isError) {
    return (
      <div className="flex flex-col items-start gap-4">
        <EmptyState
          icon={<InboxIcon />}
          line={tipProblem(pool.error ?? staff.error, "even")}
          action={{ label: "Try again", onClick: () => void (pool.refetch(), staff.refetch()) }}
        />
        {back}
      </div>
    );
  }
  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-6">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="font-title text-title leading-tight">Tips</h1>
          <Meta className="mt-1" items={[ruleWords(pool.data.rule)]} />
        </div>
        {back}
      </header>
      <p className="flex items-baseline justify-between border-b border-line pb-3">
        <span className="font-title text-xl">In tips</span>
        <Money amount={pool.data.total} variant="total" />
      </p>
      {pool.data.total.minor === 0 && <p className="text-base text-fg-muted">No tips were taken in this shift.</p>}
      {/* Nothing to share or record: no pool is offered of a shift that took no tips (BO-41). */}
      {pool.data.total.minor === 0 && !pool.data.pooled ? null : pool.data.pooled ? (
        <Pooled pool={pool.data} />
      ) : away ? (
        <AtTheVenue>Tips are pooled at the venue.</AtTheVenue>
      ) : (
        <Choose shiftId={shiftId} pool={pool.data} staffList={staff.data} commit={commit} />
      )}
    </div>
  );
}

interface ChooseProps {
  shiftId: number;
  pool: TipPoolResponse;
  staffList: Parameters<typeof startingRows>[1];
  commit: ReturnType<typeof useTips>["commit"];
}

function Choose({ shiftId, pool, staffList, commit }: ChooseProps) {
  const [rows, setRows] = useState<Row[]>(() => startingRows(pool, staffList));
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const toast = useToast();
  const members = membersOf(rows);
  const preview = useTipPreview(shiftId, members, true);
  // A change to who is in, or their hours, is a new try: the last refusal goes.
  const set = (i: number, next: Partial<Row>) => {
    setRows((rs) => rs.map((r, j) => (j === i ? { ...r, ...next } : r)));
    setError(null);
  };
  const shareOf = (id: string) => preview.data?.members.find((m) => m.staff_id === id && m.in_pool)?.share;
  const tookOf = (id: string) => pool.members.find((m) => m.staff_id === id)?.taken ?? { ...pool.total, minor: 0 };
  const hours = pool.rule === "hours";
  // Kept by whoever took them: the takers are in by the rule, with no one to add or leave out (Phase 19 Task 18c2).
  const kept = pool.rule === "kept";
  const count = members?.length ?? 0;
  const words = poolWords(pool.rule, pool.total, count);
  const problem =
    members === null
      ? "Hours are whole hours and 0 to 59 minutes."
      : count === 0 && !kept
        ? "Put at least one person in the pool."
        : preview.isError
          ? tipProblem(preview.error, pool.rule)
          : null;

  const pool_ = async () => {
    if (!members) return;
    setBusy(true);
    try {
      await commit(members);
      toast(words.done, { tone: "success" });
    } catch (err) {
      setError(tipProblem(err, pool.rule));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section aria-label={kept ? "Who keeps the tips" : "Who shares the tips"} className="flex flex-col gap-4">
      <ScrollBox label="The tips by person" ground="page">
        <table aria-label="The tips by person" className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Name
              </th>
              {!kept && (
                <th scope="col" className={cx(headCellClass(), edge)}>
                  In the pool
                </th>
              )}
              {hours && (
                <th scope="col" className={cx(headCellClass(), edge)}>
                  Hours worked
                </th>
              )}
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Took
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Share
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r, i) => {
              const share = shareOf(r.staffId);
              return (
                <tr key={r.staffId} className={rowClass}>
                  <td className={cx(cellClass, edge, "font-semibold")}>{r.name}</td>
                  {!kept && (
                    <td className={cx(cellClass, edge)}>
                      {/* A box ticked and the word, not an ink fill a row: Pool the tips is the screen's one ink (tokens.md, BO-41). */}
                      <label className="flex min-h-tap w-fit cursor-pointer items-center gap-2.5 text-base">
                        <input
                          type="checkbox"
                          aria-label={`${r.name} in the pool`}
                          className="size-5 shrink-0 accent-accent"
                          checked={r.inPool}
                          onChange={(e) => set(i, { inPool: e.target.checked })}
                        />
                        <span aria-hidden="true" className={r.inPool ? "font-semibold" : "text-fg-muted"}>
                          {r.inPool ? "In" : "Out"}
                        </span>
                      </label>
                    </td>
                  )}
                  {hours && (
                    <td className={cx(cellClass, edge)}>
                      {r.inPool && (
                        <span className="flex items-center gap-2">
                          <TimeField label={`${r.name}'s hours`} value={r.hours} onChange={(v) => set(i, { hours: v })} />h
                          <TimeField label={`${r.name}'s minutes`} value={r.minutes} onChange={(v) => set(i, { minutes: v })} />m
                        </span>
                      )}
                    </td>
                  )}
                  <td className={cx(cellClass, edge, numericClass)}>
                    <Money amount={tookOf(r.staffId)} tone="muted" />
                  </td>
                  <td className={cx(cellClass, edge, numericClass)}>
                    {r.inPool && share ? <Money amount={share} /> : <span className="text-fg-muted">–</span>}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ScrollBox>
      {(problem ?? error) && (
        <p role="alert" className="text-base text-danger">
          {error ?? problem}
        </p>
      )}
      <Button
        variant="primary"
        className="self-start"
        disabled={busy || problem !== null || !preview.data || preview.isFetching}
        onClick={() => setConfirming(true)}
      >
        {words.button}
      </Button>
      <Confirm
        open={confirming}
        title={words.button}
        confirmLabel={words.button}
        onClose={() => setConfirming(false)}
        onConfirm={() => {
          setConfirming(false);
          void pool_();
        }}
      >
        <p className="text-base">{words.confirm}</p>
      </Confirm>
    </section>
  );
}

function TimeField({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  return (
    <input
      aria-label={label}
      inputMode="numeric"
      value={value}
      maxLength={2}
      onChange={(e) => onChange(e.target.value.replace(/\D/g, ""))}
      className={cx(fieldClass, "min-h-10 w-14 px-2 text-right text-base")}
    />
  );
}

function Pooled({ pool }: { pool: TipPoolResponse }) {
  const { timezone } = useVenueClock();
  const hours = pool.rule === "hours";
  const weights = pool.rule === "role_weight";
  return (
    <section aria-label="The pool" className="flex flex-col gap-3">
      <ScrollBox label="The pool by person" ground="page">
        <table aria-label="The pool by person" className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Name
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Role
              </th>
              {hours && (
                <th scope="col" className={cx(headCellClass("right"), edge)}>
                  Hours
                </th>
              )}
              {weights && (
                <th scope="col" className={cx(headCellClass("right"), edge)}>
                  Weight
                </th>
              )}
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Took
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Share
              </th>
            </tr>
          </thead>
          <tbody>
            {pool.members.map((m) => (
              <tr key={m.staff_id} className={rowClass}>
                <td className={cx(cellClass, edge)}>
                  <span className="font-semibold">{m.name}</span>
                  {!m.in_pool && <span className="ml-2 text-fg-muted">not in the pool</span>}
                </td>
                <td className={cx(cellClass, edge, "text-fg-2")}>{m.role}</td>
                {hours && (
                  <td className={cx(cellClass, edge, numericClass)}>
                    {Math.trunc(m.minutes / 60)}h {String(m.minutes % 60).padStart(2, "0")}m
                  </td>
                )}
                {weights && <td className={cx(cellClass, edge, numericClass)}>{m.weight}</td>}
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={m.taken} tone="muted" />
                </td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={m.share} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollBox>
      <p className="text-sm text-fg-muted">
        {poolWords(pool.rule, pool.total, 0).when}
        {pool.pooled_at ? ` at ${clockText(pool.pooled_at, timezone)}` : ""}. It can't be changed.
      </p>
    </section>
  );
}
