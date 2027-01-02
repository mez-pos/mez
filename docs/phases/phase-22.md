# Phase 22 - First run: one installer, found on the network, never locked out

## Goal
Anyone installs mez on any computer of the venue, double-clicks its icon,
and is led to the right place: the wizard where there is no venue, the
till where there is, and on a second computer a till of the first, found
on the network and never asked for an address. No step needs a terminal, a
second run of the installer or a word about networking. A second till
prints on the USB printer plugged into it.

Opened 2027-01-02 at the owner's word (ADR-772): "the whole setting up a
new venue feels like a nightmare", "no prior networking knowledge
required". **The design is `docs/design/first-run-2027-01-02.md`, approved
by the owner the same day. Read it with this file: a task names its
sections and does not repeat them.**

## What was found (2027-01-02, by reading)
- **Setup starts from the installer's last page and, for most people,
  nowhere else.** The desktop icon cannot read the setup token (ADR-270),
  so a box unticked, a window closed or a restart before Create lands on
  "Open mez from the installer to set up" (`cmd/mez/open.go`, `till`).
- **The venue's own computer can lock itself out.** The icon pairs it by an
  administrator's leave only while nothing has ever paired (ADR-729), and
  only on Windows. After that a cleared browser is told to get a code from
  a back office nothing there can open (`web/shared/screens/pair-words.ts`).
- **There is no second computer.** The installer always makes a server; on
  a second PC that is a second, empty venue answering for `mez.local`
  beside the first, and the icon opens `localhost` alone.
- **A venue has one receipt printer** (`printers.is_receipt`, one a venue;
  `printq.RouteFor`): a receipt prints there whichever till took the money,
  and the server prints on an installed printer only on its own computer
  (`printq`'s spooler).

## The owner's answers (2027-01-02)
- **An administrator's prompt is the proof**: Windows' "Do you want to
  allow this app to make changes?", the Mac's password box. Not the
  owner's PIN, and never no proof (ADR-270 stands).
- **mez looks, and the person chooses.** The owner's first idea was that
  mez decide from what it finds; the design's N1 is why it only offers.
- **Second tills have their own USB printers: in.**
- **The design as written**, its sixteen calls among them (its section 7).

## What every task holds to
- The design's four "must never happen" (N1 to N4).
- **Words for a computer**: an install is `unset`, `venue` or `joined`
  (`internal/install`, `install.Kind`). "Station" stays the kitchen's word
  and is never used for a computer.
- **This computer's own routes are under `/api/v1/install`**, answered only
  to a browser or program on this computer (`atThisMachine`), never through
  the relay, and never passed on by a joined install. Every new route is
  given its verdict in the remote gate (`internal/api/remote.go`) and its
  types in `web/shared/api-types.ts`, in the task that adds it.
- A setup token, a pass or a pairing code is never logged and never in a
  query string.
- Every screen's words are the task's to finish in the product's voice;
  the design's are drafts. `docs/design/tokens.md` for anything drawn.
- Each task ends with `make check`, `STATE.md`, its ADR and one commit, as
  `CLAUDE.md` says. A task that proves larger than a session is split here
  first.

## Tasks

Four stages, each worth having alone: never locked out (1 to 5), joined (6
to 12), found (13 to 15), its own printer (16 to 20), then the walk (21).
Task 16 needs none of the others and may be brought forward.

### Never locked out

- [x] **Task 1 - What this computer is told, and what it asked for.**
  Design 6.6, 4.5. `GET /api/v1/install`, to this computer alone: `kind`
  (`unset` or `venue` for now, from whether a venue is made), `needed`,
  `unpaired` (as `GET /api/v1/setup` tells them) and `asked`. Anyone else
  is answered 404. `POST /api/v1/install/ask` with `{"for":"pair"}` from a
  page of mez's own on this computer records it; `DELETE` clears it. Kept
  in memory, one at a time, for ten minutes (`askedFor`, a constant), gone
  with a restart. `pair` is refused while no venue is made.
  **Check:** the route's tests: told to loopback with a loopback Host and
  refused to a tablet's address, to a page of another site (Origin,
  Sec-Fetch-Site) and through the relay; asked, read back, gone at ten
  minutes and not a second before (a clock handed in); a second ask
  replaces the first; cleared.
    Done 2027-01-02 (ADR-773). `internal/install` (`Kind`, `Ask`, `Asked`)
    and `internal/api/install.go`. Anyone off this computer is answered as
    for no such endpoint, whatever the method; through the relay the gate
    answers first, 403. An asking with no venue is 409 `not_set_up`, a code
    of its own. Seen on the real binary on loopback. For Task 2: a mez from
    before this answers the same 404, which is how the icon tells it.

