// Move and Join (T06, the till's words since Phase 19 Task 19b): a modal from
// the table's screen. Move takes the party to a free table; Join joins free
// tables to it and lets joined ones go, and for a table with guests of its
// own asks the till's question, "Join T7's order to T4's bill?" (ADR-644, 14).
// The tables are tiles: a free one can be taken, the rest say why not.
//
// Left out: the note that guest QR sessions follow the table (phase 11) and
// "Notify the kitchen of the new table number" (the kitchen's board reads the
// table from the order, so it follows without being told).

import { ArrowLeftRightIcon, ArrowRightIcon, GitMergeIcon, type LucideIcon } from "lucide-react";
import { useState } from "react";
import type { LiveFloorResponse, LiveTableResponse, OrderResponse } from "../../../shared/api-types";
import { Button, Modal, Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { segmentClass, segmentTrack } from "../floor/segment";
import type { FloorAction } from "../floor/floor-logic";
import type { JoinAsk } from "../floor/join-logic";
import { JoinOrderSheet } from "../floor/JoinOrderSheet";
import { wordsOf } from "../register/order-messages";
import { guestsText } from "../register/rail-logic";
import { asksLabel, asksToJoin, canPick, joinHint, moveActions, moveLabel, moveTiles, pickTile, type MoveMode, type MoveTile } from "./move-logic";
import { focusButton } from "../../../shared/ui/focus";

interface MoveTableProps {
  floor: LiveFloorResponse;
  party: LiveTableResponse;
  /** "Table T4 + T7". */
  title: string;
  order: OrderResponse;
  startIn: MoveMode;
  /** With a key, the same request sent again is the same act (use-live-floor). */
  act: (action: FloorAction, idempotencyKey?: string) => Promise<void>;
  /** Reads the floor again: an order the question was of turned out to be gone. */
  refresh: () => void;
  /** Called before a transfer is asked for, with where the party is going. */
  onMoving: (to: number | null) => void;
  onClose: () => void;
}

const modes: readonly { id: MoveMode; label: string; icon: LucideIcon; hint: string }[] = [
  { id: "transfer", label: "Move", icon: ArrowLeftRightIcon, hint: "Choose the destination table" },
  { id: "merge", label: "Join", icon: GitMergeIcon, hint: joinHint },
];

const tileLook = (tile: MoveTile, on: boolean, asks: boolean): string => {
  if (on) return "border-accent bg-chip-success-bg text-accent";
  if (tile.state === "free") return "border-chip-success-border bg-chip-success-bg/40 hover:bg-chip-success-bg";
  if (tile.state === "joined") return "border-chip-info-border bg-chip-info-bg/40";
  // A party that Join may ask about is a table to tap: raised, as a button is. One that cannot be taken is sunk.
  if (asks) return "border-line-strong bg-raised hover:bg-sunken";
  return "border-line bg-sunken";
};

export function MoveTable({ floor, party, title, order, startIn, act, refresh, onMoving, onClose }: MoveTableProps) {
  const [mode, setMode] = useState<MoveMode>(startIn);
  const [picked, setPicked] = useState<readonly number[]>([]);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  // A table with guests tapped in Join: asked about before anything is sent.
  const [ask, setAsk] = useState<JoinAsk | null>(null);
  const tiles = moveTiles(floor, party);
  const label = moveLabel(mode, tiles, picked);
  const lines = order.lines.filter((l) => l.status !== "voided").length;
  const guests = guestsText(order.covers);

  const confirm = async () => {
    const actions = moveActions(mode, order.id, party, tiles, picked);
    const move = actions.find((a) => a.kind === "move");
    setBusy(true);
    setFailure(null);
    // The table's screen follows the party: it must know where before the floor says the old table is free.
    if (move?.kind === "move") onMoving(move.to);
    try {
      for (const action of actions) await act(action);
      onClose();
    } catch (err) {
      onMoving(null);
      setFailure(wordsOf(err));
      setBusy(false);
    }
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={`${mode === "transfer" ? "Move" : "Join"} ${title}`}
      size="md"
      footer={
        <div className="flex w-full gap-3">
          <Button size="charge" className="flex-1" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" size="charge" className="flex-1" disabled={busy || label === null} onClick={() => void confirm()}>
            {label ?? (mode === "transfer" ? "Move" : "Join")}
            {mode === "transfer" && <ArrowRightIcon aria-hidden="true" size={18} />}
          </Button>
        </div>
      }
    >
      <p className="-mt-2 flex flex-wrap items-center gap-x-2 text-base text-fg-muted">
        {lines} {lines === 1 ? "item" : "items"} · <Money amount={order.totals.total} />
        {guests && ` · ${guests}`}
      </p>

      <div role="group" aria-label="What to do" className={cx("mt-4 inline-flex", segmentTrack)}>
        {modes.map(({ id, label: name, icon: Icon }) => (
          <button
            key={id}
            type="button"
            aria-pressed={mode === id}
            onClick={() => {
              setMode(id);
              setPicked([]);
              setFailure(null);
            }}
            className={segmentClass(mode === id)}
          >
            <Icon aria-hidden="true" size={17} />
            {name}
          </button>
        ))}
      </div>

      <p className="mt-4 text-base text-fg-2">{modes.find((m) => m.id === mode)?.hint}</p>
      <ul aria-label="Tables" className="mt-3 grid max-h-80 grid-cols-3 gap-2.5 overflow-y-auto sm:grid-cols-4">
        {tiles.map((tile) => {
          const on = picked.includes(tile.table.id);
          const asks = asksToJoin(mode, tile);
          const pickable = canPick(mode, tile) || asks;
          return (
            <li key={tile.table.id}>
              <button
                type="button"
                // A table that asks is a button that opens a question, not a choice held down.
                aria-pressed={asks ? undefined : on}
                aria-haspopup={asks ? "dialog" : undefined}
                aria-label={asks ? asksLabel(tile) : undefined}
                disabled={!pickable || busy}
                onClick={() => (asks ? setAsk({ bill: party, goes: tile.table }) : setPicked(pickTile(mode, picked, tile)))}
                className={cx(
                  cx("flex min-h-20 w-full flex-col items-center justify-center gap-1 rounded border", focusButton),
                  tileLook(tile, on, asks),
                  !pickable && "opacity-60",
                )}
              >
                <span className="font-title text-lg leading-none">{tile.table.name}</span>
                <span className={cx("text-sm font-semibold", tile.state === "free" ? "text-chip-success-fg" : "text-fg-muted")}>{tile.word}</span>
              </button>
            </li>
          );
        })}
      </ul>
      {tiles.length === 0 && <p className="mt-3 text-base text-fg-muted">There are no other tables on the floor.</p>}

      {failure && (
        <p role="alert" className="mt-4 text-base text-danger">
          {failure}
        </p>
      )}
      {ask && (
        <JoinOrderSheet
          key={ask.goes.id}
          ask={ask}
          // The bill is the order this screen holds, whatever the floor's row for the table says.
          onJoin={(key) => act({ kind: "joinOrder", orderId: order.id, order: ask.goes.orders[0] ?? "" }, key)}
          // The sheet keeps its words and shuts its button; the tiles behind it are read again.
          onStale={refresh}
          // Joined, the modal has done its work: the table's screen shows the one party. Unless free
          // tables are picked and not yet joined: it stays, with them, for its own button.
          onJoined={picked.length > 0 ? () => setAsk(null) : onClose}
          onClose={() => setAsk(null)}
        />
      )}
    </Modal>
  );
}
