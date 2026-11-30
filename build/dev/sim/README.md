# The simulation

The end-to-end audit of 2026-11-16 (ADR-537), brought into the repository
(Phase 20 Task 1). It drives a venue over the HTTP API as its devices do,
keeps its own books, and holds every order and Z-report to them. Node 20 or
later, no dependencies (the hand walks drive a browser found on the PC:
"Hand walks", below).

## make sim

```sh
make sim
```

builds the sim binary (`bin/mez-sim`, the clock that moves, ADR-538), makes
a venue in the OS's temp folder, runs its Monday, the days after and the
probes, holds its database to what must always hold (`dbcheck.mjs`, below),
then makes a venue for each of the other five tax profiles and trades it,
and holds every finding to `known.json`. It fails on a finding the list
does not name, and on one the list names that the run no longer raised.
**About 40 seconds** on the developer's PC (2026-11-16: the venue 1 to 4 s,
Monday 15 s, the days after 13 s, the probes 3 s, the profiles 7 s), after
the build. It is not part of `make check`.

A run that is as known removes its folder; one that is not keeps it and says
where: the venue, `prints/`, and `logs/` with each day's findings and notes
(`day1-findings.json`, `days-findings.json`), the reports and exports, the
server's log, `sim-result.json`, and `requests.json`, every request with
what it took (a measurement's source, ADR-562). `node build/dev/sim/sim.mjs --keep`
keeps a clean one too; `--notes` says each day's notes as they come;
`--until venue|monday|days|probes` stops early.

## The known list

`known.json` names each finding the simulation raises that the audit already
has: the stage that raises it (`venue`, `monday`, `days`, `probes`,
`profiles`, and `upgrade`, `soak` and `kills`, run apart), the simulation's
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
holds the day's findings to that day's lines in `known.json`. The probes run
the same way on a venue whose days have run (`probes.mjs --dir`). The tax
profiles need no venue: `node build/dev/sim/profiles.mjs --dir /tmp/profiles`
makes all five under it (`--only gst-incl,vat-uk` some of them, held only to
finding nothing new).

## The upgrade

```sh
make sim-upgrade FROM=<a release binary>
node build/dev/sim/upgrade.mjs --from <a release binary> [--dir <new folder>] [--keep]
```

is what a cafe does when the PC is restarted into a new version (the
audit's upgrade, ADR-542). On the old binary: `mez setup -demo-menu` (GST
with tax inside the price), a shift of fifteen sales and a credit note,
counted and closed, then a second shift open with six more, a table part
paid by card, a table's food sent and a sale half rung. Then the sim build on
the same data: every bill, the closed shift's Z-report, the kitchen's
boards and the open shift must read the same after as before (a newer build
may add to what they say, never change it; a choice's name may widen into
an object holding it, as the kitchen's did in Phase 19), every bill passes
`audit`, the till's pairing holds, a copy of the database at the old
version must be beside it (EO-2, ADR-553; `NO-COPY` where none is), a
second sim build started on the same data on a port of its own is refused
in words naming the one serving, which serves on (EO-5, ADR-556;
`TWO-SERVERS` if it serves, `TWO-SERVERS-WORDS` if the words do not name
it), the numbers carry on (the next invoice,
the next credit note, the day's order numbers), the three open bills are
settled, the shift is closed and its Z-report and the day's sales report
are held to the books. A `--from` at this build's own version migrates
nothing and is found (`NOT-UPGRADE`): it would test only a restart.

**The way back**, last: the old binary on the data this build migrated, as
an owner whose upgrade went badly runs the old installer again. A release
made before Task 8 serves on it, and nothing can change that now, so the
run says what it did and finds nothing. Then what Task 8 changed: the
version table is given a row one past this build's newest migration, with
a release recorded beside it, as a newer build's would leave it, and this
build is started on it. It refuses in words naming that release (EO-1,
ADR-552): serving is `OLD-ON-NEW`, a crash `NEWER-CRASH`, and a refusal
that does not name the release `NEWER-WORDS`. A Z-report the old build
closed before ADR-549 has no parts to its difference, and is not faulted
for it.

A few seconds. **Not in `make sim`**: a clone has no old binary; take one
from a release's downloads, or `make dist` on an old tag. A release's
clock is the PC's, so the venue trades on today's date and the sim build
is given a clock of 0 (a run across 04:00 IST or 31 March fails, and never
passes wrongly). A sim build named as `--from` is refused.

**The database's own checks** (`dbcheck.mjs`, the audit's `dbcheck.py`
in Node) run on a copy taken with the server stopped: SQLite's integrity
and foreign key checks; each order's events numbered 1 to n and its
`last_seq` the last; each invoice and credit note series, in each financial
year, 1 to n with nothing skipped or twice, each number's digits its place,
and its counter at the last; the Z-reports 1 to n with their counter at the
last; every number issued by one event with its row, and every row
with its event; and each order that joined another's bill (ADR-644)
closed with no invoice of its own, taken in by that bill once, and every
dish it held as it went on that bill once and no other (`DB-JOIN`). The upgrade runs them on the old binary's data and after
the close, and holds their counts to its own (every order it opened,
invoice and credit note it saw issued, shift it closed), and no event or
print job there before lost. `make sim` runs them on its venue after the
probes. They need `node:sqlite`, in Node 22.13 and later: the upgrade test
does not run without it; `make sim`, which needs only Node 20, says the
check is left out and goes on. What `dbcheck.py` printed and held nothing
to (stock movements, the print jobs by state, the columns of the sessions'
tables) is left out: a person read them, and the checks above are what
they were read for.

**The days stored behind the closes** (ADR-567): each close sums the
trading days before it into the range reports' stored days, on the
server's own goroutine. Before its reports are read against its own books,
the days after Monday read the venue's database, read only (`dbcheck.mjs`,
`readLive`), until every traded day but the last is stored, or a minute
passes (REPORT-DAYS); the reports then read those days.

**What no backup holds** (ADR-557, ADR-561): the venue never backs up, so
at each close of the days after Monday, `GET /api/v1/backup/risk` is read
as the closing manager's till and as the owner's office, and its days and
invoices held to the simulation's own count: every trading day it opened a
bill on, by its own rule (IST, the day turning at 04:00), and every invoice
number it was answered with (`lib.mjs`, `noteOrders` and `seenAtRisk`).
Its notes say each pair as it is read.

## The soak

```sh
make sim-soak                    # DAYS= and BILLS= for a shorter one
node build/dev/sim/soak.mjs [--days 30] [--bills 220] [--seed n] [--bin <mez-sim>] [--dir <new folder>]
                            [--keep] [--notes] [--printers 127.0.N]
```

is the audit's thirty-day soak (ADR-705): a new venue traded on the moved
clock from Monday 16 November 2026, 220 bills a day spread over 08:00 to
22:00 as a cafe's are (`dayPlan`), drawn from the same seeded generator as
the days after Monday (`trade.mjs`: counter and table sales, discounts,
voids, comps, split tenders, cash rounding, a tip over the ceiling approved
by the manager), and about one credit note in a hundred bills, by amount.
Beside the sales, the till's Orders screen is read every tenth sale and
the back office's Needs attention once an hour (Task 60, ADR-708), so
their times are seen by day too (`ORDERS-TODAY`, `ORDERS-WAITING` when
refused). The till is held on the venue's live stream all through
(`stream.mjs`: Node's own `WebSocket`, its token in the subprotocol as the
till sends it), and each sale's first pay is timed from when it was sent to
when the till heard it on the stream (Task 61, ADR-709: `STREAM a pay,
heard` among the requests, `heard` by day in `logs/soak.json`); a pay not
heard in ten seconds is `STREAM-UNHEARD`, a socket that drops
`STREAM-DROPPED`, and it is opened again from the last event heard. Each
day is counted and closed and its Z-report held to the books
(`checkZ`); at the end each day's sales report, the whole run by day, week
and month, and the items report are read, timed and held to them too. It
says the pay route's p50, p95 and worst by day, the five slowest routes of
each day, and the database's and WAL's size at each close, in
`logs/soak.json`, with every request in `logs/requests.json`.

Its findings: an answer of 500 or more (`SOAK-5XX`), "database is locked"
in the server's log (`SOAK-LOCKED`), payments slower over the last five
days than the first five by more than twice and over 50 ms (`SOAK-SLOWER`),
the sales report over the run by day, week or month, or its items report,
over two seconds (`SOAK-REPORT-SLOW`), a credit note refused
(`SOAK-CREDIT`) or with CGST not its SGST (`CN-SPLIT`), and the database,
read after it, not holding every invoice, credit note and Z-report the soak
was told of, no more (`SOAK-COUNT`), the stream's (`STREAM-UNHEARD`,
`STREAM-DROPPED`, `STREAM-REOPEN`, `STREAM-ERROR`, `STREAM-MESSAGE`), with
every check of `dbcheck.mjs`. The
audit's run had 6,599 invoices and pay at p50 10 ms, p95 17 ms, worst 25 ms
on day 30. **About 11 minutes** on the developer's PC (2026-11-29: 10 min
48 s for 6,600 bills and 67,773 requests, a day taking 13 s at first and
28 s by the thirtieth); not in `make sim`. `--days 2 --bills 30` is about
10 seconds. Its stand-in printers are at 127.0.0.1 to .3 as `make sim`'s
are, so the two run together only with `--printers` another set.