- [ ] **Task 2 - The icon, on Windows: leave asked wherever it is needed.**
  Design 4.4, 6.6. `mez open` (`cmd/mez/open.go`) asks `/api/v1/install`
  in place of health and of `/api/v1/setup` (`askVenue`), and `till`
  follows 4.4's table: not set up, the setup link, read without a prompt
  by a person who may (as now, ADR-745) and otherwise by leave; a venue
  nothing has paired with, as now; a venue that was asked to pair this
  computer, `mez pair` by leave without `-first`, then `DELETE` of the
  asking; anything else, the till. `mez setup-link` gains `-link-file`,
  written as `mez pair -code-file` writes (a new file, whole or not at
  all, in a plain folder), and `pairHere`'s wait is made one function for
  both (`byLeave`). What is read back is believed only if it is this
  server's setup link (`http://localhost`, the settings' port, `/setup#token=`
  and 32 hex).
  **Check:** `openCommand`'s tests with the machine stood in: each row of
  the table; leave refused at each (the page that says who to ask opens,
  and nothing asks twice in one start); a link that is not a setup link
  refused; a link written late; `mez setup-link` ending without one; an
  asking spent only once a code was read; a server that answers health
  and not `/api/v1/install` (an older one, mid-upgrade) opened as now.
  Walked in a lab: the box unticked, the icon, Yes, the wizard.

- [ ] **Task 3 - The pairing screen pairs this computer, and the words
  stop naming the installer.** Design 4.5, 6.10. At the venue's own
  computer, once something has paired, `PairScreen` offers "Pair this
  computer as a till": it asks (Task 1) and then says what to do at the
  icon, in Windows' words or the Mac's (`system`). The window left open
  becomes the till when the pairing lands in its storage. The wizard's
  "Open mez from the installer to set up" (`creatingTitle`,
  `setup-logic.ts`; `system.ts`), the server's `lockedWords`, and the
  installer's last page (`build/installer/mez.iss`, its `FinishedLabel`)
  name the icon and the prompt. `docs/design/screens/setup-wizard.md` and
  `docs/running.md` follow.
  **Check:** screen tests: the button only where `here` and a venue that
  has been paired with; its words for Windows and for a Mac; a tablet's
  pairing screen unchanged; the asking refused (the server restarted
  between) said in words. `pair-words.ts`'s table extended. Walked in a
  lab: a paired venue, the browser's storage cleared, the button, the
  icon, Yes, the till open and paired, the old window a till too.

- [ ] **Task 4 - The icon, on a Mac.** Design 6.7, first half. `till` no
  longer returns early off Windows. Leave is `osascript` running
  `do shell script ... with administrator privileges`, the command built
  in the script from its arguments with `quoted form of` and never written
  into it (ADR-735, 4). What runs with leave runs as `_mez` (`sudo -u
  _mez`), and answers on its standard output, not in a file. The pairing
  code goes on the browser's command line as on Windows. Not set up is
  Task 5's; until then a Mac's icon opens the page as now. Amends
  ADR-729, 4 and ADR-735, 6.
  **Check:** `openmac.go`'s tests on Windows and Linux: the arguments of
  the leave for each command, a path with a quote and a space in it only
  ever an argument; the answer read from standard output and held to a
  code's shape; leave refused (osascript's exit for Cancel) said once;
  `openCommand` with `goos: "darwin"` for 4.4's rows. `go vet` for both
  Macs. **Not seen on a Mac**: listed for Task 21.

