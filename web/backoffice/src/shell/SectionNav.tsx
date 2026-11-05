// The back office's sidebar (Phase 19 Task 17a, B1): 224px, an icon and a
// name on every entry, the current one filled in ink, the entries in their
// groups, each under its label. The `g` chords are behind one "?" at its
// foot: shown on every row, they were eleven faint labels nobody reads
// twice. Under them, for whoever may change it, how the backup stands.
// Beside Inventory and Printers, how many are wrong there (Task 17c1).
//
// Its width is the frame's own, not `w-side` (TECH-17): an entry is a fixed
// run of icon, name and, while the keys are shown, its chord ("Sales reports
// g s" needs about 200px), and w-side is 184 to 191px from 1024 to 1366
// wide, where it would cut it. The screens beside it take the token widths.
//
// Under 768px there is no room for a sidebar beside a screen, and laid across
// the top it took half of a phone. There it is a drawer: closed until the
// bar's menu button opens it, over the screen, from the left, and closed
// again by choosing a section, by the scrim, or by Escape (ADR-311).

import { useEffect, useRef } from "react";
import {
  ArmchairIcon,
  ChartColumnIcon,
  ClipboardListIcon,
  HouseIcon,
  MonitorSmartphoneIcon,
  PackageIcon,
  PrinterIcon,
  ReceiptTextIcon,
  SettingsIcon,
  UsersIcon,
  UtensilsIcon,
  type LucideIcon,
} from "lucide-react";
import { Link } from "wouter";
import type { Permission } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { CloseIcon } from "../../../shared/ui/icons";
import { usePrinterList } from "../dashboard/use-dashboard";
import { useStockItems } from "../stock/use-stock";
import { BackupNote } from "./BackupNote";
import { useGuardedLink } from "./leave-guard";
import { visibleNav, type Section, type SectionId } from "./nav-logic";
import { sectionCounts, type SectionCount } from "./section-counts";

// A Record over the ids, so a section added to NAV fails the build until it has an icon.
const icons: Record<SectionId, LucideIcon> = {
  dashboard: HouseIcon,
  menu: UtensilsIcon,
  stock: PackageIcon,
  people: UsersIcon,
  zreports: ReceiptTextIcon,
  audit: ClipboardListIcon,
  sales: ChartColumnIcon,
  floor: ArmchairIcon,
  printers: PrinterIcon,
  settings: SettingsIcon,
  devices: MonitorSmartphoneIcon,
};

/** The id the bar's menu button names as what it opens. */
export const sectionNavId = "section-nav";

interface SectionNavProps {
  current: Section | null;
  held: readonly Permission[];
  /** Under 768px: whether the drawer is open. From 768px it is always there. */
  open: boolean;
  onClose: () => void;
  /** Whether each entry shows its key chord: the "?" at the foot, or the ? key. */
  keysShown: boolean;
  onToggleKeys: () => void;
}

