# Setup wizard

The first thing a new venue sees: the questions that make the venue, asked
once, on the computer mez runs on. Built from D24 in phase 12, Task 3b
(ADR-267), its printer step in Task 3c (ADR-268) and its last in 3d and
3f (ADR-269, ADR-271), its backup step in Phase 20 Task 12b2 (ADR-557,
ADR-559).
`web/shared/screens/setup/`: `SetupWizard.tsx`, `steps.tsx`,
`PrinterStep.tsx`, `BackupStep.tsx`, `ReadyStep.tsx`, `SetupFrame.tsx`,
`fields.tsx`, `setup-logic.ts`, `printer-logic.ts`, `backup-logic.ts`,
`ready-logic.ts`, `one-press.ts` and
`use-setup-status.ts`; and, for a venue brought back (phase 14, Task 7c,
ADR-336), `RecoverFlow.tsx` and `recover-logic.ts`.
It is the terminal's, at `/setup`, outside the guard, and below 640px
wide outside the till's one line too: it is one column with a phone's
layout, and the back office's "Set up this venue" opens it from a phone
(SET-17, ADR-518).

## Purpose

Take an owner who has just run the installer from an empty machine to a
till they are signed in on, with no terminal window and nothing to read
but the screen.

## Layout

One column, 58rem at most, centred on the canvas. It scrolls as a page;
the one thing held still is the card's row of buttons, below. Retuned in
Phase 19 Task 20d (ADR-494): no decoration, ink the one action colour.

At 768px high (`short:`, 820px or less) the head gives way, never its text
size: the logo steps down from 36px to 28px, and the lead shows only on
the first step of a run (step 1, the printer step after Create, and the
number of I had mez before). At 480px tall or less, a phone on its side,
the logo and the welcome are read and not drawn, and the steps' rounds
lead (SET-34, ADR-520). The card's last row, its
buttons, stays at the foot of the window while the card runs past it, on
the card's own ground and over its padding, and comes to rest at the card's
foot as before; the page keeps room above it as tall as the row is, so a
field that takes the focus, or an answer scrolled to, is never under it, on
a phone's two rows of buttons too. So Continue, Skip for now and Add your
menu are in view on every step at 1366x768 and 1024x768 (SET-4). While the
row lies over the card it has an edge: a `line` hairline at its head and
above it the scroll cue's shade (`--shadow-edge`), so what is under it is
known to be there; at rest it has none (SET-18, ADR-518).

