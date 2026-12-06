// First run: redeem a pairing code for a device token (docs/phases/phase-05.md,
// Task 6). The same screen pairs a terminal on ink and a back office on paper.
//
// A venue that is not made yet has no codes to redeem. Then the terminal on
// the server's own machine goes to the setup wizard, and anything else is told
// where the wizard is (ADR-267): in a container, how to get its link, since
// any browser that opens that may set the venue up (ADR-739).

import { useEffect, useRef, useState, type FormEvent } from "react";
import { Redirect } from "wouter";
import { formatPairingCode, isCompletePairingCode } from "../auth/format";
import type { AuthStatus } from "../auth/auth-store";
import { pairingError } from "../auth/messages";
import { linkedCode } from "../auth/pairing-link";
import type { AppKind } from "../auth/storage";
import { useAuth, useAuthStore } from "../auth/use-auth";
import { Button, buttonClass, Logo, Meta } from "../ui";
import { setupPath } from "./setup/setup-path";
import { containerLinkCommand, placeOf } from "./setup/system";
import { useSetupStatus } from "./setup/use-setup-status";
import { pairWords, type PairWords } from "./pair-words";
import { Splash } from "./Splash";
import { fieldClass } from "../ui/field";
import { cx } from "../ui/cx";
import { focusButton } from "../ui/focus";

const appNames: Record<AppKind, string> = { terminal: "terminal", backoffice: "back office", kitchen: "kitchen display" };

type Notice = NonNullable<Extract<AuthStatus, { kind: "unpaired" }>["notice"]>;

const notices: Record<Notice, string> = {
  revoked: "This device was unpaired from the back office. Pair it again to keep using it.",
  unrecognised: "The server no longer recognises this device. Pair it again to keep using it.",
  // A session mez Cloud handed this tab (ADR-355): opened again from there,
  // not by pairing, which is for the venue's own devices.
  cloud_ended: "The back office you opened from mez Cloud has closed. Open it again from mez Cloud.",
  cloud_signed_out: "You signed out of the back office you opened from mez Cloud.",
};

export function PairScreen({ app }: { app: AppKind }) {
  const setup = useSetupStatus();
  // The first answer is waited for, so the wizard's own machine never sees
  // this form flash by. A server that does not answer is not waited on: the
  // form says it cannot be reached when a code is tried.
  if (setup.isPending && setup.failureCount === 0) return <Splash />;
  if (setup.data?.needed) {
    // Only the terminal has the wizard among its routes; the others link to it.
    if (setup.data.here && app === "terminal") return <Redirect to={setupPath} replace />;
    return <NotSetUp here={setup.data.here} container={setup.data.container === true} onCheck={() => void setup.refetch()} />;
  }
  // At the venue's computer with nothing paired yet, the way to a code is the shortcut (ADR-729, 3), on a Mac Terminal (ADR-738).
  return <PairForm app={app} words={pairWords(setup.data?.here === true, setup.data?.unpaired === true, placeOf(setup.data))} />;
}

/** Where to set the venue up, said to a device that is not where it is done. */
function notHereWords(container: boolean): string {
  return container
    ? `mez runs in a container here, and is set up from its setup link. On the computer Docker runs on, in the folder with mez's compose file, run ${containerLinkCommand}, open the link it prints in a browser there, then pair this device with a code from it.`
    : "Setting up is done on the computer mez is installed on. Open mez there, from the mez icon or at localhost in a browser, then pair this device with a code from it.";
}

/** What a device sees while the venue has not been made. */
function NotSetUp({ here, container, onCheck }: { here: boolean; container: boolean; onCheck: () => void }) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-canvas p-6 text-fg">
      <div className="flex w-full max-w-md flex-col gap-6">
        <div>
          <Logo className="mb-6 h-9" />
          <Meta items={["First run"]} />
          <h1 className="mt-3 text-title leading-tight font-title">This venue is not set up yet</h1>
          <p className="mt-3 text-base text-fg-2">{here ? "It takes a few minutes, and it is done once, here." : notHereWords(container)}</p>
        </div>
        {here ? (
          // A plain link: the wizard is the terminal's, outside this app's own routes.
          // A link that must look like a Button wears its classes (ADR-406).
          <a href={setupPath} className={buttonClass("primary")}>
            Set up this venue
          </a>
        ) : (
          <Button onClick={onCheck} className="w-full">
            Check again
          </Button>
        )}
        <Meta items={["Server", window.location.host]} />
      </div>
    </main>
  );
}

