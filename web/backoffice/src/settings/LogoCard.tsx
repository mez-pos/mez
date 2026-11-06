// The logo above the venue's name on every receipt, bill and credit note
// (backoffice-settings.md, "Logo"; ADR-468). Unlike the cards with a foot,
// a picture is kept as soon as it is chosen: the server makes the 1-bit
// logo, and it is that the venue needs to see, here and in the receipt's
// preview below.

import { useId, useState } from "react";
import type { LogoResponse, ReceiptResponse } from "../../../shared/api-types";
import { OnAMirror } from "../../../shared/shell/OnAMirror";
import { Button, Card } from "../../../shared/ui";
import { useOnMirror } from "../../../shared/use-mirror";
import { LOGO_TYPES, logoFileProblem, logoSizeText } from "./logo-logic";
import { LogoInk } from "./LogoInk";
import { problemOf } from "./settings-logic";

interface LogoCardProps {
  logo: LogoResponse | undefined;
  api: {
    setLogo: (picture: Blob) => Promise<ReceiptResponse>;
    clearLogo: () => Promise<ReceiptResponse>;
  };
}

type Busy = "keeping" | "removing" | null;

export function LogoCard({ logo, api }: LogoCardProps) {
  const inputId = useId();
  const mirror = useOnMirror();
  const [busy, setBusy] = useState<Busy>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const [said, setSaid] = useState<string | null>(null);

  const run = (kind: Exclude<Busy, null>, act: () => Promise<ReceiptResponse>, done: string) => {
    setBusy(kind);
    setProblem(null);
    setSaid(null);
    act()
      .then(() => setSaid(done))
      .catch((err: unknown) => setProblem(problemOf(err).message))
      .finally(() => setBusy(null));
  };
  const choose = (file: File | undefined) => {
    if (!file) return;
    const refused = logoFileProblem(file);
    if (refused) {
      setSaid(null);
      setProblem(refused);
      return;
    }
    run("keeping", () => api.setLogo(file), "Kept. It prints at the head of the next receipt.");
  };

  return (
    <Card padding="lg" className="min-w-0 flex-1">
      <h2 className="font-title text-xl">Logo</h2>
      <p className="mt-1 max-w-xl text-base text-fg-2">
        Your mark above the venue's name on every receipt, bill and credit note. It prints in black, trimmed to what it draws: light colours do not print, so a
        black version prints best. A picture is kept as soon as you choose it.
      </p>

      <div className="mt-6 flex max-w-xl flex-col gap-4">
        <div className="flex min-h-24 items-center justify-center rounded border border-line bg-raised px-4 py-5">
          {logo ? (
            <LogoInk image={logo.image} dots={logo.width} rows={logo.height} width={`${logo.width}px`} label="The logo as it prints" />
          ) : (
            <p className="text-base text-fg-muted">No logo: the receipt starts with the venue's name.</p>
          )}
        </div>
        {logo && <p className="text-sm text-fg-muted">As it prints: {logoSizeText(logo)}.</p>}

        <div className="flex flex-wrap gap-tap-gap" hidden={mirror}>
          <label
            htmlFor={inputId}
            aria-disabled={busy !== null}
            className="inline-flex min-h-tap cursor-pointer items-center rounded-button border border-line-strong bg-raised px-4 text-base font-semibold focus-within:outline-2 focus-within:outline-focus aria-disabled:cursor-default aria-disabled:opacity-40"
          >
            {busy === "keeping" ? "Keeping the picture" : logo ? "Choose another picture" : "Choose a picture"}
            <input
              id={inputId}
              type="file"
              accept={LOGO_TYPES.join(",")}
              className="sr-only"
              disabled={busy !== null}
              onChange={(e) => {
                choose(e.target.files?.[0]);
                e.target.value = "";
              }}
            />
          </label>
          {logo && (
            <Button
              variant="secondary"
              disabled={busy !== null}
              onClick={() => run("removing", api.clearLogo, "Removed. The receipt starts with the venue's name.")}
            >
              {busy === "removing" ? "Removing" : "Remove"}
            </Button>
          )}
        </div>
        {mirror && <OnAMirror />}
        <p role="status" className="text-base font-semibold text-success empty:hidden">
          {said}
        </p>
        {problem && (
          <p role="alert" className="text-base text-danger">
            {problem}
          </p>
        )}
      </div>
    </Card>
  );
}
