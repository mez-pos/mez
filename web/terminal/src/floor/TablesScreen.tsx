// The tables screen (T12, Phase 19 Task 11a, ADR-440): the floor across the
// width, with the areas, the tables by state and the way to look at them
// (the plan or the list) along its head; the table picked on the right
// (below xl, over the floor's right edge, and only once one is picked). A tap
// picks a table; the panel seats a party at it, shows its order, sends it,
// settles it. Moving a party and joining tables start from the panel's More
// Actions and turn the next taps into steps of that, until Done (ADR-088).
// The day's bills are the top bar's, so the floor keeps no sidebar.
//
// Below 900px wide, a tablet held upright (Phase 19 Task 22b4), the tables
// open on the list, the plan still a choice, and the table picked opens under
// it across the width rather than over its right edge.

import { LayoutGridIcon, ListIcon, type LucideIcon } from "lucide-react";
import { useState } from "react";
import { useLocation, useSearch } from "wouter";
import type { LiveTableResponse } from "../../../shared/api-types";
import { useAuth } from "../../../shared/auth/use-auth";
import { Button, EmptyState, InboxIcon, useToast } from "../../../shared/ui";
import { backOffice } from "../shell/nav-logic";
import { useClock } from "../../../shared/use-clock";
import { failureOf, wordsOf } from "../register/order-messages";
import { route } from "../shell/routes";
import { useTerminal } from "../shell/terminal-context";
import { useUpright } from "../shell/widths";
import { FloorCounts, FloorPlan } from "./FloorPlan";
import {
  areaCounts,
  areaToShow,
  areasShown,
  beginMode,
  idle,
  listRows,
  modeText,
  panelTitle,
  partyTable,
  seatTakenWords,
  stepMode,
  tableInSearch,
  tablesView,
  type TablesView,
  type AreaChoice,
  type Mode,
} from "./floor-logic";
import { TableList } from "./TableList";
import type { JoinAsk } from "./join-logic";
import { JoinOrderSheet } from "./JoinOrderSheet";
import type { PartyMode } from "./TableOrderView";
import { TablePanel } from "./TablePanel";
import { cx } from "../../../shared/ui/cx";
import { radioGroup } from "../../../shared/ui/radio-group";
import { segmentClass, segmentTrack } from "./segment";