function PairForm({ app, words }: { app: AppKind; words: PairWords }) {
  const status = useAuth();
  const store = useAuthStore();
  // A device opened from the QR code beside a pairing code arrives with the
  // code in its address (ADR-367): it is typed in and tried at once, and a
  // refusal is shown over it as if it had been typed.
  const [code, setCode] = useState(() => linkedCode() ?? "");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const host = window.location.host;
  const notice = status.kind === "unpaired" && status.notice ? notices[status.notice] : null;
  const back = status.kind === "unpaired" ? (status.back ?? null) : null;
  const ready = isCompletePairingCode(code) && !busy;

  const pair = async (attempt: string) => {
    setBusy(true);
    setError(null);
    try {
      await store.pair(attempt);
    } catch (err) {
      setError(pairingError(err, host));
      setBusy(false);
    }
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (ready) void pair(code);
  };

  // Once, as the form appears: the scanned code is good once itself.
  const scanned = useRef(linkedCode());
  useEffect(() => {
    const attempt = scanned.current;
    scanned.current = null;
    if (attempt !== null) void pair(attempt);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- runs on the first draw only
  }, []);

  // T01: one question, where the code comes from in the back office's own
  // words, and the form on a card beside it from 1024 wide.
  return (
    <main className="flex min-h-screen flex-col bg-canvas p-6 text-fg md:p-8">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <Logo className="h-9" />
        <Meta items={["Server", host]} />
      </header>
      <div className="m-auto grid w-full max-w-4xl items-center gap-8 py-8 lg:grid-cols-2 lg:gap-12">
        <div>
          <h1 className="text-title leading-tight font-title">Pair this {appNames[app]}</h1>
          <p className="mt-2 text-base text-fg-2">{words.lead}</p>
          {/* role="list": with no list style, Safari's VoiceOver stops calling it a list. */}
          <ol role="list" className="mt-6 flex flex-col gap-4">
            {words.steps.map((step, i) => (
              <li key={step} className="flex items-start gap-3 text-base">
                <span aria-hidden="true" className="flex size-7 shrink-0 items-center justify-center rounded-round bg-sunken text-sm font-semibold">
                  {i + 1}
                </span>
                <span className="pt-0.5">{step}</span>
              </li>
            ))}
          </ol>
        </div>

        <form onSubmit={submit} className="flex flex-col gap-5 rounded-card border border-line bg-raised p-6 shadow-card" noValidate>
          {notice && (
            <p role="status" className="rounded border border-chip-warning-border bg-chip-warning-bg px-4 py-3 text-base text-chip-warning-fg">
              {notice}
              {back && (
                <>
                  {" "}
                  <a href={back} className={cx("rounded-tight font-semibold underline underline-offset-2", focusButton)}>
                    Back to mez Cloud
                  </a>
                </>
              )}
            </p>
          )}

          <label className="flex flex-col gap-2">
            <span className="text-base font-semibold">Pairing code</span>
            <input
              value={code}
              onChange={(event) => {
                setCode(formatPairingCode(event.target.value));
                setError(null);
              }}
              placeholder="XXXX-XXXX"
              autoComplete="one-time-code"
              autoCapitalize="characters"
              autoCorrect="off"
              spellCheck={false}
              enterKeyHint="go"
              aria-invalid={error !== null}
              aria-describedby={error ? "pair-error pair-hint" : "pair-hint"}
              className={cx(fieldClass, "h-14 px-4 text-center text-xl tracking-widest uppercase")}
              autoFocus
            />
          </label>
          {/* The server reads them so (internal/domain/id, Normalize): a code read aloud survives. */}
          <p id="pair-hint" className="-mt-3 text-sm text-fg-3">
            Letters and numbers. O is read as 0, and I or L as 1.
          </p>

          {error && (
            <p id="pair-error" role="alert" className="text-base text-danger">
              {error}
            </p>
          )}

          <Button type="submit" variant="primary" size="charge" disabled={!ready} className="w-full">
            {busy ? "Pairing\u2026" : "Pair"}
          </Button>
        </form>
      </div>
    </main>
  );
}
