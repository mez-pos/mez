// The destination the venue was restored from, offered and not turned on
// (Phase 20 Task 42c2, ADR-694): above how the backup is doing, until a
// destination is saved, this one or another. One press backs up there again;
// a bucket's secret was kept by the restore, so nothing is typed.

import { useId, useState } from "react";
import type { BackupOffer, BackupRequest, BackupResponse } from "../../../shared/api-types";
import { AtTheVenue } from "../../../shared/shell/AtTheVenue";
import { Button } from "../../../shared/ui";
import { useVenueClock } from "../../../shared/use-venue";
import { useAway } from "../../../shared/use-realtime";
import { venueDateTime } from "../../../shared/venue-clock";
import { offerInput, offerProblemOf, offerWords } from "./backup-logic";

export interface BackupOfferNoticeProps {
  offer: BackupOffer;
  /** Saves, and resolves with the backup as the server now holds it: with no offer, once it is taken. */
  onSave: (input: BackupRequest) => Promise<BackupResponse>;
}

export function BackupOfferNotice({ offer, onSave }: BackupOfferNoticeProps) {
  const clock = useVenueClock();
  // A backup is set by someone at the venue (ADR-308).
  const away = useAway();
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const titleId = useId();
  const words = offerWords(offer, (iso) => venueDateTime(iso, clock.timezone));
  const take = () => {
    setBusy(true);
    setProblem(null);
    onSave(offerInput(offer))
      .catch((err: unknown) => setProblem(offerProblemOf(err, offer)))
      .finally(() => setBusy(false));
  };

  return (
    <section aria-labelledby={titleId} className="flex flex-col gap-3 rounded border border-chip-warning-border bg-chip-warning-bg p-4 text-chip-warning-fg">
      <h2 id={titleId} className="text-lg font-semibold wrap-break-word">
        {words.title}
      </h2>
      {words.lines.map((line) => (
        <p key={line} className="max-w-prose text-base">
          {line}
        </p>
      ))}
      {busy && (
        <p role="status" className="text-base">
          Trying it. This can take up to twenty seconds.
        </p>
      )}
      {problem && (
        <p role="alert" className="max-w-prose text-base font-semibold wrap-break-word">
          {problem}
        </p>
      )}
      {away ? (
        <AtTheVenue>This is turned on at the venue.</AtTheVenue>
      ) : (
        <Button className="self-start" disabled={busy} onClick={take}>
          {busy ? "Backing up" : "Back up there again"}
        </Button>
      )}
    </section>
  );
}
