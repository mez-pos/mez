// Correct a Z-report (EB-12, Phase 20 Task 48a, ADR-670): the shift's
// report worked out again from its bills as they stand now, a new report
// that names the one it corrects and says why. The original is kept, and
// says what replaced it. Asked of those who may close a shift.

import { useState } from "react";
import type { ZReportResponse } from "../../../shared/api-types";
import { Button, Modal } from "../../../shared/ui";
import { useCorrectZReport } from "../../../shared/zreport/use-zreport";
import { Field, inputClass } from "../FormFields";
import { correctionProblem, maxCorrectionReason } from "./zlist-logic";

interface CorrectModalProps {
  number: number;
  shiftId: number;
  onClose: () => void;
  /** Told the correction issued. */
  onIssued: (z: ZReportResponse) => void;
}

export function CorrectModal({ number, shiftId, onClose, onIssued }: CorrectModalProps) {
  const correct = useCorrectZReport();
  const [reason, setReason] = useState("");
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const problem = correctionProblem(reason);

  const issue = () => {
    setTried(true);
    if (problem !== null || busy) return;
    setBusy(true);
    setError(null);
    correct(shiftId, reason.trim())
      .then(onIssued)
      .catch((err: unknown) => setError(err instanceof Error ? err.message : String(err)))
      .finally(() => setBusy(false));
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={`Correct Z-report ${number}`}
      size="md"
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Cancel
          </Button>
          <Button variant="primary" onClick={issue} disabled={busy}>
            {busy ? "Issuing the correction" : "Issue the correction"}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-base text-fg-2">
          The shift&apos;s report is worked out again from its bills as they stand now, and issued as a new report that names this one. Z-report {number} is
          kept as it was, and says what replaced it.
        </p>
        <Field label="Why" hint={`It is printed and kept with the correction. Up to ${maxCorrectionReason} characters.`} error={tried ? problem : null}>
          {(id, aria) => (
            <textarea
              id={id}
              {...aria}
              className={`${inputClass} min-h-24 py-3`}
              rows={3}
              value={reason}
              disabled={busy}
              placeholder="The cakes were filed under coffee"
              onChange={(e) => {
                setReason(e.target.value);
                setError(null);
              }}
            />
          )}
        </Field>
        {error && (
          <p role="alert" className="text-base text-danger">
            {error}
          </p>
        )}
      </div>
    </Modal>
  );
}
