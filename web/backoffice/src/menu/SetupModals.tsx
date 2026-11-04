// The two forms of the Stations and courses view (backoffice-menu.md): a name
// (and, for a new station, a code) and where a retired row's items go.

import { useState } from "react";
import { Button, Modal, Switch } from "../../../shared/ui";
import { Choice, Field, inputClass } from "../FormFields";
import { FormModal } from "../FormModal";
import {
  codeOf,
  defaultFlow,
  destinations,
  itemsText,
  kindWords,
  MAX_LATE_MINUTES,
  nameProblem,
  readTiming,
  retireProblem,
  setupProblemOf,
  type SetupField,
  type SetupKind,
  type SetupRow,
  type StationFlow,
  type StationTiming,
} from "./setup-logic";
import type { Problem } from "../settings/problem";
import type { StationKind } from "../../../shared/api-types";

interface NameModalProps {
  title: string;
  initial: string;
  /** A new station may be given a code; any other form shows none, or the one it has. */
  code: { mode: "choose" } | { mode: "fixed"; value: string } | null;
  /**
   * A station's two times to start the form with (ADR-447), or "new" for a new
   * station, whose may be left empty for its code's; a course has none.
   */
  timing?: StationTiming | "new" | null;
  /**
   * A station's flow to start the form with (ADR-451), or "new" for a new
   * station, whose switches follow its code (a bar has no Preparing) until
   * one is set; a course has none.
   */
  flow?: StationFlow | "new" | null;
  /**
   * A station's kind (ADR-453): "new" asks for it, a station's own is said
   * and kept (it never changes), and a course has none.
   */
  kind?: StationKind | "new" | null;
  /**
   * Saves it: a station's timing, or null to leave the minutes as they are;
   * its flow as shown, or null for a course or an expo; its kind, for a new
   * station.
   */
  onSave: (name: string, code: string, timing: StationTiming | null, flow: StationFlow | null, kind: StationKind | null) => Promise<void>;
  onClose: () => void;
}

export function NameModal({ title, initial, code, timing = null, flow = null, kind = null, onSave, onClose }: NameModalProps) {
  const [name, setName] = useState(initial);
  const [chosen, setChosen] = useState("");
  const [chosenKind, setChosenKind] = useState<StationKind>(kind && kind !== "new" ? kind : "prep");
  // An expo makes nothing, so it has no Preparing to skip and no dishes to finish (ADR-453).
  const expo = chosenKind === "expo";
  // Set by a switch, or the station's own; until then a new station's follows the code it will have.
  const [flowSet, setFlowSet] = useState<StationFlow | null>(flow && flow !== "new" ? flow : null);
  const shown = flow ? (flowSet ?? defaultFlow(codeOf(chosen, name))) : null;
  const [warn, setWarn] = useState(timing && timing !== "new" ? String(timing.warn) : "");
  const [late, setLate] = useState(timing && timing !== "new" ? String(timing.late) : "");
  const [problem, setProblem] = useState<Problem<SetupField> | null>(null);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    const refused = nameProblem(name);
    if (refused) {
      setProblem(refused);
      return;
    }
    const times = timing ? readTiming(warn, late, timing === "new") : null;
    if (times && "problem" in times) {
      setProblem(times.problem);
      return;
    }
    setBusy(true);
    try {
      await onSave(name.trim(), chosen.trim(), times ? times.timing : null, expo ? null : shown, kind === "new" ? chosenKind : null);
      onClose();
    } catch (err) {
      setProblem(setupProblemOf(err));
      setBusy(false);
    }
  };
  const on = (field: SetupField) => (problem?.field === field ? problem.message : null);

  return (
    <FormModal title={title} busy={busy} onSave={() => void save()} onClose={onClose} refusal={problem && problem.field === null ? problem.message : null}>
      <Field label="Name" error={on("name")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={inputClass}
            value={name}
            maxLength={60}
            autoComplete="off"
            onChange={(e) => {
              setName(e.target.value);
              setProblem(null);
            }}
          />
        )}
      </Field>
      {code?.mode === "choose" && (
        <Field
          label="Code"
          hint="Short and lowercase, like bar. Empty makes one from the name. It cannot be changed later: tickets and screens find the station by it."
          error={on("code")}
        >
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={`${inputClass} max-w-48 font-mono`}
              value={chosen}
              maxLength={32}
              autoComplete="off"
              spellCheck={false}
              onChange={(e) => {
                setChosen(e.target.value);
                setProblem(null);
              }}
            />
          )}
        </Field>
      )}
      {code?.mode === "fixed" && (
        <p className="text-sm text-fg-muted">
          Its code, <span className="font-mono">{code.value}</span>, never changes.
        </p>
      )}
      {kind === "new" && (
        <div className="flex flex-col gap-1.5">
          <Choice
            label="What it is"
            value={chosenKind}
            options={(["prep", "expo"] as const).map((k) => ({ value: k, label: kindWords[k].label }))}
            onChange={(k) => {
              setChosenKind(k);
              setProblem(null);
            }}
            error={on("kind")}
          />
          <p className="text-sm text-fg-muted">{kindWords[chosenKind].hint} It cannot be changed later.</p>
        </div>
      )}
      {kind === "expo" && <p className="text-sm text-fg-muted">An expo. {kindWords.expo.hint}</p>}
      {timing && (
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 text-base font-semibold">On its kitchen display</legend>
          <p className="text-sm text-fg-muted">
            Minutes after a ticket is sent. Waiting turns its head mustard; Late turns it red. A kitchen&apos;s are 8 and 15, a bar&apos;s 3 and 6
            {timing === "new" && <>: left empty, a station coded bar takes a bar&apos;s, any other a kitchen&apos;s</>}.
          </p>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Waiting at (minutes)" error={on("warn_minutes")}>
              {(id, aria) => (
                <input
                  id={id}
                  {...aria}
                  className={`${inputClass} text-right font-mono`}
                  value={warn}
                  inputMode="numeric"
                  placeholder={timing === "new" ? "8" : undefined}
                  onChange={(e) => {
                    setWarn(e.target.value);
                    setProblem(null);
                  }}
                />
              )}
            </Field>
            <Field label="Late at (minutes)" hint={`Up to ${MAX_LATE_MINUTES}.`} error={on("late_minutes")}>
              {(id, aria) => (
                <input
                  id={id}
                  {...aria}
                  className={`${inputClass} text-right font-mono`}
                  value={late}
                  inputMode="numeric"
                  placeholder={timing === "new" ? "15" : undefined}
                  onChange={(e) => {
                    setLate(e.target.value);
                    setProblem(null);
                  }}
                />
              )}
            </Field>
          </div>
          {shown && !expo && (
            <div className="flex flex-col">
              <Switch
                layout="row"
                label={<FlowLabel word="Skip preparing" hint="A new ticket has one button, Ready: for a drink made in a minute." />}
                on={shown.skipPreparing}
                onChange={(skipPreparing) => setFlowSet({ ...shown, skipPreparing })}
              />
              <Switch
                layout="row"
                label={<FlowLabel word="Ready when every dish is done" hint="The tap on a ticket's last dish puts it on the pass." />}
                on={shown.readyWhenDone}
                onChange={(readyWhenDone) => setFlowSet({ ...shown, readyWhenDone })}
              />
            </div>
          )}
        </fieldset>
      )}
    </FormModal>
  );
}

