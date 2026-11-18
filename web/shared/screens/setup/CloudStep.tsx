// The wizard's mez Cloud step (setup-wizard.md, ADR-322): an owner who has a
// mez Cloud account types the code from it, and the venue is paired before
// its first sale. It comes once the venue exists and the owner is signed in,
// because pairing is the owner's to do (ADR-320), and it can be skipped: the
// till needs none of it.

import { ArrowRightIcon } from "lucide-react";
import { useEffect, useRef, useState, type FormEvent } from "react";
import type { ApiClient } from "../../api";
import type { CloudPairResponse } from "../../api-types";
import { backOfficeAddress, cleanCode, codeRefusal, pairRefusal, pairToCloud, pairedLines } from "../../cloud-pair";
import { Button } from "../../ui";
import { TextField } from "./fields";
import { reveal, revealField } from "./reveal";
import { onePress } from "./one-press";
import { stroke } from "../../ui/stroke";

export function CloudStep({ api, onDone }: { api: ApiClient; onDone: (paired: boolean) => void }) {
  const [typed, setTyped] = useState("");
  const [problem, setProblem] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [paired, setPaired] = useState<CloudPairResponse | null>(null);
  const done = useRef<HTMLHeadingElement>(null);
  const form = useRef<HTMLFormElement>(null);
  // Each answer takes the focus Connect let fall while it waited (SET-20): the paired venue's words, or
  // the code with what is wrong with it.
  useEffect(() => {
    if (paired) reveal(done.current);
  }, [paired]);
  useEffect(() => {
    if (problem !== null && !busy) revealField(form.current?.querySelector<HTMLElement>("[aria-invalid='true']") ?? null);
  }, [problem, busy]);

  const connect = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    const refused = codeRefusal(typed);
    const code = cleanCode(typed);
    if (refused !== null || code === null) {
      setProblem(refused);
      return;
    }
    setBusy(true);
    setProblem(null);
    try {
      setPaired(await pairToCloud(api, code));
    } catch (err) {
      setProblem(pairRefusal(err));
    } finally {
      setBusy(false);
    }
  };

  if (paired) {
    return (
      <div className="flex flex-1 flex-col">
        <h2 ref={done} tabIndex={-1} className="text-title leading-tight font-title">
          Connected to mez Cloud
        </h2>
        <div role="status" className="mt-5 flex flex-col gap-3" data-testid="cloud-paired">
          {pairedLines(paired).map((line) => (
            <p key={line} className="text-base">
              {line}
            </p>
          ))}
          <p className="text-base text-fg-2">From a phone or a computer elsewhere, the back office opens at:</p>
          <p className="text-lg font-semibold break-all">{backOfficeAddress(paired.hostname)}</p>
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
    <form ref={form} onSubmit={(event) => void connect(event)} noValidate className="flex flex-1 flex-col">
      <h2 className="text-title leading-tight font-title">Connect to mez Cloud</h2>
      <p className="mt-1 max-w-2xl text-base text-fg-2">
        If you have a mez Cloud account, a code from it joins this venue to it: the back office opens from anywhere, guests can order from their phones, and a
        backup is kept away from this computer. The till works the same without it, and you can do this any time later, in the back office under Devices.
      </p>
      <div className="mt-5 max-w-md">
        <TextField
          label="Pairing code"
          value={typed}
          onChange={(v) => {
            setTyped(v);
            setProblem(null);
          }}
          error={problem ?? undefined}
          hint={
            busy
              ? "Connecting, and starting the backup. This can take up to twenty seconds."
              : "From your mez Cloud account, under this venue. It works once, for an hour."
          }
          // Eight characters, and room for the spaces or the hyphen a person types between them.
          maxLength={16}
          autoCapitalize="characters"
          className="tracking-widest uppercase"
        />
      </div>
      <div className="mt-auto flex flex-wrap items-center justify-end gap-3 pt-6">
        <Button disabled={busy} onClick={onePress(() => onDone(false))}>
          Skip for now
        </Button>
        <Button
          type="submit"
          variant="primary"
          className="min-w-44"
          disabled={busy}
          // A double click on the step before's button is not a Connect (one-press.ts).
          onClick={(event) => {
            if (event.detail > 1) event.preventDefault();
          }}
        >
          {busy ? "Connecting" : "Connect"}
        </Button>
      </div>
    </form>
  );
}
