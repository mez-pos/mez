// The profiles to tap on the sign-in screen (T02): a card for each person with
// their initials, their name and their role under it, in two rows, as many to
// a page as the rows hold, and More and Back for the rest. Nobody has a
// photograph, so the initials are the avatar.

import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";
import type { StaffResponse } from "../../api-types";
import { initials, roleText } from "../../auth/format";
import { cx } from "../../ui/cx";
import { focusButton, selectedRing } from "../../ui/focus";
import { pageOf, profilesPerPage, tilePage } from "./login-logic";
import { useSlotsAcross } from "./use-slots-across";
import { stroke } from "../../ui/stroke";

interface ProfileTilesProps {
  people: readonly StaffResponse[];
  selectedId: string | null;
  page: number;
  onChoose: (member: StaffResponse) => void;
  onPage: (page: number) => void;
}

// One width for every card, Back and More included, so a row is counted in
// whole cards (use-slots-across.ts). Under 640px two share the row, each half
// of it: at 160px a 390 phone held one, half the row empty (BO-35).
const card = cx(
  "flex h-full w-40 flex-col items-start rounded-card border border-line bg-raised p-4 text-left hover:bg-raised-high short:p-3 max-sm:w-full 2xl:w-48",
  focusButton,
);
const avatar = "flex size-12 shrink-0 items-center justify-center rounded-round text-lg font-semibold short:size-10";

export function ProfileTiles({ people, selectedId, page, onChoose, onPage }: ProfileTilesProps) {
  const [row, across] = useSlotsAcross<HTMLUListElement>();
  const size = profilesPerPage(across, people.length);
  const view = tilePage(people, page, size);

  // A row that changed width pages differently: whoever is chosen, or else
  // whoever led the page, stays in view. Not before the row is measured
  // (`across` 0): the size until then is a guess, and paging from it moved
  // the page on every mount.
  const shownSize = useRef<number | null>(null);
  useEffect(() => {
    if (across === 0) return;
    const before = shownSize.current;
    shownSize.current = size;
    if (before === null || before === size) return;
    onPage(selectedId !== null ? pageOf(people, selectedId, size) : Math.floor((view.page * before) / size));
  }, [across, size, people, selectedId, view.page, onPage]);

  return (
    <ul ref={row} className="mt-6 flex flex-wrap gap-3 short:mt-4 max-sm:grid max-sm:grid-cols-2 2xl:gap-4">
      {view.shown.map((member) => {
        const chosen = member.id === selectedId;
        return (
          <li key={member.id}>
            {/* Chosen: an ink ring inside its edge, and its initials filled in ink (tokens.md, Focus and selection). */}
            <button type="button" aria-pressed={chosen} onClick={() => onChoose(member)} className={cx(card, chosen && selectedRing)}>
              <span aria-hidden="true" className={cx(avatar, chosen ? "bg-accent text-accent-fg" : "bg-sunken text-fg")}>
                {initials(member.name)}
              </span>
              <span className="mt-3 block max-w-full truncate text-base font-semibold short:mt-2">{member.name}</span>
              <span className="block max-w-full truncate text-sm text-fg-3">{roleText(member.role)}</span>
            </button>
          </li>
        );
      })}
      {view.prev !== null && (
        // Back a page, for a team of more than two pages: More alone went
        // round the whole way to reach the page before.
        <li>
          <PageCard word="Back" to={(view.prev ?? 0) + 1} of={view.pages} onClick={() => onPage(view.prev ?? 0)}>
            <ChevronLeftIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} />
          </PageCard>
        </li>
      )}
      {view.hasMore && (
        <li>
          <PageCard word="More" to={view.next + 1} of={view.pages} onClick={() => onPage(view.next)}>
            <ChevronRightIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} />
          </PageCard>
        </li>
      )}
    </ul>
  );
}

/**
 * More or Back, a card like the people beside it: the page it goes to is its
 * second line, so it is as tall as theirs alone in a row, and its name for a
 * screen reader is what is seen ("More profiles, Page 2 of 3").
 */
function PageCard({ word, to, of, onClick, children }: { word: string; to: number; of: number; onClick: () => void; children: ReactNode }) {
  return (
    <button type="button" onClick={onClick} className={card}>
      <span aria-hidden="true" className={cx(avatar, "bg-sunken text-fg")}>
        {children}
      </span>
      <span className="mt-3 text-base font-semibold short:mt-2">
        {word}
        <span className="sr-only"> profiles,</span>
      </span>
      <span className="text-sm text-fg-3">
        Page {to} of {of}
      </span>
    </button>
  );
}
