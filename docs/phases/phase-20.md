# Phase 20 - Ready to be left alone at a cafe

## Goal
Everything the end-to-end audit of 2026-11-16 found is fixed, decided or
written down as left out, and the audit run again comes back clean: no P1,
no P2 that costs a cashier money or an owner their data. Then a beta the
venue can trade on without the developer in the room. The audit, with every
finding's evidence and cause, is `docs/e2e-audit-2026-11-16.md` (ADR-537).
Read the entry a task names there, and nothing else of it.

## Depends on
ADR-537 (the audit and how it was run). ADR-083 (a refund on an invoiced
bill is a credit note), ADR-377 and ADR-482 (cash rounding, and the credit
note on a rounded bill that waited on a decision), ADR-257 (the negative
choice, "noted and not changed"), ADR-261 (the tip ceiling), ADR-384 (open
orders carried over a close), ADR-385 (the trading day), ADR-431 (daily
order numbers). The invariants in `CLAUDE.md`: this phase changes how some
money is rounded and credited, so `docs/02-domain.md` is read first by
every task in "Tax documents and money".

## Where the code lives
`internal/domain/order` (credit plan, settle, totals), `internal/domain/money`
(rounding), `internal/domain/zreport`, `internal/service/order`,
`internal/service/shift`, `internal/service/firstrun`, `internal/db`
(migrate), `internal/backup`, `cmd/mez`, and the three apps under `web/`.
The audit's scripts are in `build/dev/sim/` since Task 1 (ADR-538 to
ADR-543): `make sim`, `make sim-upgrade FROM=`, and a lab for a hand walk.

## What stays true
- **Correct before convenient.** No task here loosens a check that the
  audit showed holding: one invoice per bill, gapless numbers, a blind
  count, an approval by someone else, a frozen invoiced bill.
- **A change to money has a test in the same task**, table-driven, in
  `internal/domain`, and the audit's own check for it is run again.
- **Each fix is seen**: in a browser at the venue's sizes for a screen, on
  the stand-in printer for paper, in the simulation for a number.
- **A decision that is the owner's or their accountant's is asked, not
  taken**: Tasks 2, 4, 5, 13, 15, 18 and 35 each open with an ADR that says
  what is recommended and why, and wait if the answer changes a tax
  document.

## Tasks

### Prove it again

