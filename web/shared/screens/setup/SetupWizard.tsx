// The setup wizard (docs/design/screens/setup-wizard.md, D24): the questions
// that make a venue, asked once on the computer mez runs on (ADR-267). It is
// shown only while the server says there is no venue and that this browser is
// where one can be made (ADR-266).

import { ArrowRightIcon } from "lucide-react";
import { useEffect, useMemo, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { Redirect, useLocation } from "wouter";
import { paths } from "../../auth/route";
import { useAuthStore } from "../../auth/use-auth";
import { Button } from "../../ui";
import { Splash } from "../Splash";
import { BackupStep } from "./BackupStep";
import { CloudStep } from "./CloudStep";
import { PrinterStep } from "./PrinterStep";
import { ReadyStep } from "./ReadyStep";
import { RecoverFlow } from "./RecoverFlow";
import { recoverStepIndex, recoverSteps, type RecoverStepKey } from "./recover-logic";
import { SetupFrame } from "./SetupFrame";
import {
  allSteps,
  browserTimezone,
  checkStep,
  creatingTitle,
  finishSetup,
  indexOfAfter,
  lockedTitle,
  lockedWords,
  newAttempt,
  nextAfter,
  notAnswering,
  notStarted,
  lostTakenWords,
  readyLead,
  settlesALostAnswer,
  takenAfterALostAnswer,
  withoutPrefix,
  stageWords,
  startingAnswers,
  stepOf,
  steps,
  takenWords,
  timezoneList,
  withProfile,
  zoneOptions,
  type AfterStep,
  type Answers,
  type Failure,
  type Problems,
  type Progress,
  type TaxProfile,
} from "./setup-logic";
import { TaxesStep, VenueStep, YouStep } from "./steps";
import { browserPage, forgetSetupToken, takeSetupToken } from "./setup-token";
import { menuAddress } from "./ready-logic";
import { revealField } from "./reveal";
import { useReadOn } from "./use-read-on";
import { useSetupStatus } from "./use-setup-status";
import { placeOf, type Place } from "./system";
import { stroke } from "../../ui/stroke";

// What Settings can change later, said as it is: all of it but the currency, and the financial year
// until an invoice is out. Each of those says so at its own field (SET-11).
const lead = `${allSteps.length} steps. You can change all of it later in Settings, but for the currency, and the financial year once an invoice is out.`;

export function SetupWizard() {
  // Taken from the address once, before anything else reads it (setup-token.ts).
  const [token, setToken] = useState(() => takeSetupToken(browserPage()));
  // The setup link opened in a tab already on this page changes only the
  // fragment: nothing reloads, so the token is taken when it arrives.
  useEffect(() => {
    const arrived = () => {
      const next = takeSetupToken(browserPage());
      if (next !== null) setToken(next);
    };
    window.addEventListener("hashchange", arrived);
    return () => window.removeEventListener("hashchange", arrived);
  }, []);
  const status = useSetupStatus(token);
  // Once Create has begun the venue exists or is about to, and the server's
  // "no setup needed" is then this wizard's own doing, not a reason to leave.
  const [begun, setBegun] = useState(false);
  // Whether this tab was ever told the venue was still to be made. One that
  // was, and is then told it is made (Check again, after another tab or mez
  // setup made it), is told so, not sent away without a word (SET-16).
  // State, set as it is drawn, as React has state follow what it is given.
  const [wasNeeded, setWasNeeded] = useState(false);
  if (status.data?.needed === true && !wasNeeded) setWasNeeded(true);
  // Told to this computer alone, a Mac's words there (ADR-738); a container's, to any device (ADR-739).
  const place = placeOf(status.data);

  if (!begun) {
    if (status.isPending) return <Splash />;
    // The notices that are not setting the venue up have no welcome over them (SET-25).
    if (status.isError) {
      return (
        <SetupFrame fill={false}>
          <Notice top title="Can't reach mez" body={notAnswering(window.location.host)}>
            <Button variant="primary" onClick={() => void status.refetch()}>
              Try again
            </Button>
          </Notice>
        </SetupFrame>
      );
    }
    if (!status.data.needed) return wasNeeded ? <AlreadySetUp lost={false} place={place} /> : <Redirect to={paths.home} replace />;
    // In a container no browser is here: any may set up with the link, and is told how to get it.
    if (!status.data.here && place !== "container") {
      return (
        <SetupFrame fill={false}>
          <Notice
            top
            title="This venue is not set up yet"
            body="Setting up is done on the computer mez is installed on, not from another device. Open mez there, from the mez icon or at localhost in a browser, and come back here to pair this device afterwards."
          >
            <Button variant="secondary" onClick={() => void status.refetch()}>
              Check again
            </Button>
          </Notice>
        </SetupFrame>
      );
    }
    // On the machine, and without the token: any program on it could be (ADR-270). In a
    // container, any browser on the network.
    if (!status.data.unlocked) {
      return (
        <SetupFrame fill={false}>
          <Notice top title={lockedTitle(place)} body={lockedWords(place)}>
            <Button variant="secondary" onClick={() => void status.refetch()}>
              Check again
            </Button>
          </Notice>
        </SetupFrame>
      );
    }
  }
  return <Questions token={token} place={place} onBegin={() => setBegun(true)} />;
}

function Questions({ token, place, onBegin }: { token: string | null; place: Place; onBegin: () => void }) {
  const store = useAuthStore();
  const [, navigate] = useLocation();
  const timezones = useMemo(() => timezoneList(browserTimezone()), []);
  // The same zones in an owner's words, worked out once (SET-8).
  const zones = useMemo(() => zoneOptions(timezones), [timezones]);
  const [answers, setAnswers] = useState<Answers>(() => startingAnswers(browserTimezone()));
  // What the owner set by hand, so choosing a tax profile does not undo it.
  const touched = useRef(new Set<keyof Answers>());
  const [step, setStep] = useState(0);
  const [problems, setProblems] = useState<Problems>({});
  const [progress, setProgress] = useState<Progress>(notStarted);
  const [failure, setFailure] = useState<Failure | null>(null);
  // Which of the steps after Create is showing.
  const [after, setAfter] = useState<AfterStep>("printer");
  // Which of those were passed over: marked skipped, never done (SET-2).
  const [skipped, setSkipped] = useState<ReadonlySet<AfterStep>>(() => new Set());
  const [busy, setBusy] = useState(false);
  // This tab's Create, the same on every try: a try whose answer was lost is answered again (SET-27).
  const [attempt] = useState(newAttempt);
  // A try that settled a lost answer: the steps after Create say the venue was made with these answers (ADR-729).
  const [settled, setSettled] = useState(false);
  // Told Already set up after its own lost answer: its words point to the shortcut (on a Mac, Terminal), not a second tab's (ADR-729, ADR-738).
  const [lostThenTaken, setLostThenTaken] = useState(false);
  // The other way through: a venue this owner had before, brought back (RecoverFlow).
  const [recovering, setRecovering] = useState<RecoverStepKey | null>(null);
  // Continue refused a field: it takes the focus, and it is brought clear of the
  // foot that holds Continue with what is wrong under it (SetupFrame, SET-26).
  const form = useRef<HTMLFormElement>(null);
  const showProblem = useRef(false);
  useEffect(() => {
    if (!showProblem.current) return;
    showProblem.current = false;
    revealField(form.current?.querySelector<HTMLElement>("[aria-invalid='true']") ?? null);
  }, [problems]);

  const current = steps[step] ?? steps[0];
  const last = step === steps.length - 1;
  // A step's fields are read before it goes on (SET-18).
  const { readOn, note, goesOnFrom } = useReadOn(form, current.key);
  // After the venue is made its answers are spent: there is nothing to go back and change.
  const created = progress.made !== null;

  const change = <K extends keyof Answers>(key: K, value: Answers[K]) => {
    touched.current.add(key);
    setAnswers((a) => ({ ...a, [key]: value }));
    setProblems({});
  };
  const chooseProfile = (profile: TaxProfile) => {
    setAnswers((a) => withProfile(a, profile, touched.current));
    setProblems({});
  };

  const create = async () => {
    const before = failure;
    setBusy(true);
    setFailure(null);
    onBegin();
    const out = await finishSetup(
      { api: store.api, token, attempt, place, pair: (code) => store.pair(code), signIn: (id, pin) => store.signIn(id, pin) },
      answers,
      progress,
      window.location.host,
      setProgress,
    );
    setProgress(out.progress);
    setBusy(false);
    if (settlesALostAnswer(before, progress, out.progress)) setSettled(true);
    setLostThenTaken(takenAfterALostAnswer(before, progress, out.failure));
    // The venue exists: the token opens nothing now, and is not kept.
    if (out.progress.made) forgetSetupToken(browserPage().storage);
    // Done: the venue exists and the owner is signed in. What is left is the printer.
    if (out.progress.stage === "done") return;
    const failed = out.failure;
    if (failed?.kind === "field" && failed.field) {
      // A refused answer: back to its step, with the server's words under it.
      const at = steps.findIndex((s) => s.key === stepOf(failed.field ?? ""));
      if (at >= 0) setStep(at);
      showProblem.current = true;
      setProblems({ [failed.field]: failed.message });
      return;
    }
    setFailure(failed);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    const found = checkStep(current.key, answers, timezones);
    if (Object.keys(found).length > 0) {
      showProblem.current = true;
      setProblems(found);
      return;
    }
    setProblems({});
    // A field still under the row of buttons, or below it, is shown first: Enter in the GSTIN does not pass Menu prices by.
    if (readOn()) return;
    if (last) void create();
    else setStep(step + 1);
  };

  // Enter goes on from a card choice, as from a text field and as from a radio: Continue reads on to
  // one (SET-18), and Enter there only chose it again. Space still chooses. A list read-on stopped at,
  // not opened, touched or changed since, goes on too (SET-28); any other keeps the browser's own Enter,
  // which may be choosing from it. A held Enter goes on once.
  const enterGoesOn = (event: KeyboardEvent<HTMLFormElement>) => {
    const at = event.target;
    if (event.key !== "Enter" || event.defaultPrevented || !(at instanceof HTMLElement)) return;
    if (at.getAttribute("role") !== "radio" && !goesOnFrom(at)) return;
    event.preventDefault();
    if (!event.repeat) event.currentTarget.requestSubmit();
  };

  const leave = () => navigate(paths.home, { replace: true });

  if (progress.stage === "done") {
    // Each of these can be skipped, and the last one leaves the wizard.
    const onward = (kept: boolean) => {
      if (!kept) setSkipped((was) => new Set([...was, after]));
      const next = nextAfter(after);
      if (next === null) leave();
      else setAfter(next);
    };
    return (
      <SetupFrame lead={readyLead(settled)} leadWhenShort={after === "printer"} steps={allSteps} current={indexOfAfter(after)} skipped={skipped}>
        {after === "printer" && <PrinterStep api={store.api} onDone={onward} />}
        {after === "backup" && <BackupStep api={store.api} onDone={onward} />}
        {after === "cloud" && <CloudStep api={store.api} onDone={onward} />}
        {/* A new venue has no menu: the way on is to add one, and the till is the other (SET-6). */}
        {after === "ready" && <ReadyStep api={store.api} timezone={answers.timezone} onMenu={() => window.location.assign(menuAddress)} onTill={leave} />}
      </SetupFrame>
    );
  }

  if (recovering !== null) {
    return (
      <SetupFrame
        lead="Bring your venue back from mez Cloud, onto this computer. Four steps, and nothing here is changed until its backup is down and checked."
        leadWhenShort={recovering === "phone"}
        steps={recoverSteps}
        current={recoverStepIndex(recovering)}
      >
        <RecoverFlow
          api={store.api}
          token={token}
          pair={(code) => store.pair(code)}
          onStep={setRecovering}
          onBegun={() => {
            // The venue is on its way in: the server's "no setup needed" is now
            // this page's doing, and the token opens nothing more.
            onBegin();
            forgetSetupToken(browserPage().storage);
          }}
          onNewVenue={() => setRecovering(null)}
          onLeave={leave}
        />
      </SetupFrame>
    );
  }

  // Made without this tab: another tab, mez setup, or a try whose answer was lost (SET-16).
  if (failure?.kind === "taken" && !created) return <AlreadySetUp lost={lostThenTaken} place={place} />;

  if (busy || created || failure) {
    return (
      // An arrival of its own as it begins and where it stops, so the focus is on its words (SET-40).
      <SetupFrame
        lead={lead}
        leadWhenShort={false}
        steps={allSteps}
        current={steps.length - 1}
        arrival={failure ? `create:${failure.kind}` : "create"}
        fill={false}
      >
        <Creating
          progress={progress}
          failure={failure}
          place={place}
          busy={busy}
          onRetry={() => void create()}
          onLeave={leave}
          onOnward={() => {
            // The prefix alone is left: on to the printer and the backup, as with no failure (SET-45).
            setFailure(null);
            setProgress(withoutPrefix);
          }}
          onEdit={() => setFailure(null)}
        />
      </SetupFrame>
    );
  }

  const stepProps = { answers, problems, onChange: change };
  return (
    <SetupFrame lead={lead} leadWhenShort={step === 0} steps={allSteps} current={step} onStep={setStep}>
      <form ref={form} onSubmit={submit} onKeyDown={enterGoesOn} noValidate className="flex flex-1 flex-col">
        {/* Focused as the step arrives (use-step-arrival.ts). */}
        <h2 tabIndex={-1} className="text-title leading-tight font-title">
          {titles[current.key]}
        </h2>
        <p className="mt-1 max-w-2xl text-base text-fg-2">{blurbs[current.key]}</p>
        {step === 0 && (
          <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 rounded-card bg-sunken px-4 py-3">
            <p className="min-w-56 flex-1 text-sm text-fg-2">
              Had this venue on another computer, paired to mez Cloud? Bring it back with its menu, staff and sales, and skip these questions.
            </p>
            {/* A finger's height, as the wizard's other buttons (SET-22). */}
            <Button
              variant="ghost"
              onClick={() => {
                // Held open from here: a venue's backup takes minutes to come down, and the
                // wizard must not be taken away over a status check that failed meanwhile.
                onBegin();
                setRecovering("phone");
              }}
            >
              I had mez before
            </Button>
          </div>
        )}
        <div className="mt-5">
          {current.key === "venue" && <VenueStep {...stepProps} zones={zones} />}
          {current.key === "taxes" && <TaxesStep {...stepProps} onProfile={chooseProfile} />}
          {current.key === "you" && <YouStep {...stepProps} />}
        </div>
        {/* Where among the steps this is, the rounds above say, for every step alike (SET-11). */}
        <div className="mt-auto flex flex-wrap items-center gap-3 pt-6">
          {/* Why the page moved when Continue read on, and how to go on from a list (SET-28). */}
          <p role="status" className="text-sm text-fg-2 empty:hidden">
            {note}
          </p>
          <div className="ml-auto flex gap-3">
            {step > 0 && (
              <Button
                className="min-w-32"
                onClick={() => {
                  setProblems({});
                  setStep(step - 1);
                }}
              >
                Back
              </Button>
            )}
            <Button type="submit" variant="primary" className="min-w-44">
              {last ? "Create the venue" : "Continue"}
              <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
            </Button>
          </div>
        </div>
      </form>
    </SetupFrame>
  );
}

// What each step asks, and why (S1 to S3): the step's name is in the row above.
const titles: Readonly<Record<(typeof steps)[number]["key"], string>> = {
  venue: "Tell mez about the venue",
  taxes: "Tax and invoice numbers",
  you: "You, and your PIN",
};

const blurbs: Readonly<Record<(typeof steps)[number]["key"], string>> = {
  venue: "This is what bills, the guest menu and the Z-report will say, and the day and the money they count in.",
  taxes: "How tax is charged, and how invoices are numbered: without gaps, starting again each financial year. Ask your accountant if you are unsure.",
  // The name's hint says it is the owner's, and the PIN's that it signs in at every till.
  you: "The first person on the till. Everyone else is added afterwards, each with a PIN of their own.",
};

interface CreatingProps {
  progress: Progress;
  failure: Failure | null;
  /** Where mez runs: the locked heading is said in its words. */
  place: Place;
  busy: boolean;
  onRetry: () => void;
  onLeave: () => void;
  /** On to the steps after Create without the prefix, which Settings sets: the backup is asked there. */
  onOnward: () => void;
  /** Back to the questions: only offered before a venue exists. */
  onEdit: () => void;
}

/** Create, as it runs and where it stops (setup-wizard.md, States). */
function Creating({ progress, failure, place, busy, onRetry, onLeave, onOnward, onEdit }: CreatingProps) {
  if (!failure) {
    return (
      <Notice title={stageWords[progress.stage]} body="This takes a moment. Leave this page open.">
        <p role="status" className="text-sm text-fg-3">
          {busy ? "Working" : "Finishing"}
        </p>
      </Notice>
    );
  }
  const created = progress.made !== null;
  // A venue made without this tab is told by AlreadySetUp, without the steps.
  return (
    <Notice title={creatingTitle(failure, created, place)} body={failure.message} alert>
      {failure.kind === "retry" && (
        <Button variant="primary" onClick={onRetry}>
          Try again
        </Button>
      )}
      {/* Not where Create went unanswered: the venue may be made with these answers (SET-36). */}
      {(failure.kind === "retry" || failure.kind === "locked") && !created && failure.unanswered !== true && (
        <Button onClick={onEdit}>Back to the questions</Button>
      )}
      {failure.kind === "retry" && progress.stage === "prefix" && <Button onClick={onOnward}>Continue without it</Button>}
      {failure.kind === "prefix" && (
        <Button variant="primary" onClick={onOnward}>
          Continue
        </Button>
      )}
      {failure.kind === "no_code" && (
        <Button variant="primary" onClick={onLeave}>
          Pair this device
        </Button>
      )}
    </Notice>
  );
}

/**
 * The venue was made, and not by this tab: another tab, mez setup, or a try
 * whose answer never came back (SET-16). Pair this device loads mez afresh:
 * where the other tab paired this browser, mez opens at signing in, and
 * where it did not, at pairing. Lost is this tab's own Create gone
 * unanswered first: perhaps its venue, and the way on is the shortcut,
 * which pairs this computer while nothing is paired (ADR-729); on a Mac,
 * `mez pair` in Terminal (ADR-738).
 */
function AlreadySetUp({ lost, place }: { lost: boolean; place: Place }) {
  // Drawn afresh where the wizard was: an arrival as it is drawn, its heading focused and its words
  // said, as Create's other notices are, its button next by Tab (SET-43).
  return (
    <SetupFrame fill={false} arrival={lost ? "taken:lost" : "taken"}>
      <Notice top alert title="Already set up" body={lost ? lostTakenWords(place) : takenWords}>
        <Button variant="primary" onClick={() => window.location.assign(paths.home)}>
          Pair this device
        </Button>
      </Notice>
    </SetupFrame>
  );
}

interface NoticeProps {
  title: string;
  body: string;
  alert?: boolean;
  /** The page's own heading, where no welcome is over it (SET-25). */
  top?: boolean;
  children?: React.ReactNode;
}

/** A few lines and their buttons, in a card of their own height (SET-13). */
function Notice({ title, body, alert, top, children }: NoticeProps) {
  const Heading = top ? "h1" : "h2";
  return (
    <div className="flex flex-col items-start gap-3">
      <Heading className="text-title leading-tight font-title">{title}</Heading>
      <p role={alert ? "alert" : undefined} className="max-w-xl text-base text-fg">
        {body}
      </p>
      <div className="mt-3 flex flex-wrap gap-3">{children}</div>
    </div>
  );
}
