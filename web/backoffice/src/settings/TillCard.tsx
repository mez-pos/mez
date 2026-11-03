// How the till draws the menu (backoffice-settings.md, "On the till";
// ADR-430): whether a dish's photo is a band on its tile. Off by default, so
// a tile is the dish's name and price and the whole menu fits the screen.

import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import { Switch } from "../../../shared/ui";
import { problemWith } from "./problem";
import { SectionCard } from "./SectionCard";
import { photosWords, tillChanged, tillFormFrom, toTillInput } from "./till-logic";
import { useSectionDraft } from "./use-section-draft";

export interface TillCardProps {
  till: TillSettingsResponse;
  /** Saves, and resolves with the settings as the server now holds them. */
  onSave: (input: TillSettingsRequest) => Promise<TillSettingsResponse>;
  onDirty: (dirty: boolean) => void;
}

// Saved from away too: it changes how the tiles look and nothing else, as the receipt's words do.
export function TillCard({ till, onSave, onDirty }: TillCardProps) {
  const d = useSectionDraft({
    saved: tillFormFrom(till),
    changed: tillChanged,
    check: () => null,
    send: (f) => onSave(toTillInput(f)).then(tillFormFrom),
    problemOf: (err) => problemWith(err, []),
    onDirty,
  });
  const { form, busy } = d;

  return (
    <SectionCard
      title="On the till"
      saves="the till's settings"
      description="How the till shows the menu to whoever is taking the order. Every till shows a change as soon as it is saved."
      dirty={d.dirty}
      busy={busy}
      saved={d.done}
      error={d.footerError}
      onSave={d.save}
      onDiscard={d.discard}
    >
      <div className="flex flex-col gap-2">
        <Switch label="Show photos on the till" layout="row" on={form.photos} disabled={busy} onChange={(on) => d.update({ photos: on })} />
        <p className="text-base text-fg-2">{photosWords(form.photos)}</p>
      </div>
    </SectionCard>
  );
}
