# Phase 21 - mez on a Mac, and a venue made in a container

## Goal
A Mac at the venue is a place mez is installed, as a Windows PC is: one
package from the release, double-clicked; mez starts with the Mac before
anyone signs in and is started again if it dies; an icon opens the till.
Nobody opens Terminal or Docker. And a venue run in Docker is made in the
browser by the same wizard, its tablets told an address they can reach.

Opened 2026-12-05 at the owner's word, from an install on a MacBook
through Docker: mez ran, and the venue could not be set up or the back
office reached from the Mac's browser; and "can we not make a native app
for macOS, just like Windows".

## What was found (2026-12-05, by reading; no Mac and no Docker engine on the developer's PC)
- **A release has a bare `mez_<version>_darwin_arm64` and nothing around
  it**: no package, no service (`mez service` answers "this is for
  Windows"), no icon. Its data goes to `./data`, beside wherever it was
  started. Downloaded by a browser it is quarantined, and macOS refuses to
  run it until it is allowed by hand. There is no build for an Intel Mac.
- **In a container the wizard never opens.** It answers a browser at
  loopback only (ADR-266), and a published port arrives from Docker's
  gateway, never from loopback. The Mac's own browser, at `localhost:7777`,
  is told "Setting up is done on the computer mez is installed on. Open
  mez there, from its shortcut or at localhost in a browser" (`NotSetUp`,
  `web/shared/screens/PairScreen.tsx`): the very thing it is doing, and
  Check again is the only button. `deploy.md` says to run `mez setup` in a
  terminal first; the page does not.
- **The `docker-compose.yml` beside a release builds from source**
  (`build: context: ..`), so downloaded alone it fails until edited by
  hand, and the image's package on ghcr.io is still private (the owner's
  to make public, `STATE.md`).
- **A container tells tablets its own address.** Pair a device draws the
  server's addresses and their QR codes (ADR-367) from the machine's
  adapters, which in a container are Docker's (172.17.0.2), and `mez.local`
  (ADR-379) is announced into Docker's network, not the venue's. On Docker
  Desktop (macOS, Windows) there is no host networking to fall back on.
- No fault was found in how the image reads its settings
  (`MEZ_DATA_DIR`, `MEZ_LISTEN_ADDR`, `MEZ_TIMEZONE`). **The owner met "an
  env vars issue" not placed by this reading**: what was set and what was
  said is the first question below.

## The owner's answers (2026-12-05)
- **What happened on the MacBook is not known**: a friend ran it. The
  "env vars issue" stays unplaced; Tasks 7 to 9 are built from the
  reading above, and the walk in Docker is where it shows again or not.
- **Both processors**: Apple silicon and Intel, in one package (ADR-732, 1).
- **Unsigned for now** (ADR-732, 2): macOS refuses the package until the
  person chooses Open Anyway in Privacy & Security, and the notes say so.
- **The wizard in a container: as recommended.** A browser that is not at
  loopback may make the venue when it holds the setup token (ADR-270), in
  the container image alone, by a setting the image carries, the link got
  with `docker compose exec mez /mez setup-link`. Task 7 writes the ADR
  that amends ADR-266.

## Tasks

The Mac (1 to 6), then the container (7 to 9). Each is one session, a
task split in parts one session a part.

- [x] **Task 1 - The Mac's shape, decided (an ADR, no code).**
    Done 2026-12-05 (ADR-732): one universal package, unsigned;
    `/Applications/mez.app` with the binary inside and a script that runs
    `mez open` as its executable; a LaunchDaemon `com.mezpos.mez`, as the
    account `_mez`; the data and `config.toml` in
    `/Library/Application Support/mez` for a binary inside a bundle, and
    `./data` for a bare one; `mez service` on a Mac, which the package
    calls; first run opened by the package; an uninstall script that
    keeps the data unless told twice. The tasks below are corrected to it.
