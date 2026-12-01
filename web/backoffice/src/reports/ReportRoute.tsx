// A Z-report by the number in its path, with the shift's exports under it
// (backoffice-reports.md). Fetched apart as one screen (ADR-486): the
// report and its exports arrive together, so the report never waits on a
// second fetch for its foot, and a foot that cannot be fetched is never a
// report that did not load.

import { useState } from "react";
import { Redirect, useLocation } from "wouter";
import { Button, Card, useToast } from "../../../shared/ui";
import { ZReportScreen } from "../../../shared/zreport/ZReportScreen";
import { reportCard } from "../../../shared/zreport/layout";
import { useAway } from "../../../shared/use-realtime";
import { usePermissions } from "../shell/BackOfficeShell";
import { CorrectModal } from "./CorrectModal";
import { ExportsPanel } from "./ExportsPanel";
import { canCorrect } from "./zlist-logic";

/** A report by the number in its path; a path that is not one is sent back to the list. */
export function ReportRoute({ number }: { number: number }) {
  const [, navigate] = useLocation();
  const permissions = usePermissions();
  const away = useAway();
  const toast = useToast();
  // The shift whose report is being corrected, while the question is open (ADR-670).
  const [correcting, setCorrecting] = useState<number | null>(null);
  if (!Number.isSafeInteger(number) || number < 1) return <Redirect to="/reports" replace />;
  return (
    <>
      <ZReportScreen
        number={number}
        backLabel="All reports"
        onBack={() => navigate("/reports")}
        onOpen={(n) => navigate(`/reports/${n}`)}
        extraActions={(z) => (
          <>
            <Button onClick={() => navigate(`/shifts/${z.shift_id}/tips`)}>Tips</Button>
            {canCorrect(permissions, z, away) && <Button onClick={() => setCorrecting(z.shift_id)}>Correct this report</Button>}
          </>
        )}
        footer={(z) => (
          <Card padding="lg" className={`mx-auto mt-4 w-full max-w-6xl ${reportCard}`}>
            <ExportsPanel shiftId={z.shift_id} />
          </Card>
        )}
      />
      {correcting !== null && (
        <CorrectModal
          number={number}
          shiftId={correcting}
          onClose={() => setCorrecting(null)}
          onIssued={(z) => {
            setCorrecting(null);
            // The report the server corrected: the shift's newest, which another device may have issued since.
            toast(`Z-report ${z.number} issued, correcting Z-report ${z.corrects ?? number}, and queued for the report printer.`, { tone: "success" });
            navigate(`/reports/${z.number}`);
          }}
        />
      )}
    </>
  );
}