- [x] **Task 1 - The audit's simulation, in the repository.** `build/dev/sim`
  (or `web/scripts`, wherever a Node script with no dependencies sits best):
  the client, the order audit, the ledger and the Z-report check, the
  scripted Monday, the multi-day run, the tax profiles, the upgrade test,
  the stand-in printers, the lab maker. A movable clock as a real,
  dev-only option (a build tag or a flag refused outside loopback, ADR
  first) in place of the overlay. No path of the developer's PC in it.
  `make sim` runs Monday and the multi-day run against a scratch venue and
  fails on any finding.
  Split in four (2026-11-16): the harness at `D:\tmp\mez-e2e` is about
  2,400 lines of scripts, a clock swapped into twenty files by an overlay,
  and a browser driver that loads playwright-core from the developer's own
  npm folder; bringing it in is more than a session. The clock goes first,
  since every scripted day runs on it. Every service already takes a clock
  (a `Clock` interface or a `Now` option, nil for the PC's), and
  `cmd/mez/main.go` builds them all with the default; no SQL reads the
  wall clock, so one clock handed down from `cmd/mez` is the whole change.
  - [x] **1a - The movable clock, ADR first.** ADR-538 (recommended: a
    `devclock` build tag that `make build`, `make dist`, the release
    workflow and the installer never set; the binary built with it reads
    `MEZ_DEV_CLOCK_FILE` (an environment variable, not a flag, so that
    `setup`, `pair` and the server agree), a file of seconds ahead of the
    PC's clock re-read at most every 100 ms, refuses to start unless
    `-listen-addr` is loopback,
    refuses an offset smaller than the last one read, and reports its
    version with `+devclock` in the start-up log and `/api/v1/health`, so
    a sim binary cannot pass for a release). One
    clock made in `cmd/mez` and given to every service, the API, staff and
    device sign-in, the print queue, and the commands that take a time
    (`setup`, `unlock`, `reset-pin`): the overlay's twenty files are the
    list. Tests: the clock moves and does not go back; the default build
    has no such flag; a wildcard or LAN address is refused. `make
    sim-build` makes `bin/mez-sim`.
  - [x] **1b - The client and its books.** `build/dev/sim/`, Node with no
    dependencies: the client and its actors, the till, kitchen and phone
    helpers, `audit(order)` that works every total out again, the ledger
    and `checkZ` that hold a Z-report or sales report to the simulation's
    own count, what the owner sets after the wizard (`configure`), and the
    stand-in printers. A venue maker that makes a configured scratch venue
    with no browser: `mez setup` with its flags, `mez pair` for each
    device, the sim binary on a free loopback port with its clock file.
    Every path from an argument or the OS's temp folder; nothing of the
    developer's PC.
  - [x] **1c - Monday, the days after, and `make sim`.** The scripted
    Monday and the multi-day run (midnight, the 04:00 day start, 1 April,
    every report and export) on 1b's venue. The findings the audit already
    has are listed in `build/dev/sim/known.json` by the audit's ID and the
    task that clears it; `make sim` builds the sim binary, makes a scratch
    venue, runs both, and fails on a finding not on the list and on a
    listed one that no longer shows, so the task that fixes it takes its
    line out. Not in `make check`: how long it takes is measured and
    written in `build/dev/sim/README.md`, with how to run one day alone.
  - [x] **1d - The rest of the harness.** The five tax profiles (into
    `make sim`), the probes (thirty sales at one instant, long bills), the
    upgrade test (from a release binary named by path, every bill the same
    money after as before), the lab maker and the browser driver for hand
    walks (Chromium and playwright-core found or named by a flag, never a
    path of the developer's PC), and the walkers' brief beside them; the
    API cheat sheet brought in or left out, with the reason. The audit's
    and ADR-537's "until Task 1" lines answered, and the overlay retired.
    Split in three (2026-11-16): about 1,000 lines of scripts in three
    pieces that share nothing but the client, each with its own problem to
    solve: the profiles keep their own small client and five demo-menu
    venues, and need the inclusive-tax check by rate that `audit` lacks
    (the README's first gap); the upgrade test needs a release binary and
    leans on `dbcheck.py` (Python, which nothing else needs); the hand
    walks load playwright-core and Chromium from the developer's own
    folders and make labs from snapshots. The run's pieces go first.
    - [x] **1d1 - The tax profiles and the probes, in `make sim`.**
      `profiles.mjs` onto `lib.mjs` and `pos.mjs`: GST with tax inside
      the price, the composition scheme, UK VAT, US sales tax and no tax,
      each a venue from `mez setup -demo-menu` with its profile, a short
      day with discounts, voids and credit notes, every order through
      `audit` and the close through `checkZ`. `audit` learns the tax by
      rate when tax is inside the price, and the README's gap closes.
      `probes.mjs` (thirty sales at one instant, a long bill, a bill that
      comes to nothing, cash on the half rupee) runs on the venue after
      the days. Each is a stage of `make sim` (and runs alone); their
      findings the audit has go in `known.json` (EC-2 to Task 3, EC-7 to
      Task 5, ES-1 to Task 28); the run's time measured again.
    - [x] **1d2 - The upgrade test.** `upgrade.mjs --from <a release
      binary>`: a venue made and traded on the old binary, the sim build
      started on the same data mid-shift, every bill the same money after
      as before, the shift closed and its Z-report held to the books.
      `make sim-upgrade FROM=<path>`, not in `make sim` (no old binary in
      a clone). What `dbcheck.py` holds is checked through the API or by
      a Node script on a copy of the database, or left out with the
      reason; no Python. EO-1 and EO-2 are listed for Tasks 8 and 9.
    - [x] **1d3 - The hand walks.** The lab maker (a lab from a venue
      folder `sim.mjs --dir` kept, at a time given, on its own ports and
      printer set), the browser driver (`pw.mjs`, `do.mjs`: Chromium and
      playwright-core found, or named by a flag or an environment
      variable, never a path of the developer's PC; none in the repository's
      dependencies), and the walkers' brief (`LAB-GUIDE.md`) beside them.
      The API cheat sheet brought in or left out, with the reason; the
      audit's one-off scripts (`patch*.py`, `apply537.py`, `wizard*.mjs`)
      left out, with the reason. The audit's line 88 and ADR-537's "until
      Task 1" answered by a new ADR, the overlay retired, and
      `D:\tmp\mez-e2e` no longer needed to re-run the audit.

### Tax documents and money

- [x] **Task 2 - A credit note on a bill rounded in cash (EC-1, P1).** The
  decision ADR-482 waited on, now forced by the audit: a part credit is
  refused too. Recommended: what the guest is owed back is worked out
  without the bill's round-off, so a part credit refunds its own total;
  a credit that takes the bill to nothing refunds what was paid, and the
  round-off is booked back on the credit note (its own line on the paper,
  its own row in the Tally voucher). The owner asks their accountant; the
  ADR records the answer. Domain tests for rounded down, rounded up, part,
  full, two credits in a row, a credit after a payment void; the audit's
  S12 and the soak's 21 refusals run clean. The till's words for a refusal
  that is left say what the cashier can do (ET-17).
  Split in two (2026-11-16): the fault is the rounding worked out again
  once a credit stands, and mending it changes no tax document; booking
  the round-off back on a credit note does, and waits on the accountant.
  - [x] **2a - A credit refunds its own total.** ADR-544, with the
    accountant's questions. A credit note carries the bill's rounding
    (`bill_rounding`) and it stands from then on, so a part credit on a
    bill rounded either way refunds its own total to any payment (a note
    issued before keeps the old rule, so stored streams project); a credit
    past what was paid (the whole of a bill rounded down) is refused
    before it takes a number (`credit_over_paid`), and the till's words
    say to refund what each payment has left by amount. Domain, service
    and API tests; S12's known line out; a probe for the soak's refusals.
  - [x] **2b - The whole of a rounded bill, at the accountant's word.**
    Recommended (ADR-544, 4): a credit that takes the bill to nothing
    refunds what was paid and books the round-off back on the credit
    note, a "Round off" line on the paper and a row in its Tally voucher,
    rounded down or up; the tax register's credit note value as printed,
    if the accountant says so. Then the refund sheet's Full refund goes
    through on a bill rounded down, and CN-ROUNDED-FULL's known line comes
    out. If the answer is that the round-off stays with the venue, the
    task is the words and the ADR's record of it, and the known line
    stays with no task and that reason.
    Done 2026-11-28 (ADR-695), on the recommended option at the owner's
    word of 2026-11-26, the accountant's to confirm: the note that takes
    the bill to nothing carries `round_off`, gives back all that was paid
    and prints "Round off" above its CREDIT as refunded; Tally books it on
    the other side from the invoice, the register values the note as
    printed, the Z-report's rounding is undone with it. A note that gives
    nothing back (the rest of a bill given back by amount before) names
    no payment. Walked at 1366 and 1024 in `D:\tmp\lab-2b`; the shift
    closed with its balance at nothing.
- [x] **Task 3 - CGST equals SGST on every credit note (EC-2, P1).** An
  amount credit works out each rate's tax once and halves it (the odd
  paisa handled the way an invoice's is), not each component scaled on its
  own. Tests over the audit's eight amounts; the tax register and Tally
  file for a credit note checked.
  Done 2026-11-16 (ADR-545), the way an invoice does it: each component
  worked out on its own from the same figure, one rule for units and
  amounts, and the line's tax their sum, so CGST and SGST are equal by
  construction and no odd paisa is left to hand out; the old planner split
  a scaled sum. No line is left with more tax than value.
  Tests over the audit's amounts and every amount of two bills; the
  register and the Tally voucher of a ₹200 note read 15.25 each.
- [x] **Task 4 - A choice that takes money off (EC-3, EB-5, P1).** ADR
  first: either the projection lets a choice be below zero as long as the
  line is not (recommended, since the import, the editor and the hint all
  promise it), or the editor and the import refuse it. Whichever: the
  till's menu and the back office agree, and a choice already saved below
  zero is handled by a migration or shown as unsellable with a reason.
  Split in two (2026-11-17, ADR-546): the recommended rule, and the sale
  (EC-3, P1), change the projection, the menu and two sheets; the back
  office's comparison (EB-5, P2) touches every menu write.
  - [x] **4a - A choice below zero sells; a line below zero does not.**
    The projection takes a choice of any price and refuses a line whose
    dish and choices come below zero for one (`line_below_zero`); the menu
    refuses the same pick first, in words; every choice is on the till's
    and the guest's menus; both sheets print a choice that takes off
    ("-₹20.00") and keep Add shut, saying why, while the choices come below
    zero, and a tap whose defaults do opens the sheet. A choice saved below
    zero before sells now with nothing migrated. Domain, menu, database,
    API and web tests; S4's known line out; walked on the till at 1366 and
    1024 and on a guest's phone.
  - [x] **4b - The back office compares a choice with its dishes (EB-5,
    P2).** A menu write (a group saved, a dish's price, the groups a dish
    offers, an import, a group brought back) is refused when it leaves a
    dish that can be rung below zero, the least its groups' bounds allow,
    and it could not be before, naming the dish and the choices; checked
    before and after the write in its transaction, so a menu already
    holding one is not stopped from other edits (ADR-546, 4). The editor
    shows the refusal on the group's choices, a dish's price or its
    groups; an import says it. Tests over each write; EB-5's -500 picked to
    start refused in a lab.
    Done 2026-11-17 (ADR-547): a dish's floor is the cheapest each group
    must take and every choice below zero it may, and a write that takes
    one below zero, or further below, is refused in its transaction, named
    and on its field; a probe in `make sim` tries EB-5's save.
- [x] **Task 5 - Cash on the half rupee (EC-7).** ADR: cash rounding takes
  its own rule (half up, the practice in India) as a venue setting beside
  the step, banker's rounding staying everywhere else. The order keeps the
  rule it opened under, as it keeps the step.
  Done 2026-11-17 (ADR-548): half up unless the venue chooses half to even
  on the Invoice numbering card, beside the step; `order.opened` carries the
  rule, and an order opened before keeps half to even. The probe's ROUND-HALF
  is gone and it checks the venue's choice end to end.
- [x] **Task 6 - The Z-report says where the difference came from (EC-6).**
  "Cash rounding" and "Taken on bills still open" (and "Taken earlier on
  bills invoiced now") as their own lines in the report, on the paper and
  in the sales file; "Paid for other shifts" goes. A correction recomputes
  them.
  Split in two (2026-11-17, ADR-549): the report's balance and what shows
  it, and the shift's per-invoice sales file, whose rows would change.
  - [x] **6a - The report names its difference's parts.** Cash rounding,
    money taken on bills still open, money taken earlier on bills invoiced
    now, and Other (what is left: money on bills of other shifts or
    reopened), worked out per order in the report's walk and adding up to
    the difference; a line each on the paper and the screen, "Of which"
    rows in the sales report's summary file; a correction works them out
    again as the close did; a report from before keeps one "Payments less
    sales". Tests in the report, the service, the paper and the screen;
    `make sim` checks the parts on every report, Z-ROUNDING's line out.
  - [x] **6b - The shift's sales file adds up to its payments.** Its rows
    are invoices and credit notes, and their Cash, Card and UPI columns
    are what each bill was paid however long ago. Rows for money taken on
    bills still open and taken earlier (or columns for what this shift
    took), so the file's payment columns add up to the Z-report's
    payments and its parts can be read from it; an ADR first, since it
    changes what the file is for an accountant who reads it by place.
    Done 2026-11-17 (ADR-550): every column and document row as it was,
    and after an order's documents a move row for its money in the shift
    they do not say ("Taken on an open bill", "Taken earlier", "Other"),
    its sales columns blank; `make sim` checks each payment column and
    the round-off against the Z-report.
- [x] **Task 7 - The accountant's files (EC-14, EC-16).** Names where the
  sales file has staff numbers; the tax register in invoice-number order;
  the owner's accountant asked whether "Taxable value" may carry an exempt
  line, and the invoice changed if not.
  Split in two (2026-11-17): the names and the order change no tax
  document; the words on an invoice with an exempt line do, and wait on
  the accountant.
  - [x] **7a - Names and number order.** Done 2026-11-17 (ADR-551): the
    day's sales names who opened each bill; the tax register and the
    Tally file list the invoices, then the credit notes, each in number
    order, and the sales file stays by bill; the accountant's questions
    in ADR-551, 4. `make sim` checks both on every shift (EXPORT-ORDER,
    SALESCSV-NAMES).
  - [x] **7b - "Taxable value" at the accountant's word.** Recommended
    (ADR-551, 4): on a bill with an exempt line, the invoice's "Taxable
    value" is the taxed lines' value only and the exempt value a line of
    its own above the taxes, on the paper, the till's preview, the e-bill
    and the credit note alike; the title and the register's exempt column
    as the accountant says. If the answer is that it may carry the exempt
    value, the task is the ADR's record of it, and EC-16 is closed as
    noted.
    Done 2026-11-28 (ADR-696), on the recommended option at the owner's
    word of 2026-11-26, the accountant's to confirm: an invoice's and a
    bill's price snapshot keep `exempt`, a credit note its own, held by
    the projection; the paper, the bill printed before payment, the till's
    preview, the e-bill and the credit note say "Exempt value" above a
    "Taxable value" of the taxed lines. A nil-rated line stays in it. The
    title and the register's column are as they were, still asked.
    `make sim`'s S5 checks its paper (EXEMPT-VALUE). Walked in
    `D:\tmp\lab-7b`.

### The data survives

- [x] **Task 8 - An old binary refuses a newer database (EO-1, P1).** At
  start, a database whose version is above the newest migration the binary
  carries is refused in a sentence an owner can act on. Test with a
  doctored version table. Mind events whose meaning changed with no
  migration: an older binary misreads an order with a choice below zero
  (Task 4a, ADR-546) or a cash rule (Task 5, ADR-548) on a database at the
  same version, so the guard compares those too (a marker migration with
  each such change, or the newest event format the database holds).
  Done 2026-11-17 (ADR-552): `Migrate` refuses a database past the newest
  migration before anything is written, naming the release that upgraded
  it (recorded beside each version since 00072); the wizard's recovery
  refuses a newer backup before staging it, and `mez restore` says which
  mez opens one. A change an older mez would misread brings a marker
  migration, 00072 marking ADR-546 and ADR-548, and a test fails when the
  projection's version moves until the decision is written. `make
  sim-upgrade` refuses its newer database in those words; OLD-ON-NEW is
  out of the known list.
- [x] **Task 9 - A copy before migrating, and words when one fails (EO-2,
  P1).** Before any migration is applied to a database that has a venue,
  the database is copied beside itself (named by version and date; the
  last three kept), and a failure says what was not changed and how to go
  back. `deploy.md`'s Upgrading follows.
  Split in two (2026-11-17): going back means stopping mez, clearing the
  database's log files and the backup's working folder, and putting the
  copy in place, and done by hand a stale log file damages the database
  it is put beside; a command for it is its own part.
  - [x] **9a - The copy, and the words.** Before a migration is applied
    to a database with a venue, a copy beside it, written to the disk
    and read back sound at its version, named by version and date, the
    newest three kept; a copy that cannot be taken stops the upgrade with
    nothing changed. A failed migration says what was applied, what was
    not and that no sale was changed, and names the copy; so does Task
    8's refusal. `deploy.md` gains Going back, by hand. The mirror's copy
    of a backup is not copied. NO-COPY out of the known list.
    Done 2026-11-17 (ADR-553): `mez.db.before-upgrade-schema71-<UTC
    time>` beside the database, by VACUUM INTO, synced and read back,
    one kept at each of the three highest versions; an upgrade under way
    leaves word of its copy, so a restart after a failure keeps it. The
    words of a copy that could not be taken, of a migration that stopped
    partway and of Task 8's refusal name the copy and `deploy.md`'s
    Going back. `make sim-upgrade` finds the copy at the old version
    from both releases.
  - [x] **9b - Going back in one command.** A `mez` command that puts a
    copy from before an upgrade back in the venue database's place: it
    refuses while mez runs, checks the copy is sound and the same venue,
    and moves the upgraded database aside with its log files and the
    backup's working folder cleared (as `restore.MoveAside` does). The
    failure's words, the refusal and Going back name it.
    Done 2026-11-17 (ADR-554): `mez go-back` (`-list`, `-copy`) checks
    everything before anything moves, keeps the upgraded database under
    a second name and replaces it in one rename, so a power cut leaves
    one database or the other; it says which invoice and credit note
    numbers the copy will issue again (ADR-342). `make sim-upgrade` goes
    back with it and starts each old release on the copy.
- [x] **Task 10 - Thirteen advisories (EO-4, P1).** The toolchain to the
  current patch release, `golang.org/x/net` to its fix, `govulncheck`
  clean, and `govulncheck` in `make check` or CI so it cannot rot again.
  Tests on Windows before and after (Litestream stays at v0.5.15).
  Done 2026-11-17 (ADR-555): go1.26.11 and x/net v0.62.0 (the module's
  `go` line to 1.26, as x/net asks), Litestream at v0.5.15; `make vuln`
  (govulncheck v1.9.0 for each system and architecture a release is)
  clean, run by CI on every push and pull request, every Monday, and
  before a release.
- [x] **Task 11 - One server to a data directory (EO-5).** A lock held for
  the life of the process; a second start says who holds it. `running.md`'s
  "address already in use" advice rewritten.
  Done 2026-11-17 (ADR-556): `mez.lock` in the data directory, the
  operating system's lock, held by the server for the life of the process
  and by `mez restore` and `mez go-back` while they work; a second start is
  refused before it touches anything, naming the holder and how to stop
  it; `make sim-upgrade` checks it.
- [x] **Task 12 - A backup the owner cannot miss (EO-3).** The wizard's
  printer step is
  followed by a backup step (a folder on another disk or a USB stick, with
  a test write), the dashboard's warning says how many days of sales are
  at risk, and the till's close of day names it once. ADR for where the
  line is between nagging and blocking.
  Split in three (2026-11-17): the days at risk are the server's to count
  and keep across a restart, and the till's cashier may not read the
  backup's settings; the wizard's step needs the places a backup can go,
  found by the server; and each of the three screens is walked at its
  sizes.
  - [x] **12a - The line, and the risk in days.** The ADR: what is asked,
    what is warned, and that nothing is blocked. The server keeps when
    the backup last had everything, across a restart and for the
    destination it was, and counts the trading days of sales since (all
    of them where none has), for every signed-in device to read.
    Done 2026-11-18 (ADR-557): `backup-whole.json`, written every five
    minutes and at a stop; `GET /api/v1/backup/risk`, the days with a
    bill opened or changed and the invoices issued since, for any
    signed-in device and the back office from away.
  - [x] **12b - The wizard's backup step.** After the printer step: the
    places a backup can go, found by the server (a USB stick, another
    disk; the data directory's own disk said to be no copy of it), a
    folder typed, the test write and a first copy; Skip says what stays
    on this computer alone.
    Split in two (2026-11-18): finding the places is the server's, and
    different on Windows, Linux and macOS; the step is a screen of its
    own, with its spec and its walk.
    - [x] **12b1 - The places a backup can go.** `GET
      /api/v1/settings/backup/places`: each USB stick, other disk and
      network drive this computer has, with its name, its free space, a
      folder on it to suggest, whether it is mez's own disk, and whether
      that folder holds a mez backup already; on Windows, Linux and
      macOS, and none that does not answer in time.
      Done 2026-11-18 (ADR-558): the data's own disk by the physical disk
      (D: beside C: is it), Linux's mounts as the systemd unit leaves
      them, three seconds for a look.
    - [x] **12b2 - The step.** After the printer: those places to pick, a
      folder typed, the test write and a first copy through the saving
      and "back up now" the settings have; Skip says what stays on this
      computer alone, and that a mez Cloud account keeps one instead.
      Done 2026-11-18 (ADR-559): the data's own disk named and never a
      tap, a folder typed there warned and tried; Skip says it on the
      first press and goes on the second; a kept folder whose first copy
      did not go is done, not skipped. With it, a double click passes no
      step by (`one-press.ts`) and a refused prefix goes on to the
      printer (SET-45).
  - [x] **12c - The warnings say the days.** The dashboard's warning and
    the sidebar's note say how many days of sales are at risk; the till's
    close of day names it once; `make sim` reads both.
    Split in two (2026-11-18): the back office's two warnings are one app,
    one query and one walk; the till's close is another app, read by a
    cashier who may not see the backup's settings, and `make sim` reads
    what each is told.
    - [x] **12c1 - The back office says the days.** The dashboard's Needs
      attention and the sidebar's note say how many trading days of
      sales, and invoices, no backup holds, from `GET
      /api/v1/backup/risk`, while it is off or failing; neither can be
      dismissed. Walked at the back office's sizes.
      Done 2026-11-18 (ADR-560): the row says the days and the invoices,
      the sidebar's one line the days alone ("6 days at risk"); failing,
      the time is the count's, so a destination that lost its copy is
      not said to hold one.
    - [x] **12c2 - The till's close names it once.** The close of day says
      it once, to whoever closes, in words a cashier can act on (tell the
      owner), while the backup is off or failing; never at the register,
      never a dialog. `make sim` reads the days and invoices the owner
      and the closing cashier are told, against the venue it traded.
      Done 2026-11-18 (ADR-561): on the close's second step, under its
      title; the simulation holds each close's count to the bills it saw.
      Task 12 is done (ADR-557 to ADR-561).
- [x] **Task 13 - A power cut (EO-10).** ADR: `synchronous=FULL` for the
  write connection, measured against the soak's latencies, or the reason
  to stay at NORMAL written down with what an owner loses.
  Done 2026-11-18 (ADR-562): FULL on the writer, NORMAL on the readers;
  measured on this PC's SSD (about 1 ms a commit) and hard disk (about 55
  ms, and a rush that waits); `hardware.md` says to run on an SSD, with a
  UPS. No power was pulled.
- [x] **Task 14 - Range reports that do not slow with history (EO-9).**
  Measure first with the soak's venue; then a per-day rollup written at
  the close, or an index, whichever the profile says. A year's report
  under two seconds on the developer's PC.
  Split in four (2026-11-18, ADR-563): the measurement and the decision
  are a session; the builder's sums, the stored days and their summing
  each change the money's own code and want a review apiece.
  - [x] **14a - Measure, and decide.** A year of the simulation's bills
    at the soak's size, read by every range report, with its profile;
    the ADR.
    Done 2026-11-18 (ADR-563): a year's sales 13.4 to 13.7 s, 30 days
    1.0 s; a third of a year's read is reading the rows, so not an index:
    a stored day for each trading day.
  - [x] **14b - The builder's sums add.** `zreport`'s working sums as a
    value that adds: one builder over some orders, and the sums of
    builders over parts of them in order, finish to the same report in
    every field, held by a test over every stream the package's tests
    have; the categories added up from the items at the finish; each
    group knows the first order it was met on. The finish runs once, on
    the sums put together (today it moves each group's and payment's net
    in place), and drops a tipper whose tips came to nothing only then.
    No figure on any report changes.
    Done 2026-11-18 (ADR-564): every report the package's tests build,
    and each of the range tests' reports, built again from its orders in
    parts; the simulation's reports and a year's the same, byte for
    byte, before and after.
  - [x] **14c - Ranges through stored days.** `report_days` (a
    migration), a day summed from its orders, and a range read from the
    days that still hold plus the rest live, under ADR-563's rules (what
    a day was summed under, its orders at their last events). A test
    reads every range of the reports' tests both ways, equal in every
    figure, with orders across days, a refund a week later, a credit
    note, a void, a renamed item, split payments and tips, an order
    written again after its day was summed (once with the clock set
    back), and a change of tax, timezone and day start.
    Split in two (2026-11-18): what a stored day is, and how a range is
    built from days and live orders, is pure and proved in the domain;
    the table, what a day was summed under and the service's read are
    the database's, proved through the service.
    - [x] **14c1 - A range from days.** `report.Day`, a trading day's
      sums over the orders wholly on it, its invoices by the hour and
      those orders at their last events; a range built from usable days
      plus its other orders live; which days are usable, against the
      range's orders at their last events. Every range of the domain's
      test streams, built live and from days, equal in every figure:
      orders across days, a refund a week later, a credit note, a void,
      a renamed item, split payments and tips; an order written again
      after its day was summed, and one the range no longer reads.
      Done 2026-11-18 (ADR-565): three weeks of twelve orders, every one
      of their 693 ranges the same from days as live, on Kolkata's clock
      and Sydney's.
    - [x] **14c2 - Stored days.** `report_days` (a migration), what a day
      was summed under (timezone, day start, taxes, the versions, the
      release), summing a day into it, and the sales, items and CSV
      reports read through it; a test reads the service's ranges both
      ways, and after a change of tax, timezone and day start.
      Done 2026-11-18 (ADR-566): every range of a week through the order
      service the same both ways; a year with its days summed, 1.05 s
      (13.5 s live), its items 1.6 s. Task 14c is done (ADR-565, ADR-566).
  - [x] **14d - Summed after the close.** Each day before the close's
    trading day, back a year, summed in the background after a close;
    the measurement again (a year's sales and items under two seconds on
    the developer's PC); `make sim` with its reports read from stored
    days; EO-9 mended.
    Done 2026-11-19 (ADR-567): `reports.Behind` sums behind each close
    on its own goroutine, half a core at most; a year caught up in 1 min
    39 s, then its sales 1.13 s and its items 1.71 s; `make sim` stored
    136 days behind its closes and read its reports through them. Task 14
    is done (ADR-563 to ADR-567).

### The till

- [x] **Task 15 - Cash keyed as a cashier keys it (ET-2, ET-9).** ADR:
  whole rupees by default on the cash pad with a decimal key for paise (or
  the right-shift kept and a guard that asks before taking a "part
  payment" under a tenth of the bill). The amount box takes the keyboard
  the moment the pay screen opens on a PC; Enter completes. TILL-25, the
  same habit on a percentage discount, is settled by the same decision.
  Split in two (2026-11-19): seven screens key money through one rule;
  the pay screen is the one a cashier keys a hundred times a day, with
  the keyboard and Enter; the refund, the discount and the drawer count
  follow on the same rule.
  - [x] **15a - The pay screen keys money as it is said.** The ADR; an
    amount keyed in whole rupees with a decimal key for paise (the
    currency's own digits), shown as it is typed; the pay screen's
    amount, tip and split amounts and the waiter's bill on it; the amount
    box takes the keyboard when the pay screen opens on a PC, and Enter
    completes a payment that is ready. Walked on a PC and a tablet.
    Done 2026-11-19 (ADR-568): 300 typed is ₹300.00, the point and 5
    "₹305.5"; the amount box has the keyboard after a tab, a quick amount
    or a tip, and Enter completes; walked at 1366x768 with a keyboard and
    1024x768 by touch.
  - [x] **15b - The refund, the discount and the drawer on the same
    rule.** A refund by amount, a discount by amount or percentage (10 is
    10%, TILL-25) and the drawer's total keyed as the pay screen keys;
    the drawer's note and coin counts stay counts. Walked.
    Done 2026-11-19 (ADR-569): 1, 0 is 10% and the approval reads "Apply
    10% discount"; a refund of ₹150.50 keyed and credited so; the
    drawer's total keyed with the point (or 00 for yen), its rows still
    counts; a sheet's pad takes the keyboard. Task 15 is done (ADR-568,
    ADR-569).
- [x] **Task 16 - An approval is checked when it is given (ET-1, ET-8).**
  The approval sheet checks the PIN and the permission at Approve, before
  the till says to charge a card; it lists only those who may approve,
  nobody preselected, and its pad fits 1366x768 (TBS-21 and TILL-26 close
  with it).
  Done 2026-11-19 (ADR-570): `GET` and `POST /api/v1/approvals/{permission}`;
  a card tip's wrong PIN refused at Approve with no card step; Arjun and
  Priya offered, nobody chosen, the pad in view at 1366x768 and 1024x768;
  the refund's approval opens at the top.
- [x] **Task 17 - The counted drawer and the bill paid again (EC-4, EC-5,
  both P3 since the second round).** The server answers a sale after the
  count with `drawer_counted` and words to match the till's own screen; a
  counter sale settled again after a payment void closes in the server, not
  only because the till asks. TILL-51's write-off stays the owner's.
  Done 2026-11-19 (ADR-571): `drawer_counted` in the closing screen's
  words, still no shift to a guest; a counter sale paid again (exactly,
  or in rounded cash) closes by that payment; `make sim` with both lines
  off its known list, and the paid-again sale walked on the PC.
- [x] **Task 18 - Before the shift, after a lock, on an idle tablet (ET-3,
  ET-4, ET-11).** Bills and Tables can be read with no shift open; a
  waiter's tablet goes to its tables when the shift opens; ADR on whether
  Lock clears the ticket in front or the next person is told whose it is.
  Split in two (2026-11-19): the shift gate is one change in one place, a
  path rule and its tests; what Lock does with the ticket in front is a
  decision of its own, with the ticket's memory and a walk of two people
  on one till.
  - [x] **18a - The gate lets a closed till read, and sends each to their
    own work.** With no shift open, Bills (today's and past bills) and
    Tables (the floor and the waiter's tables) are read, not sent to "Open
    the shift"; what they would change is refused by the server in the
    till's words. When the shift opens, the screen waiting for it goes to
    the person's own first screen (a waiter's tables), not the order
    screen. Walked on a PC and a waiter's tablet.
    Done 2026-11-19 (ADR-572): Bills and Tables read with no shift, a
    refund refused in the till's words; the waiter's tablet went to its
    tables when the shift opened.
  - [x] **18b - Lock and the ticket in front (ET-11).** The ADR: whether
    Lock clears the ticket in front or the next person is told whose it
    is; built and walked with two people on one till.
    Done 2026-11-19 (ADR-573): both, by whose it is: the person who left
    it has it back, anyone else starts on their own or a blank one and is
    told "Meera Iyer left order #0019 open." with Open it. Walked with
    Meera and Arjun on one till, each leaving a ticket. ET-24, a dish not yet sent dropped at Lock, found and left in
    `KNOWN.md`. Task 18 is done (ADR-572, ADR-573).
- [x] **Task 19 - The order rail (ET-5, ET-6, ET-7, ET-10).** The same dish
  tapped again raises the line's quantity while it is unsent and its
  choices are the same; the rail follows the line just rung; a line
  removed before anything was sent folds to one quiet row with Undo; a
  tile whose choices have defaults shows that it can be held.
  Split in two (2026-11-19): what a tap rings up, and what a removal and a
  hold look like, each walked on its own.
  - [x] **19a - A tap rings up where it shows (ET-5, ET-6).** The same dish
    tapped again raises its line's quantity while the line is unsent and
    its choices, course and note are the same, on the rail, the kitchen's
    ticket and the bill; the rail scrolls to the line just rung. Walked.
    Done 2026-11-19 (ADR-574): two taps are "2× Mango Lassi", five quick
    taps "5× Cappuccino", "3 MANGO LASSI" at the bar; eight dishes rung on
    the tablet each in view as rung.
  - [x] **19b - A removal folds, a hold shows (ET-7, ET-10).** A line
    removed before anything was sent folds to one quiet row with Undo; a
    tile whose choices have defaults shows that it can be held. Walked.
    Done 2026-11-19 (ADR-575): "1× Mango Lassi removed" with Undo, 49px
    where it was about 155, Undo while it is the last thing on the order;
    a sliders mark by the name of a dish with choices behind a hold. Task
    19 is done (ADR-574, ADR-575).
- [x] **Task 20 - The till's small ones (ET-12, ET-14 to ET-16).** The
  split's pay button in view on the tablet; the labels that do not fit;
  one word for joining tables; the rounding row before payment; a word
  when a course is fired.
  Split in two (2026-11-19): the money on the pay screens, then the words.
  - [x] **20a - The pay screens show what is taken (ET-12, ET-16).** In a
    split on the tablet the button that takes each guest's money is in
    view; the pay screen shows the cash rounding as a row before payment,
    so the total and the amount to collect agree on screen. Walked on a
    PC and a tablet.
    Done 2026-11-19 (ADR-576): the found fault was the waiter's bill (the
    till's pay screen had its button in view); its button now holds at
    the foot, 696 to 752px of 768 in a split of three; "Cash rounding
    +₹0.50" under the amount to collect, as recorded once paid.
  - [x] **20b - The words that do not fit or do not say (ET-14 to ET-16).**
    "Remove (rung up by mistake)" fits its button, the shift's toast stays
    off the search, the Open orders row shows the balance and the day; one
    word for joining tables; a word when a course is fired. Walked.
    Done 2026-11-19 (ADR-577): Remove, toasts at 128px under the search,
    "₹244.00" owed and "Opened 3 Apr, 5:29 AM", "Join Table T4", "Dessert
    fired: the kitchen has it." Task 20 is done (ADR-576, ADR-577).
- [x] **Task 21 - Two parties, one table (EC-10, EC-11).** A second order
  at an occupied or joined table is refused unless asked for on purpose;
  a table opened from a phone asks staff for its covers on acceptance.
  Split in two (2026-11-20): two findings, each with its own walk; the
  second order first, then the covers.
  - [x] **21a - A second order where a party sits (EC-10).** Refused
    unless asked for on purpose, and at a table joined to a party's bill
    refused even so; the till's floor and the waiter's sheet say so when
    another till seated the table first. `make sim`'s JOIN-TAKEN goes.
    Walked on a PC and a tablet.
    Done 2026-11-20 (ADR-578): `table_taken` in the opening's own
    transaction, `another_party` on purpose; a Seat raced at 1366x768
    toasted "Table T5 was seated at another till..." with #0001 kept in
    front, and at 1024x768 the waiter's sheet said "That table isn't free
    any more."
  - [x] **21b - A phone's table asks for its covers (EC-11).** Accepting a
    guest's request that opens a table asks staff how many are sitting
    down, and the ticket opens with them (covers are on `order.opened`
    alone); `make sim`'s GUEST-COVERS goes. Walked.
    Done 2026-11-20 (ADR-579): "How many are sitting down?" on the
    request, from the table's seats; T3 accepted at three read 3 guests,
    and a phone joining it was not asked. Task 21 is done (ADR-578,
    ADR-579).

### The kitchen

- [x] **Task 22 - The pass without an expo (EK-1).** A station's board can
  mark its own ticket served when the venue has no expo screen paired (or
  a setting), and the rail shows the oldest first.
  Done 2026-11-20 (ADR-580): Served beside Recall where no expo station
  is in service (the expo station is the setting), on the rail and the
  strip, with Undo; the pass oldest first, Backspace still the last sent.
  Walked at 1366x768 and 1024x768.
- [x] **Task 23 - An allergy nobody can miss (EK-2, ET-13, EG-5).** Boxed
  and larger than a choice on the board, kept on the pass rail and in Done
  today; marked on the till's dialog and rail; marked in the guest's cart.
  Split in three (2026-11-20): three apps, each with its own walk; the
  kitchen first, where a missed allergy is served.
  - [x] **23a - The kitchen (EK-2).** An allergy on a station's card and
    the expo's in a box of its own, larger than a choice and apart from a
    LATE card's red; named on the pass rail (and its strip) and in Done
    today, which show none now (`card-parts.tsx`, `PassRail.tsx`,
    `DoneDrawer.tsx`, `kitchen-logic.ts`). Walked at 1024, 1366 and 1920,
    a LATE card among them.
    Done 2026-11-20 (ADR-581): a box of solid red in white capitals at the
    dish's size, a band under its dish; "NUT ALLERGY · Masala Dosa" on the
    pass and in Done today, ALLERGY on the strip; "Allergy:" before a name
    that does not say it (`web/shared/allergy.ts`, for 23b and 23c).
  - [x] **23b - The till (ET-13).** An allergy choice marked in the item
    dialog (`ItemModal.tsx`), on the rail's line (`RailLines.tsx`) and in
    Send's list (`ConfirmSend.tsx`), by the choice's kind, never its
    words; a removal marked as the kitchen marks it. Walked at 1024 and
    1366.
    Done 2026-11-20 (ADR-582): under the line's quiet choices a removal red
    with a stop sign and an allergy in a chip of the danger tint, "NUT
    ALLERGY" (`ChoiceMarks.tsx`; `choiceParts` now in
    `web/shared/allergy.ts`); in the dialog each has its glyph and red
    words, chosen or not, the danger tint chosen, its name never cut. A
    line still being added keeps a choice's kind (`lineModifier`), so a
    default removal's tap raises its line.
  - [x] **23c - The guest (EG-5's allergy).** The guest's allergy choice
    marked in the item sheet and the cart's line, not grey text; inside the
    60 KB budget. Walked on a phone.
    Done 2026-11-20 (ADR-583): in the dish sheet the warning glyph and red
    words, the danger tint chosen; on the cart's line a chip of the danger
    tint under the choices, "Nut allergy" (`AllergyMark.tsx`, an inline
    glyph; `allergies` in `cart-logic.ts`). A removal stays the guest's own
    words. 0.3 KB gzipped (55.1 to 55.4 of 60). Walked at 390x844 and 360.
- [x] **Task 24 - A rush on the board (EK-3, EK-4).** A step back one page;
  a denser card at 1024 and 1366 so four columns are not half empty; the
  Undo by the ticket it undoes.
  Split in three (2026-11-20): three changes to the board, each with its
  own walk in a rush; the step back first, the smallest, then the card,
  then the Undo.
  - [x] **24a - A step back one page (EK-3).** From the third page on, a
    step back one page beside Oldest (`BoardPager` in `TicketFlow.tsx`), on
    the rail and the strip, a station's board and the expo's alike. Walked
    in a rush of about 21 tickets at 1024, 1366 and 1920.
    Done 2026-11-20 (ADR-584): Back from the third page, between Oldest
    and the next (`pagerSteps` in `kitchen-logic.ts`); Oldest's arrow runs
    to a line. 28 tickets were 3 pages at 1920, 4 at 1366 and 6 or 7 at
    1024; Back from page 3 went to page 2 on each, and on the expo's.
  - [x] **24b - A denser card (EK-3).** A three-line ticket with two
    choices two to a column at 1024 (about 277px of a 566px board) and at
    1366 (about 321px of 654, a dish's name on two lines), the dish's size
    kept (tokens.md); the fit table in `kitchen-display.md` measured again.
    Walked at 1024, 1366 and 1920.
    Split in two (2026-11-21): measured in a fresh rush, the ticket is 311px
    at 1024 and 340 at 1366 with a name on two lines. The card's chrome can
    give about 22px, which is 1366's whole need, and 1024's on a board
    without Coming next's strip (598px, 293 a ticket). On the 566px board,
    with the pass strip and Coming next both drawn, the last 13px or so are
    the head's second row, the dishes' 48px tap or Coming next's 32px
    strip, and which of them gives way is the owner's to choose.
    - [x] **24b1 - The card's chrome (EK-3).** The card's one button at the
      kitchen's 48px tap (was 56), 4px under the dishes; a dish without its
      2px above and below (a plain one is held at 48 by its tap); the
      card's foot 6px and its band's top 2; an outlined chip (Late, a
      course, CHANGED once seen, the key's cap) drawn inside its box, so
      the chip row is one height whatever it holds. The expo's card the
      same. Two to a column at 1366 in any state, and at 1024 on the board
      without Coming next. The fit table measured again. Walked at 1024,
      1366 and 1920.
      Done 2026-11-21 (ADR-585): the ticket is 289px (311 before), 318
      at 1366 with a name on two lines (340), 319 Late; the chip row is
      20.8px whatever it holds (`frame`, `band` in `card-styles.ts`). A
      rush of sixteen such tickets was 3 pages at 1366 (5 before), 4 at
      1024 on the pass strip's board (7), 7 with Coming next too (7).
    - [x] **24b2 - 1024 with courses held (EK-3): the owner's word.** With
      the pass strip and Coming next both drawn, the board at 1024 is 566px
      and two tickets need 277 each, where the card at its floors is about
      290. Asked: Coming next as a count that opens its list while the
      board has pages; the stage's chip beside the name where it fits; or
      one ticket a column while courses are held.
      Done 2026-11-21 (ADR-586), the owner's first: below 1280, while the
      board pages, the strip folds to "Coming next 16" in the head, its
      list in a sheet; back when the page has room under its fullest
      column (`comingFolded`, `room` in `Paging`). The rush with courses
      held was 4 pages at 1024 (7).
  - [x] **24c - Undo by its ticket (EK-4).** A move's Undo where its ticket
    went: on its pass card or strip button after Ready, on its card after a
    recall; the toast kept where there is no place on screen (Served).
    Walked at 1024 and 1366.
    Done 2026-11-22 (ADR-587): Ready's Undo is the ticket's Recall on the
    pass for five seconds, mustard; a recall's is beside the card's Start
    in the same row; a recall to a page not in view, and Served, keep the
    toast (`offers` in `KitchenBoard.tsx`, `withOffer` in `undo-logic.ts`).
    Walked with taps and keys at 1366 and 1024.
- [x] **Task 25 - The kitchen's small ones (EK-5 to EK-9, EC-17).** The
  course's name on paper; a table move flagged CHANGED at once and printed
  as a slip; a late mark on a ticket printed after an outage and REPEAT on
  one printed twice; the expo's keys.
  Split in six (2026-11-22): six findings in four places (the paper, the
  print queue, the stream and three boards), each its own proof. Paper
  first, the smallest and the server's alone; then the move, which is the
  stream's and the paper's; the outage, the queue's; then the screens.
  - [x] **25a - The course's name on paper (EK-5).** A kitchen ticket names
    its course as the back office does ("DESSERT", not "COURSE 2"), and
    says it where the board's chip would; "COURSE 2" only for a course the
    menu no longer names. The VOIDED, CHANGED and REPRINT slips the same.
    Seen in the layout's tests and on the sim's paper.
    Done 2026-11-22 (ADR-588): the KOT prints the chip's words under its
    head (`courseMark` in `printing/kot.go`): a later course by its name,
    ADD-ON for a later send, nothing for the first. Seen on the lab's
    kitchen printer beside the board's chips.
  - [x] **25b - A table move at the kitchen (EC-17).** A move reaches each
    station that holds the order's tickets at once (not at the board's
    next read), the card flagged CHANGED until seen, and a slip at each
    such station's printer: where it was, where it went, of the ticket
    sent at its time. Walked: a move on the till with the board open; the
    slip on the sim's paper.
    Done 2026-11-23 (ADR-589): a move is a change by the one rule
    (`kitchenChange`), every ticket not yet served; MOVED slips
    ("FROM T4 TO T6", no dishes); the stream names the order's stations
    for a move or a note (`StreamEvent.Stations`). Walked in a lab: the
    till's Move with the kitchen's and the bar's boards open, both read
    8 ms after the move, CHANGED on both; MOVED at both printers, then
    at the kitchen's alone once the bar's chai was served.
  - [x] **25c - Paper after an outage (EK-7).** A ticket printed well after
    it was sent says when it was sent, under its head; the queue tries a
    printer again soon after it answers, not at the end of its backoff; a
    job that may have printed before a hard kill prints again marked
    REPEAT. Seen in the queue's tests and the sim's outage.
    Split in two (2026-11-23): the retry is the queue's alone; the two
    marks both need the queue to add to bytes fixed when the job was
    queued (a column for where the head ends, one for a job that may have
    printed, a migration), each its own proof.
    - [x] **25c1 - A printer back is tried at once.** A printer that could
      not be reached is asked every few seconds whether it answers, and
      its jobs are tried as soon as it does, not at the end of their
      backoff; one that answers and still fails keeps its schedule. Seen
      in the queue's tests and the sim's S18 with no retry by hand.
      Done 2026-11-23 (ADR-590): `escpos.Probe`, the queue's `probe.go`
      (every 3 s, TCP only), `BringForwardPrintJobs`. S18 keeps the bar's
      printer off while the clock moves on 6 minutes (seven tries, the next
      127 s away), then prints 3.1 s after it is switched on.
    - [x] **25c2 - Late and REPEAT on paper.** A kitchen ticket printed
      well after it was sent says so under its head, when it was sent and
      when it printed; a job put back after a hard kill or a stuck send
      prints again headed REPEAT. Seen in the queue's tests and the sim's
      outage, its clock moved on while the printer is off.
      Done 2026-11-23 (ADR-591): migration 00074 (`head_end`,
      `maybe_printed`), `LayoutMarked`, `LateMark`, `RepeatBanner`, the
      queue's `printable`. S18's bar ticket printed with "LATE: SENT
      15:15, PRINTED 15:21" under its head.
  - [x] **25d - The expo's keys, Done today, its marks (EK-6).** The expo
    board takes the keys a station's board does (pick, Served, Recall); a
    Done today drawer as a station's; a ticket's course or Add-on chip on
    the expo's card. Walked at 1024 and 1366, by key.
    Split in two (2026-11-23): the keys and the chip are the board's
    alone; Done today needs a read of the orders served today, which the
    server has for a station's tickets and not for the expo's orders.
    - [x] **25d1 - The expo's keys and its chips.** 1 to 9 pick an order
      on the page in view, the arrows step, Escape lets go; Enter serves
      the picked order, or with none picked the first in view with
      something on the pass; Backspace is the last Served's Undo while it
      is offered (a served order went to the table, ADR-455). The slots
      and the pick drawn as a station's cards draw them; each ticket's
      course or Add-on chip beside its station. Walked at 1024 and 1366,
      by key.
      Done 2026-11-23 (ADR-592): `expoKeyMove`, the card's key cap and
      ring, `ticketChip` on the expo's tickets. In a lab at 1366 and
      1024: 3 picked T3, Enter served it, Backspace put it back, a bare
      Enter served T1's chai (the oldest food up), and DESSERT and ADD-ON
      beside their stations.
    - [x] **25d2 - The expo's Done today.** The orders served today, the
      newest first, from the foot as a station's drawer opens: when each
      went and what went, read-only. Walked at 1024 and 1366.
      Done 2026-11-23 (ADR-593): `ExpoDone` and `ExpoServed` (the pass
      index, reaching back the recall window), `ExpoDoneDrawer`. In a lab
      at 1366 and 1024: T1 served in two goes, on top with Served 12:00 PM
      · Bar and Served 12:12 PM · Kitchen and its nut allergy boxed; T6
      "Still on the board: Kitchen"; a Served elsewhere read into the open
      sheet in 14 ms.
  - [x] **25e - A new ticket, and no shift (EK-8).** A ticket that lands is
    seen to land (once, and still where motion is reduced), not only by a
    NEW chip; with no shift open the board says why nothing comes. Walked.
    Done 2026-11-23 (ADR-594): `animate-land` on the card, `noteArrivals`'
    `landed`, `ShiftState` on both boards, `emptyBoardText`. In a lab: the
    frame full to 1.2 s and gone by 3.4 s, the card unmoved; no landing on
    a reload or a recall; "No shift is open..." at 1920 and 1366, and "The
    day is being closed..." on a station's board and the expo's.
  - [x] **25f - The board's small ones (EK-9).** The pick ring clear of the
    number and the timer; a bump bar's slot numbers readable and past 9;
    the stage chip kept on a waiting ticket at 1366 and 1024; the chip row,
    the foot and the pass's dish line read at two metres; a recalled
    ticket's dishes as they were; a table's card with its order number.
    Walked at 1024, 1366 and 1920.
    Split in four (2026-11-23): the keys, the card's words, the recall
    (the order's replay, with its tests) and Done today (25d2 found two)
    are each their own, and the card's words are held to the column's
    height budget (ADR-506, ADR-585).
    - [x] **25f1 - The pick and the keys' numbers.** The pick ring clear of
      the card's number and its timer; the key caps readable at two metres;
      a tenth slot on 0 (a bump bar's 0 key), the arrows beyond. Walked by
      key at 1024, 1366 and 1920.
      Done 2026-11-23 (ADR-595): `pickedEdge`, `changedRing`, `keyCap`,
      `SLOTS = 10`. In a lab: the pick clear of "T1" and its timer, the
      card and its chip row no taller (181.75 and 20.75 at 1366); 0 the
      tenth at 1366 and 1920, nothing at 1024 (nine to a page); a Late
      card's 2px edge in the ink; the expo's tenth on 0.
    - [x] **25f2 - The card's words at two metres.** The stage kept on a
      waiting ticket at 1366 and 1024; a table's card with its order
      number, as its paper has; the chip row, the foot and the pass's dish
      line read at two metres; two three-line tickets still to a column at
      768. Walked at 1024, 1366 and 1920.
      Done 2026-11-23 (ADR-596): `stageGives`, the source truncated under
      20rem, `sourceParts`' number, `chipRow` 17px at 20rem and wider, the
      foot and `Switch size="lg"`, the dish line 20px, the strip's
      scrollbar gone (1024's board 597px with plates on the pass, 582
      before). Two reference tickets to every column at 1366 and 1024.
    - [x] **25f3 - A recalled ticket as new.** A ticket recalled comes back
      New with its dishes not done, as it was sent, not New with a dish
      DONE. The order's replay, with its tests. Walked.
      Done 2026-11-23 (ADR-597): `TicketRecalled.Remake`, `Recall` and
      `UndoReady` (`.../unready`), projection version 14. In a lab: a
      Ready undone came back PREPARING with its idli DONE; recalled from
      the pass, NEW with no dish DONE.
    - [x] **25f4 - Done today, closed and opened again.** Enter after
      either board's Done today closes is the board's, not the drawer
      opened again (a bump bar's Bump); a station's Done today, opened
      again, reads the day before it shows it, as the expo's does
      (ADR-593). Walked by key.
      Done 2026-11-23 (ADR-598): `clickedByPointer` on Done today's and
      Coming next's openers, `DoneList` inside the sheet. In a lab at
      1366: tapped open and shut, Enter readied T2 (the expo's, served
      T1) and the drawer stayed shut; key-opened, Escape put the focus
      back on Done today; opened again, "Reading the day" first.

### The guest

- [x] **Task 26 - Search, the cart's total, a stale "closed" (EG-1, EG-3,
  EG-4).** Search looks at the whole menu or says "in this category"; the
  cart shows tax and what will be owed when tax is added on top; the menu
  learns that ordering has opened without a reload. Inside the 60 KB
  budget.
      Done 2026-11-23 (ADR-599): `POST .../quote` prices the cart on the
      table's open bill by `order.RiseOf` (`Adding` is its total), with a
      limit of its own, once the cart is still; the cart shows Items, a discount on the bill, Tax and
      Total, and Place order the total. A search lets the category go.
      EG-4's 30 s re-ask is `askAgainIn`, walked. In a lab at 390 and 360:
      the closed T4 opened by itself 30 s after loading; "dosa" under Tea
      and Coolers found Masala Dosa; carts of ₹294.00 and ₹63.00 were the
      bill's ₹294.00 and ₹357.00; with 10% off the bill a cart said
      ₹103.94 (Tax ₹4.94) and the bill rose by ₹103.94; three quick taps
      were one quote; a bill put on hold under a cart showed its note.
      56.5 KB of 60.
- [x] **Task 27 - A note from the guest (EG-2).** A short note on a dish
  (and the order), to the kitchen ticket as a typed note goes. Length and
  characters limited; the budget holds.
      Done 2026-11-23 (ADR-600): `lines[].note` and `note` on a round,
      `note.added` before its tickets by all four paths, kept while it
      waits (migration 00075); 140 characters of what the kitchen's
      printer prints, checked on the phone from generated constants and on
      the server; `TicketsChangedBy` counts tickets sent before the change.
      In a lab at 390: an emoji refused as typed, the till's request
      showing both notes, the board NEW with them, one ticket printed with
      "NOTE:" and "ORDER NOTE:", the next round's ADD-ON and one CHANGED
      for the ticket before it. 57.6 KB of 60.

### The back office and setup

- [x] **Task 28 - The venue's address, a tax class and a true GSTIN (ES-1,
  ES-2, and the address gap).** Address lines, phone and email as fields
  in the wizard and in Settings, printed on invoices in the seller's block
  and carried in the invoice's snapshot; the wizard makes the profile's
  usual tax class; the GSTIN's check digit is checked in the wizard and in
  Settings, with a way to keep a number the check refuses if the owner
  insists it is right.
  Split in three (2026-11-23): the address alone touches every document
  the venue prints or shows (as the FSSAI number did, ADR-456, about
  twenty files), the wizard is a second surface for it and the tax class,
  and the check digit refuses the number nearly every test is set up
  with (29ABCDE1234F1Z5 fails it; 29ABCDE1234F1ZW passes).
  - [x] **28a - The venue's address on every document (the address
    gap).** Address (up to three lines), phone and email as settings on
    the back office's venue card, checked in the same words on the server
    and the screen; `InvoiceSeller` carries them, so the bill, the invoice
    and the credit note snapshot them at issue and a reprint prints what
    the original did; printed in the seller's block at 48, 42 and 32
    columns; the receipt preview, the till's on-screen invoice and the
    guest's receipt show them. Seen on the stand-in printer and at 1366
    and 1024.
      Done 2026-11-23 (ADR-601): `venue.address`, `venue.phone`,
      `venue.email` (`order.AddressLines`, `ValidPhone`, `ValidEmail`,
      limits generated for the card); `address`, `phone`, `email` on the
      seller; marker migration 00076. In a lab at 1366 and 1024: two
      phone numbers refused under Phone; an address with a blank line
      kept as three; the preview at 80mm and 58mm, a cash sale's receipt
      on the stand-in printer, the till's invoice sheet and the guest's
      receipt at 390, each with the block under the names and above the
      GSTIN. 57.7 KB of 60.
  - [x] **28b - Setup asks for the address and makes the tax class
    (ES-1).** The wizard's venue step and `mez setup` take the address,
    phone and email; under GST, VAT or US sales tax the starter menu
    makes the profile's usual class and the wizard says which, and where
    to change it (amends ADR-400). Takes `NO-TAX-CLASS` out of
    `known.json`. Walked from an empty data directory.
      Done 2026-11-23 (ADR-602): `firstrun.StarterTaxClass` (GST 5%, VAT
      20%, Sales tax, No tax), `starterTaxClasses` generated for the
      wizard's line, `settings.Keep` for the address in setup, `-address`
      once a line; `tax.RatesByPlace` for US labels. `make sim` as known,
      NO-TAX-CLASS gone. In a lab from an empty data directory at 1366
      and 1024: two phone numbers refused under Phone; the line under
      each profile; the venue made with GST 5% and the address kept
      clean; the first dish saved with GST 5% already chosen.
  - [x] **28c - A true GSTIN (ES-2).** The mod-36 check digit, in Go and
    in the shared screen logic, refusing a typo in the wizard, `mez
    setup` and Settings' tax card in the same words; a way to keep a
    number the check refuses, which the owner has to choose, so a typo is
    never kept by accident. The tests' GSTINs made true.
      Done 2026-11-23 (ADR-603): `tax.GSTINAgrees` and `gstin.ts`,
      checked where a GSTIN is typed (first run, the tax card), never
      where one is read; `keep_gstin`, `-keep-gstin`, unticked by an
      edit; the stored number not judged again. In a lab from an empty
      data directory at 1366 and 1024: the audit's 29ABCDE1234F1Z9
      refused under GSTIN, kept by the box, the venue made with it; on
      the tax card the kept number saved a pricing change without the
      box, a new typo refused with the box, a true one saved. Task 28
      done.
- [x] **Task 29 - The menu editor (EB-1, EB-3, EB-4, EB-7 to EB-9).** Back
  asks before dropping a draft; a long category name is cut; a second
  thing of the same name is warned of; a new item makes the owner choose
  its category, tax class and station; the list shows station and tax
  class; a cut HSN is refused, not shortened.
  Split in three (2026-11-23): six fixes over three surfaces, and EB-4
  reaches staff as well as the menu (the sim's `STAFF-DUPNAME`).
  - [x] **29a - Back asks, a long name fits, an HSN is not cut (EB-1,
    EB-3, EB-8's HSN).** The browser's Back on a draft asks "Leave
    without saving?" as every other way out does; a category name of one
    long word wraps inside the rail instead of widening it; an HSN typed
    longer than 8 is refused in the server's words, not cut to a
    different code. Walked at 1366 and 1024.
      Done 2026-11-23 (ADR-604): `holdBack` (a step of the guard's own,
      taken out before a link moves and after a draft ends), the rail one
      column with `wrap-anywhere`, `hsnProblem` and no maxlength. In a lab
      at 1366 and 1024: Back asked, Keep editing kept 125, Leave went to
      the dashboard; left by the sidebar, one Back was one page; sixty
      letters with no space inside the rail; nine HSN digits refused
      whole.
  - [x] **29b - A new item chooses, and the list says (EB-7, EB-9).** A
    new item starts with no category, tax class or station chosen where
    there is more than one, and says so before it saves; the list shows
    each item's station and tax class.
      Done 2026-11-23 (ADR-605): `newItemForm` takes only the one in
      service, a "Choose a ..." line in each select, three refusals, the
      station's opening its tab; `itemPlaceText` on each row's second
      line, never wrapped. In a lab at 1366: a hot chocolate from All
      items refused three times, then saved at Bar, Food 5%; rows 44px at
      1024 and 1280.
  - [x] **29c - The same name twice (EB-4).** A second category, item or
    active staff member with a name already in use is warned of and
    saved only when the owner says so; takes `STAFF-DUPNAME` out of
    `known.json`.
    Split in two (2026-11-24): the rule is one, but it reaches two
    services and three forms on two screens.
    - [x] **29c1 - The menu's names.** A category, or an item anywhere on
      the menu, given a name another in use has is refused unless the
      owner keeps both (`same_name`); the category form and the item
      editor offer the box as the name is typed. The rule that says two
      names read as one is shared, for 29c2.
        Done 2026-11-24 (ADR-606): `internal/domain/names` and
        `web/shared/same-name.ts`, 409 `name_in_use`, **Keep both with
        this name** under the name with the reason as it is typed. In a
        lab at 1366 and 1024: COFFEE and espresso refused, then kept;
        each Espresso saved again unasked; a rename into Cappuccino
        asked.
    - [x] **29c2 - The staff's names.** A second active person of a name
      in use, the same way, on the People screen; takes `STAFF-DUPNAME`
      out of `known.json` (the sim posts a second "Kabir Khan" and
      expects no 201).
        Done 2026-11-24 (ADR-607): `staffNameFree` in the save's
        transaction, 409 `name_in_use`, **Keep both with this name** on
        Add a person and Edit. In a lab at 1366 and 1024: " kabir KHAN "
        refused, then kept; both Kabirs saved again unasked; Lakshmi
        renamed into Kabir's name asked. `STAFF-DUPNAME` is out of
        `known.json`.
- [x] **Task 30 - Who gets in, and who is locked (EB-2, EB-6, EB-10, EO-6,
  EO-8).** The back office's lock screen shows those it is for; the
  dashboard shows the shift; a PIN of one digit repeated or a run is
  refused; `mez unlock` and the Staff page clear the timed lock and show
  it; a device's lock can be cleared by the owner.
  Split in five (2026-11-24): five findings, each its own server change
  and its own screen (the lock screen, the dashboard, People, Devices)
  or the command line, and the PIN rule reaches every place a PIN is
  set and about forty files of tests and scripts that set 0000 or 1234.
  - [x] **30a - A weak PIN is refused (EB-10, EB-18's weak PINs).** A
    PIN of one digit repeated (0000, 111111) or a run up or down (1234,
    98765) is refused wherever a PIN is set: the wizard's owner, Add a
    person, Reset PIN, `mez resetpin`, in the server's words, and the
    forms say why as it is typed from one shared rule. A PIN already set
    is not judged again and still signs in. The tests' and the sim's own
    weak PINs change with it; takes `PIN-WEAK` out of `known.json`.
      Done 2026-11-24 (ADR-608): `auth.WeakPIN` in `CheckPINFor` after
      the role's length, not in `HashPIN`; `drawPINWith` draws again;
      `web/shared/pin-rule.ts`, said under the PIN once it is as long as
      the role's shortest. Fewer changed than feared: the tests' weak
      PINs are mostly wrong PINs typed at sign-in, which the rule never
      sees; eight set one, and the sim's Meera (4321). In labs at 1366
      and 1024: Add a person said why at 1234 and stopped at 12347, Save
      of 0000 sent nothing, 0000, 9876 and 567890 sent past the form
      were 422 in the same words, 2580 saved; New PIN for Meera refused
      9876 and took 4826; Arjun's (a manager's) 1234 said nothing as
      typed and was told six digits on Save, 123456 said why at its
      sixth digit; the wizard's owner the same, 123456 and 777777
      refused before Create the venue.
  - [x] **30b - The timed lock seen and cleared (EO-6, EB-15).** `mez
    unlock` clears the 15-minute lock as well as the hard one, says which
    it cleared, and says "not locked" only when neither holds; People
    shows a person locked for now, with the minutes left, and offers
    Unlock as it does for the hard lock; `running.md` says what the
    command clears.
      Done 2026-11-24 (ADR-609): `internal/auth/locks.go`
      (`StaffLockLeft`, `ClearStaffLock`, `strikes` moved there), read by
      sign-in, People's `locked_until` and `mez unlock`. In a lab on the
      sim venue: five wrong PINs for Meera on the till, then the right one
      429; at 1920 Staff said Locked, "Too many wrong PINs, 15 min left",
      Unlock first in her menu; the clock moved five minutes, at 1366 "10
      min left"; at 1024 the confirm said she "cannot sign in for another
      9 min", Unlock toasted, the row went Active and her PIN signed in on
      the till (201). Kabir locked the same way, the lab's own binary on
      its data while it served: "Cleared: the 15-minute lock after 5
      wrong PINs, with 15 minutes of it left"; again, "not locked".
  - [x] **30c - A device's lock cleared (EO-8).** A device locked by
    twenty wrong PINs shows as locked on Devices, with the minutes left,
    and someone who can manage devices clears it there, or `mez unlock`
    does at the machine; the wrong PINs before the clear no longer count.
    That any paired till can lock a named person everywhere stays by
    design (ADR-260): the person's own unlock is 30b's.
      Done 2026-11-24 (ADR-610): migration 00077
      (`devices.lock_cleared_at`), `DeviceLockLeft` and `ClearDeviceLock`
      in `locks.go`, `POST /api/v1/devices/{id}/unlock` (device.manage,
      never from away), a Locked chip and Unlock on Devices, `mez unlock
      -device` and `mez unlock` alone listing what is locked. In a lab on
      the sim venue: twenty guesses on the waiter's tablet, then Kabir's
      right PIN on it 429; at 1920 Devices said "8 in service, 1 locked",
      the tablet Locked, "Too many wrong PINs, 15 min left", Unlock first
      in its menu; at 1366 and 1024 "14 min left"; the confirm at 1024,
      Unlock toasted, the row In service, Kabir signed in on it (201).
      The till locked the same way: `mez unlock` listed "dev_N0F269X7 Lab
      pc 15 more minutes (a device)", `-device` cleared it, again was
      "not locked", the list then empty, and Meera signed in on it.
  - [x] **30d - The back office's door (EB-2).** The back office's lock
    screen shows only the people whose role opens a section of it; a
    cashier who reaches it signed in is told the till is theirs, not
    shown a dashboard that says nothing needs attention. The till's lock
    screen still shows everyone.
      Done 2026-11-24 (ADR-611): `auth.PermissionSet.OpensBackOffice`
      (the six permissions the back office's sections need, held to
      `nav-logic.ts` by a test), `GET /api/v1/staff?for=back_office`
      under a key of its own, `opensBackOffice` in the shell. In a lab on
      the sim venue: the office's lock screen showed Arjun and Priya at
      1920 and 1366, the till's all seven; Meera signed in on the till
      and opened `/backoffice/` in the same tab: "The back office is for
      running the venue ... Your work is on the till." with Back to the
      till and Sign out, at 1366 and 1024, no sections, no dashboard, and
      nothing asked of the server but the device, the session and the
      venue; Back to the till went to the till. Priya on the office: the
      dashboard and every section as before.
  - [x] **30e - The dashboard shows the shift (EB-6).** The dashboard
    says whether a shift is open, who opened it and when, or that none
    is; and how the last one closed (when, by whom, the cash counted
    against expected), as the Z-report has it.
      Done 2026-11-24 (ADR-612): `shift` in `GET /api/v1/reports/today`
      (`svcshift.ReadStanding`: the open shift's who and when and whether
      it is counted, never its cash; the last close as its Z-report now
      stands), said under the title where B1 drew "trading since 8:02 AM",
      the report's number a link to it. In a lab on the sim venue the
      morning after its Monday, at 1920, 1366 and 1024: "No shift is
      open." beside Monday night's close, short ₹30.00 with the cashier's
      reason; Meera's shift open since 10:05 AM; counted and waiting to be
      closed; closed by Arjun, balanced, Z-report 2, the link to it.
- [x] **Task 31 - The command line (ES-3 to ES-8).** `mez version`, `mez
  help`, plain usage on a wrong flag, every command in `-h` with its
  defaults; `config.toml` takes a Windows path as written and a file with
  a BOM, or says exactly what to change; `mez setup` checks its flags
  first and prints its answer last; the test page's words; one way of
  writing the time.
  Split in five (2026-11-24): six findings over every command, the
  config reader, the data directory's opening, the printed test page and
  the times on three apps; each part is its own place in the code and
  its own walk, in a terminal or a browser.
  - [x] **31a - The commands answer plainly (ES-5).** `mez version` (and
    `-version`) says the build, its commit and date; `mez help` (and
    `-h`) lists every command, `unlock`, `reset-pin` and `open` among
    them, and every server flag with its default; a mistyped flag or an
    unknown word says which, then the short usage, as plain lines and
    not one escaped log line; a command's own `-h` and wrong flag the
    same, its defaults shown.
      Done 2026-11-24 (ADR-613): `cmd/mez/commands.go`, one table main
      dispatches from and help prints; `parseCommandFlags` in every
      command; `config.FlagError` and `config.Usage` saying each default
      as this machine has it. In a terminal on a fresh build: `mez
      version` and `-version` said the build, commit and Go; `mez help`
      and `-h` all thirteen commands and `--test-print`, then the flags,
      `(default C:\ProgramData\mez)`, `(default :7777)`; `mez versoin`
      "there is no command "versoin". Did you mean mez version?" and the
      short usage, exit 2; `-listen-adr` guessed `-listen-addr`; `setup
      -nmae` guessed `-name`; a command after the flags, a path with a
      space, `-demo-menu true`, `service install -listen-adr` each in
      two lines; `pair -h` its flags with their defaults, exit 0. A
      command's own failure is still a log line (31c, 31d).
  - [x] **31b - `config.toml` as an owner writes it (ES-6).** A Windows
    path as typed (`data_dir = "D:\mez-data"`) is read as written, and
    so is a single-quoted string; a file saved with a BOM, or as UTF-16,
    is read or refused saying how to save it; a refusal names the line
    and what to write instead. `running.md` says how the file is
    written.
      Done 2026-11-24 (ADR-614): `internal/config/toml.go`, in double
      quotes only `\"` and `\\` escapes, single quotes TOML's literal
      strings, a BOM dropped and UTF-16 with its mark decoded;
      `config.FileError` printed as one plain line by `cmd/mez`. On a
      fresh build, with `config.toml` beside it: the file Windows
      PowerShell 5's `Out-File` wrote (UTF-16, `FF FE`), `data_dir` in
      double quotes with `\temp\new` in it, read as that folder; the same
      in single quotes with a BOM; `"D:\mez\"` refused "leave the last
      backslash off ("D:\mez") or use single quotes", from `mez pair`,
      from the server and from `service install` alike; `"\\nas\mez"`
      pointed at `'\\nas\mez'`; `MEZ_DATA_DIR =` told "in the file it is
      data_dir"; an ANSI file with é told how to save it, each with the
      file and its line, single backslashes, exit 1.
  - [x] **31c - `mez setup` checks first and answers last (ES-7).** Its
    flags are checked before the data directory or the database is made;
    the migrations are not listed above the pairing code; `mez
    setup-link` prints the port the server is given; `-demo-menu` in a
    currency other than INR is made or refused in plain words; the demo
    staff's PINs are called what they are (drawn, printed once).
      Done 2026-11-24 (ADR-615): `planSetup` judges every answer before
      anything is made; `logging.Command`, warnings only; an answer
      refused a `usageError`, a venue there already a `refusal` (one
      plain line, exit 1); `dirlock.Address`, the lock's record read
      without taking it, for `setup-link`. On a fresh build in a
      terminal: no `-name` into a directory not there yet, "mez setup:
      the venue needs a name: pass -name." and the usage, exit 2,
      nothing made; `-currency gbp -demo-menu`, "the demo cafe is priced
      in rupees: leave out -currency GBP, or leave out -demo-menu"; a
      demo setup, its summary alone; the same again, "this machine has
      its venue already, in ...\mez.db ... run "mez pair" at this
      machine", exit 1; `setup-link` beside a server on
      `-listen-addr 127.0.0.1:8123`, `http://localhost:8123/setup#token=`;
      with no server ever run there, 7777; after the server was killed,
      8123 still, where it served last.
  - [x] **31d - An unusable data directory said plainly (ES-8).** A
    missing drive, a path that is a file, a folder or `mez.db` that
    cannot be written: the server and every command that opens the
    database say what is wrong with the directory and what to do, not
    the OS's or SQLite's words.
      Done 2026-11-24 (ADR-616): `dataDirProblem` in
      `cmd/mez/datadir.go`, run before the lock or the database by the
      server and nine commands, said as a `refusal`. On a fresh build in
      a terminal: the server at `Q:\mez`, "there is no drive Q: on this
      computer for the data directory, Q:\mez: plug the drive in, or
      give mez another folder with -data-dir, or data_dir in
      config.toml."; at a file, "is a file, not a folder: move the
      file"; through one, the file named; at a read-only `mez.db`, the
      server, `pair`, `unlock` and `table-codes` "marked read-only, and
      mez must write it: clear Read-only in the file's Properties, then
      try again." (the server had started half way and stopped at
      "attempt to write a readonly database (8)"); the server and
      `setup` at a folder `icacls` denied this account, "this account
      may not write in the data directory ... run this from a terminal
      opened as administrator.", the folder left empty; `pair` at an
      empty folder, "run "mez setup" first"; each exit 1. The tests
      also on Linux in WSL, as an ordinary user.
  - [x] **31e - The test page's words and one way of writing the time
    (ES-3, ES-4).** The printed test page says nothing of flags to an
    owner in a browser and its sample barcode is not the old prefix;
    every screen writes a clock time one way (an ADR says which).
      Done 2026-11-24 (ADR-617): screens and the command line on the
      twelve-hour clock in the venue's zone (`clockHour`, `venueWhen` in
      `venue-clock.ts`), paper on the 24-hour one, the till's invoice
      slip with it; `escpos.TestDrawer`, the barcode `INV/26-27/000001`.
      In a lab from the sim's Monday: the back office's Test page
      printed "Cash drawer: a test page leaves it shut. It opens when a
      sale is paid in cash." and `INV/26-27/000001`; Sales' heatmap "8
      AM" to "5 PM"; at the till, a Monday bill "16 Nov, 8:05 AM", its
      panel and its history "8:05 AM", beside the bar's "9:03 AM". From
      a terminal, `mez setup` and `mez pair` "expires 7:48 PM IST", and
      `mez --test-print` still "(add -drawer)".
- [x] **Task 32 - Stock that speaks (EC-8, EC-9).** At zero on hand the
  till shows the dish as running out and the owner chooses per ingredient
  whether it goes sold out by itself; a cash-out over what the drawer
  should hold asks twice.
  Split in four (2026-11-24): what has run out is the server's to know
  before any screen can say it, and the server's knowing is most of the
  work (on hand is a sum over the whole ledger, too slow to take on every
  ring); the till, the back office and the drawer are each their own app
  and their own walk.
  - [x] **32a - The menu knows what has run out (EC-8).** An ADR first. A
    stock item with none left (on hand at or below zero) is named on
    every dish and choice whose recipe uses it, in the menu every till
    and the guest's phone read; one the owner has set to sell out by
    itself makes those dishes and choices sold out, refused at the ring,
    until stock is received or counted. The menu's version moves when one
    runs out or comes back, so every screen is told. On hand is read from
    a total the database keeps beside the ledger, not summed on each
    ring. The simulation's check asks the menu, and STOCK-NEGATIVE leaves
    `known.json`.
      Done 2026-11-24 (ADR-618): migration 00078, `stock_items.on_hand`
      kept by a trigger on the ledger, `sold_out_at_zero`, and
      `menu_versions.stock`; `menu.WithStock` and `menu.ForLine`,
      `run_out` and `sold_out_by_stock` on the till's dishes and choices,
      `ErrChoiceSoldOut` said by the choice's name; the tills on
      `SoldMenuVersion`, the editor and a price import on the menu's own.
      In `make sim`: seven items with none left after three days, named
      on all eight dishes and choices that use them; the probe's brownie
      refused, a cappuccino with almond milk refused by name and one with
      regular milk rung, ten brownies received and the brownie rung, the
      menu 62 to 63. Not walked in a browser: the till shows none of it
      until 32b.
  - [x] **32b - The till says it.** A dish whose stock has run out says so
    on its tile and in the search, and still rings; one sold out by its
    stock reads as sold out does; a choice the same in the item sheet,
    and on the guest's phone (the bundle under 60 KB). Walked at the
    venue's sizes.
      Done 2026-11-24 (ADR-619): "None left: Bread slices" under a dish's
      name in mustard, for its own recipe and its default choices, and in
      the search's hint; sold out by its stock is `isSoldOut`; a default
      sold out makes a tap open the dialog ("Pick milk"); a choice sold out
      by its stock hatched with the chip in the dialog and struck on the
      guest's sheet, never picked (`canPick`), a line being changed keeping
      its own (`choicesForLine`); the guest's cart takes such a line out.
      Walked in a lab from the sim's days at 1024, 1366, 1920 and 800x1280
      upright, and phones at 390 and 360; the guest's bundle 57.8 KB.
  - [x] **32c - The owner chooses.** The stock item's form in the back
    office has "Sold out when none is left", saying what it does; the
    stock page names the dishes an item that has run out is holding up,
    and whether they still sell. Walked at the venue's sizes.
      Done 2026-11-24 (ADR-620): the box in the form with what it does,
      what the ingredient is used in, and what saving it does at once
      with none left; "Sold out: Chocolate Brownie" and "Still selling:
      ..." under an ingredient with none left, from the recipes by id and
      the till's menu; every stock write reads the menu again, joining
      the stream's read. Walked in a lab from the sim's days at 1920,
      1366, 1024 and on a phone at 390; the brownie turned on and off from
      its form, and the till's menu following.
  - [x] **32d - A cash-out over the drawer asks twice (EC-9).** A cash-out
    over what the drawer should hold is refused, saying what it should
    hold, until it is sent again saying it is meant; CASH-OVERDRAW leaves
    `known.json`. The till's screen for cash in and out, which will ask
    it, is Task 45's (ET-19).
      Done 2026-11-24 (ADR-621), but saying no figure: the close is
      counted blind (`02-domain.md`, ADR-095), and the refusal reaches the
      till the cashier counts at. 409 `over_drawer`, "That is more than
      the drawer should hold. Check the amount, and confirm it if it is
      meant.", nothing written; `over_drawer: true` takes it; exactly the
      drawer is taken at once; cash in never asks. In `make sim`, Monday's
      S16 refused, taken as meant and put back; CASH-OVERDRAW is out of
      `known.json`. **Task 32 is done** (ADR-618 to ADR-621).

### What a cafe asks for next (each an ADR, then the build)

- [x] **Task 33 - Egg**, as a fourth diet mark, by shape as the others.
    Done 2026-11-25 (ADR-623): `egg`, the non-veg square in its brick
    with a ring inside, "Contains egg"; migration 00079 swaps the column
    under the wider CHECK. Veg and Vegan never take it; the till's Diet
    adds Egg as a fifth filter; the guest's chips stay; the back office,
    the import and the export, the demo and the sim's venue have it.
- [x] **Task 34 - Cash handed over and change on the receipt.** The event
  carries what was tendered; old payments have none and print as now.
    Done 2026-11-25 (ADR-624): `received` on `payment.tendered`, cash
    only, at least the amount and the tip; the change worked out, never
    stored, moving no total. The till and the waiter's bill send it; the
    receipt and the slip print "Cash received" and "Change" under a
    payment that gave change; exact cash and every older payment print as
    before. `make sim`'s S2 reads ₹15 change off its paper.
- [ ] **Task 35 - Service charge and packing charge.** ADR first: taxed how,
  shown where, in the Z-report and the files as what. The accountant's
  word before the build.
  Split in three (2026-11-25): the ADR and its questions; the packing
  charge at the accountant's word; a tip line on the bill if the owner
  wants one. In India there is no service charge to build: one may not be
  added by default (ADR-625, 1).
  - [x] **35a - The ADR.** ADR-625, with the accountant's questions.
      Done 2026-11-25 (ADR-625): no service charge under India's
      profiles, under any name, the tip being the voluntary payment the
      CCPA's guidelines of 4 July 2022 and the Delhi High Court (28 March
      2025; the appeals admitted 19 November 2026, no interim relief)
      allow; a packing charge by the dish, per unit, on takeaway and
      delivery only, carried on `line.added` as the menu had it, a line
      of its own on every document after the discounts, taxed as its
      dish; six questions for the accountant (ADR-625, 7). Nothing built.
      Researched the same day (ADR-626): packing is in its dish's value
      by statute (CGST Act s.15(2)(c)); a line under the dishes is the
      shape most open to a consumer complaint, so **a takeaway price is
      proposed in its place, the owner's to choose** (ADR-626, 2); the
      tip stands; the files carry no tips (BO-58).
  - [x] **35b - Packing, as a takeaway price.** The owner chose it on
    2026-11-25 (ADR-626, 2; ADR-627): the dish's packing folded into the
    price to take away, no line under the dishes, built on the statute
    with the accountant to confirm after. Split in five (ADR-627, 8):
    - [x] **35b1 - The projection.** `packing` on `line.added`, in a
      line's price while the order is takeaway or delivery.
        Done 2026-11-25 (ADR-627): `Line.Packing` and `PackingCharged`,
        `Totals.Packing` a memo inside the gross; discounts, tax (the
        dish's own), a void's worth and a credit by units read the one
        price; seating a takeaway takes it off, refused once invoiced
        where it would change the bill; projection 15, no marker (nothing
        writes it yet). Nothing reaches a bill until 35b2.
    - [x] **35b2 - The dish's packing, and the ring.** Split in two
      (2026-11-25): the server, and the owner's ways to set it.
      - [x] **35b2a - The server.** The dish's column, the ring, the
        invoice's line, the receipt's rate, the API.
          Done 2026-11-25 (ADR-628): migration 00080, `items.packing`,
          also the marker (`decided[15]` is 80); the ring copies it onto
          every line, unset where the dish has none; a till cannot say
          it; the owner's save carries it and a save without it clears
          it; the till's menu and an order's line answer `packing`; the
          invoice's line and the receipt's rate have it. `make sim` as
          known. A counter takeaway closes as it is paid, so a seating
          after its invoice is `order_closed` over HTTP; the domain's
          refusal is tested there.
      - [x] **35b2b - The owner sets it.** The back office's dish form:
        "Packing, to take away", an amount, saying what it does ("Added
        to this dish's price on takeaway and delivery orders, for each
        one sold. Leave it empty for a dish sold at its printed MRP.")
        and showing the price to take away it makes; the menu's import
        reads a Packing column and the export writes it (the template
        too), put so a sheet from before still reads. **Until this is
        built a save in the back office clears a dish's packing**
        (ADR-628, Cost). Walked at the venue's sizes.
          Done 2026-11-25 (ADR-629): "Packing to take away, INR" beside
          the price, empty and zero both none, a note saying the price
          to take away, its own refusal under the box; the sheet's
          Packing column after Price, read by its heading so a file
          from before still reads, the template and the export with
          it. Walked in a lab from the sim's Monday at 1920, 1366, 1024
          and a phone at 390; then two Masala Chai to take away 147.00
          with "70.00" on the paper, and 126.00 at a table. **35b2 is
          done.**
    - [x] **35b3 - The till and the waiter show the price to take
      away.** A takeaway or delivery order's tiles, search, item sheet
      and lines show the takeaway price; seating one shows the menu's
      again; the slip on the paid screen. `sameLine` tells lines of one
      dish apart by their packing, so a ring after the menu's packing
      changed is a line of its own. Walked at the venue's sizes.
        Done 2026-11-25 (ADR-630): a tile and the item sheet show what
        one will be rung at on the order in front (`priceToRing`), by
        the order's service or what the next will open as; the command
        says the dish's packing where the order prices it and `sameLine`
        matches on it. Walked in a lab at 1366 and 1024: 60.00 with
        Dine-in and 70.00 with Takeaway on one tile, a ring after the
        packing changed a line of its own, Cold Brew Large 255.00 from
        its sheet. Not walked: the sheet for a line being changed.
    - [x] **35b4 - The guest's phone, to collect.** The menu and the cart
      of an order to collect show the price to take away, never a table's
      menu; the e-bill. The bundle under 60 KB (57.9 today).
        Done 2026-11-25 (ADR-631), by the server alone: the menu to
        collect answers each dish with its packing in its price, a
        round to collect adds up the same (`LineValueAway`), and the
        phone's code and its 57.9 KB are untouched; a table's menu and
        round are the menu's prices. The quote and what is asked were
        right already. **Not walked on a phone**: a lab has no payment
        gateway, and a venue takes orders to collect only with one.
    - [x] **35b5 - The Z-report and the files.** "Of which packing" on
      the Z-report (`zreport.SumsVersion` moves), the sales file's column
      put last, the Tally file as it is (with its dish); `make sim` rings
      a takeaway with packing and reads the paper and the files; the demo
      menu has one; `KNOWN.md`'s entry.
        Done 2026-11-25 (ADR-632): `Report.Packing`, the packing in the
        gross and the bills that had any, said under Gross on the paper,
        the screen and its slip only where there was any; `SumsVersion`
        2; the range file's last row and the sales file's last column;
        the Tally file and the register as they were. Monday's S23 in
        `make sim`, the simulation's own count pricing the packing for
        itself. Walked in a lab at 1366 and 390. **The demo menu has
        none**, against this list: a counter sale is a takeaway, and a
        demo's first sale would be over the menu's price unexplained
        (ADR-632, 8). **35b is done: a venue may set a packing.**
  - [ ] **35c - A tip line on the bill before payment, if the owner
    wants it.** ADR-625, 8: a blank "Tip (voluntary): ______" under the
    total on the bill handed over before payment, off by default, named
    "Tip" or "Staff contribution (voluntary)", never a figure filled in.
    The owner's word first.
- [x] **Task 36 - A buyer's name and GSTIN on a bill.**
  Split in six (2026-11-25, ADR-633): the ADR, then the build in five
  parts, each one session, built on the rules as read with the
  accountant to confirm after (ADR-633, 12).
  - [x] **36a - The ADR.** What a tax invoice to a registered buyer
    must carry, where the till takes it, the register's rows.
      Done 2026-11-25 (ADR-633): a bill may name its buyer, a name, a
      GSTIN held to its check digit with no way past, an address that
      may be left empty (CGST Rule 46 (d) and (f), Rule 36 (2)'s
      proviso); set by `buyer.set` and taken off by `buyer.cleared`,
      refused once invoiced; kept on the invoice, the printed bill and
      the credit note; the tax and the place of supply the venue's
      whoever the buyer is (IGST Act s.12 (4)); two columns last in the
      tax register and in the sales file; no e-invoices, said on the
      tax card; eight questions for the accountant. Nothing built.
  - [x] **36b - The domain and the server.** ADR-633, 2 to 5. Split in
    two (2026-11-25), the domain first and the server second, as this
    list allowed. Done 2026-11-25 (ADR-634, ADR-635).
    - [x] **36b1 - The domain.** The tax package's word on a buyer's
      registration by profile code; `buyer.set` and `buyer.cleared`,
      `State.Buyer`, the fold's refusals; the buyer on the three
      documents' payloads, each held to the order's; projection 16;
      `02-domain.md`.
        Done 2026-11-25 (ADR-634): `tax.CheckBuyerRegistration` (a
        GSTIN's check digit and State, never the venue's own; a VAT
        number 4 to 15 capital letters and digits; none under US
        sales tax and no tax) and its label; `order.Buyer`,
        `CleanBuyer`, `CheckBuyer`; the two events, refused on hold,
        after a close and once invoiced, a reopen included, and a
        clear where nobody is named; `prices.buyer` on
        `invoice.issued` and `bill.printed` refused where it is not
        the order's (an invoice with no snapshot too, on an order
        with a buyer), `Invoice.Buyer` kept from it, `buyer` on
        `credit_note.issued` refused where it is not its invoice's.
        An order from before it carried its taxes (ADR-374) has its
        buyer's words held by the fold and the number left to the
        server. The order's timeline has words for both events.
        **Nothing writes either event yet**, so no marker: 36b2
        brings it.
    - [x] **36b2 - The server.** The service's `SetBuyer` and
      `ClearBuyer` (clean with `order.CleanBuyer`, then
      `order.CheckBuyer` against the seller as the order is taxed,
      `sellerAsTaxed`, so an order from before ADR-374 is held to the
      venue's profile); `pricesOf` carries `State.Buyer` onto the
      invoice and the printed bill; the credit note carries its
      invoice's (`State.Invoices`' last `Buyer`). **The marker
      migration** (`make migrate-new`, `SELECT 1;`, as 00076) and
      `decided[16]` moved to it in `internal/db/newer_test.go`. The
      API: `PUT` and `DELETE /api/v1/orders/{id}/buyer` under
      `order.edit`, idempotent as the rest; the refusals' codes
      (`order.ErrInvalidBuyer`, `order.ErrNoBuyer`, the tax package's
      `ErrBuyerRegistration`, `ErrNoBuyerRegistration`,
      `ErrBuyerIsSeller`, each naming its field); `buyer` on the
      order's response, the invoice's and the credit note's; the label
      a screen shows for the registration (`tax.BuyerRegistrationLabel`
      by the order's profile) where the till reads the venue. Tests:
      the service against a temp database (set, replace, clear, the
      refusals, an invoice and a credit note that carry it, a replay
      of one key), `httptest` for the routes and each error shape.
        Done 2026-11-25 (ADR-635): as listed, but two POSTs,
        `/api/v1/orders/{id}/buyer` and `/buyer/remove`, as every
        order command is, not PUT and DELETE, and the number held to
        the seller's registration the order opened under, the fold's
        own, not `sellerAsTaxed`'s (ADR-635, 1); migration 00081 the
        marker; seven codes, each wrong part of a buyer its own
        (`buyer_name_invalid`, `buyer_address_invalid`,
        `buyer_registration_invalid`, `buyer_registration_not_taken`,
        `buyer_is_seller`, `invalid_buyer`, `no_buyer`), the fold's
        refusal naming the part (`ErrBuyerName`, `ErrBuyerAddress`);
        `buyer_registration_label` on the order's response by its own
        profile, absent where a buyer has no number; a credit note's
        buyer answered from its invoice. **36b is done: an order can
        name its buyer over the API.**
  - [x] **36c - The paper and the previews.** ADR-633, 6: "Billed to",
    the name, the GSTIN on a line of its own (its label the tax
    package's, by the document's own profile), the address, under the
    number and the place of supply on the receipt, the bill and the
    credit note at 58mm and 80mm, a reprint from the snapshot; the
    till's invoice preview, the e-bill, the back office's order page.
    A document from before prints as it did. Never on a kitchen ticket.
    Split in two (2026-11-25): the paper, then the screens. Done
    2026-11-25 (ADR-636, ADR-637).
    - [x] **36c1 - The paper.** The receipt, the bill before payment,
      the credit note and a duplicate.
        Done 2026-11-25 (ADR-636): `billedTo` at the foot of the
        heading, under the table and order and above the items:
        "Billed to" and the name wrapped at its spaces, the
        registration whole on its own line under the seller's
        profile's word, the address a line to a line; on the receipt
        and its duplicate from `invoice.issued`, the bill from
        `bill.printed`, the credit note from its own event
        (`escpos.CreditNote.Buyer`). Nothing for a document to
        nobody. Held to the paper's width at 32, 42 and 48 columns.
        A name the printer has no letters for prints as "?" marks
        (`KNOWN.md`). The kitchen's ticket has no buyer, tested.
        **Not printed on a real printer.**
    - [x] **36c2 - The screens.** The buyer on the till's invoice
      preview (`web/terminal/src/tender/InvoicePreview.tsx`, from the
      invoice read's `prices.buyer`), the guest's e-bill (the
      service's `Receipt` in `guest_receipt.go`, the API's
      `guestReceiptResponse`, the guest's page: **the bundle has 2.1
      KB left of its 60**) and the back office's order page: "Billed
      to", the name, the registration under its label, the address,
      each from the document's own snapshot, nothing where none is
      named. The label is the server's to send with the document
      (`tax.BuyerRegistrationLabel` by the seller's profile on it), as
      the order has `buyer_registration_label`: no screen works a
      word out from a profile's code. Read `design/tokens.md` and the
      screens' own files first. Walked in a lab at the venue's sizes
      (1366, 1024, a phone at 390 for the e-bill), the buyer set over
      the API, since no screen asks yet.
        Done 2026-11-25 (ADR-637): `buyer_registration_label` on the
        invoice read and on the guest's receipt, by the profile on the
        document's own snapshot, sent only with a number (`buyerLabelOn`);
        the receipt's `buyer` a copy of its invoice's. The till's
        invoice has the block between its heading and its lines; the
        e-bill a third row in the invoice's card, the address too.
        **The back office has no page for one order: the third screen
        is the till's Orders panel**, "Billed to" with the name and the
        number, from the order, the address left to the invoice.
        `web/shared/buyer-lines.ts` is shared by both bundles; the
        guest's is 58.0 KB of 60. Walked in a lab at 1366 and 1024 and
        on a phone at 390 and 320: a registered buyer, a name of 100
        characters with three address lines of 48, a name alone, nobody
        and an open bill. The row wraps so "GSTIN" stays with its
        number (found at 1024). **Not seen on a real tablet or phone.**
  - [x] **36d - The till and the waiter.** ADR-633, 8: the "Bill to"
    sheet from the order's "..." and from the Pay screen's summary, the
    waiter's bill the same; who the bill is to shown once set, changed
    or taken off by the same sheet; the server's refusals in its words,
    and after the invoice "This bill is invoiced. To name a buyer on
    it, credit it in full and ring it again." Read
    `design/screens/` for the pay screen first. Walked at the venue's
    sizes in a lab. Split in two (2026-11-25): the sheet and the till,
    then the waiter's bill. Done 2026-11-25 (ADR-638, ADR-639).
    - [x] **36d1 - The sheet and the till.** "Bill to" (`BuyerSheet`,
      `buyer-logic.ts`), opened from the order screen's "..." and from
      the pay screen's summary.
        Done 2026-11-25 (ADR-638): a name, the number under the order's
        word for one (no box where it sends none) and an address;
        **Bill to this buyer**, then **Save the change** and **Take the
        buyer off**; nothing checked on the screen, each refusal in the
        server's words under its box; an invoiced, saved or closed bill
        has no boxes and says why, the invoiced one in ADR-633's words.
        "..." has **Bill to a buyer** (**Change the buyer** once named);
        the pay screen's summary has **Add buyer details**, then a
        **Billed to** row with the name and the number, kept on the
        paid screen. The order screen is the waiter's too, so a
        waiter's order has the row under "..." already. Walked in a
        lab at 1366 and 1024. **Not typed on a real tablet's own
        keyboard.**
    - [x] **36d2 - The waiter's bill.** The same sheet from the
      waiter's bill (`waiter/WaiterBill.tsx`, T05) and from a table's
      order on the floor (`waiter/TableDetailOrder.tsx`, whose commands
      are `floor/use-table-order.ts`: it needs `setBuyer` and
      `clearBuyer`), who the bill is to shown on the bill once set, and
      the invoiced words. Read `waiter-bill.md` and `waiter-table.md`
      first. Walked on the lab's tablet at 1024x768, by touch (the
      sheet rises from the foot there).
        Done 2026-11-25 (ADR-639): the pay screen's row is `BuyerRow`,
        drawn too on the waiter's bill (the left column, between the
        dishes and the totals; shut while a payment is out; a name past
        two lines cut there) and on a table's own screen (under the
        totals, once anything is on the order); each opens the till's
        sheet unchanged. `use-table-order.ts` has `setBuyer` and
        `clearBuyer`. The row is called by the words it shows, and a
        saved order's words name no button. Walked on a lab's tablet
        by touch events. **Not typed on a tablet's own keyboard.**
        **36d is done: every screen that settles a bill can name its
        buyer.**
  - [x] **36e - The files, the simulation and the words.** ADR-633, 9
    and 10: the register's two columns last, by the profile's label, on
    an invoice's rows and its credit note's; the sales file's "Buyer"
    and "Buyer GSTIN" after Packing; the Tally file as it is. `make
    sim` rings a bill to a registered buyer and credits part of it, and
    reads the paper and both files. The tax card's words on
    e-invoicing, `deploy.md`, and the audit's line out of `KNOWN.md`.
    Split in two (2026-11-25): the files, then the simulation and the
    words. Done 2026-11-25 (ADR-640, ADR-641).
    - [x] **36e1 - The files.** The buyer on each document the export
      reads, the register's two columns and the sales file's two.
        Done 2026-11-25 (ADR-640): `export.Input.TaxProfile` (the
        venue's profile by its code, from the shift service) and
        `document.Buyer` (an invoice's from `prices.buyer`, a credit
        note's from its own event). The register, where it is kept by
        invoice, ends "Buyer GSTIN", "Buyer name" (the first only under
        a profile with a word for a buyer's number: "Buyer VAT No."
        under VAT, none under no tax, unless a document in the shift
        carries a number all the same, when it is "Buyer
        registration"); the US register, kept by authority, gains
        nothing. The sales file ends "Packing",
        "Buyer", "Buyer GSTIN". A typed name is text to a spreadsheet,
        never a formula. The Tally file names no party, tested. The
        simulation's check of the sales file reads by heading now
        (`csvRows` in `lib.mjs`); `make sim` is as known.
    - [x] **36e2 - The simulation and the words.** `make sim`: a Monday
      scenario, **last among the sales** (it moves Tuesday's first
      invoice number in `days.mjs`), that names a registered buyer on a
      bill through the API, pays it, credits part of it, and reads the
      bill before payment, the receipt and the credit note in `prints/`
      and the buyer's columns of the register and the sales file. The
      back office's tax card says, where the owner keeps the GSTIN,
      that mez issues no e-invoices and what that means for a business
      past the limit (ADR-633, 10); `deploy.md` says it. EB-16 in
      `e2e-audit-2026-11-16.md` reads "no buyer's GSTIN" among other
      things: mark that part done there, and take it out of `KNOWN.md`
      if a line there says it.
        Done 2026-11-25 (ADR-641): Monday's S24, a counter sale named
        to a registered buyer through the API after a number one
        character off and the venue's own are refused; the bill before
        payment, the receipt and the credit note read from the
        stand-in printer, each with "Billed to", the GSTIN whole on its
        line and the address; after the payment the bill is closed and
        takes no buyer; at the close the register and the sales file
        name the buyer on that invoice's rows and its credit note's and
        on no other, and the Tally file names nobody. Monday issues 53
        invoices now, so Tuesday's first is 54. The tax card says,
        under GST alone, that mez issues no e-invoices
        (`einvoice-words.ts`), and `deploy.md` says it. EB-16's line
        on the buyer's GSTIN is marked done in the audit. **36e is
        done.**
  - [x] **36f - The till remembers a buyer** (ADR-633, 11; the owner's
    to strike). A `buyers` table by GSTIN, written as an invoice to a
    registered buyer is issued; the sheet offers those whose GSTIN or
    name starts with what is typed. **The owner said to build it**
    (2026-11-25). Split in two: the table and the server, then the
    sheet. Done 2026-11-25 (ADR-642, ADR-643). **Task 36 is done.**
    - [x] **36f1 - The table and the server.** The ADR, the migration,
      the write with the invoice, the two routes.
        Done 2026-11-25 (ADR-642): migration 00082, `buyers`, one row
        to a registration at a venue, the name and address as last
        invoiced and when. Written by `issueInvoice` in the invoice's
        transaction, for a buyer with a number, and by nothing else.
        `GET /api/v1/buyers?q=` under `order.edit`: those whose number
        or name starts with what was typed, the most lately invoiced
        first, five at most, nobody for fewer than two characters.
        `POST /api/v1/buyers/forget` under `settings.edit`: the row
        goes and the invoices stand. `make sim`'s database check holds
        each row to its last invoice (`DB-BUYERS`). **No screen offers
        one yet.**
    - [x] **36f2 - The sheet offers them.** "Bill to"
      (`register/BuyerSheet.tsx`) asks `GET /api/v1/buyers?q=` as the
      name or the number is typed (two characters on, after a pause,
      the last answer kept while the next comes, nothing asked on a
      bill that takes no buyer) and lists who it is given under the
      box being typed in: the name, the number under the order's word
      for it, the address's first line. A tap fills all three boxes; it
      names nobody until Bill to this buyer is pressed. Offline or
      refused, the sheet is as it is without the list, and says
      nothing. **Forget**, for someone with `settings.edit` alone (the
      till knows the signed-in person's permissions): a small control
      on a row, asked once more before it is done, `POST
      /api/v1/buyers/forget`. Logic and its tests in `buyer-logic.ts`
      or a file beside it. Read `tokens.md` and `terminal-register.md`
      (Sheets, Bill to) first. Walked in a lab at 1366 and 1024 and on
      the tablet by touch, the buyers made by invoicing through the
      API.
        Done 2026-11-25 (ADR-643): the sheet asks two characters on,
        a quarter second after the typing pauses, once a pause and not
        once a key; "Invoiced before" under the box being typed in, a
        button a buyer, the number and the address's first line under
        the name; a tap fills the boxes and puts the cursor on the
        sheet's button. A buyer the boxes hold whole is not offered,
        an answer is held to what the box says now, and a tap that
        took away something typed offers to put it back.
        Forget beside each row for `settings.edit` alone, asked in the
        row before it is done. No list and no word when it cannot be
        asked. The callers are unchanged, so the waiter's bill and a
        table's screen have it. Walked in a lab at 1366 and 1024 and
        on the tablet by touch. **Not typed on a tablet's own
        keyboard.**
- [x] **Task 37 - Joining two occupied tables; changing covers.**
  Split in seven (2026-11-25, ADR-644): the ADR; the guests; then the
  join in the domain, the server, the kitchen, the screens, and the
  simulation with the words. Each part reads ADR-644 first: it is the
  specification, and its numbers are named below. **The owner may strike
  three things before 37c** (ADR-644, "The owner's to strike": a discount,
  a payment or a buyer refuses a join and is not carried; no way back; no
  manager asked): ask at the start of 37c if nothing was said.
  - [x] **37a - The ADR.** What joining two parties means, where guests
    are changed, what each touches, and this split.
      Done 2026-11-25 (ADR-644): one bill, by carrying one order's
      dishes, tickets, tables, guests and notes onto the other's in one
      transaction, the order they came from ending with no bill; guests
      by `order.covers_changed`, until the invoice. Nothing built.
  - [x] **37b - The guests** (ADR-644, 1 to 4). `order.covers_changed`
    `{from, to}` in `internal/domain/order` with its table of tests (a
    stale `from`, nothing and below, the same count, on hold, invoiced,
    closed, part paid); a marker migration and `ProjectionVersion`
    (ADR-552, with its line in the `decided` table); `POST
    /api/v1/orders/{id}/covers` under `order.edit`, its refusals' codes
    and the till's words for them; the event in `eventTypes` and the
    timeline's words; `make generate`. Then the sheet, "Guests at Table
    T4", from **Guests** under More actions on the floor's panel and in
    the waiter's table head; logic and tests beside `floor-logic.ts`.
    The Z-report's comment on its guests reworded, and a test that a
    count changed before the invoice is the one it reports.
    `02-domain.md` (the event, and "Service type", which says there is no
    such event), `terminal-floor.md`, `waiter-table.md`. Walked in a lab
    at 1366 and 1024 and on the tablet by touch. If the server and the
    two screens are more than a session, split there: the server first.
    Split in two (2026-11-25): the server, then the sheets.
    - [x] **37b1 - The event, the route and the words.**
        Done 2026-11-25 (ADR-645): `order.covers_changed` `{from, to}`
        (`internal/domain/order/covers.go`), refused from a stale
        count, to nobody, over 9,999, to the same, on hold, invoiced
        (a reopen included) and closed; part paid it is taken. `POST
        /api/v1/orders/{id}/covers` under `order.edit`, `covers_mismatch`
        (409) with the till's words; the history says "Guests: 2 → 5",
        or "Guests counted: 3" for a table opened with none. The floor
        reads the new count at once, and the Z-report the count as the
        bill was invoiced (a test, no change). Marker migration 00083;
        `ProjectionVersion` stays 16, the State's shape being the same
        (ADR-645, 2). **No screen changes the guests yet.**
    - [x] **37b2 - The sheets** (ADR-644, 3). "Guests at Table T4": the
      stepper Seat uses (`Qty`, 1 to 99, starting at the order's count,
      or at the table's seats for an order with none) and **Save**,
      sending `{from, to}` with `from` the count the sheet opened on.
      From **Guests** under More actions on the till's floor panel
      (`floor/TableActions.tsx`, `TablePanel.tsx`) and from **Guests**
      in the waiter's table head beside Note and History
      (`waiter/TableDetailOrder.tsx`); offered where the server takes
      it (an order open or part paid; not saved, not invoiced). On
      `covers_mismatch` the sheet says the till's words, reads the
      order again and shows the new count; on `order_invoiced` its
      own words ("This bill is invoiced: its guests are counted."),
      not the register's "Close it and start a new order". Logic and its tests beside
      `floor-logic.ts`. Read `tokens.md`, `terminal-floor.md` and
      `waiter-table.md` first, and write both screens' docs. Walked in
      a lab at 1366 and 1024 and on the tablet by touch: a count
      changed, the tile, the panel and the waiter's head following; two
      screens changing one table, the second refused and put right; a
      table opened by a phone with no count, counted. A step in `make
      sim`'s Monday (a table counted again before its bill, and the
      Z-report's guests agreeing) goes here or in 37g.
        Done 2026-11-26 (ADR-646): one sheet (`floor/GuestsSheet.tsx`,
        `guests-logic.ts`), **Change guests** under the till's More
        actions and **Guests** in the waiter's head, drawn only for an
        order open or part paid. It follows a count made on another
        screen while it is open and says so in mustard; a refusal is
        red, in its own words, and the order is read again. Walked in
        a lab at 1366 and 1024 and on the tablet by touch, two screens
        on one table among the walks. **The step in `make sim` is
        37g's. 37b is done.**
  - [x] **37c - The join in the domain** (ADR-644, 6 to 10, 12).
    `order.joined_into`, `order.took_in`, `line.carried`,
    `ticket.carried`; the moved line (no void, no sale, no stock); the
    order that goes closed by its own event and refusing a reopen; what
    each order checks of its own story (9 and 10, less what only the
    server can see: the other order's taxes and buyer, an online payment
    on its way). Table-driven, adversarial: totals of the joined bill
    against the two apart to the paisa under inclusive and exclusive
    tax, a comped dish carried and counted once, a voided dish left
    behind, a ticket in each state, a carried line that names no
    `order.took_in`, every refusal. `zreport` and `stock` tests that a
    joined order is no bill, no sale and no stock, and the joined bill is
    each once. `02-domain.md`.
        Done 2026-11-26 (ADR-647): `order.joined_into`, `order.took_in`,
        `line.carried`, `ticket.carried` (`internal/domain/order/join.go`).
        **A dish carried off leaves the order's lines** (`State.Moved`
        keeps what left); it is not a third status, which twenty
        readers of "not voided" would each have had wrong. The order
        that goes is closed by its event and never reopened
        (`ErrOrderJoined`, which is also closed). `State.LineEver`
        finds a line an order has or had, for the audit's lists. A carried dish prices
        as the same dish rung up, tested under three tax regimes.
        `ProjectionVersion` 17, marker migration 00084. The owner's
        three choices built as recommended, none struck. **Nothing
        writes these events yet.**
  - [x] **37d - The join in the server** (ADR-644, 7, 9, 13, 15). One
    transaction over two orders in `internal/db` (both streams or
    neither, a seq conflict on either retried whole), with the
    `order_tables` and `station_tickets` indexes right for both; the
    command, building the bill's events from the order that goes; the
    refusals only the server sees; `POST /api/v1/orders/{id}/join`, its
    codes, `order_joined` on an event sent to the order that went; the
    guest's sessions and an open paid notice moved in the transaction;
    the day's list ("Joined to #0142"); the stream telling both orders'
    screens and the stations. Tests against a temp file database, no
    mocks, a failure injected between the two appends leaving nothing.
    **From 37c's review, each a defect the day a join is written if it
    is missed** (ADR-647): (a) `syncTickets` (`internal/db/orders.go`)
    upserts the tickets an order has and never deletes one that left
    its State, so the order that goes would stay on the expo, in the
    waiting lists and in a station's day figures, counted again as the
    carried ticket: delete the rows in `prev.Tickets` and not in
    `next.Tickets`; (b) `ErrOrderJoined` is also `ErrOrderClosed`, and
    four places test for closed and carry on as if the thing were
    done: `closeAs` (`service/order/commands.go`), the charges'
    settle (`service/charges/charges.go`), the guest's paths
    (`service/order/guest.go`) and the split (`split.go`): test for
    joined first, and put its row before `ErrOrderClosed`'s in
    `orderErrors`; (c) `DayStatusOf` reads a joined order as voided:
    test `JoinedInto` first; the order's response carries none of
    `JoinedInto`, `Moved`, `TookIn` or a line's `CarriedFrom`; (d) the
    hub's `stationOf` names no station for `ticket.carried`, and
    `ReachesItsStations` should take `order.joined_into`, so the
    boards that held its tickets are told they left; (e) neither fold
    refuses a bill taking itself in, or an order already joined, or A
    into B while B goes into A: the command's to refuse; (f) write a
    `ticket.carried` for every ticket holding a carried line, a dish
    marked made among them: a dish carried as made with no ticket
    would be sent again; (g) the join needs a shift open, as every
    one of its events does. A carried dish not yet sent waits for the
    bill's own course to be fired (ADR-644, 6): say so in the
    question 37f asks, or send what waits on the order that goes
    first. (37d1 carries the course as fired instead, ADR-648, 5: a
    dish fired and not sent is sent by the bill's next Send.)
    Split in two (2026-11-26): the transaction and the command, then
    the route and what follows the order.
    - [x] **37d1 - The transaction and the command.**
        Done 2026-11-26 (ADR-648): `db.AppendPair`, one write
        transaction over two orders (both read, the command decides
        once, each written as `AppendOrder` writes one; a refusal on
        either rolls back both and names which, a seq conflict on
        either is retried whole), and `syncTickets` dropping the rows
        of tickets that left ((a) above). `order.CheckJoin` (the same
        taxes and currency, the buyer) and `order.Join`, the bill's
        events from the order that goes, in the domain with their
        tests ((f)). `Service.JoinOrder(bill, {order})`: one key, both
        orders or neither, the refusals only the server sees (itself,
        another venue's, a payment page open on the order that goes;
        (e), (g)), a refusal about the order that was to join marked
        `ErrOtherOrder`, both orders published, the order that went
        first. A dish whose course was fired is carried as fired
        (`line.carried`'s `course_fired`), which takes back ADR-644,
        6's "waits for the bill's own course"; two parties at one
        table join. **No route calls it yet.**
    - [x] **37d2 - The route and what follows the order.** Split in
      two (2026-11-26): what a written join must not break first, with
      no route, then the route on top of it.
      - [x] **37d2a - What follows the order.**
          Done 2026-11-26 (ADR-649): a joined order's refusal is a
          `*order.JoinedError` carrying the bill it went to (ADR-644,
          13), from the fold or from `State.JoinedRefusal`; `closeAs`
          and the split refuse with it where they answered "closed, so
          done", and a payment page paid after a join is kept for a
          person in words of its own ((b) above). The guest's sessions
          bound to the order that goes are bound to the bill in the
          join's transaction (`followBill`, ADR-644, 15), and a round
          a phone sent before the join is tracked on the bill. An
          open "says paid" notice now stops the join
          (`ErrJoinSaidPaid`), where ADR-644, 15, closed it unseen;
          a joined order takes no note, where ADR-644, 6, let it; and
          it is no past bill. The stream carries
          `order.joined_into` to the boards the order had tickets at,
          a carried ticket counts as one the bill has at its station,
          and the hub names the station of `line.carried` and
          `ticket.carried` ((d)). **Still no route.**
      - [x] **37d2b - The route, its codes and its words.**
          Done 2026-11-26 (ADR-650): `POST /api/v1/orders/{id}/join`
          `{order}` under `order.edit`, answering the bill. An event
          sent to an order that joined a bill is `order_joined`, with
          the bill in the body's `joined_into` (a field on the API's
          error, read before `order_closed`). Six codes for why an
          order may not join (`join_paid`, `join_discount`,
          `join_buyer`, `join_taxes`, `join_paying`, `join_said_paid`)
          and six for a bill's own refusals said of the order that was
          to join (`join_order_not_found`, `_joined`, `_closed`,
          `_held`, `_invoiced`, `_no_table`), each with the till's
          words. The order's response carries `joined_into`, `moved`
          and `took_in`, and a line `carried_from`. The day's list
          has a status, `joined`, read before voided, with where it
          went; the orders screen draws it "Joined", "Joined to #0142"
          in place of its items, and the panel says its dishes and
          payment are on that bill. **A join can be made by a request;
          no screen offers it (37f).** Not walked in a browser
          (`KNOWN.md`). A guest's phone following its party is tested
          in the service (37d2a), not through the guest's routes.
          **37d is done.**
  - [x] **37e - The kitchen** (ADR-644, 11). A carried ticket on the
    board under the bill's number with its times and its dishes made
    kept, CHANGED while still to go; the MOVED slip (`TicketsChangedBy`
    asks for tickets sent before the event, and a carried ticket is
    made by its event: it needs its own case); nothing printed or
    fired twice; Done today and the day's ticket figures counting it
    once. `terminal-kitchen.md` if a word changes.
        Done 2026-11-26 (ADR-651): the station's printer prints one
        MOVED slip for the tickets that came with another table's
        order, "FROM TABLE 7 TO TABLE 4 + 7" under the bill's number,
        once to a station however many it holds, none for a ticket
        served, none where the party sat at tables the bill held
        already, and nothing to make (`printing.carried`). No kitchen
        ticket prints again, and a retry of the join prints nothing.
        The board needed no change: the carried ticket is the bill's
        row, sent when it was sent, started as it was, its dish made
        still made, flagged CHANGED by its own arrival; the day's
        figures and Done today count it once (tests). **Not seen on a
        board or on paper** (`KNOWN.md`): 37f's walk has two tills
        and a kitchen board.
  - [x] **37f - The screens** (ADR-644, 14). Join on the floor and in
    the waiter's sheet takes a table with one order: the question, the
    refusals' words (37d2b's are said of "that table": with the
    table's name, "T7's order is put aside"), a till or tablet holding
    the order that went brought to the bill (`web/shared/api.ts`'s
    `ApiError` does not keep the body's `joined_into` yet; a change to
    `web/shared` is a change to `mez-cloud`'s bundle too); the timeline's words for the four events; the
    bills list. `terminal-floor.md`, `waiter-table.md`. Walked in a lab
    with two tills and a kitchen board, at 1366 and 1024 and on the
    tablet by touch.
    Split in three (2026-11-26): the till's floor, the waiter's sheet,
    and a screen that holds the order that went.
    - [x] **37f1 - The till's floor.**
        Done 2026-11-26 (ADR-652): in Join, a tap on a table with one
        order of its own asks, and sends nothing: "Join T7's order to
        T4's bill?", what goes (read from T7's order: dishes, their
        total, guests), "T7's order #0002 ends.", "A bill was printed
        for T7. Take it back." when one was, that it cannot be undone,
        and one button (`JoinOrderSheet.tsx`, `join-logic.ts`). A
        refusal is a line in red with the table's name and what to do.
        One idempotency key to a question. `bills_printed` on the
        order's response. Walked in a lab at 1366, the banner at 1024,
        with a kitchen board and its printer: that walk also saw what
        37d2b and 37e left unseen (`KNOWN.md`).
    - [x] **37f2 - The waiter's sheet.** The same question and refusals
      from Join in the waiter's table sheet (`waiter/`), reusing
      `join-logic.ts` and `JoinOrderSheet.tsx` where the waiter's sheet
      can hold them; a table with two orders refused as on the till.
      `waiter-table.md`. Walked on the tablet by touch, the question
      at 1024 looked at as a picture.
        Done 2026-11-26 (ADR-653): in the waiter's Join, another
        party's own table with its one order is a raised tile, and a
        tap on it asks the till's question as a sheet over the modal
        (`waiter/MoveTable.tsx`, `move-logic.ts`; the sheet and its
        words are 37f1's). Agreed, the sheet and the modal close and
        the title reads "Table T1 + T2"; with free tables picked and
        not yet joined, the modal stays for them. Walked on the lab's
        tablet by touch at 1024: the tiles, a refusal in words, the
        question as a picture, the join. What the review changed
        after that walk was not walked (`KNOWN.md`).
    - [x] **37f3 - A screen that holds the order that went.** `ApiError`
      in `web/shared/api.ts` keeps the body's `joined_into` (a change
      to `web/shared` is a change to `mez-cloud`'s bundle: additive
      only); the register, the floor's panel and the waiter's table,
      told `order_joined` or seeing `order.joined_into` on the stream
      for the order in front, say "T7's order is on T4's bill now" and
      bring that bill forward. The orders panel lists what went
      (`moved`) and drops "Paid ₹0.00" for a joined order. The join's
      question names the tables joined to the party that goes.
        Done 2026-11-26 (ADR-654): the order in front (the till's and
        the waiter's order screen share one, `use-ticket.ts`) that has
        joined a bill is not dropped for a new one: the screen turns
        to the bill and says "Order #0009 is on bill #0008 now. This
        is that bill." (`register/follow-logic.ts`). Dishes rung up on
        it and refused are rung up on the bill, and said; one whose
        answer was lost is left and counted. The read is what tells
        it: `ApiError` was left alone, and `web/shared` untouched. The
        floor's panel and the waiter's table screen are by table and
        followed already. The orders panel lists what went, with no
        price and no totals. The question names every table of the
        party that goes. Walked twice in a lab on two devices, the
        till holding the order while the tablet joined it. **37f is
        done.** Not seen: dishes carried over, which need a till cut
        off from the server (`KNOWN.md`).
  - [x] **37g - The simulation and the words.** A table counted again
    before its bill in `make sim`'s Monday, the Z-report's guests
    agreeing (left by 37b2). A join in `make sim`
    (two tables with food in the kitchen, joined, a void after, paid
    once: the invoice, the Z-report's bills and guests, the stock and the
    files checked), with a refused one; `dbcheck.mjs` holding a joined
    order to no invoice and its lines to the bill; the audit's line
    marked done; `deploy.md` or the venue's guide where Join is told.
        Done 2026-11-26 (ADR-655): Monday's S25 in `make sim`: a
        table counted again from two guests to four (a stale count
        refused); a second table with food in the kitchen, a chai
        given away and a note, joined to it (refused while put aside,
        and onto itself), sent again under its key, the order that
        went read back and refused a dish and a note; the kitchen's
        boards and its MOVED and CHANGED slips; a dish that came
        voided after; paid once, one invoice; the day's list. The
        ledger's own checks then hold the Z-report's bills, guests,
        voids and comps and the day's files to it. `dbcheck.mjs`
        holds every joined order to no invoice, a bill that took it
        in once, and its dishes on that bill once (`DB-JOIN`, with a
        test). The audit's line marked done; `running.md` tells Join
        and Change guests in "A day at the till". **Task 37 is done.**
- [x] **Task 38 - The venue's UPI code on the till, with the amount.**
  Split in three (2026-11-26, ADR-656, 10): nearly all of it was built
  already (the link, ADR-215; the encoder, ADR-217; a server-drawn code
  on the till, ADR-462), but it is three pieces of work with a decision
  first: what the code is and is not, as the server makes it; the till's
  waiting card, which was drawn as a phone on purpose (TILL-23); and the
  waiter's bill, which has no waiting card and where a share's code is
  most use.
  - [x] **38a - The ADR, and the code as the server makes it.** ADR-656.
    `GET /api/v1/orders/{id}/upi-code?amount=&tip=`, `upi_code` on
    `GET /api/v1/venue`, the rule in `internal/domain/payment` with its
    table of tests, a check in `make sim`.
        Done 2026-11-26 (ADR-656): `payment.UPIAccount.Request` (part
        of a bill, never more than it owes, a tip on top, one sum in
        minor units), `svcorder.UPICode`, the route (a read, at the
        venue only, `payment.take`, `no-store`; 404 `no_upi_code`, 409
        `over_tender`, 409 `order_held`), the note the paper's ("Order #0142",
        `printing.PayNote`), `upi_code` on the venue. `make sim`'s S4
        reads the code for its bill and a tip, and is refused a paisa
        over. No screen shows it yet.
  - [x] **38b - The till's waiting card.** Where the venue's `upi_code`
    is true, the UPI waiting card (`tender/PayStates.tsx`) shows the code
    for this payment's sum in place of the phone, whose account it pays
    under it, and words that say the till does not know: the cashier
    checks the phone, then **Mark as paid**. The code follows the sum
    (a share, a tip, a balance that moved on another device); a refusal
    or a server not reached leaves the card as it is today, with why.
    Nothing to scroll at 1024x768, 1366x768 and upright at 800x1280
    (`terminal-tender.md`, which loses its "Left out" line). Walked in a
    lab at those sizes; the code read back by a decoder or a phone.
        Done 2026-11-26 (ADR-657): the code in the phone's place
        (`PayStates.tsx`, `upi-code-logic.ts`, `use-upi-code.ts`),
        224px, 192 at 768 tall; "The till is not told: check the
        phone, then mark it paid." and "Not marked paid yet"; a code
        for the sum beside it or none, asked again when the sum moves;
        none for a payment that needs a manager nobody asked; the card
        as it was, with why, where it cannot be drawn. Walked at five
        sizes and three text sizes with nothing to scroll, a decoder
        reading `am=196.50` off a screenshot; a share, night, the
        server stopped, the address taken away. Read by a decoder, not
        yet by a phone at a real counter.
  - [x] **38c - The waiter's bill, and the words.** The code on the
    waiter's UPI step (`waiter/BillCollect.tsx`, `waiter-bill.md`), for
    the share being collected, at the tablet's sizes and by touch.
    `running.md`'s "Take payment" and the back office's Payments card
    say what the till shows once an address is given; the audit's line
    marked done.
        Done 2026-11-26 (ADR-658): **Show the code** under the sum on
        the waiter's UPI step, a sheet with the share's code at 288px
        (256 at 768 tall) to turn to the guest (`tender/UpiCodeSheet.tsx`,
        the till's hook and rule); at a tap, since the bill opens on
        UPI with the tip still to choose; none for a tip over the
        venue's limit. Walked on the lab's tablet by touch, the sheet
        at four sizes, a decoder reading the share and its tip back.
        The back office's address hint says what the address is for;
        `running.md`'s "Take payment"; the audit's line; what no phone
        has yet read, in `KNOWN.md`. **Task 38 is done** (ADR-656 to
        ADR-658).
- [x] **Task 39 - "A newer mez is out"**, from mez Cloud when the venue is
  paired and from nowhere when it is not; `deploy.md` says where to look.
    Done 2026-11-26 (ADR-659): `newest {version, url}` on the
    entitlement the relay already tells a venue (on the dial and in a
    Notice), set by whoever keeps the entitlements; the venue works out
    "newer" (`internal/domain/release`: semantic versioning, git
    describe's builds after a tag, nothing said of a name it cannot
    read); `newer` on `GET /api/v1/health`; the back office's Needs
    attention (settings.edit, last, quiet) and Settings under the
    version, with **What changed**. An unpaired venue asks nobody.
    `deploy.md`'s "Is a newer mez out?". **mez Cloud's half (naming
    the newest release) is `mez-cloud`'s**, not built: until it is,
    nothing shows.
- [x] **Task 40 - GST summaries**: HSN-wise and B2C for a month, as the
  return asks for them, from the tax register's rows.
  Split in two (2026-11-27): each summary is its own grouping of the
  month's documents, its own file and its own words; the B2C summary
  needs the states' names, which nothing in mez has yet.
  - [x] **40a - The month's HSN summary.** GSTR-1's Table 12 from the
    month's invoices and credit notes, net: by HSN or SAC and rate, B2B
    apart from B2C, its quantity in units (none for a service), value,
    taxable value and each tax; a download beside the month's register.
    Named for an accountant to enter, not as the GST tool's import file
    until one is tried.
      Done 2026-11-27 (ADR-680): `export.HSNSummary` over the month's
      documents (`monthInput`, shared with the register), B2B apart, NA for
      a SAC, NOS counted for goods, net of credit notes (`CreditQty`);
      `GET /api/v1/exports/hsn-summary/{month}`, 409 `not_gst` outside
      regular GST; the venue's `gstr1`; "A month's tax files". Walked in a
      lab: its totals the register's to the paisa.
  - [x] **40b - The month's B2C summary.** GSTR-1's Table 7: the month's
    sales to buyers with no GSTIN, net of their credit notes, by place
    of supply ("29-Karnataka") and rate, with the states' names; a
    download beside the HSN summary.
      Done 2026-11-27 (ADR-681): `export.B2CSummary`, OE by place and
      rate, B2B and nil-rated left out; `tax.PlaceOfSupply` with every
      code the GST profile accepts named; `filesGSTR1` before the month is
      read; a third file on "A month's tax files". Walked in a lab: its
      taxable value the register's B2C rows', rate by rate.

### From the second round (numbered after the first forty-one)

- [x] **Task 42 - After a restore (EO-14 to EO-17, EO-19).** ADR-342's
  decision, built: a restore skips the invoice and credit series ahead by a
  margin and records the gap, the back office says the venue was restored
  and from what time until the owner has read it, and the Z-report of the
  shift that was open says so. The accountant's word first, as ADR-342
  asked. A job older than the restore is not printed by itself: it waits in
  the queue as "from before the restore" for someone to print or let go. A
  damaged generation is refused with the older ones listed and how to pick
  one. The restore keeps the backup's destination, or says in the back
  office that it is off.
  Split in three (2026-11-27), on the owner's word to build the
  accountant-gated tasks on their recommended options: the numbers after a
  restore, the jobs from before it, and the restore's own refusals and
  backup. **The recommended option, changed the same day** on a second
  opinion the owner brought, read against Rule 46 of the CGST Rules (a
  consecutive serial number, in one or multiple series, unique for the
  financial year, at most 16 characters): a restore does not jump a series
  ahead by a guessed margin (the first option was 100). It closes the
  invoice and credit-note series it restored, recording each one's last
  number in the backup, and starts a new series of each, so no number can
  be issued twice and none is skipped inside a series. The new series'
  prefix keeps the number within 16 characters and unique for the year:
  `SLC/26-27/000060` is 16 already, so a three-letter prefix such as
  `SLR`, suggested by the restore and changeable in the back office before
  the first sale. The old series' numbers after its last in the backup are
  not cancelled invoices: the restored venue never issued them. Bills
  printed before the failure and lost with it keep their own numbers and
  are never issued again under new ones: the back office says from which
  number paper copies may exist, and that they go to the accountant for
  the return. Entering them back into mez under their own numbers is
  after 1.0 (KNOWN.md). Billing is not stopped for it: the new series is
  all a till needs to sell without a clash, and a cafe restored at lunch
  must keep selling. **For the accountant**, before 42a is built: is a new
  series after a restore, with the old one's last number recorded, what
  you want; and will you take the bills printed before the failure from
  their paper copies into the return?
  - [x] **42a - The numbers after a restore (EO-14).** The restore records
    itself (when, from which generation, last written when, each series'
    last number in the backup) and, in the same transaction, closes the
    restored invoice and credit-note series and starts a new one of each
    under a prefix that fits 16 characters and is unique for the year; the
    back office says the venue was restored, from what time, the new
    series and from which old number paper bills may exist, until the
    owner has read it, and lets the new prefix be changed before its first
    number; the Z-report of the shift open in the backup says so. Tests:
    both series closed and started, the 16-character fit, a venue with no
    invoices yet, a prefix changed before the first sale and refused after
    it.
    Split in two (2026-11-27): what the restore writes, and what the
    screens say of it. Read before splitting: a series is a code (its
    counter) and a prefix (what its numbers print), under the numbering
    settings, and the numbering card already changes either with the
    check that the next number is not one issued; `mez restore` opens and
    migrates the restored database before it says what is in it.
    - [x] **42a1 - The restore starts new series.** A migration keeps a
      record of each restore (when, from which generation and when it was
      last written, each series' code, prefix and last number in the
      backup, the new ones). `mez restore`, once the database is restored
      and migrated, starts a new invoice and credit-note series for each
      venue in one transaction with the record: a new code, and a prefix
      that keeps the number within the profile's limit and that no number
      already issued at the venue begins with; and it prints the new
      series and from which old number paper bills may exist. Tests in a
      temp database: both series, the 16-character fit, a second restore,
      a venue with no invoices, a template without `{prefix}`.
        Done 2026-11-27 (ADR-688): `restores`, `restored.NewSeries`, from
        `mez restore` and from the start that adopts a staged restore;
        SLC to SL2 under GST, SL2 to SL3 restored again. Not walked: 42a2's
        walk with a real restore.
    - [x] **42a2 - The screens say so.** The back office says the venue was
      restored, from when, the new series and from which old number paper
      bills may exist, until the owner has read it; the prefix can be
      changed on the numbering card before the new series' first number;
      the Z-report of the shift open in the backup says the venue was
      restored; KNOWN.md says bills printed before a failure are the
      accountant's, from their paper copies. The numbering card refuses a
      series or prefix a restore closed, or one whose numbers overlap its
      (42a1's second reader: going back to SLC could issue a lost bill's
      number again). Walked in a lab with a real restore.
      Split in three (2026-11-27): the numbering card's refusal is the
      settings service's own check and stands alone; the notice needs a
      route, a read mark and a place on the dashboard and the card; the
      Z-report is its own builder, and the walk needs all of them.
      - [x] **42a2a - The numbering card refuses a closed series.** A save
        or preview whose invoice or credit series is one a restore closed,
        in a financial year its lost numbers may be in, or whose numbers'
        stem overlaps a closed series' stem, either way round and in any
        case, is refused under the field with the restore's date and why;
        the new series' prefix still changes freely before its first
        number. Tests: back to SLC refused, SLC's code under another
        prefix refused, a prefix that overlaps refused, SL2 changed to
        SLR before the first sale, the closed code taken again the next
        financial year.
          Done 2026-11-27 (ADR-689): `restored.CheckSeries` from the
          numbering save and preview, 409 `series_closed` under the field;
          a restore never takes a series an earlier one closed. Not walked:
          42a2c's walk sees the card.
      - [x] **42a2b - The back office says the venue was restored.** A
        route for the restores not yet read and one to mark one read
        (`settings.edit`); Needs attention says the venue was restored,
        when, from which old numbers paper bills and credit notes may
        exist and that they are the accountant's, opening Tax and
        numbering, where the numbering card says it in full with the new
        series and "I have read this". KNOWN.md says bills printed before
        a failure are the accountant's, from their paper copies.
          Done 2026-11-27 (ADR-690): `GET /api/v1/restores`, `POST
          /api/v1/restores/{id}/read`; where the lost numbers begin worked
          out by the server (`restored.Paper`); the row and the notice above
          Tax and numbering's cards. Not walked: 42a2c's walk.
      - [x] **42a2c - The Z-report says so, walked.** The Z-report of a
        shift a restore fell in says the venue was restored, when, and
        that bills after the backup was last written are not in it, on
        the screen and on paper. Walked in a lab with a real restore:
        `mez restore` from a folder backup a few sales behind, the notice,
        the card, the Z-report.
          Done 2026-11-27 (ADR-691): `ZDocument.Restored` on the slip and
          the screen; a run of invoices by when they were issued, which the
          walk found read across two series by text. Walked with a real
          restore. **42a2 and 42a are done** (ADR-688 to ADR-691).
  - [x] **42b - The jobs from before the restore (EO-16).** A print job
    older than the restore that had not printed is held, not printed by
    itself: it waits in the queue as "from before the restore" for someone
    to print or let go. Tests and a lab walk with a job left in the queue.
      Done 2026-11-27 (ADR-692): held in the restore's transaction, given
      up on with `printjob.HeldByRestore` and marked as maybe printed;
      "Held" on the till's print queue, Retry printing it headed REPEAT.
      Walked with two tickets failing in a backup and a real restore.
  - [x] **42c - The restore's refusals and its backup (EO-15, EO-17,
    EO-19).** A damaged generation is refused with the older ones listed and
    how to pick one (`-list`, `-generation`); a missing folder said in an
    owner's words, and a hint where it is one level off; the spent setup
    token of an unfinished setup removed; the restore keeps the backup's
    destination where it can, or the back office says backups are off until
    they are turned on again. Keeping it closes a window 42a1 leaves: a
    venue restored, selling with backups off, and restored again from the
    same backup starts the same new series a second time.
    Split in two (2026-11-27): the refusals are `mez restore`'s and the
    backup package's words, with tests in a temp folder; keeping the
    destination is a question ADR-278 answered the other way (the restored
    copy does not back up until told to, so a copy made to look at last week
    never writes a newer generation into the venue's own backup) and needs
    a place on the Backup page. Read before splitting: the mez Cloud
    restore already backs up again, its pairing setting the cloud's bucket
    (`cloudpair.backUp`); with backups off, Needs attention and the
    sidebar already say "Nothing is being backed up" (ADR-557, ADR-660).
    - [x] **42c1 - The restore's refusals (EO-17, EO-19).** A generation
      that cannot be restored because a file of it is damaged is refused
      in words that say so, nothing restored, with the other backups at
      the destination listed (when each was last written, which are
      older) and the command that restores one (`-generation`); one that
      fails for its destination (unplugged, unreached, a key refused) is
      said as that, not as damage. A folder that is not there is said in
      an owner's words, not the system's, with a hint where the folder
      named is one level off: a backup in a folder inside it, or the
      folder named inside a backup. The setup token an unfinished setup
      left behind is removed once a venue is restored. Tests: a newest
      generation damaged and an older one whole, a damaged one alone, each
      one-level-off case, the token gone. Walked: a lab's backup with its
      newest generation damaged by hand.
        Done 2026-11-27 (ADR-693): `backup.ErrDamaged`, told from the
        destination's faults by `backup.Cause`; `backup.BackupsNear`; the
        refusals said as plain lines. The walk found an older backup
        taking a series a later restore had started (SL2 issued twice):
        the new series pass over one for each generation begun after it.
        Walked with two real generations of one venue, the newer cut short.
    - [x] **42c2 - The restore keeps its backup's destination (EO-15).**
      Recommended: `mez restore` keeps the destination it restored from
      beside the venue, not turned on (ADR-278's reason stands), and the
      Backup page offers it: "This venue was restored from D:\mez-backup.
      Back up there again, if the computer it came from is not selling on
      it", turned on in one press, a bucket's secret kept so it is not
      typed again. Needs attention says backups are off since the restore
      until they are on; the offer goes once a destination is saved.
      Turning it on closes ADR-688's window. Tests: the offer kept and
      taken, a bucket's secret not sent to the browser, the offer gone
      after another destination is saved. Walked in a lab with a real
      restore.
        Done 2026-11-28 (ADR-694): `backup-offered.json` (`backup.Offer`),
        kept by `mez restore` beside the venue and spent by any destination
        saved; `offer` on the backup's settings, its secret only as set and
        lent to a save of that bucket; the Backup page's **Back up there
        again**; "Backups are off since the restore"; the days at risk
        counted from when the backup was last written. The walk found the
        form below showing an unsaved Nowhere after the press, a Save from
        turning the backup off again: a form nobody typed in now follows
        what is saved. Walked with two real restores. **42c is done, and
        Task 42** (ADR-687 to ADR-694).
- [x] **Task 43 - A backup that says when it fails (EO-18).** A backup check
  in `/api/v1/health`; the failure in words an owner can act on ("the
  backup's folder is not there: is the drive plugged in?"); the till's
  close of day names a backup that has failed for a day; the Backup page
  warns when the folder is on the data's own disk and asks before it makes
  a folder that was not there.
  Split in two (2026-11-26): why a backup fails, carried to every screen
  and to health; and the Backup page's own two questions.
  - [x] **43a - Why, in a word, and health.** ADR-660.
        Done 2026-11-26 (ADR-660): `backup.Cause` read from the error
        itself (`gone`, `denied`, `full`, `unreached`, `key_refused`,
        `bucket_gone`, `lost`, `photos`, `quiet`, `other`), on the
        backup's status and on `/backup/risk`; Settings says what to do
        over the system's own words, the dashboard says the cause, the
        till's close says what whoever closes can do; `checks.backup` in
        health, failing with no backup too. Walked in a lab with a
        folder pulled away and put back.
  - [x] **43b - The Backup page's two questions.** A folder on the
    data's own disk is warned of where it is typed or chosen (the
    wizard's `onOwnDisk` and `ownDiskWarning`, ADR-557), and a folder
    that is not there is asked about before mez makes it ("E:\mez-backup
    is not there. Make it?"), on the back office's Backup page as on the
    wizard's step. "A bucket" said in words an owner knows.
        Done 2026-11-26 (ADR-661): `ask_before_making` on the save, 409
        `backup_folder_missing`, the card's **Make the folder and save**;
        the data's own disk warned of as typed; "Online storage (Amazon
        S3, Cloudflare R2)". And 43a's causes corrected after its second
        reader (an unnamed system number no longer read as the network,
        Windows' share numbers, EIO, the venue's own disk, one lock).
        **Task 43 is done** (ADR-660, ADR-661).
- [x] **Task 44 - Guessing a table's code, and one cart twice (EO-20,
  EG-6).** The limit on wrong codes counts by address and code prefix, or
  by the relay's forwarded client when the relay is the caller, so one
  guesser cannot shut a room out; a cart carries one idempotency key across
  the tabs of a phone.
      Done 2026-11-26 (ADR-666): counted by address and an eighth of the
      code space by its first character (nine buckets an address: the
      limiter's map holds 4,096), and a full map holds back no one who
      has not guessed; the relay's forwarded client was already the
      address; a phone's tabs take up each other's cart, note and placed
      orders, so an order placed in one empties the other. Walked in a
      lab.
- [x] **Task 45 - The close of day on the till (ET-18, ET-19, ET-22).** A
  last question before the close that names every open table, joined ones
  and paid-not-closed ones too; cash in and cash out as a screen, with the
  approval sheet (a cash-out over the drawer is 409 `over_drawer`: the
  screen says the server's words and offers to confirm, sending it again
  with `over_drawer`, ADR-621); the reconcile card shows how expected was reached (float,
  in, out, cash sales, cash tips); the screen's words and the paper's
  agree.
  Split in three (2026-11-26): the close's last question and the
  reconcile card; cash in and out as a screen; the Z-report's screen and
  paper in the same words.
  - [x] **45a - The last question, and how expected was reached.**
        Done 2026-11-26 (ADR-662): Close the day asks first, naming every
        place still open with its joined tables and every table paid and
        not closed, and says the Z-report follows; the reconcile card lays
        out the float, cash in and out, cash taken and handed back, from
        the server's `parts`, which add to the expected figure to the
        paisa. Cash tips are inside cash taken (ADR-662, 4). Walked in a
        lab with a joined party and a table paid and left seated.
  - [x] **45b - Cash in and cash out as a screen.** From the profile
    menu for whoever may move cash: in or out, the amount on the pad, a
    reason, the approval sheet (`override`), and a cash-out over the
    drawer refused as 409 `over_drawer` said in the server's words with
    an offer to confirm, sent again with `over_drawer` (ADR-621).
        Done 2026-11-26 (ADR-663): Cash in or out in the profile menu,
        the approval sheet with in or out, the amount on the pad and what
        it is for, then who allows it; over the drawer said in the
        server's words and confirmed with the PIN again. `cash.move` is
        approvable (its approvers' list had been a 404). Walked in a lab.
  - [x] **45c - The Z-report's screen and paper in the same words.**
    The same names for the same figures ("Cash taken", "Short"), the
    paper carrying by-item, tips by person, covers and the GSTIN as the
    screen does; "Check and close" arriving whole under the header; a
    cashier's menu saying who can close the day.
        Done 2026-11-26 (ADR-664): the print and the slip on screen in
        the report's words (Bills, Guests, Cash taken, "Counted by",
        Short, Over or Balanced); BY HOW IT WAS SERVED, BY ITEM and the
        tips by person on paper; the GSTIN kept on the report as issued
        and printed under the venue's name; step two at the top with the
        focus on its title; "A manager closes the day: ask one to sign
        in on this till." Walked in a lab.
- [x] **Task 46 - Percentages keyed as percentages (ET-20).** With Task 15's
  decision: 10 is ten per cent; the approval sheet says what is being
  approved and for how much. TILL-25 closes.
      Done 2026-11-26 (ADR-665): keyed as said since 15b (ADR-569); now
      the sheet and the approval's button say the rupees a percentage
      takes off, "Apply 10% discount, ₹107.00 off", worked out on the
      server's base and rounding (`percentOf`); a percentage that takes
      more than is left is refused before the PIN; the approval's button
      wraps. Walked in a lab.
- [x] **Task 47 - The guest after paying, and the till's notices (EG-7,
  EG-8, ET-21, ET-23).** "Paid, thank you" with the receipt; "served" in
  tracking; banners shown once; the "says paid" pill goes when its bill is
  paid; Decline stays armed long enough; two phones at one table are told
  apart. Split in three (2026-11-26):
  - [x] **47a - The guest after paying, and an order served.** The bill
    of a table just paid says "Paid, thank you" with the receipt, not
    "Nothing is on this table's bill yet" (EG-7); tracking says an order
    was served once every ticket of it is collected; Back from an order
    just placed goes to the menu, not to an empty cart (EG-8).
        Done 2026-11-26 (ADR-667): "Paid, thank you. Your receipt is
        below." once the kept bill's receipt reads; the progress step
        `served` ("Your order is at your table. Enjoy it."; to collect,
        still ready until the counter hands it over); the order replaces
        the cart in the phone's history. Walked in a lab.
  - [x] **47b - The guest's notices.** The quantity at its most says so;
    "no longer available" and "Not accepted" are said once, not again on
    the next visit; the offline note comes in seconds and the "not placed"
    message goes once the venue is back (EG-8).
        Done 2026-11-26 (ADR-668): "20 of one dish at most."; a cart's
        notice said on one screen; orders dealt with before the page
        loaded left out of the strip; offline said at once, a lost
        venue after two failed asks eight seconds apart; "not placed"
        gone once the venue answers. Walked in a lab.
  - [x] **47c - The till's notices.** The "says paid" pill goes when its
    bill is paid and closed (ET-21); Decline stays armed long enough to
    press; two phones' requests at one table are told apart; a paid bill
    closed with a dish nobody started is said (ET-23).
        Done 2026-11-26 (ADR-669): the requests list read again when an
        order with a "says paid" notice changes; armed for eight seconds;
        "Table T6, 1 of 2"; "Table T6 closed. The kitchen has not made
        Masala Chai yet."; the credit note's reason in the till's words.
        Walked in a lab.
- [x] **Task 48 - Z-reports and reports, read by an owner and an accountant
  (EB-12, EB-13, EB-14, EB-16).** A corrected report says it was replaced
  and by which, a correction says what changed, and a screen issues one;
  the 04:00 rule on the Z-report where a shift crossed it; a range over a
  year stopped at the picker; the tax register's invoice value once per
  invoice and a month's file; the Tally file in a shape Tally imports, or
  renamed for what it is. Split in four (2026-11-26):
  - [x] **48a - Corrections, marked and issued.** A report that was
    corrected says so and by which; a correction says what changed; the
    back office issues one, with its reason (EB-12).
        Done 2026-11-26 (ADR-670): "Replaced by Z-report 3" and "Corrects
        Z-report 2" on the report and the list, each opening the other;
        what a correction changed, figure by figure; **Correct this
        report** in the back office. Walked in a lab.
  - [x] **48b - A day's edges and a range's.** The Z-report of a shift
    that crossed the trading day's start (04:00) says so, as the Sales
    range does (EB-13); a range over a year is stopped at the picker, in
    words, not the server's refusal twice (EB-14).
        Done 2026-11-26 (ADR-671): "This shift ran past 4:00 AM into 20
        Nov 2026, ..." on its Z-report; `rangeProblem`, "A report covers
        366 days at most, and these are 821. Pick a shorter range.", and
        nothing asked of the server. Walked in a lab.
  - [x] **48c - The tax register, read by an accountant.** The invoice's
    value once per invoice, not on each rate row; a month's register
    beside the shift's (EB-16).
        Done 2026-11-26 (ADR-672): **Row value** beside the invoice's,
        which sums; a month's register by invoice date, from every shift,
        `GET /api/v1/exports/tax-register/{month}`, a card on the
        Z-reports screen; Correct this report only at the venue. Walked
        in a lab.
  - [x] **48d - The Tally file.** In a shape Tally imports, or named for
    what it is (EB-16's rest).
        Done 2026-11-26 (ADR-673): **Ledger entries**,
        `...-ledger-entries.csv`, "a spreadsheet your accountant maps into
        Tally's import"; a Tally XML file waits for a real TallyPrime to
        test against. Walked in a lab.
- [x] **Task 49 - Staff and stock pages (EB-15, EB-17, EB-18, EB-19).** A
  timed lock shown and cleared in Staff; stock below zero says "sold more
  than was received"; Receive takes a cost; one count of low and out; the
  small ones in EB-19.
  Split in five (2026-11-26): the timed lock is already Task 30b's
  (ADR-609) and the weak PINs 30a's (ADR-608); what is left reaches six
  screens (Inventory, People, Settings, Devices, Printers, the reports) and
  the stock ledger's schema.
  - [x] **49a - Stock that reads true (EB-17, EB-19's Correct on hand).**
    An ingredient below zero says "Below zero" and "sold more than was
    received", not OUT; the page's line and the sidebar's chip count the
    same out and the same low; a retired ingredient counts nowhere; a
    list of what to reorder (what is out, then what is low, with what is
    left and its low level); Correct on hand is its own action, not inside
    Edit.
      Done 2026-11-26 (ADR-674): a **Below zero** chip and "Sold more than
      was received. A count puts it right."; `isShort` and `summary` in
      `levels-logic.ts` read by the line, the chip ("7 out", or else "3
      low") and the dashboard; **To reorder**, the table of what is out
      and then low; Correct on hand after Count. Walked in a lab.
  - [x] **49b - Receive takes a cost (EB-17's cost).** Receive offers the
    ingredient's cost per kilogram, litre or piece, and a different one
    becomes its cost from then on, so cost follows what is bought; who it
    came from is said with it. Its movement carries the cost it was
    received at.
      Done 2026-11-26 (ADR-675): an optional `cost` on a movement,
      received alone, above zero the item's cost from then on, in the same
      transaction; the last cost, not an average; `unit_cost` on the
      answer and the history ("Received, costed at ₹64.00 / l"); the form
      opens on the cost and sends it only when new; "From whom, or a note";
      a decimal comma refused by the shared money parser. Walked in a lab.
  - [x] **49c - People and roles (EB-18's PIN words and one PIN for two,
    EB-19's roles).** The length rule is said after what was typed, not
    before; two people with one PIN, decided in an ADR; a role's switches
    save from the role, a role deletes only when asked, and an untouched
    role does not claim unsaved changes; a manager is not offered
    Deactivate on the owner.
      Done 2026-11-26 (ADR-676): `reachOf`, the server's two rules, so
      the owner's row has no menu for a manager and a peer's no New PIN;
      "2 digits: a PIN is 4 to 8 digits." in the hint's place; one PIN for
      two allowed by design; Save role sticks to the foot once changed;
      Delete this role asks; the unsaved-changes claim not seen again.
      Walked in a lab.
  - [x] **49d - Settings, devices, printers and tables (EB-18's Back and
    pairing, EB-19's).** Back on a Settings draft asks, as the menu
    editor's does; a pairing code not yet used can be cancelled; Printers
    offers Discover, as the wizard does; a station's badge says "Skip
    preparing" as its switch does; two tables whose names differ only by
    case are refused.
      Done 2026-11-26 (ADR-677): Back on a Settings draft already asked
      (29a's guard); `POST /api/v1/devices/codes/{id}/cancel`, Cancel this
      code in the dialog and Cancel on each waiting code; Find printers in
      the printer form, the wizard's search; "Skip preparing"; a table or
      an area named as another in another case refused, retired ones too.
      Walked in a lab.
  - [x] **49e - The reports' words (EB-19's).** A numbering refusal says
    what to do, not its chain of causes; How it was paid says when cash
    rounding is the difference from sales; the CSVs say a channel and a
    reason in words; Audit counts voids as the Z-report does, and its rows
    can be downloaded; the Tips page says which day it is for. And
    `KNOWN.md`'s paragraph on the second round says which of EB-12 to
    EB-19 are mended (Tasks 30, 45 to 49 left it as found).
    Split in two (2026-11-26): the Audit's count of voids reaches its
    query, its counts, its screen and its filter, a part of its own.
    - [x] **49e1 - A refusal, a difference and a file in words.** A
      numbering refusal says what to change; How it was paid says why
      payments and sales differ; the CSVs say a channel, a method and a
      reason in words.
        Done 2026-11-26 (ADR-678): `invoice.Unfit` and `invoice.Words`, a
        fault's words under the format or the credit notes' prefix;
        `paidAgainstSold` from the report's own parts; `zreport.ChannelName`,
        `ServiceName`, `MethodName` for paper and file, and the audit file's
        reasons as the till offered them by kind. Walked in a lab.
    - [x] **49e2 - Audit as the Z-report counts it, and the Tips page's
      day.** Audit counts a line removed in error apart from a void, as
      the Z-report does, and its rows can be downloaded from the screen;
      the Tips page says which day it is for; `KNOWN.md`'s paragraph on
      the second round brought up to date.
        Done 2026-11-27 (ADR-679): a `removed` kind, told apart by the
        payload's reason in the trail's queries; Download CSV on Audit; the
        pool's answer carries its shift's `trading_day`, "Shift of 16 Nov
        2026"; KNOWN.md's EB-12 to EB-19 mended. Walked in a lab.
- [x] **Task 50 - Table codes without mez Cloud, and prices that include
  tax by item.** ADR for each. A venue with no public address prints codes
  that open the PC's own address on its Wi-Fi (`mez.local` or the number),
  and says they work only inside. An item or a tax class may be marked
  "price includes tax" in a venue that adds tax on top, for goods sold at
  an MRP: the accountant's word first.
  Split in two (2026-11-27): the two halves share nothing, and the second
  waits on the accountant's word.
  - [x] **50a - Table codes on the venue's own Wi-Fi.** With no public
    address, a table's code leads to this computer's address on the
    venue's network (the number, which every phone opens; `mez.local`
    is not opened by an Android phone's browser), the card says the codes
    work only on the venue's Wi-Fi and to print them again if the
    computer's address changes, and the sheet says so on each card. The
    pickup code stays mez Cloud's: ordering to collect is paid online.
      Done 2026-11-27 (ADR-682): `localBase`, the first real adapter's
      address, when there is no public one; `local` on the list and the
      sheet; the card's Wi-Fi words and "First join our Wi-Fi." on each
      card. Walked in a lab with the local answer laid in; a real phone on
      real Wi-Fi not walked.
  - [x] **50b - A price that includes tax, by item (MRP).** The
    accountant's word first, then the recommended option.
    Split in three (2026-11-27): it reaches the tax engine, every line's
    snapshot, the tax classes and the paper. **The recommended option:**
    "Prices include tax" is a tax class's ("Packaged goods at MRP, 18%"),
    not an item's: goods sold at a printed MRP share their rate, an owner
    marks one class once and moves those goods into it, and a dish's form
    stays as it is. A line carries it as it is rung (the snapshot, as its
    rate does), and the engine backs the tax out of that line alone, so a
    bill can hold a coffee at 60 plus 5% and a bottle of water at its MRP
    of 20, tax inside. **For the accountant**, before 50b1 is built: is
    the bottle's line on the invoice its MRP with the tax backed out (as
    a venue that prices with tax inside prints today), and is it at its
    goods rate (18%) beside the restaurant's 5%?
    - [x] **50b1 - The engine and the line.** `tax.Line` and the line's
      snapshot carry "price includes tax"; `compute` backs the tax out of
      such a line alone, reconciling as today, its taxable value absorbing
      the rounding; the bill's totals, a split and a credit note follow.
      Table-driven tests in money: a mixed bill, a discount on it, a
      credit of the MRP line.
        Done 2026-11-27 (ADR-683), on the owner's word to build on the
        recommended option: `tax.Line.IncludesTax` and the result's mark,
        US sales tax ignoring it; `price_includes_tax` on the line as rung;
        each line due its tax only where the bill adds it. Not walked:
        nothing marks a line until 50b2.
    - [x] **50b2 - The tax class says so.** A migration (`tax_classes`
      gains it), the settings API, the Tax classes card's switch ("Prices
      in this class include tax: for goods sold at a printed MRP"), and an
      item's price shown as it is wherever it is sold.
        Done 2026-11-27 (ADR-684): `tax_classes.includes_tax`, through the
        settings API and the menu to the line; the card's box where the
        bill adds tax on top, "18%, in the price" on its row and in the
        menu editor. Walked in a lab: Packaged goods marked.
    - [x] **50b3 - The paper and the files.** The invoice says which lines'
      prices include tax; the register, the HSN and B2C summaries and the
      Z-report take the backed-out values they already read; walked in a
      lab with a mixed bill. And the words that read the venue's pricing
      alone (50b1's review): the guest's bill and receipt (`TaxIncluded`,
      which would not add up on a mixed bill), the guest's cart that says
      tax is added (`AddedOnTop`), the till's "incl." note, and the
      invoice's line, which carries no mark of its own yet.
      Split in two (2026-11-27): the paper and the files are the server's
      and the guest's receipt; the screens that add the bill up (the
      till's rail, the guest's bill) and a mixed bill walked end to end are
      their own part. Read before splitting: the printed receipt and the
      guest's receipt already add up on a mixed bill (taxable value, each
      tax, the total); the till's rail and the guest's bill print the
      subtotal, which holds the MRP lines' tax, and would not.
      - [x] **50b3a - The paper and the files.** The invoice's line carries
        the mark (`InvoiceLine`, from the engine's answer, so only where
        the bill adds tax on top); the printed receipt and bill say "Price
        includes tax" under such a line, and so does the guest's receipt;
        the register, the HSN and B2C summaries and the Z-report shown, by
        tests, to take the backed-out values of a mixed bill.
          Done 2026-11-27 (ADR-685): `InvoiceLine.price_includes_tax` from
          the engine's mark; "Price includes tax" under the line on the
          paper and the guest's receipt; the files and the Z-report shown
          on a mixed bill with a credit. Not walked: 50b3b's walk.
      - [x] **50b3b - The screens that add the bill up.** The till's rail
        and the guest's bill say "Taxable value" where a line's price holds
        its tax on a bill that adds tax on top, so the rows add up to the
        total; the till's line says "in the price"; the cart's words looked
        at again. Walked in a lab: a mixed bill rung, paid, printed, the
        guest's receipt and the month's files.
          Done 2026-11-27 (ADR-686): "Taxable value" in place of the
          subtotal on such a bill, on the till's rail, its Bills panel and
          the guest's bill; "Price includes tax" under the line on each.
          Walked in a lab: a mixed bill rung, paid, printed, read on a
          phone, and in the month's files.

### The findings no task had (written 2026-11-28, the owner's plan of 2026-11-26)

Eight P3s the audit raised and no task took. Each was checked still to
hold on 2026-11-28; the audit has each one's evidence under its ID. In the
order a cashier, a guest or an owner would meet them.

- [x] **Task 51 - Errors in a person's words (EC-12).** An error the till
  does not expect is shown as the server says it, and the server says its
  insides ("db: in transaction: projecting payment.tendered at seq 3:
  invalid event payload: tender is in "USD", the order is in "INR"",
  `api/order_errors.go`). An answer meant for a person carries what was
  wrong in words, and the chain of where it happened goes to the log, not
  the answer; the till's own words for the codes it knows stay. Tests over
  the order errors' answers; `make sim`'s ERR-WORDS line comes out.
  Done 2026-11-28 (ADR-697): the order path's and the print queue's
  refusals answer what the domain said, as a sentence, the wrappers that
  only say where taken off and a vague reason ("invalid event payload")
  giving way to its detail; the whole error goes to the log at Info.
  ERR-WORDS is out.
- [x] **Task 52 - A tip rule that leaves a role out (EC-15).** A rule by
  role weight refuses a weight of 0 ("Give "manager" a weight from 1 to
  100."), and the way to leave a role out is to leave it out of the list,
  which nothing says. Either a weight of 0 leaves the role out, or the
  words and the back office say how (an ADR picks one). `make sim`'s
  TIP-WEIGHT-ZERO line comes out.
  Done 2026-11-28 (ADR-698): a weight of 0, since a role left out of the
  list weighs 1 and never left it out. A role at 0 takes no share, not a
  paisa left over, and is not suggested for the pool; every role at 0 is
  refused, and so is a pool of only such people, each in words. The
  settings card's hint says it. TIP-WEIGHT-ZERO is out and `make sim`'s
  known list is empty. Walked in `D:\tmp\lab-52` at 1366.
- [x] **Task 53 - The till's and the waiter's words for one thing (ET-15).**
  "Optional · any" over a group that takes one; the Join sheet titled
  "Move Table", tabbed "Join" and buttoned "Merge"; the same lines "Ready"
  on the till and "Served" on the waiter's screen. Phase 19 redrew these
  screens after the audit: walk each first, and mend what still reads two
  ways. Walked at 1366 and 1024.
  Done 2026-11-28 (ADR-699): walked first, the sheet was 20b's and reads
  Join; "any" came from EC-3 hiding a choice, and a single choice now says
  "Optional" alone. A dish the boards let go after their 30 minutes is
  marked so on its ticket by the server (`off_pass`), and the till's
  table, its order screen and the waiter's read it as Served. Walked in
  `D:\tmp\lab-53` at 1366 and 1024.
- [x] **Task 54 - Clearing a table while a bill closes (EC-18).** Clearing
  T3 failed naming P3 ("floor: table P3: a closed order is not open at the
  table") when another bill closed at the same instant: the live floor
  reads the open orders, then each, not in one snapshot
  (`service/floor/live.go`, `domain/table/turn.go`). The floor read is
  whole, or an order closed between the two reads is left out of it, never
  an error about another table. A test with a bill closed between the
  reads; the crash run's four sellers.
  Done 2026-11-29 (ADR-700): whole. The live floor reads its tables and
  the open orders in one read-only transaction (`db.ReadTx`), and so does
  the list of open orders by itself, so a bill closing meanwhile is read
  as it stood or, next time, closed. Tests close a bill between the list
  and its read, and between the tables and the orders; four sellers
  clearing while two tills read failed 10 of 10 on the build before and
  pass 10 of 10. Over HTTP in `D:\tmp\lab-54`, 2,900 orders and 26,469
  floor reads, every one answered.
- [x] **Task 55 - A second phone's first order (EC-13).** A second phone
  that lands while the first phone's order still waits is given a session
  too, and its first order after the ticket opens is refused
  (`401 guest_session_required`) before the app tries again without it.
  The phone is not given a session it cannot use, or the server takes it.
  The guest app's 1.0 KB of budget is a limit.
  Done 2026-11-29 (ADR-701): the server takes it. A session the landing
  handed out before the table's ticket opened is told apart from the other
  refusals, and an order takes it as none: a request to join, in one call,
  as the app's retry made it. Staff accepting it hand the phone a session
  of the party; the bill still refuses the old one. The guest app is
  unchanged. `make sim`'s S13 expects the 201 (GUEST-SECOND-PHONE).
- [x] **Task 56 - Health that knows the disk and the printer (EO-11).**
  `/api/v1/health` says `disk` and `printer` are "unknown", always. Each
  says what it knows, without the health route touching the database or a
  printer (it must not: one that does real work can hang, `api/health.go`): the disk's free space and the
  print queue's last word, as the server already holds them, or each field
  is taken out with the reason.
  Done 2026-11-29 (ADR-702): both kept. The disk under the data folder is
  read every 15 seconds aside from the database's probe (`diskspace`,
  `db.Disk`): failing short of a gigabyte or twice the database, or when
  it cannot be read or does not answer. The print queue keeps in memory
  each printer's last send this run (`printq.Standing`): failing while one
  did not take its last job, unknown until one is sent to, and a printer
  retired, moved or with every waiting job let go forgotten. Walked on the real binary in `D:\tmp\lab-56`.
- [x] **Task 57 - What the server says to anyone (EO-21).** A 100 KB URL is
  written to the log whole; the open `/api/v1/health` gives the venue's id,
  its version, commit and uptime; the API's answers carry no
  `Cache-Control`. A URL is logged cut to a length; health says to anyone
  only what a tablet and a watchdog need (ADR-416, ADR-659 read first); an
  answer about the venue's money or people says `no-store`.
  Done 2026-11-29 (ADR-703): health says `status` and its checks to
  anyone, and on the venue's network the venue (ADR-416) and since when;
  the build and a newer release went to `GET /api/v1/version`, a paired
  device's. Every API answer says `no-store` unless its route says how it
  may be kept. A logged path is cut to 512 bytes. Walked in
  `D:\tmp\lab-57`.
- [x] **Task 58 - staticcheck clean, and kept clean (EO-13).** The audit's
  three unused functions, and what staticcheck finds now (an unused value
  in `cmd/mez/restore.go`, unused test helpers and fields, format
  characters in test strings): each mended or kept with the reason, and
  `make check` runs staticcheck so it stays so.
  Done 2026-11-29 (ADR-704): all twelve mended, none kept, the same on
  Windows, Linux, the Mac and the sim build. `make check` runs
  staticcheck (pinned, installed to `bin/`) over every package and the
  sim build's files. A relay test found flaky on the way (6 runs in 30)
  waits on what it means now.

### From the audit, again (numbered after 58, built before 41i)

What the second audit's parts find that the rule under Task 41 makes a
task, and what the owner brings forward of the rest. The audit
(`docs/e2e-audit-2026-11-29.md`) has each one's evidence under its ID;
41i walks each again.

- [x] **Task 59 - The kitchen's board and a bill's close, with a year
  behind them (RO-1, RO-2).** Brought forward at the owner's word on
  2026-11-29: the rule left both in `KNOWN.md` as Operations' (ADR-706,
  3), and a close and a payment are the till's routes. A station's board,
  and Start and Ready, which answer with it, read what is on the board and
  the day's tickets, not every ticket the station was ever sent: the
  board's query searched by its status (`StationBoard`, whose OR keeps
  `status` out of the index), the day's figures by when they were sent
  (`StationDay`, `sent_at` behind `status` in `station_tickets_board`),
  and the coming courses by the orders still open (`status != 'closed'`).
  A close's stock (`SoldForOrder`) is searched by the order, not through
  every movement the venue made (`stock_movements_order` is partial and
  not taken for a bound id). Each by a migration's index or by a query an
  index serves, an ADR saying which and why not the other; what each
  answers, and in what order, unchanged, the existing tests holding it.
  Proved three ways: a test reads each query's plan through the server's
  own SQLite (`EXPLAIN QUERY PLAN`, modernc) and fails on a scan of the
  venue's or the station's history; a measurement kept as
  `TestMeasureRangeReports` is (skipped unless its variable names a
  venue's database), the board, Start, Ready and a close timed on a soak's
  month and on a year grown from it; and `make sim-soak` again, the board,
  Start, Ready, a close and a payment with no slope (day 30's median
  within 2 ms of day 1's), beside 41b's numbers in the audit. Every
  display reading its board again on each order event
  (`use-kitchen-board.ts`) is how often, not how much, and stays unless
  the measurement says otherwise. `make sim`'s known list stays empty.
  Done 2026-11-29 (ADR-707): under all four, SQLite with no statistics
  takes a venue for ten rows. The board and the expo's are each two
  reads (`UNION ALL`), in the kitchen by state and on the pass by the
  pass's index; a station's day and the open orders by an index each
  (00088, the queries unchanged); a close's stock by its index named
  (`INDEXED BY`). The plan test failed five of six on the queries before.
  On a year grown before 41b's month, by the median: a board 167 ms
  before, 2.3 after; Start and Ready with it about 155, 5; a close and a
  counter sale's pay 281, 2. The soak again flat by day, pay p95 9 ms on
  day 30. Four reads found on the way with the same fault (the till's
  orders list first) are in `KNOWN.md`, the owner's.

- [x] **Task 60 - The till's orders list and "Needs attention", with a
  year behind them.** Found by Task 59 (ADR-707, "Found on the way";
  `KNOWN.md`, the audit's entry), P2 each, and brought forward at the
  owner's word on 2026-11-29. The till's orders list (`OrdersOfDay`,
  `GET /api/v1/orders/today`: the till's Orders screen, read again on
  every order event while it is open, and the back office's dashboard)
  reads the orders not closed, or opened or closed since the trading day
  began, without reading every order the venue had: its one OR read in
  parts (the open ones by `orders_unclosed`), or an index by when an
  order was opened or closed, an ADR saying which and why not the other;
  `PickupCodesOfDay`, read with it, the same. What it answers, newest
  first and capped, unchanged: an order still open from before the day,
  one opened today, one opened before the day and closed in it, and none
  closed before the day began, in a test across the day's start. "Needs
  attention" (`WorkedStations`, the stations that put a ticket on the
  pass in the week) reads that week's tickets, not every ticket the
  venue was sent (SQLite takes the board's index for `DISTINCT station`).
  Proved as Task 59 was: each in `TestTheKitchenAndACloseReadNoHistory`,
  its plan failing on the queries before; `TestMeasureKitchenAndClose`
  timing the orders list and the waiting orders too, on a soak's month
  and a year grown before it, each build by its own binary, the year on
  the SSD (2.9 ms and 54 for the orders list before, 6.7 and 132 for
  `WorkedStations`, by their plans); and the soak (`soak.mjs`) reading
  the orders list as a till with its Orders screen open does, so its
  slope is seen by day from now on (41b's soak never read it), its median
  flat by day. `make sim`'s known list stays empty. The two P3s found
  beside them (a count of the orders not closed, the expo and a station
  worked from paper) stay in `KNOWN.md`.
  Done 2026-11-30 (ADR-708): the day's orders in three reads (`UNION`),
  the open by `orders_unclosed`, named, the opened and the closed by an
  index each (00089); the pickup codes by the orders listed; Needs
  attention by the pass's index, named. On a year grown before 41b's
  month: the orders list 105 ms before, 49 after (most of it the day's
  own orders); Needs attention 143, 3.6. Every generated query planned
  with 00089's indexes and without: four had turned worse and are named
  back, and are in the plan test. Found, not mended: the hub's live
  stream reads every order the venue had, for each device at each event
  (143 ms at a year), P2, in `KNOWN.md`, the owner's.

- [x] **Task 61 - The live stream, with a year behind it.** Found by
  Task 60 (ADR-708; `KNOWN.md`, the audit's entry, "Found by Task 60"),
  P2, and brought forward at the owner's word on 2026-11-30. Every
  connected device (each till, the kitchen display, each tablet) reads
  `VenueEventsAfter` as the venue's stream moves, and `internal/service/watched`
  reads it for what the owner watches; it is searched by the venue's
  orders, each probed for events after the device's position: 9 ms at a
  month and 143 ms at a year, per device per event, so five devices are
  most of a second of the server's work for every order event after a
  year. It reads the events after the position by the events' own ids
  (`e.id > ?`: the ids only grow, so a position is a point in one
  sequence, as the query's own comment says),
  each one's order by its id alone, not every order the venue had;
  `VenueLastEventID` (read as a device connects, and by the mirror's
  replica: 8 ms and 136) finds the venue's last event without reading
  every order either. An ADR says how, and what a database holding a
  second venue costs by it (the events after a position are every
  venue's). What they answer, unchanged, in a test: the venue's events
  after a position, oldest first and capped, none of another venue's,
  each with its order's public id, table and status; the last id, and 0
  for a venue with no events. Proved as Tasks 59 and 60 were (ADR-707,
  ADR-708): each in `TestTheKitchenAndACloseReadNoHistory`, its plan
  failing on the queries before; every generated query planned with any
  new index and without it; `TestMeasureKitchenAndClose` timing both, on
  a soak's month and a year grown before it, each build by its own
  binary, the year on C:; and the soak (`soak.mjs`) keeping a device on
  the stream (Node's own `WebSocket`, the token in the subprotocol, as
  the till sends it) and timing how long a sale's events take to reach
  it, so its slope is seen by day from now on (41b's soak connected no
  device), its median flat by day. `make sim`'s known list stays empty.
  The three P3s found beside it (`OrdersByDocument`,
  `OrderEventsOfOrders`, `PickupCodesOut`) stay in `KNOWN.md`.
  Done 2026-11-30 (ADR-709): the events after a position read by their
  own ids, each one's order by its id alone (`NOT INDEXED`); the last
  event from the table's end back, not `max()`. No index added, so no
  other plan can turn. On a year grown before 41b's month, by the median:
  a device's position 133 ms before, a round's events 149, a read with
  none new 148; each under half a millisecond after, at a month and at a
  year. The soak holds the till on the stream now (`stream.mjs`): a pay
  heard 5 ms after it was sent on day 1 and 6 on day 30; the same scripts
  against the build before heard it 5 ms on day 1 and 30 on day 30.

- [x] **Task 62 - The Bills screen's "collected" is the day's money
  (RT-1).** Found by 41d, a P2 on the till by the rule under Task 41. The
  till's Bills header ("6 orders today · ₹1,562.00 collected", `GET
  /api/v1/orders/today`) adds each listed order's whole `NetPaid`
  (`OrdersOfDay` in `internal/service/order/dayorders.go`), and the day's
  list carries every order not closed whatever day it opened, so a tab
  carried over a night puts its earlier payments into today's figure: in
  41d's lab, ₹1,000 paid by card on 16 Nov on T8's order, still settling,
  counted on 18 Nov beside the day's ₹562.00 in cash. "Collected" is what
  was taken in the trading day: payments less refunds by when each was
  made, tips apart, as it says now; the list stays as it is. Tests: an
  order paid across two days, one refunded on a later day, one carried
  open, each counted in its own day. Walked again on a lab from a Monday,
  whose T8 is left settling; `make sim`'s known list stays empty.
  Done 2026-11-30 (ADR-713): "collected" is `order.Collected` over the
  day's own payments, voids and refunds (`TakingsBetween`, searched by
  the events' type and time, each event's order by its id, a void's
  payment by its order and seq), on any order of the venue, listed or
  not: a refund given today on a bill closed yesterday is today's, a void
  counts at what its payment paid, tips apart. The list is as it was.
  Walked on a pc lab from the Monday (`I:\tmp\62\lab2`, Tue 17 Nov), T8's
  #0060 open with ₹1,000.00 paid by card on the 16th: a ₹126.00 cash sale
  read "2 orders today · ₹126.00 collected" (₹1,126.00 before); T8's rest
  of ₹1,331.00 by card, ₹1,457.00 (₹2,457.00 before), the database's own
  events the same; the 18th at 09:00, T8 paid and still at its table,
  "1 order today · ₹0.00 collected" (₹2,331.00 before). `make sim` 51 s,
  its known list empty.
- [x] **Task 63 - A dish taken off before it was sent stays folded after
  the send (RT-2, the first audit's ET-7 again).** Found by 41d, a P2 on
  the till by the rule under Task 41. Task 19b (ADR-575) folds a line
  taken off before the kitchen had it to one quiet row with Undo
  (`removedBeforeSent`, `web/terminal/src/register/cart-logic.ts`), but
  the fold holds only while `!line.course_fired`, and a send fires the
  line's course for every line in it, the taken-off ones too: in 41d's
  lab two Cold Brews taken off on the tablet read `sent=false,
  course_fired=true` after T3's send, and each came back as a full
  "Void, Entered in error ₹210.00" row on the till and the tablet. A line
  that never reached the kitchen stays folded whatever its course did
  since; Undo as before (while it is the last thing on the order); a void
  after the kitchen had it keeps its full row. Which side says it (the
  till's test, or the server not firing a line already taken off) is the
  task's to choose and say. A test that the fold holds after a send and
  after its course is fired; walked on the tablet and at 1366x768.
  Done 2026-11-30 (ADR-714), on the till's side: `removedBeforeSent` folds
  a line voided as entered in error and never sent, by `sent` alone, the
  one flag that says a station had it (a ticket sets it, a carried one
  too); `course_fired` is the course's, set on every line of it when it
  fires. The server is as it was: a voided line goes on no ticket, which
  `TestToSend` now holds for a dish taken off with the bin. Walked on a
  lab from the Monday (`I:\tmp\63\lab3`): two Cold Brews on T3 taken off
  on the tablet, then sent: each stayed "1× Cold Brew removed", 37px, on
  the tablet and on the till at 1366x768, the server reading them
  `sent=false, course_fired=true`, the bar's ticket the Masala Chai alone;
  a Gulab Jamun (course 2) taken off at the till folded with Undo as the
  last thing, Undo rang it again ("Waits for Dessert") and the fold lost
  its Undo; course 2 fired on its own, the removal stayed folded and the
  new one went, one on the ticket.
- [x] **Task 64 - A credit note gives its invoice's date (RC-4).** Found
  by 41e, a P2 in tax documents by the rule under Task 41. CGST Rule 53
  (1A)(g) asks a credit note for the "serial number and date of the
  corresponding tax invoice" (or bill of supply); mez's says "Against
  invoice SLC/26-27/000055" and no date, on the paper (`escpos`'s credit
  note), the till's preview and view, and the files (the tax register's
  and the sales file's credit rows name the invoice by number alone,
  `internal/domain/export`). Plainest against an older bill: 41e's
  CN/26-27/000012, issued 18 Nov against SLC/26-27/000054 of 16 Nov. The
  note gives its invoice's date wherever it names the invoice, kept as
  issued (ADR-078: the note's own event carries it; a note from before
  reads its invoice's), at 58mm and 80mm, and a file gains it as a column
  last (ADR-482). Tests: a note the same day and one days after its
  invoice, a note from before, each file's row. Walked on a lab from the
  Monday: a note against Monday's bill, on paper and on the till. An ADR
  says what was read of the rule, and whether anything else in (1A) is
  missing, item by item.
  Done 2026-11-30 (ADR-716). `credit_note.issued` keeps its invoice's
  time (`against_invoice_at`), a note from before reading its invoice's
  own event (`AgainstAt`); projection 19, no marker. The paper says
  "Against invoice SLC/26-27/000054 of 16/11/2026", the date under the
  number where a line will not hold both; the refund preview and the
  bill's credit notes the same; the sales file "Against date" and the
  ledger file "Reference date", each last. The register never named the
  invoice (the finding said it did) and is as it was: GSTR-1's Table 9B
  has not asked for it since 2020. Of (1A), (f) (an unregistered
  recipient's name, address and State, with no threshold) and (i) (a
  signature) are missing, as on the invoice: the accountant's (`KNOWN.md`).
  Walked on a lab from the Monday (`I:\tmp\64\lab`) at 1366x768 and
  1920x1080: SLC/26-27/000054 of 16 Nov credited on the 18th as
  CN/26-27/000006 at 80mm and CN/26-27/000007 at 58mm, the till's preview
  and view, the shift's files; Z-report 2 held to the books.
- [x] **Task 65 - A payment voided after its invoice and taken again:
  the drawer, the paper and the ledger file (RT-18, RC-5).** Found by
  41e, a P2 on the till and a P2 in money by the rule. "Wrong method
  recorded" is a reason the till offers to void a payment on a closed bill
  (ADR-084: it reopens, keeps its invoice, and "Take the balance" takes it
  again). In 41e's `lab-c`, #0006 (SLC/26-27/000059) paid Rs 414.76 by
  card, the card voided, Rs 415.00 taken in cash: no job was queued, so
  the drawer stayed shut with the cash in hand (it opens only with an
  invoice's receipt, `printing.Plan`), and the only paper says Card; the
  paid step said "The receipt printed on Receipt printer." of the card
  receipt nine minutes before (`receiptState` finds the invoice's last
  receipt job); and the ledger entries file still debits Card 414.76,
  the cash, the void and the 0.24 round-off in no voucher (ADR-550, 1
  left the file as it was), where the Z-report and the sales file have
  them. Cash taken on such a bill opens the drawer; the guest can have
  paper that says how the bill was paid (by itself or on asking, the
  task's to choose and say; a copy keeps the invoice's number,
  ADR-083); the paid step says what printed now; the ledger entries file
  says the money moved after an invoice, so its Cash and Card ledgers
  come to the Z-report's payments by method. Tests for each; walked
  again in a lab: a card voided as the wrong method and taken in cash,
  the drawer kicked, the paper, the shift's files. `make sim`'s known
  list stays empty.
  Split in two (2026-11-30): the till's half is the print plan, a paper
  and the paid step; the files' half is a voucher design for money that
  moved apart from its invoice, and it is wider than the void: an
  invoice's voucher debits every payment the bill ever had (money taken
  in an earlier shift too), and a deposit on a bill still open is in no
  voucher at all, so the ledgers come to the Z-report's payments only
  when every move ADR-550 gave the sales file a row is booked. One
  session cannot do both and walk them.
  - [x] **65a - Cash taken again on an invoiced bill opens the drawer;
    the guest can have paper; the paid step says what printed (RT-18).**
    `printing.Plan` queues nothing for a `payment.tendered`: the drawer
    opens only with an invoice's receipt, and an invoice that stands
    (ADR-084) is not issued again. A payment that settles a bill whose
    invoice stands, in cash, opens the drawer (a drawer job, as an
    invoice with no receipt has, or with the paper; the part's to choose
    and say); by card or UPI, no drawer. The guest can have paper saying
    how the bill was paid now: printed by itself or on asking (the
    part's to choose and say, against ADR-083 and ADR-617: a copy keeps
    the invoice's number, and says what it is). The paid step reads the
    receipt job of this payment, not the invoice's last before it
    (`receiptState`), or says that none printed. Tests: the plan for a
    bill re-paid in cash and by card, and for an ordinary payment (no
    change); the paper at 58mm and 80mm; `receiptState` with an old
    receipt job and a new one. Walked in a lab from the Monday at
    1366x768: a card voided as the wrong method and taken in cash, the
    drawer kicked (`prints/receipt`'s `.bin`), the paper, the paid step.
      Done 2026-12-01 (ADR-717). `printing.paidAgain`: a payment after
      which an invoiced bill owes nothing, its invoice not issued with
      it, opens the drawer for cash taken since the last void, and where
      the guest held the receipt prints a copy by itself (DUPLICATE, the
      same number, the payments as they stand, "Paid again", "Round off
      on this payment"); with no receipt printed before, the drawer
      alone. The round-off is `State.RoundingPaidAgain`, sent to the
      till's slip as `paid_rounding`. The paid step read the oldest
      receipt (the queue lists newest first and it reversed them): it
      reads the newest by id, and says a copy as "The receipt for this
      payment". Walked on `I:\tmp\65a\lab`: #0001's card voided and
      Rs 773.00 taken for 772.50, the copy with its kick and 0.50, the
      paid step, then again.
  - [x] **65b - The ledger entries file books money that moved apart
    from its invoice (RC-5).** ADR-550, 1 left the Tally file as it was.
    Each move the day's sales has a row for (ADR-550, 2: taken on an
    open bill, taken earlier, Other) is booked in a voucher of its own,
    in the type and ledgers the part chooses and says (an advance held
    for the guest, a card voided and cash taken, a round-off that moved
    with it), each voucher balancing, so the shift's Cash, Card, UPI and
    Other payments ledgers come to the Z-report's payments by method and
    Round off to its cash rounding. Existing vouchers keep their rows
    and columns where they can (ADR-482). For the accountant to confirm
    after, with the ledger names it adds. Tests: ADR-550's four shift
    kinds, each against its Z-report; `make sim` holds every shift's
    ledger file to its Z-report as it holds the sales file. Walked: a
    lab's shift with a card voided after its invoice and taken in cash,
    its files read whole; the known list stays empty.
      Done 2026-12-01 (ADR-718). A voucher for each move row, after the
      documents': its money on the payment ledgers, against Round off
      (the round-off a payment taken again moved), Customer advances
      (money held before an invoice: a deposit received in, taken out by
      the invoice that kept it or by its void) and Customer credit (the
      guest's account after the invoice); Receipt, Payment, Contra or
      Journal by what it did with money, numbered "Z2-1 #0042 open". The
      Z-report counts that round-off as cash rounding, not Other
      (`zreport.RoundingMoved`, amending ADR-550, 5; `SumsVersion` 4), and
      the sales file's move row says it; an invoice's printed round-off is
      the projection's (`Invoice.Rounding`, projection 20), so paper, till
      and files read one rule. `make sim` holds every shift's ledger file
      to its Z-report, Monday's too (`checkLedgers`). Walked on
      `I:\tmp\65b\lab`: Z-report 2 (RC-5 in the shift of its invoice,
      T8's deposit applied, cash voided and taken by card, a deposit on T3),
      Z-report 4 (RC-5 the shift after its invoice: Cash rounding 0.50, no
      Other) and, after a review's MEDIUM renumbered the moves by the
      Z-report, Z-report 5 ("Receipt Z5-1 #0006 other"), their files read
      whole; the Exports card at 1920x1080.
- [x] **Task 66 - A cash in or out says what it was for and who allowed
  it, on the Z-report (RT-19).** Found by 41e, a P2 on the till by the
  rule. The till's sheet says "It goes on the Z-report, with who allowed
  it.", and ADR-663 rejected a threshold because "the Z-report lists every
  movement with who allowed it"; it lists sums ("Cash in 500.00", "Cash
  out -150.00") on the till, in the back office and on paper, its stored
  document holds no reason or name, and no other screen shows them (the
  shift's events hold them all). Each movement on the Z-report's screen
  and paper, in the same words (ADR-664): in or out, the amount, what it
  was for, who moved it and who allowed it, when; a report stored before
  reads as it did. Tests; walked on a lab: a cash out and a cash in, the
  close, the Z-report on the till, in the back office and on paper, and
  its correction. The drawer for a cash move (RT-27) is a P3, the
  owner's.
    Done 2026-12-01 (ADR-719). The stored report keeps each movement its
    drawer sums (`ZDrawer.Moves`: in or out, the amount, the reason, who
    moved it, who allowed it, when; both named), and lists it under "Cash
    in and out" after the drawer, on the till and in the back office
    (`moveLines`) and on paper (CASH IN AND OUT): "Out at 9:55 AM" and
    its amount, what it was for, "By Meera Iyer, allowed by Arjun Mehta",
    "By and allowed by Arjun Mehta" where a manager did both. A report
    stored before has none and reads as it did; its correction lists
    them. `make sim` holds Z-report 1's four. Walked on `I:\tmp\66\lab`:
    a cash in and out, the close, Z-report 2 on the till at 1366x768, in
    the back office at 1920x1080 and on paper, its correction Z-report 3
    on both, and Monday's Z-report 1 as it was.
- [x] **Task 67 - A GSTIN whose state is none is refused at setup, and a
  venue that cannot price says why (RS-9).** Found by 41g, a P2 in tax
  documents and on the till by the rule. The wizard and `POST
  /api/v1/setup` hold a GSTIN to its shape and its first two characters
  to digits (`validGSTIN` in `internal/service/firstrun`), and the
  check character where it is typed (ADR-603), past which "Keep it" lets
  an owner go; the venue's state code is cut from it. The tax engine
  takes a state of 01 to 38 or 97 alone (`validStateCode`), so a venue
  made with 99 (or 00, 39 to 96, 98) cannot open an order: every `POST
  /api/v1/orders` is a 500 "internal error", the log "invalid venue tax
  context: state code "99"" (41g's `lab-a2`). Settings already refuses
  it, building the tax context. Setup holds the GSTIN's state to the tax
  engine's rule in the wizard and on the server, in the tax card's
  words, "Keep it" or not; and a venue whose tax settings cannot price a
  sale (one made before, or a state the engine stops taking) is told so
  where it sells, naming Settings, Tax, not "internal error". Tests (the
  wizard's logic, setup's service and its HTTP refusal, the till's
  words); walked on an empty lab: 99 refused at the wizard, a valid one
  created, and the till's words on a venue given 99 in its database.
    Done 2026-12-01 (ADR-722). `tax.GSTINStateKnown`, the engine's rule,
    held where a venue's number is typed: setup and the wizard under GST
    and the composition scheme, before the check digit and whatever is
    kept, and the tax card, new or held (a composition venue holding one
    puts it right to save the card); `settings.GSTINStateWords`, generated
    into `api-types.ts`. The sale path's shape check is left as it was. A
    venue whose tax the engine refuses is a 409 `venue_not_configured` on
    the order API, and a guest's order at it or at a venue that cannot be
    read is a 409 in a guest's words; the till says "This venue's settings
    can't price a sale yet. The owner puts them right in the back office,
    under Settings." Walked on `I:\tmp\67\lab9` (stopped): 99, 39 and
    one with the box ticked refused in those words with no box; a right
    one created; the venue given 99 in its database, the till's dish "Not
    added" in the new words, the card refusing the held number and taking
    a right one, and the dish going on. A review of the diff found no
    CRITICAL or HIGH; its MEDIUM, the till's words naming Tax and
    numbering for a code that a venue's clock gives too, is mended (they
    name Settings). Found on the way and fixed: `lab.mjs` tries a page
    again when Chromium aborts it restarting its network service, which
    an empty lab lost eight times running.

### Close

- [x] **Task 41 - The audit, again (after Task 50).** `make sim`, the hand
  walks at the venue's sizes (first what neither round reached: the
  audit's "Still not walked after both rounds"), the soak, the kills, a
  restore, the upgrade from the build the venue runs. What is still open goes to `KNOWN.md`; `v0.2.0-beta.5` is cut at
  the owner's word.
  Split in nine (2026-11-29): the first audit was many walkers' and
  scripts' work over two rounds, and a usage limit cut its first round
  short (ADR-537); one session cannot run thirty days and the kills, walk
  four apps at seven sizes and write the verdict. The soak and the kills
  are not in the repository: ADR-543 brought in the rest, and the audit
  ran those two by hand (ADR-563 made the soak's venue again only to
  measure the range reports), so they are built first. Each walk is a
  part, by the audit's own areas, and opens with its share of "Still not
  walked after both rounds". Every walk is on a lab of this build
  (`build/dev/sim/README.md`, "Hand walks"), from a venue the simulation
  kept at this build; a scene set through the API is said with the
  finding. The second audit's IDs are its own, so they collide with
  neither the first's nor the earlier audits': `RC` money and data, `RS`
  setup and the command line, `RT` till, `RK` kitchen, `RG` guest, `RB`
  back office, `RO` operations; the severities are the first's (P0 to P3).
  Its document is `docs/e2e-audit-<the day 41b runs>.md`, begun by 41b
  with the first's headings; each part after it adds what it walked, what
  held and what it found, with the evidence, and puts each finding in
  `KNOWN.md`. **A part finds and does not fix.** A P0, a P1, or a P2 in
  "Tax documents and money", "The data survives" or "The till" becomes a
  task of its own in a new group, "From the audit, again", numbered after
  58 and built before 41i; any other finding is written in `KNOWN.md` with
  its severity, the owner's to bring forward. A decision that is the
  owner's or their accountant's is asked, as "What stays true" says.
  41a and 41b go first; 41c to 41h in any order; 41i last.
  - [x] **41a - The soak and the kills, in the repository.** `soak.mjs`:
    a venue from `sim.mjs`, traded for thirty days on the movable clock
    at the audit's size (about 220 bills a day spread over the day's
    hours, with discounts, voids, comps, credit notes and cash rounding),
    each day closed and its Z-report held to the books by `checkZ`, the
    range reports read at the end; it says the pay route's p50, p95 and
    worst by day, any 5xx or "database is locked", whether the invoice
    and credit series are gapless and unrepeated, and the database's and
    the WAL's size. `kills.mjs`: four sellers at tables of their own (Task
    54's crash run, kept in `D:\tmp\lab-54`, is where to start) while the
    sim binary is killed hard by its own process id at random moments
    (no clean stop: no `taskkill` or `pkill` by name, other labs run the
    same programs) and started again, many times; after each,
    `dbcheck.mjs`'s invariants, both series gapless and unrepeated, every
    sale a seller was told was paid still there, and every print job
    printed once or headed REPEAT (ADR-591). Each runs alone, with a short
    form (a few days, a few kills) that its own `*.test.mjs` checks and
    `make test` runs; neither is in `make sim`, and the time of each is
    measured and written in the README. No path of the developer's PC.
    Done 2026-11-29 (ADR-705): `make sim-soak` (about 11 minutes) and
    `make sim-kills` (about 2), the days after Monday's generator shared
    with the soak (`trade.mjs`). A request a kill left unanswered goes
    again with its own key, so the Z-report at the end says nothing was
    lost or taken twice. The parts are tested with no server (`make test`
    builds no sim binary); a short run is a flag. Both ran clean at full
    size; the kills on a build with REPEAT switched off failed as they
    should.
  - [x] **41b - The machine's run.** `make check` (staticcheck in it),
    `make build-web` within the guest's budget, and `govulncheck` clean;
    `make sim` with the tax profiles and the probes, its known list empty;
    the thirty-day soak and at least the audit's 26 kills, their numbers
    beside the first audit's (pay p95 17 ms on day 30; 7 of 7,304 jobs
    printed twice and unmarked; nothing lost); `make sim-upgrade` from the
    release the venue runs (v0.2.0-beta.2, unless the owner names
    another) and from the draft v0.2.0-beta.4, every bill the same money
    after as before, the copy taken before the migration left behind, and
    a binary of this build refusing a database a later one has opened
    (ADR-552, seen on the real binary; beta.4 and older cannot refuse, as
    `KNOWN.md` says). The credit notes of the simulation's runs, every one
    with its CGST equal to its SGST. The audit's document begun.
    Done 2026-11-29 (ADR-706), `docs/e2e-audit-2026-11-29.md` begun: all
    clean. The soak at pay p95 19 ms on day 30 (the first's 17), every
    Z-report and report held to the books; 30 kills, sound after each,
    nothing lost or taken twice, 21 of 7,410 jobs printed again and every
    one headed REPEAT (the first's 7, unmarked); both upgrades with every
    bill the same and the copy left behind; `bin/mez` itself refusing a
    newer database by name; 88 credit notes under GST, every one even.
    Two findings, neither a task by the rule above: the kitchen's board
    (RO-1) and a bill's close (RO-2) read the venue's whole history, and
    slow a little every trading day, P2 each, in `KNOWN.md`. Both brought
    forward by the owner the same day, as Task 59.
  - [x] **41c - The data survives, walked.** Split in two (2026-11-30):
    the backup's walk needs an S3 server set up on this PC, a day traded
    and killed, restores and a drive taken away, and the command line's
    is every command, flag and variable an owner can type; one session
    cannot do both and write them up.
    - [x] **41c1 - The backup and the restore, walked.** A folder backup
      set in the back office, a day's trading, a hard kill, a restore
      into a fresh directory: what comes back, the new series after a
      restore (Task 42), a job from before the restore waiting to be
      printed or let go, a damaged generation refused with the older ones
      listed, health and the back office on a failing backup, the
      restored venue's backup. First the audit's "Still not walked" for
      backup: S3 against an S3-compatible server run on this PC, if one
      runs with no account (else left, with the reason); the nightly
      whole copy and its pruning, on the movable clock (or, where the
      backup does not run on it, the nearest an agent can come, with the
      reason); a drive taken away under a running backup, as near a USB
      stick pulled as an agent can come (a `subst` drive removed, or a
      virtual disk detached), the stick itself the owner's at the venue.
      Done 2026-11-30 (ADR-710): the data survives. Killed two seconds
      after a send, the venue came back whole but those seconds' three
      sales, its database sound, the next sale SL2/26-27/000001, the
      unprinted ticket held and printed once on Retry headed REPEAT; a
      damaged run refused whole with the older offered; a drive taken
      away said plainly in seconds and the backup back by itself; a run
      and a whole copy past a week removed (aged on disk: the backup runs
      on the PC's clock). Seven P3s, in `KNOWN.md`, none a task. **S3 not
      walked against a server**: none on this PC, and running the one
      fetched (rclone) was not permitted in the session; the owner's word.
    - [x] **41c2 - The command line, walked.** What an owner runs in a
      terminal: the first run, `setup`, `pair`, `unlock`, `reset-pin`,
      `restore -list`, `version`, the config file and every flag and
      environment variable (the first audit's EO-5 to EO-8 and ES-5 to
      ES-8, walked again).
      Done 2026-11-30 (ADR-711), on the release build: an owner at a
      terminal is told plainly. Help lists every command and default;
      a mistake is two lines with the one meant; `setup` checks all before
      making anything; a folder that cannot hold a venue is one line; a
      second server is refused naming the first; `unlock` clears every
      kind of lock; `config.toml` takes a path however typed and refuses
      by file and line; every variable read, a wrong value refused by
      name. ES-5 to ES-8, EO-5, EO-6 and EO-8 mended, EO-7 as designed.
      Eight P3s in `KNOWN.md` (RS-1 wider, RS-2 to RS-8), none a task.
  - [x] **41d - The till's sale, walked.** At 1366x768, on the tablet
    (1024x768, touch) and at 1920x1080, which neither round reached. First
    the rest of the till's "Still not walked": the print queue's screen
    with a printer off, sold-out marking, two tills adding to one table at
    once, the twelve-hour session running out mid-order. Then sign-in and
    the lock, the register, a counter sale and a table's, every way to pay
    (a cashier who types 200 pays 200; a card tip over the ceiling refused
    before the card is charged), tables joined and moved, a split by item
    and equally, courses, the server stopped and back.
    Done 2026-11-30 (ADR-712), by three walkers in labs of their own,
    each finding checked against the lab's database or the code before
    it was written. Held: a cashier who types 200 pays 200; a card tip
    over the ceiling asks a manager's real PIN before the card; two tills
    on one table lose and double nothing; a sold-out dish is marked on
    every till at once; the twelve-hour session ends with the order
    whole; the server stopped is said within a second and nothing is
    queued, lost or doubled; splits add up to the paisa; the first
    audit's ET-1, ET-2, ET-5, ET-6, ET-9, ET-11, ET-12, ET-15 and ET-16
    mended. Two P2s, each a task: Task 62 (RT-1, the Bills screen's
    "collected" counts an old open order's payments) and Task 63 (RT-2,
    ET-7 back after the first send). Sixteen P3s in `KNOWN.md`.
  - [x] **41e - The till's corrections and the close, walked.** At 1366x768
    and 1920x1080. First the rest of "Still not walked": comp, a credit
    note by amount, "Give back". Then voids, discounts and their
    approvals, a reprint, a credit note by line and the whole of a bill,
    on a bill paid in rounded cash, by card, split and with a tip, CGST
    equal to SGST on each, on the screen and on the paper; cash in and
    out, a payment voided and taken again, the count, the close of day
    with orders open and the Z-report on the screen and on the paper, and
    a correction of one, each figure held to the books by `checkZ`.
    Done 2026-11-30 (ADR-715), by three walkers in labs of their own
    (`I:\tmp\41e`), each finding checked against the lab's database or
    the code. Held: five Z-reports (one a correction) to the books,
    every figure, by `checkZ` from each lab's own database
    (`I:\tmp\41e\books.mjs`); eleven credit notes of every kind even, on
    each note and line, screen and paper; comp, voids, discounts and
    their approvals, reprints, cash in and out, the blind count and a
    close with orders open. Four P2s, three tasks: Task 64 (RC-4, a
    credit note without its invoice's date), Task 65 (RT-18 and RC-5, a
    payment voided after its invoice and taken again: no drawer, no
    paper, the ledger file the old way) and Task 66 (RT-19, cash in and
    out's reasons and approver on no screen or paper). Eleven P3s in
    `KNOWN.md`.
  - [x] **41f - The kitchen and the guest, walked.** First the kitchen's
    "Still not walked": a screen left on across 04:00, the recall window
    running out, the display after the close. Then the kitchen display
    at its sizes (the kitchen's 1920x1080, the bar's 1366x768, a
    tablet's 1024x768), expo, kitchen and bar tickets on the stand-in
    printers. The guest app on two phones at 360x640, 390x844 and
    412x915: the landing to the receipt, a note, a second round, a second
    phone, the bill and UPI, trouble and the network gone.
    Done 2026-12-01 (ADR-720), by three walkers in labs of their own
    (`I:\tmp\41f`), each finding checked against the lab's database, its
    paper, a screenshot or the code. Held: a ready plate leaves the pass at
    its thirty minutes and is recalled from Done today; a board past 04:00
    keeps the night's tickets; after the close its tickets still move and
    then it says why no orders come (each read over the display's own port,
    no clock put in); every ticket's paper, a printer back on printing in
    1 to 3 s headed LATE, the expo with keys and Done today; a guest's order
    landing to receipt on two phones, Rs 693.00 on the phone, the UPI link,
    the till and the invoice. Of the first audit's kitchen and guest
    findings, EK-1 to EK-8, EG-1 to EG-3, EG-6 and EG-7 mended. No task:
    one P2, RG-1 (a new party at a table whose bill was left open on an
    earlier day joins it and is shown it), is the guest app's, the owner's
    to bring forward; twelve P3s in `KNOWN.md`.
  - [x] **41g - The back office and setup, walked.** The wizard from an
    empty data folder, wrong input at each step. The back office as owner
    and as manager at 1920x1080 and 1366x768. First the rest of "Still
    not walked": the hard lock and Unlock, the Z-report and Tips pages at
    phone width, a price file applied, and the Tally file imported into
    Tally (if the owner or their accountant has Tally to try it in; else
    left, with the reason). Then the dashboard, the menu and its choices,
    stock, staff and roles, every settings tab, printers, floor and QR
    codes, devices, Z-reports and their files, sales reports, audit and
    tips. The security probes again, on the lab's own server.
    Done 2026-12-01 (ADR-721), by four walkers in labs of their own
    (`I:\tmp\41g`), each finding checked against the lab's database, a
    screenshot, the log or the code. Held: the wizard's refusals at every
    step and the owner's first hour; the hard lock and Unlock; the
    Z-reports and Tips at 360 and 390 (but RB-11); a price file applied
    and refused whole for a bad row; Z-reports 1 to 7, a correction issued
    from its screen, the sales report and every file holding to them; the
    manager refused on screen and by the API; every probe the first audit
    held (211 of 225 routes refuse no token, 50 traversal shapes, the
    headers, the log, the setup guard). Of the first audit's setup and back
    office findings, ES-1 to ES-4 and nearly all of EB-1 to EB-19 mended.
    One P2 a task: Task 67 (RS-9, a GSTIN of no state passes setup and the
    venue cannot sell). Two P2s the owner's: RO-4 (the live stream reads
    the whole history to a device with nobody signed in) and RB-11 (the
    Z-report's tax card cut at a phone's width). Twenty-one P3s in
    `KNOWN.md`. The Tally import left: no Tally on this PC.
  - [x] **41h - What the first audit did not test and this PC can.** The
    Android tablet app in the emulator, paired with a lab: a sale to its
    payment, the network lost and back. The server built for Linux and run
    in WSL: a venue set up and a day traded on it. `mez mirror` beside a
    lab. The rest of the first audit's "Not tested at all" (the installer
    and the service, which really install on the PC they run on; Docker;
    anything over the internet; online payment; a real printer, drawer or
    card machine; a power cut; a screen reader) is written in `KNOWN.md`
    with the reason, or as the owner's to walk at the venue.
    Done 2026-12-01 (ADR-723), by three walkers (`I:\tmp\41h`), each
    finding checked. The tablet app, in a scratch emulator beside a lab,
    paired, sold a counter sale and a table's to their invoices once each,
    and came back from airplane mode and the server stopped with nothing
    lost or doubled. The Linux build in WSL ran the simulation through the
    days after with nothing found, twelve kills sound, and a venue by hand
    from setup to a restore. The mirror showed the venue's figures to the
    paisa, refused every write and followed its sales within a minute. No
    task: eleven P3s in `KNOWN.md`; the rest written with its reason.
  - [x] **41i - The verdict, and the close.** Every task the parts made is
    built, and its finding walked again. The document's verdict, plainly,
    as the first's was, its numbers beside the first's; "Done when" below
    answered line by line; what is still open in `KNOWN.md`; an ADR.
    `v0.2.0-beta.5` (the tag, the release workflow's draft) only at the
    owner's word, asked here. Phase 20 is done when "Done when" holds.
    Done 2026-12-01 (ADR-724). The machine's run again on `dfb7a189`, each
    alone: `make sim` 1 min 00 s, nothing found; the soak's month, every
    Z-report and report to the books, pay p95 12 ms on day 30 (the first
    audit's 17), nothing slowing by day; thirty kills, nothing lost or
    taken twice, every copy printed again headed REPEAT; the upgrade from
    beta.2 and beta.4, every bill the same and the copy left; `bin/mez`
    refusing a newer database by name; `govulncheck` clean; 88 credit
    notes under GST, every one even. Each task's finding walked again
    (`I:\tmp\41i`), each holding: RT-1 (Rs 158.00 collected, not the
    Rs 1,000.00 of Monday), RT-2 (the Cold Brew folded after the send),
    RT-18 (the kick and the DUPLICATE with "Paid again"), RT-19 (both
    moves named on the till, in the office, on paper and in the
    correction), RC-4 (the invoice's date at 80mm and 58mm), RC-5 (the
    ledgers to the Z-report's payments, paisa for paisa) and RS-9 (setup
    refused, the till's words). "Done when" holds line by line (the
    audit's verdict): no P0, no P1, and no P2 left in the three groups.
    Open, the owner's: RG-1, RO-4 and RB-11 (P2s outside them), 85 P3s,
    the walks only the venue can make, 35c. `v0.2.0-beta.5` asked, not
    cut. **Phase 20 is done.**

### Brought forward after the close (numbered after 67)

Phase 20 is done (ADR-724), and its "Done when" held without these. A
P2 the close left open that the owner brings forward is written here and
built under this phase's rules, walked on the build it changes; the
verdict stands as it was given.

- [x] **Task 68 - The live stream asks for a person on a till and on the
  back office (RO-4).** Found by 41g (ADR-721, 3), a P2 and a security
  finding outside the three groups; brought forward at the owner's word
  on 2026-12-01. `GET /api/v1/stream` (`serveStream`,
  `internal/api/stream.go`) takes a device's token alone, by the header
  or the `token.` subprotocol, and hands a device of any kind to the hub,
  where every REST read of an order asks for a person on the device too
  (`requireStaff`, `X-Staff-Token`: `GET /api/v1/orders` with the
  device's token alone is a 401 `sign_in_required`). Each event carries
  its whole `order.Event`: a payment's method, amount, tip and who took
  it. The hub replays history to whoever asks (`internal/hub/conn.go`):
  `from_start`; a `last_event_id` anywhere behind the latest (1 is the
  whole history less one event); a position ahead of the stream,
  replayed whole. Only a kitchen display is kept from `from_start`, and
  no screen of mez sends it (`web/shared/realtime.ts` sends
  `last_event_id`), so gating that flag alone closes nothing. The till
  and the back office open the stream as soon as they are paired, before
  anyone signs in (`RealtimeProvider` above `AuthProvider`), and a lock
  is a sign-out (`DELETE /api/v1/sessions/current`): a locked till hears
  every payment as it is made. With the till's and the office's tokens
  and nobody signed in, `from_start` brought 1,573 events back to the
  first day. A token lives in the browser's storage, so a lent, lost or
  unattended tablet reads the takings without a PIN.
  **What it does:** a till or a back office with no live session on it
  hears no order event, live or replayed. The session comes with the
  device's token as on every other route: a native client's header, a
  browser's second subprotocol entry beside the device's (never a query
  parameter, which the access log would keep; the ADR says the form).
  The session's end ends what the connection hears at once, not at its
  next reconnect: a sign-out or the lock, its expiry, or any end
  `requireStaff` would refuse, as a device's revocation cuts its socket
  now. Signing in catches up from the device's position with nothing
  lost and no screen left blank or stale (the floor, the register,
  Bills, guest requests, the print queue). What a device with nobody
  signed in still needs from the stream stays: the lock screen learning
  at once that its device was unpaired (`web/shared/auth/use-auth.tsx`),
  and whatever else the lock screen is found to read; the ADR says
  whether that is a stream of the menu, print and floor nudges alone, or
  none. Left as they are, each said in the ADR: a kitchen display (no
  person, no history, its station's topics; an expo hears the whole
  venue, payments as they are made); a guest's session (refused the
  stream, in a test); the relay (no stream away, ADR-201); the hub's
  reads by the events' own ids (Task 61).
  **Proved by** tests of the API and the hub (each kind of device, with
  a session and without, asking `from_start`, `last_event_id: 1`, a
  position ahead of the stream, and live; a session ended while
  connected, by sign-out and by expiry; a revoked device as before);
  `realtime.ts` sending the session and starting again on sign-in and
  sign-out without losing its position; the lock screen still told of
  an unpairing. The soak's device on the stream (`stream.mjs`) signs in,
  so its timing by day goes on; `make sim`'s known list stays empty.
  Walked on a lab made from `I:\tmp\41i\monday`: 41g's probe again, the
  till's and the office's tokens with nobody signed in asking
  `from_start`, `last_event_id: 1` and live, hearing no order event; a
  sale on the tablet heard on the till signed in; the till locked
  mid-shift hearing nothing, then signed in and showing what was sold
  meanwhile; the kitchen board and the expo as before; the mez app for
  tablets, in its emulator, signed in and locked. If it is larger than a
  session, split it with its ADR first: the server's half and the
  screens' cannot ship apart, since a till that sends no session would
  then hear nothing.
    Done 2026-12-01 (ADR-725). Only a kitchen display hears with nobody
    signed in (`hearsAlone`); any other device names its person on the
    open socket, `staff_token` in the hello and a `session` message as it
    changes, not in the handshake as this text offered (a sign-in and a
    lock would each be a reconnect); the hub keeps the device's place
    meanwhile and a sign-in replays the gap. The person is asked for as
    `requireStaff` asks, when named and before every batch; an ended
    session is told `sign_in_required`, and a till signed in locks.
    `bindStream` wires the auth store and the stream, tested without a
    screen. Walked on `I:\tmp\68\lab` (stopped): 41g's probe hearing
    nothing with nobody signed in, however it asked, and everything from
    its place once Meera was; the till, the tablet by touch and the back
    office each locked, sold to and signed in again on their own sockets;
    a session run out on the venue's clock locking the till by itself.
    `make sim` clean; the soak's thirty days with the till signed in on
    the stream, every pay heard. A review found no CRITICAL or HIGH; its
    refusal race and mid-batch lock are mended, and its kitchen point is
    **RO-11 (P2), a kitchen display's token replaying the history by an
    old position**, the owner's. The tablet app in its emulator was not
    walked (no AVD left, too little memory free): its page was.

- [x] **Task 69 - A kitchen display hears its tickets, not the takings
  (RO-11).** Found by Task 68's review and seen on its lab (ADR-725, 7),
  a P2 and a security finding outside the three groups; brought forward
  at the owner's word on 2026-12-01. ADR-725 leaves one kind of device
  hearing the venue with nobody signed in, the kitchen display, which
  has no person to sign in, and keeps it from `from_start` alone: on the
  lab, a `last_event_id` of 1 with the venue topic (an expo's) brought
  651 events back, 59 payments among them with their tips and who took
  them, and the live stream gives it each payment, invoice, refund,
  discount and buyer as it is made. A kitchen token sits in the display's
  browser storage, and the display asks for no PIN. Over HTTP a kitchen
  display reads its station's tickets and its Done today, the expo the
  pass; it cannot read an order, a bill or a payment. On the stream it
  uses an event only as "read the board again" (`use-kitchen-board.ts`,
  `use-expo-board.ts`, the station's Done drawer), and the expo's Done
  drawer by six types alone (`done-logic.ts`: `ticket.served`,
  `ticket.sent`, `line.voided` and the three table moves); no screen of
  the kitchen reads an event's money.
  **What it does:** a kitchen display is given on the stream no more
  than it may read over HTTP. The events that change a station's board,
  its Done today, the pass or the expo's drawer reach it as now (a
  ticket's, a line's with a station, a course fired, a note, an order
  moved, joined, parted, held, resumed, closed or reopened; the ADR lists
  them against the screens, and checks what the boards' answers carry
  that a payment changes, so no board waits for its backstop read); a
  payment, a tip, an invoice, a credit note, a refund, a discount and a
  buyer do not, live or replayed. Its replay is bounded too: a position
  further back than a reconnect's gap (the ADR says how far: the trading
  day, or a count) is answered from now with a resync, as `from_start`
  is, the board rebuilding over HTTP; a display back from a wifi blip
  still gets its gap, nothing lost. Whether an event it is given goes
  whole or as a notice (its type, order, station and table) is the
  ADR's. Left as they are: the till and the back office (ADR-725); the
  kitchen's printer.
  **Proved by** tests of the hub (a station's display and an expo, live
  and replayed by every way of asking: no money event, every board's
  event; a far position answered from now, a near one replayed), the
  dine-in loop test's display reconnecting with nothing lost, `make
  sim`'s known list empty. Walked on a lab made from `I:\tmp\41i\monday`:
  the reviewer's probe again (the kitchen's token, `last_event_id: 1`,
  the venue topic: no payment, invoice, tip or refund, live or
  replayed); the Kitchen and Bar boards and an expo through a rush, a
  bump, a recall, Done today, a dish voided, a table moved and joined
  and a bill paid at the till, each moving as before; a display's
  network dropped and back with nothing lost.
    Done 2026-12-01 (ADR-726). Every event type is decided for the
    kitchen in `internal/hub/kitchen.go` (a test fails while one is not,
    and one undecided is withheld): it is given a ticket's, a dish's with
    a station, a quantity, a void, a course fired, a note, a move, a join,
    the party's size and the order closed or reopened; never a payment,
    an invoice, a refund, a credit note, a discount, a comp, the bill or
    receipt printed, or the buyer, nor what changes none of its screens
    (the order opened, choices changed, a bill parked, a reprint). What
    it is given goes whole less its money (a dish's price, tax and
    packing, a carried dish's comp, a reopen's reason) and with no order
    status: the generated event type stays true, so no notice form. A
    position more than 500 behind the stream (the soak's busiest hour),
    or ahead of it, is answered from now, the boards reading themselves
    again. Walked on `I:\tmp\69` (stopped): the reviewer's probe
    welcomed at the latest and replayed nothing however it asked, where
    the signed-in till was replayed 657 events, 195 of them money; of a
    sale with a discount, a buyer and a tip the kitchen heard the dishes
    and tickets alone. The Kitchen, the Bar and an expo through the whole
    scene, each moving as before, the bill paid with a tip moving nothing
    and heard by none, the dessert fired after it reaching the Kitchen
    and leaving its Coming; the Kitchen's network cut and back, welcomed
    from its own place and replayed its gap. Seen as before: a station's
    display shows a table joined at its next board read (ADR-589).

- [x] **Task 70 - A new party at a table is not joined to a bill left
  open on an earlier day (RG-1).** Found by 41f (ADR-720, 3), a P2 in the
  guest app, outside the three groups; brought forward at the owner's
  word on 2026-12-01. A table's code reads the table's unclosed order
  whatever its day (`UnclosedOrderAtTable`, behind the session check's
  `ticketOf` and an accepted round's `ticketAt`; ADR-214, ADR-262), and
  a shift's close carries an open order to the next day. In 41f's lab-c
  a second phone at T8 on Wednesday ordered a Masala Chai, and the till's
  request read "New phone at Table T8 / Asks to join the table's open
  bill. Accept if it is with the party there." (`requestHeading`,
  `web/terminal/src/requests/request-logic.ts`), naming neither the bill
  nor its day: Monday's #0060, Rs 1,394.00 still owed. Accepted, the chai
  went onto #0060 and the phone was shown Monday's dishes, "Paid
  Rs 1,000.00" and "Pay Rs 1,394.00 by UPI". Declined, the new party
  cannot order from its phones at that table at all while the old bill
  stands: Decline is no way out for them.
  **What it does:** staff are never asked to put a new party on a bill
  without being told which bill. The request names the bill it would
  join (its number, its total and what it still owes), and when that bill
  was opened on an earlier trading day, that day, first. And the new
  party can be given a bill of its own: the request offers a new bill
  beside joining the old one (a second party at the table, ADR-578's
  `another_party`), and a phone whose round opened that bill is bound to
  it and reads only it: the session's check and the phone's bill go by
  the ticket the session is bound to, not the table's oldest
  (ADR-262's "the ticket open there now" read as "a ticket open
  there"). The old bill's own phones read it as before. The ADR says:
  whether a new bill is offered at a table whose open bill is today's
  too (strangers at a long table, ADR-578) or only an earlier day's;
  what the floor and the till show for a table holding an earlier day's
  bill and a new one; whether a phone landing at a table whose only open
  bill is an earlier day's is handed a session as at a free table; and
  where guests pay first (ADR-262: a round is held until paid), whether
  the same choice is made there or the round opens its own bill. Left as
  they are: two parties' bills joined on purpose (ADR-644); the close
  that carries an open order; Decline.
  **Proved by** tests of the service (a round at a table holding an
  earlier day's open bill: onto it only when staff join it; as a new
  bill, its phone bound to that bill and reading it alone, the old one
  untouched and its own phones unaffected; a same-day bill as the ADR
  says; a paid-first round as the ADR says), the API's request carrying
  the bill it would join, and screen tests of the request's words and
  its answers at the till's sizes. `make sim`'s known list empty (a new
  scenario, if one is wanted, goes last among Monday's sales). Walked on
  a lab made from `I:\tmp\41i\monday` (T8 holds #0060, carried from
  Monday): 41f's walk again, a phone at T8 the next day ordering a chai;
  the till's request naming #0060 and its day; a new bill giving the
  phone its own bill with the chai alone, the floor and the till
  showing T8's two bills and #0060 as it was; joining as before, now
  knowingly; a phone at a table with today's bill asking as the ADR
  says. If it is larger than a session, split it with its ADR first.
  Split in three (2026-12-01, ADR-727): a guest's sitting is read as
  "the table's oldest bill" in nine places (the landing, the session's
  check, a round, the bill, its QR, sharing, "I have paid", the quote,
  an accepted or paid round's ticket), and the request's words, staff's
  answer and the paid-first path each want their own tests and walk. A
  table with two bills showed one more thing the text missed: the new
  party's second phone would be asked to join the oldest, so a request
  names every bill open at its table, and staff say which.
  - [x] **70a - The request names the bills it could join.**
    `guestRequestResponse` gains `joins` (ADR-727, 1): the table's open
    bills, the oldest first, each with its id, daily number, trading
    day, whether that day is earlier than the venue's current one, its
    total and what it still owes. The till's request says them
    (`requestHeading`, `request-logic.ts`), an earlier day's first and
    plainly; Accept and Decline as now. Tests of the API (a table with
    an earlier day's bill, with today's, with both, with none; a joined
    table's bill named as its party's) and of the words at the till's
    and the tablet's sizes. Walked on a lab from `I:\tmp\41i\monday`: a
    phone at T8 the next day ordering a chai, the request naming #0060,
    its day and the Rs 1,394.00 still owed; a phone at a table seated
    today, its bill named as today's.
    Done 2026-12-01 (ADR-727, its Seen for 70a). `OpenBillsAtTable` reads
    the bills as `UnclosedOrderAtTable` reads the oldest; a bill that
    will not project is left out and logged, and the request then reads
    as before. The till names the oldest (the one Accept joins), the
    others after it, an earlier day's in `warning` ink. Walked on
    `I:\tmp\69\lab70a` (stopped): T8's request named #0060, left open
    since 16 Nov with Rs 1,331.00 of Rs 2,331.00 owed (this Monday's,
    before 41f's chai), T3's #0001 as today's, on the till at 1366 and
    the tablet at 1024.
  - [x] **70b - Staff say which bill; a phone's sitting is its session's
    bill (the server).** ADR-727, 2 to 4: accepting takes `order` (one
    of the table's open bills, refused if no longer) or `new_bill` (a
    second party's order for the round, refused at a joined table as
    ADR-578 refuses it), the oldest with neither; a session good while
    its bound order is open at its table; the phone's round, bill, QR,
    sharing, "I have paid", charges and quote by its bound bill
    (`UnclosedOrderAtTable` left to a phone bound to none); a paid round
    by a phone bound to none going onto the oldest of today's bills, or
    opening its own where every open bill is an earlier day's. Tests of
    the service and the API (two bills at a table, each phone reading
    and ordering onto its own and never the other's; the old bill's
    phones unaffected; the second phone of the new party joining the
    new bill by request; an answer naming a bill closed meanwhile;
    paid first both ways). `make sim` clean.
    Done 2026-12-01 (ADR-727, its Seen for 70b): `acceptedOnto` takes
    the bill named or a new one (key `new-bill:` and the round's id);
    `billOpenAt` holds a session to its bill; `SittingTicket` is what
    the phone's reads go by, through the charges too; `paidOnto` places
    a paid round. No screen changed.
  - [x] **70c - The till answers with the bill, and the walk.** The
    request's answers, joining each open bill and a new bill, the first
    by the bills' days (ADR-727, 2), at the till's and the tablet's
    sizes; screen tests. Walked on a lab from `I:\tmp\41i\monday`: 41f's
    walk again, a phone at T8 the next day ordering a chai; a new bill
    giving the phone its own bill with the chai alone, the floor and the
    till showing T8's two bills, #0060 as it was and its own phones
    reading it; the new party's second phone joining the new bill by
    request; joining #0060 as before, now knowingly; a phone at a table
    seated today offered joining first.
    Done 2026-12-02 (ADR-727, its Seen for 70c): `billOptions` and
    `acceptBody` in `request-logic.ts`, a radio group on the card, and
    the heading's words asking staff to choose. Walked on
    `I:\tmp\69\lab70c` (stopped) as the text says, each phone reading
    its own bill. **Task 70 is done.**

- [x] **Task 71 - The Z-report's figures read whole on a phone
  (RB-11).** Found by 41g (ADR-721, 3), a P2 in the back office, outside
  the three groups; brought forward at the owner's word on 2026-12-01.
  The tax card's row is one grid of four
  (`web/shared/zreport/ZReportView.tsx`: the tax and its rate, "on", the
  taxable value, and the tax with `min-w-28`), so at 360x640 Z-report
  2's CGST 2.5% read "₹296.8" for 296.86, its last digit under the
  card's edge, and at 390x844 the amounts crossed it; the page keeps
  about 40px a side and the card is 265px wide at 360. The owner reading
  the night's tax on a phone cannot read it whole. The paper and the
  screen at 1366 and 1920 are whole. The view is the till's
  (`ZReportScreen` in `ShiftPages`) and the back office's alike.
  **What it does:** every figure on a Z-report reads whole at 360, 390
  and 412 wide, the tax card's first: at a narrow width a tax's row keeps
  its name, rate and amount on one line and its taxable value under them
  ("on ₹11,874.40"), or as `docs/design/screens/zreport.md` is changed
  to say, with the widest figures a venue has walked (a crore's takings,
  a rate such as 28%, a long tax name, a cess). Every other card of the
  report is held to the same widths (Sales, the payments and tips, the
  drawer, the counts, by category, by channel, a correction's), and one
  that cuts is mended the same way. At 768 and wider the screen is as it
  is; the paper is not touched.
  **Proved by** a screen test of the tax row's two layouts (what jsdom
  cannot lay out, the lab proves; the test holds the structure), and
  walked on a lab of 41g's kind (a venue through the days after,
  `sim.mjs --until days`, Z-reports 1 to 7): every Z-report at 360x640,
  390x844 and 412x915 in the back office and on the till, each card's
  and each figure's right edge inside the page by its bounding box, not
  by eye; at 1366 and 1920 as before.
    Done 2026-12-02 (ADR-728). The walk found more than the tax card:
    Payments and Cash drawer at 360 (a total's large figure beside a
    label that cannot wrap; Expected's last digit under the card's
    edge), and Exports at 360 to 412 (the file's name cut and its size
    gone; in the list's day panel the size was cut at every width).
    With a crore's takings a total's figure alone was wider than the
    card at 360, so the chrome gives way first: below 640 the report
    keeps no side padding over the back office's and its cards are 16px
    inside, 294px at 360 where it was 215. A tax's row is two lines on a
    card under 24rem (a container query: the side nav makes the card
    narrower at 768 than at 767), a total's figure goes under its label
    where they do not fit, and a file's size is never cut. Walked on
    `I:\tmp\71\lab` (stopped), from a venue through the days after
    (`I:\tmp\71\days`), Z-reports 1 to 7, every run of text measured
    against its card, the page and any box that clips it: 28 of 42 back
    office views cut on the old bundle, none of 42 on the new, none of
    42 with the reports stretched to a crore (28%, a cess, a long tax
    name, long staff names), and on the till none of 35 from 640 to
    1920, real or stretched, its one line at 360 to 412. At 640 and
    wider every card and figure sits where the old build put it, on the
    till all 5,470 boxes and in the back office all but the Exports card
    at 768, taller by the file's size that was cut there.

- [x] **Task 72 - The owner whose answer to Create was lost reaches the
  till without a terminal (SET-41).** Found by the wizard's last walk
  (Phase 19 Task 23b5e, ADR-523), a P2 in setup, outside the three
  groups; brought forward at the owner's word on 2026-12-04. The server
  keeps the venue its Create made, the setup token that made it and the
  tab's attempt in memory alone, for the first pairing code's ten
  minutes (`lastMade`, `internal/api/setup_again.go`; SET-27, ADR-520),
  and Create spends the token's file. So when mez stops inside Create,
  after the venue is written and before its answer reaches the tab (a
  power cut, a Windows update, the service restarted), and is started
  again, the tab's Try again holds a spent token and an attempt nobody
  remembers: it is told `already_set_up`, and the wizard shows Already
  set up ("This venue has been set up already. Pair this device to use
  it, with a code from Devices in the back office, or from mez pair on
  this computer."). On a venue just made no device is paired, so the
  back office cannot be opened, and `mez pair` is a terminal command;
  the wizard's pairing, the owner's sign-in, the invoice prefix and its
  printer, mez Cloud and Another device steps never run; and the owner
  whose answers made the venue is told it was set up as though by
  someone else. A reboot is worse: the tab and its attempt are gone
  (React state, `SetupWizard.tsx`), and the shortcut opens the pair
  screen, which names Devices in the back office as where a code comes
  from. ADR-520 rejected keeping the answer across a restart ("the
  token and the means of a code on disk beside the database") and
  ADR-523's Cost says the owner meanwhile pairs with `mez pair`.
  **What it does:** the owner whose answers made the venue reaches the
  till signed in, at the computer mez runs on, with no terminal and no
  code from anywhere, whether the answer was lost, mez restarted or the
  tab closed: the tab that made the venue, tried again after a restart,
  is answered as before a restart and goes on through every step after
  Create, told plainly that the venue was made with its answers; and a
  venue no device has ever paired with is not a dead end at this
  computer. A second tab, and any device away from this computer, are
  told what they are told now (SET-16, ADR-267). The ADR says, and
  weighs ADR-520's rejection again on its merits: how the answer
  outlives a restart (kept with the venue in Create's own transaction,
  as hashes of the token and the attempt and no code, a fresh code made
  when answered, or otherwise) and for how long (the first code's ten
  minutes, a day, or until a device first pairs); what this computer
  offers where no tab can prove it made the venue (a reloaded tab, a
  reboot), such as pairing this device with the owner's PIN while no
  device has paired yet, weighed against ADR-270 (every user and program
  on the machine reaches loopback) and ADR-260 (a failing PIN locks);
  and the words the owner is given in each case. Left as they are: the
  setup token and its link (ADR-270); a venue's pairing once a device
  has paired; `mez pair` and `mez setup`; I had mez before (the
  recovery).
  **Proved by** tests of the API (a venue made, the server made anew
  over the same data directory as a restart is, the tab's try again
  answered with a fresh code; past the ADR's window, and another tab,
  and a caller away from this computer, not; whatever the ADR gives a
  venue with no device paired, and that it ends once one pairs) and of
  the wizard's logic (the words and the way on for a venue this tab
  made against one it did not), in the same transaction as Create where
  the ADR keeps anything. Walked on an empty lab (`lab.mjs make
  --empty`): the wizard to Create, its answer cut after the venue is
  written (`page.route`, the request let through and its answer
  dropped), `lab.mjs server stop` and `start`, Try again: paired, the
  owner signed in, the prefix set, the printer, mez Cloud and Another
  device steps, the till. Then a second empty lab the same way with the
  browser's page closed instead of tried again and mez opened afresh at
  localhost, as after a reboot: the till reached as the ADR says. A
  second tab told Already set up, as now. If it is larger than a
  session, split it with its ADR first.
  Split in two (2026-12-04, ADR-729): the answer kept across a restart
  is a table, Create's transaction and the API's, with its own tests and
  walk; a reboot leaves no tab to prove anything, and its way on, an
  administrator's leave through the shortcut, is `mez open`'s and
  Windows', with its own. The owner's PIN at this computer was weighed
  and rejected: the lockouts are counted per device.
  - [x] **72a - The answer to Create outlives a restart.** ADR-729, 1
    and 2's first half: Create writes `setup_answers` in its own
    transaction (hashes of the token spent and the tab's attempt, the
    device named, until when), `answerAgain` reads it in place of
    `lastMade`, good until a device first pairs or a day; the wizard,
    answered after its own Create went unanswered, says the venue was
    made with these answers and goes on. Tests of first run (the row
    with the venue or neither, nothing of the token or a code in it),
    of the API (a server made anew over the same data directory answers
    the tab with a fresh code; past a day, after a device pairs,
    another attempt, the token alone, a caller away: not; the row
    removed when found spent) and of the wizard's words. A schema
    change, so the old binary's view of it as the schema test asks, and
    `make sim` clean. Walked on an empty lab (`lab.mjs make --empty`):
    the wizard to Create, its answer dropped after the venue is written
    (`page.route`), `lab.mjs server stop` and `start`, Try again: told
    the venue was made with these answers, paired, the owner signed in,
    the prefix set, the printer, mez Cloud and Another device steps, the
    till; a second tab told Already set up as now.
    Done 2026-12-04 (ADR-729, its Seen for 72a). Migration 00090 makes
    `setup_answers`; first run writes it in Create's transaction
    (`keep`, `again.go`), `Service.Again` reads it, and the pairing
    removes it in its own transaction (`Redeem`), which the walk showed
    was wanted: removed only when read again, a Create answered first
    time, never read again, left its row in the database for good. `lastMade` is gone. The wizard
    leads the steps after Create with "Your venue is made, with the
    answers you gave before mez stopped answering" where a try settled
    a lost answer (`settlesALostAnswer`, `readyLead`). Walked twice on
    empty labs (`I:\tmp\72a\lab1`, `lab2`, stopped), the second on the
    final build: Create's answer dropped after the server's 201, the
    server killed and started, the token's file gone; Try again led
    with those words, paired Counter 1 with a second code (the first
    unused), signed Asha Rao in, set LAC, and ran the printer, backup,
    mez Cloud and Another device steps to Open the shift; the kept
    answer gone with the pairing; a second tab told `already_set_up`.
  - [x] **72b - A venue nothing has paired with is paired at its
    computer.** ADR-729, 2's second half, 3 and 4: `GET /api/v1/setup`
    tells a caller at this computer `unpaired`; the pair screen there
    says how; the wizard told Already set up after its own lost answer
    says so and points to the shortcut; `mez open` asks an
    administrator's leave and runs `mez pair` for this computer, its
    code handed back through a file in the person's temporary folder,
    and opens the till at `#code=`. Tests of the API (`unpaired` to a
    caller here alone, false once a device pairs), of `mez open` with
    its machine stood in for (unpaired, paired, leave refused, the
    code's file late or missing, not Windows), of `mez pair`'s file and
    of the screens' words. Walked on an empty lab: Create's answer
    dropped, the server stopped and started, the page closed; mez
    opened afresh at localhost, the pair screen's words; then `mez open`
    against the lab, the leave given (by hand where Windows asks), the
    till paired and the owner signed in; once paired, `mez open` as
    before.
    Done 2026-12-04 (ADR-729, its Seen for 72b). `Unpaired` in first
    run and `unpaired` on the status; `pair-words.ts` for the pair
    screen; `takenAfterALostAnswer` and `lostTakenWords` in the
    wizard; `till` and `pairHere` in `cmd/mez/open.go`, `elevatePair`
    (`ShellExecuteExW`, its process waited on) in `open_windows.go`,
    `-first` and `-code-file` in `mez pair`. Walked on `I:\tmp\72b\lab`
    and again, after the review's mends, on `lab2` (both stopped):
    Create's answer dropped, the server killed and started, mez opened
    afresh at localhost showing the shortcut's steps; then the real
    `mez open` against the lab (`I:\tmp\72b\open.ps1`, its browser a
    stand-in that records the address, so no Edge window opened on the
    desktop): Windows asked its leave, the owner gave it, `mez pair`
    ran as an administrator, and the till was handed `#code=AZKB-4XJH`
    in 4 s, which, opened in the lab's till, paired "Counter" and let
    Asha Rao sign in at Open the shift. Run again once paired: no leave
    asked, the plain address. **Task 72 is done.**

- [x] **Task 73 - A lost answer's notice says what happened, and Already
  set up is heard (SET-42, SET-43).** Found by the wizard's last walk
  (Phase 19 Task 23b5e, ADR-523), two P3s on the screens Task 72 changed;
  brought forward at the owner's word on 2026-12-04. SET-42: Create sent
  and not answered shows "That did not work" (`Creating`'s title,
  `SetupWizard.tsx`) over "mez did not answer at localhost:7777, so this
  page does not know whether the venue was made...": the heading says it
  failed where the words say nobody knows, and the venue was most often
  made. SET-43: Already set up, reached by Create (a second tab, or a
  lost answer's try that cannot be answered, ADR-729) or by the gate's
  Check again, leaves the focus on the page and is not announced: it is a
  `SetupFrame` mounted afresh with no `arrival`, and `useStepArrival`
  moves the focus only when its key changes in a frame already mounted,
  to the card's first `h2`, where the notice's heading is an `h1`. A
  keyboard is left nowhere and a screen reader hears nothing, on the
  screen whose one button is the way on.
  **What it does:** a Create gone unanswered is headed as what it is (for
  instance "mez did not answer"), its words and Try again as they are
  (SET-36), and every heading `Creating` gives is one function with a
  test. Already set up, however it is reached, arrives as Create's other
  notices do (SET-40): the focus on its heading as it appears, and said
  once to a screen reader, the heading and its words, its button next
  by Tab; the words themselves as Tasks 72a and 72b left them. Left as
  they are: the steps' own arrivals, Create's other notices, the words of
  both notices.
  **Proved by** screen tests of the headings for each failure (the
  unanswered one apart from a refusal) and of Already set up's arrival as
  the wizard's tests can hold it (its frame given an arrival, its
  heading focusable, its words in one announced region), and a walk on
  an empty lab (`lab.mjs make --empty`, the steps in
  `I:\tmp\72a\lab2\steps\`): Create's answer dropped, the heading read;
  then a second tab opened from the setup link and its Create told the
  venue is set up, `document.activeElement` its heading and the page's
  accessibility tree holding the notice once; the gate's Check again the
  same; Tab reaching Pair this device. At 1366x768 and 390x844.
    Done 2026-12-04 (ADR-730). `creatingTitle` in `setup-logic.ts`
    heads an unanswered Create "No answer from mez" (not "mez did not
    answer", the notice's own first words, which a screen reader would
    say twice running); `useStepArrival` takes `onMount`, which
    `SetupFrame` gives where it has an `arrival`, and focuses the card's
    first `h1` or `h2`; Already set up has the arrival "taken" or
    "taken:lost" and its words in the alert. Walked on `I:\tmp\73\lab`,
    `lab2` and, after the review, `lab3` (stopped; `steps\walk73.mjs`), three
    tabs each in a context of its own: A's Create answered 201 and
    dropped, headed "No answer from mez"; B at 390x844, its Create told
    the venue is set up, and C at the locked notice, its Check again,
    each with the focus on the `h1` "Already set up", one alert, the
    notice once in the accessibility tree, and Tab next on Pair this
    device; a device paired by hand and A's Try again the same, with the
    lost answer's words.

- [x] **Task 74 - The desktop shortcut opens the till after the computer
  is turned on, for a person who is not an administrator, and never fails
  unseen.** Found by the owner on an installed PC, 2026-12-05: a
  double-click did nothing, Run as administrator opened it. A stopped
  service is started with the right to start alone; every failure of
  `mez open` from a shortcut is shown in a box; a `config.toml` the
  person may not read does not stop the till opening.
    Done 2026-12-05 (ADR-731). `winsvc.Service.Start` asks the Service
    Control Manager itself for `startRights` (the library asked for the
    right to stop too, which the installer's entry for signed-in users
    does not give, so Windows refused it: shown on `AppVClient`, the same
    entry); `openCommand` shows in a box what no box has said, where the
    process has no console; `config.LoadArgsWithoutFile` for a
    `config.toml` refused to this person. Seen on the developer's PC,
    started as a shortcut starts it: beta.2's `mez open` with a
    `config.toml` left to the administrators gone with nothing shown, this
    build's with its box up. **Not seen**: a stopped service started by a
    person who is not an administrator (no service on the developer's PC);
    the owner's, with this build's installer, on the venue PC.

## Done when
The simulation runs clean from the repository; a credit note can be issued
on any bill and its CGST equals its SGST; an old binary refuses a newer
database and an upgrade leaves a copy behind; `govulncheck` is clean; a
cashier who types 200 pays 200; and a second audit finds no P1 and no P2
in "Tax documents and money", "The data survives" or "The till".
