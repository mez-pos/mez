// The venue's own details: its name, its legal name, where it is and how it
// is reached (printed on every bill), its FSSAI licence number (a venue in
// rupees), its timezone, and the currency it trades in, which is shown and
// never edited (backoffice-settings.md).

import { useMemo } from "react";
import type { SettingsVenueResponse, VenueDetailsRequest } from "../../../shared/api-types";
import { Field, inputClass } from "../FormFields";
import { maxAddressLineChars, maxAddressLines } from "../../../shared/venue-contact";
import { SectionCard } from "./SectionCard";
import { asksFSSAI, problemOf, timezoneNames, toVenueInput, venueChanged, venueFormFrom, venueProblem } from "./settings-logic";
import { useSectionDraft } from "./use-section-draft";

export interface VenueSectionProps {
  venue: SettingsVenueResponse;
  /** Saves, and resolves with the venue as the server now holds it. */
  onSave: (input: VenueDetailsRequest) => Promise<SettingsVenueResponse>;
  /** Told whenever the draft starts or stops differing from what is saved. */
  onDirty: (dirty: boolean) => void;
}

const zoneListId = "venue-timezones";

export function VenueSection({ venue, onSave, onDirty }: VenueSectionProps) {
  const d = useSectionDraft({
    saved: venueFormFrom(venue),
    changed: venueChanged,
    check: venueProblem,
    send: (form) => onSave(toVenueInput(form)).then(venueFormFrom),
    problemOf,
    onDirty,
  });
  const zones = useMemo(() => timezoneNames(), []);
  const { form, busy } = d;

  return (
    <SectionCard
      title="Venue"
      saves="venue details"
      description="Who the venue is, as it appears on the lock screen and on invoices."
      dirty={d.dirty}
      busy={busy}
      saved={d.done}
      error={d.footerError}
      onSave={d.save}
      onDiscard={d.discard}
      columns={2}
    >
      <Field label="Venue name" hint="Shown on the lock screen and on receipts." error={d.on("name")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={inputClass}
            value={form.name}
            disabled={busy}
            autoComplete="off"
            onChange={(e) => d.update((f) => ({ ...f, name: e.target.value }))}
          />
        )}
      </Field>
      <Field label="Legal name" hint="Printed on invoices. Leave empty to use the venue's name." error={d.on("legal_name")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={inputClass}
            value={form.legalName}
            disabled={busy}
            autoComplete="off"
            onChange={(e) => d.update((f) => ({ ...f, legalName: e.target.value }))}
          />
        )}
      </Field>
      <Field
        label="Address"
        hint={`Printed under the venue's name on every bill and invoice, as a tax invoice must show it. Up to ${maxAddressLines} lines of ${maxAddressLineChars} characters.`}
        error={d.on("address")}
      >
        {(id, aria) => (
          <textarea
            id={id}
            {...aria}
            className={`${inputClass} min-h-28 py-3 field-sizing-content`}
            rows={maxAddressLines}
            value={form.address}
            disabled={busy}
            autoComplete="street-address"
            onChange={(e) => d.update((f) => ({ ...f, address: e.target.value }))}
          />
        )}
      </Field>
      <div className="flex min-w-0 flex-col gap-4">
        <Field label="Phone" hint="Printed under the address. One number, as a guest would dial it." error={d.on("phone")}>
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={inputClass}
              type="tel"
              value={form.phone}
              disabled={busy}
              autoComplete="tel"
              onChange={(e) => d.update((f) => ({ ...f, phone: e.target.value }))}
            />
          )}
        </Field>
        <Field label="Email" hint="Printed under the phone. Leave empty for none." error={d.on("email")}>
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={inputClass}
              type="email"
              value={form.email}
              disabled={busy}
              autoComplete="email"
              spellCheck={false}
              onChange={(e) => d.update((f) => ({ ...f, email: e.target.value }))}
            />
          )}
        </Field>
      </div>
      {asksFSSAI(venue) && (
        <Field
          label="FSSAI licence number"
          hint="Printed on every bill and invoice, as the law asks of a food business. 14 digits, from the licence."
          error={d.on("fssai")}
        >
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={inputClass}
              value={form.fssai}
              disabled={busy}
              autoComplete="off"
              inputMode="numeric"
              spellCheck={false}
              onChange={(e) => d.update((f) => ({ ...f, fssai: e.target.value }))}
            />
          )}
        </Field>
      )}
      <Field label="Timezone" hint="Like Asia/Kolkata. Decides where a day starts and what time a receipt shows." error={d.on("timezone")}>
        {(id, aria) => (
          <>
            <input
              id={id}
              {...aria}
              className={inputClass}
              list={zoneListId}
              value={form.timezone}
              disabled={busy}
              autoComplete="off"
              spellCheck={false}
              onChange={(e) => d.update((f) => ({ ...f, timezone: e.target.value }))}
            />
            <datalist id={zoneListId}>
              {zones.map((z) => (
                <option key={z} value={z} />
              ))}
            </datalist>
          </>
        )}
      </Field>
      <div className="flex flex-col gap-1.5">
        <p className="text-base font-semibold">Currency</p>
        <p className="text-lg font-semibold" data-testid="venue-currency">
          {venue.currency}
        </p>
        <p className="text-sm text-fg-muted">Cannot be changed: every amount recorded would change what it means.</p>
      </div>
    </SectionCard>
  );
}
