// The wizard's printer step (setup-wizard.md, ADR-268): look for printers,
// pick one, print a test page on it. The owner is signed in by now, so this is
// the printers API the back office uses. It can always be skipped: a venue
// with no printer yet still opens.

import { ArrowRightIcon, PrinterIcon, SearchIcon } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "../../api";
import type { DiscoverResponse } from "../../api-types";
import { Button } from "../../ui";
import { cx } from "../../ui/cx";
import { focusButton, selectedRing } from "../../ui/focus";
import { CardChoice, TextField } from "./fields";
import {
  addAndTest,
  addressProblem,
  choiceKey,
  choicesOf,
  forget,
  printerError,
  searchedWords,
  typedChoice,
  watchTest,
  type PaperMM,
  type PrinterChoice,
  type TestOutcome,
} from "./printer-logic";
import { radioGroup } from "../../ui/radio-group";
import { askFoot, reveal, revealField } from "./reveal";
import { onePress } from "./one-press";
import { stroke } from "../../ui/stroke";

/** The key of the choice that is "enter an address", which no found printer can have. */
const typedKey = "typed";

type Search = { state: "searching" } | { state: "found"; found: DiscoverResponse } | { state: "failed"; message: string };

const papers: readonly { value: `${PaperMM}`; label: string; blurb: string }[] = [
  { value: "80", label: "80mm", blurb: "The wide roll most counters use." },
  { value: "58", label: "58mm", blurb: "The narrow roll of a small or handheld printer." },
];