export function TablesScreen() {
  const auth = useAuth();
  const floorHref = auth.kind === "signed_in" && auth.permissions.includes("settings.edit") ? backOffice.floor : null;
  const { floor, ticket, names, wanting } = useTerminal();
  const [, navigate] = useLocation();
  const toast = useToast();
  // The plan, or upright the list, until a person chooses (tablesView).
  const upright = useUpright();
  const [chosen, setChosen] = useState<TablesView | null>(null);
  const view = tablesView(chosen, upright);
  // A waiter's card leads here with its table named: it starts picked, in its
  // own area (every area, if the floor has not been read yet).
  const linked = tableInSearch(useSearch());
  const [areaChoice, setAreaChoice] = useState<AreaChoice>(() =>
    linked === null ? null : (floor.data?.tables.find((t) => t.id === linked)?.area_id ?? "all"),
  );
  const [selectedId, setSelectedId] = useState<number | null>(linked);
  const [mode, setMode] = useState<Mode>(idle);
  // A table with guests tapped in Join: asked about before anything is sent (ADR-644, 14).
  const [ask, setAsk] = useState<JoinAsk | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const now = useClock(30_000);
  const lateAfter = ticket.open?.late_after_minutes ?? 20;

  const data = floor.data;
  const tables = data?.tables ?? [];
  const areas = data ? areasShown(data, areaChoice) : [];
  const shown = data ? listRows(data, areas) : [];
  const found = tables.find((t) => t.id === selectedId);
  // The party's own table, even if the one picked was joined to it since.
  const selected = found ? partyTable(found, tables) : null;
  const banner = modeText(mode);
  const party = mode.kind === "move" ? mode.from : mode.kind === "join" ? mode.to : null;
  // While moving or joining, the tile outlined is the party's, not the panel's.
  const picked = mode.kind === "idle" ? selectedId : (party?.id ?? null);

  /** A tap while Move, Join or Part is on: the mode decides, the server does. */
  const tapInMode = (t: LiveTableResponse) => {
    const step = stepMode(mode, t, names);
    setMode(step.mode);
    setError(step.refused ?? null);
    if (step.ask) setAsk(step.ask);
    const action = step.action;
    if (!action) return;
    setBusy(true);
    floor
      .act(action)
      .then(() => {
        // The panel follows the party to its new table.
        if (action.kind === "move") setSelectedId(action.to);
      })
      .catch((err: unknown) => setError(wordsOf(err)))
      .finally(() => setBusy(false));
  };

  const tap = (t: LiveTableResponse) => {
    // A move on its way to the server decides where the panel goes next.
    if (busy) return;
    if (mode.kind !== "idle") {
      tapInMode(t);
      return;
    }
    setError(null);
    setSelectedId(partyTable(t, tables).id);
  };

  /** Move and Join start from the table in the panel: its first tap is made. */
  const startMode = (kind: PartyMode) => {
    if (kind === "part") {
      setMode({ kind: "part" });
      setError(null);
      return;
    }
    if (!selected) return;
    const step = beginMode(kind, selected, names);
    setMode(step.mode);
    setError(step.refused ?? null);
  };

  const body = () => {
    if (floor.loading) return <p className="py-12 text-center text-base text-fg-muted">Loading the floor</p>;
    if (!data) return <EmptyState icon={<InboxIcon />} line={failureOf(floor.error)} action={{ label: "Try again", onClick: floor.refetch }} />;
    if (tables.length === 0) {
      return (
        <EmptyState
          icon={<InboxIcon />}
          line={floorHref ? "No tables yet." : "No tables yet. A manager lays out the floor in the back office, under Floor plan."}
          {...(floorHref ? { action: { label: "Lay out the floor", href: floorHref } } : {})}
        />
      );
    }
    const shared = { data, areas, now, lateAfter, names, picked, onTap: tap, wanting };
    return view === "plan" ? <FloorPlan {...shared} /> : <TableList {...shared} />;
  };

  return (
    // Relative: below xl the panel lies over the floor rather than beside it (TablePanel); upright, under it.
    <div className="relative flex min-w-0 flex-1 upright:flex-col">
      <section aria-label="Floor" className="flex min-h-0 min-w-0 flex-1 flex-col gap-4 px-4 py-4 short:gap-3 short:py-3 xl:px-5 2xl:px-6 2xl:py-5">
        {/* The screen's name for a screen reader, as the nav says it; the floor speaks for itself to the eye (TECH-27). */}
        <h1 className="sr-only">Tables</h1>
        {data && tables.length > 0 && (
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            {data.areas.length > 1 && (
              <AreaControl
                areas={data.areas}
                counts={areaCounts(data)}
                chosen={areaChoice === "all" ? "all" : areaToShow(data, areaChoice)}
                onChoose={setAreaChoice}
              />
            )}
            {/* The tables shown, by state, as the list's bars count them: one free count (TBS-14). It is the legend too.
                Below 1536 it is a slim line of its own under the controls, so the head never takes two rows of them. */}
            <div className="max-2xl:order-last max-2xl:basis-full 2xl:ml-auto">
              <FloorCounts tables={shown} />
            </div>
            <div className="ml-auto 2xl:ml-0">
              <ViewControl view={view} onView={setChosen} />
            </div>
          </div>
        )}

        {banner && (
          <div role="status" className="flex flex-wrap items-center gap-tap-gap rounded border border-accent bg-selected px-4 py-2 text-accent-text">
            <p className="flex-1 text-base font-semibold">{banner}</p>
            <Button
              variant="primary"
              onClick={() => {
                setMode(idle);
                setError(null);
              }}
            >
              Done
            </Button>
          </div>
        )}
        {error && (
          <p role="alert" className="text-base text-danger">
            {error}
          </p>
        )}

        {body()}
      </section>

      <TablePanel
        table={selected}
        title={selected ? panelTitle(selected, tables) : ""}
        now={now}
        lateAfter={lateAfter}
        tickets={ticket.open?.orders ?? []}
        onSeat={async (t, covers, thenOrder) => {
          // Seating puts the party's order in front. "Seat and order" goes on
          // to the menu with it; plain Seat stays on the floor, and waits for
          // the floor so Seat is shut until the table reads seated: a second
          // tap would open a second order at it.
          try {
            await ticket.seat({ channel: "counter", table_id: t.id, covers });
          } catch (err) {
            const taken = seatTakenWords(err, t.name);
            if (!taken) throw err;
            // Seated at another till since this floor was read (EC-10): the
            // floor is read again, so the panel shows that party, and says why.
            toast(taken, { tone: "warning" });
            await floor.refresh();
            return;
          }
          if (thenOrder) navigate(route.order);
          else await floor.refresh();
        }}
        onClear={(t) => floor.clear(t.id)}
        onRelease={(t) => floor.release(t.id)}
        onAddItems={async (orderId, held) => {
          if (held) await ticket.resume(orderId);
          else ticket.switchTo(orderId);
          navigate(route.order);
        }}
        onSettle={(orderId) => navigate(route.pay(orderId))}
        onMode={startMode}
        sendWaits={(orderId) => ticket.orderId === orderId && ticket.pending.length > 0}
        onClose={() => setSelectedId(null)}
        stepAside={mode.kind !== "idle"}
      />
      {ask && (
        <JoinOrderSheet
          // A second table asked about is a new question, never the first one's answer.
          key={`${ask.bill.id}:${ask.goes.id}`}
          ask={ask}
          onJoin={(key) => floor.act({ kind: "joinOrder", orderId: ask.bill.orders[0] ?? "", order: ask.goes.orders[0] ?? "" }, key)}
          onStale={() => void floor.refresh()}
          onClose={() => setAsk(null)}
        />
      )}
    </div>
  );
}

