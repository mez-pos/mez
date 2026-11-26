// Where the venue's backup goes: nowhere, a folder, or a bucket
// (backoffice-settings.md, "Backup"; ADR-276). Saving tries the place
// first, so a save here can take twenty seconds and says so.

import { useRef, useState } from "react";
import type { BackupRequest, BackupResponse } from "../../../shared/api-types";
import { onOwnDisk, ownDiskWarning } from "../../../shared/screens/setup/backup-logic";
import { Button } from "../../../shared/ui";
import { Choice, Field, inputClass } from "../FormFields";
import {
  BACKUP_KINDS,
  backupChanged,
  backupFormFrom,
  backupProblem,
  backupProblemOf,
  missingFolderOf,
  secretKept,
  toBackupInput,
  type BackupForm,
} from "./backup-logic";
import { useBackupPlaces } from "./use-backup";
import { useAway } from "../../../shared/use-realtime";
import { SectionCard } from "./SectionCard";
import { useSectionDraft } from "./use-section-draft";

export interface BackupCardProps {
  backup: BackupResponse;
  /** Saves, and resolves with the backup as the server now holds it. */
  onSave: (input: BackupRequest) => Promise<BackupResponse>;
  onDirty: (dirty: boolean) => void;
}

// Written exactly as typed: no capital, no correction, no fill.
const verbatimField = inputClass;
// What a path, a name or a key must not have done to it by a keyboard.
const verbatim = { autoComplete: "off", autoCapitalize: "none", autoCorrect: "off", spellCheck: false } as const;

