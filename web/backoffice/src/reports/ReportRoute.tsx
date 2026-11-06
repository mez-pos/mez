// A Z-report by the number in its path, with the shift's exports under it
// (backoffice-reports.md). Fetched apart as one screen (ADR-486): the
// report and its exports arrive together, so the report never waits on a
// second fetch for its foot, and a foot that cannot be fetched is never a
// report that did not load.

import { Redirect, useLocation } from "wouter";
import { Button, Card } from "../../../shared/ui";
import { ZReportScreen } from "../../../shared/zreport/ZReportScreen";
import { ExportsPanel } from "./ExportsPanel";

/** A report by the number in its path; a path that is not one is sent back to the list. */
export function ReportRoute({ number }: { number: number }) {
  const [, navigate] = useLocation();
  if (!Number.isSafeInteger(number) || number < 1) return <Redirect to="/reports" replace />;
  return (
    <ZReportScreen
      number={number}
      backLabel="All reports"
      onBack={() => navigate("/reports")}
      extraActions={(z) => <Button onClick={() => navigate(`/shifts/${z.shift_id}/tips`)}>Tips</Button>}
      footer={(z) => (
        <Card padding="lg" className="mx-auto mt-4 w-full max-w-6xl">
          <ExportsPanel shiftId={z.shift_id} />
        </Card>
      )}
    />
  );
}