/** A flow switch's words: what it is, and what it does to the board, quieter. */
function FlowLabel({ word, hint }: { word: string; hint: string }) {
  return (
    <span className="flex flex-col py-1.5">
      <span className="font-semibold">{word}</span>
      <span className="text-sm text-fg-muted">{hint}</span>
    </span>
  );
}

interface RetireModalProps {
  kind: SetupKind;
  row: SetupRow;
  /** Every row of its list: the ones in service, apart from itself, can take what it carries. */
  rows: readonly SetupRow[];
  /** Retires it, its items going to the row with this id (0 for none). */
  onRetire: (moveTo: number) => Promise<void>;
  onClose: () => void;
}

export function RetireModal({ kind, row, rows, onRetire, onClose }: RetireModalProps) {
  const options = destinations(rows, row.id);
  // An expo makes nothing and prints nothing (ADR-453): it carries nothing to move, and retires alone.
  const expo = row.kind === "expo";
  // A course with no items has nowhere to send anything, and asks nothing.
  const asks = !expo && (row.items > 0 || kind === "station");
  const [moveTo, setMoveTo] = useState(0);
  const [problem, setProblem] = useState<Problem<SetupField> | null>(null);
  const [busy, setBusy] = useState(false);
  const onlyOne = !expo && options.length === 0;

  const confirm = async () => {
    const refused = retireProblem(row, moveTo, kind);
    if (refused) {
      setProblem(refused);
      return;
    }
    setBusy(true);
    try {
      await onRetire(moveTo);
      onClose();
    } catch (err) {
      setProblem(setupProblemOf(err));
      setBusy(false);
    }
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={`Retire ${row.name}`}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="danger" disabled={busy || onlyOne} onClick={() => void confirm()}>
            {busy ? "Retiring" : `Retire ${kind}`}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {onlyOne ? (
          <p className="text-base">This is the only {kind} in service. Add another before retiring it.</p>
        ) : (
          <>
            <p className="text-base">
              {expo
                ? "Its display stops showing every station's tickets. Nothing is made here, so nothing moves."
                : kind === "station"
                  ? "It stops taking new items and tickets. If it prints on a printer, the printer goes to the station you choose when that one has none."
                  : "It leaves the order screen. Orders already rung up keep the course they copied."}{" "}
              {row.items > 0 ? `${itemsText(row.items)} ${row.items === 1 ? "is" : "are"} ${kind === "station" ? "made" : "served"} here.` : ""}
            </p>
            {asks && (
              <Field
                label={row.items > 0 ? `Move ${row.items === 1 ? "it" : `its ${row.items} items`} to` : "Its printer, if it has one, goes to"}
                {...(row.items === 0 ? { hint: "Nothing is made here. Leave this empty if it has no printer." } : {})}
                error={problem?.field === "move_to" ? problem.message : null}
              >
                {(id, aria) => (
                  <select
                    id={id}
                    {...aria}
                    className={inputClass}
                    value={moveTo}
                    disabled={busy}
                    onChange={(e) => {
                      setMoveTo(Number(e.target.value));
                      setProblem(null);
                    }}
                  >
                    <option value={0}>{row.items > 0 ? `Choose a ${kind}` : `No ${kind}`}</option>
                    {options.map((o) => (
                      <option key={o.id} value={o.id}>
                        {o.name}
                      </option>
                    ))}
                  </select>
                )}
              </Field>
            )}
          </>
        )}
        {problem && problem.field !== "move_to" && (
          <p role="alert" className="text-base text-danger">
            {problem.message}
          </p>
        )}
      </div>
    </Modal>
  );
}
