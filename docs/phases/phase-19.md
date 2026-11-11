# Phase 19 - An instrument, not a menu

## Goal
Every screen wears the second mez design language (ADR-425): one typeface,
ink as the one action colour, square-cornered components, tiles that carry
only what a cashier needs, and a kitchen board rebuilt around the pattern
every mature kitchen display has converged on. At 1366x768 the till shows the
whole 18-dish demo menu and seven order lines; at 1920x1080 the kitchen
shows twelve three-line tickets. Looks and density; function changes only
where a task says so. The research, the critique, the verdict on the Claude
Design frames and the fit numbers to check against are in
`docs/design/redesign-2026-11-03.md`. Read that file's "Screen by screen"
section for the screen a task names, and nothing else of it.

## Depends on
ADR-425 (the decisions), ADR-255 (fluid widths, `short:`, auto-fill grids),
ADR-014 (the 15px floor for anything tapped), ADR-389 (status as a word,
diet marks by shape), ADR-403 (one focus rule), ADR-405 (`check-classes`),
ADR-406 (one keypad, input, switch and pill). The guest app's budgets
(ADR-064, ADR-397). Phase 17's audit and its re-run
(`docs/design/ui-audit-2026-10-31.md`): nothing it fixed comes back.

## Where the code lives
`web/shared` (tokens, preset, fonts, primitives), `web/terminal`,
`web/backoffice`, `web/guest`; `internal/device/escpos` and
`internal/service/printing` for Tasks 15 and 16; the daily order number and
the kitchen thresholds in `internal/domain` and `internal/service` with
their migrations. `mez-cloud`'s account area reads `web/shared`: a task that
touches it builds that repository too.

## What stays true
- **Correct before beautiful.** No task changes a number, a state or a
  destructive action's certainty. The audit's two P0s stay fixed: a paid
  bill closes, nothing paid goes unsent.
- **48px for anything tapped in service, 56px for the charge button, 15px
  for its label.** Density comes from chrome, shapes and content, never from
  targets or labels.
- **Status is a word beside its colour**, on paper and on night.
- **One primary per screen, in ink.** Green, red and blue describe a state;
  mustard asks for attention; nothing else is coloured.
- **No decoration on a working screen.** No script lines, taglines, icon
  circles, watermarks or empty photo bands.
- **The layout is a function of the viewport, never of a named size.**
  Columns are clamped shares, grids are `auto-fill`, chrome gives way
  before content (ADR-255); the orientation rule of Task 1 covers a
  tablet held portrait. The named sizes below are where a person looks,
  not what the code targets.
- **Checked by eye at 1024x768 and 1366x768** (the kitchen also at
  1920x1080) before a task is ticked, against the fit numbers in the plan:
  a demo venue (`mez setup -demo-menu` in a scratch data directory) and a
  scripted Chromium, as the audit was walked. `make check` does not rebuild
  the frontends: `make build-web` then `make build` first.
- **`tokens.md` is the second language** (Task 1, 2026-11-03; the old
  sheet is `tokens-mez-2026-10.md`, history). Until Task 2a the code
  renders the old values: a fix uses roles only, never a hex. The till's
  and the kitchen's direction contracts (the daily number as the ticket's
  token) are in their impeccable surface briefs on this machine
  (`web/terminal/.impeccable/surfaces/`, ADR-381); ADR-426 is their record
  in the repository.

## Tasks

- [x] **Task 1 - tokens.md and the direction contracts.** Run impeccable's
  direction round for the till (`concept-seed --scope direction --mode
  operate`), with `new-claude-design`'s T04 and K1 frames as the critique
  reference, and record the direction contract in the till's and the
  kitchen's surface briefs. Rewrite `docs/design/tokens.md` to ADR-425: the
  faces and the scale, the colour roles and the one-primary rule, radius,
  spacing, elevation, night, the fit numbers, and **the orientation rule**:
  the layout is a function of the viewport, never of a named size; below
  900px wide (a tablet held portrait) the till's rail folds into a sheet
  under a sticky bar that keeps the total and Pay in view, the kitchen's
  grid runs two columns, the back office keeps its phone layout; below
  640px the till and the kitchen show one line ("Turn the tablet sideways,
  or open the back office") and nothing else. The sizes a task checks by
  eye: 1024x768, 1366x768 and 1920x1080 for every task, 1280x800 and
  800x1280 for Task 22b and Task 23. `tokens-mez-2026-10.md` keeps the old
  sheet as history. No code.
- [x] **Task 2a - Fonts and tokens.css.** Geist and Geist Mono self-hosted
  as variable woff2 with Noto Sans Devanagari, Kannada, Tamil, Telugu and
  Malayalam loaded only when the venue's language needs them; the guest's
  `fonts/guest.css` within its 72 KB; every role in `tokens.css` and the
  preset's scale, radii and shadows; `tokens.test.ts` holding every quiet
  ink to 4.5:1 on canvas, surface, sunken and every tint. Archivo, Caveat,
  DM Sans and Fraunces removed from the apps; Fraunces kept for the logo.
- [x] **Task 2b - The primitives.** Button (ink primary, secondary, ghost,
  danger, tint; 10px radius; night variants), Card, StatusChip, pill,
  NumPad, Switch, fields, Toast, Sheet and Modal radii, Money, the gallery
  at `/gallery`; `check-classes` green; `mez-cloud` builds against the new
  kit.
- [x] **Task 3 - The terminal shell.** A 56px header with the status bar
  folded in (Online, the clock, the venue), segmented navigation (Till,
  Tables, Bills), the guest-request pill, toasts at the top centre, the
  version and venue under the category list.
- [x] **Task 4 - Register grid and tiles.** Name-and-price tiles with the
  diet mark, a qty badge for a dish already in the order, "Pick bread" on a
  tile with a required choice, Sold out hatched with the word, one target
  per tile with a 400 ms hold for the dialog, "Show photos on the till" as
  a venue setting (off; a 64px band when on), `auto-fill, minmax(11.5rem,
  1fr)`, a Veg-only toggle with the four filters behind it, and below `xl`
  the category list folded into one row of buttons above the grid
  (`tokens.md`, ADR-426). Fit: 12 dishes at 1024, 18 at 1366, 30 at 1920.
- [x] **Task 5 - Daily order numbers.** A per-venue, per-trading-day
  counter the server assigns in the order's opening transaction (migration;
  domain tests), shown as "#0142" in the rail head, the open-orders sheet,
  the kitchen, the bills page and the waiter; `ord_` ids on no screen.