- [ ] **Task 5 - On a Mac the wizard opens in the till's own browser.**
  Design 6.7, second half. A pass: `POST /api/v1/setup/pass`, from this
  computer with the setup token, answers one, 128 bits, good once and for
  a minute, in memory; `POST /api/v1/setup/pass/redeem`, from this
  computer, answers the setup token to the first caller that holds it and
  refuses every other alike. `mez setup-link -pass` prints
  `/setup#pass=...` in place of the token's link. The wizard
  (`setup-token.ts`) redeems a pass as it loads and carries on as it does
  with a token; a pass spent or late says to open mez from its icon
  again. On a Mac `mez open` gives the till's browser the pass's link, and
  `build/mac/scripts/postinstall` opens mez.app in place of the default
  browser. Windows keeps the token's link (ADR-745). A security review of
  the task's commit is part of it.
  **Check:** the routes' tests: only with the token, only at this
  computer, once, not after a minute, a wrong pass and a spent one told
  alike and in the same time, nothing of either in the log; the wizard's
  test for each; `shellcheck` on the script; `check-install.sh` follows.
  **Not seen on a Mac.**

### Joined

- [ ] **Task 6 - What an install is.** Design 6.1, N4. `internal/install`:
  `Kind` (`Unset`, `Venue`, `Joined`); `Joining` (the venue's public id
  and name, its identity key, this computer's own key pair, the addresses
  the venue was last found at, and `Opens`: `till` or `kitchen`);
  `Read(dataDir)`, `Write`, `Remove`, the file `joined.json`, written
  whole or not at all and readable by the service alone. The server reads
  its kind at its start. **Only a venue answers for `mez.local`**: the
  announcer starts with a venue, and at Create without a restart. A
  joined install listens on loopback alone, whatever `listen_addr` says.
  Create is refused while joined; a joining is refused while a venue
  exists. `/api/v1/install` tells `joined` with the venue's name and what
  the icon opens. A container is never joined.
  **Check:** the file's tests (written and read back, a half-written one
  refused in words, a folder that is a link refused); the kind from a
  database with and without a venue, with and without the file, and the
  file beside a venue refused at the start in words; the announcer not
  started for `unset` and `joined`, started at Create; an install of the
  field (a venue, no file) unchanged: it announces, listens as before and
  is asked nothing.

- [ ] **Task 7 - A venue says who it is, and proves it.** Design 6.3. A
  key pair (Ed25519) made with the venue, and at the start for a venue
  that has none, kept in the database so a backup carries it (migration
  00092, `venue_identity`). `GET /api/v1/identity`, to the venue's own
  network and never through the relay: `venue`, `name`, `key`, and
  `container` where it is one. `GET /api/v1/identity/proof?nonce=&at=`:
  the signature over `mez-identity-v1`, the nonce and `at`, 421 where `at`
  is not the address the request reached (`reachedAt`,
  `internal/api/device_proof.go`), and none from a container or an
  install with no venue (404). `install.Prove(ctx, address, key)` asks and
  checks it, for Tasks 10 and 11.
  **Check:** the key made once and the same after a restart and after a
  restore of a backup onto an empty folder; the proof checked by the
  public key, refused for another nonce, another address and another
  venue's key; a responder that passes the question on to the real server
  fails `Prove`; relayed, both routes refused; the name follows a change
  of the venue's name with no restart.

- [ ] **Task 8 - A joined install passes everything on.** Design 6.4.
  `internal/install/passon`: every request and every live connection
  (the till's and the kitchen's streams) to the venue's address, with the
  venue's own Host and Origin, `X-Forwarded-For` added and **`X-Mez-Via`
  never**; `/api/v1/install` and everything under it kept here. With no
  address that has proven itself, a page load is given 4.6's page (one
  file, no shared assets, looking again by itself) and anything else 503
  at once. The joined server is a small one of its own: it opens no
  database. Until Task 10 the address is the joining's first, taken as it
  is; nothing joins outside a test before Task 11.
  **Check:** against a real server in the test: a sale rung through it
  (pair, sign in, order, pay) reads as one rung straight; the kitchen's
  stream stays open and carries a ticket; a 20 MB upload and a download
  pass whole; the venue's `atThisMachine` is false for it, and its remote
  gate lets a till route through; the local routes never reach the venue;
  the venue stopped: 503 to a fetch in under a second, the page to a
  navigation; started again, the till carries on.

