// The wizard's three steps (setup-wizard.md). Each draws its fields from the
// answers and reports a change; none of them holds anything or asks the server.

import { useId } from "react";
import { KEEP_GSTIN_HINT, KEEP_GSTIN_LABEL } from "../../gstin";
import { weakPinAsTyped } from "../../pin-rule";
import { Checkbox } from "../../ui/Checkbox";
import { maxAddressLineChars, maxAddressLines } from "../../venue-contact";
import { CardChoice, SelectField, TextAreaField, TextField } from "./fields";
import {
  currencies,
  maxOwnerPin,
  minOwnerPin,
  months,
  offersKeepGSTIN,
  prefixLimit,
  pricingWords,
  profileOrder,
  profiles,
  starterClassWords,
  underGST,
  type Answers,
  type Pricing,
  type Problems,
  type TaxProfile,
} from "./setup-logic";

export interface StepProps {
  answers: Answers;
  problems: Problems;
  /** Sets one answer, as typed by the owner. */
  onChange: <K extends keyof Answers>(key: K, value: Answers[K]) => void;
}

export function VenueStep({ answers, problems, onChange, zones }: StepProps & { zones: readonly { value: string; label: string }[] }) {
  // A currency the list does not have is still shown, so it is never silently changed.
  const offered = currencies.some((c) => c.code === answers.currency) ? currencies : [{ code: answers.currency, name: answers.currency }, ...currencies];
  return (
    <div className="grid gap-5 md:grid-cols-2">
      <div className="md:col-span-2">
        <TextField
          label="Venue name"
          value={answers.name}
          onChange={(v) => onChange("name", v)}
          error={problems.name}
          hint="As staff and guests see it, and as it prints on a receipt."
          maxLength={60}
          autoFocus
        />
      </div>
      <div className="md:col-span-2">
        <TextField
          label="Name on invoices"
          optional
          value={answers.legalName}
          onChange={(v) => onChange("legalName", v)}
          error={problems.legal_name}
          hint="The registered name, if it differs from the venue's."
          maxLength={120}
        />
      </div>
      {/* Printed on every bill and invoice (ADR-601); each optional, as on the Venue card (ADR-602). */}
      <div className="md:col-span-2">
        <TextAreaField
          label="Address"
          optional
          value={answers.address}
          onChange={(v) => onChange("address", v)}
          error={problems.address}
          hint={`Printed under the venue's name on every bill, as a tax invoice must show it. Up to ${maxAddressLines} lines of ${maxAddressLineChars} characters.`}
          rows={maxAddressLines}
          autoComplete="street-address"
        />
      </div>
      <TextField
        label="Phone"
        optional
        type="tel"
        value={answers.phone}
        onChange={(v) => onChange("phone", v)}
        error={problems.phone}
        hint="One number, as a guest would dial it."
        autoComplete="tel"
      />
      <TextField
        label="Email"
        optional
        type="email"
        value={answers.email}
        onChange={(v) => onChange("email", v)}
        error={problems.email}
        hint="Printed under the phone."
        autoComplete="email"
      />
      {/* Said here, as nothing else on the page is: the one answer Settings cannot change (SET-11). */}
      <SelectField
        label="Currency"
        value={answers.currency}
        onChange={(v) => onChange("currency", v)}
        error={problems.currency}
        hint="Every price and bill is in it. It cannot be changed afterwards."
        options={offered.map((c) => ({ value: c.code, label: c.code === c.name ? c.code : `${c.code} · ${c.name}` }))}
      />
      {/* The whole width: a zone in words, "Kolkata · India Standard Time (GMT+5:30)", was cut in half of it at 800 (SET-24). */}
      <div className="md:col-span-2">
        {zones.length > 0 ? (
          // Chosen from a list in words, this computer's own first chosen; never
          // an IANA name to type (SET-8).
          <SelectField
            label="Time zone"
            value={answers.timezone}
            onChange={(v) => onChange("timezone", v)}
            error={problems.timezone}
            hint="The venue's own. The day's sales and every invoice's time follow it."
            options={zones}
          />
        ) : (
          // A browser that cannot list the zones: the name is typed.
          <TextField
            label="Time zone"
            value={answers.timezone}
            onChange={(v) => onChange("timezone", v)}
            error={problems.timezone}
            hint="The venue's own, such as Asia/Kolkata. The day's sales and every invoice's time follow it."
            placeholder="Asia/Kolkata"
          />
        )}
      </div>
      <div className="md:col-span-2">
        <TextField
          label="What this till is called"
          value={answers.deviceName}
          onChange={(v) => onChange("deviceName", v)}
          error={problems.device_name}
          hint="This computer's name on reports and in the list of devices."
          maxLength={40}
        />
      </div>
    </div>
  );
}