export function BackupCard({ backup, onSave, onDirty }: BackupCardProps) {
  const away = useAway();
  const saved = backupFormFrom(backup);
  const secretSet = backup.s3.secret_set;
  const places = useBackupPlaces();
  // The folder a save was refused for as not there, and the one the owner then said to make (ADR-661).
  // A ref for the second: Make it and save sets it and saves in one tap, before a render.
  const [missing, setMissing] = useState<string | null>(null);
  const make = useRef<string | null>(null);
  const d = useSectionDraft({
    saved,
    changed: backupChanged,
    check: (f) => backupProblem(f, saved, secretSet),
    send: (f) => {
      // One save only: a Make that failed is no leave to make the folder on a later save without asking.
      const made = make.current;
      make.current = null;
      return onSave(toBackupInput(f, made)).then(
        (now) => {
          // Saved: nothing is left to ask.
          setMissing(null);
          return backupFormFrom(now);
        },
        (err: unknown) => {
          setMissing(missingFolderOf(err, f.folder));
          throw err;
        },
      );
    },
    problemOf: backupProblemOf,
    onDirty,
  });
  const { form, busy } = d;
  const set = (patch: Partial<BackupForm>) => d.update((f) => ({ ...f, ...patch }));
  const kept = secretKept(form, saved, secretSet);
  const ownDisk = form.kind === "folder" && form.folder.trim() !== "" ? onOwnDisk(form.folder, places) : null;
  const asking = form.kind === "folder" && missing !== null && missing === form.folder.trim();
  const makeAndSave = () => {
    make.current = form.folder.trim();
    d.save();
  };

  return (
    <SectionCard
      readOnly={away}
      title="Where the backup goes"
      saves="backup"
      description="Saving tries the place first: mez writes a small note there, and keeps the setting only if it could."
      dirty={d.dirty}
      busy={busy}
      saved={d.done}
      error={d.footerError}
      onSave={d.save}
      onDiscard={() => {
        // Discarded: the question was about a folder no longer on screen.
        setMissing(null);
        make.current = null;
        d.discard();
      }}
    >
      <Choice label="Back up to" value={form.kind} options={BACKUP_KINDS} onChange={(kind) => set({ kind })} error={d.on("kind")} />

      {form.kind === "" && saved.kind !== "" && (
        <div className="rounded border border-chip-warning-border bg-chip-warning-bg p-4 text-chip-warning-fg">
          <p className="text-base font-semibold">Saving this stops the backup.</p>
          <p className="mt-1 text-base">What is already at the destination stays there. The venue's only up-to-date copy will be this computer's disk.</p>
        </div>
      )}

      {form.kind === "folder" && (
        <Field
          label="Folder"
          hint="Written in full, like D:\mez-backup or \\nas\backups\cafe. On another disk, a USB drive or a network share: a folder on this computer's own disk is lost with it."
          error={d.on("folder")}
        >
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={verbatimField}
              value={form.folder}
              disabled={busy}
              {...verbatim}
              onChange={(e) => set({ folder: e.target.value })}
            />
          )}
        </Field>
      )}

      {/* Warned, and still tried: it is the owner's choice (ADR-557, ADR-661). */}
      {ownDisk && !asking && (
        <p role="status" className="rounded border border-chip-warning-border bg-chip-warning-bg p-4 text-base text-chip-warning-fg">
          {ownDiskWarning(ownDisk)}
        </p>
      )}

      {/* A folder that is not there is as often a name mistyped, or a stick not in, as one to make (ADR-661). */}
      {asking && (
        <div aria-live="polite" className="flex flex-col gap-3 rounded border border-chip-warning-border bg-chip-warning-bg p-4 text-chip-warning-fg">
          <p className="text-base">
            <span className="font-semibold break-all">{missing}</span> is not there. If the name is right and its drive is in, mez can make it.
          </p>
          <Button className="self-start" disabled={busy || away} onClick={makeAndSave}>
            Make the folder and save
          </Button>
        </div>
      )}

      {form.kind === "s3" && (
        <>
          <p className="text-base text-fg-2">Amazon S3, Cloudflare R2, or any other service that speaks S3.</p>
          <Field label="Bucket" hint="The bucket's name." error={d.on("bucket")}>
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={verbatimField}
                value={form.bucket}
                disabled={busy}
                {...verbatim}
                onChange={(e) => set({ bucket: e.target.value })}
              />
            )}
          </Field>
          <Field label="Folder in the bucket" hint="Leave empty to use mez." error={d.on("path")}>
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={verbatimField}
                value={form.path}
                placeholder="mez"
                disabled={busy}
                {...verbatim}
                onChange={(e) => set({ path: e.target.value })}
              />
            )}
          </Field>
          <Field
            label="Endpoint"
            hint="For Cloudflare R2 and other services, their address, like https://account.r2.cloudflarestorage.com. Leave empty for Amazon S3."
            error={d.on("endpoint")}
          >
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={verbatimField}
                value={form.endpoint}
                disabled={busy}
                inputMode="url"
                {...verbatim}
                onChange={(e) => set({ endpoint: e.target.value })}
              />
            )}
          </Field>
          <Field label="Region" hint="Amazon S3 needs it, like ap-south-1. Others can leave it empty." error={d.on("region")}>
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={verbatimField}
                value={form.region}
                disabled={busy}
                {...verbatim}
                onChange={(e) => set({ region: e.target.value })}
              />
            )}
          </Field>
          <Field label="Access key ID" error={d.on("access_key_id")}>
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={verbatimField}
                value={form.accessKeyId}
                disabled={busy}
                {...verbatim}
                onChange={(e) => set({ accessKeyId: e.target.value })}
              />
            )}
          </Field>
          <Field
            label="Secret access key"
            hint={
              kept
                ? "One is saved, and is not shown here or anywhere. Leave this empty to keep it."
                : "It is sent to mez once and not shown again, here or anywhere."
            }
            error={d.on("secret_access_key")}
          >
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                type="password"
                className={verbatimField}
                value={form.secret}
                placeholder={kept ? "Saved. Leave empty to keep it." : undefined}
                disabled={busy}
                // Not a sign-in: a password manager should neither fill it nor offer to keep it.
                autoComplete="new-password"
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                onChange={(e) => set({ secret: e.target.value })}
              />
            )}
          </Field>
        </>
      )}

      {busy && (
        <p role="status" className="text-base text-fg-2">
          Trying the destination. This can take up to twenty seconds.
        </p>
      )}
    </SectionCard>
  );
}
