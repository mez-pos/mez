# Back office: Settings

How the venue is set up: who it is, how it taxes and numbers its invoices,
when its day starts, how tips are shared and what a receipt says. Built in
phase 10 Task 6 (ADR-129 to ADR-138) and given D22's frame in the rebuild's
Task 16i (ADR-193). `web/backoffice/src/settings/`: `SettingsScreen.tsx`,
`SectionCard.tsx`, `VenueSection.tsx`, `TaxSection.tsx` (`TaxProfileCard`,
`TaxClassesCard`, `NumberingCard`), `ShiftsSection.tsx` (`RulesCard`,
`ReceiptCard`, `ReceiptPaper`), `BackupSection.tsx` (`BackupStatusCard`,
`BackupCard`, phase 12 Task 4e, ADR-277), `use-section-draft.ts`,
`settings-logic.ts`.
Section **Settings**, `settings.edit`, keys `g v`. Stations and courses are
the menu's (`backoffice-menu.md`).

## Purpose

An owner changes how the venue is set up in one place, one section at a time,
and always knows whether what is on the screen is what the venue is running
on.

## Layout

Inside the frame (`backoffice-shell.md`). "Settings" at 24px in Geist
(ADR-470), then a rail beside the section open; under 1024px the rail sits
above it.

- **The rail, a card at the back office's side width** (`w-aside`: 288px at
  1024, 328px at 1366, 380px from 1584; TECH-17):
  - The sections, an icon and a name each, 44px, the current one filled
    in ink (ADR-475). One not built is muted with a faint **SOON** and is
    not a link.

    | Section | Path |
    |---|---|
    | Venue | `/settings/venue` |
    | Tax and numbering | `/settings/tax` |
    | Shifts, tips and receipt | `/settings/shifts` |
    | Backup | `/settings/backup` |

    `/settings`, and a path that is none of these, go to Venue.
  - **On their own screens**, links out, each shown to whoever may open it:
    **Printers**, **Devices**, **Floor plan**, as the nav names them (BO-17).
  - **The version box:** "mez v1.0.0" and "Open source · AGPL-3.0 ·
    self-hosted on your own hardware."
- **The section**, across the rest: one or more cards, each with its title
  at 20px, one line saying what it is for, its fields, and a foot with
  the state at the left and **Discard** and **Save** (the primary) at the
  right (`SectionCard`). A card's padding is 24px at every width.

### Venue

"Who the venue is, as it appears on the lock screen and on invoices." Fields
two across.

- **Venue name**, required, 60 characters at most. "Shown on the lock screen
  and on receipts."
- **Legal name**, 120 at most. "Printed on invoices. Leave empty to use the
  venue's name."