## The kills

```sh
make sim-kills                   # KILLS= for another number
node build/dev/sim/kills.mjs [--kills 30] [--seed n] [--bin <mez-sim>] [--dir <new folder>]
                             [--keep] [--notes] [--printers 127.0.N]
```

is the audit's hard kills (ADR-705): four sellers, two on the till and two
on the waiter's tablet, each at a table of its own, open a bill, add one to
three dishes, send it, pay it in cash, card or UPI, close it and clear the
table, as fast as the server answers, while the sim build is killed by its
own process id (SIGKILL; on Windows TerminateProcess) after 0.3 to 3
seconds, drawn from a seeded generator, and started again, thirty times. A
seller sends each request with an idempotency key of its own, and one the
kill left unanswered goes again with the same key once the server is back,
as the till does, so it is answered as before the kill or done now, never
twice; the books take only the answers given. After each kill, with the
server down, every check of `dbcheck.mjs` runs on a copy, and every order
and invoice a seller was told of must be there (`KILL-LOST`). At the end
the shift is counted and closed and its Z-report held to the books (a sale
lost or taken twice is a figure off), every print job must be done within a
minute (`KILL-PRINT-LEFT`), and the stand-in printers' paper since the
venue was made is read: each job is the copies of one text (the banner and
the late line set aside; a copy cut short goes with the job it is the
start of), and every copy after a job's first must be headed REPEAT
(ADR-591), or it is `KILL-REPRINT`. A seller answered other than it
expected is `KILL-REFUSED`, and stops; the server not starting again is
`KILL-RESTART`, and stops the run (the sellers waiting are turned away, so
it does not hang). The server found already stopped before a kill, or a
panic in its log, is `KILL-CRASH`; the database locked, `KILL-LOCKED`; no
request cut by any kill, so nothing sent again, `KILL-UNCUT`; a seller who
sold nothing, `KILL-IDLE`. Its counts are in `logs/kills.json`. The
audit had 26 kills, 2,916 orders and 7 of 7,304 jobs printed twice, unmarked.
**About 2 minutes** on the developer's PC (2026-11-29: 1 min 51 s for
thirty kills and 3,003 sales, the server back in under 0.2 s each time);
not in `make sim`. `--kills 4` is about 15 seconds. It needs
`node:sqlite` (Node 22.13 or later) and refuses to run without it.

