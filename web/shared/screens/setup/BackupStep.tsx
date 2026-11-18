// The wizard's backup step (setup-wizard.md, ADR-557 point 2, ADR-559): the
// places on this computer a backup can go, found by the server, one picked
// or a folder typed, and tried with a write and a first copy. It is asked
// once, here, while the owner is at the computer with time to plug a stick
// in; it can be skipped, and the skip says first what that means. The owner
// is signed in by now, so this is the settings API the back office uses.

import { ArrowRightIcon, HardDriveUploadIcon, SearchIcon } from "lucide-react";
import { useCallback, useEffect, useRef, useState, type MouseEvent } from "react";
import type { ApiClient } from "../../api";
import type { BackupPlace } from "../../api-types";
import { Button } from "../../ui";
import { cx } from "../../ui/cx";
import { focusButton, selectedRing } from "../../ui/focus";
import { radioGroup } from "../../ui/radio-group";
import { stroke } from "../../ui/stroke";
import {
  backedUpLines,
  backUp,
  backupError,
  exampleFolder,
  findPlaces,
  folderProblem,
  heldWords,
  offerOf,
  onOwnDisk,
  ownDiskWarning,
  ownDiskWords,
  placeDetail,
  placeName,
  placesError,
  refusedForCertain,
  skipWords,
  type BackedUp,
  type BackupStage,
  type StepProblem,
} from "./backup-logic";
import { TextField } from "./fields";
import { onePress } from "./one-press";
import { askFoot, reveal, revealField } from "./reveal";

/** The key of the choice that is "type a folder", which no place's root can be. */
const typedKey = "typed";

type Look = { state: "looking" } | { state: "found"; places: readonly BackupPlace[] } | { state: "failed"; message: string };

/** What was tried, as it was when Back up here was pressed: a look again meanwhile changes nothing said of it. */
interface Tried {
  readonly place: BackupPlace | null;
  readonly ownDisk: BackupPlace | null;
}

const warningBox = "rounded border border-chip-warning-border bg-chip-warning-bg px-4 py-3 text-chip-warning-fg";

