# The simulation

The end-to-end audit of 2026-11-16 (ADR-537), brought into the repository
(Phase 20 Task 1). It drives a venue over the HTTP API as its devices do,
keeps its own books, and holds every order and Z-report to them. Node 20 or
later, no dependencies.

## make sim

```sh
make sim
```

builds the sim binary (`bin/mez-sim`, the clock that moves, ADR-538), makes
a venue in the OS's temp folder, runs its Monday and the days after, and
holds every finding to `known.json`. It fails on a finding the list does not
name, and on one the list names that the run no longer raised. **About 30
seconds** on the developer's PC (2026-11-16: the venue 1 to 4 s, Monday 15 s,
the days after 13 s), after the build. It is not part of `make check`.

A run that is as known removes its folder; one that is not keeps it and says
where: the venue, `prints/`, and `logs/` with each day's findings and notes
(`day1-findings.json`, `days-findings.json`), the reports and exports, the
server's log, and `sim-result.json`. `node build/dev/sim/sim.mjs --keep`
keeps a clean one too; `--notes` says each day's notes as they come;
`--until venue|monday` stops early.

## The known list

`known.json` names each finding the simulation raises that the audit already
has: the stage that raises it (`venue`, `monday`, `days`), the simulation's
id, the audit's ID, and the Phase 20 task that clears it (or `null`, with
why). `says`, when given, is words the finding's text must hold, so another
refusal under the same id is not taken for the known one. **The task that
clears a finding takes its line out**, in the same change: `make test`
(`known.test.mjs`) fails on a line whose task is ticked in `phase-20.md`, on
an audit ID that is not a row of the audit, and on an id no script raises.
A finding of `SCENARIO` is a script that broke, and is never listed.

## One day alone

A day runs once on a venue: its clock only goes forward. To run Monday on
its own, make a venue and run it there:

```sh
node build/dev/sim/venue.mjs --dir /tmp/saffron
node build/dev/sim/day1.mjs --dir /tmp/saffron        # --quiet: no notes
```

To run the days after more than once, keep a venue whose Monday has run and
copy it for each run (the server is stopped when the run ends, so the copy
is whole):

```sh
node build/dev/sim/sim.mjs --until monday --dir /tmp/monday
cp -r /tmp/monday /tmp/try1 && node build/dev/sim/days.mjs --dir /tmp/try1
```

Each starts the venue's printers and server, runs the day, stops them, and
holds the day's findings to that day's lines in `known.json`.

## Make the venue

```sh
make sim-build
node build/dev/sim/venue.mjs --dir /tmp/saffron   # or no --dir: a new folder in the OS's temp
```

That is Saffron Lane Cafe as the audit had it: GST with tax added on top,
25 dishes in six categories, seven groups of choices, stations Kitchen, Bar
and the expo Pass, four tax classes, twelve tables with guest codes, sixteen
stock items with recipes, seven staff in six roles, five paired devices and
three printers. `mez setup` and `mez pair` make the venue, `backoffice.mjs`
does what the owner did by hand, `configure.mjs` the rest of the owner's day,
with no browser. Made from nothing it equals the audit's own snapshot in
every setting, dish and table; only the printers' addresses and the staff's
start times differ. Its findings (`logs/venue-findings.json`) are the audit's:
a PIN of 0000 accepted, two staff of one name.

`--keep-running` leaves it serving; `--at "2026-11-15 20:00"` (IST) is the
venue's clock at setup, the evening before the scripted Monday.

## The days

**Monday** (`day1.mjs`), 16 November 2026: twenty-two scenarios from the
open to the close. Counter sales in cash, card and UPI with rounding and
tips; four tax classes on one bill; a table of three over two courses, split
three ways; a void, a comp and a discount, each approved; hold, move, join and
split by item; credit notes; a guest ordering from the table's code; sold
out; a price and a tax rate changed with a table open; cash in and out; the
bar's printer switched off; the same request twice; who may do what; thirty
sales at once; a table left open over the close; then the blind count, the
Z-report held to the simulation's own count, the tip pool and the exports.

**The days after** (`days.mjs`), with sales drawn from a seeded generator so
a run repeats: Tuesday's two shifts and Monday's table settled, a sale past
midnight, Wednesday's tips by role weight and a shift that runs past the
04:00 day start, 31 March into 1 April (the invoice series of the new
financial year), and then every report, by day, week and month, every CSV,
the audit trail, and each shift's Tally, tax register and sales files, each
held to the simulation's books.

## What is where

| File | What it is |
|---|---|
| `sim.mjs` | `make sim`: the venue, Monday, the days after, the known list |
| `day1.mjs`, `days.mjs` | Monday, and the days after; each runs alone too (`alone.mjs`) |
| `known.json`, `known.mjs` | the findings already known, and the comparison a run is held to |
| `lib.mjs` | the client: `useVenue(dir)` (or `MEZ_SIM_DIR`), `http`, `Actor` (signed-in staff on a device), approvals, findings, scenarios, the clock (`setClock`, `advance`) |
| `pos.mjs` | the till, kitchen and guest's phone; `audit(order)`, which works every total out again from the order and the menu's rates; `Ledger` and `Books`, the simulation's own count; `checkZ`, which holds a Z-report or a sales report to it |
| `printers.mjs` | stand-in ESC/POS printers that keep and decode every job |
| `server.mjs` | the sim binary started on a loopback port, refused if it is not a sim build |
| `backoffice.mjs`, `data/` | the owner's hour in the back office, and the spreadsheets it imported (and the two bad ones it saw refused) |
| `configure.mjs` | staff, floor, printers, rules, receipt, till, recipes, stock, codes, devices |
| `venue.mjs` | makes the venue (`makeVenue`) or starts one made before (`runVenue`) |
| `books.test.mjs`, `known.test.mjs` | the checks and the known list, checked: `make test` runs them |
| `testdata/` | `shift.json`, a real shift recorded from the server, which the tests spoil one thing at a time; `capture.mjs` records it again (after `make sim-build`), and writes nothing unless every check passes on it |

What the checks do not yet hold an order to: with tax inside the price,
the tax by rate (the profiles of Task 1d walk it); an order discount against
the percentage or amount it was given as (only that each line carries its
fair share of it); the counted cash against what was counted.

A venue folder holds `state.json` (tokens, staff ids and PINs, table ids and
codes, menu ids, and what a day leaves for the next), `clock.txt`, `venue/`
(the data directory), `prints/` and `logs/`.

## The clock

`clock.txt` is the seconds the venue is ahead of the PC (ADR-538). Every
command of the sim binary reads it, so `setup`, `pair` and the server agree.
It only goes forward: `setClock("2026-11-16 08:00")` refuses a time more than
a minute behind the venue's. A staff session lasts 12 hours of the venue's
clock, so a script signs in again after a jump.

## The printers

mez takes a printer on this computer at port 9100 only, so the three
stand-ins are `127.0.0.1` (receipt), `.2` (kitchen) and `.3` (bar), at 9100
(`--printers 127.0.5` for another set; macOS needs an alias per address).
What each was sent is in `prints/<printer>/<n>.txt`, and a line per job in
`prints/index.log`. `touch prints/bar.down` switches the bar's printer off.