export function TaxesStep({ answers, problems, onChange, onProfile }: StepProps & { onProfile: (profile: TaxProfile) => void }) {
  const facts = profiles[answers.taxProfile];
  const limit = prefixLimit(answers.taxProfile, answers.fyStartMonth);
  // A coffee says what each means, where the tax and the currency go together (S2).
  const words = pricingWords(answers.taxProfile, answers.currency);
  const pricingOptions: readonly { value: Pricing; label: string; blurb: string }[] = [
    { value: "inclusive", label: "Prices include tax", blurb: words.inclusive },
    { value: "exclusive", label: "Tax is added", blurb: words.exclusive },
  ];
  return (
    <div className="grid gap-5 md:grid-cols-2">
      <div className="md:col-span-2">
        <CardChoice
          label="Tax"
          value={answers.taxProfile}
          onChange={onProfile}
          options={profileOrder.map((p) => ({ value: p, label: profiles[p].label, blurb: profiles[p].blurb }))}
        />
      </div>
      {facts.registration && (
        <div className="md:col-span-2">
          <TextField
            label={facts.registration.label}
            value={answers.taxRegistration}
            // A number kept is that number: an edit asks again (ADR-603).
            onChange={(v) => {
              onChange("taxRegistration", v);
              onChange("keepGSTIN", false);
            }}
            error={problems.tax_registration}
            hint={facts.registration.hint}
            className="uppercase"
            maxLength={40}
          />
        </div>
      )}
      {offersKeepGSTIN(answers) && (
        <div className="md:col-span-2">
          <KeepGSTIN checked={answers.keepGSTIN} onChange={(keep) => onChange("keepGSTIN", keep)} />
        </div>
      )}
      {facts.pricingChoice && (
        <div className="md:col-span-2">
          <CardChoice label="Menu prices" value={answers.pricing} onChange={(v) => onChange("pricing", v)} options={pricingOptions} min="16rem" />
        </div>
      )}
      {/* The class the server makes for this profile, named by it (ES-1, ADR-602). */}
      <p className="text-sm text-fg-2 md:col-span-2" data-testid="starter-class">
        {starterClassWords(answers.taxProfile)}
      </p>
      <SelectField
        label="Financial year starts in"
        value={String(answers.fyStartMonth)}
        onChange={(v) => onChange("fyStartMonth", Number(v))}
        error={problems.fy_start_month}
        hint="Invoice numbers start again at 1 on the first of this month. It is fixed once the first invoice is out."
        options={months.map((name, i) => ({ value: String(i + 1), label: name }))}
      />
      {/* Shown in capitals and kept in them (SET-15), and as long as the profile's numbers allow: under GST, 3, or 6 for a January year. */}
      <TextField
        label="Invoice prefix"
        value={answers.invoicePrefix}
        onChange={(v) => onChange("invoicePrefix", v.toUpperCase())}
        error={problems.invoice_prefix}
        hint={`What every invoice number begins with, up to ${limit} characters${underGST(answers.taxProfile) ? " under GST" : ""}. The rest of the pattern is in Settings.`}
        className="uppercase"
        autoCapitalize="characters"
        maxLength={8}
      />
    </div>
  );
}

/** The box that keeps a GSTIN its check digit refuses (ES-2, ADR-603): the whole row is the target, 48px. */
function KeepGSTIN({ checked, onChange }: { checked: boolean; onChange: (keep: boolean) => void }) {
  const id = useId();
  return (
    <div data-field={KEEP_GSTIN_LABEL} className="flex flex-col">
      <label htmlFor={id} className="flex min-h-tap cursor-pointer items-center gap-3 text-base">
        <Checkbox id={id} checked={checked} onChange={(e) => onChange(e.target.checked)} />
        {KEEP_GSTIN_LABEL}
      </label>
      <p className="ml-8 text-sm text-fg-3">{KEEP_GSTIN_HINT}</p>
    </div>
  );
}

export function YouStep({ answers, problems, onChange }: StepProps) {
  const digits = (v: string) => v.replace(/\D/g, "").slice(0, maxOwnerPin);
  return (
    <div className="grid gap-5 md:grid-cols-2">
      <div className="md:col-span-2">
        <TextField
          label="Your name"
          value={answers.ownerName}
          onChange={(v) => onChange("ownerName", v)}
          error={problems.owner_name}
          hint="You are the owner: you can do everything, and you add everyone else in the back office."
          maxLength={60}
          autoFocus
        />
      </div>
      <TextField
        label="Your PIN"
        type="password"
        inputMode="numeric"
        autoComplete="new-password"
        value={answers.pin}
        onChange={(v) => onChange("pin", digits(v))}
        // A PIN anyone would try is said as it is typed (EB-10): Next can never take it.
        error={problems.owner_pin ?? weakPinAsTyped(answers.pin, minOwnerPin) ?? undefined}
        hint={`${minOwnerPin} to ${maxOwnerPin} digits. You sign in with it at every till.`}
        className="tracking-widest"
      />
      <TextField
        label="Your PIN again"
        type="password"
        inputMode="numeric"
        autoComplete="new-password"
        value={answers.pinAgain}
        onChange={(v) => onChange("pinAgain", digits(v))}
        error={problems.pin_again}
        className="tracking-widest"
      />
    </div>
  );
}