- [ ] **Task 9 - Looking on the network.** Design 6.2. `internal/install/look`:
  `Finder.Find(ctx) ([]Found, error)`: one multicast DNS question for
  `mez.local` on each real adapter (`internal/device/announce`'s library),
  and the port tried on each address of this computer's private networks,
  7777 and this install's own. The search's limits and adapters are
  `discover`'s, whose walk is made to take a port and shared, not copied.
  Each answer is asked `/api/v1/identity` and `/api/v1/setup`: `Found` is
  its address, venue, name, key, and whether it is not set up, in a
  container, or too old to say who it is. This computer's own addresses
  are left out; one search at a time; four seconds at most.
  **Check:** with the adapters and the dial stood in: a venue found by
  name only, by search only, and by both once; a /16 searched around its
  own address; a virtual adapter left out; an install not set up, a
  container and a server with no identity route each marked; something on
  the port that is not mez left out; the printer search's own tests
  unchanged.

- [ ] **Task 10 - Following the venue, and never a stranger.** Design 6.5,
  N2. The joined server proves the venue (`install.Prove`) before the
  first request it passes on after a start, again after any failed
  connection and once a minute while in use (`proveEvery`). A proof that
  fails stops the passing on at once. It then tries the addresses it last
  knew, then `look`, takes the first that proves itself, writes it to the
  joining, and says on `/api/v1/install` when the venue was last found.
  **Check:** the venue moved to another address is followed with nobody
  touching anything and the paired browser still paired; **another mez
  given the old address (one not set up, and another venue) is passed
  nothing**, not a request and not a stream's bytes, from the first failed
  proof; a responder holding the venue's public id and not its key is
  never taken; the venue off at the joined computer's own start (a power
  cut, both turned on together) is waited for and found; proofs are not
  asked more than once a minute of a venue that answers.

- [ ] **Task 11 - Joining and leaving.** Design 6.6, 4.7.
  `POST /api/v1/setup/join`, from this computer with the setup token:
  `{"address","venue","opens"}`; the address is asked who it is and
  proven, the joining written, the token spent, and the server starts
  again in its own process as joined. Refused in words: a venue here
  already, a container at either end, an address that is another venue
  than the one named, a server too old to prove itself. `POST
  /api/v1/install/leave`, with the setup token a joined install still
  holds: the joining removed, started again as not set up.
  `mez install join ADDRESS [-kitchen]` and `mez install leave`, for an
  administrator at the computer, call them. `POST /api/v1/install/ask`
  takes `fresh` on a joined install.
  **Check:** the routes' tests for each refusal and for the two kinds the
  server comes back as; no token, or one already spent, refused as Create
  refuses it; a join that fails after the file is written leaves no file.
  Walked by command in two labs: joined, paired through, a sale rung,
  left, the wizard back.

- [ ] **Task 12 - The icon on a joined computer, and its two pages.**
  Design 4.4, 4.6, 4.7. `mez open` opens what the joining says (`/` or
  `/kitchen`) and never asks for leave, unless `fresh` was asked for:
  then leave, `mez install leave`, and the setup link as in Task 2, in
  one prompt. 4.6's page says the venue's name and when it was last
  found, and carries the line that asks for a fresh start; the pairing
  screen on a joined computer says where its code comes from and carries
  the same line (it asks `/api/v1/install`, which a tablet is refused).
  **Check:** `openCommand`'s tests for the joined rows on Windows and a
  Mac; screen tests for the pairing screen joined, on the venue's own
  computer and on a tablet. Walked in two labs: the icon on a joined
  computer with the venue up, down, and back; a fresh start asked for and
  given.

### Found