- [x] **Task 2 - A bundled binary's data directory, and `mez service`
  under launchd.** Split in two on 2026-12-05 (ADR-733): the rule for
  where a binary keeps its data is a change to `config` every command
  reads through; the service is a package of its own, written against
  commands no machine here can run.
  - [x] **2a - A bundled binary keeps its data in the Library, and a
    build for an Intel Mac.** `config`: for a binary whose path ends
    `.app/Contents/MacOS`, on a Mac, the default data directory and where
    `config.toml` is looked for are `/Library/Application Support/mez`
    (ADR-732, 6); a bare binary as now. `make dist` and `make vuln` take
    `darwin/amd64` too, and the release's notes and `deploy.md` list it.
    **Check:** table-driven tests of the rule and of `load` through it.
      Done 2026-12-05 (ADR-733). `config.inBundle`, `fileDir`,
      `MacDataDir`; the path's case is not held to, since a Mac's disk
      does not hold to it; a link to the binary is followed first, on a
      Mac (`dirOf`); `-h` says the Library as the default there.
      Both Mac builds compile and vet from Windows. Nothing of it has run
      on a Mac.
  - [x] **2b - `mez service` under launchd.** `mez service install,
    uninstall, start, stop, status` on macOS (ADR-732, 4, 5, 7), in a
    package of its own (`internal/macsvc`) that builds and is tested on
    every system: the plist written by mez itself (`Label`
    `com.mezpos.mez`, `ProgramArguments` with the data directory said in
    full, `UserName`, `RunAtLoad`, `KeepAlive`, a stop given thirty
    seconds, the server's last words before its log is open kept in the
    data directory); the account `_mez` and its group made if they are
    not there; the data directory made and given to it; `launchctl`
    asked through a function the tests stand in for (`bootstrap`,
    `bootout`, `kickstart`, `print`); every action but status refused to
    anyone but root, in words that say `sudo`. **ADR-732, 7 said the
    plist would come from the service library: it does not**, because
    the library writes one only on a Mac and no test here or in CI's
    Linux could read it (2b's ADR says so). **Check:** table-driven
    tests of the plist's text, of the commands asked and their order, of
    an account already there, of each refusal; `GOOS=darwin go vet
    ./...`; the walk is Task 5's, on the runner.
      Done 2026-12-05 (ADR-734). `internal/macsvc`, no build tags; stop
      is `bootout` and waits for the server to be gone; a daemon between
      starts is a state of its own, so a stop unloads a crash loop; the
      account by `dscl`, its id the highest free from 400 to 499. **Two
      changes to the words above, from the review**: launchd's file for
      standard error is `/Library/Logs/mez/launchd.log`, a folder of
      root's, not the data directory; and the install refuses a data
      directory that holds other things and no venue, a file in it with
      a hard link, and a binary, data or config `_mez` could not reach.
      The plist is written whole, by a rename. Nothing is given by a
      name (a second commit, from a security review of the first): the
      data directory is walked through `os.Root`, each file given by its
      open descriptor, and the folders above it, the config's and the
      log's must be root's alone. Seen on Windows and, for the modes and
      links, on Linux in WSL; nothing of it on a Mac.
- [x] **Task 3 - `mez open` on a Mac.** As ADR-732, 8: the server asked
  and waited for, never started; the till as an app window in Chrome or
  Edge where there is one, the default browser where not; a failure in a
  dialog (`osascript`); the settings read around a file that is `_mez`'s
  (ADR-731). **Check:** `openCommand`'s tests with `goos: "darwin"`.
    Done 2026-12-05 (ADR-735). Only nothing set up (launchd's "not
    found" and no plist) is said at once; every other answer, "stopped"
    and launchd not answering among them, is the wait, since whether
    `launchctl print` answers a person who is not root is not known. The
    browser by bundle id with `open -n` (Chrome, Edge, then the default);
    the dialog's words are osascript's argument, never its script; from
    the app is stderr not a terminal. The words and command lines are in
    `cmd/mez/openmac.go`, built and tested everywhere; nothing of it has
    run on a Mac. For Task 6's walk: what ADR-735 lists as not known.
- [x] **Task 4 - `mez.app` and the package's scripts.** `build/mac/`:
  the bundle (`Info.plist`, the script that runs `mez open`, the icon
  from the mark), `preinstall` and `postinstall` (stop; then `mez service
  install`, the firewall, start, wait for health, the setup link opened
  for the person at the screen: ADR-732, 9 to 11), `uninstall.sh`, and
  `package.sh`, which joins the two binaries with `lipo`, signs ad hoc
  and runs `pkgbuild` and `productbuild`. `make mac-package`, on a Mac.
  From 2b (ADR-734): `uninstall.sh` takes `/Library/Logs/mez` with the
  account when told twice, and whether `newsyslog` turns `launchd.log`
  over is weighed here. From 3 (ADR-735): the app's script `exec`s
  `mez open` and adds nothing; its failures are dialogs because its
  standard error is no terminal, so the script must not give it one.
  **Check:** `shellcheck` on every script in `make check`'s lint; the
  package itself is made and installed in Task 5.
    Done 2026-12-05 (ADR-736). The scripts call `mez service`; a failure
    is a dialog for the person at the screen, and one that leaves mez not
    running ends the install as failed; the wizard opens in the person's
    default browser, an upgrade opens mez.app; nobody at the screen
    (`installer -pkg`) is shown nothing. The app's script throws away
    what `mez open` prints, where 3 said it would add nothing, so its
    failures are dialogs however it is started. Installed to
    `/Applications` alone, macOS 12 or later (Go's linker's own minimum).
    `newsyslog` turns `launchd.log` over. The uninstaller keeps the data,
    `_mez` and the log unless told twice at a terminal. shellcheck v0.11.0
    is pinned in `make check` by its release's SHA-256, over every script
    of ours. Nothing of it has run on a Mac. For Task 5: what ADR-736
    lists as not known, `COMMAND_LINE_INSTALL` first.
- [x] **Task 5 - The release makes it, and the runner installs it.** A
  `mac` job in `.github/workflows/release.yml` on a macOS runner, after
  `binaries`: the package built, **installed on the runner** (`sudo
  installer -pkg`), the daemon seen running as `_mez`, health answered
  at `localhost:7777`, the daemon killed and seen back, the uninstaller
  run and the data seen kept; then the package in the draft and the
  checksums, and the notes saying what macOS will say of an unsigned
  package (`build/release.sh notes`). The same install as a job of
  `ci.yml` when `build/mac/` changes. **Check:** the job green on a
  branch, by `workflow_dispatch`; no tag pushed without the owner's word.
    Done 2026-12-05 (ADR-737). One workflow, `mac.yml`, called by the
    release with the tag's binaries and by CI, which builds the two
    Macs', on every run and not only when `build/mac/` changes (the
    review's: the whole binary is on the Mac's path); the walk is
    `build/mac/check-install.sh`. Green on
    `phase-21/task-5` by `workflow_dispatch` (macOS 15.8.2, Apple
    silicon) on its fourth run: the first three found its own `lipo`
    test wrong, the server's signature sealing a bundle not yet whole
    (`package.sh` mended), and `mez open` holding the job with its
    dialog. Seen: `COMMAND_LINE_INSTALL`, `launchctl print` answering a
    person who is not root, `_mez` from `dscl` (499), launchd's restart,
    the upgrade, `newsyslog`, Rosetta. The release's own Mac job is
    first run at the next tag; no tag pushed.
- [ ] **Task 6 - The words, and the walk.** Split in two on 2026-12-05
  (ADR-738): the words are this repo's, the walk is the owner's on the
  MacBook, with a tag.
  - [x] **6a - The words.** Done 2026-12-05 (ADR-738). The server tells
    its own computer its system (`system`, as `unpaired`); there the
    locked notice, the lost answer's notice and the pair screen say a
    Mac's words (the package opened again; `sudo -u _mez ... mez pair` in
    Terminal, since mez.app pairs nothing); words a device elsewhere reads
    say "the mez icon", true on both. `deploy.md`'s macOS section
    (FileVault as the owner's choice with its cost, sleep, `sudo -u
    _mez`), `README.md`, `troubleshooting.md` (ADR-737's false failure
    named), `releasing.md`, `running.md`. The walk's list is in
    `KNOWN.md`. Nothing of it seen on a Mac.
  - [ ] **6b - The walk, the owner's.** On the MacBook, with the package
    from a draft release (a tag, the owner's word), what `KNOWN.md` lists
    under the Mac, each struck when seen; then the owner names the fix
    for `mez open` over a slow `open(1)`, if it shows, and whether a
    "stopped" is said at once.
  The task as written: `deploy.md` "macOS",
  `README.md`'s table, `troubleshooting.md`, `releasing.md`; the wizard's
  locked words for a Mac (they say "installer"). Then the human's, on
  the MacBook: the package from a draft release, Open Anyway, the
  wizard, a sale and a printed bill, a restart with nobody signed in and
  a tablet reaching it, `mez.local`, the icon, the uninstaller (ADR-732,
  "Not known"). From 2b (ADR-734): the words say a venue's Mac keeps
  FileVault off, or its daemons wait after a power cut for someone to
  unlock the disk; and a command run by hand is `sudo -u _mez`, as on
  Linux. From 5 (ADR-737): on the runner Chrome opened the till as a
  window of its own and `open(1)` had not answered thirty seconds later,
  so `mez open` showed its failure dialog over a till that had opened:
  see whether the icon does the same on the MacBook, and the fix is the
  owner's to name; and `launchctl print` answers a person who is not
  root, so a "stopped" could be said at once (ADR-735, 2), the owner's
  to choose. **Check:** the walk, written into `KNOWN.md`.
- [x] **Task 7 - A venue made in a container, in the browser.** As the
  owner answered (an ADR amending ADR-266): the wizard answering a
  browser that holds the setup token where the image says its callers
  are never at loopback; `NotSetUp` saying, in a container, how to get
  the link. **Check:** `internal/api`'s gate tests with the setting on
  and off (a relayed request, a proxy's headers and a caller with no
  token still refused); a walk through Docker, the engine started for
  it with the owner's leave.
    Done 2026-12-06 (ADR-739). The setting is `container`
    (`MEZ_CONTAINER`), set by the image's `ENV`; with it on, the gate
    (`mayAskSetup`, Create's and the bring-back's) takes a browser
    straight from mez's page holding the token wherever it is, and a
    server with no token stays closed. `GET /api/v1/setup` tells
    `container` to every caller but the relay's; `here` is unchanged.
    The words by place (`placeOf`: pc, mac, container): `NotSetUp`, the
    locked notice ("Open the setup link to set up"), the lost answer's and
    the pair screen's give `docker compose exec mez /mez setup-link` or
    `pair`. From the security review: Create's limit counts only a caller
    holding the token, so no device spends the owner's tries. Walked in
    Docker Desktop on Windows, the engine already running for other
    projects (not started for this): compose up, the link, Create to the
    printer step. Docker Desktop on a Mac is the owner's.
- [x] **Task 8 - The compose file from a release runs as downloaded.**
  `build/docker-compose.yml` names the release's image
  (`ghcr.io/mez-pos/mez:<version>`, written in by the release job) and
  has no `build:` block; building from source is a second file or a
  flag. The package made public is the owner's. **Check:** `docker
  compose config` on the released file; `deploy.md` "Docker" rewritten
  around `up`, then the link, with Docker Desktop on a Mac named.
    Done 2026-12-06 (ADR-740). The repository's file names the tag
    `unreleased`; `build/release.sh compose` writes the version in and
    refuses a file that builds; the release checks what it wrote with
    `docker compose config`, and CI checks it and the source pair on
    every run. From source: `build/docker-compose.source.yml`, a second
    `-f`. The venue's volume is named `mez-data` in any folder, so a
    newer release's file saved elsewhere finds the venue. Walked in
    Docker Desktop on Windows with a local build tagged as a release's
    image: `up -d` in a folder of its own, the link, the wizard, then a
    next release's file from another folder. The release's own steps run
    at the next tag; the package is still private (`unauthorized`).
- [x] **Task 9 - A container tells devices an address they can reach.**
  A setting for the address the venue's devices open (the Mac's or the
  host's on the LAN), used by Pair a device and its QR codes in place of
  the container's own; `mez.local` said to be unavailable there.
  **Check:** `internal/api`'s address tests; the pairing screen walked in
  a lab with the setting.
    Done 2026-12-06 (ADR-741). The setting is `lan_url`
    (`MEZ_LAN_URL`), a commented line in the compose file; one function,
    `venueAddresses`, decides what Pair a device's code and QR, the
    wizard's last step and the tables' codes on the Wi-Fi offer: nothing
    on a loopback listener, `lan_url` alone where set (in a container or
    not), nothing in a container without it, else the adapters. In a
    container there is no `mez.local` (the announcer is not started), and
    both answers say `container`, so the screens say how to set it, with
    the page's port. Walked in Docker, not a lab: a lab listens on
    loopback, where nothing is offered. Docker Desktop on Windows, the
    engine already running for other projects, published on 7790: without
    the setting and with it, a second browser pairing from the address
    the QR carries. Docker Desktop on a Mac is the owner's.
- [x] **Task 10 - The contributor's changes, read and mended.** Not in the
  phase's plan: six pull requests merged from `roy2oo5` between 2026-12-10
  and 2026-12-22 (#20 to #23, #25, #31), brought in at the owner's word to
  be tested, held to the conventions and mended. **Check:** `make check`,
  `make sim`, `make android`; the kitchen board and a double-click walked.
    Done 2026-12-22 (ADR-742 to ADR-745, which write down what the pull
    requests decided). Right as merged: #20 (a press inside a menu), #21
    (go1.26.12, x/net v0.64), #23 (CI's installer and APK) and #31's table
    move. Mended: portions that an older mez could not read (marker
    migration 00091, projection 21) and that a joined bill's display lost;
    dishes that could not be ticked on New tickets, so never at a bar;
    layout and text size moved from the head to a Display sheet; pages
    measured again when the size changes; the double-click opened once, at
    the setup link again on a second click, and a click while it starts
    waited for; a line's quantity bounded when changed, not only when rung.
- [x] **Task 11 - On Windows the server keeps its port to itself.** Added
  2026-12-22 at the owner's word, from a security review of Task 10: a
  second program on the PC could take `localhost:7777` under a running
  mez. **Check:** `cmd/mez`'s listener tests; the real binary beside a
  second program; `make sim-kills`.
    Done 2026-12-22 (ADR-746). `SO_EXCLUSIVEADDRUSE` on the server's and
    the mirror's listener; a taken port waited for three seconds on
    Windows, then refused in words. Linux and a Mac are as they were.
- [x] **Task 12 - A release lists the tablet app as a file.** Added
  2026-12-22 at the owner's word: a release had the signed app inside
  its binaries and no `.apk` among its files. **Check:** `make dist-app`
  with a stand-in and without; the notes printed; CI's step.
    Done 2026-12-22 (ADR-747). `make dist` ends with `dist-app`:
    `dist/mez_<version>_android.apk`, the package the binaries embed.
    The notes' table and words name it. Seen at the next tag.
- [x] **Task 13 - One code to pair by.** Added 2026-12-22 at the owner's
  word: "the pairing QR code does not work properly, it shows two QR
  codes". **Check:** `tablet-app.test.ts`, the API's pairing tests; the
  modal, the wizard's last step and the pairing screen walked in a lab.
    Done 2026-12-22 (ADR-748). One code a place; an Android browser that
    opens it is offered the app before the code is used; the wizard draws
    the address by number and says the name. From its review: nothing to
    press while the PC is asked, and a tablet asking for the desktop site.
- [x] **Task 14 - A big line is one row with a count.** Added 2026-12-22
  at the owner's word, from Task 10's question: twelve chai were twelve
  rows. **Check:** `board-prefs.test.ts`; a bar's display walked in a lab.
    Done 2026-12-22 (ADR-749). Five or more of a dish are one row, "3 of
    12", a tap one more and a minus one back; fewer are a row a plate.
- [x] **Task 15 - A tablet can be kept on mez.** Added 2026-12-22 at the
  owner's word, from Task 10's question: an ordinary tablet's Back leaves
  the till. **Check:** `LockTest`, `make android`, the way out's page in a
  browser.
    Done 2026-12-22 (ADR-750). A switch in the way out, behind its PIN:
    pinned as mez starts, the bars hidden while it is. Not seen on a
    tablet.
- [x] **Task 16 - A swapped drive is found though a sale reached it
  first.** Added 2026-12-22 at the owner's word, from the CI test that
  failed twice running. **Check:** `internal/backup` on Windows and
  Linux; the new test failing on the old code.
    Done 2026-12-22 (ADR-751). A destination is whole when a restore can
    start from it, not when it holds something.
- [x] **Task 17 - The kitchen board, denser: decided (an ADR, no code).**
  Added 2026-12-31 at the owner's word: "all the orders text and boxes
  are so large and take lots of space". The board photographed in a lab
  with a rush of thirteen, a critique, a mock drawn and measured, and the
  owner's four answers: Regular to start, a row a portion stays, the rest
  as the mock, plan the build. **Check:** ADR-752 and the tasks below.
    Done 2026-12-31 (ADR-752). Nothing in the app is changed. The mock is
    in `new-claude-design/kds-2026-12-31/` (this machine): open
    `Main.dc.html` in a browser; `src/look.mjs` counts what fits.
    The same evening the owner saw the mock and chose one row for a
    line of two or more after all (ADR-753). The mock, Task 19b and
    "Done when" follow it.
- [x] **Task 18 - The card at three sizes.** ADR-752, 1 to 3. The board's
  own sizes in `tokens.css` and tokens.md ("A kitchen card") in place of
  `text-kitchen` and `text-display` on this board; the size kept on the
  device (`board-prefs.ts`), a kept dish size read as Regular; **Ticket
  size**, three choices, in `DisplaySheet.tsx` where Dish text size was;
  `card-styles.ts`, `card-parts.tsx` and `TicketCard.tsx` take every size
  from it, a dish's row and the button at the heights of ADR-752, 3. The
  card's parts stay where they are: Task 19 moves them. The spec's
  Display and Constraints, and PRODUCT.md's line on the kitchen's type,
  in this task. **Check:** `board-prefs.test.ts`, `card-styles.test.ts`;
  in a lab at 1024 and 1366 the rush of thirteen counted at each size,
  and no row under its height.
    Done 2027-01-01 (ADR-754). The sizes are in `ticket-sizes.css`, which
    only the terminal imports, and a column's floor and the 8px between
    cards are theirs too. Whole on page 1 of the thirteen: on Regular 5 at
    1024 and 7 at 1366 (3 and 5 before), on Compact 7 and 11, on Far 3
    and 3; no row under its height. For Task 19: a plain dish is at the
    top of its row, the source row still wraps on a band of 20rem (Far at
    1920), and a 12px chip at `rounded-tight` reads as a pill (the mock's
    radius is 5px).
- [x] **Task 19 - The card's parts.** ADR-752, 4 to 6. The head band: one
  word on its own ground, the source row starting with how far the
  ticket is, Late's filled timer and its edge drawn over the card's own,
  no top rule and no bar towards late. The rows: choices on one line, a
  removal in bold ink with its stop sign, a voided line as its name and
  its chip, the rule in the line colour, a plain dish in the middle of
  its row. The button a quiet bar; solid when picked. The expo's card
  draws the same parts (`ExpoCard.tsx`) and must still hold. The spec's
  "A ticket card" in this task. **Check:** the card's tests; a lab at
  1024, 1366 and 1920: the rush's tickets measured against the mock's
  (T7 about 348px on Regular at 1366, 556 before), Late told from
  Waiting in a greyscale screenshot.
    Done 2027-01-01 (ADR-755). T7 is 340px on Regular at 1366; whole on
    page 1 of the thirteen on Regular, 7 at 1024 and 8 at 1366 (5 and 7
    after Task 18). Late is told from Waiting in grey by its filled timer.
    For Task 19b: a dish's words are `DishWords` in `card-parts.tsx`, which
    a row of one and a counted row share, and `plainDish` says which sit in
    the middle; the box is `border-line-field`, `rounded-ticket`. For Task
    22: the expo's chip still says two things ("WAITING · MAKING"), and its
    rows, which take no taps, are as tall as their words.
- [x] **Task 19b - A line of two or more is one row.** ADR-753. Added
  2026-12-31 at the owner's word. `COUNTED_FROM` 2 (`board-prefs.ts`);
  how many in a gutter at the left of every row; the box holding how
  many are made; the minus under the quantity, its tap the row's left
  end, the gutter two lines tall from the start so no row moves; all
  made, the row idle and the minus not. ADR-749's row, with its count in
  words and its minus on a line of their own, goes. The expo's card and
  the pass say the quantity and take no taps. The spec's rows in this
  task. **Check:** `board-prefs.test.ts` (one row from two, its next and
  its last, a voided line, the pass); a lab at 1024 and 1366: three
  dosas counted to one, taken back, counted to three, the row as tall
  throughout; T7 about 298px on Regular at 1366 (348 after Task 19); All
  day and "n of m made" following.
    Done 2027-01-01 (ADR-756). Whole on page 1 of the thirteen on Regular:
    8 at 1024 and 10 at 1366 (7 and 8 after Task 19); the row one height
    from none to three and back. T7 is 328px at 1366 while the pass rail
    holds a column to 256px, and 291 at the mock's 264: for Task 20 to
    see. For Task 22: the expo's row says "1 DONE" in the box's place.
- [x] **Task 20 - The dock.** ADR-752, 7 and 8. The pass, Coming next,
  the pages, Done today and Display in one row at the foot, at every
  width; `PassRail.tsx`'s rail and `BoardFoot.tsx`'s row of switches
  retire; Sound, Late reminder, Group by table, Night and Change station
  in the Display sheet; Lock in the head. A ready ticket's name is not a
  button; Served and Recall are, with their words; Undo for five seconds
  in their place. The keys as they are (Backspace recalls the last to
  the pass). **Check:** the pass's and the foot's tests; a lab at 1024
  with six on the pass (it scrolls, its count says how many) and the
  board paging; a recall, its Undo, a Served and its Undo by hand.
    Done 2027-01-01 (ADR-757). Whole on page 1 of the thirteen on Regular:
    10 at 1024 and 13 at 1366 (8 and 10 after Task 19b), which is "Done
    when"; T7 is 291px at 1366. For Task 22: the expo's board has the dock
    already, and `PassCard.tsx` goes with Lanes and Cards.
- [x] **Task 21 - The head says the load, and All day opens.** ADR-752,
  9. "13 to make", "2 late", "3 waiting"; All day a button whose panel
  holds the whole list and Coming next, open to start from 1600px.
  **Check:** `kitchen-logic.test.ts` for the counts; a lab at 1024 (the
  line shows what fits and the panel opens over a narrower board), 1366
  and 1920.
    Done 2027-01-01 (ADR-758). The panel is beside the board and never over
    it, and Coming next's list is there alone: Task 20's sheet is gone.
    Whole on page 1 as after Task 20, 10 at 1024 and 13 at 1366; with the
    panel opened by hand 7 and 10. For Task 22: the expo's head has no load
    and no All day, which ADR-752 does not settle.
- [x] **Task 22 - One board, and the expo's on the same card.** ADR-752,
  10. Lanes and Cards leave `DisplaySheet.tsx`, `board-prefs.ts` and
  `KitchenBoard.tsx`; a kept layout starts on the board. `ExpoBoard.tsx`
  and `ExpoCard.tsx` at the three sizes, with the dock (Done today,
  Display) and its Served as it is. **Check:** the expo's tests; a lab
  with the Pass station at 1366 and 1024.
    Done 2027-01-01 (ADR-759). The expo's card says one word in its band and
    marks what is made where a station does; its head says its load, and it
    has no All day. Whole on page 1 of the expo on Regular: 14 at 1366 (13
    before) and 10 at 1024; the station's board still 13 and 10.
- [x] **Task 23 - Walked, measured and written down.** A lab at 1024x768,
  1366x768, 1920x1080 and upright at 800x1280, the rush of thirteen and
  a rush of twenty-three, on each size; a bump bar's keys; paper as well
  as night; the board left to turn Late. `kitchen-display.md` whole
  again (its "Decided, not yet built" gone, its table of fits measured
  anew), tokens.md, `KNOWN.md`, and the critique run again against the
  findings of 2026-12-31. **Check:** the numbers in "Done when", below.
    Done 2027-01-01 (ADR-760). On Regular 13 of the thirteen at 1366 and 10
    at 1024; of twenty-three, 13 and 10, and all 23 at 1920. Mended on the
    way: a counter order's number cut off in Coming next, and the station's
    name squeezed out of the head when the server is lost. The critique is
    26 of 40 (25) with three P1s (ten), in `KNOWN.md` as KDS-44 to KDS-61
    with no task yet (the owner made the P1s Tasks 24 to 26 the same day).
    Left of the board's "Done when": the owner sees it on
    the venue's own kitchen screen.
- [x] **Task 24 - A ticket that goes on says so.** Added 2027-01-01 at the
  owner's word, as Tasks 25 and 26 (KDS-44). A ticket taller than a
  column is split, and its next part is headed "T6 · continued"; the part
  before it, at the end of a page, ends in a closed edge with no button
  and no word, so a cook can make half an order. `TicketFlow.tsx`: the
  last part on a page says at its foot that the ticket goes on, and how
  many dishes are past the page; the pager says it too, where it now says
  "Next page" or counts only other tickets. The words take their own
  room and never lie over a dish. The expo's board is the same flow and
  gets the same. **Check:** tests for the words and the count; a lab with
  one ticket longer than a column, at 1024 and 1366 on each size, split
  at the end of a page and inside one; `fit.mjs` again, 13 whole at 1366
  and 10 at 1024 on Regular as before.
    Done 2027-01-01 (ADR-761). "3 more dishes, page 2" at the cut, "Goes on"
    where the rest is beside it, and "Rest of T6 · 4 more" in the pager, at
    the station and on the expo. Still 13 whole at 1366 and 10 at 1024.
- [x] **Task 25 - The expo hears of an order all up on another page.**
  (KDS-45.) The expo's pager says a quiet "1 more" over an order whose
  food is all on the pass going cold (`ExpoBoard.tsx`, `newBeyond: 0`);
  only the head's "2 all up" tells. The pager says it, "3 more · 1 all
  up", and asks to be looked at as a station's does for a new ticket. An
  order all up on an earlier page counts as well: there the way to it is
  Oldest or Back. The order of the board stays by age: putting what is
  all up first is the owner's to choose, not this task's. **Check:** tests
  for the words; a lab with the Pass station at 1366 and 1024, an order
  readied on page 2 while page 1 is in view, and the other way round.
    Done 2027-01-01 (ADR-762). "3 more · 1 all up", "Oldest · 1 all up" and
    "Back · 1 all up", in mustard, each on the button that leads to it. An
    order any part of which is in view is not counted.
- [x] **Task 26 - One slow move does not stop the board.** (KDS-46, F36.)
  While a move is on its way every button on the board waits, up to the
  request's 10 seconds on a bad network, and a tap in that time, or
  within 700 ms of the board moving, is dropped without a word. An ADR
  first. To settle in it: each move's answer is the whole board
  (`use-kitchen-board.ts`), so two sent at once can lay an older board
  over a newer one; recommended, the taps are kept and sent one after
  another, each card showing at once that its tap was taken. What a kept
  tap does when the one before it fails, when its ticket has moved since,
  and when the server is lost. A second tap on the same button stays one
  tap. The 700 ms hold stays (KDS-3: it stops a double tap landing on the
  card that slid under the finger), but a tap it drops is shown as not
  taken. Ready, Start, a dish, Recall, Served, each Undo and the keys
  alike; the expo's Served too. Split it if it is more than a session.
  **Check:** tests for the order of sending and each failure; a lab with
  the answers held back 5 seconds: three tickets readied in a row, a
  double tap, a failure in the middle, the server stopped with two kept.
    Done 2027-01-01 (ADR-763). A tap is kept, its card says so at once, and
    the taps go one after another, each looked at again as its turn comes.
    One refused stops nothing; one with no answer lets go of the rest, by
    name. A tap not taken says "Not taken" over the finger.
- [x] **Task 27 - A failed tap moves no card.** (KDS-47, F38.) Added
  2027-01-01 at the owner's word. A failure's line over the columns moves
  every card down, and up again 8 seconds later, and a tap just then is
  not taken. Say it where no card moves, and on the ticket it is about.
  **Check:** every card's place measured before, during and after, at the
  screens from 640 to 1920; the server stopped with two kept; the expo's
  board and the pass.
    Done 2027-01-01 (ADR-764). The words are a red plate over the head's
    left part, and the button or dish that was tapped is red with a
    warning sign for the same 8 seconds. No card moves by a pixel.
- [x] **Task 28 - An allergy in the head, and three more.** (KDS-55,
  KDS-57, KDS-59, half of KDS-52.) Added 2027-01-01, when the owner asked
  for what was left to be fixed: the critique's P2s that are not a choice
  of looks. An allergy is not in a ticket's head, nor where it goes on;
  Backspace just after a Ready loses the dishes' ticks, where the Undo on
  the glass keeps them; the expo says MAKING over an order nobody has
  started; CHANGED fades until its word cannot be read. **Check:** tests
  for each; a lab at every size, the rush still whole as before.
    Done 2027-01-01 (ADR-765). The allergy's red sign is beside the name and
    beside "T6 · continued", and no card is taller for it on Regular in a
    rush. Backspace is the Undo for its five seconds.
- [x] **Task 29 - The guest's dish sheet gives the focus back.** (TECH-39.)
  Added with Task 28. Closing it leaves a keyboard or a screen reader at
  the top of the menu. And the records that call open what was mended
  since: BO-45, TILL-52, TILL-53, BO-56, KDS-43, TBS-21, TILL-26, TILL-25.
  **Check:** the sheet closed by Escape, Close and Add on a phone; a
  dialog on the till as before.
    Done 2027-01-01 (ADR-766).
- [x] **Task 30 - What a kitchen card's colours say.** ADR-767, 1 and 4
  (KDS-48, KDS-51). Added 2027-01-02 at the owner's word, as Tasks 31 to
  33, from options drawn first. `card-styles.ts`, `TicketCard.tsx`,
  `card-parts.tsx`, and the expo's card where it shares them. The Ready
  bar of a started ticket is `chip-info`; on a station with no Start
  (ADR-451) it turns blue at the first dish made. New is an outlined
  neutral chip, a note a neutral box, two or more of a dish `fg`.
  CHANGED's frame is 2px, Late's edge 3px, and the two still show at once
  on one card and on a picked one. Not drawn: a New in its first minute,
  solid mustard today; recommended, solid in the ink, since its landing
  ring is mustard already. `tokens.md` and `kitchen-display.md` with it.
  **Check:** tests for which bar is blue; the contrast of each pair held
  by `tokens.test.ts`, night and paper; a lab with the rush: started told
  from not in grey as well (its glyph and word), and 13 whole at 1366 and
  10 at 1024 on Regular.
    Done 2027-01-02 (ADR-768).
- [x] **Task 31 - A pass that is full, and food going cold on it.**
  ADR-767, 2 and 3 (KDS-49, KDS-50). `DockPass.tsx`. Minutes ready turn
  `highlight-text` from 5 and filled red from 10, two constants. When
  the wide tickets do not fit, each is its name over its minutes, as many
  whole ones as fit, then "+7 more"; a tap on a small one or on "more"
  opens the pass as a list, as Done today opens, every ticket with its
  Recall, and its Served where the station serves its own. A ticket with
  its Undo on offer, or whose tap failed, stays wide and in view; an
  allergy keeps its sign and a voided one its word. Nothing may change
  size under a finger: the 700 ms hold covers it (KDS-3). Not drawn: a
  station that serves its own pass, where Served is the common tap;
  recommended, in the list with Recall, and if that is a tap too many on
  the walk, say so and ask. Split it if it is more than a session.
  **Check:** tests for the two times and for what fits; a lab with four
  and with seventeen on the pass at 1366, 1024 and upright at 800, one
  recalled by hand from the list and one by Backspace, an Undo at once.
    Done 2027-01-02 (ADR-769). Where a station serves its own pass and it is
    full, Served is two taps: the owner is asked whether that is one too many.
- [x] **Task 32 - The card's words, larger and not cut.** ADR-767, 5 and
  6 (KDS-53, KDS-54). A token of its own for the chips, `--ticket-state`:
  14 on Regular, 18 on Far, 12 kept on Compact unless it fits, the chip's
  height as it is (at 2px taller the rush lost a ticket at 1366). The
  source row, `sourceParts` and `madeText`: "2/4 made", the first name,
  the number, the guests; a bag beside the name for takeaway, as tall as
  the allergy's sign and after it, said as "takeaway" to a screen reader.
  Not drawn: Counter, Delivery and "From a phone" stay words, after the
  first name; two senders on the board with one first name take their
  initial. `BoardHead.tsx`: the load at 20px from 1280px wide. The
  expo's card and head the same. **Check:** tests for the row's words; a
  lab at each size and screen, whole tickets as before, no name cut from a
  row on Regular, and a counter order with a bag and an allergy whose
  timer stays on the name's row.
    Done 2027-01-02 (ADR-770). With an allergy the bag is after the chips.
- [x] **Task 33 - The board explains itself.** ADR-767, 7 (KDS-58).
  After Task 31, which changes where Recall is. Under 1280px the dock's
  glyphs have their word under them at 12px, in the dock's height.
  `DisplaySheet.tsx`: a line under each switch, and under them the keys,
  a station's own and the expo's own, and what the bag and the allergy's
  sign mean. The words say what the code does: what the chime sounds for
  (`use-chime.ts`), and that Backspace is the Undo for five seconds and
  Recall after (ADR-765). The station picker's paragraph on keys stays.
  **Check:** tests that each switch has its line and each key the board
  takes is listed; a lab at 1024 and upright at 800, the pass losing no
  ticket it showed after Task 31, or the count said in the ADR.
    Done 2027-01-02 (ADR-771). 7 at 1024 and 6 at 800, as before; where it
    loses one is in the ADR.

## Done when
On a Mac that has never had mez: the package from the release is opened,
the wizard makes a venue, a bill is printed, the Mac is restarted and a
tablet reaches mez before anyone signs in, and the icon opens the till.
In Docker Desktop on a Mac: `docker compose up -d` with the released
file, the link, the wizard, and a tablet paired by scanning the code the
back office draws.

The kitchen board (Tasks 17 to 23, ADR-752 and ADR-753): on a display
set to Regular a rush of thirteen tickets shows all 13 whole on its
first page at 1366x768 and 10 at 1024x768 (5 and 3 before); on Regular
and Far nothing that
moves a ticket or ticks a dish is under 48px; Late is told from Waiting
without its colour; and the owner has seen it on the venue's own kitchen
screen.