interface AreaControlProps {
  areas: readonly { id: number; name: string }[];
  counts: ReadonlyMap<number, number>;
  chosen: number | "all" | null;
  onChoose: (choice: AreaChoice) => void;
}

/** The areas, with how many tables each has, and All areas last (T12). */
function AreaControl({ areas, counts, chosen, onChoose }: AreaControlProps) {
  const options: readonly { id: number | "all"; name: string; count?: number }[] = [
    ...areas.map((a) => ({ ...a, count: counts.get(a.id) ?? 0 })),
    { id: "all", name: "All areas" },
  ];
  return (
    <div role="radiogroup" {...radioGroup} aria-label="Areas" className={cx("flex flex-wrap", segmentTrack)}>
      {options.map((a) => (
        <button
          key={a.id}
          type="button"
          role="radio"
          aria-checked={a.id === chosen}
          aria-label={a.count === undefined ? a.name : `${a.name}, ${a.count} ${a.count === 1 ? "table" : "tables"}`}
          onClick={() => onChoose(a.id)}
          className={segmentClass(a.id === chosen)}
        >
          {a.name}
          {a.count !== undefined && <span className={cx("tabular-nums", a.id === chosen ? "opacity-80" : "text-fg-3")}>{a.count}</span>}
        </button>
      ))}
    </div>
  );
}

const views: readonly { view: TablesView; label: string; icon: LucideIcon }[] = [
  { view: "plan", label: "Floor plan", icon: LayoutGridIcon },
  { view: "list", label: "Table list", icon: ListIcon },
];

/** The plan or the list: two ways to look at the same tables, in the floor's head (T12). */
function ViewControl({ view, onView }: { view: TablesView; onView: (view: TablesView) => void }) {
  return (
    <div role="radiogroup" {...radioGroup} aria-label="Look at the tables as" className={cx("flex shrink-0", segmentTrack)}>
      {views.map(({ view: v, label, icon: Icon }) => (
        <button
          key={v}
          type="button"
          role="radio"
          aria-checked={v === view}
          aria-label={label}
          title={label}
          onClick={() => onView(v)}
          className={segmentClass(v === view)}
        >
          <Icon aria-hidden="true" size={19} />
        </button>
      ))}
    </div>
  );
}