- [ ] **Task 13 - What is near, asked by the first screen.** Design 6.2.
  `GET /api/v1/setup/nearby`, from this computer with the setup token:
  `look`'s answer, as the first screen needs it; `?address=` asks one
  address who it is, for "Other ways", a bare host taken at port 7777. Not
  in a container, and not once a venue is made.
  **Check:** refused without the token, off this computer, in a
  container, with a venue; the answer's shape for a venue, one not set
  up, a container and an old server; an address off the private
  networks, and this computer's own, refused; a second ask while one runs waits for
  it and is given the same answer.

- [ ] **Task 14 - The first screen.** Design 4.1 to 4.3. The wizard's
  first step, once, while this install is not set up: it looks, lists
  each venue found by name, and offers to use this computer as another
  till of one, or to set up a new venue here; with nothing found the new
  venue is the one button, with Look again and Other ways under it. An
  install found that is not set up, a venue in a container and a venue
  too old are said and not offered. Joining asks till or kitchen screen,
  says where the code comes from, joins (Task 11), waits for the server
  to come back and opens it. `web/shared/screens/setup/`: a step of its
  own (`FirstStep.tsx`, `first-logic.ts`), the frame's as the others are.
  `docs/design/screens/setup-wizard.md` gains the step and its states.
  **Check:** screen tests for each state in 4.1, several venues, a search
  that fails, a join refused, a server slow to come back; the focus and
  what a screen reader is told at each arrival (`useStepArrival`); the
  step skipped in a container and for "I had mez before". Walked in two
  labs at the sizes the wizard is held to, in the first a venue, in the
  second the icon, Yes, the first screen, joined, paired, a sale.