## Hand walks

```sh
node build/dev/sim/sim.mjs --until monday --dir /tmp/monday      # a venue to walk, kept
node build/dev/sim/lab.mjs make --from /tmp/monday --dir /tmp/lab-till --at "2026-11-17 09:00"
export MEZ_LAB=/tmp/lab-till
node build/dev/sim/do.mjs pc -e 'return outline(page, { maxText: 600 })'
node build/dev/sim/lab.mjs stop
```

A lab (ADR-543) is what each of the audit's walkers had: a copy of a venue a
run kept, on its own loopback port, with its own stand-in printers (the first
free set from `127.0.10`, held while the lab's folder stands, by a file in the
OS's temp folder's `mez-sim-labs`) and its own headless browsers, one per device, each
paired by a code as a tablet is: the till at 1366x768, a waiter's tablet, the
back office, the kitchen's and the bar's displays on their stations, and two
guests' phones. Labs made from one venue run side by side and never touch it.
One process per lab, its keeper (`keeper.mjs`), holds the printers, the
server and the browsers; `lab.mjs` speaks to it: `status`, `clock`, `server
stop` and `server start` (a hard stop, as a power cut is), `stop`, and
`start` again another day, its browsers still paired. Nothing is done to a
keeper until it answers with the process id and start time `keeper.json`
names, so a program given its old id after a restart is left alone. `make`
exits 1 when a device is not paired or a display not on its station. A lab runs its own copy
of the sim binary, so `make sim-build` works while a walk goes on. About 6
seconds to make; seven browsers are about 60 processes (`--devices pc,office`
for fewer). `--empty` makes a lab with no venue, its pc at the setup wizard.

`do.mjs` drives one device a step at a time, the browser kept between steps
so a walk stays signed in; `pw.mjs` is what it does on a page (an outline of
the screen, a screenshot, the PIN pad, the API as the page itself calls it)
and gives the page the venue's clock. `LAB-GUIDE.md` is the brief a walker
reads, a person or a subagent: the lab, the driver, the venue, its people,
and the shape of a finding. A walk's own script sets a scene through the API
with the lab's `client.mjs`, the simulation's client pointed at the lab.

**playwright-core and a Chromium are found, never installed by the
repository**: `--playwright` or `MEZ_PLAYWRIGHT`, else node's folders from
here and npm's global one (alone, or inside `playwright`, `@playwright/test`
or `@playwright/mcp`); `--chrome` or `MEZ_CHROME`, else playwright-core's own
revision, else the newest Playwright downloaded (`PLAYWRIGHT_BROWSERS_PATH`,
or its usual folder), else an installed Chrome, Chromium or Edge. `npm install
-g playwright-core` and `npx playwright-core install chromium` give both. The
lab writes down which it found (`lab.json`), so every step of a walk drives
the same.