- **Address** (Phase 20 Task 28a, ADR-601), a box of three rows: up to 3
  lines of 48 characters, each what the printer prints; blank lines and
  doubled spaces are not kept, and empty is none. "Printed under the
  venue's name on every bill and invoice, as a tax invoice must show it.
  Up to 3 lines of 48 characters." Beside it, one above the other:
  - **Phone**: one number, 6 to 15 digits, with spaces, hyphens, brackets
    and a + before a country code. "Printed under the address. One number,
    as a guest would dial it." Refused: "Enter one phone number as a guest
    would dial it: 6 to 15 digits, with spaces, hyphens or a + if you
    like."
  - **Email**: an address's shape, 80 characters at most. "Printed under
    the phone. Leave empty for none." Refused: "That is not an email
    address. It looks like hello@yourcafe.in."
  Each is a setting (`venue.address`, `venue.phone`, `venue.email`), saved
  with the rest of the card and checked in the same words on the server
  and the screen, from limits the server generates; a line the printer
  cannot print is refused with its number and the character ("Line 1 of
  the address has “१”, which the printer cannot print."). Every bill,
  invoice and credit note carries them as they stood when it was issued.
- **FSSAI licence number** (Phase 19 Task 15a, ADR-456), for a venue in
  rupees, or one that already has a number to clear: 14 digits, the
  licence's spaces taken out, empty for none. "Printed on every bill and
  invoice, as the law asks of a food business. 14 digits, from the
  licence." Refused: "An FSSAI licence number is 14 digits, as the licence
  prints it." Saved with the rest of the card (the setting `venue.fssai`).
- **Timezone**, with the browser's list as suggestions. "Like Asia/Kolkata.
  Decides where a day starts and what time a receipt shows."
- **Currency**, read only: the code and "Cannot be changed: every amount
  recorded would change what it means."

Under it, a card of its own, **Paid from a phone** (ADR-215, ADR-216, ADR-229,
ADR-231;
`PaymentsCard.tsx`, `payments-logic.ts`, `use-payments.ts`): "A guest reading
their bill on their phone can pay it by UPI, straight to your account. They
show you the payment, and you record it on the terminal as you would one
made at the counter." It reads and saves on its own
(`GET`/`PUT /api/v1/settings/payments`), so a failure to read it leaves the
venue's card usable. Fields one across.

- **UPI address**. "Like cafe@okbank: the one on your
  counter's UPI sticker. With it, the till and a waiter's tablet show a
  code with the amount to pay, the printed bill carries one, and a
  guest's phone offers UPI. Leave empty for none of these." (Phase 20 Task
  38c, ADR-658: the address is what all four are made from.)
  Refused unless it is written like one: "Enter a UPI address like
  cafe@okbank: a name, an @, and the bank's handle."
- **Name the guest sees**, 60 characters at most, the venue's name as its
  placeholder. "What a guest's UPI app shows before they pay. Leave empty to
  use the venue's name, Demo Cafe."
- **A warning, always there**, in the warning tone: "mez cannot check this
  address. It only checks that it is written like one. A wrong address sends
  your guests' money to someone else. After saving, open a bill on your own
  phone and pay it one rupee: your UPI app should show Filter Coffee, and
  the rupee should arrive in your account." The name in it follows what is
  typed.
- **Where things stand**, from what is saved and not what is typed: "A
  guest's bill offers "Pay by UPI" to cafe@okbank.", or "No address saved: a
  guest's bill offers no UPI, and says to pay staff or at the counter.", or
  for a venue not in rupees, "UPI pays in rupees only, and this venue trades
  in USD: a guest's bill will not offer it, whatever is entered here."
- **Paying online**, a block that is read and not edited, from `online` on
  the settings' answer. A gateway and its keys are the venue's
  configuration, so nothing here changes them and no key is shown.
  - no gateway, plain: "Guests cannot pay online. No payment gateway is set
    for this venue. One is set in the venue's configuration, with its keys,
    and not on this screen."
  - a gateway, titled "Guests can pay online through Stripe", then three
    lines:
    - "The last payment through it arrived Tue, 6 Oct 2026 · 10:02 AM.", or,
      with the whole block in the warning tone, "No payment has arrived
      through it yet. Before relying on it, pay a small bill yourself from a
      phone and see it land here."
    - "Stripe tells this venue as soon as a payment is made.", or "This
      venue asks Stripe about each payment every few seconds, so one can
      take a moment to show."
    - "After paying, a guest is brought back to https://cafe.example/order/.",
      or "This venue's address is not set, so a guest is not brought back
      here after paying. It is set in the venue's configuration."
- **A guest who orders from their phone pays**, under a rule, two choices
  side by side: **When they are ready to leave**, the default, and **Before
  the order is sent**. It saves with the rest of the card: the address and
  the mode go in one request, so saving one never loses the other. Under
  the choices, what the one chosen does, following what is chosen and not
  what is saved:
  - on leaving: "A guest's first order waits for a member of staff to
    accept it on the terminal. They pay when they are ready to leave, as
    they would with a waiter."
  - before, with a gateway: "A guest pays online for each order as they
    place it. Nothing reaches the kitchen until it is paid for, and a paid
    order goes straight there: staff do not accept it first."
  - before, with no gateway, in the warning tone: "This has no effect yet:
    this venue has no payment gateway, so a guest cannot pay online. Orders
    still wait for staff, and guests pay when they leave. A gateway is set
    in the venue's configuration, not on this screen." It can still be
    chosen and saved, and takes effect when a gateway is set.