export function SectionNav({ current, held, open, onClose, keysShown, onToggleKeys }: SectionNavProps) {
  const groups = visibleNav(held);
  // The reads Inventory and Printers make, each for whoever may open that section.
  const stock = useStockItems(held.includes("stock.manage"));
  const printers = usePrinterList(held.includes("settings.edit"));
  const counts = sectionCounts(stock.data?.items, printers.data);
  const closeRef = useRef<HTMLButtonElement>(null);
  // Opened under 768px, the drawer takes focus, so a keyboard is in it, not behind it.
  useEffect(() => {
    if (open) closeRef.current?.focus();
  }, [open]);
  return (
    <>
      {/* The scrim: what is behind the drawer, and a tap on it closes. Never at 768px or over. */}
      {open && <button type="button" aria-label="Close the menu" tabIndex={-1} onClick={onClose} className="fixed inset-0 z-30 bg-(--scrim) md:hidden" />}
      <nav
        id={sectionNavId}
        aria-label="Sections"
        className={cx(
          "shrink-0 flex-col bg-chrome px-3 py-4 xl:px-3.5",
          // A drawer under 768px: over the screen, the height of the page.
          "fixed inset-y-0 left-0 z-40 w-72 max-w-[85vw] overflow-y-auto border-r border-line shadow-modal",
          open ? "flex" : "hidden",
          // A sidebar from there: in the page, always.
          "md:static md:z-auto md:flex md:w-56 md:max-w-none md:shadow-none md:scrollbar-thin",
        )}
      >
        {/* The drawer's own way out, and where focus lands when it opens (BO-18). Not at 768px or over. */}
        <button
          ref={closeRef}
          type="button"
          aria-label="Close the menu"
          onClick={onClose}
          className="mb-2 flex size-12 shrink-0 items-center justify-center self-end rounded outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2 md:hidden"
        >
          <CloseIcon />
        </button>
        {groups.map((g) => (
          <div key={g.label ?? "top"} className="mb-1 last:mb-0">
            {g.label && <h2 className="px-4 pb-1 pt-1.5 text-meta font-bold uppercase text-fg-faint">{g.label}</h2>}
            <ul className="flex flex-col gap-0.5">
              {g.sections.map((s) => (
                <li key={s.id}>
                  <NavEntry section={s} active={current?.id === s.id} keysShown={keysShown} count={counts[s.id]} onPick={onClose} />
                </li>
              ))}
            </ul>
          </div>
        ))}
        {/* One row at the foot, so a 768-tall laptop keeps every entry and the
            backup in view: how the backup stands, on every screen, for whoever
            may change it (ADR-470), and the "?" beside it. */}
        <div className="mt-auto flex flex-col gap-2 pt-4">
          {keysShown && <p className="hidden px-1 text-sm leading-snug text-fg-2 md:block">Press g, then the letter beside a section.</p>}
          <div className="flex items-center gap-2">
            {held.includes("settings.edit") && <BackupNote onPick={onClose} className="min-w-0 flex-1" />}
            {/* The keys are a keyboard's: under 768px it is a phone, which has none. */}
            <button
              type="button"
              aria-label="Keys"
              aria-pressed={keysShown}
              title="Show the key beside each section (or press ?)"
              onClick={onToggleKeys}
              className={cx(
                "hidden size-10 shrink-0 items-center justify-center rounded-button border text-base font-semibold outline-offset-2 outline-focus focus-visible:outline-2 md:flex",
                keysShown ? "border-accent bg-accent text-accent-fg" : "border-line-strong bg-raised text-fg-2 hover:bg-raised-high",
              )}
            >
              ?
            </button>
          </div>
        </div>
      </nav>
    </>
  );
}

// 48px, and 44px on a screen 820px tall or less, where eleven entries and the
// foot must fit under the bar: the back office's mouse-and-keyboard floor is
// 40px (tokens.md, "Touch sizing").
const entry =
  "flex min-h-tap items-center gap-3 whitespace-nowrap rounded px-4 text-base outline-offset-2 outline-focus focus-visible:outline-2 short:min-h-11";

const chips = {
  danger: "bg-chip-danger-bg text-chip-danger-fg",
  warning: "bg-chip-warning-bg text-chip-warning-fg",
} as const;

interface NavEntryProps {
  section: Section;
  active: boolean;
  keysShown: boolean;
  /** How many are wrong in the section: "2 low" beside Inventory. */
  count?: SectionCount | undefined;
  onPick: () => void;
}

function NavEntry({ section: s, active, keysShown, count, onPick }: NavEntryProps) {
  const Icon = icons[s.id];
  // Asks first when the screen open holds a draft (ADR-387).
  const guarded = useGuardedLink();
  if (!s.built) {
    return (
      <span className={cx(entry, "text-fg-muted")}>
        <Icon aria-hidden="true" size={19} className="shrink-0" />
        {s.label}
        <span className="ml-auto text-meta font-semibold uppercase text-fg-faint">Soon</span>
      </span>
    );
  }
  return (
    <Link
      href={s.path}
      onClick={(e) => {
        onPick();
        guarded(e, s.path);
      }}
      aria-current={active ? "page" : undefined}
      className={cx(entry, active ? "bg-accent font-semibold text-accent-fg" : "text-fg hover:bg-raised-high")}
    >
      <Icon aria-hidden="true" size={19} className="shrink-0" />
      {s.label}
      <span className="ml-auto flex items-center gap-2">
        {count && (
          <>
            <span aria-hidden="true" className={cx("rounded-pill px-2 py-0.5 text-sm font-semibold leading-tight", chips[count.tone])}>
              {count.text}
            </span>
            <span className="sr-only">, {count.label}</span>
          </>
        )}
        {/* The chords are a keyboard's, shown on asking. Under 768px it is a phone, which has none. */}
        {keysShown && (
          <kbd
            aria-label={`Keys: g then ${s.key}`}
            title={`Press g, then ${s.key}, to open ${s.label}`}
            className={cx("hidden text-meta tabular-nums md:inline", !active && "text-fg-2")}
          >
            g {s.key}
          </kbd>
        )}
      </span>
    </Link>
  );
}