export function BackupStep({ api, onDone }: { api: ApiClient; onDone: (kept: boolean) => void }) {
  const host = window.location.host;
  const [look, setLook] = useState<Look>({ state: "looking" });
  const [picked, setPicked] = useState<string | null>(null);
  // Type a folder chosen by a pointer takes the focus into the field; chosen by the arrows, it stays
  // in the list, where the arrows go on moving.
  const [typedByPointer, setTypedByPointer] = useState(false);
  const [typed, setTyped] = useState("");
  // Busy while there is a stage: keeping the folder, then copying to it.
  const [stage, setStage] = useState<BackupStage | null>(null);
  const [problem, setProblem] = useState<StepProblem | null>(null);
  // What came of the last try that kept a folder. A first copy that did not go stays said while
  // another place is tried: it is what the server keeps.
  const [result, setResult] = useState<BackedUp | null>(null);
  const [tried, setTried] = useState<Tried>({ place: null, ownDisk: null });
  // The folder the server keeps, as far as this step knows: trying again there only copies again, and
  // once one is kept there is nothing to skip. Not known after a save that went unanswered.
  const [kept, setKept] = useState<string | null>(null);
  // Skip says what it means once before it is taken (ADR-557 point 2).
  const [skipAsked, setSkipAsked] = useState(false);
  // How many times Back up here was pressed with nothing picked: each says so by the list (SET-24).
  const [askedToPick, setAskedToPick] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  const doneHeading = useRef<HTMLHeadingElement>(null);
  // Whether Look again held the focus as it was pressed: it goes busy and lets the focus fall.
  const lookHad = useRef(false);
  const busy = stage !== null;

  const find = useCallback(async () => {
    lookHad.current = document.activeElement instanceof HTMLElement && document.activeElement.hasAttribute("data-look");
    setLook({ state: "looking" });
    try {
      const places = await findPlaces(api);
      setLook({ state: "found", places });
      // What was said of the list before is said of a list no longer shown.
      setProblem(null);
      setAskedToPick(0);
      const { choices } = offerOf(places);
      // A pick still listed stands; one taken out since is let go. One place is the likely answer:
      // it is picked, and the owner still has to press the button.
      setPicked((now) => {
        if (now === typedKey || choices.some((c) => c.root === now)) return now;
        return choices.length === 1 && choices[0] ? choices[0].root : null;
      });
    } catch (err) {
      setLook({ state: "failed", message: placesError(err, host) });
    }
  }, [api, host]);

  useEffect(() => {
    void find();
  }, [find]);

  const places = look.state === "found" ? look.places : [];
  const { choices, ownDisk } = offerOf(places);
  const place = picked === typedKey ? null : (choices.find((c) => c.root === picked) ?? null);
  const folder = picked === typedKey ? typed.trim() : (place?.folder ?? null);
  const settled = result !== null && result.kind !== "not_copied";
  const notCopied = result?.kind === "not_copied" ? result : null;
  // The folder chosen is the one kept and not yet copied to: the way on is to copy again, or go on.
  const copyAgain = notCopied !== null && notCopied.folder === folder;
  const typedOnOwnDisk = picked === typedKey ? onOwnDisk(typed, places) : null;

  // The answer, or why it was refused, lands above the row of buttons and takes the focus its busy
  // button let fall (SET-10, SET-20); a refused folder typed is shown with its words (SET-26).
  useEffect(() => {
    const here = box.current;
    if (busy || here === null || (problem === null && notCopied === null)) return;
    if (problem?.folder && picked === typedKey) revealField(here.querySelector<HTMLElement>("[aria-invalid='true']"));
    else reveal(here.querySelector<HTMLElement>("[data-answer]"));
  }, [problem, notCopied, busy, picked]);
  // What Skip means takes the focus from Skip, so a held Enter does not pass it by.
  useEffect(() => {
    if (!skipAsked) return;
    const words = box.current?.querySelector<HTMLElement>("[data-skip]");
    if (!words) return;
    askFoot(words);
    words.scrollIntoView({ block: "nearest" });
    words.focus({ preventScroll: true });
  }, [skipAsked]);
  // Back up here with nothing picked says to pick one, by the list, which takes the focus (SET-24, SET-26).
  useEffect(() => {
    if (askedToPick === 0) return;
    const choice = box.current?.querySelector<HTMLElement>("[role='radio'][tabindex='0']") ?? box.current?.querySelector<HTMLElement>("[role='radio']");
    if (!choice) return;
    askFoot(choice);
    box.current?.querySelector<HTMLElement>("[data-pick]")?.scrollIntoView({ block: "nearest" });
    choice.scrollIntoView({ block: "nearest" });
    choice.focus({ preventScroll: true });
  }, [askedToPick]);
  // A look asked for again by a Look again that held the focus gives it back once it answers.
  useEffect(() => {
    if (look.state === "looking" || !lookHad.current) return;
    lookHad.current = false;
    box.current?.querySelector<HTMLElement>("[data-look]")?.focus();
  }, [look.state]);
  useEffect(() => {
    if (settled) reveal(doneHeading.current);
  }, [settled]);

  const pick = (key: string, event: MouseEvent) => {
    setPicked(key);
    // The arrows choose by a click with no clicks counted (radio-group.ts): only a pointer's moves the focus.
    if (key === typedKey) setTypedByPointer(event.detail > 0);
    setProblem(null);
    setAskedToPick(0);
  };

  const backUpHere = async () => {
    if (busy) return;
    if (picked === typedKey) {
      const wrong = folderProblem(typed);
      if (wrong) {
        setProblem({ message: wrong, folder: true });
        return;
      }
    }
    // Nothing picked: said by the list, not by a grey button (SET-24). A folder typed is never null.
    if (folder === null) {
      setAskedToPick((n) => n + 1);
      return;
    }
    setSkipAsked(false);
    setProblem(null);
    setTried({ place, ownDisk: typedOnOwnDisk });
    try {
      // Once the folder is kept nothing is thrown (backup-logic.ts): a copy that did not go is an answer.
      const out = await backUp(api, folder, kept, setStage);
      setKept(folder);
      setResult(out);
    } catch (err) {
      // A save refused leaves what was kept before. One unanswered may have gone through: what is
      // kept is then not known, and the next try saves again.
      if (!refusedForCertain(err)) {
        setKept(null);
        setResult(null);
      }
      setProblem(backupError(err, host));
    } finally {
      setStage(null);
    }
  };

  // The first press says what Skip means; the second goes (onePress: a double click is one press).
  const skip = () => {
    if (!skipAsked) {
      setSkipAsked(true);
      return;
    }
    onDone(false);
  };

  if (settled && result) {
    return (
      <div className="flex flex-1 flex-col">
        <h2 ref={doneHeading} tabIndex={-1} className="text-title leading-tight font-title">
          {result.kind === "copied" ? "The venue is backed up" : "The backup is set"}
        </h2>
        <div role="status" className="mt-5 flex flex-col gap-3" data-testid="backup-done">
          {backedUpLines(result, tried.place).map((line) => (
            <p key={line} className="text-base">
              {line}
            </p>
          ))}
          {/* A folder typed on the data's own disk was warned before it was tried, and is said once more here. */}
          {tried.ownDisk && <p className="text-base text-chip-warning-fg">{ownDiskWarning(tried.ownDisk)}</p>}
        </div>
        <div className="mt-auto flex flex-wrap items-center justify-end gap-3 pt-6">
          <Button variant="primary" className="min-w-44" onClick={onePress(() => onDone(true))}>
            Continue
            <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div ref={box} className="flex flex-1 flex-col">
      <h2 className="text-title leading-tight font-title">A backup, away from this computer</h2>
      <p className="mt-1 max-w-2xl text-base text-fg-2">
        mez copies every sale, invoice, the menu and the settings to a USB stick or another disk as they change, so they outlive this computer. Plug a stick in
        now if you have one. Have a mez Cloud account? Skip this: the next step keeps the backup there.
      </p>

      <div className="mt-5 flex flex-col gap-5">
        <div className="flex flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-3">
            <p className="text-base font-semibold">Where it can go</p>
            {/* A finger's height, as the wizard's other buttons (SET-22). */}
            <Button data-look className="ml-auto" disabled={look.state === "looking" || busy} onClick={() => void find()}>
              <SearchIcon aria-hidden="true" size={16} />
              {look.state === "looking" ? "Looking" : "Look again"}
            </Button>
          </div>
          {askedToPick > 0 && folder === null && (
            <p data-pick role="alert" className="text-base text-danger">
              Pick where the backup goes, or type a folder.
            </p>
          )}
          {/* How the look went is said beside the list, not in it: a radio group holds radios. */}
          {look.state === "looking" && (
            <p role="status" className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
              Looking at this computer's drives. It takes a few seconds.
            </p>
          )}
          {look.state === "failed" && (
            <p role="alert" className="rounded border border-danger-line bg-danger-tint px-4 py-3 text-base text-danger">
              {look.message}
            </p>
          )}
          {look.state === "found" && choices.length === 0 && (
            <p className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
              No USB stick or other disk was found. Plug one in and look again, or type a folder on a network drive.
            </p>
          )}
          <div role="radiogroup" {...radioGroup} aria-label="Where it can go" aria-busy={look.state === "looking"} className="flex flex-col gap-2">
            {choices.map((c) => (
              <PlaceOption
                key={c.root}
                chosen={picked === c.root}
                onPick={(event) => pick(c.root, event)}
                label={placeName(c)}
                detail={placeDetail(c)}
                note={heldWords(c)}
                disabled={busy}
              />
            ))}
            <PlaceOption
              chosen={picked === typedKey}
              onPick={(event) => pick(typedKey, event)}
              label="Type a folder"
              detail="On a drive not listed, a network drive, or a folder of your own."
              note={null}
              disabled={busy}
            />
          </div>
          {look.state === "found" && (
            <p className="text-sm text-fg-3">
              {[ownDiskWords(ownDisk), "Looked at this computer's drives: a stick plugged in now is found by Look again."].filter(Boolean).join(" ")}
            </p>
          )}
        </div>

        {picked === typedKey && (
          <div className="flex flex-col gap-2">
            <TextField
              label="Folder"
              value={typed}
              onChange={(v) => {
                setTyped(v);
                setProblem(null);
              }}
              error={problem?.folder ? problem.message : undefined}
              hint="Written in full, from the drive or the share. mez makes it if it is not there."
              placeholder={exampleFolder(places)}
              disabled={busy}
              // Enter backs up, as Enter in a field goes on in the other steps (SET-39).
              onKeyDown={(event) => {
                // Not an Enter that confirms what an input method was composing.
                if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
                event.preventDefault();
                if (!event.repeat) void backUpHere();
              }}
              autoCapitalize="none"
              autoCorrect="off"
              autoFocus={typedByPointer}
            />
            {typedOnOwnDisk && <p className="text-sm text-chip-warning-fg">{ownDiskWarning(typedOnOwnDisk)}</p>}
          </div>
        )}

        {problem && !(problem.folder && picked === typedKey) && (
          <p data-answer tabIndex={-1} role="alert" className={cx("text-base text-danger", focusButton)}>
            {problem.message}
          </p>
        )}
        {stage !== null && folder !== null && (
          <p role="status" className="text-base text-fg-2">
            {stage === "trying" ? `Trying ${folder}: mez writes a small note there first.` : `Copying the venue to ${folder}.`}
          </p>
        )}
        {notCopied && !busy && (
          <div data-answer tabIndex={-1} role="alert" className={cx(warningBox, focusButton)}>
            {backedUpLines(notCopied, tried.place).map((line, i) => (
              <p key={line} className={i === 0 ? "text-base font-semibold" : "text-sm"}>
                {line}
              </p>
            ))}
          </div>
        )}
        {skipAsked && kept === null && !busy && (
          <div data-skip tabIndex={-1} role="alert" className={cx(warningBox, focusButton)}>
            <p className="text-base font-semibold">Skip the backup?</p>
            <p className="text-sm">{skipWords}</p>
          </div>
        )}
      </div>

      {/* Buttons alone, as the printer's (SET-26). */}
      <div className="mt-auto flex flex-wrap items-center gap-3 pt-6">
        <div className="ml-auto flex flex-wrap gap-3">
          {copyAgain ? (
            <>
              <Button disabled={busy} onClick={onePress(() => void backUpHere())}>
                Try the copy again
              </Button>
              <Button variant="primary" className="min-w-44" disabled={busy} onClick={onePress(() => onDone(true))}>
                Continue
                <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
              </Button>
            </>
          ) : (
            <>
              {/* A folder kept is a backup set, failing or not: there is nothing to skip, and Continue keeps it. */}
              {kept !== null ? (
                <Button disabled={busy} onClick={onePress(() => onDone(true))}>
                  Continue
                </Button>
              ) : (
                <Button disabled={busy} onClick={onePress(skip)}>
                  {skipAsked ? "Skip anyway" : "Skip for now"}
                </Button>
              )}
              <Button variant="primary" className="min-w-44" disabled={busy} onClick={onePress(() => void backUpHere())}>
                <HardDriveUploadIcon aria-hidden="true" size={18} />
                {busy ? "Backing up" : problem ? "Try again" : "Back up here"}
              </Button>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

interface PlaceOptionProps {
  chosen: boolean;
  onPick: (event: MouseEvent) => void;
  label: string;
  detail: string;
  /** A third line, where there is more to say before it is picked. */
  note: string | null;
  disabled: boolean;
}

/** A place to pick, drawn as the printer step's are: a radio's dot, its name, and what it is. */
function PlaceOption({ chosen, onPick, label, detail, note, disabled }: PlaceOptionProps) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={chosen}
      onClick={onPick}
      disabled={disabled}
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
        {/* A folder breaks after a slash, never inside a word (SET-32). */}
        <span className="text-sm break-words text-fg-2">{detail}</span>
        {note && <span className="text-sm text-fg-2">{note}</span>}
      </span>
    </button>
  );
}
