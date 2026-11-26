// Find printers, in the printer form (EB-19, Phase 20 Task 49d, ADR-677):
// the setup wizard's search, here too. It asks the server to look on this
// computer and its network (POST /api/v1/printers/discover, ADR-259), lists
// what answered, and a pick fills how the printer connects and its address.
// Nothing is saved until the form is.

import { SearchIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { DiscoverResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { choicesOf, type PrinterChoice } from "../../../shared/screens/setup/printer-logic";
import { Button } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { foundText, problemOf } from "./printers-logic";

type Search = { state: "idle" } | { state: "searching" } | { state: "found"; found: DiscoverResponse } | { state: "failed"; message: string };

export function FindPrinters({ onPick }: { onPick: (choice: PrinterChoice) => void }) {
  const store = useAuthStore();
  const [search, setSearch] = useState<Search>({ state: "idle" });
  // A search left running when the form closes is stopped: it holds a request the server counts against its few a minute.
  const running = useRef<AbortController | null>(null);
  useEffect(() => () => running.current?.abort(), []);
  const find = async () => {
    running.current?.abort();
    const controller = new AbortController();
    running.current = controller;
    setSearch({ state: "searching" });
    try {
      // A network takes a while to ask: the wizard waits as long.
      const found = await store.api.post<DiscoverResponse>("/api/v1/printers/discover", undefined, { timeoutMs: 25_000, signal: controller.signal });
      setSearch({ state: "found", found });
    } catch (err) {
      if (controller.signal.aborted) return;
      setSearch({ state: "failed", message: problemOf(err).message });
    }
  };
  const choices = search.state === "found" ? choicesOf(search.found) : [];

  return (
    <div className="flex flex-col gap-2">
      <div>
        <Button disabled={search.state === "searching"} onClick={() => void find()}>
          <SearchIcon aria-hidden="true" size={17} />
          {search.state === "searching" ? "Looking for printers" : search.state === "idle" ? "Find printers" : "Look again"}
        </Button>
      </div>
      {choices.length > 0 && (
        <ul aria-label="Printers found" className="grid gap-1">
          {choices.map((c) => (
            <li key={`${c.transport}|${c.address}`}>
              <button
                type="button"
                onClick={() => onPick(c)}
                className={cx(
                  "flex min-h-11 w-full flex-col justify-center rounded border border-line px-3 py-1.5 text-left hover:bg-raised-high",
                  focusButton,
                )}
              >
                <span className="text-base font-semibold">{c.label}</span>
                <span className="text-sm text-fg-muted">{c.known ? `${c.detail} · Already added` : c.detail}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
      <p role="status" className="text-sm text-fg-muted">
        {search.state === "searching"
          ? "Looking on this computer and its network. This can take up to 20 seconds."
          : search.state === "found"
            ? foundText(search.found)
            : search.state === "failed"
              ? search.message
              : ""}
      </p>
    </div>
  );
}
