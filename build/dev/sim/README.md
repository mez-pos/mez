# The simulation

The end-to-end audit of 2026-11-16 (ADR-537), brought into the repository
(Phase 20 Task 1). It drives a venue over the HTTP API as its devices do,
keeps its own books, and holds every order and Z-report to them. Node 20 or
later, no dependencies.

## Make the venue

```sh
make sim-build                                   # bin/mez-sim, the clock that moves (ADR-538)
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

## What is where

| File | What it is |
|---|---|
| `lib.mjs` | the client: `useVenue(dir)` (or `MEZ_SIM_DIR`), `http`, `Actor` (signed-in staff on a device), approvals, findings, the clock (`setClock`, `advance`) |
| `pos.mjs` | the till, kitchen and guest's phone; `audit(order)`, which works every total out again from the order and the menu's rates; `Ledger` and `Books`, the simulation's own count; `checkZ`, which holds a Z-report or a sales report to it |
| `printers.mjs` | stand-in ESC/POS printers that keep and decode every job |
| `server.mjs` | the sim binary started on a loopback port, refused if it is not a sim build |
| `backoffice.mjs`, `data/` | the owner's hour in the back office, and the spreadsheets it imported (and the two bad ones it saw refused) |
| `configure.mjs` | staff, floor, printers, rules, receipt, till, recipes, stock, codes, devices |
| `venue.mjs` | makes the venue (`makeVenue`) or starts one made before (`runVenue`) |
| `books.test.mjs` | the checks, checked: `make test` runs it |
| `testdata/` | `shift.json`, a real shift recorded from the server, which the tests spoil one thing at a time; `capture.mjs` records it again (after `make sim-build`), and writes nothing unless every check passes on it |

What the checks do not yet hold an order to: with tax inside the price,
the tax by rate (the profiles of Task 1d walk it); an order discount against
the percentage or amount it was given as (only that each line carries its
fair share of it); the counted cash against what was counted.

A venue folder holds `state.json` (tokens, staff ids and PINs, table ids and
codes, menu ids), `clock.txt`, `venue/` (the data directory), `prints/` and
`logs/`.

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