- [x] **Task 6 - The order rail.** Head led by the daily number, "#0142"
  in `text-number` (the token, `tokens.md`), then "Table 6" over "Dine-in ·
  1:32 PM", guests and "4 open" as buttons. Collapsed lines (qty, name,
  modifiers, price, "Sent 1:34 PM" or "Not sent"); a tapped line expands
  to its stepper, Note, discount and bin. One quiet "Note for the whole
  order" row. Foot: "5 items · incl. GST ₹41.90", Total at 28px, Print,
  Send with the unsent count, Pay at 56px. Fit: 7 collapsed lines at 1366.
  Split in three on 2026-11-03: the lines are a redesign of their own, and
  Print needs a server action nothing has yet (no unpaid bill is printed
  today; the waiter's bill cites ADR-078 for that).
  - [x] **6a - Head and foot.** The head: "#0142" in `text-number`, ink,
    one hairline before "Table 6" (`text-title`, smaller below `xl` if the
    1024 rail needs it) over "Dine-in · 1:32 PM"; nothing for an order
    from before numbers. Guests as words in that line ("2 guests"): no event
    changes covers once an order opens (`02-domain.md`), so a button would
    do nothing. "4 open" as a button that opens the open-orders sheet from
    `xl`; below it the count stays a badge on the "..." (ADR-393), since
    the 320px rail at 1024 cannot hold the token, the name and two more
    buttons. The foot: "5 items · incl. GST ₹41.90" on one line (a tap
    still opens the tax rows), Total at 28px, Send with the unsent count in
    a mustard badge, Pay at 56px, and one sentence under them when Pay will
    send first. Save (park) keeps a place: the "..." or the foot, the task
    decides and says why; the waiter's foot keeps Save and Send. Checked at
    1024, 1366 and 1920 as a cashier and a waiter.
  - [x] **6b - The lines.** Collapsed: qty, the name at 17px, modifiers and
    notes at 13px, the price, and "Sent 1:34 PM" quiet (from the order's
    tickets) or "Not sent" in mustard text. One line open at a time: its
    stepper (before the kitchen), Note, discount and bin (remove before the
    kitchen, void after); Comp and changing its choices stay in the line's
    sheet, reached from the open line. Voided, comped, Ready, Adding and Not
    added keep their words. One quiet "Note for the whole order" row; the
    order's notes above it. Fit: 7 collapsed lines at 1366, 5 at 1024.
  - [x] **6c - Print the bill.** A server action that queues the unpaid
    bill ("BILL - NOT A TAX INVOICE", no number: ADR-078 stands, the
    invoice is numbered at settlement) on the receipt printer, with its
    permission, an idempotency key and a test; Print in the rail's foot
    beside Send and Pay, and on the waiter's bill. Task 15 adds the UPI QR
    with the amount to this bill.
- [x] **Task 7 - The item dialog.** Up to 720px, no photo pane; choice
  groups as rows with "Required · pick 1" chips that turn green; options as
  48px rows in three columns with surcharges; course as a segmented
  control; four quick-note chips the venue edits; qty, Cancel, "Add to
  order · ₹370.00". No scroll at 768 for a dish with three groups.
- [x] **Task 8 - Find.** `/` focuses search on a keyboard; a shortcode
  field on the item (optional, shown on the tile when set) rings up by
  typing "2 fc"; a typed quantity then a tapped dish.
- [x] **Task 9a - Tender on one screen.** Cash, Card, UPI and Split as tabs;
  amount, quick amounts with exact cash first, the tip row, the pad and
  the change in the foot in green, all in view at 768; the 3-step crumb
  gone; the order's lines and totals in the left column.
- [x] **Task 9b - After payment.** A Fast Cash setting that completes exact
  cash in one tap; the receipt choice (No receipt, Print, Send the e-bill)
  with the venue's default; the paid panel with cash, change, the invoice
  number and the daily number to call (the largest thing after the
  amount), the printed slip beside it, "Next order in 8 s" as a setting.
  **Send the e-bill moved to Task 15** (2026-11-03): it is the guest
  receipt page reached from the invoice's QR, which Task 15 builds, and
  today's page answers only a table's own code, not a counter sale.
- [x] **Task 10 - Split.** Guests as columns with their items and what they
  owe, "Shared by 3" on shared lines, the paise on the last guest, one
  progress bar, "Change the split"; by item, equally, by amount. **Done
  2026-11-03 (ADR-439):** the paise stay where the domain puts them (the
  earlier guests carry an odd paisa, so the last guest's part is the one
  that differs, as the comp's own figures do); each guest's part of a
  shared line comes from the server.
- [x] **Task 11 - Tables.** Tiles sized by seats; Free, Seated, Ordered,
  Paying, To clear and Paid each a fill and a word, Paid distinct from
  Free; Late and Wants-to-order badges; the panel with per-line kitchen
  status and Add, Send, Bill, Pay, Move, Join, Fire; the list keeps Balance
  at 1024. Split in two (2026-11-03): the floor, then the panel.
  - [x] **11a - The floor.** Tiles sized by seats; the six states each a
    fill and a word as tokens.md's "Tables' six states" draws them (Ordered
    an ink outline with an ink head band, Paid a solid green), on tiles,
    chips, the counts and the list's bars, so Paid never reads as Free
    (TBS-24); Late and Wants-to-order as badges on a tile; the counts and
    the legend as one line; the sidebar's two views as a control in the
    floor's head (Bills is in the top bar); the list in the new language,
    keeping Balance at 1024 (TBS-5).
  - [x] **11b - The panel.** The head (the table, its chip, one line of
    guests and since when); Seated for, the bill and Not sent as three
    figures; each line with its kitchen status (Ready, Preparing, Not
    sent) and its notes; Add, Send, Bill, Pay, Move, Join, Fire, with the
    primary the one the table's state calls for.
- [x] **Task 12a - Kitchen: the board.** One flowing grid, oldest first,
  `auto-fill` on the `--ticket` floor (240 to 360px by width, `tokens.md`,
  ADR-426), card height by content,
  continuation across columns, paging past the screen with "4 more"; the
  pass rail (ready tickets with Recall, 30 minutes, then the done drawer)
  and Coming next; a strip instead of the rail at 1024. ADR-091's columns
  retire. **Done 2026-11-03 (ADR-442):** the flow is down a column then
  across (only a column flow lets a ticket continue); the done drawer is
  14b's.
- [x] **Task 12b - Kitchen: head, foot and fit.** Head 56px (48 under
  `short:`): mark, station at 28px, all-day strip, Sound as a state, Live
  or the stale band with Retry, the clock; stats off the board; foot with
  Change station, Sound, Group by table, Skip preparing (per station),
  Night, Lock. Fit checked: 6 tickets at 1024, 8 at 1366, 12 at 1920.
  **Done 2026-11-03 (ADR-443):** the chrome is at budget; the fit fails
  on the card (3, 4 and 4 whole), which is Task 13's to meet. Skip
  preparing per station is 14b's (KDS-20).
- [x] **Task 13 - Kitchen: the card and its time.** Head band in the state
  colour with the ticket's name and timer at 40 to 48px; the chip row;
  lines at 26px with modifiers at 20px; notes as a box; removals and
  allergies in red with a glyph, from the modifier's kind; VOID and CHANGED
  chips, CHANGED flashing until tapped; the bar towards late; one 56px
  button. Warn and late minutes per station in the back office (defaults 8
  and 15, bar 3 and 6; domain tests); Waiting from warn, Late as a
  whole-card change; the chime, the void's fall, the late reminder switch.
  Split in three (2026-11-03): the card is the screen's alone; a modifier's
  kind, a void's reason, CHANGED and who sent it need the server; the
  station's minutes need a migration and the back office.
  - [x] **13a - The card.** The head band: the ticket's name and timer at
    `text-display` on one row, a 4px rule in the state's colour, the band
    tinted mustard once Waiting and red once Late, a 2px red edge all round
    when Late; the chip row (NEW, PREPARING, WAITING · NEW, LATE ·
    PREPARING; the course or ADD-ON; the source and when); lines at
    `text-kitchen`, modifiers at `text-xl` on their own line, notes as a
    box; VOID as a chip; the bar towards late; one 56px button, Start then
    Ready. The fit measured again at 1024, 1366 and 1920 (12b's walk).
    **Done 2026-11-03 (ADR-444):** 316px at 768, 344 at 1080; 8 at 1366
    while names hold a line, 3 at 1024 with both strips, 8 at 1920.
  - [x] **13b - Kinds and changes.** A modifier's kind (a choice, a
    removal, an allergy) set in the back office and kept on the line, drawn
    red with a glyph on the card and the KOT; a void's reason on its chip
    ("VOID · changed their mind"); CHANGED on a ticket changed after it was
    sent, flashing until tapped; who sent it in the chip row ("Meera · 1:47
    PM"). Split in two (2026-11-03): a modifier's kind runs from the
    menu's table to the paper; the changes are the order's projection.
    - [x] **13b1 - A modifier's kind.** A choice, a removal or an allergy,
      kept on the modifier (a migration), chosen in the back office's
      choices, copied onto the line when it is rung (`menu.Ring`, the one
      place a line's choices are made), sent to the board with each
      choice, drawn red with a glyph on the card, and printed apart on the
      KOT. Old lines read as choices. **Done 2026-11-03 (ADR-445).**
    - [x] **13b2 - Changes.** A void's reason on its chip ("VOID · changed
      their mind"); CHANGED on a ticket whose lines were voided or noted
      after it was sent, flashing until tapped (kept on the device); who
      sent it in the chip row ("Meera · 1:47 PM"); the projection's part
      with domain tests. **Done 2026-11-03 (ADR-446).**
  - [x] **13c - Its time.** Warn and late minutes per station in the back
    office (defaults 8 and 15, a bar's 3 and 6; domain tests), Waiting from
    warn in place of half of late; one chime on new, the void's two-note
    fall, a reminder every 60 s while any ticket is late (a switch). Split
    in two (2026-11-04): the minutes are the station's, through a
    migration, the domain and the back office; the sounds are the board's.
    - [x] **13c1 - The station's minutes.** Warn and late minutes on each
      station (a migration; a kitchen's 8 and 15, a bar's 3 and 6; the
      rules in the domain with tests), set on the back office's stations
      card, sent with the station's board; the card's Waiting from warn
      and Late from late, in place of half the venue's late time. The
      order screen keeps the venue's. **Done 2026-11-04 (ADR-447).**
    - [x] **13c2 - The board's sounds.** One chime on new, the void's
      two-note fall, a sound for a ticket changed after it was sent, a
      reminder every 60 s while any ticket is late (a switch in the foot).
      **Done 2026-11-04 (ADR-448).**
- [x] **Task 14a - Kitchen: hands.** A five-second "T6 marked ready · Undo"
  toast in place of two-tap Recall; tap a line to strike it done, the
  ticket readying itself when every line is struck (a setting); keys 1 to
  9, Enter, Space, Backspace and the arrows, slot numbers drawn when a
  keyboard is present. Split in two (2026-11-04): a dish done is the
  order's (an event, kept on the server, seen by the till and the waiter);
  Undo and the keys are the board's. The ticket readying itself is a
  station's setting, so it goes to 14b beside Skip preparing per station.
  - [x] **14a1 - A dish done.** A `ticket.line_done` event (done or not,
    each an event; domain tests), the board's dishes tapped done (48px,
    green with DONE, never struck: struck is a void's), the order's lines
    `done`, Ready on the till's rail, the floor's panel and the waiter's
    screen while the rest are made. **Done 2026-11-04 (ADR-449).**
  - [x] **14a2 - Undo and the keys.** The five-second "T6 marked ready ·
    Undo" toast in place of two-tap Recall; keys 1 to 9, Enter, Space,
    Backspace and the arrows, slot numbers drawn when a keyboard is
    present. **Done 2026-11-04 (ADR-450).**
- [x] **Task 14b - Kitchen: roles.** The Expo station kind: every ticket
  with each line's station state and one Served bump that clears the pass
  everywhere; Skip preparing kept per station, not per device (KDS-20),
  and beside it the station's "Ready when every dish is done" (14a's
  ticket readying itself, ADR-449); the done drawer. Then a beta: the till and the kitchen in the new
  language. Split in three (2026-11-04): the station's flow is a
  migration, the back office and the server; the Expo station is a board
  of its own; the done drawer is the pass's.
  - [x] **14b1 - The station's flow.** Skip preparing kept on the station,
    not the device (KDS-20), and the station's "Ready when every dish is
    done": the server readies the ticket in the same command as its last
    dish (ADR-449); both on the back office's stations card with the
    minutes; the foot loses its Skip preparing switch. **Done 2026-11-04
    (ADR-451).**
  - [x] **14b2 - The Expo station.** A station kind, expo: every ticket
    with each line's station state ("Kitchen · Ready", "Bar ·
    Preparing", a dish done) and one Served bump that clears the pass
    everywhere. Split in two (2026-11-04): nothing marks a ticket served
    today (ADR-090), so Served is the server's first, then the board.
    - [x] **14b2a - Served.** A `ticket.served` event (served, or back on
      the pass: a flag, as a dish's done is; domain tests) taking a ready
      ticket to collected; every ready ticket of an order served in one
      command; the ticket index keeps it; every pass drops a served
      ticket (the boards' rails, the till's rail, the waiter's progress),
      and the order's lines read Served. **Done 2026-11-04 (ADR-452).**
    - [x] **14b2b - The Expo board.** The station kind (migration, the
      stations card, no item made there), its board (every order with a
      ticket in the kitchen or on the pass, each line's station and
      state), Served with its Undo, the venue's stream. Split in two
      (2026-11-04): the kind and the board's read are the server's and
      the back office's; the board is a screen of its own.
      - [x] **14b2b1 - The expo station.** A station's kind, prep or expo,
        chosen when it is made (migration; the stations card's form and
        rows); no item made at an expo (the item form, the server, a
        retired station's items not moved to one); the expo's board read
        on the server (every order with a ticket in the kitchen or on the
        pass, its tickets with their stations, lines and states). **Done
        2026-11-04 (ADR-453).**
      - [x] **14b2b2 - The Expo board.** The screen: an order a card, its
        dishes by station and state, one Served naming what it shows on
        the pass, its five-second Undo; the venue's stream; a display
        chooses an expo station as any other. **Done 2026-11-04
        (ADR-454).**
  - [x] **14b3 - The done drawer.** The tickets marked ready today past
    the recall window, opened from the foot. **Done 2026-11-04
    (ADR-455).** The beta that follows is a release, the human's to cut:
    the till and the kitchen in the new language (redesign, "Order").
- [x] **Task 15 - The receipt.** FSSAI in settings and on every bill; the
  rate column; Font B for secondary lines; the round-off line; one QR (UPI
  with the amount on the unpaid bill, the e-bill on the invoice); the 42
  and 32 column variants from the same column model; the back-office
  preview; the guest receipt page reached from the QR, and with it the
  paid panel's third receipt choice, **Send the e-bill** (from 9b). Split
  in four (2026-11-04): the FSSAI number is a setting and a snapshot
  field; the columns and Font B are the layout's and the preview's; the
  round-off and the bill's UPI QR are paper only; the e-bill is a page, an
  address per invoice and a choice on the paid panel. 15a to 15d done
  2026-11-04 (ADR-456 to ADR-462); 15e added after them, the same day.
  **Done 2026-11-04 (ADR-456 to ADR-464).**
  - [x] **15a - FSSAI.** The venue's 14-digit FSSAI licence number in
    settings (the back office's venue card, checked as 14 digits, empty
    allowed; a food licence, so any tax profile), kept on the seller's
    snapshot as a bill, an invoice and a credit note are issued (a reprint
    prints what the original did), and printed under the registration on
    every one of them, the duplicate too; the guest's receipt page and the
    back-office preview show it. **Done 2026-11-04 (ADR-456).**
  - [x] **15b - The columns.** One column model (quantity, rate and amount
    fixed, the name flexible) laid out at 48, 42 and 32 columns: the rate
    column on the bill, the invoice and the credit note; a printer's paper
    of 80mm at 42 columns beside 80 and 58; the number and the date on one
    line; Font B for the secondary lines (choices, HSN), which `Replay` and
    the preview read; the back-office preview in Geist Mono at each width,
    Font B drawn smaller. Split in two (2026-11-04): the paper's layout is
    the escpos package's; the 42-column printer is a migration, the
    printers form and the print queue.
    - [x] **15b1 - The column model.** Quantity, rate and amount as columns
      sized to the widest figure on the document, the name taking the rest
      and going above its figures where the paper is too narrow for it,
      laid out at 48, 42 and 32 (`Paper` knows its dots, so Font B's
      columns too); the rate on the bill and the invoice (the line's price
      with its choices, so quantity times rate is the amount); the credit
      note on the same model without a rate, its snapshot having none and
      its lines crediting shares; the number and the date on one line;
      Font B (`ESC M`) for the choices and HSN, which `Replay` reads and
      the preview draws smaller. **Done 2026-11-04 (ADR-457).**
    - [x] **15b2 - 42 columns at the printer.** A printer's paper of 80mm
      at 42 columns beside 80 and 58 (migration; the printers form; the
      print queue and the test page lay out at it); the preview's three
      widths, in Geist Mono. **Done 2026-11-04 (ADR-458).**
  - [x] **15c - Round-off and the bill's QR.** The round-off line (the
    invoice's cash rounding, ADR-377's row owed in `KNOWN.md`); on the
    unpaid bill one QR, `upi://pay` with the venue's UPI address and what
    is due (none without an address, or outside INR); the preview draws
    it. **Done 2026-11-04 (ADR-459).**
  - [x] **15d - The e-bill.** The guest receipt page reached from an
    invoice's own address (a counter sale's too, not only a table's code),
    that address as the invoice's one QR in place of the barcode where a
    phone can reach it, and the paid panel's third choice, **Send the
    e-bill**: the QR on the panel for the guest's phone. May split again.
    Split in two (2026-11-04): the address is the server's and the guest
    app's; the QR is the paper's, the preview's and the till's.
    - [x] **15d1 - The e-bill's address.** A link of its own on every
      invoice, random and unguessable, made in the transaction that
      issues it (an invoice from before given one by the migration);
      the guest API answers a receipt by its link alone, a counter
      sale's as a table's, within the receipt's 45 days; the guest app
      shows that receipt at `/order/r/<link>`, with no table and no menu.
      **Done 2026-11-04 (ADR-460).**
    - [x] **15d2 - The e-bill in hand.** The invoice's one QR, its
      address at the venue's public address, in place of the barcode
      where the venue has one (the barcode stays where it has none); the
      preview's paid invoice with it; the paid panel's third choice,
      **Send the e-bill**: the QR on the till's screen for the guest's
      phone (9b moved it here). Split in two (2026-11-04): the paper's QR
      needs the public address in the order service; the panel's needs
      an endpoint and a sheet.
      - [x] **15d2a - The e-bill on paper.** The invoice's QR of its
        e-bill address (the guest app's public address, `/order/r/`, its
        link) in place of the barcode where the venue has a public
        address, on a receipt, a duplicate and one printed on asking;
        the barcode where it has none; sized by the domain's QR (one
        table of capacities, not two); the preview's paid invoice with
        it. **Done 2026-11-04 (ADR-461).**
      - [x] **15d2b - Send the e-bill.** The paid panel's third receipt
        choice: the e-bill's QR on the till's screen, drawn by the
        server, for the guest's phone; none offered without a public
        address. Built as an action beside the receipt, not a third
        segment of it. **Done 2026-11-04 (ADR-462).**
  - [x] **15e - The Bills list at what was paid.** Added 2026-11-04: since
    15c the receipt, the till's invoice and the e-bill show a bill settled
    with cash rounding at what was paid (TOTAL 140.00 under "Round off"),
    while the till's Bills list, today's and before today's, shows the
    order's total before rounding (140.37), so a guest's paper and the
    list disagree. A settled bill's row shows what was paid for it
    (`RoundedTotal`, 15c's); an open or owed one its total as now. The
    server sends it on `DayOrderResponse` and `PastBillResponse`, which
    carry `total` and `credited` and nothing of the rounding; the order
    panel's rows, the invoice's taxable value and the Z-report's round-off
    keep the exact figures. Read `docs/02-domain.md` (money) before it.
    The panel also gained the receipt's "Round off" row, so it adds up.
    **Done 2026-11-04 (ADR-464).**
- [x] **Task 16a - The KOT.** The number at double size, the table's name
  at double width and height, quantity first in uppercase, removals bold,
  delta tickets headed CHANGED or VOIDED, REPRINT, who sent it, "1 of 2"
  across stations. Split in three (2026-11-04): the ticket's face is the
  layout and what a send already knows; a change after sending is new
  jobs from events printing ignores today; a reprint is a new action, as
  nothing prints a sent ticket again (the print queue's retry is for a
  job that failed, and sends the same bytes). **Done 2026-11-04 (ADR-465
  to ADR-467).**
  - [x] **16a1 - The KOT's face.** The order's number at double size, the
    time beside it; the table by its name, never its id, at double width
    and height (TAKEAWAY or COUNTER where there is none); how it is
    served, the guests and who sent it (a guest's phone as Guest); each
    line quantity first, the dish in capitals at double height, a wrapped
    name hanging under itself; plain choices as typed, removals bold
    capitals, allergies louder (ADR-445, kept); the foot with the
    station, "2 items / 3 pcs" and, when one send went to more than one
    station, "1 of 2"; at 48, 42 and 32 columns, read back by `Replay`.
    **Done 2026-11-04 (ADR-465).**
  - [x] **16a2 - Delta tickets.** A line voided after its ticket was sent
    prints a ticket headed VOIDED at its station, the line and why (the
    till's reason in a cook's words, ADR-446); a note added after a send,
    on a sent line or on the order, prints one headed CHANGED at each
    station it touches, by the board's rule for CHANGED (ADR-446). None
    where the station has no printer. **Done 2026-11-04 (ADR-466).**
  - [x] **16a3 - REPRINT.** A sent ticket printed again on asking, from
    the till's order: an event that says who asked, and the copy headed
    REPRINT so it is not made twice. The print queue's retry of a failed
    job stays a retry, unmarked. **Done 2026-11-04 (ADR-467).**
- [x] **Task 16b - The logo on paper.** A 1-bit bitmap uploaded in the back
  office, printed as a raster above the name (ADR-079 revisited; `GS v 0`).
  Split in two (2026-11-04): the server stores, converts and prints it and
  the preview's answer carries it; the back office uploads it and draws it.
  **Done 2026-11-04 (ADR-468, ADR-469).**
  - [x] **16b1 - The logo on paper.** The venue's logo kept in the
    database, made on upload from a PNG or JPEG (transparency over white,
    scaled down to fit the narrowest paper, 1-bit by a threshold);
    `PUT` and `DELETE /api/v1/settings/receipt/logo`, and the logo in the
    receipt settings' answer; the builder's `GS v 0`, centred on the
    paper's dots; `Replay` reading it; printed above the seller's name on
    every receipt, bill, duplicate and credit note; the preview's raster
    line. **Done 2026-11-04 (ADR-468).**
  - [x] **16b2 - The logo in the back office.** The receipt settings'
    Logo: choose a file, see it as it prints, Remove; the preview drawing
    the raster line. **Done 2026-11-04 (ADR-469).**
- [x] **Task 17 - Back office shell and dashboard.** Header 56px, sidebar
  224px with the chord hints behind one "?", titles at 24px; the dashboard
  as "Today against last Thursday at this hour", Needs attention linking to
  the fix, sales by hour, how guests paid, open orders now, backup state in
  the sidebar. Split in three (2026-11-05): the frame is the shell's alone;
  the figures need a report of today so far against the same weekday last
  week at the same time, which the sales report (whole trading days)
  cannot give; Needs attention gathers what is wrong from five places.
  - [x] **17a - The frame.** The bar 56px; the sidebar 224px with no key
    chord on every row and one "?" at its foot that shows them all; the
    backup's state at the sidebar's foot for whoever may change it, in
    place of the dashboard's band, linking to Settings, Backup when it is
    not well; page titles at 24px across the back office; the script lines
    gone (a retired role). **Done 2026-11-05 (ADR-470).**
  - [x] **17b - The figures.** Today so far against the same weekday last
    week at the same time: net sales, bills, the average bill, guests and
    the busiest hour, from a report that cuts last week's day at this time
    of day and says so where there is no such day yet; the figures without
    icon circles; sales by hour, today's bars beside last week's; top
    dishes; how guests paid. The old tiles, Active tables, Staff
    performance and Quick actions go. **Done 2026-11-05 (ADR-471).**
  - [ ] **17c - Needs attention.** Problems before praise: a printer not
    answering, ingredients low or out, a dish sold out, a table waiting too
    long, each with what it means and a link to where it is fixed, and
    "Everything else is fine" under them; "Right now: 6 open orders worth
    X on 5 tables."; the sidebar's counts beside Inventory and Printers.
    Split in two (2026-11-05): four of the five are in reads the back
    office already makes (the printers' last jobs, the stock, the menu's
    sold-out marks, the day's orders, the devices and the backup); a table
    waiting too long is the kitchen's to judge, by each station's own late
    minutes, and no read the back office makes says it.
    - [x] **17c1 - From what is read already.** Needs attention in the
      dashboard's narrow column, in place of Low stock alerts: a printer not
      answering (an active printer whose last job failed or was given up),
      ingredients low or out, a dish sold out and when it is back, each a
      row with what it means and a link to where it is fixed, each for
      whoever may fix it; "Everything else is fine" under them, with the
      devices online and the last backup; "Right now: 6 open orders worth X
      on 5 tables."; the sidebar's counts beside Inventory and Printers.
      **Done 2026-11-05 (ADR-472).**
    - [x] **17c2 - A table waiting too long.** A read of the tables whose
      tickets are past their station's late minutes, by the rule the
      kitchen board and Expo already keep, and its row in Needs attention:
      "Table 3 has waited 37 minutes", with what is at the pass and what is
      held. **Done 2026-11-06 (ADR-473).**
- [x] **Task 18a - Back office: Menu, Inventory, Staff.** 44px rows, 13px
  cells, the editors without icon circles; the item editor's photo field
  explained by the till's setting. Split in three (2026-11-06), a screen
  each: the three are some 5,200 lines, each checked at three sizes, and
  the photo's line needs the till's setting in the menu editor's answer.
  - [x] **18a1 - Menu.** The back office's table at 44px rows and 13px
    cells (the shared table, and classes the screens' own tables take);
    the categories as 44px rows, the chosen one in ink, with no icons and
    no script line; the items' rows, the editor's title at 20px, its
    Choices and Kitchen and tax switch in ink, Add new item a secondary
    beside Save, the one primary; the photo field saying whether the till
    shows photos, from `till_photos` in the editor's answer, with the way
    to Settings, Till for whoever may change it; Choices and Stations and
    courses at the new density; the file dialogs' shared parts (the
    numbered step, the note, the summary's first line), which Inventory's
    two dialogs take as well. No retired role left in `menu/`.
    **Done 2026-11-06 (ADR-474).**
  - [x] **18a2 - Inventory.** The stock table at the new density, with no
    box icon on each row; the level's bar in its state's colour (ink is no
    state); the wastage card without its script line, its link in ink;
    the forms, the history and Recipes. No retired role left in `stock/`.
    **Done 2026-11-06 (ADR-476).**
  - [x] **18a3 - Staff.** The staff table at the new density, the
    initials at 32px, the chevron of the role shown in ink; the role
    panel's title, pills and switches; the forms. No retired role left in
    `people/`. **Done 2026-11-06 (ADR-477).**
- [x] **Task 18b - Back office: Settings, Devices, Printers, Floor, Audit.**
  The same density; the kitchen thresholds and the receipt fields where
  Tasks 13 and 15 put them. Split in three (2026-11-06): five screens,
  some 4,900 lines, each checked at three sizes. The kitchen thresholds
  are on Menu's stations card (Task 13c1), at the new density since 18a1
  (ADR-474); the receipt fields are Settings' and the printers form's.
  - [x] **18b1 - Settings.** The rail and every section (Venue with its
    payments and On the till, Tax and numbering, Shift, tips and receipt
    with the receipt's fields, logo and preview where Task 15 put them,
    Backup) at the new density, with no retired role left in
    `settings/`; the tax saves marking the menu editor's read stale, as
    the till's do since 18a1, so a tax class added here is in the item
    editor without a reload. **Done 2026-11-06 (ADR-475).**
  - [x] **18b2 - Devices and Printers.** Both tables on the shared table
    classes (ADR-474), their forms (the printer's paper of 80mm at 42
    columns where Task 15b2 put it) and pairing; no retired role left in
    `devices/` or `printers/`. **Done 2026-11-06 (ADR-478).**
  - [x] **18b3 - Floor and Audit.** The floor plan's editor and the table
    codes card, the audit log on the shared table; no retired role left
    in `floor/` or `audit/`. **Done 2026-11-06 (ADR-479).**
- [x] **Task 18c - Back office: Reports and Z-reports.** Reports at the new
  density; Z-reports as a list with the day's exports beside it and tips
  shared equally, by hours or to whoever took them; the owner's phone at
  390 wide gets a layout for every table (TECH-30); the bundle split by
  route (TECH-29). Split in four (2026-11-06): R2's layout is a screen of
  its own; "to whoever took them" is a fourth tip rule (even, by hours and
  by role weight exist), which is the domain's, the settings' and the
  pool's, not a look; Sales reports are three screens; and the phone and
  the bundle reach every screen.
  - [x] **18c1 - Z-reports and Tips.** R2: the list as the back office's
    table, and beside it the day chosen with its exports and its tips
    (pooled or not, and the way to pool them); the Z-report and the Tips
    screen at the new density. No retired role left in `reports/` or
    `tips/`. **Done 2026-11-06 (ADR-480).**
  - [x] **18c2 - Tips kept by whoever took them.** A fourth rule beside
    even, by hours and by role weight: each person keeps the tips on their
    own payments, nothing shared from anyone else's. The domain with its
    tests, the setting, the pool's preview and its words. **Done
    2026-11-06 (ADR-481).**
  - [x] **18c3 - Sales reports.** The overview, Items and inventory, and
    Staff at the new density; the range a button, not a pill (Audit's
    too). No retired role left in `sales/`. **Done 2026-11-06
    (ADR-483).**
  - [x] **18c4 - The phone and the bundle.** At 390 wide every back office
    table a layout that fits, nothing off screen without a cue (TECH-30);
    the back office bundle split by route (TECH-29). Split in three
    (2026-11-06). Measured at 390x844 on the scratch copy of the demo
    venue: no page scrolls sideways, but 20 tables are wider than their
    card and nothing says so. The five whose rows are acted on (Stock
    levels, Staff, Table codes, Printers, Devices) hide their state and
    their actions; the reports' (Sales four with the heatmap, Items and
    inventory three, Staff reports two, Audit's trail, the Z-report's
    five) hide their figures. The bundle is one 680 KB file, 195 KB
    gzipped, with no service worker.
    - [x] **18c4a - The scroll cue.** One shared box for a table wider than
      its card: a shade on each edge that has more beyond it, the first
      column held in place so a row keeps its name as it scrolls, and
      the box reachable by keyboard under its table's name. DataTable,
      every hand-written table and the Z-report's use it; at 390 nothing
      is off screen without the shade. **Done 2026-11-06 (ADR-484).**
    - [x] **18c4b - Rows you act on, at 390.** Stock levels, Staff, Table
      codes, Printers and Devices: the name, the state and the row's
      actions in view with no scrolling; what else a row says goes under
      its name or waits for a wider screen, and nothing is lost. Since
      18c4a their names are held as they scroll, but at 390 the held
      column is most of the box (Devices 278 of 356px, Staff 257), since
      each table's minimum width spreads its spare width into it. **Done
      2026-11-06 (ADR-485).**
    - [x] **18c4c - The bundle by route (TECH-29).** Each screen its own
      chunk, fetched when first opened, with a quiet line while it comes;
      a chunk that cannot be fetched (from away, the line dropped) says so
      with Try again, never a blank page. The first screen's script
      measured before and after. **Done 2026-11-06 (ADR-486):** 191.8 KB
      gzipped before the first screen, now 100.7 KB.
- [x] **Task 19 - The waiter.** Home without a greeting: "needs you" cards
  and every table at 768; the table detail and the bill on the new kit.
  Split in four (2026-11-06). The waiter is 13 files in `waiter/`, about
  2,100 lines, and 10 of them still draw in the first language (the serif,
  the retired numeral face, terracotta); the frame (`shell/WaiterNav.tsx`)
  and the order screen, the till's register in its waiter variant, are
  drawn already. The comps are W1 to W6 in `new-claude-design/mez Waiter
  Tablet.dc.html` (not in the repository; serve the folder and open
  `#W1`), each at 1024x768. W1's "needs you" cards are new work, not a
  restyle: three at most above the floor, food at the pass, a guest's
  phone asking to order and a table to clear, each one tap from its
  table; and its tables take the till's floor fills and words.
  - [x] **19a - The home (W1).** No greeting, script line, promo card or
    leaf; the till's words as a segmented control with counts, the search
    behind an icon; the "needs you" cards; each table a tile in the till's
    floor fills, Late and Wants to order as badges on its edge; all twelve
    of the demo venue's tables in view at 1024x768; the foot: Open orders
    with its count, and a takeaway order the primary. `WaiterHome.tsx`,
    `TableCard.tsx`, `waiter-logic.ts`, no retired role left in them.
    **Done 2026-11-06 (ADR-487).** The tiles are the till's own
    (`TableTile`), `TableCard.tsx` is gone, and the server says each
    table's food on the pass (`at_pass`).
  - [x] **19b - Seating and the table (W2, W3).** The seat sheet from the
    thumb's edge, ten number keys (10+ the last) and two buttons that say
    what happens ("Seat only", "Seat 4 and take the order"); the table
    course by course, each course's state (Served, Ready at the pass,
    Held with its Fire beside it), food at the pass as the one green card,
    the total with the GST in it, Print bill, Take payment, Move and Join
    as equals and Add to the order the primary. `SeatTable.tsx`,
    `TableDetail.tsx`, `TableDetailOrder.tsx`, `TableItems.tsx`,
    `OrderProgress.tsx`, `MoveTable.tsx`. **Done 2026-11-06 (ADR-488).**
    `OrderProgress.tsx` is gone; each course says where it stands.
  - [x] **19c - The bill (W5).** The lines and To collect on the left; how
    they are paying as four tiles (Card, UPI, Cash, Split), the tip as a
    segmented control (No tip, 5%, 10%, Other) said once, the amount to key
    on the card machine in the total's size with the tip in it, and a
    button that says what happened ("Card went through · mark paid").
    `WaiterBill.tsx`, `BillCollect.tsx`, `BillShares.tsx`. **Done
    2026-11-07 (ADR-489).** The tip is the payment screen's row (5%, 10%,
    15%, Custom; a second tap is No tip), so the till and the tablet
    offer the same; the left is `BillLines.tsx`; the foot is gone.
  - [x] **19d - The order's bar and the shift (W4, W6).** The waiter's
    bar under the order on the tablet; the shift as one card: the four
    figures in a row, tips by table as mustard bars against the largest,
    and End shift with the one sentence on what it does.
    `WaiterOrderBar.tsx`, `ShiftSummary.tsx`. With it no retired role is
    left in `waiter/`. **Done 2026-11-07 (ADR-490).** The bar is Back and
    the order's name over its guests and area; how it is served is chosen
    in the rail before the order opens; the waiter's frame carries the mark
    alone; the kit's test keeps `waiter/` clear of retired roles.
- [x] **Task 20 - The guest and setup.** The guest app on the one face
  within its budgets and the tokens, its structure kept; the setup wizard
  retuned, not redrawn.
  Split in five (2026-11-07). The one face is in already: the guest has
  loaded Geist alone since Task 2a (ADR-397), and the retired roles render
  as Geist and ink through their aliases; its build is 51.3 KB of its 60 KB
  of script and 18.1 KB of its 72 KB of fonts. What is left is each
  screen. The guest is 11 files in `guest/src/`, about 1,750 lines, with 48
  uses of a retired role in 8 of them; the wizard is 8 in
  `shared/screens/setup/`, about 1,950 lines, with 26 in 7, and green or
  terracotta where ink is the one action colour now. The guest's comps are
  G1 to G9 in `new-claude-design/mez Guest Ordering.dc.html`, each 390
  wide; the wizard's are S1 to S5 in `mez Setup.dc.html`, at 1366x768 (not
  in the repository; serve the folder and open `#G1` or `#S1`). The wizard already
  does what its comps ask beyond the look (Skipped never ticked, "Nothing
  came out", mez.local before the number, Add your menu last: SET-1 to
  SET-9), so its parts are the look alone. Not taken, since they are
  features and not a retune, and the server carries none of them: G1's
  venue photo and hours, G4's note for the kitchen, G6's progress per dish
  and the name of who accepted, G7's tip from the phone and its "My items"
  split; nor S1's steps down the left (the row is kept: retuned, not
  redrawn) or S3's four-digit PIN (it stays 6 to 8).
  - [x] **20a - Scan and choose (G1, G2, G3).** The landing led by the
    venue's name and the table, then the three things that happen (pick
    from the menu; the staff check it and send it to the kitchen; pay when
    you are ready, here or at the counter) and one Start ordering; the
    menu's one quiet Add per dish and "2 in cart" (ADR-396, which rejected
    a stepper on each card) on the tokens; a dish's choices as rows a
    thumb can hit, each extra at the right, and "Add · ₹230" that fits at
    360. `Landing.tsx`, `Problem.tsx`, `Menu.tsx`, `ItemSheet.tsx`, no
    retired role left in them. Checked at 360 and 390 wide. **Done
    2026-11-07 (ADR-491).** The steps say only what holds at every venue
    (`landingSteps`, tested): a phone's first order waits for staff, and
    the bill, not a way to pay, is promised; the toggles are the kit's
    `pillClass`; Popular is a quiet tag; a group's unmet hint is mustard,
    never red. The guest is 51.5 KB of 60.
  - [x] **20b - Send and wait (G4, G5, G6, G9).** The cart as "Your order",
    the tax said as it is ("Prices include GST" where they do) and that
    nothing is charged yet, and a button that says who gets it ("Send to
    the staff", with the one line on what they do next); the order placed
    with when it was sent and how long ago, the check on the connection in
    words, the round's state as the server has it, Order more and See the
    bill; to collect, the code readable across a counter and that it is
    paid. `Cart.tsx`, `Order.tsx` (with its strip), `Notice.tsx`. **Done
    2026-11-07 (ADR-492), with three of those words not taken:** the cart
    stays "Your cart" (the strip over it says "Your order" of the one
    placed), the button "Place order · ₹840.00" (G4's "Send to the staff,
    they check it" is false once a phone's order was accepted, where guests
    pay first, and to collect), and the tax "Prices include any taxes." (the
    guest is not told the venue's tax, nor whether it charges at the end).
    The order's state is a coloured line over a plain card (`orderTone`,
    tested), the steps in its colour; the code in plain figures with "Paid"
    to collect; the strip named in full for a screen reader, which heard
    "View" alone. The guest is 51.9 KB of 60.
  - [x] **20c - Pay and keep (G7, G8).** The bill for the whole table, the
    GST in its total, the split as it is (the rest, equal parts, an
    amount), UPI and Card as rows and Pay with the amount, and "Or just pay
    at the counter"; the receipt as the tax invoice it is (number, seller,
    GSTIN, the taxable value and the GST, the tip apart) under "Paid" and
    that the table is settled. `Bill.tsx`, `Receipt.tsx`. With it no
    retired role is left in `guest/`, and the kit's test holds it so; the
    two budgets measured against the figures above. **Done 2026-11-07
    (ADR-493).** No retired role is left in `guest/`, and the kit's test
    holds it so. The guest is 51.7 KB of 60 (51.3 before Task 20) and its
    fonts 18.1 KB of 72 (the same). The bill keeps its ways to pay as they
    are (online with the split, UPI to the venue's address): G7's tip and
    its UPI-or-Card rows are not taken; the receipt has no "Paid. Thank
    you!" over it, since a page opened weeks later by its link is no
    moment of paying. Payment received and staff told are green again (the
    old tint had turned grey); Pay by UPI wears the kit's button. The
    cart, the bill and the receipt share one Back (`BackButton.tsx`).
  - [x] **20d - Setup: the frame and the questions (S1, S2, S3).** The
    head without the small-caps line, the serif or the pale round; the
    steps' row in ink and the tokens (done, here, Skipped, and mez Cloud
    marked Optional before it is reached); the card's title a weight, its
    one primary in ink; the foot without the script line. The venue, tax
    and you steps as the comps word them where the words are better (the
    first invoice number shown, "A ₹190 coffee becomes ₹199.50").
    `SetupFrame.tsx`, `SetupWizard.tsx`, `steps.tsx`, `fields.tsx`.
    Continue in view at 1366x768 and 1024x768 (SET-4). **Done 2026-11-07
    (ADR-494).** Done steps are green with a tick, the step in hand ink;
    the printer as well as mez Cloud says Optional; each step's card asks
    a sentence ("Tell mez about the venue"). The coffee is taken
    (`pricingWords`, tested, in the profile's own currency); the first
    invoice number is not (the server cannot be asked before there is a
    venue, as the wizard's spec says). At the owner's question: a venue not
    registered for GST or VAT is pointed to No tax by its field's hint, since
    the guess in India and the UK picked the tax for it. Continue's foot at
    744 of 768 at most, at both sizes.
  - [x] **20e - Setup: the printer, mez Cloud, ready, and I had mez
    before (S4, S5).** `PrinterStep.tsx`, `CloudStep.tsx`, `ReadyStep.tsx`,
    `RecoverFlow.tsx` on the tokens: the numeral face gone from the
    address and the codes, Show a pairing code and every primary in ink.
    With it no retired role is left in `shared/screens/setup/`, and the
    kit's test holds it so. Skip for now and Add your menu in view at
    1366x768 and 1024x768. **Done 2026-11-07 (ADR-495), which finishes
    Task 20.** Each card's title at the title's size (the printer's asks
    "Your receipt printer"); the printer and venue cards as the till's
    choices; the address, codes and phone in Geist. "Show a pairing code"
    was the kit's secondary already. The kit's test now holds
    `shared/screens/setup/` clear, and its paths for the rest of `shared/`
    are right: a folder there could not be matched before. Every step's
    buttons in view, at 744 of 768 at most, at both sizes.
- [x] **Task 21 - Login and open shift.** The mark, the venue's name, the
  profiles and the pad on the canvas; the float count and its button in
  view at 768; nothing else.
  Split in three (2026-11-07). Sign in is shared by the till and the back
  office (`shared/screens/LockScreen.tsx`, `login/`, and the pairing
  screen beside it, `PairScreen.tsx`), about 620 lines with 21 uses of a
  retired role; opening the shift is four files in `terminal/src/shift/`,
  about 350 lines with 16. The comps are T01 (pair), T02 (sign in) and
  T03 (open the shift) in `new-claude-design/mez Terminal Floor and
  Shift.dc.html`, at 1366x768, and both change more than a look: T02
  drops the brand panel for one question over the profiles as cards and
  the pad in a panel of its own, and T03 counts the notes in a table with
  a keypad and the float and its button beside it. The close of the day
  (`CloseDayScreen.tsx`, `DrawerCounter.tsx`, `ClosingStock.tsx`,
  `ShiftClosing.tsx`, `OpenOrdersNote.tsx`, about 620 lines with 26 uses)
  was in no task; it is the other end of the same shift, drawn by T16 to
  T18, and is the third part here. Not taken, as features the server does
  not carry or a rule forbids: T02's "Signed in today" on each profile,
  its line on who opened the shift and with what float (a lock screen
  shows nothing of the drawer), and signing in on the fourth digit (PINs
  are 4 to 8, ADR-056); T03's "Matches the ₹3,500.00 left in last night"
  (the count is blind, ADR-094; the close says over or short only in its
  second step, once the count is in, as T17 draws it).
  - [x] **21a - Sign in and pair (T01, T02).** No brand panel, slogan,
    script line or arch: the mark, the venue's name and the day, one
    question ("Who's on the till?" on the till, the back office's own
    words there), the profiles as cards with their initials, name and
    role, as many as the space holds with the paging kept for more, the
    chosen one ink; the pad in its own panel with the chosen name over the
    dots, Login the twelfth key in ink; the connection and the time where
    T02 has them. Pair: one question, where the code comes from in three
    steps, the code field in Geist, Pair in ink. `LockScreen.tsx`,
    `BrandPanel.tsx` (gone), `ProfileTiles.tsx`, `LoginPad.tsx`,
    `PairScreen.tsx`, in both apps. Nothing scrolls at 1024x768, 1366x768
    or 1920x1080. With it the kit's test holds `shared/screens/login/`
    clear. **Done 2026-11-07 (ADR-496).** One question for every app,
    "Who's signing in?" (the screen signs in a waiter's tablet and the back
    office too); the profiles as cards in two rows (`profilesPerPage`,
    tested), the chosen one with the ink ring; the pad a rail wide with the
    chosen person over the dots and the time over it; Pair beside its three
    steps, the code's hint as the server reads it (O as 0, I or L as 1).
    The version went with the brand panel (the till's foot and Settings say
    it). `NoVenueScreen.tsx` came along, and the kit's test holds all of
    `shared/screens/`. Nothing scrolls at the three sizes, in either app.
  - [x] **21b - Open the shift (T03).** The notes and coins counted in
    rows (the face, how many, what they come to), the opening float at the
    total's size and Open the shift with the figure in it, both in view at
    768 without a scroll; the screen for someone who cannot open as it is,
    retuned; no leaf. The keypad only if it fits beside the rows at 1024;
    the boxes typed into stay either way. `OpenShiftScreen.tsx`,
    `ShiftNotOpen.tsx`, `ShiftStage.tsx`, `FloatCount.tsx`. **Done
    2026-11-07 (ADR-497).** The count in rows of 48px under one line naming
    the columns; the float at the total's size and "Open the shift with
    ₹3,300.00" in the card's sticky foot, in view at every size; no leaf,
    step label or tinted panel; "This shift" for "Tonight's shift". The
    keypad is not taken (the boxes take a keyboard and a tablet's own pad).
    All nine of INR's rows are in view over the foot at 768 high, each the
    box's 48px.
  - [x] **21c - Close the day (T16, T17, T18).** The drawer counted blind
    as the float is, the check and close with its open orders and closing
    stock, and the Z-report's arrival, on the tokens; the steps said as
    T16 to T18 say them. `CloseDayScreen.tsx`, `DrawerCounter.tsx`,
    `ClosingStock.tsx`, `ShiftClosing.tsx`, `OpenOrdersNote.tsx`. With it
    the kit's test holds `terminal/src/shift/` clear. **Done 2026-11-07
    (ADR-498), which finishes Task 21.** The steps named over each step's
    title (`CloseSteps`); the counter's columns in the open's words and the
    picked row in ink; "Counted so far"; Balanced green again; the closing
    stock and the counted screen a waiter sees retuned. T17's preset reasons,
    paid-out lines and "Closing will" list are not taken. Walked from opening
    a shift with ₹2,000 to a count of ₹1,900, its reason and the close.
- [x] **Task 22a - Device settings.** Text size (Compact, Regular, Large)
  and night mode for the till, kept per device with the kitchen's board
  preferences. **Done 2026-11-07 (ADR-499).** "Text size and night" in
  the profile's menu, a sheet whose choices are drawn and kept at once
  (`till-prefs.ts`, `mez.terminal.prefs`), `data-text-size` on the root;
  night for the whole till, the sign-in included; the kitchen's board on a
  till keeps its own night and Regular, and gives the till's back. Large
  broke the rail's head and cut the menu's search: the head holds Regular,
  the search is sized in em. Walked at 1024x768 and 1366x768 in each size
  and at night.
- [x] **Task 22b - Portrait and the narrow screen.** The orientation rule
  built: below 900px wide the register's rail is a sheet opened from a
  sticky bar (the count, the total, Send, Pay) that never scrolls away,
  the tender stacks its pad under the amount, the tables screen lists,
  the kitchen board runs two columns with the pass as a strip; below
  640px the one line and the way out. Checked at 800x1280 and 1280x800 on
  the till, the tender, the tables and the kitchen, and on the Android
  app turned in the hand (ADR-413 holds the layout at 130% font size; this
  holds it turned).
  Split in five (2026-11-07), after a walk of today's build at 800x1280,
  1280x800 and 600x960. At 1280x800 nothing runs past the edge. At
  800x1280 the top bar is 839px wide on every till screen (Till, Tables,
  Bills, Menu, Reports, Not printed, the connection, the clock and the
  profile), so the profile's button is cut off; the register keeps the
  rail at its 320px floor and the menu two columns of tiles; the tender's
  three columns leave its tip buttons 33px wide and "Amount to collect" on
  three lines; the floor plan fits; the kitchen's `--ticket` floor puts
  three 240px columns in 800. At 600x960 the page scrolls sideways (686px).
  The pass is a strip below 1280 already (ADR-450) and the table list
  drops Area below 1024 already (TBS-5). Each part is checked by eye at
  800x1280 and 1280x800 as well as 1024x768, 1366x768 and 1920x1080.
  - [x] **22b1 - The rule's variants, the top bar and the one line.** The
    two widths as named variants beside `short:` in `tokens.css` (below
    900px, below 640px; mind ADR-382's order); the top bar within 800
    with every pill, Not printed, the connection, the clock and the
    profile kept reachable; below 640px the terminal's bundle (the till,
    the sign-in, the pairing, `/pass` and the wall display at `/kitchen`)
    shows "Turn the tablet sideways, or open the back office" with the
    back office as a link, and nothing else. Walked at 600x960 and
    800x1280 on the till, the sign-in and the kitchen. **Done 2026-11-07
    (ADR-500).** Measuring the bar found it 178px past the edge at 1024
    too, with the server gone and a print failed. So it is measured, not
    set by width: it gives way in nine steps, least needed first, until it
    fits (`bar-fit.ts`; `terminal-shell.md` lists them), each a
    `fit-<step>:` variant beside `short:`. Online at 1024 it takes none;
    at 800 five, keeping "Not printed 2" and the clock. Below 640px
    `TooNarrow.tsx` lays the one line, a modal of its own, over the screens
    hidden under it; no key reaches them.
    The `upright:` variant waits for 22b2, its first use; the 640px width
    is a media query, since nothing is laid out below it. Walked at 1920 to
    700 wide online and offline, Regular and Large, both frames, and the
    one line at 600 and 639, with keys typed under it and a sheet open.
  - [x] **22b2 - The register upright.** The `upright:` variant (below
    900px) beside `short:` and `fit-*:`, mind ADR-382 and ADR-500's
    order. Below 900px the rail is a sheet
    opened from a bar at the foot (the count, the total, Send, Pay) that
    never scrolls away, and the menu takes the width; the sheets the rail
    opens (a line, a discount, a note, More) still open over it, and
    Pay leaves for the tender as now. `OrderScreen` serves the waiter's
    order too, so it gets the same; the waiter's table and bill screens
    are walked at 800 and fixed where small, else noted in `KNOWN.md`.
    Walked at 800x1280 from the first tap to Pay, and 1280x800 unchanged.
    **Done 2026-11-07 (ADR-501).** `upright:` in `tokens.css` and its
    twin for the code in `widths.ts`, held together by a test. Upright,
    the rail's foot is the bar (`RailFooter` with `summary`): the order's
    button, count and what it comes to, opening the rail as a sheet
    (`RailSheet`, 400px from the right, Close in its head), then Print,
    Send and Pay at 176px; the waiter's Save and Send to kitchen, its
    confirmation from the bar. One rail either way. At 800x1280 four columns
    and all 18 dishes; a line's sheet, the note and Send walked from the
    bar and the sheet; 1280x800 and 1024x768 unchanged. The waiter's table
    and bill fit at 800: nothing to note.
  - [x] **22b3 - The tender upright.** Below 900px the order's summary
    folds above, the amount over the pad, the tips at their full size;
    cash, card, UPI and split each walked at 800x1280 to the paid panel,
    and at 1280x800. **Done 2026-11-07 (ADR-502).** `PaySummary` folds to
    a strip (Back to order, where the order is, and its count and total on
    a button that opens the lines, discount, note and totals); the entry
    grid is one column, the pad under the amount and the tip at its widest;
    paid, the invoice and the paid panel share a row under the strip. At
    800x1280 cash, card, UPI and an equal split reached the paid panel
    with nothing past the edge and nothing to scroll, the tips 186px wide
    (33 before); 1280x800 as before.
  - [x] **22b4 - The tables and the kitchen upright.** Below 900px the
    tables open on the list (the plan still a choice) and the table's
    panel opens across the list; the kitchen board runs two columns with
    the pass as its strip, on `/pass` and the wall display, the expo
    board and the station choice included. Walked at 800x1280 and
    1280x800. **Done 2026-11-07 (ADR-503).** The tables open on the list
    until a view is chosen; the panel lies under the floor at 55% of the
    height, not over its right edge, where at 800 it hid the plan or list
    control and three tables. The ticket flow's `--ticket` is
    `calc(50vw-3rem)` upright: two 378px columns at 800 on `/pass`, the
    wall display and the expo board. The board's foot wraps (it ran past
    the edge at 800). The station choice was two across already. 1280x800
    as before.
  - [x] **22b5 - The Android app turned in the hand.** On `mez_tablet_33`
    (STATE has how), portrait and landscape at 130% font size (ADR-413):
    the till, the tender, the tables and the kitchen, and the turn itself
    in the middle of an order. What it finds is fixed here, which
    finishes Task 22b. **Done 2026-11-07 (ADR-504), which finishes Task
    22b.** The current debug app on a scratch AVD of the same Android 13
    image (`mez_tablet_33`'s own mez is the TLS spike's device owner and
    reaches no plain address), driven over CDP and turned with adb: a dish
    rung up sideways, turned upright to the bar, the order's sheet opened,
    turned sideways (the rail beside) and back (the sheet as it was), six
    turns and no reload; the tender upright and sideways, cash to the paid
    panel; the tables; the kitchen both ways. At 130% font size the page
    keeps 15px (`textZoom` 100). Nothing past the edge anywhere, nothing
    to fix: the app pads its frame by the system bars, so the bar and the
    sheet need no safe-area inset.
- [ ] **Task 23 - The audit again.** The walk of 2026-10-31 re-run at the
  same sizes plus 1280x800 and 800x1280, scores beside the 2026-11-01
  ones; `DESIGN.md` written by
  impeccable's documenter from the shipped build; the README's screenshots
  replaced.
  Split in four (2026-11-07). The re-run of 2026-11-01 (Phase 17 Task 33)
  filled a session at three sizes: about 940 screenshots and seven
  reviewers. This one walks five, about 1,500, and compares with both
  earlier runs, so the walk is in two halves, each about that run's size,
  each walked and reviewed in its own session (the scratchpad is not
  kept). The method is the first run's: one demo venue per surface
  (`mez setup -demo-menu`, GST India, GSTIN 29ABCDE1234F1Z5, prices
  inclusive), each on its own port and data directory, scripted Chromium,
  one reviewer per surface with its findings from both runs and the code,
  `impeccable` critique (Nielsen's ten, 0-4) and the technical audit's
  five dimensions (0-4). The record is a section of
  `docs/design/ui-audit-2026-10-31.md`, "Re-run, <date> (Phase 19 Task
  23)", and a third column in its scores table. `DESIGN.md` and the README
  come after, from the build the audit passed.
  - [x] **23a - The working screens.** The till (lock, register, tender,
    invoice), the tables, history, close of day and the waiter, and the
    kitchen, at 1366x768, 1024x768, 1920x1080, 1280x800 and 800x1280 (the
    one line at 600x960), by three reviewers. Phase 19's own is walked too:
    the daily number, Find with `/` and a shortcode, the tender's tabs,
    Fast Cash and the paid panel, Split by guest, the floor's six states,
    Print the bill, the pass, a dish done, Undo, the keys, the Expo
    station, the done drawer, text size and night. A guest order sent with
    a shift open, so the requests sheet (TILL-17, TILL-18, not seen on
    2026-11-01) is seen; a late ticket from a bar station's 6 minutes, or
    a kitchen's set down on the stations card, not by waiting out 20. The
    "Done when" fit numbers measured: 18 dishes and 7 lines at 1366, 12
    and 5 at 1024, the tender on one screen, 12 tickets at 1920 and 8 at
    1366, a ticket bumped from the keyboard, a sale held upright. The
    re-run's open P1s (TBS-21 with TILL-26, TILL-25) are scored as found.
    Three scores and the findings recorded; nothing fixed in the part.
    **Walked 2026-11-08 (ADR-505).** Till 29/40 (28 before), tables and
    waiter 28/40 (28), kitchen **26/40 (28)**; 626 screenshots, three
    reviewers; the till's fit numbers met, the kitchen's 1366 not (4 of
    8). 40 new entries: **TILL-35, a P0**, KDS-27 a P1, 14 P2, 24 P3; of
    the earlier 41, 16 fixed, 13 partly, 12 open. Two results hold the
    phase open, so their fixes come before 23b:
    - [x] **23a1 - Nothing paid goes unsent, a held course either
      (TILL-35, P0).** A counter sale with a later course (every demo
      cake is Dessert) closes on its payment with that dish unsent and no
      way to fire it: the settle sends what Send would and closes
      (`order.ToSend`, `closesWhenPaid`, ADR-383, which held that only a
      table has courses). The settle of a counter sale sends every line
      still unsent, every course, so nothing paid waits on a fire that
      cannot come (the kitchen's course chip tells it to hold the
      dessert); the till counts and names what goes ("2 items go to the
      kitchen with the payment, Dessert included") from the same rule.
      Domain tests for the send, the till's count tested; an ADR that
      amends ADR-383. Walked: coffee and a tart paid in cash, the tart on
      the kitchen as DESSERT, the order closed.
      **Done 2026-11-08 (ADR-509).** `order.ToSettle`: what Send would,
      then each later course's lines, a ticket a station and a course,
      ascending, with no course fired (nobody asked for it yet; the
      ticket's course is the kitchen's chip). The till counts and names
      it from `settlePlan`, under Pay and on the payment screen: "2 items
      go to the kitchen with the payment, Dessert included." Send is as
      it was. Walked on the demo venue: coffee and a Lemon tart paid in
      cash, the order closed, both sent, the tart alone on the Kitchen
      station's card as NEW and DESSERT.
    - [x] **23a2 - The kitchen holds two tickets a column at 768 (KDS-27,
      P1).** The kitchen scores below its 2026-11-01 28. The card's own
      bottom margin goes into the flow's gap (TicketFlow.tsx:201), and the
      chip row and the timer hold one line on a 241px card for Waiting,
      Late and a counter ticket past ten minutes, never by a type floor;
      measured back to 8 at 1366x768 and 3 at 1024x768 with those cards
      in. KDS-31 too, which costs the help heuristic: the keys said on the
      board (a line in the foot or the station's sheet) and in
      `docs/hardware.md`, and Enter with nothing picked bumps the oldest,
      so a bump bar's Bump key works. The "Done when" line's 12 at 1920
      becomes ADR-444's 8. The kitchen walked again at the five sizes and
      scored by the same rubric: 28 or more, recorded under 23a's section.
      **Done 2026-11-08 (ADR-506): the kitchen 28/40 again.** The margin
      was not the cause (Chrome drops it at a column's end); the cards
      had grown, a Late chip row and a counter ticket's timer wrapped, and
      a Preparing card's bar added 16px. Now the band, the button, the
      foot and the gaps give 10px back, the bar is the band's foot, the
      pass rail is 264 at 1366 (300) so "#0002 10:08" holds a row, and a
      band under 20rem drops the sender and the clock and says WAITING or
      LATE alone. A card is 311px calm, 314 Late: 8 at 1366 in any state,
      6 at 1280x800 (3 to 4), 3 at 1024, 8 at 1920, 6 upright. Enter with
      nothing picked moves the first in view; the keys are said on the
      station choice and in `docs/hardware.md`. The re-score's reviewer
      found KDS-38, a P1 of this part's own (Enter after a pick left the
      board readied another ticket), fixed and walked here; KDS-39, the
      fit's lack of slack under any band, is a P2 for later.
  - [x] **23b - The rest and the technical audit.** The back office (every
    screen and dialog, and the phone drawer at 390x844), the guest
    (390x844 and 360x740, its order and bill calls answered by
    `page.route` as 20b did) and the setup wizard (an empty data
    directory, offline, and at 390x844), at the five sizes where each
    applies; the technical audit over `web/`: `impeccable detect` with and
    without the project's config, the rendered rules, contrast, focus,
    the bundle budgets. Four scores and the findings recorded, then the
    section's head: how many of the 2026-11-01 entries are fixed, partly
    or open, and the new ones by priority.
    A surface below its 2026-11-01 score, or either P0 open again, holds
    the phase open: its fix is split in here as parts of their own,
    before 23c.
    **Walked 2026-11-08 (ADR-507).** The back office 29/40 (30 before),
    the guest 29/40 (31), setup 29/40 (34), the technical audit 16/20
    (17): **all four below**, so all four hold the phase open. Four
    reviewers at once, 672 screenshots, 15 rendered scans. 48 new
    entries: 2 P1 (SET-14, GST-25), 19 P2, 27 P3; of the earlier 33, 9
    fixed, 2 partly, 22 open. With 23a's, of the 2026-11-01 run's 74: 25
    fixed, 16 partly, 33 open; 93 new, 1 P0, 4 P1 (two fixed in 23a2),
    34 P2, 54 P3. The fixes, the P1s first; each surface's last part
    walks it again and scores it by the same rubric, under the audit's
    23b heading:
    - [x] **23b1 - Nothing the wizard tried stays an alarm (SET-14, P1).**
      A printer retired takes its unprinted jobs with it, and a job given
      up on can be cleared by a person, on the till's queue and the back
      office's, so a red "Not printed" means a receipt or a ticket a
      person must see to; the wizard's tries at a test page reuse the one
      printer they made, not "Receipt printer 2" and "3" (SET-23); a
      retired printer's last print does not read RETRYING (BO-42); Print a
      copy, a credit note and a Z-report with no printer say there is
      none to print on (BO-30, TBS-28). Tests for the queue's rules and
      the till's count. Walked: two test pages that do not answer, then
      Continue without it, and the till opens with no "Not printed".
      **Done 2026-11-08 (ADR-508).** A sixth job state, cancelled: let
      go, counted by no screen, gone from the list after two hours, still
      retried till then (migration 00070, which lets go what a venue
      already carries). A person's Cancel reaches a job given up on;
      retiring a printer lets its test pages go and stops the rest, moving
      it lets its test pages go; Retry takes the printer set up now; the
      till's pill counts receipts, tickets and Z-reports only, and offers
      no Retry on a test page. The wizard moves its one printer from
      address to address. A Z-report copy with no printer is refused in
      words; the till's credit note and close say there is no printer to
      print on (`receipt_printer`). Walked offline on an empty server: two
      addresses, one "Receipt printer", both pages Cancelled, the till
      quiet; a Z-report with no printer still lit "Not printed 1", and
      Cancel cleared it.
    - [x] **23b2 - The guest follows every order it placed (GST-25, P1).**
      The phone keeps each order of this visit, not the last: the strip
      and the order screen say each one's answer (a dish declined among
      dishes accepted, with Put these back), and each is asked after until
      it is done; the cart is shut while it is being placed (GST-26); "I
      have paid" is let go once the bill grows or a payment lands, and Pay
      by UPI stops being the primary after it (GST-17); a paid table reads
      paid, not "You pay when you are ready to leave" (GST-18); a lost
      order offers its dishes back (GST-30); the paid bill's receipt stays
      after a new order (GST-35). Logic tests; the bundle under 60 KB.
      Walked as 23b did: two orders from one phone, the first declined.
      Split in two (2026-11-08): the first is the guest's order hook, its
      storage, the order screen and the strip, and a walk with the till;
      the second needs the server's "told" (`PaidTold`, any open notice
      today) to know the amount and the bill it was told of, with its own
      tests. Both are walked; together they are more than a session.
      - [x] **23b2a - Every order of a visit (GST-25, P1).** The phone
        keeps the orders it placed at this table this visit, a list where
        it kept one (storage holds the list and reads the one an older
        page kept), each asked after at its own address until nothing more
        is coming, an answer that lands late dropped only for an order no
        longer kept. The order screen lists them, newest first, each with
        its own answer: a declined one with Put these back, a lost one
        (404) with Put these back and without "Waiting to be accepted"
        (GST-30). The strip says the newest and anything another needs
        the guest to see ("1 order declined"). The cart's steppers, "Add
        more dishes" and Back are shut while an order is being placed, so
        nothing is added that the order does not take (GST-26). Logic
        tests; the bundle under 60 KB. Walked as 23b did: two orders from
        one phone, the first declined at the till, the phone saying so on
        the strip and the order screen.
        **Done 2026-11-08 (ADR-510).** `visit-logic.ts` keeps the visit's
        orders, newest first, twelve at most, under the same key; each is
        asked after at its own pace by a two-second look, and a 404 marks
        one lost. The order screen is a card an order, named by its words
        and time; the strip names the newest and, on a second line, what an
        earlier one needs seen, in the loudest tone. The cart is shut while
        placing, and the order takes out of it only what it took. Each
        order's charge has its own key. Walked offline on a fresh demo
        venue at 390x844 and 360x740: a coffee, then three dishes while it
        waited (the cart shut, a tap on + adding nothing); the till declined
        the coffee; "Your order is with the kitchen" over "This order was
        not accepted" with Put these back, the strip in red "1 earlier order
        not accepted"; a reload, an older page's one order, and a 404 at T3
        reading "The venue no longer has this order". 53.0 KB of 60.
      - [x] **23b2b - The bill after "I have paid" (GST-17, GST-18,
        GST-35).** "Staff have been told you paid" holds only for the bill
        and the amount told: a later order that raises it, or a payment
        that lands, lets it go (`PaidTold` against the notice's amount and
        due, tested in the service and the API); once told, Pay by UPI is
        no longer the primary. A table whose bill is paid reads paid, not
        "You pay when you are ready to leave", on the order screen and the
        strip (GST-18). The paid bill's receipt stays reachable after a
        new order opens another bill: the phone keeps the bills of the
        visit, not the last (GST-35). Walked: I have paid, a later order,
        a part paid at the till, the rest by UPI, the receipt after a new
        order.
        **Done 2026-11-08 (ADR-511).** `PaidTold` holds only while the open
        notice was said of the bill as it is now, what it owes and what it
        comes to (migration 00071 keeps the total); said again of a changed
        bill, the same notice is told again, keeping its place, read inside
        the write. Once told, Pay by UPI is the secondary. An order's own
        address says `bill_paid`; a table's order whose bill was paid after
        it went keeps the kitchen's words and steps with "Your table's bill
        is paid." after them, the strip "· Paid", and no note under the
        orders (an order paid first is as it was). The phone keeps each bill
        it is told of, a list, and the bill offers each receipt: "See the
        receipt of your earlier bill". Walked offline on a fresh demo venue
        at 390x844 and 360x740: a coffee, I have paid, an Upma (told let
        go, the till "said 60, owes 150"), ₹60 at the till, I have paid
        again (the same notice, "said 90, owes 90"), the rest recorded, two
        cards "Paid, and with the kitchen" with the bill said paid, the
        strip "Sent to the kitchen · Paid"; the bill closed, a tart on a
        new bill, and the paid bill's receipt INV/26-27/000001 opened from
        it, a reload staying on it. 53.7 KB of 60.
    - [ ] **23b3 - What reaches the guest's phone (GST-28, GST-27).** The
      server sends a gzipped copy of each app's `.js`, `.css` and
      `.html` to a browser that asks for one (`compress/gzip`, made once,
      never per request), so what reaches a phone is what ADR-063's 60 KB
      counts; tested in `internal/api`. At a GST venue the guest's
      receipt is a tax invoice with its taxable value, as the paper is,
      the response carrying the figure. With GST-16 (a table that cannot
      order says so on the landing), GST-19, GST-21, GST-23, GST-29,
      GST-31 and GST-36. The guest walked again at 390x844 and 360x740 and
      scored: 31 or more.
      Split in three (2026-11-08): two server changes with their screens,
      a table's answer saying whether it takes orders (GST-16, the phone
      assumes every table does: `use-guest.ts`), five smaller fixes, and a
      walk scored by the audit's rubric are more than a session. GST-29
      (two ink primaries on a cancelled order) is already fixed: since
      23b2a a card that offers its dishes back takes the screen's one
      primary (ADR-510). The walk scored 30 (23b3c, ADR-514), so two more
      parts: the findings that hold it (23b3d) and the walk again (23b3e).
      The walk again scored 31 (ADR-516); its P1, GST-44, is one more part
      before the wizard (23b3f), done (ADR-517).
      - [x] **23b3a - What reaches the phone, and its receipt (GST-28,
        GST-27).** The server keeps a gzipped copy of each app's `.js`,
        `.css`, `.html` and `.svg`, made once (`compress/gzip`, never per
        request), and sends it with `Content-Encoding: gzip` and `Vary:
        Accept-Encoding` to a browser that asks for gzip, the plain file to
        one that does not; the page itself as well as its assets; tested in
        `internal/api`. At a GST venue the guest's receipt is a tax invoice
        ("Tax invoice", as the paper and the till's preview say) with its
        taxable value, the response carrying the figure the invoice's
        snapshot has; a bill of supply stays one; tested in the service or
        the API and in `receipt-logic`. Measured on a fresh build with
        `curl --compressed`: the guest's script and CSS on the wire against
        ADR-063's 60 KB. Walked: a GST venue's paid bill's receipt at
        390x844.
        **Done 2026-11-08 (ADR-512).** `static_gzip.go`: each bundle's text
        files listed once, each gzipped the first time a browser that takes
        gzip asks, under its own once, and kept; `Vary: Accept-Encoding` on
        both forms; fonts, pictures and what gzip cannot shrink as they are.
        The guest's receipt carries `taxable`, the invoice's own figure, and
        is named by `invoiceTitle`, moved to `shared/tax-words.ts`, as the
        till's preview is: "Tax invoice", then "Taxable value" before the
        taxes. Measured: the guest's page, script and CSS 55,221 bytes on the
        wire, from 188,928; the till's script 77 KB of 238, the back
        office's 83 of 261. Walked at a GST venue at 390x844 and 360x740:
        "Tax invoice", "Taxable value ₹142.86" and CGST and SGST of ₹3.57
        coming to ₹150.00. 53.8 KB of 60.
      - [x] **23b3b - The guest's smaller findings (GST-16, GST-19, GST-21,
        GST-23, GST-31, GST-36).** The table's answer says whether it takes
        orders now (no shift open, the bill being settled), and the landing
        and the menu say so before a cart is built, with the bill still
        reachable (GST-16, tested in `internal/api`); the bill reachable
        from the menu and the landing once the table has one (GST-19); the
        heading names the filter that is on (GST-21); the order screen has
        a way back (GST-23); a dish's sheet with choices made is not closed
        by a tap above it (GST-31, ADR-387's held form); one wording for
        a venue not reached (GST-36). Logic tests; the bundle under 60 KB.
        Walked at 390x844 and 360x740.
        **Done 2026-11-08 (ADR-513).** The table's answer says `ordering`,
        `not_ordering` ("closed", "settling") and `has_bill`, for the phone
        that asks: `TableOrdering` takes whether its session is the
        sitting's, since a bill paid in full rolls into a new one for that
        phone only (one rule, `rollsForNextRound`, for the landing and the
        round; parity tested against PlaceRound and AcceptRound). The
        landing, the menu (no Add), a dish's sheet and the cart (Place off)
        say so; the answer is read again on return and every 30 seconds
        while closed. Bill in the menu's bar and on the landing; the heading
        names the diets on; Back on the order screen; a dish's sheet holds
        a choice made; "Can't reach the venue" everywhere. And ADR-511's
        note corrected: a paid table's next order goes on a new bill.
        Walked offline on a fresh demo venue at 390x844 and 360x740. 54.4 KB
        of 60.
      - [x] **23b3c - The guest walked again and scored.** A reviewer of its
        own walks the guest as 23b did, at 390x844 and 360x740 and on a
        tablet and a laptop, offline, a real order accepted, declined and
        paid, and scores it by the audit's rubric: 31 or more, the guest's
        2026-11-01 score. A finding that holds the score below is fixed
        here or, if larger, split out; the record goes in the audit file.
        **Done 2026-11-08 (ADR-514): 30/40 Good**, one below. Walked on
        build cfc5725e at the four sizes, offline, a real order declined
        and another accepted, moved through the kitchen and paid in part
        at the till and the rest; 206 screenshots. Of GST-16 to GST-36, 15
        fixed and 6 open (GST-20, GST-22, GST-24, GST-32 to GST-34); new,
        GST-37 (P2) and GST-38 to GST-43 (P3). No heuristic reached 4:
        visibility is held by GST-37 and GST-39. Their fix needs its own
        walk scored by a reviewer that did not make it (ADR-507), so they
        are split out: 23b3d and 23b3e. The record is the audit file's
        "The guest again, Task 23b3c".
      - [x] **23b3d - An order dealt with goes quiet, and a bill out of date
        says so (GST-37, P2; GST-38 to GST-43).** An order whose dishes
        were put back is answered: the phone keeps that it was (with the
        order, read back as `placedOf` reads the rest), its card says the
        dishes went back to the cart and offers no second Put these back,
        and the strip no longer counts it; the strip also stops counting a
        declined, cancelled or lost order once the order screen has shown
        it. The strip's band is the newest order's tone, and what an
        earlier one needs is its own line, marked in its own: good news is
        never drawn in the danger band (GST-37). An order of an earlier,
        paid bill says its own bill is paid, not the table's, and the order
        screen tells which bill each order is on (GST-38). The bill read
        and failing says, after the order screen's wait (`checkNote`), that
        it may be out of date (GST-39). At a table being settled, a phone
        of no sitting is not promised a first order checked by staff on
        the landing or the bill (GST-40). The empty cart offers the bill
        only where the menu and the landing do (GST-41). The cart's refusal
        gives way to the table's note once the table takes no orders
        (GST-42). Two cards placed in one minute are named apart (GST-43).
        Logic tests in `visit-logic` and `order-logic`; the bundle under
        60 KB. Walked at 390x844 and 360x740: an order declined, put back,
        placed again and paid, the strip and the card at each step, and the
        bill offline.
        **Done 2026-11-08 (ADR-515).** Each kept order carries `back` and
        `seen`; `putBack` reads the visit as it stands, so a double tap puts
        the dishes back once, and the card then says "Its dishes went back to
        your cart." and offers nothing. A card counts as seen once 60% of its
        words (or of the screen) have been on screen while the page showed
        (`seenEnough`, an IntersectionObserver). The strip is two bands, each
        in its own tone, a newest order dealt with quiet; an earlier order to
        pay for is said until paid. "This order's bill is paid." and
        "Earlier bill · Paid"; the bill's out-of-date note; the landing's
        note in the steps' place and the bill's words promising no order;
        the cart's bill link, and its refusal let go once the table closes;
        "Order 2 · Placed at ...". A reviewer's findings are in. Walked
        offline on a fresh demo venue at 390x844 and 360x740, a card below
        the fold not seen until scrolled to. 55.1 KB of 60.
      - [x] **23b3e - The guest walked and scored again.** As 23b3c, by a
        reviewer of its own, on the build with 23b3d: 31 or more. A finding
        that holds it below is fixed here or, if larger, split out; the
        record goes in the audit file.
        **Done 2026-11-09 (ADR-516): 31/40 Good**, the guest's 2026-11-01
        score. Walked on build 22f4ed01 at the four sizes, offline, a real
        order declined and others accepted, moved through the kitchen and
        paid in part at the till and the rest; 252 screenshots, 225 states
        measured. Visibility 4, the rest 3. Of GST-16 to GST-43, 22 fixed
        and 6 open (GST-20, GST-22, GST-24, GST-32 to GST-34); all seven of
        23b3d's seen working. New: GST-44 (P1), a double tap that brings up
        the cart lands its second tap on Place order and places an order
        unread; GST-45 to GST-47 (P3). Nothing holds the score below, so
        nothing is fixed here; GST-44 is 23b3f, the P1 first (ADR-507). The
        record is the audit file's "The guest again, Task 23b3e".
      - [x] **23b3f - A tap carried onto Place order (GST-44, P1; GST-45 to
        GST-47).** A tap that brings up the cart (Put these back in my
        cart, View cart, Order this again) is not followed by an order the
        guest did not mean: the same finger's next tap, inside a double
        tap's reach of the cart appearing, does not place it, and a tap
        once the cart has been read places it as now (GST-44; the rule in
        `cart-logic`, tested). The strip's View opens the order screen at
        the earliest card it names, not at the top (GST-45). The empty
        cart at a table that takes no orders says the table's note, not
        "Add something delicious" (GST-46). I have paid lets go of
        "Telling staff" once told or refused, the bill read after (GST-47).
        Logic tests; the bundle under 60 KB. Walked at 390x844 and 360x740:
        the double taps 23b3e made (120 ms and 300 ms on Put these back
        with one dish, View cart with six, Order this again), each placing
        nothing, then Place order tapped once placing; the strip's View at
        three orders, the oldest declined; the empty cart at a closed
        table; I have paid offline. Not scored again: 23b3e made the
        guest's 31.
        **Done 2026-11-09 (ADR-517).** `tapPlaces`: Place order places
        nothing within 500 ms of coming on screen, timed by the tap's own
        `timeStamp`, and the next tap places.
        And the next screen is scrolled to its top as it is drawn, not in
        the tap's own handler: a fast double click's second had met the
        old screen scrolled under it, another card's Order this again
        (23b3e's "faster double click"); Order this again adds once a try.
        `stripOpensAt`: View opens at the first card the strip's second
        line counts, scrolled under the head and focused. The empty cart
        says the table's note and "See the menu"; I have paid lets go once
        answered, the venue's answer put on the bill (`withTold`). Walked
        on a fresh demo venue at 390x844 and 360x740: 24 double taps and
        clicks on the three ways to the cart, run twice, sent no order, the
        second over Place order in 6, 115 to 311 ms after the cart came up;
        Place order tapped once then sent one. The
        strip's View at T6 opened at the declined card; I have paid offline
        "Telling staff" about 35 ms. 55.4 KB of 60.
    - [x] **23b4 - The wizard at every size (SET-17, SET-18, SET-10).**
      `/setup` is let through the one line and walked at 390x844 and
      844x390; the sticky foot has an edge, and a step's last fields are
      not left under it (the taxes step's Menu prices, the venue step's
      Currency and Time zone); the test page's outcome lands above the
      foot with the focus on it (SET-10, SET-20); a notice is a card of
      its own height (SET-13); the step rounds, "I had mez before" and
      "Search again" 44px (SET-22).
      **Done 2026-11-09 (ADR-518).** The one line covers the till's and the
      kitchen's paths, not `/setup` (`linedAt`, tested). Stuck over the
      card, the row of buttons has a `line` hairline and the scroll cue's
      shade, and the page's room at its foot is the row's own height
      (`useFoot`). Continue, and Enter, reads on to a field not yet on
      screen before it goes on (`firstUnseen`, `read-on.ts`, tested; it
      fails open), and Enter goes on from a card choice. Answers
      from the server land above the row and take the focus their busy
      button let fall (`reveal.ts`); notices are their own height; rounds
      44px, the two buttons 48. The guest's CSS no longer scans
      `shared/screens`: 54.7 KB of 60. Walked on empty venues at 390x844,
      844x390 and 1366x768: from the GSTIN, Enter shows Menu prices, the
      year and the prefix, then goes on; "Sent" above the row, focused;
      the locked notice 330, 233 and 233px tall; the till's line back once
      the wizard is left at 390.
    - [x] **23b5 - The wizard's words and its second tab (SET-15, SET-16).**
      The invoice prefix saved as it is shown, in capitals, by the
      server's rule and tested; a second tab once the venue is made is
      told it is set up and offered Pair this device (whether a venue
      exists asked before the spent token, tested in `internal/api`);
      SET-11, SET-12 (the GSTIN's message says what is wrong; an address
      not on this network says so), SET-19, SET-21, SET-24, SET-25. The
      wizard walked again at the five sizes, 390x844 and offline, and
      scored: 34 or more.
      Split in three (2026-11-09): the words and the second tab, and a
      walk scored by a reviewer of its own, were one session (23b5a),
      which scored 31, three below. So two more parts, as the guest had:
      the findings that hold it (23b5b) and the walk again (23b5c). The
      walk again scored 33 (ADR-521), one below, so two more: what holds
      it (23b5d) and the walk again (23b5e), which scored 35 (ADR-523),
      above the 34: done.
      - [x] **23b5a - The words and the second tab, walked and scored.**
        As 23b5 above, and its walk.
        **Done 2026-11-09 (ADR-519): 31/40 Good**, from 29. The server
        keeps an invoice prefix in capitals (`prefixAsKept`, tested), one
        stored in small letters before kept until changed, and the wizard
        refuses before Create a prefix the server would refuse after it, 3
        at most under GST (6 for a January year). Create asks whether a
        venue exists before the spent token (tested in `internal/api`): a
        second tab is told Already set up, and Pair this device loads mez
        afresh. A GSTIN's refusal and a printer's address say what is wrong
        (`gstinProblem`, `networkAddressProblem`, tested); a server on this
        computer alone says so (`this_computer_only`, tested); a lost answer
        says to check mez on this computer; the lead, the currency and the
        year say what Settings cannot change; "Step N of 6" went; Done in
        words, `selectedRing`, Print a test page never grey, the time zone
        whole; no welcome over a notice that is not setting up. Walked by a
        reviewer of its own on 13 empty venues at the five sizes, 390x844
        and 844x390, offline (378 screenshots): of SET-10 to SET-25, 11
        fixed and 5 partly; new SET-26, SET-27 (P2) and SET-28 to SET-35
        (P3). The record is the audit file's "The wizard again, Task
        23b5a".
      - [x] **23b5b - What holds the wizard at 31 (SET-26, SET-27, P2;
        SET-28 to SET-35).** A refused field's words, and the printer
        step's "Pick the printer to test", land above the row: what is
        scrolled to and kept clear of the row is the field with its words,
        not the control alone, at 390x844 too, where the printer step's
        row is 208px (SET-26). A lost reply to Create is no dead end: the
        tab that sent it is given what it lost (its venue's pairing code,
        or a way to the till it can satisfy), or is told plainly that the
        venue is made and what to run, and offered no Pair it cannot use;
        the choice in its ADR, tested in `internal/api` (SET-27). Read-on
        reads what a step shows at once rather than a field a press, is
        not paid again on a revisit, and a list it stops at says how to go
        on (SET-28); a registration number is the profile's own, not a
        GSTIN carried into VAT (SET-29); the pairing code takes the focus,
        its expiry in view, "For one till" (SET-30); the computer-alone
        step speaks to this computer throughout (SET-31); the address
        breaks at its slashes (SET-32); I had mez before's words and focus
        as the rest's (SET-33); at 844x390 the head gives the card more
        and the field the focus is in is in view (SET-34); a bad port is
        told it is a bad port (SET-35). Logic tests; walked by the session
        that makes it at 390x844, 844x390 and 1366x768; not scored.
        **Done 2026-11-09 (ADR-520).** A refused field is brought clear of
        the row with its words (`revealField`). A lost answer to Create is
        given again to the attempt that made the venue, holding the token
        it spent, for as long as its first code lives, one Create at a
        time (`setup_again.go`, tested in `internal/api`): Try again goes
        on to the printer.
        Read-on brings the first unseen field to the top, knows a field
        shown by its label on a revisit, says why in the row, and Enter goes
        on from a list it stopped at and nobody has opened since; a
        registration is its profile's own; the code takes the focus, "For
        one till"; the computer-alone step speaks of a window here; an
        address breaks after its colons and slashes; I had mez before's
        words and focus as the rest's; below 480px tall the head is read,
        not drawn; a bad port told so. Walked by this session at 1366x768,
        390x844 and 844x390, and 1920x1080 and 1280x800 for the addresses
        and the lists: each finding seen fixed.
      - [x] **23b5c - The wizard walked and scored again.** As 23b5a's
        walk, by a reviewer that did not make 23b5b, at the five sizes,
        390x844 and 844x390, offline: 34 or more, the wizard's 2026-11-01
        score. A finding that holds it below is split out again; the
        record goes in the audit file.
        **Done 2026-11-09 (ADR-521): 33/40 Good**, one below. Walked on
        build c8e443f8 on 20 empty venues at the five sizes, 390x844 and
        844x390, offline (430 screenshots). Of SET-10 to SET-35, 25 fixed
        and SET-32 partly; new, SET-36 (P2) and SET-37 to SET-40 (P3).
        Split out again: 23b5d and 23b5e. The record is the audit file's
        "The wizard again, Task 23b5c".
      - [x] **23b5d - What holds the wizard at 33 (SET-36, P2; SET-37 to
        SET-40).** After a lost answer to Create, answers changed after it
        are never dropped without a word: either the questions are not
        offered back once the venue may have been made (Try again is the
        way on, and says the venue is made with the answers sent), or a
        Create whose answers differ from the venue's is refused in words
        an owner reads; the choice in its ADR, tested (SET-36). On a
        venue's network at 390 the address goes under its code and breaks
        after its colons and slashes (SET-37). A second test page at an
        address that did not answer says what the first did, Not printed,
        not "No answer yet" (SET-38). Enter in the printer's address prints
        the test page, as Enter in a field does on the other steps
        (SET-39). Create's stages and its failures take the focus as a
        step's arrival does (SET-40). Logic tests; walked by the session
        that makes it at 390x844 and 1366x768; not scored.
        **Done 2026-11-09 (ADR-522).** Create sent and not answered is
        `unanswered`: it says the venue may be made, and Try again, which
        goes on either way, is the one way on; Back to the questions only
        where the server answered (tested). A test page gives way to a
        newer one for its printer: sending one lets the earlier ones go,
        and one whose send fails while a newer one waits is let go as its
        failure is recorded (`printq.EnqueueTestPage`,
        `LetGoSupersededTest`; tested), never a receipt, never mid-send. At 390 an address goes
        under its code; Enter in the printer's address prints; Create's
        notices take the focus (`arrival`). Walked by this session at
        1366x768 and 390x844: each finding seen fixed.
      - [x] **23b5e - The wizard walked and scored again.** As 23b5c, by
        a reviewer that did not make 23b5d, at the five sizes, 390x844 and
        844x390, offline: 34 or more. A finding that holds it below is
        split out again; the record goes in the audit file.
        **Done 2026-11-09 (ADR-523): 35/40 Good**, above the 34. Walked on
        build da22e303 on 23 empty venues at the five sizes, 390x844 and
        844x390, offline (457 screenshots). Of SET-36 to SET-40, four
        fixed and SET-40 partly; SET-10 to SET-35 hold. New, SET-41 (P2)
        and SET-42 to SET-46 (P3), none a P1: they wait with the other open
        entries (`KNOWN.md`). The record is the audit file's "The wizard
        again, Task 23b5e".
    - [x] **23b6 - The back office's words and guards (BO-29, BO-31).**
      "Net sales" said as it is where the tax is in the price (BO-29);
      Retire on a printer confirms, and says what it was printing (BO-31);
      a role's switches held on leaving (BO-20); Add item's refusal in
      view and focused, the HSN rule in its hint, an empty Add a person
      flagged in full (BO-28, BO-25); the names one (BO-17, BO-24), the
      daily number or the date where `shf_` shows (BO-22); the pairing's
      port the server's (BO-37); BO-38, BO-39, BO-41.
      **Done 2026-11-09 (ADR-524).** A dish's margin is against its sales
      before tax, its total less its tax, and the items table says where
      Net sales carry the tax in the price (tested). Retire on a printer
      asks, saying what it prints. A role's switches are held, and another
      role asks first; its name as its pill says it. A refused item field
      is brought clear of the Save bar and focused, "Needed at this
      venue"; an empty Add a person is told of every field. "Floor plan",
      "Shifts, tips and receipt", "Add a person", "Online"; the Z panel's
      day, and files named by the day and the report; the pairing's port
      the server's; the slip's close with its own date; "Checked and
      fine:"; Tips' In a box, and no pool of no tips. Walked by this
      session at 1366x768 and 390x844; not scored: 23b7.
    - [x] **23b7 - The owner's phone (BO-32 to BO-36).** At 390x844 the
      range picker inside the screen (BO-32), the floor plan with the
      shared edge shade (BO-33), Settings' receipt fields inside their
      card (BO-34), the sign-in's pad in reach of a pick (BO-35), the row
      menus and table actions 44px under a coarse pointer (BO-36), the
      table heads tapped at 15px (BO-43); BO-40, BO-44. The back office
      walked again at the five sizes and 390x844 and scored: 30 or more.
      Split in two (2026-11-09): the fixes and a walk scored by a reviewer
      of its own are two sessions, as the wizard's were (23b5). The walk
      scored 30 (ADR-526), the back office's 30: done.
      - [x] **23b7a - The owner's phone, and the last of 23b's words
        (BO-32 to BO-36, BO-40, BO-43, BO-44).** As above: a panel that
        opens from a head's button kept on the screen; the floor plan in
        the shared box with a shade on each edge it scrolls past; a
        section's fields inside their card; the sign-in two across with
        a team of five on one page, and the pad brought into view as a
        profile is picked; row menus and small buttons 44px under a
        coarse pointer; a table that sorts headed in 15px labels; the
        bar's date and time as words, not a pill; Needs attention's icons
        without their tinted tiles; "Add a category" on one line at 1024
        and 1280. Logic tests; walked by the session that makes it at
        390x844 and 1366x768, and 1024x768 and 1280x800 for the rail;
        not scored.
        **Done 2026-11-10 (ADR-525).** A disclosure's panel is moved onto
        the screen as it opens (`nudge`, tested); the floor plan in
        `ScrollBox` with `hold={0}`, its near shade the box's own; the
        section's fieldset `min-w-0`; the sign-in two across under 640px
        over four rows (`profileRowsFor`, tested), the pad scrolled into
        view on a pick; `sm` buttons and row menus 44px under a coarse
        pointer; a sorting table's heads 15px labels; the bar's clock as
        words; Needs attention's icons bare; Add a category on one line.
        Walked by this session at 390x844 (touch, a coarse pointer),
        1366x768, 1280x800 and 1024x768: each finding measured fixed but
        BO-43's heads, which need sales the demo venue has none of.
      - [x] **23b7b - The back office walked and scored again.** As 23b's
        walk, by a reviewer that did not make 23b6 or 23b7a, at the five
        sizes and 390x844 (touch, a coarse pointer), on a demo venue with
        sales, a closed shift and tips: 30 or more, its 2026-11-01 score.
        A finding that holds it below is split out again; the record goes
        in the audit file.
        **Done 2026-11-10 (ADR-526): 30/40 Good**, from 29, level with the
        30. Walked on build 6c0cad63 at the five sizes and 390x844, on 23b's
        venue with a second shift closed with tips (318 screenshots). Of the
        earlier findings, 26 fixed and BO-42 partly; BO-4, BO-19 and BO-26
        open. New, BO-45 (P2) and BO-46 to BO-55 (P3), none a P1: they
        wait with the other open entries (`KNOWN.md`). The record is the
        audit file's "The back office again, Task 23b7b".
    - [x] **23b8 - The kit again (TECH).** A dialog taken away open gives
      the focus back (`useDialog`, TECH-32), and the kitchen's Start keeps
      it on the card (TECH-38); a field's edge at 3:1 against white and
      the canvas, its own value in `tokens.md` and `tokens.css` with its
      ADR (TECH-33); the five native checkboxes into the kit (TECH-34);
      the hand-written focus rings to `focusButton` and `focusField`
      (TECH-35); the retired roles out of the code (TECH-36); TECH-11,
      TECH-27, TECH-31; the Expo card's stage rule in the detector's
      config and its stale reason corrected (TECH-37, the machine's own
      config). The technical audit run again: 17 or more.
      Split in three (2026-11-10): what the kit does, what it is spelled
      in, and the audit run again by a reviewer of its own are three
      sessions. The audit again scored 18 (ADR-529), above the 17: done,
      and with it the last of 23b's parts.
      - [x] **23b8a - What the kit does (TECH-32, TECH-38, TECH-11,
        TECH-27, TECH-31; BO-46).** A dialog taken away open gives the
        focus back to where it was; a dialog's field that asks for the
        focus has it, not the close X, and a form dialog opens on its
        first field (BO-46, `useDialog` too); the kitchen's Start keeps
        the focus on its card; the connection's live region says its word
        alone, not each second of a countdown; the three tab lists wired
        as tabs (arrow keys, one stop, `aria-controls`, a panel), Tables'
        and the waiter's home's h1; the browser's own ring gone from the
        search's Clear, the connection's Retry now and the pairing's link.
        Logic tests; walked by the session that makes it by keyboard at
        1366x768; not scored.
        **Done 2026-11-10 (ADR-527).** `useDialog` gives the focus back to
        where it was when a dialog is taken away open, and to a
        `data-autofocus` field as one opens; `FormModal` opens on its first
        field. The kitchen's action is `aria-disabled` while one runs. The
        connection's live region is its word. `tabList` (from
        `radioGroup`'s mover, `tabIds`, tested) on the floor's areas, the
        till's Orders and the waiter's order views, each with its panel;
        an h1 on Tables and the waiter's home; `focusButton` on the three.
        Walked by keyboard at 1366x768 on the back office, the till and
        the kitchen: each finding seen fixed.
      - [x] **23b8b - What the kit is spelled in (TECH-33 to TECH-37).** A
        field's edge at 3:1, its own value in `tokens.md` and `tokens.css`
        with its ADR (TECH-33); the five native checkboxes into the kit
        (TECH-34); the hand-written focus rings to `focusButton` and
        `focusField` (TECH-35); the retired roles out of the code
        (TECH-36); the Expo card's stage rule in the detector's config
        (TECH-37, the machine's own). `make check` and `make build-web`
        pass with every class rendering; walked at 1366x768 and 390x844;
        not scored.
        **Done 2026-11-10 (ADR-528).** `line-field` (#8F877A, #857D72 at
        night, 3:1 on every ground, tested) on every field; the kit's
        `Checkbox` for the six native boxes; 65 rings written by hand to
        `focusButton` and `focusField`, ten deliberate variants left;
        `attention`, `font-serif`, `font-mono`, `font-script` and
        `shadow-action` out of the code with their aliases, the kit test
        watching every folder, and the menu's search the kit's
        `SearchField`; the detector's root config waives the Expo card,
        its stale reasons put right. Walked at 1366x768 and 390x844.
      - [x] **23b8c - The technical audit run again.** As 23b's, by a
        reviewer that did not make 23b8a or 23b8b, over all of `web/`:
        17 or more, its 2026-11-01 score. A finding that holds it below
        is split out again; the record goes in the audit file.
        **Done 2026-11-11 (ADR-529): 18/20 Excellent** (a11y 3, perf 4,
        theming 4, responsive 3, integrity 4), from 16, above the 17. Run
        on build c11a4fd2 over the till, the kitchen, the back office and
        the guest at six sizes (75 screenshots, 33 keyboard walks, 19
        contrast sweeps). Ten earlier findings fixed, four hold, TECH-32
        partly; new, TECH-39 (P2) and TECH-40, TECH-41 (P3), none a P1:
        they wait with the other open entries (`KNOWN.md`). The record is
        the audit file's "The technical audit again, Task 23b8c".
  - [x] **23c - DESIGN.md.** impeccable's documenter
    (`impeccable-documenter`, to its `reference/document.md`) writes
    `DESIGN.md` and `.impeccable/design.json` at the root from the shipped
    build (`tokens.css`, the preset, the primitives, the screens), given
    the till's and the kitchen's direction contracts and `PRODUCT.md`.
    Both stay on this machine, ignored as ADR-381 has them; the
    repository's record stays `docs/design/tokens.md`. Where the two
    disagree the build decides: `tokens.md` is corrected to it, or the
    build is, and each disagreement listed. Nothing the craft floor
    refuses is written into it as a rule. To commit `DESIGN.md` instead
    overturns ADR-381's line: the human's choice (STATE, Open questions).
    **Done 2026-11-11 (ADR-530).** Both written by the documenter and
    ignored. Nineteen disagreements with `tokens.md`, each read in both:
    three settled in the build (`accent-tint` folded into `selected`,
    `text-hero` and the `accent` chip tone gone, the kitchen's chip
    vocabulary in the board's words), fifteen in `tokens.md` (weights,
    line heights, the kitchen card's chips, padding, rings and pass, the
    foot's 56, mustard and ink where the build sets them, the green
    Change), and the till's pills in neither: the rule stands, the build
    is to move (ADR-428), and the sheet names them.
  - [x] **23d - The README's screenshots.** `docs/img/till.png` (1366x900,
    the first language, Phase 12) replaced from a demo venue on a fresh
    build: the till at 1366x768 with a takeaway order of three lines, and
    the kitchen board at 1920x1080 added under it, each with alt text
    saying what it shows and under 200 KB. The plan's GIF
    (the redesign's move 1) is not taken. Then the phase's "Done when"
    read line by line against the record, `make build-web` and
    `mez-cloud`'s build, which finishes the phase.
    **Done 2026-11-11 (ADR-531).** `till.png` (129 KB) and `kitchen.png`
    (185 KB) from build 7e2f7164, with alt text. Every line of "Done
    when" met: the till's fit measured here (18 and 7 at 1366, 15 and 7 at
    1024, the tender on one screen), the rest by the record; `mez-cloud`
    builds. New: TILL-50 (P3), 6 lines at 1366 when the note under Pay
    names a later course. **Phase 19 is done.**

## Done when
- At 1366x768 the demo till shows 18 dishes and 7 collapsed order lines;
  at 1024x768, 12 and 5; the tender fits one screen.
- At 1920x1080 the kitchen shows 8 three-line tickets with the pass
  beside them (12 as planned; 8 measured at the type's floors, ADR-444,
  ADR-506); at 1366, 8; a USB keyboard bumps a ticket.
- A tablet held portrait (800x1280) sells: the rail as a sheet, the total
  and Pay always in view, the kitchen in two columns; a 600px-wide screen
  says to turn the tablet rather than squeezing.
- A paid bill carries the FSSAI number, the rate column and a QR.
- The audit's re-run scores every surface at or above its 2026-11-01
  score, with the two P0s still closed.
- The guest bundle is under 60 KB and its fonts under 72 KB; `make check`
  and `make build-web` pass; `mez-cloud` builds; `DESIGN.md` exists.
