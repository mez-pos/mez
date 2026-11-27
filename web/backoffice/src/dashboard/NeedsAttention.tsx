// Needs attention (Phase 19 Task 17c1, B1): problems before praise. Each
// problem is a row that says what is wrong and what it means, and opens
// the screen where it is fixed; under them, what was checked and is fine.

import {
  ArchiveRestoreIcon,
  ChevronRightIcon,
  CircleArrowUpIcon,
  CircleSlashIcon,
  DatabaseBackupIcon,
  PackageIcon,
  PrinterIcon,
  TimerIcon,
  type LucideIcon,
} from "lucide-react";
import { Link } from "wouter";
import { Button } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { namesText, type Need, type NeedKind, type NeedTone } from "./needs-logic";
import { Panel } from "./Panel";
import { focusButton } from "../../../shared/ui/focus";

const icons: Record<NeedKind, LucideIcon> = {
  printer: PrinterIcon,
  table: TimerIcon,
  restored: ArchiveRestoreIcon,
  backup: DatabaseBackupIcon,
  stock: PackageIcon,
  sold_out: CircleSlashIcon,
  update: CircleArrowUpIcon,
};

// The icon in its tone's ink, on nothing: a tinted tile behind it was
// decoration on a working screen (BO-40). The words say what is wrong.
// Written out whole, so Tailwind finds them.
const inks: Record<NeedTone, string> = {
  danger: "text-chip-danger-fg",
  warning: "text-chip-warning-fg",
  neutral: "text-fg-muted",
};

interface NeedsAttentionProps {
  found: readonly Need[];
  /** What was checked and is fine, in words; null where nothing was. */
  fine: string | null;
  /** Some read is still on its way and nothing has been found yet. */
  reading: boolean;
  /** What could not be read, as a sentence's object: "the printers". */
  unread: readonly string[];
  onRetry: () => void;
  className?: string | undefined;
}

export function NeedsAttention({ found, fine, reading, unread, onRetry, className }: NeedsAttentionProps) {
  // A row for "3 more" stands for three.
  const count = found.reduce((sum, n) => sum + (n.count ?? 1), 0);
  const title = (
    <>
      Needs attention
      {count > 0 && <span className="ml-2 text-fg-muted">{count}</span>}
    </>
  );
  return (
    <Panel title={title} className={className}>
      <div className="flex h-full flex-col">
        {found.length > 0 ? (
          <ul>
            {found.map((n) => (
              <li key={n.key} className="border-b border-line-soft last:border-b-0">
                <NeedRow need={n} />
              </li>
            ))}
          </ul>
        ) : reading ? (
          <p className="py-3 text-sm text-fg-muted">Reading what needs attention</p>
        ) : (
          <p className="py-3 text-base text-fg-2">{unread.length > 0 ? "Nothing found in what could be read." : "Nothing needs attention."}</p>
        )}
        <Foot found={found.length} fine={fine} unread={unread} onRetry={onRetry} />
      </div>
    </Panel>
  );
}

function NeedRow({ need: n }: { need: Need }) {
  const Icon = icons[n.kind];
  const body = (
    <>
      <Icon aria-hidden="true" size={20} className={cx("shrink-0", inks[n.tone])} />
      <span className="min-w-0 flex-1">
        <span className="block text-base font-semibold">{n.title}</span>
        <span className="block text-sm text-fg-2">{n.line}</span>
      </span>
    </>
  );
  // A table waiting is put right on the kitchen's board: nothing here to open.
  if (!n.href) return <div className="flex min-h-tap items-center gap-3 py-3">{body}</div>;
  return (
    <Link href={n.href} className={cx("-mx-2 flex min-h-tap items-center gap-3 rounded px-2 py-3 hover:bg-raised-high", focusButton)}>
      {body}
      <ChevronRightIcon aria-hidden="true" size={18} className="shrink-0 text-fg-muted" />
    </Link>
  );
}

/** Under the problems: what could not be read, or else what was checked and is fine. */
function Foot({ found, fine, unread, onRetry }: { found: number; fine: string | null; unread: readonly string[]; onRetry: () => void }) {
  if (unread.length > 0) {
    // Nothing is called fine while a part of it went unread.
    return (
      <div role="alert" className="mt-auto flex flex-wrap items-center gap-3 pt-4">
        <p className="text-sm text-fg-2">Could not read {namesText(unread)}.</p>
        <Button size="tap" onClick={onRetry}>
          Try again
        </Button>
      </div>
    );
  }
  if (!fine) return null;
  // What was checked and found well, never "everything else": what is not
  // checked, as orders still open from a closed shift, is not called fine (BO-39).
  const words = found > 0 ? `Checked and fine: ${fine}.` : `${fine.charAt(0).toUpperCase()}${fine.slice(1)}.`;
  return <p className="mt-auto pt-4 text-sm text-fg-2">{words}</p>;
}