Walkers in parallel, as the audit learned (ADR-537): a lab each, a narrow
list and a budget of tool calls each (about 100). Four at once with no budget
spent a five-hour usage limit in an hour and handed nothing back.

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

**The probes** (`probes.mjs`), on the same venue on 2 April 2027: cash on an
exact half rupee; one table's bill from two tablets at once (24 lines, then
8 card payments, then two closes, of which exactly one may win); a bill of
120 lines; a bill that comes to nothing; the shift counted and closed from
two tills at once.

**The tax profiles** (`profiles.mjs`), each a venue of its own from `mez
setup`: GST with tax inside the price, the composition scheme, UK VAT, US
sales tax (New York City's three rates) and no tax. Forty counter sales
each, drawn from a seeded generator, with discounts, comps and credit notes;
every bill through `audit` with the profile's own way of turning a rate into
components, and the close through `checkZ`. Where mez has no demo menu (any
currency but INR) the venue gets the audit's small one with awkward prices.

## What is where

| File | What it is |
|---|---|
| `sim.mjs` | `make sim`: the venue, Monday, the days after, the known list |
| `day1.mjs`, `days.mjs`, `probes.mjs` | Monday, the days after, the probes; each runs alone too (`alone.mjs`) |
| `trade.mjs` | a day's ordinary trade from a seeded generator, which the days after Monday and the soak share |
| `profiles.mjs` | the five other tax profiles, a venue each |
| `upgrade.mjs` | `make sim-upgrade`: a release's venue started on this build mid-shift, and the release on the migrated data |
| `soak.mjs`, `kills.mjs` | `make sim-soak` and `make sim-kills`: thirty days at the audit's size; four sellers while the server is killed thirty times |
| `dbcheck.mjs` | what must always hold in a venue's database, read from a copy |
| `lab.mjs`, `keeper.mjs` | a lab for a hand walk: making one and the commands on it; the process that keeps one running |
| `do.mjs`, `pw.mjs` | the browser driver: one step on one of a lab's devices; finding playwright-core and Chromium, and what a walk does on a page |
| `LAB-GUIDE.md` | the walkers' brief |
| `known.json`, `known.mjs` | the findings already known, and the comparison a run is held to |
| `lib.mjs` | the client: `useVenue(dir)` (or `MEZ_SIM_DIR`), `http`, `Actor` (signed-in staff on a device), approvals, findings, scenarios, the clock (`setClock`, `advance`) |
| `pos.mjs` | the till, kitchen and guest's phone; `audit(order)`, which works every total out again from the order and the menu's rates; `Ledger` and `Books`, the simulation's own count; `checkZ`, which holds a Z-report or a sales report to it |
| `printers.mjs` | stand-in ESC/POS printers that keep and decode every job |
| `server.mjs` | the sim binary started on a loopback port, refused if it is not a sim build (or, for the upgrade's old binary, if it is one) |
| `backoffice.mjs`, `data/` | the owner's hour in the back office, and the spreadsheets it imported (and the two bad ones it saw refused) |
| `configure.mjs` | staff, floor, printers, rules, receipt, till, recipes, stock, codes, devices |
| `venue.mjs` | makes the venue (`makeVenue`) or starts one made before (`runVenue`) |
| `books.test.mjs`, `profiles.test.mjs`, `upgrade.test.mjs`, `soak.test.mjs`, `kills.test.mjs`, `lab.test.mjs`, `known.test.mjs` | the checks, the soak's and the kills' parts, the lab's parts and the known list, checked: `make test` runs them |
| `testdata/` | `shift.json`, a real shift recorded from the server, and `profiles.json`, real orders from four profiles' venues, which the tests spoil one thing at a time; `capture.mjs` and `capture-profiles.mjs` record them again (after `make sim-build`), and write nothing unless every check passes on them |

`audit` works each order out again as mez does, to the paisa, from each
line's price and choices, the discounts the order lists, the menu's rates
and the venue's profile, never from what a line says it comes to: the order
discount shared over the lines as `money.Allocate` shares it (`allocate`);
a line's base what that leaves it (with tax inside, its price with the tax
backed out, half to even); the lines sharing one set of components taxed
together and settled line by line as `internal/domain/tax` settles them
(`reconcile`). `SPLITS`, `gstIn` and `usSalesTax` say how each profile
turns a dish into components. What the checks do not yet hold an order to:
a discount's value against the percentage or amount it was given as (the
order does not say which); the counted cash against what was counted.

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
