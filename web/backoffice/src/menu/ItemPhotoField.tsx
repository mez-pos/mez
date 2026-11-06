// An item's photo in its form (backoffice-menu.md, "Photos"): the one it
// has, a new one chosen and shrunk in the browser, or none, and where it
// shows: the till draws photos only while the venue's setting is on (Phase 19
// Task 18a1). Nothing is uploaded until the item is saved.

import { useEffect, useId, useState } from "react";
import { Link } from "wouter";
import { photoUrl } from "../../../shared/menu";
import { Button } from "../../../shared/ui";
import { focusButton } from "../../../shared/ui/focus";
import { chooseClass } from "../files/FileParts";
import { useGuardedLink } from "../shell/leave-guard";
import { shrinkPhoto } from "./photo";
import { photoWhere } from "./photo-words";

/** Where the till's "Show photos on the till" is changed: Settings, Venue, its card On the till. */
const tillSettings = "/settings/venue";

/** What Save does to the photo. */
export type PhotoChange = { kind: "keep" } | { kind: "new"; blob: Blob } | { kind: "remove" };

interface ItemPhotoFieldProps {
  /** The stored photo's name, or empty. */
  current: string;
  change: PhotoChange;
  onChange: (c: PhotoChange) => void;
  error: string | null;
  /** The venue's "Show photos on the till" (ADR-430). */
  tillPhotos: boolean;
  /** This person may change it (`settings.edit`), so the way to Settings is offered. */
  canChangeSettings: boolean;
}

export function ItemPhotoField({ current, change, onChange, error, tillPhotos, canChangeSettings }: ItemPhotoFieldProps) {
  const inputId = useId();
  // Leaving for Settings asks first while the item holds a draft (BO-2).
  const guarded = useGuardedLink();
  const where = photoWhere(tillPhotos, canChangeSettings);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const preview = usePreview(change.kind === "new" ? change.blob : null);
  const shown = change.kind === "new" ? preview : change.kind === "keep" && current ? photoUrl(current) : null;

  const choose = async (file: File | undefined) => {
    if (!file) return;
    setBusy(true);
    setProblem(null);
    try {
      onChange({ kind: "new", blob: await shrinkPhoto(file) });
    } catch (err) {
      setProblem(err instanceof Error ? err.message : "That photo cannot be used.");
    } finally {
      setBusy(false);
    }
  };
  const shownProblem = problem ?? error;

  return (
    <div className="flex flex-col gap-1.5">
      <p className="text-base font-semibold">Photo</p>
      <div className="flex flex-wrap items-center gap-4">
        <div className="flex size-24 shrink-0 items-center justify-center overflow-hidden rounded border border-line bg-sunken">
          {shown ? <img src={shown} alt="" className="size-full object-cover" /> : <span className="text-sm text-fg-muted">None</span>}
        </div>
        <div className="flex flex-wrap gap-tap-gap">
          <label htmlFor={inputId} className={chooseClass}>
            {busy ? "Preparing" : shown ? "Choose another" : "Choose a photo"}
            <input
              id={inputId}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              className="sr-only"
              disabled={busy}
              onChange={(e) => {
                void choose(e.target.files?.[0]);
                e.target.value = "";
              }}
            />
          </label>
          {shown && (
            <Button variant="ghost" onClick={() => onChange(current ? { kind: "remove" } : { kind: "keep" })}>
              Remove
            </Button>
          )}
        </div>
      </div>
      <p className="text-sm text-fg-2">
        {where.line}
        {where.settings && (
          <>
            {" "}
            <Link href={tillSettings} onClick={(e) => guarded(e, tillSettings)} className={`font-semibold text-accent-text underline ${focusButton}`}>
              Go to the till&apos;s settings
            </Link>
          </>
        )}
      </p>
      <p className="text-sm text-fg-muted">It is made smaller here before it is sent.</p>
      {shownProblem && (
        <p role="alert" className="text-sm text-danger">
          {shownProblem}
        </p>
      )}
    </div>
  );
}

/** An object URL for a chosen photo, freed when it changes or the form closes. */
function usePreview(blob: Blob | null): string | null {
  const [url, setUrl] = useState<string | null>(null);
  useEffect(() => {
    if (!blob) {
      setUrl(null);
      return;
    }
    const next = URL.createObjectURL(blob);
    setUrl(next);
    return () => URL.revokeObjectURL(next);
  }, [blob]);
  return url;
}