export function PrinterStep({ api, onDone }: { api: ApiClient; onDone: (kept: boolean) => void }) {
  const host = window.location.host;
  const [search, setSearch] = useState<Search>({ state: "searching" });
  const [picked, setPicked] = useState<string | null>(null);
  const [address, setAddress] = useState("");
  const [paper, setPaper] = useState<PaperMM>(80);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<{ message: string; address: boolean } | null>(null);
  const [outcome, setOutcome] = useState<TestOutcome | null>(null);
  // The printer an earlier try added, so a second choice replaces it and does not join it.
  const added = useRef<number | null>(null);
  const watching = useRef<AbortController | null>(null);
  const box = useRef<HTMLDivElement>(null);
  // Whether Search again held the focus as it was pressed: it goes busy and lets the focus fall.
  const searchHad = useRef(false);
  // How many times Print a test page was pressed with nothing picked: each says so by the list (SET-24).
  const [askedToPick, setAskedToPick] = useState(0);

  const look = useCallback(async () => {
    searchHad.current = document.activeElement instanceof HTMLElement && document.activeElement.hasAttribute("data-search");
    setSearch({ state: "searching" });
    try {
      const found = await api.post<DiscoverResponse>("/api/v1/printers/discover", undefined, { timeoutMs: 25_000 });
      setSearch({ state: "found", found });
      // One find is the likely answer: it is picked, and the owner still has to press the button.
      const choices = choicesOf(found);
      setPicked((now) => now ?? (choices.length === 1 && choices[0] ? choiceKey(choices[0]) : null));
    } catch (err) {
      setSearch({ state: "failed", message: printerError(err, host).message });
    }
  }, [api, host]);

  useEffect(() => {
    void look();
    return () => watching.current?.abort();
  }, [look]);

  // The test page's answer, or why it was refused, lands above the row of buttons and takes the
  // focus its busy button let fall (SET-10, SET-20).
  useEffect(() => {
    const here = box.current;
    if (busy || here === null || (outcome === null && problem === null)) return;
    const answer = here.querySelector<HTMLElement>("[data-answer]");
    // A refused address is shown with its words, not the field alone (SET-26).
    if (answer) reveal(answer);
    else revealField(here.querySelector<HTMLElement>("[aria-invalid='true']"));
  }, [outcome, problem, busy]);
  // Print a test page with nothing picked does not go grey and say nothing: it says to pick one, by the
  // list, and the list takes the focus, its chosen or first choice, as the arrows would (SET-24).
  // The words are above the list, so both are brought clear of the row, the words first (SET-26).
  useEffect(() => {
    if (askedToPick === 0) return;
    const choice = box.current?.querySelector<HTMLElement>("[role='radio'][tabindex='0']") ?? box.current?.querySelector<HTMLElement>("[role='radio']");
    if (!choice) return;
    askFoot(choice);
    box.current?.querySelector<HTMLElement>("[data-pick]")?.scrollIntoView({ block: "nearest" });
    choice.scrollIntoView({ block: "nearest" });
    choice.focus({ preventScroll: true });
  }, [askedToPick]);
  // A search asked for again by a Search again that held the focus gives it back once it answers. The
  // search the step starts by itself, and a tap that focuses no button (Safari), move nothing.
  useEffect(() => {
    if (search.state === "searching" || !searchHad.current) return;
    searchHad.current = false;
    box.current?.querySelector<HTMLElement>("[data-search]")?.focus();
  }, [search.state]);

  const choices = search.state === "found" ? choicesOf(search.found) : [];
  const chosen: PrinterChoice | null = picked === typedKey ? typedChoice(address) : (choices.find((c) => choiceKey(c) === picked) ?? null);

  const pick = (key: string) => {
    setPicked(key);
    setProblem(null);
    setOutcome(null);
    setAskedToPick(0);
  };

  const print = async () => {
    if (busy) return;
    if (!chosen) {
      setAskedToPick((n) => n + 1);
      return;
    }
    if (picked === typedKey) {
      const wrong = addressProblem(address);
      if (wrong) {
        setProblem({ message: wrong, address: true });
        return;
      }
    }
    setBusy(true);
    setProblem(null);
    setOutcome(null);
    try {
      const sent = await addAndTest(api, chosen, paper, added.current);
      added.current = sent.printerId;
      watching.current?.abort();
      watching.current = new AbortController();
      const result = await watchTest(api, sent, watching.current.signal);
      if (!watching.current.signal.aborted) setOutcome(result);
    } catch (err) {
      setProblem(printerError(err, host));
    } finally {
      setBusy(false);
    }
  };

  // Leaving with no page printed leaves no printer behind (printer-logic, forget).
  const leaveWithout = async () => {
    setBusy(true);
    watching.current?.abort();
    await forget(api, added.current);
    onDone(false);
  };

  return (
    <div ref={box} className="flex flex-1 flex-col">
      <h2 className="text-title leading-tight font-title">Your receipt printer</h2>
      <p className="mt-1 max-w-2xl text-base text-fg-2">
        Pick the printer receipts come out of and print a test page. Kitchen printers, and any others, are added in the back office, where this one can be
        changed too.
      </p>

      <div className="mt-5 flex flex-col gap-5">
        <div className="flex flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-3">
            <p className="text-base font-semibold">Printers found</p>
            {/* A finger's height, as the wizard's other buttons (SET-22). */}
            <Button data-search className="ml-auto" disabled={search.state === "searching" || busy} onClick={() => void look()}>
              <SearchIcon aria-hidden="true" size={16} />
              {search.state === "searching" ? "Searching" : "Search again"}
            </Button>
          </div>
          {askedToPick > 0 && !chosen && (
            <p data-pick role="alert" className="text-base text-danger">
              Pick the printer to test, or Enter its address.
            </p>
          )}
          <div role="radiogroup" {...radioGroup} aria-label="Printers found" aria-busy={search.state === "searching"} className="flex flex-col gap-2">
            {search.state === "searching" && (
              <p role="status" className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
                Looking on this network and this computer. It takes a few seconds.
              </p>
            )}
            {search.state === "failed" && (
              <p role="alert" className="rounded border border-danger-line bg-danger-tint px-4 py-3 text-base text-danger">
                {search.message}
              </p>
            )}
            {search.state === "found" && choices.length === 0 && (
              <p className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
                No printer was found. Check that it is switched on and on this network, or plugged into this computer with its driver installed, then search
                again.
              </p>
            )}
            {choices.map((c) => (
              <Option
                key={choiceKey(c)}
                chosen={picked === choiceKey(c)}
                onPick={() => pick(choiceKey(c))}
                label={c.label}
                detail={c.known ? `${c.detail} · already added` : c.detail}
              />
            ))}
            <Option
              chosen={picked === typedKey}
              onPick={() => pick(typedKey)}
              label="Enter its address"
              detail="For a network printer the search did not find."
            />
          </div>
          {search.state === "found" && <p className="text-sm text-fg-3">{searchedWords(search.found)}</p>}
        </div>

        {picked === typedKey && (
          <TextField
            label="Printer's address"
            value={address}
            onChange={(v) => {
              setAddress(v);
              setProblem(null);
            }}
            error={problem?.address ? problem.message : undefined}
            hint="Its IP address on this network. Most receipt printers print it on a self-test page: hold the feed button while switching the printer on."
            placeholder="192.168.1.50"
            // Enter prints the test page, as Enter in a field goes on in the other steps (SET-39).
            onKeyDown={(event) => {
              // Not an Enter that confirms what an input method was composing.
              if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
              event.preventDefault();
              if (!event.repeat) void print();
            }}
            inputMode="decimal"
            autoFocus
          />
        )}

        {chosen && <CardChoice label="Paper" value={`${paper}`} onChange={(v) => setPaper(v === "58" ? 58 : 80)} options={papers} min="14rem" />}

        {problem && !problem.address && (
          <p data-answer tabIndex={-1} role="alert" className={cx("text-base text-danger", focusButton)}>
            {problem.message}
          </p>
        )}
        {busy && (
          <p role="status" className="text-base text-fg-2">
            Printing a test page
          </p>
        )}
        {outcome && !busy && <Outcome outcome={outcome} />}
      </div>

      {/* Buttons alone: the sentence that rode here is in the step's own words, so a phone's row is not 208px (SET-26). */}
      <div className="mt-auto flex flex-wrap items-center gap-3 pt-6">
        <div className="ml-auto flex flex-wrap gap-3">
          {outcome?.kind === "sent" ? (
            <>
              {/* A page that never came out is not a dead end (SET-5): the printer is left behind, as Skip for now does. */}
              <Button disabled={busy} onClick={onePress(() => void leaveWithout())}>
                Nothing came out, skip
              </Button>
              <Button disabled={busy} onClick={onePress(() => void print())}>
                Print again
              </Button>
              <Button variant="primary" className="min-w-44" onClick={onePress(() => onDone(true))}>
                It printed
                <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
              </Button>
            </>
          ) : (
            <>
              <Button disabled={busy} onClick={onePress(() => void leaveWithout())}>
                {outcome ? "Continue without it" : "Skip for now"}
              </Button>
              <Button variant="primary" className="min-w-44" disabled={busy} onClick={onePress(() => void print())}>
                <PrinterIcon aria-hidden="true" size={18} />
                {outcome ? "Try again" : "Print a test page"}
              </Button>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

function Option({ chosen, onPick, label, detail }: { chosen: boolean; onPick: () => void; label: string; detail: string }) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={chosen}
      onClick={onPick}
      className={cx(
        "flex min-h-tap items-center gap-3 rounded border px-4 py-2.5 text-left",
        focusButton,
        // Chosen as any option is: the ink ring inside its edge, on the selected ground (SET-24).
        "border-line-strong",
        chosen ? cx("bg-selected", selectedRing) : "bg-raised hover:bg-raised-high",
      )}
    >
      <span
        aria-hidden="true"
        className={cx("flex size-5 shrink-0 items-center justify-center rounded-round border-2", chosen ? "border-accent" : "border-line-strong")}
      >
        {chosen && <span className="size-2.5 rounded-round bg-accent" />}
      </span>
      <span className="flex min-w-0 flex-col">
        <span className="truncate text-base font-semibold">{label}</span>
        <span className="text-sm text-fg-2">{detail}</span>
      </span>
    </button>
  );
}

/** What became of the test page: a word and a tone, never a colour alone. */
function Outcome({ outcome }: { outcome: TestOutcome }) {
  if (outcome.kind === "sent") {
    return (
      <div
        data-answer
        tabIndex={-1}
        role="status"
        className={cx("rounded border border-chip-success-border bg-chip-success-bg px-4 py-3 text-chip-success-fg", focusButton)}
      >
        <p className="text-base font-semibold">Sent. Did a page come out?</p>
        <p className="text-sm">
          {outcome.message} A printer cannot say that it printed, so look for the page. If nothing came out, this may not be the printer: pick another.
        </p>
      </div>
    );
  }
  return (
    <div
      data-answer
      tabIndex={-1}
      role="alert"
      className={cx("rounded border border-chip-warning-border bg-chip-warning-bg px-4 py-3 text-chip-warning-fg", focusButton)}
    >
      <p className="text-base font-semibold">{outcome.kind === "failed" ? "Not printed" : "No answer yet"}</p>
      <p className="text-sm">{outcome.message}</p>
    </div>
  );
}