- [ ] **Task 15 - The words around it.** Design 6.10. Pair a device (the
  back office) and the wizard's "Another device" say that another Windows
  PC or Mac has mez installed on it and finds this venue. `docs/running.md`,
  `docs/deploy.md` and the README's first steps say the icon, the first
  screen and a second computer; `KNOWN.md` loses the items this phase
  ends (a PC paired at an address by number; setup only from the
  installer; `mez pair` in a terminal on the venue's own computer) and
  gains what it leaves.
  **Check:** screen tests for the two lines; the docs read against the
  build by walking them, start to finish, in a lab.

### Its own printer

- [ ] **Task 16 - A till's own printer.** Design 6.8. Domain code, its
  tests in this task. Migration 00093: `devices.printer_id`, a printer of
  the venue's or none; `print_jobs.device_id`, 0 where no till asked.
  `printq.RouteFor` takes the device: a job that is not a kitchen ticket,
  asked for at a device whose own printer is in service, prints there;
  otherwise the venue's receipt printer, as now. `printing.Plan` gives it
  the device of the event it prints for; the Z-report, the device that
  closed the shift. A job kept with no printer finds one later by the
  same rule. `PUT /api/v1/devices/{id}/printer`, for whoever may edit
  printers. The Devices page shows each till's printer and changes it.
  **Check:** table-driven, a temp file database: a receipt, a copy, a
  bill, the drawer's kick alone and a Z-report each print at the till
  that asked; a till with none, a guest's payment online and a device
  since unpaired print at the venue's; a till's printer retired or turned
  off falls back and says so on the queue; a kitchen ticket is never
  moved by it; a venue with no till given a printer prints exactly as
  before (the existing tests, unchanged). Screen tests for the Devices
  page.

- [ ] **Task 17 - A joined computer is known to its venue.** Design 6.9.
  The till's page, once paired on a joined install, reads this computer's
  public key and name from `/api/v1/install` and tells the venue: `PUT
  /api/v1/devices/self/computer`. Migration 00094, `joined_computers`
  (the venue, the key, the name, when last heard), and the device's
  computer. `GET /api/v1/joined/stream`: a connection the joined install
  opens after proving the venue; the venue draws a nonce, the computer
  signs it, and **it is admitted only while a paired device names its
  key**; when the last such device is unpaired it is closed and refused.
  Up it, and again on a change: the printers Windows has installed there
  that could be receipt printers (`discover.ReceiptCandidate`). The
  joined install opens it again when lost, with a wait that grows to a
  minute.
  **Check:** admitted with a device naming it and refused with none, with
  a wrong signature, with a nonce used before, through the relay; closed
  within seconds of the device's unpairing; two connections with one key:
  the newer stays; the list sent, and sent again on a change; a tablet's
  or a stranger's `PUT` with another computer's key admits nothing it
  does not hold the key for.

- [ ] **Task 18 - A job printed on a joined computer.** Design 6.9, 5. A
  third transport, `printq.Joined` (`joined`): the address is the
  computer's id and the printer's name. `Send` puts the bytes down that
  computer's connection and waits for "printed" or why not; no connection
  is a printer that did not answer, tried again as one that is off, never
  a failure for good; a connection coming back brings its printers'
  waiting jobs forward (`bringForward`, ADR-590). The joined install hands
  the bytes to Windows by the spooler the venue's own computer uses,
  moved where both can call it. Only jobs for printers on that computer
  go down its connection. Migration 00095: `printers`' `CHECK (transport IN ...)`
  gains `joined`, the table made again as SQLite needs. The queue's screen names the computer to turn on.
  **Check:** with the spooler stood in: a job printed and marked so; the
  computer off, the job waits and prints when it is back, once; **a
  connection lost after the bytes went and before "printed" is treated as
  a TCP send cut midway is**, and the test says which that is; a job for
  another computer's printer never goes down this connection; a printer
  removed from Windows is said by name; off Windows the joined install
  refuses the job for good, in words. By hand, since it needs a printer:
  Task 21.

- [ ] **Task 19 - The back office offers a joined computer's printer.**
  Design 4.8. Printers says when a joined computer has a printer not set
  up, and Add takes it with a name, its paper, a test page and "Print
  this till's receipts here, and open its cash drawer", ticked, which
  gives that computer's till the printer (Task 16). The wizard's Printer
  step and Find printers are unchanged. `web/backoffice/src/printers/`.
  **Check:** screen tests: the notice with one and with several
  computers, gone once added; the tick setting the till's printer and
  unticked leaving it; a computer with two tills; a computer that is off
  said, with its printer still listed and its test page refused in words.
  Walked in two labs with the spooler stood in.

- [ ] **Task 20 - The joined computer's printer in the words.**
  `docs/hardware.md` and `docs/running.md`: a USB printer on a second
  till, what it needs installed in Windows, and that a Mac's is not used;
  the back office's help for Printers and Devices; `KNOWN.md`.
  **Check:** read against the build by walking them in a lab.

### The walk

- [ ] **Task 21 - Walked, and what is owed said.** The phase's "Done when"
  in labs, start to finish, on the final build, with a second audit of
  the wizard's first screen at the sizes the wizard is held to; a
  security review of the whole phase (the leave, the pass, the proof, the
  joined computer's admission); `make sim` and `make sim-upgrade` from
  the last release, so a venue of the field comes through as a venue.
  Written to `KNOWN.md` for the owner, since no lab shows them: two real
  PCs on a real router, its address changed under them; a USB receipt
  printer and drawer on the second; Windows' prompt for a standard
  account; every "Not seen on a Mac" of Tasks 4 and 5, and whether the
  daemon may search a Mac's network on macOS 15.
  **Check:** each line of "Done when" either seen and said how, or in
  `KNOWN.md` as the owner's.

## Done when
On a PC that has never had mez, with "Open mez now" unticked: the icon,
Yes, the wizard, a venue, a bill. The browser's data cleared: the button,
the icon, Yes, the till, paired. On a second PC on the same network, the
same installer: the icon, Yes, the first screen names the venue; another
till; a code typed once; a sale rung. The first PC given another address:
the second carries on, paired, with nobody touching it, and a computer
given the old address is sent nothing. A receipt for cash taken at the
second till prints on its own USB printer and opens its drawer, with the
first till's receipts still at the first. None of it typed an address,
opened a terminal or ran the installer twice.

On a Mac, the same with the Mac's password box, on the owner's MacBook.