Under the payments, a card of its own, **On the till** (ADR-430; `TillCard.tsx`,
`till-logic.ts`, `use-till.ts`): "How the till shows the menu to whoever is
taking the order. Every till shows a change as soon as it is saved." It reads
and saves on its own (`GET`/`PUT /api/v1/settings/till`, from away too: it
changes how the tiles look and nothing else). Saving moves the menu's version,
so every open till reads the menu again and redraws; a save that changes
nothing writes nothing. It is the home of the till's own settings: Tasks 7
(the quick notes) and 9b (Fast Cash, the receipt's default, "Next order in
8 s") add theirs here.

- **Show photos on the till**, a switch, off. Under it, what it does: off,
  "Each tile shows the dish's name and its price, so the whole menu fits on
  the till's screen. Photos still show on guests' phones."; on, "A dish with
  a photo shows it as a band across the top of its tile. The tiles are
  taller, so fewer dishes fit on the till's screen."
- **Quick notes** (Task 7, ADR-435): four boxes, "Not used" in an empty one.
- **Fast Cash** (ADR-438), a switch, off: on, "The exact-cash button pays
  the bill in one tap: no amount to key, no Complete payment."; off, it
  fills in the amount.
- **Receipt**, a select: **Print with the payment** (the default) or **Only
  when asked**, under which: "No receipt prints unless the guest asks: the
  cashier taps Print on the paid screen. The cash drawer still opens for
  cash."
- **Next order**, a select: Off, 3, 5, 8, 10, 15, 20 or 30 seconds (8 by
  default; a saved value none of these is kept in its place). Under it,
  "After a payment the till starts the next order by itself in 8 seconds,
  unless the cashier taps anything first." or "...waits for Next order."
  The server refuses anything but 0 or 3 to 30.

### Tax and numbering

Three cards. The profile and the numbering each save on their own; the tax
classes save at once.

Above them, after a restore nobody has read (ADR-690), a notice in the
warning's colours for each, the latest first (`GET /api/v1/restores`):
"Restored from the backup on 20 Nov 2026, 5:30 PM"; when the backup was
last written and that what was sold after is not in mez; which numbers
may exist on paper only, from where the server says they begin ("Bills
from SLC/26-27/000061 and credit notes from CN/26-27/000004"; in a
financial year begun since the backup's last number, "Bills from
SLC/27-28/000001 (and after SLC/26-27/000060)"), that they keep their
numbers and go to the accountant; the series the restore started and that
the prefixes may change below, best before the first sale, but not back
to the old ones before the next financial year's first day, "1 Apr 2027"
(the numbering card refuses them, `series_closed`, ADR-689); and the
format, where the restore set it. Each said as what the restore did, so
it stays true however long it waits; a read that fails says so, with Try
again.
**I have read this** (`POST /api/v1/restores/{id}/read`) puts it away,
here and on the dashboard; on a mirror there is no button.

- **Tax profile.** **Tax**, a choice: No tax, GST (India), GST
  composition scheme (India), VAT (UK), US sales tax. What it needs
  follows it:
  - GST and VAT: **Prices**, "Prices include tax" or "Tax is added on top".
  - GST: **GSTIN** and **Place of supply**, the two digit state code. A new
    GSTIN (here and under the composition scheme) is held to its check
    digit (ES-2, ADR-603): one with a character wrong is refused under the
    field, "This GSTIN's last character does not agree with the 14 before
    it, so one of them is likely mistyped. Check it against your GST
    certificate.", and a box under it, **Keep it: my GST certificate prints
    this GSTIN**, keeps it; an edit unticks it. The GSTIN the venue holds
    is never judged again, so a number kept once does not stop the card
    saving its prices. A GSTIN whose first two digits are no state the tax
    engine takes, 01 to 38 or 97, is refused new or held, kept or not,
    under GST and its composition scheme, "A GSTIN begins with its state's
    code, 01 to 38 or 97, and this one's first two digits are not one.
    Check them against your GST certificate.", with no box: a venue with
    one can price no sale (RS-9, ADR-722). Between the GSTIN and the place of supply, small,
    under GST alone (Phase 20 Task 36e2, ADR-641; `einvoice-words.ts`):
    "**mez does not issue e-invoices.** If your business is under
    e-invoicing (its turnover has passed the limit the Government sets, 5
    crore rupees in any year since 2017-18, as of November 2026), do not
    put a buyer's GSTIN on a mez bill: an invoice to a registered buyer
    then needs an Invoice Reference Number from the GST portal, and
    without one it is not a tax invoice. A bill with a buyer's name
    alone, or to nobody, is as it always was. Your accountant knows
    whether this is you." Words, no switch.
  - The GST composition scheme (SET-7, ADR-401): "No GST is added to a
    price. Every bill is a bill of supply: it shows the GSTIN and says
    "Composition taxable person, not eligible to collect tax on
    supplies"." and **GSTIN** ("Every bill shows it."). No prices, no
    place of supply.
  - VAT: **VAT number**.
  - US sales tax: **Rates where the venue is**, a row per authority (a name
    and a percentage), **Add a rate**.
  - A draft of another profile warns: "Changing the profile is refused
    while any order is open. Settle or void them first."
  - **Items without an HSN**, on a profile that prints one on every line:
    "3 items have no HSN or SAC code. They still sell, but their invoices
    fall short until each is edited.", each a link to `/menu?item=<id>`
    drawn as a 40px secondary button; at most eight, then "and N more in
    the menu". An item given its code in Menu leaves the list without a
    reload (ADR-475).
- **Tax classes.** A row per class, 44px: its name, its rate ("5%",
  "Exempt"; under US sales tax, where the place's rates are charged and a
  class's own is not, "At the venue's rates", as the item editor's Tax
  class says "at the venue's rates", ADR-602), and **Edit** and **Retire**, or **Bring back** for a retired
  one, each 32px. A class added, changed or retired here is in the item
  editor's Tax class without a reload (ADR-475). **Add a
  tax class** opens a modal: name; "Charged at a rate" or "Exempt"; the rate
  ("The whole rate, like 5 or 12. Under GST it is split in half into CGST
  and SGST on the invoice."). A retire is refused while items still charge
  the class, and names the first eight.
- **Invoice numbering.** For **Invoices** and **Credit notes**, a **Series
  code** and a **Prefix**; the **Number format**; **Financial year starts
  in**, a month, shut once a number has been issued; **Round cash to the
  nearest**, with the note that a bill paid in cash is rounded to it and
  the receipt prints the round-off (ADR-377, ADR-459).
  - **Next numbers**, a sunken panel: "The next numbers are" as saved; with
    a draft, "If you save, the next numbers are", from the server, 350ms
    after typing pauses. A draft it would refuse shows "No preview yet:" and
    why.
  - **A number format that cannot number an invoice** is told what to
    change, under the format (or the credit notes' prefix, for theirs),
    never the chain of causes that found it (EB-19, Phase 20 Task 49e,
    ADR-678): "A { in the template is not closed: each { } holds one part,
    like {seq:06d}.", "The template has {sq:06d}, which mez does not know:
    use {prefix}, {fy}, {fy:short}, {seq} or {seq:06d}.", "The template
    needs {seq}, where each invoice's own number goes.",
    "INV/2026-27/000001 is 18 characters: an invoice number may be 16.
    Shorten the prefix or the template."

### Shifts, tips and receipt

Three cards, each saving on its own: the rules and the receipt with Save,
the logo as it is chosen.

- **Shifts, tips and orders.**
  - **The trading day starts at**, a time. "Sales before this time belong
    to the day before." A shift keeps the day it opened under.
  - **Open on** (ADR-360, ADR-361): a row per weekday, Monday first, each
    a tick and two time fields, opens at and closes at. A day left unticked
    is a closed day; a ticked one starts at 09:00 to 23:00. A closing time
    before the opening time is the next morning, and the row says "next
    morning". The hint says the till does nothing with these and that mez
    Cloud reads them for its alerts. A day ticked without both times, or
    with the two the same, is refused naming the day.
  - **A drawer may be out by (INR)**: "Over or short by more than this,
    closing the shift needs a reason. 0 asks for a reason on any
    difference."
  - **Tips are shared**: Shared evenly, By hours worked, By role weight,
    Kept by whoever took them (ADR-481). By role weight: **Weight of each
    role**, a whole number from 0 to 100; one left empty counts as 1, and a
    role at 0 takes no share, the way to leave the managers out (ADR-698).
    The hint: "A whole number from 0 to 100: a manager at 2 takes twice a
    cashier's share, and a role at 0 takes none. A role left empty counts
    as 1." Every role at 0 is refused: "Every role is at 0, so nobody would
    take a share. Give at least one role a weight above 0, or choose
    another way to share tips." Kept:
    "Each person keeps the tips on the payments they took. Nothing is
    shared, and no hours are entered.
  - **A tip over this share of the payment needs a manager (%)**, a whole
    number from 0 to 1000, 50 to start: over it, a payment's tip waits for
    someone holding `tip.approve` and their PIN, at the till and the
    waiter's bill alike (ADR-261). 0 asks for a manager on every tip. A card
    or UPI tip is never counted in the drawer and every tip is paid out to staff,
    which is why a large one is a manager's to let through.
  - **An order is late after (minutes)**, 1 to 600: "The order screen
    shows its time as late once it has been open this long."
- **Logo** (ADR-468, ADR-469), above Receipt and with no foot: "Your mark
  above the venue's name on every receipt, bill and credit note. It prints
  in black, trimmed to what it draws: light colours do not print, so a
  black version prints best. A picture is kept as soon as you choose it."
  A paper-white panel shows the logo as it prints, the server's dots in the
  text colour, or "No logo: the receipt starts with the venue's name.";
  under it "As it prints: 48 mm wide, 23 mm tall". **Choose a picture**
  (or **Choose another picture**), a PNG or JPEG, kept at once: "Kept. It
  prints at the head of the next receipt."; **Remove**, at once: "Removed.
  The receipt starts with the venue's name." A file of another kind or
  over 2 MB is refused before it is sent; the server's refusals (nothing
  dark enough to print, too large a picture) show under the buttons.
- **Receipt.**
  - **Under the venue's name** and **At the bottom**: up to four lines of 48
    characters each. The printer prints plain letters and digits; text it
    cannot print is refused with the line and the character. The first
    prints under the venue's address and phone, which are the Venue
    card's (ADR-601), and its hint says so: "a website, opening hours".
  - **Print**, three boxes: **The code at the foot** (the e-bill's QR
    where guests reach the venue from outside, ADR-461, else the invoice
    number as a barcode; `hide_barcode` turns off either), the order
    reference, the choices under each item.
  - **Preview**, a sunken panel: **Paper**, the printers' three lines (80mm
    at 48 or 42 characters, 58mm at 32; ADR-458); **Shows**, "Paid invoice"
    or "Bill before payment", the bill with no number and, once the venue
    has a UPI address, its QR drawn as a square (ADR-459); and a sample
    receipt in Geist Mono (`font-receipt`) on a paper strip as wide as the
    printer's line, laid out by the
    code that prints a real one: the venue's real name, registration and
    next invoice number, made-up items, and the draft template. A line the
    printer prints in Font B (a dish's choices, its HSN; ADR-457) is drawn
    at three quarters of the size, so it is as wide on screen as on paper.
    The logo, where there is one, heads it across the strip as wide as it
    prints, and a new or removed logo lays the sample out again.

## How a section saves

Every card with a foot behaves the same.

- **Nothing is saved until Save.** Typing changes a draft held on the
  screen. Save and Discard are shut while the draft equals what the server
  has.
- **Unsaved changes** shows at the left of the foot, in words, as soon as
  the draft differs.
- **Save** sends the whole card, and says what it saves (BO-5): **Save
  venue details**, **Save phone payments**, **Save tax profile**, **Save
  numbering**, **Save receipt**, **Save shift rules**, **Save backup**. The
  button reads "Saving". On success the
  form shows what the server answered and the foot says **Saved**, in green,
  until the next edit. On refusal the draft is kept and the server's words
  appear under the field they are about; a refusal about no field appears in
  the foot.
- **Discard** puts the draft back and clears errors.
- **Leaving with unsaved changes**, by another section or a link out, or the
  browser's own Back (EB-1 and EB-18, held since Task 29a's guard, ADR-604;
  walked again in Task 49d): "Leave
  without saving?", "Your changes to Venue are not saved.", **Keep editing**
  and **Leave**. Closing or reloading the tab asks through the browser's own
  prompt. The sidebar, a `g` chord and Sign out ask the same: it is the
  shell's leave guard (ADR-387).
- Enter in a field saves: a card is a form.

## Data

All need `settings.edit`.

- `GET /api/v1/settings` and `PUT /api/v1/settings/venue` `{name,
  legal_name, timezone}`.
- `GET` and `PUT /api/v1/settings/tax`; `POST /api/v1/settings/tax-classes`,
  `PUT .../{id}`, `POST .../{id}/retire` and `.../restore`. Rates are
  thousandths of a percent, shown as percent.
- `GET` and `PUT /api/v1/settings/numbering`, and `POST
  /api/v1/settings/numbering/preview`, which saves nothing.
- `GET` and `PUT /api/v1/settings/rules` (`day_start`, `variance_threshold`,
  `tip_rule`, `tip_role_weights`, `tips_max_percent`, `ticket_late_minutes`).
  `tips_max_percent` left out of a `PUT` is the default, 50: 0 is a ceiling,
  so it cannot also mean "not given".
- `GET` and `PUT /api/v1/settings/receipt`, and `POST
  /api/v1/settings/receipt/preview` with `paper_mm`, `columns` and `bill`.
  The receipt carries `logo` (`width`, `height`, `image`, a PNG data
  address), and a preview line `image`, `image_dots` and `image_rows`.
- `PUT /api/v1/settings/receipt/logo` with the picture as the body
  (`image/png` or `image/jpeg`), and `DELETE`; each answers with the
  receipt.
- Each write answers with its section as it now stands, which replaces the
  cache. A tax write marks the menu editor's read stale, and a menu edit
  the tax read, so each screen opened after the other's save shows it
  (`query-keys.ts`, ADR-475).

## States

- **Loading:** "Loading the settings", "Loading the tax settings", "Loading
  the shift and receipt settings"; the rail is already there.
- **Could not load:** the reason, with **Try again**.
- **Refused:** the server's own words, as sent: "Give the venue a name.",
  "That is not a timezone name. Use one like Asia/Kolkata or
  Europe/London."
- **Offline:** "Can't reach the mez server. Check this computer's
  connection." The draft is kept.
- **No tax classes:** "No tax classes yet. Items need one, so add the
  first."
- **Not allowed:** the frame's "That is not yours to open".

### Backup

Two cards (phase 12 Task 4e; ADR-273 to ADR-277). The first says how the
backup is doing and the second where it goes. They are apart because the
first is true now and the second is what the owner is typing.

**After a restore** (Phase 20 Task 42c2, ADR-694): above both cards, while
the response carries `offer` (the folder or bucket `mez restore` came from,
kept and not turned on), a box in the warning tint, as the restore notice on
Tax and numbering is: "This venue was restored from D:\mez-backup", then
"Restored on 28 Nov 2026, 12:25 AM. The backup has been off since, so that a
copy restored only to look back at never writes into the venue's own." and
"Back up there again if the computer it came from is not selling on it. If
it is, choose another folder or bucket below: the next restore from there
could bring back this copy and not the venue." For a bucket, "The key it was
restored with is kept, so nothing is typed again." (`secret_set`; the secret
is never sent). **Back up there again** saves the offer as shown, no secret
sent, a folder asked about first: while it tries, "Trying it. This can take
up to twenty seconds."; refused, the reason under it ("D:\mez-backup is not
there now. Plug in the drive it is on, or switch on the computer sharing it,
and press again."). The box goes once any destination is saved, this one or
another below; saving Nowhere keeps it. Away from the venue, "This is turned
on at the venue." in place of the button. A form nobody has typed in follows
what is saved, so the card below shows the destination the press saved, not
an unsaved Nowhere.

**How the backup is doing.** "A second copy of everything the venue has
sold, kept somewhere other than this computer." Read again every 15
seconds while the section is open.

- A chip, colour and a word, in the shape every chip has (8px corners,
  the 12px capitals; ADR-475), and one sentence under it:

  | State | Chip | Sentence |
  |---|---|---|
  | `off` | **Off**, warning (BO-11, ADR-381 item 7): it is a risk, and the dashboard says so too | "Nothing is being backed up. If this computer's disk fails, the venue's sales, menu and settings go with it." |
  | `starting` | **Starting**, info | "Reaching the destination for the first time since mez started." |
  | `ok` | **Backing up**, success | "Everything is at the destination, as of 14:02." (the venue's clock, from `last_synced_at`) |
  | `failing` | **Not backing up**, danger | "The backup is not reaching its destination. Sales carry on, and are copied when it does." Then, in semibold, what to do by its `cause` (Phase 20 Task 43a, ADR-660), as `causeAdvice` in `shared/backup-words.ts` words it: "The backup's folder is not there. Is its drive plugged in, or the computer sharing it switched on? Then mez carries on by itself within a few minutes, or at once with Back up now." for `gone`, and a sentence each for `denied`, `full`, `unreached`, `key_refused`, `bucket_gone`, `lost`, `photos` and `quiet`; none for `other`, or a cause from a newer server. Then the server's reason, in a sunken box headed "What mez was told", as it came: for whoever helps to search for. Then "It last had everything at 14:02." when it ever did. |

- **Where:** the saved destination, the folder or
  `s3://bucket/path`, when there is one.
- **Restart owed** (`restart_needed`), a warning box: "The destination
  below is saved and not yet in use. mez is still backing up to the one
  from before, and changes over when it is next restarted: restart the
  computer, or the mez service." On Windows a save takes effect at once
  and this is never shown.
- **Back up now**, a secondary button, at the foot. Not shown when the
  state is `off`. While it runs it reads "Backing up" and is disabled; it
  can take 30 seconds. Then, beside it, "Everything is at the destination."
  or the reason it did not go, as an alert.

**Where the backup goes.** "Saving tries the place first: mez writes a
small note there, and keeps the setting only if it could." A `SectionCard`.

- **Back up to**, three choices: **Nowhere**, **A folder**, **Online
  storage (Amazon S3, Cloudflare R2)** (Phase 20 Task 43b, ADR-661: "A
  bucket" was the services' word, kept for the field it is pasted in).
- **A folder:**
  - **Folder**. "Written in full, like D:\mez-backup or
    \\nas\backups\cafe. On another disk, a USB drive or a network share:
    a folder on this computer's own disk is lost with it."
  - **On the data's own disk** (ADR-661), as typed: under the field, in the
    warning tint, the wizard's words, "D: is on the same disk as mez's
    data: a backup there goes with it if the disk fails. A USB stick or
    another disk is safer." From the places the server lists
    (`GET /api/v1/settings/backup/places`, read once). Warned, and still
    saved: it is the owner's choice.
  - **A folder that is not there** (ADR-661): the save asks first
    (`ask_before_making`), and is refused 409 `backup_folder_missing`;
    under the field "E:\mez-bakup is not there. Check the name, or have
    mez make it, below.", and under that, in the warning tint, "E:\mez-bakup
    is not there. If the name is right and its drive is in, mez can make
    it." with **Make the folder and save**, which saves again with mez to
    make it. A name changed after the question is asked about afresh. The
    setup wizard does not ask: the folder it offers on a stick is its own
    suggestion.
- **Online storage** (Amazon S3, Cloudflare R2, or anything that speaks S3):
  - **Bucket**. "The bucket's name."
  - **Folder in the bucket**. "Leave empty to use mez."
  - **Endpoint**. "For Cloudflare R2 and other services, their
    address, like https://account.r2.cloudflarestorage.com. Leave empty
    for Amazon S3."
  - **Region**. "Amazon S3 needs it, like ap-south-1. Others can
    leave it empty."
  - **Access key ID**.
  - **Secret access key**, a password field. The secret is never sent to
    this screen. With one saved (`secret_set`) and the bucket, endpoint,
    region and key id as they were, it is empty with the placeholder
    "Saved. Leave empty to keep it." Change any of those and it must be
    typed again: "Type the secret again: it was saved for a different
    bucket or key."
- **Nowhere**, with a destination saved: a warning box, "Saving this stops
  the backup. What is already at the destination stays there."
- **Saving:** the foot reads "Saving" and under the fields, "Trying the
  destination. This can take up to twenty seconds."
- **Refused:** a field written wrongly, in words under it (the server's
  `field`: `folder`, `bucket`, `path`, `endpoint`, `region`,
  `secret_access_key`; `kind` to the choice). A destination that could
  not be written to (`backup_unusable`), at the foot: "mez could not
  write there, so nothing was changed." and the destination's own reason.

Left out: restoring. It is done at the computer with mez stopped
(`mez restore`, Task 4f), not from a screen that the thing being restored
is serving. D22's "Download backup now" and "Restore from file" are that
design's guess at a backup that was not yet built.

- **On a mirror** (ADR-330): every section is read and none is saved. A
  section's fields are disabled, and where Discard and Save were is "This
  is a copy to read. Changes are made at the venue." Tax classes have no
  Add, Edit, Retire or Bring back, and the same sentence under the list.
  Backup is one card that asks the server nothing: "What you are reading
  is the venue's backup. The time at the top of the page is when the venue
  last added to it.", and that where it goes and how it is doing is seen
  and changed at the venue.

## Constraints

- One primary per card: **Save**, in ink, shut until there is something
  to save. Green says what went well: **Saved**, "Everything is at the
  destination.", a logo kept, payments arriving.
- Every control 48px, form controls 16px; a button inside a list's 44px
  row is 32px.
- Errors in words under the field; the currency is shown, never edited.
- A save reaches an order screen when it next reads the venue, at its next
  sign-in or reload.
- A renamed role orphans its tip weight; it is not shown and drops at the
  next save.
- The cash rounding step rounds a bill paid in cash (ADR-377), and "A bill
  exactly halfway" under it says which way an exact half goes: up by
  default, or to the even step (ADR-548), each worked on the step as typed.
  It shows only where the step has an exact half; an order keeps the rule
  it opened under.

## Reference

`mez Desktop Management.dc.html`, D22 Settings (line 602). Left out, and
why:

- **Integrations, and Language & theme:** there are none. The kitchen's
  night theme is the display's own switch.
- **Backup & restore** ("Download backup now", "Restore from file"): the
  Backup section is built as a destination and a status (above), not a
  file to download: the backup is continuous and goes somewhere of the
  owner's choosing. Restoring is not on a screen.
- **Address, Phone and Service hours** as venue fields: they print through
  the receipt's own lines.
- **Service charge:** not in v1.
- **Generate QR and Print sheet:** phase 11.

Changed: the design draws every section on one screen with one **Save
settings**. Here a section is a page and each card saves itself (ADR-129):
the sections write through different routes with different checks, and one
button over all of them would save some and refuse others. Its "Printers &
devices" and "Tables & QR codes" are screens of their own, so the rail
links out to them. "Outlet" is **Venue**; the GSTIN is on the tax profile.
CGST and SGST are not typed as two rates: a tax class has one rate and GST
splits it.
