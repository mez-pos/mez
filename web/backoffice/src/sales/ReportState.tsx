// What a report screen says in its figures' place: that no days are picked,
// that the range is being added up, or that it could not be read.

import { wordsOf } from "../../../shared/api";
import { EmptyState, InboxIcon } from "../../../shared/ui";

interface ReportStateProps {
  picked: boolean;
  /** Why the days are not picked, in words (ADR-671). */
  problem?: string | null;
  pending: boolean;
  error: unknown;
  onRetry: () => void;
}

export function ReportState({ picked, problem = null, pending, error, onRetry }: ReportStateProps) {
  if (!picked) return <p className="text-base text-fg-muted">{problem ?? "Pick a first and a last day."}</p>;
  if (error) {
    return (
      <EmptyState
        icon={<InboxIcon />}
        line={wordsOf(error, "Can't reach the mez server. Check this computer's connection.")}
        action={{ label: "Try again", onClick: onRetry }}
      />
    );
  }
  if (pending) return <p className="text-base text-fg-muted">Adding up the range</p>;
  return null;
}