**Continue reads on before it goes on** (SET-18): a field of the step not
yet on screen above the row since the step arrived (the taxes step's Menu
prices, the venue step's Currency and Time zone, on a short screen) is
brought to the top with the rest of the step under it and given the
focus, and Continue, or Enter, goes on only once each has been shown; the
row says "Showing the rest of this step. Check it, then Continue." while
it has (SET-28, ADR-520). A field shown at all, scrolled to, typed in or
read on to, is known by its label on the step's next visit and not read
again; one that comes later (the VAT number once VAT is chosen) is. Enter
goes on from a card choice as from a text field; Space chooses; a list
read-on stopped at, not opened, touched or changed since, goes on too, and
any other list keeps the browser's own Enter. A field it cannot measure counts
as shown, and a field it took the owner to counts from then on: no step
holds its Continue. **A refused field** is brought clear of the row with
its words, label, control, what is wrong and the hint, not the control
alone, and the control takes the focus (SET-26). **An answer from the server** (the test page's, mez Cloud's)
lands above the row and takes the focus its busy button let fall (SET-10,
SET-20). **A notice** (not here, locked, Creating and where it stops) is a
card of its own height, not one the page's (SET-13). One that is not
setting the venue up (Can't reach mez, not here, locked, Already set up)
has no welcome over it: the logo, and its own title as the page's heading
(SET-25, ADR-519). The done steps'
rounds are 44px, "I had mez before" and "Search again" the wizard's 48
(SET-22).

- **Head:** the logo; "Welcome. Let's set up your venue." at the title's
  size and weight; one line saying how many steps there are and what
  Settings can change later: all of it but the currency, and the financial
  year once an invoice is out, each of which says so at its own field
  (SET-11).
- **The steps:** a numbered round for each, joined by a rule, with its name
  under it. Done is solid green with a tick (tokens.md: green is done and
  good to go), with "Done" under its name as a skipped one has "Skipped"
  (SET-24), and can be gone back to; the one in hand is ink with its
  number, its name in ink; the rest are outlined. The rule after a done
  step is green, after any other grey. A step passed over (the printer, the
  backup or mez Cloud, skipped) is a dashed round with a dash and "Skipped" under its name,
  never a tick (SET-2). **The printer, the backup and mez Cloud say "Optional"** under
  their names until reached, so skipping any of them is no surprise (S1).
  Below 640px wide only the step in hand is named under its round, and the
  others' names and words are read and not drawn: seven names do not fit
  under seven rounds at 390px, and the rounds' ticks and dashes still say
  which are done and which skipped (ADR-559).
- **The card:** what the step asks, as a sentence at the title's size
  ("Tell mez about the venue", "Tax and invoice numbers", "You, and your
  PIN"; the step's short name is in the row above), a line under it saying
  why, its fields, and along the foot **Back** and the ink **Continue**
  with its arrow (**Create the venue** on the last of the questions).
  Where among the seven it is, the rounds say, for every step alike: the
  questions' "Step 2 of 6", which the steps after Create never had, went
  (SET-11).
- **Foot:** where the wizard is being served from.

The steps:

1. **Your venue.** Venue name; name on invoices (optional, "if it differs");
   **Address**, optional, a box of three rows the card's width that grows
   to what is in it, "Printed under the venue's name on every bill, as a
   tax invoice must show it. Up to 3 lines of 48 characters."; **Phone** and
   **Email** side by side, each optional ("One number, as a guest would dial
   it.", "Printed under the phone."), each checked as the back office's
   Venue card checks it and refused in its words (`venue-contact.ts`,
   ADR-601, ADR-602), and kept as it keeps them; currency, which says it cannot be changed afterwards (nothing in
   Settings changes it); time zone, the card's whole width so its words are
   not cut at 800 wide (SET-24), chosen from a list in words ("Kolkata ·
   India Standard Time (GMT+5:30)"), listed by city, this computer's own
   chosen already, and typed only where the browser cannot list the zones
   (SET-8); what this till is called.
2. **Taxes and invoices.** The tax profile, as five cards (No tax, GST
   India, GST composition India, VAT UK, Sales tax US), each with a
   radio's dot, filled on the one chosen (SET-9), and the chosen one the
   2px ink ring inside its edge that a chosen option has everywhere
   (`selectedRing`, SET-24); the composition card says
   "No GST is added. Bills show your GSTIN and say you are on the scheme."
   (SET-7, ADR-401) and asks the GSTIN, not how prices are quoted; the
   registration number, where the profile
   has one (the GSTIN's hint ends "Not registered for GST? Choose No tax
   above.", the VAT number's "Not registered for VAT? Choose No tax
   above.": GST is the guess in India and VAT in the UK, and a venue not
   registered was stuck on it otherwise, ADR-494; an empty one is refused
   shortly, "Enter the venue's GSTIN.", the way out being under it, and
   one of the wrong shape is told what is wrong with it: its length, a
   space or dash in it, or that it begins with its state's two digits,
   such as 29 for Karnataka (`gstinProblem`, tested; SET-12); one whose
   first two digits are no state the tax engine takes, 01 to 38 or 97, is
   refused in the tax card's words, "A GSTIN begins with its state's code,
   01 to 38 or 97, and this one's first two digits are not one. Check them
   against your GST certificate.", with no box, the server refusing it too
   whatever is kept: a venue made with one could price no sale (RS-9,
   ADR-722); and one of
   the right shape whose last character is not the check of the 14 before
   it (ES-2, ADR-603) is refused in the tax card's words, "This GSTIN's last
   character does not agree with the 14 before it, so one of them is likely
   mistyped. Check it against your GST certificate.", with a box under the
   field, **Keep it: my GST certificate prints this GSTIN** ("Only if the
   certificate says so. A typo here prints on every invoice."), which keeps
   it; an edit to the number unticks the box (`offersKeepGSTIN`, `gstin.ts`);
   prices include tax or tax is added, where the profile lets that be
   chosen, each said as a coffee where the tax and the currency go together
   (`pricingWords`, tested: "A ₹190.00 coffee at 5% GST is ₹199.50 on the
   bill.", or £3.50 and £4.20 at 20% VAT), and in plain words anywhere else;
   the month the financial year starts, which says it is fixed once the
   first invoice is out; the invoice prefix, in capitals as it is typed and
   kept in them by the server (SET-15), 8 characters at most, 3 under GST
   (an invoice number is 16 at most there, and INV/26-27/000001 is 16), and
   not CN, the credit notes' (`prefixProblem`, tested), so the server never
   refuses it after the venue is made. Under the profile's questions, a
   line naming the tax class the menu starts with, the one the server makes
   by its generated name (`starterClassWords`, ES-1, ADR-602): "Your menu
   starts with one tax class, GST 5%: the rate most cafes and restaurants
   charge. Every dish takes it until you change it or add others in
   Settings, Tax and numbering." (VAT 20%, "the standard rate on food and
   drink served"; Sales tax, "taxed at the rates where the venue is"; No
   tax under No tax and the composition scheme).
3. **You.** Your name; a PIN of 6 to 8 digits; the PIN again. What the PIN
   is for, and that more people are added later in the back office.
4. **Printer**, after Create, when the venue exists and the owner is signed
   in. **Printers found**, with Search again: this computer's own printers
   first (by Windows' name), then each address on the network that answers
   on the printer port, each a row to pick, marked "already added" where
   the venue has it; under them always **Enter its address**, which opens
   an address field, where Enter prints the test page (SET-39). What was searched is said under the list, in words
   ("Searched this network and this computer's own printers"), never a
   network's number (SET-8). Once one is picked: **Paper**, 80mm or 58mm.
   Then what became of the test page. The step's words say kitchen
   printers and any others are the back office's, where this one can be
   changed too: its foot is buttons alone, so a phone's is not three lines
   (SET-26). The foot has **Skip for now** and the ink **Print a test
   page**, never grey: pressed with nothing picked it says to pick one,
   above the list, which takes the focus (SET-24, SET-26). After a
   page is sent, **Nothing came out, skip**, **Print again** and the ink
   **It printed** (SET-5).
5. **Backup** (Phase 20 Task 12b2, ADR-557 point 2, ADR-559). "A backup,
   away from this computer": a line saying mez copies every sale, invoice,
   the menu and the settings to a USB stick or another disk as they change,
   to plug a stick in now if there is one, and that an owner with a mez
   Cloud account can skip it, since the next step keeps the backup there.
   **Where it can go**, with **Look again**: the places the server finds
   (ADR-558), sticks first, each a row to pick with its name ("KINGSTON
   (E:)", the letter alone where it has no label, the mount's name on Linux
   and a Mac), what it is, its free and total space as Windows' Explorer
   counts it, and the folder the backup goes in (`E:\mez-backup`); a row
   whose folder holds a mez backup already says so, and that it stays and
   this venue's goes beside it (nothing at a destination is deleted,
   ADR-276). Under them always **Type a folder**, which opens a **Folder**
   field, written in full, where Enter backs up. The data's own disk is not
   a row: under the list one line names each such place and why ("Not
   offered: C: and D: are on the same disk as mez's data..."), and says a
   stick plugged in now is found by Look again. A folder typed on the
   data's own disk is warned under the field and still tried. One place
   found is picked for the owner, who still has to press the button. The
   foot has **Skip for now** and the ink **Back up here**, never grey:
   pressed with nothing picked it says to pick one, by the list, which
   takes the focus. **Skip for now** says first what skipping means, in a
   warning card above the row that takes the focus: the sales, invoices,
   menu and settings are on this computer alone, the back office says how
   many days of sales no backup holds until one is set, and a mez Cloud
   account, the next step, keeps one away from the computer. The button is
   then **Skip anyway**, and the second press goes. Once a copy is there
   the card is **The venue is backed up**: the folder, that each change is
   copied there as it is made, for a stick to leave it in and for a network
   drive what happens while it is away, that Settings, Backup changes it,
   and the warning again for a folder on the data's own disk; and the ink
   **Continue**. A folder kept whose first copy did not go says so with the
   reason, above the row, with **Try the copy again** and the ink
   **Continue**.
6. **mez Cloud** (phase 14, Task 4c2, ADR-322; `CloudStep.tsx`, with its
   words in `web/shared/cloud-pair.ts`). "Connect to mez Cloud": a line
   saying what a code from a mez Cloud account does, that the till works
   the same without it, and that it can be done any time later in the back
   office under Devices. One field, **Pairing code**, in
   capitals, half the card wide, with "From your mez Cloud account,
   under this venue. It works once, for an hour." under it. The foot has
   **Skip for now** and the ink **Connect**. A code that could not be
   one is refused under the field before anything is sent, and what the
   server refuses is said there in its words. While it works the buttons
   are held, the ink one reads **Connecting**, and the hint says it can
   take up to twenty seconds. Then the card is **Connected to mez Cloud**:
   whose account, a line for the backup, "Restart mez to finish" if part
   of it waits for a start, the address the back office opens at from
   away, and the ink **Continue**. A venue that set a folder in the step
   before keeps it: pairing says the backup is left where it was, and how
   to move it to mez Cloud (`cloud-pair.ts`).
7. **Another device.** "Add another device", as three numbered things to do
   on it. **1. What is it?** Another till, Kitchen display or Back office,
   as cards. **2. On that device, scan this or open the address**: one code
   to scan (ADR-748), the address by number, which every device opens: a
   sunken band holding its QR code with that app's path, 132px on white,
   and beside it the address (the display size from 1280px wide, the
   total size under). Under it, small, where the server answers for its
   name (ADR-379): "Or by name, typed on an iPhone, iPad, Mac, Windows PC
   or Android 12 and later: mez.local:7777. The name stays the same when
   this computer's address changes." (SET-1). Where no number is known,
   the name's band and code stand in its place. A computer on
   more than one real network has a band for each, each headed "On
   Wi-Fi", "On Ethernet", and a line saying to use the one the other
   device is on: none is put first as the likely one. Virtual adapters'
   addresses are named under the bands, small. Then what to check if it
   does not open.
   Where mez listens on this computer alone (its `listen_addr` on
   127.0.0.1, `this_computer_only`), the step speaks of another browser
   window on this computer throughout ("Do these three things in it"), 2 is
   "In that window, open this address": the address here, with no code to
   scan, and that a tablet or another computer cannot open it, by name or
   by number, until `listen_addr` in config.toml is set to the port alone.
   No name and no "find its IP address", which would open nothing (SET-19,
   SET-31). An address breaks after a colon or a slash, never inside a
   word (SET-32), and goes under its code where 12rem does not fit beside
   it (SET-37).
   In a container (`container` on the addresses' answer, ADR-741) there is
   no name: the one band is the address `lan_url` gives, with "Both must be
   on the same network" and that mez has no name on the network there; with
   none set, a sunken note says to open the address of the computer Docker
   runs on, with the page's port and the app's path, and how to set
   `MEZ_LAN_URL` to have it shown.
   **3. Enter this code there**: **Show a pairing code**, a secondary button,
   then the code at the same size on the same band, what it is for ("For
   one till", "For one kitchen display") and until when, brought into view
   with the focus on it (SET-30). The foot says "Next, your menu: the till sells what is on
   it.", and has **Another code** once one is shown, **Go to the till**,
   and the ink **Add your menu** (SET-6).

### I had mez before

The wizard's other way through, for an owner whose venue was on another
computer and paired to mez Cloud. It is entered from step 1: a sunken
band above "Venue name" with one sentence and the ghost **I had mez
before**. It then has four steps of its own in the same frame, and the
seven above are not shown. **Set up a new venue instead** is on each form
and goes back to step 1.

1. **Your number.** "Bring your venue back", what comes back and that the
   account's phone is needed. One field, **Phone number of your mez Cloud
   account**, beginning "+91 ". The ink **Send the
   code**.
2. **The code.** "Enter the code": that a code is on its way to that
   number if it has an account. One field, **Code from your phone**, six
   digits. **Change the number**, **Send another
   code**, and the ink **Continue**.
3. **Your venue.** The owner's name and what bringing a venue back does.
   The account's venues, each a card with its name and "Last backed up 12
   Oct 2026, 21:32" in this computer's time; the one chosen has the ink
   edge on the selected ground, as the till's choices. A venue with no backup is listed, says so, and cannot
   be chosen. The only one that can be is chosen already. Under them
   **What this till is called**. The ink **Bring it back**. An account
   with nothing to bring back says so, and has only the way back.
4. **Bring it back.** Three cards in turn, the first two with nothing to
   press. "Bringing Corner Cafe back": downloading and checking, a few
   minutes on a slow line, leave the page open. "Corner Cafe is here":
   mez is starting again, a few seconds. "Corner Cafe is back": what is
   on this computer now; a line for photos that did not come, if any; a
   line for its pairing to the account, which changes from being paired
   to paired, with the address the back office opens at, or to not
   paired and how to; "Sign in with your PIN, as you did
   before"; and the ink **Sign in**.

## Data

- The setup token (ADR-270), from the address's fragment
  (`/setup#token=...`): taken out of the address at once, kept in
  `sessionStorage` under `mez.setup.token` so a reload still holds it,
  sent as `X-Setup-Token`, and forgotten when the venue exists.
- `GET /api/v1/setup`, key `["setup", <holds a token>]`: `{needed, here,
  unlocked}`. No device token.
- `POST /api/v1/setup` (`SetupRequest`): makes the venue. No device token.
- `POST /api/v1/devices/pair` with the code it answered, then
  `POST /api/v1/sessions` with the owner's id and the PIN just typed:
  through `AuthStore.pair` and `AuthStore.signIn`, so the device and the
  session are stored as any other.
- `GET` and `PUT /api/v1/settings/numbering`: only when the prefix asked
  for is not the one the venue starts with.
- The printer step, as the signed-in owner: `POST /api/v1/printers/discover`
  on arriving and on Search again; `GET` and `POST /api/v1/printers`,
  `PUT /api/v1/printers/receipt`, `POST /api/v1/printers/{id}/test`, and
  `GET /api/v1/printers` again every 600ms for up to 12 seconds to read
  the test page's job. `PUT /api/v1/printers/{id}`, `/restore` and
  `/retire` where a printer is reused or replaced.
- The backup step, as the signed-in owner (`settings.edit`): `GET
  /api/v1/settings/backup/places` on arriving and on Look again (the server
  gives each place three seconds, ADR-558); `PUT /api/v1/settings/backup`
  `{kind: "folder", folder}` when Back up here is pressed (the server
  writes its note there first and keeps nothing it cannot write; 40
  seconds), then `POST /api/v1/settings/backup/now` (45 seconds). Trying
  again where this step kept the folder already asks for the copy alone.
  Nothing is written anywhere if the step is skipped.
- The mez Cloud step, as the signed-in owner: `POST /api/v1/cloud/pair`
  `{code}`, once, when Connect is pressed. Nothing is asked on arriving,
  and nothing at all if the step is skipped.
- The last step: `GET /api/v1/devices/addresses` on arriving:
  `{named, addresses}`. `named` is each kind's address by the server's
  name and its `svg`, empty where no name is announced; it comes even when
  the addresses could not be read. Each of `addresses` has its `adapter`,
  whether it is `virtual`, and for
  each kind of device the `url` it opens and that address as an `svg` QR
  code (none where the server listens on this computer alone); and
  `POST /api/v1/devices/codes` `{name, kind}` for each code.

- **I had mez before**, with the setup token: `POST
  /api/v1/setup/recover/start` `{phone}`, `/verify` `{attempt, code}`
  and `/restore` `{venue_id}`, the last allowed thirty-one minutes. Then,
  with the claim the restore answered in `X-Recover-Claim` and no token:
  `POST /api/v1/setup/recover/outcome` `{}` every second and a half
  until it answers, once more with `{device_name, device_kind}` for the
  code this browser pairs with (`AuthStore.pair`), and again every
  second and a half for up to forty-five seconds while `cloud` is
  `pairing`. The claim is held in the page's memory and nowhere else.

Nothing is subscribed to. Nothing typed is kept anywhere but the page: the
PIN is in memory until the wizard is left.

## Interactions

- **Continue** checks the step's own fields and says what is missing under
  each, and the first field refused takes the focus. It does not ask the
  server until the last step.
- **A step arriving** (Continue, Back, a done step's round, each step after
  Create, and each of I had mez before) brings the page to its top and puts
  the focus on the step's heading (SET-3). A step that focuses its own first
  field (Your venue, You, the phone number) keeps it there.
- **Changing the tax profile** sets the currency, the financial year's
  first month and how prices are quoted to that profile's usual, unless
  they have been changed by hand.
- **Create the venue** runs four stages in order: make the venue, pair this
  device, sign in, set the prefix. The card says which it is at. A stage
  that fails stops there, says why, and **Try again** carries on from that
  stage, never from the start: the venue is made once. A Create whose
  answer was lost, tried again, is answered as the first was, the venue and
  a fresh code for this till, mez restarted between them or not, until a
  device first pairs or a day is over: the server knows the tab by the
  attempt the wizard names and the token it spent, kept as hashes with the
  venue (SET-27, ADR-520; SET-41, ADR-729). Such a try, once the venue is
  made, leads the steps after it with "Your venue is made, with the
  answers you gave before mez stopped answering, and it is ready. Four
  things more, if you have them to hand.", true whether it was answered
  again or made the venue itself. Create sent and not answered is headed
  "No answer from mez", not "That did not work", since the venue was most
  often made (SET-42, ADR-730), and says this page does
  not know whether the venue was made, and Try again, which goes on with
  these answers either way, is its one button: the questions are not
  offered back once the venue may be made (SET-36, ADR-522). As Create
  begins, and where it stops, the focus is on the notice's heading
  (SET-40).
- **Changing the tax profile** keeps each profile's registration number
  apart: a GSTIN is put away when VAT is chosen, and is there again with
  GST (SET-29).
- A refusal that names a field (`invalid_setup`) goes back to that field's
  step and says it under the field.
- When the last stage is done the wizard shows the printer step.
- **Print a test page** adds the printer picked as "Receipt printer" (or
  uses the one the venue already has at that address), makes it the
  receipt printer, and queues a test page. Sent means the bytes reached
  it: the screen asks whether a page came out, because a printer cannot
  say. A send that failed says the queue's reason and offers Try again.
- Picking another printer and printing again moves the printer the first
  try added to the new address, so however many addresses are tried the
  venue has one printer, "Receipt printer", never "Receipt printer 2"
  (SET-23); the server lets the old address's test page go as it moves
  (ADR-508). A test page gives way to a newer one for its printer, so a
  second try at an address that did not answer is told "Not printed", as
  the first (SET-38, ADR-522). Where the venue has a printer at the new address already, the
  first try's is retired instead. **Skip for now** and **Continue without
  it** leave no printer behind: one that was added and never confirmed is
  retired, and its test pages go with it, so a page that never came out
  does not stay "Not printed" on the till (SET-14).
- **It printed**, and each way of leaving the printer (**Skip for now**,
  **Continue without it**, **Nothing came out, skip**), go to the backup
  step; **Skip anyway** there, and **Continue** once a folder is kept, go
  to the mez Cloud step; **Skip for now** there, and **Continue** once
  paired, go to the last. A step left without its thing done is marked
  Skipped in the row.
- **The buttons of the steps after Create take one press from a double
  click** (ADR-559): those steps put their buttons in one place, and a
  double click's second click landed on the button that had taken the
  first one's place, so a double click on the backup's Skip anyway passed
  mez Cloud by unread. A key press is always a press.
- **Back up here** keeps the folder picked or typed, said as it goes
  ("Trying E:\mez-backup: mez writes a small note there first.", then
  "Copying the venue to E:\mez-backup."), then copies the venue there. A
  folder typed is checked first: written in full, from the drive or the
  share. What the server refuses about the folder (it could not write
  there, with the reason it was given; inside the data directory) is said
  under the field where it was typed, and above the row for a place
  picked; the ink button is then **Try again**. Picking another place, or
  typing, takes the answer away.
- **Look again** asks for the places again: a stick plugged in since is
  listed, and a pick no longer listed is let go.
- **Show a pairing code** makes a code for one device of the kind chosen,
  named Counter 2, Kitchen or Office until it is renamed. Choosing another
  kind takes the code off the screen: a code pairs the kind it was made
  for. No code is made until asked for, because it lasts ten minutes.
- **Add your menu** goes to the back office's Menu (`/backoffice/menu`)
  in the same tab, where the owner is still signed in: a new venue has no
  items, and a till with none sells nothing (SET-6). It has the station and
  course every item needs, a Kitchen and course 1, Main (ADR-400), so its
  first items ask for neither. **Go to the till** goes
  to `/`, where the owner lands as an owner does.
- **Send the code** and **Continue** (I had mez before) check what was
  typed first: a number needs its plus and country code, a code its six
  digits. What the server refuses is said in its words, under the field
  it names or at the head of the card, brought into view with the focus;
  this computer's mez not answering is said as the rest of the wizard says
  it (SET-33).
- **Bring it back** needs a venue chosen and a name for the till. If the
  backup cannot be brought down the venue step is shown again with why,
  and nothing on the computer was changed. A sign-in that ran out goes
  back to the number.
- While mez starts again the page asks how it went and takes no answer,
  and "nothing to tell" for the first twenty seconds, as the start. When
  the venue is back it pairs this browser and shows the last card.
- **Sign in** goes to `/`, which shows Staff login: the owner's PIN is
  the one the venue had.

## States

- **Checking:** the splash, until `GET /api/v1/setup` answers.
- **Not needed** (a venue exists): the wizard is not shown. `/setup` goes to
  `/`, and the guard sends that on to Pair or Staff login.
- **Needed and here, without the setup token** (the desktop shortcut, or
  `localhost` typed into a browser, before the venue exists): no
  questions. "Open mez from the installer to set up", and how: run the
  installer again and leave Open mez now ticked, or use the setup link
  mez printed, or `mez setup-link`. On a Mac (the server says `system`
  to this computer alone, ADR-738): open the mez package again, which
  opens setting up when it ends, or run `sudo
  /Applications/mez.app/Contents/MacOS/mez setup-link` in Terminal.
  In a container (the server says `container` to every device, ADR-739):
  "Open the setup link to set up", and how: on the computer Docker runs
  on, in the folder with mez's compose file, run `docker compose exec mez
  /mez setup-link` and open the link it prints. There no browser is
  here, so every browser without the token is shown this, not the next.
  Check again. The setup link opened in this tab afterwards is taken
  without a reload.
- **Needed, not here** (a tablet, or the computer by its LAN address): no
  questions. "This venue is not set up yet", and to open mez on the
  computer it runs on, from the mez icon or at `localhost`, in words that
  hold on Windows and on a Mac, since this device is told nothing of the
  server's system (ADR-738). Pair says the
  same in place of its code field (`terminal-lock.md`), in every app; on
  the server's own machine the terminal's Pair goes straight to the wizard
  and the back office's links to it. In a container the wizard never says
  this: a browser that holds the link is shown the questions wherever it
  is, and one that does not is shown the state above (ADR-739).
- **The server cannot be reached:** says mez did not answer at its
  address and to check it is still running on this computer, where the
  wizard is, not this device's network (SET-21), with Try again.
- **Already set up** (`already_set_up`: another tab made the venue, or
  `mez setup` did, or a try whose answer was lost after a device paired or
  a day ago, or from a tab reloaded since, ADR-729): with no welcome and no
  steps, says so and where a pairing code comes from, and offers Pair this
  device, which loads mez afresh: at signing in where another tab paired
  this browser, at Pair where it did not, whose words at this computer,
  with nothing paired yet, are the desktop shortcut's (`terminal-lock.md`).
  A tab whose own Create went unanswered first is told instead: "A venue
  was made on this computer before mez stopped answering, perhaps with
  these answers, and this page cannot carry on with it. Open mez from its
  shortcut on this computer's desktop: where nothing is paired with the
  venue yet, it pairs this computer. Then sign in as the venue's owner."
  (SET-41, ADR-729). On a Mac, whose mez.app pairs nothing (ADR-735, 6),
  it says "this Mac" and gives `sudo -u _mez
  /Applications/mez.app/Contents/MacOS/mez pair` to run in Terminal, then
  Pair this device and its code (ADR-738). In a container, with no
  shortcut and no computer of mez's own, it says "A venue was made before
  mez stopped answering" and gives `docker compose exec mez /mez pair` to
  run on the computer Docker runs on (ADR-739). However it is reached, it arrives as Create's other
  notices do: the focus on its heading as it is drawn, its words said
  once, Pair this device next by Tab (SET-43, ADR-730). The server answers it before it
  looks at the setup token, which Create spent (SET-16, tested in
  `internal/api`). A tab told the venue was still to be made, and then told
  it is made (Check again), is told the same.
- **The venue was made and the code was not** (`setup_no_code`), or the code
  will no longer pair: says the venue exists and that this device needs a
  code, from `mez pair` on this computer.
- **The prefix was refused** after everything else worked: says so and
  offers Continue, which goes on to the printer step and the rest after
  Create, as if nothing had failed (SET-45, ADR-559); it is changed in
  Settings. A prefix not answered offers Try again and Continue without
  it, which goes on the same way.
- **Searching:** "Looking on this network and this computer", for the few
  seconds it takes. **Nothing found:** says what to check. **The search
  failed:** says why; Enter its address still works. One find is picked
  for the owner, who still has to press the button.
- **A typed address** that is not an IP, or that the server refuses, is
  said under the field as what is wrong with it: not an IP address, a port
  that is not one, an address not on this network named by its number
  ("8.8.8.8 is not an address on this network"), or a port other than 9100
  on this computer's own or a 169.254 one; never a range's name (SET-12).
- **Looking for places:** "Looking at this computer's drives", for the
  few seconds it takes. **None found:** no USB stick or other disk was
  found, to plug one in and look again, or type a folder on a network
  drive. **The look failed:** says why, and that a folder can still be
  typed; Type a folder still works. A mez that may not set a backup, or
  has none (`forbidden`, `backup_unavailable`), says so, and to skip.
- **A folder kept, its first copy not gone:** "Kept, but the first copy did
  not go", the reason it was given, and that mez keeps trying while it runs
  and the back office says how it is doing; a copy not answered in time is
  said as one that may still be going. The step is then done, not
  skipped: a destination is set.
- **A folder kept to copy at the next start** (a backup that was running
  cannot be swapped live, `restart_needed`): "The backup is set", and that
  mez starts copying there the next time it starts.
- **On this computer alone:** as step 7 says, above.
- **No address to show** (the server could not read its own): says to
  find the computer's IP address in Windows and gives the port and path to
  put after it. With the name to
  show, the name comes first and the line says that is for an older
  Android tablet.
- **A code that could not be made** says why under the button.
- **Brought back, and this browser could not be paired:** the last card
  says the venue is back and that this till needs a code from `mez pair`
  on this computer; its button is **Open mez**.
- **Told nothing** (the claim ran out, the page was reloaded, or a venue
  was made here meanwhile): "Open mez again", with what to do if the
  venue is there and if it asks to pair. **Heard nothing** for ninety
  seconds: "Can't reach mez", to check it is running and open it again.
- **A venue is already here** when the restore is asked for: "Already set
  up", and **Open mez**.

## Constraints

- Opened only at `localhost` on the server's own machine, by a browser
  holding the setup token: the server refuses the post otherwise
  (ADR-266, ADR-270).
- A keyboard is assumed: a venue's name cannot be typed without one. The
  PIN fields are ordinary fields, masked, digits only, not the PIN pad.
- Fields are 48px tall and 16px text; the buttons are `tap`.
- Bringing a venue back needs the internet, for the account and the
  backup. Nothing else in the wizard does.
- Reloading while a venue is being brought back loses the claim: the
  venue is put in place all the same, and the page that comes up is the
  lock or Pair.
- Leaving or reloading the page before Create loses what was typed.
  Reloading after it leaves a venue: the device pairs with a new code.
  Reloading on the printer step or the last lands on the till; printers
  are then the back office's Printers screen, which has no search of its
  own, the backup its Settings, Backup, which takes a folder typed, and
  codes its Devices screen.

## Reference

`docs/design/reference/mez/mez Desktop Management.dc.html`, line 770, D24.

**Left out:**

- **Tables and areas, and Menu import** (D24's steps 3 and 4). The phase
  asks for neither; the floor plan and the menu are back office screens,
  and no import exists.
- **The QR codes toggle.** Table codes need tables.
- **"About four minutes"**: nothing has timed it.
- **"Read the self-hosting guide"**: there is nowhere to send an owner who
  is offline. Task 7 writes the guide.

**Changed:**

- **Five steps, as D24 has, and they are ours:** D24's Outlet and Taxes,
  its Staff reduced to the one person who must exist, and a printer and a
  second device, which D24 does not draw.
- **The QR code is the server's.** It draws the table codes already
  (`internal/domain/qr`), so the terminal's bundle carries no encoder.
- **"your venue", not "your restaurant":** a cafe and a bar are venues.
- **The page scrolls.** D24 is a fixed 940 by 880 card; a 768px screen has
  no room for it.
- **It ends on the menu** (SET-6, ADR-398): "Start selling", on a till
  with nothing to sell, is "Add your menu", with "Go to the till" beside
  it.
- **A new venue starts with a Kitchen and course 1, Main** (ADR-400):
  every item needs a station and a course, and with exactly one of each
  nothing asks which. `mez setup` makes the same; the demo cafe brings its
  own. **And one tax class**, the one its profile usually charges (ES-1,
  ADR-602, amending ADR-400): GST 5% under GST, VAT 20% under VAT, Sales
  tax under US sales tax (taxed at the venue's rates, a US class's own rate
  being unused), and "No tax", exempt, under No tax and the composition
  scheme (ADR-401). The taxes step names it, and `mez setup` prints it.
- **The mez Cloud step says guests can order from their phones**, as it
  did: a table's code prints only with the public address mez Cloud gives
  (ADR-320). SET-8's "Cloud claim guests do not need" was a false reading;
  ADR-399 corrects ADR-398 on it.

- **No preview of the first invoice number.** The pattern differs by tax
  profile and the server that knows it cannot be asked before there is a
  venue.

**Kept, not drawn:** what this till is called; the stages of Create and
their failures; every state above but the questions themselves.

**The second language** (`new-claude-design/mez Setup.dc.html`, S1 to S3;
Phase 19 Task 20d, ADR-494). Retuned, not redrawn. Taken: no decoration,
the welcome and each step's question at the title's size, done steps green
with a tick, the step in hand in ink, the printer and mez Cloud marked Optional, the
choice cards' chosen one as the till's, and the coffee for what prices
including tax means. Kept against it: the steps as a row over the card,
where S1 to S3 draw them down the left (a redraw, and a left column takes
1024's width from the fields); the five tax cards with No tax first, where
S2 draws GST, VAT and Sales tax (a venue not registered for GST, and the
composition scheme, need their own); a PIN of 6 to 8 digits in two masked
fields, where S3 draws a four-digit PIN on a pad (ADR-267: the owner's PIN
opens everything, and a keyboard is at hand). The foot's "Step 2 of 6",
kept against S1 to S3 until Task 23b5, went: the rounds say it (SET-11).
Not taken: S1's address and "the trading day turns at" (the address is
Settings', the trading day's turn is ADR-385's and set there); S2's first
invoice number shown and its GSTIN's state named (above: the server cannot
be asked before there is a venue); S3's owner card; "About 5 minutes in
all" (nothing has timed it).

S4 and S5 (Phase 19 Task 20e, ADR-495): the printer, mez Cloud, the last
step and I had mez before take the same titles, ink and choice cards, and
the address, the codes and the phone lose the numeral face; the printer's
card asks "Your receipt printer". Kept against them: the address and the
code in Geist, where S5 sets them in a monospace face (tokens.md keeps
Geist Mono for the receipt and ticket previews); "Add another device",
where S5 says "Ready to sell" over "Corner Cafe is set up" (a venue with
no menu is not ready to sell, which is why the step ends on Add your
menu, SET-6); the three answers to the test page as the foot's buttons,
as they are already (SET-5). Not taken: S5's green "Next: your menu" card
beside the code (the foot's sentence and its primary say it), and "import
them from a spreadsheet" (no import exists).

**The backup step is drawn nowhere** (Phase 20 Task 12b2, ADR-559): D24
and S1 to S5 have no backup. It is the printer step's shape, a list of
rows to pick with a way to type one, its search, its foot of buttons
alone and its answers above the row, so a step between them looks like
them.
