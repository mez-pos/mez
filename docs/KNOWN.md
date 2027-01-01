# Known broken, left out, and not seen by eye

> What is known to be wrong, limited or unchecked, by screen and by ADR, newest
> first. Moved out of `STATE.md` on 2026-10-05 (rebuild Task 17h3) so that file
> stays short. **Not read whole.** Before changing a screen, find its entry here
> (search for the screen's name or its ADR) and read that one.
>
> A task that leaves something broken, left out or unseen adds or edits its entry
> here, and puts in `STATE.md` only what the next task must know. An item is
> struck from a "not seen by eye" list when someone has seen it in a browser, and
> not before: the walk of Task 17h2 (ADR-199) struck what it saw, and no more.

- **A swapped backup drive, Phase 21 Task 16 (ADR-751)**: proven by
  tests on Windows and Linux. **Not seen by eye**: a real USB drive
  pulled and replaced under a selling venue; a bucket emptied.

- **A tablet kept on mez, Phase 21 Task 15 (ADR-750)**: `LockTest`, and
  the way out's page in a browser. **Not seen by eye**: on a tablet or an
  emulator, any of it: the switch, Android's "App is pinned", the bars
  hidden, the pin again after Android's settings, Stop keeping it.

- **A failed tap, Phase 21 Task 27 (ADR-764)**: walked in a lab from 640 to
  1920 at the station and on the expo: one refused, three with no answer,
  the server stopped, a dish, the pass, a card's Undo, on night and paper.
  **Not seen by eye**: a kitchen screen across a kitchen; a screen reader.
  - **KDS-66 (P3)**: the bands "Not up to date" and "Sound is blocked" are
    lines under the head, and still move every card as they come and go.
  - When a move went through and only its answer was lost, the board says
    "did not move" though it did, for its 8 seconds; the card is right.

- **Kept taps, Phase 21 Task 26 (ADR-763)**: walked in a lab at 1366 with
  each answer held back 2 to 5 seconds: a station's Start, Ready, dishes,
  Recall, Undo, done drawer and keys, its own pass's Served, and the expo's
  Served and keys; one refused, two moved on another screen, the server
  stopped. **Not seen by eye**: a kitchen on real bad wifi; a bump bar; a
  wet hand's double tap; a screen reader on "Not taken".
  - **KDS-64 (P3)**: on a line of two or more the next portion cannot be
    tapped until the last is answered: on a slow network three made are three
    taps a few seconds apart, each said when not taken.
  - **KDS-65 (P3)**: after a tap, a bump bar's Enter with no pick is the
    tapped button's while that card is on the board, so it is one tap with
    it and not the next ticket's (older than the task, seen more on a slow
    network).

- **An order all up on another page, Phase 21 Task 25 (ADR-762)**: walked
  in a lab on the expo's board, every page, on Regular from 640 to 1920 and
  on Far at 800, 1024 and 1366, an order readied past the page and before it
  while the page was in view. **Not seen by eye**: a real pass screen; a
  screen reader on the pager.
  - **KDS-63 (P3)**: on a last page that still shows columns of the page
    before, those cards have no key, and Enter on one turns the page first
    (older than the task; the station's board too).
  - At 640 wide, with twelve all up each way and a cut order with a long
    name, Display loses 8px at its edge. No venue's screen is that wide.

- **A ticket cut by the end of a page, Phase 21 Task 24 (ADR-761)**: walked
  in a lab with a ticket of twenty lines on each size at 1024 and 1366, and
  from 640 to 1920 on Regular, at the station, on the expo and for someone
  who may only look; on paper, Late and picked. **Not seen by eye**: a
  kitchen screen across a kitchen; a browser from before Chrome 130, where
  the strips are not kept and both words could lie on a dish.
  - **KDS-62 (P3)**: a long ticket can start at a column's foot with its
    head alone, its first dish in the next column. It says "Goes on".

- **The kitchen board whole, Phase 21 Task 23 (ADR-760)**: walked in a lab
  with thirteen tickets and with twenty-three at 1024, 1366, 1920 and
  upright at 800 on each size, with a bump bar's keys, on paper and night,
  left to turn Late, in grey, and with the server lost. **Not seen by eye**,
  each struck when walked: **the venue's own kitchen screen, the owner's,
  the last part of the board's "Done when"**; a bump bar itself.
  **Found by its critique (26 of 40)**, the P1s checked in the code and
  Tasks 24 to 26 of Phase 21 since (KDS-44 mended by Task 24, ADR-761,
  KDS-45 by Task 25, ADR-762, KDS-46 by Task 26, ADR-763), and KDS-47 by
  Task 27, ADR-764;
  the rest have no task:
  - **KDS-48 (P2)**: a Late or Waiting ticket says it is started only by
    12px words and its button.
  - **KDS-49 (P2)**: "Ready 11m" looks as calm as "Ready 1m".
  - **KDS-50 (P2)**: seventeen on the pass show two and a half; the count
    alone says so, and the newest are the ones out of view.
  - **KDS-51 (P2)**: mustard is New, Waiting, Changed, a note, two or more
    of a dish, Undo and the pager (F11); CHANGED's frame is louder than a
    Late card beside it.
  - **KDS-52 (P2)**: CHANGED does not say what changed (F41), and its pulse
    takes its word to 3.5:1 for part of each beat.
  - **KDS-53 (P2)**: the source row is cut short on most started cards, how
    it leaves ("Takeaway") before who sent it.
  - **KDS-54 (P2)**: state words are 12px on Regular and 14 on Far, small
    for a screen across a kitchen; the head's "2 late" is smaller than the
    station's name.
  - **KDS-55 (P2)**: an allergy is not in the ticket's head, nor on "T6 ·
    continued".
  - **KDS-56 (P2)**: "No fries" typed as a plain choice has no stop sign;
    the menu editor does not say so.
  - **KDS-57 (P2)**: Backspace inside a Ready's five seconds makes the
    ticket again, its ticks gone, where the Undo on the glass keeps them
    (ADR-597 decided Backspace; not this case beside its Undo).
  - **KDS-58 (P2)**: nothing on the board explains its keys or switches
    (F43); at 1024 Recall, Done today and Display are glyphs.
  - **KDS-59 (P2)**: the expo says MAKING over an order whose stations all
    say NEW.
  - **KDS-60 (P3)**: a ticket past the tenth has no key but the arrows; no
    key turns the page.
  - **KDS-61 (P3)**: a plain line of two sits at the top of its row, where
    a plain line of one is in the middle (the minus's room, ADR-756).

- **One board, and the expo's card, Phase 21 Task 22 (ADR-759)**: the
  expo walked in a lab at 800, 1024, 1366 and 1920 on each size, on paper,
  with its keys, a Served and its Undo by hand and by key, a line part
  made, and its head from 640 up, with a cook's Lock; a station's display
  that had kept Lanes, then Cards. **Not seen by eye**, each struck when
  walked: a real pass screen; more than sixty orders ("60+ to serve"); a
  screen reader on them.

- **The kitchen's head and All day's panel, Phase 21 Task 21 (ADR-758)**:
  walked in a lab at 640, 800, 1024, 1366 and 1920 on Regular, and at 1366
  on Compact, on Far, on paper, in Lanes and Cards; the panel opened and
  shut by the mouse and by the keys, kept over a reload; `/pass` with a
  cook's Lock from 640 to 1366; the expo's head at 1024. **Not seen by
  eye**, each struck when walked: a real kitchen screen; a finger scrolling
  the panel's lists; a screen reader on the load and the panel; a station
  with a long name. **Known**: with the panel open at 640 the board
  is one column.

- **The kitchen's dock, Phase 21 Task 20 (ADR-757)**: walked in a lab at
  1024 with six on the pass and the board paging (Served, Recall, Ready
  and each one's Undo, the keys, every sheet), and seen at 1366, 1920 and
  upright at 800 and 640 on each size; `/pass` and the expo's board at 1024;
  paper once. **Not seen by eye**, each struck when walked: a real kitchen
  screen; a finger scrolling the pass on a touch screen (a mouse's wheel
  was); a bump bar itself (its keys were, Task 23); a screen reader on the
  glyphs' names. **Known**: at 640
  less than one ready ticket fits where the venue serves from the pass.

- **A line of two or more as one row, Phase 21 Task 19b (ADR-753,
  ADR-756)**: walked in a lab at 1024, 1366, 1920 and upright at 800 on
  each size: three dosas counted up and back by the mouse and by the keys,
  a dozen with eleven made, a voided line of three, on paper, on the pass
  in Cards and on the expo's board. **Not seen by eye**, each struck when
  walked: a real kitchen with wet hands on the minus, and the kitchens
  that asked for a row a plate (#31); two displays counting one line at
  once. **Known**: a cook
  who counts by tapping the quantity itself takes back with the second tap
  (the minus has come there; a double tap is held); on Regular a name of
  twenty-one letters takes two lines at 1366, in a column of 264px too.

- **The kitchen card's parts, Phase 21 Task 19 (ADR-755)**: walked in a
  lab at 1024, 1366, 1920 and upright at 800 on each size, in grey, with
  the keys, a recall's Undo, a long Late ticket over two columns, on the
  expo's board; on paper at 1366 only. **Not seen by eye**, each struck
  when walked: a real kitchen screen; a bar that skips Preparing, its "0 of
  2 made" when late.
  **Known**: on a board about 520px tall a ticket longer than its column
  can leave its head alone at a column's foot, its dishes in the next (P3,
  from before this task; no screen a venue has is so short).

- **The kitchen card at three sizes, Phase 21 Task 18 (ADR-754)**: walked
  in a lab at 1024, 1366, 1920 and upright at 800 and 640 on each size;
  on paper, in Lanes and Cards and on the expo's board at 1366 only. **Not
  seen by eye**, each struck when walked: a real kitchen screen at its own
  distance (ADR-752's reading distances are estimates); `/pass` on a
  till set to Large text.

- **One code to pair by, Phase 21 Task 13 (ADR-748)**: Pair a device and
  the wizard's last step walked in a lab with one code each, and the
  pairing screen as an Android browser (the app offered, the code kept,
  then this browser), the app's WebView, a PC with no app and a back
  office. **Not seen by eye**, each struck when walked:
  - A real tablet: its camera on the code, Chrome's download of the app,
    and the app's scan of the same code after.
  - A large tablet whose Chrome asks for the desktop site (it calls
    itself Linux; told by its touch screen): `tablet-app.test.ts` only.
  - A real QR drawn in the modal or the wizard: a lab listens on this
    computer alone, so its codes were stand-ins (the API's tests draw
    them).
  - **Left as is**: a browser paired at the address by number loses its
    pairing when the router gives the PC another; the name is there to
    type, and `deploy.md` says to reserve the address.

- **The kitchen's portions, layouts and dish size, a double-clicked
  `mez.exe` and an ordinary tablet, Phase 21 Task 10 (ADR-742 to
  ADR-745)**: the board walked in a lab at 1024, 1366, 1920 and 800
  upright in each layout, the expo's with its size, a table's party moved
  and the table seated again on the till (issue #29), and the double-click
  on Windows 11 with a browser that writes down what it is given, two
  clicks at once among them. **Not seen by eye**, each struck when walked:
  - A tablet: the bars shown, Home, Back at the first page leaving mez, a
    tablet pinned by hand through an update (ADR-744; `LockTest` and
    `BackTest` only), and a kiosk after the change.
  - `mez.exe` double-clicked by a person, with their own browser.

- **A venue made in a container, Phase 21 Task 7 (ADR-739)**: walked in
  Docker Desktop on Windows, from the image built here: `NotSetUp` and
  the locked notice in the container's words, then the link, Create,
  pairing and sign-in, to the printer step. **Not seen by eye**, each
  struck when walked:
  - Docker Desktop on a Mac, the phase's "Done when" (the owner's).
  - A real tablet opening the link at the computer's LAN address.
  - Docker Engine on Linux, whose gateway is 172.17.0.1.
  - The printer search in a container, which looks on Docker's network
    (Task 9's walk skipped the printer step). The last step and Pair a
    device are Task 9's, below.
  - The release's image pulled from `ghcr.io` by its compose file (Task
    8, ADR-740): walked with a local build tagged as the release's image,
    the package being private until the owner makes it public.
  - **Known, P3**: the link printed by `setup-link` says the container's
    port, 7777; published as another number the link must be changed by
    hand (`deploy.md` says so). A command in the notices breaks across
    lines at 1366 wide, as the Mac's do.
  - **Left as words that hold, not a container's** (ADR-739, 6): "run
    mez pair on this computer" (the no-code notice, Already set up's) is
    `docker compose exec mez /mez pair` in a container.

- **The address devices open, Phase 21 Task 9 (ADR-741)**: `lan_url`
  (`MEZ_LAN_URL`). Walked in Docker Desktop on Windows, the port published
  as 7790: with no address, the wizard's last step and Pair a device said
  the container's words with the page's port and the app's path, no
  `172.17` address and no `mez.local`; with it, the code's one place and
  its QR, and a second browser opening the address the QR carries paired.
  **Not seen by eye**, each struck when walked:
  - Docker Desktop on a Mac and its firewall (the phase's "Done when",
    the owner's).
  - A real tablet's camera scanning the QR; a Mac's `<name>.local` as the
    address.
  - The tables' codes on the Wi-Fi in a container (API tests only).
  - The words over https behind a proxy, where the page names no port
    (`system.test.ts` only).
  - **Known, cost**: a container on Linux with host networking offered the
    host's addresses and `mez.local` before; it now offers neither until
    `lan_url` is set (ADR-741, Rejected). The setting is a line edited in
    the compose file, made again on an upgrade, as the time zone is.

- **mez on a Mac, Phase 21 (ADR-732 to ADR-738): the walk on a Mac is
  owed** (Task 6b, the owner's, on the MacBook, with the package from a
  draft release, which needs a tag, the owner's word). Seen only on a
  GitHub runner (macOS 15.8.2, Apple silicon), installed by `installer`
  with nobody at the screen (ADR-737). **Not seen by eye**, each struck
  when walked:
  - The package opened from a browser's download: what macOS says of it on
    each version, **Open Anyway** (ADR-732, 2), and the installer's
    welcome and last pages.
  - `postinstall` with a person at the screen: the wizard opened in their
    default browser through `launchctl asuser`, the link on `open`'s
    standard input; a failure's dialog in front of the Installer (ADR-736,
    8 to 10).
  - macOS 13 and later: "background item added", mez under Login Items,
    Allow in the Background, and what turning it off does (ADR-736).
  - The wizard on a Mac: a venue made, the printer found and its test
    page, a sale and a printed bill, all by the daemon as `_mez` (macOS 15's
    Local Network privacy, which Apple says spares launchd's daemons).
  - The locked notice and the pair screen in a Mac's words (ADR-738): the
    package opened again to set up, `sudo -u _mez ... mez pair` from
    Terminal for a venue nothing has paired with.
  - The icon, from Finder, Launchpad and the Dock: Chrome's or Edge's
    window of its own (`open -n -b`, `--start-maximized`), Safari's tab,
    what the Dock shows while it waits, the dialog in front. **Whether `mez
    open` says it failed over a till that opened**, as on the runner, where
    `open(1)` had not answered in 30 s (ADR-737): the fix the owner's to
    name once it is seen or not.
  - The Mac restarted with nobody signed in, and a tablet reaching it;
    after a power cut, with FileVault on and off; the sleep settings
    `deploy.md` names.
  - `mez.local` beside the Mac's own mDNS responder, which holds port 5353
    (ADR-732); the Mac's own `<name>.local`.
  - The firewall turned on, and a tablet reaching mez through it, the
    binary signed ad hoc (ADR-732, 11).
  - A backup to a folder on a disk plugged into the Mac, written by the
    daemon, which macOS's privacy settings may keep from it; a restore.
  - The uninstaller at a terminal, told twice, the data deleted with the
    account and the log.
  - An Intel Mac; macOS 12 to 14; no Rosetta prompt on Apple silicon.
  - **Known, the owner's to choose**: a daemon stopped by hand is waited
    out for 45 s before `mez open` says so, though `launchctl print`
    answers a person who is not root (ADR-735, 2; ADR-737).
  - **Left as words that hold, not a Mac's** (ADR-738): "run mez pair on
    this computer" (the wizard's no-code notice, the restore's) is `sudo -u
    _mez /Applications/mez.app/Contents/MacOS/mez pair` on a Mac, as
    `deploy.md` says. On Linux the locked notice still names the installer.

- **The end-to-end audit again, 2026-11-29** (Phase 20 Task 41, its
  parts 41a to 41i; `docs/e2e-audit-2026-11-29.md`). Each finding with its
  evidence and cause is in the audit under its ID; those of a P0, a P1, or
  a P2 in tax documents and money, the data or the till are tasks of
  their own, built before 41i. **From 41b, the machine's run (ADR-706),
  Operations' by the rule, brought forward by the owner on 2026-11-29 and
  mended by Task 59 the same day (ADR-707)**, each read searched by what
  bounds it: flat from a month's history to a year's, measured, and the
  soak flat by day (the audit has the numbers). 41i walked them again at
  the close: flat from the soak's first week to its thirtieth day.
  - **RO-1 (P2), mended, the kitchen's board slows with the station's history.**
    A station's board, and every Start and Ready, which answer with it,
    read every ticket the station was ever sent (the board's query, its
    OR keeping the index's status out of it; the day's figures, by
    `sent_at` behind `status` in the index) and every order the venue ever
    had (the coming courses, `status != 'closed'`). At 220 bills a day,
    6 ms to 24 over a month, about a quarter of a second a read after a
    year, and every order event sends every display to read it again.
    Not what the month left at the Pass: with every ready ticket served,
    the board was 10.9 ms against 14.2.
  - **RO-2 (P2), mended, closing a bill slows with the venue's stock history.** The
    close takes the sale's stock (`stock.DeductSale`), whose first read,
    `SoldForOrder`, reads every stock movement the venue has made: its
    partial index (`stock_movements_order`, `WHERE order_id != 0`) is not
    taken for a bound order id. At 220 bills a day a close went 4 ms to
    14 over a month and a counter sale's payment, which closes it, 4 to
    11; about a tenth of a second more a close after a year.
  - **Not seen by 41b:** a soak longer than thirty days (the slopes above
    are straight lines drawn from it), the kills during a close, a
    migration or a backup (ADR-705's cost), and the server's memory over
    the month (the first audit's EO-12 read it by hand; the soak does
    not).
  - **Found by Task 59; the first two brought forward by the owner on
    2026-11-29 and mended by Task 60 (ADR-708), flat from a month to a
    year (the orders list 52 ms to 49, most of it the day's own orders;
    Needs attention 3.5 to 3.6), the P3s the owner's** (each
    read by its plan through the server's own SQLite, on a copy of 41b's
    soak, a month at 220 bills a day, and on a year grown before it as
    `TestMeasureKitchenAndClose` grows one; none is in the soak's routes):
    - **Mended by Task 60: the till's orders list reads every order the venue had** (P2, the
      till's by its screen, Operations' by its kind, as RO-1 and RO-2
      were). `OrdersOfDay` (`GET /api/v1/orders/today`: the till's Orders
      screen, again on every order event while it is open, and the back
      office's dashboard) asks for the orders not closed or opened or
      closed since the day began, in one OR, which no index serves:
      2.9 ms at a month, 54 ms at a year.
      `PickupCodesOfDay`, read with it, has the same OR. Mending it is not
      Task 59's cure: the day's orders want an index by when they were
      opened or closed, or the OR read in parts.
    - **Mended by Task 60: the back office's "Needs attention" reads every kitchen ticket**
      (P2, Operations', as the first audit's EO-9 was). `WorkedStations`
      (which stations put a ticket on the pass this week) is searched by
      the venue alone: SQLite takes the board's index because it gives
      `DISTINCT station` with no sort. 6.7 ms at a month, 132 ms at a
      year, read once a minute by the dashboard.
    - **A count of the orders not closed reads every order** (P3).
      `UnsettledOrderCount` (changing the courses or a tax setting) takes
      `orders_venue_status` whole, as a covering index, not
      `orders_unclosed`: 0.4 ms at a month, 5.9 ms at a year, and asked
      only on a change.
    - **The expo's tickets in the kitchen include a paper station's, for
      good** (P3, seen in the query, not walked). The expo's board reads
      every ticket still fired at any station, and a station worked from
      paper alone never puts one on the pass (ADR-473), so at a venue with
      an expo and such a station the read grows with that station's
      history, and the board may show its old orders. For 41f.
  - **Found by Task 60; the first brought forward by the owner on
    2026-11-30 and mended by Task 61 (ADR-709), under a millisecond from a
    month to a year, the P3s the owner's** (by
    planning every generated query with 00089's indexes and without
    them, and timing on a copy of 41b's soak and a year grown before it):
    - **Mended by Task 61: the hub's live stream reads every order the venue had, for each
      device, at each order event** (P2; the till's and the kitchen's
      screens all update by it). `VenueEventsAfter` (`internal/hub`,
      read by every connected device when the venue's stream moves) is
      searched by the venue's orders, each probed for events after the
      device's position, where the events' own ids give those after it
      at once: 9 ms at a month, 143 ms at a year, per device per event.
      `VenueLastEventID`, read as a device connects: 8 ms and 136. The
      soak connects no device, so neither was in any slope.
    - **Three more reads search the venue's orders whole** (P3 each):
      `OrdersByDocument` (an invoice or credit note looked up by its
      number), `OrderEventsOfOrders` (a range's orders its stored days
      lack) and `PickupCodesOut` (the codes on orders still out, found
      from every round a guest ever sent to collect, as a pickup order is
      given its code).
  - **From 41c1, the backup and the restore, walked (ADR-710): no P0, P1
    or P2, so no task; the P3s the owner's.** Walked in `I:\tmp\41c` (its
    `lab`, the dead venue's copy, the restores, the destination in `stick`).
    - **RC-1 (P3), after a restore the day's order numbers are given
      again.** Invoices take a new series (Task 42); order numbers carry on
      from the backup, so the orders lost in the last seconds (#0030 to
      #0032, their tickets at the kitchen) are numbered again by the next
      sales the same trading day.
    - **RC-2 (P3), a restore says "Credit notes: none in the backup" of a
      backup holding five** under the prefix before the last restore: it
      counts the current series (CN2) only. The invoices' line names the
      last of the series before it.
    - **RS-1 (P3), a restore over a venue is refused as a raw log line**
      (`level=ERROR msg="restore failed"`, the path's backslashes doubled),
      where its other refusals are sentences: `restore.ErrVenueThere`
      reaches `exitCode` unwrapped. Seen wider by 41c2, below.
    - **RB-1 (P3), the backup's badge at the foot of the back office's menu
      cuts its line** ("Last had everythin..."), at 1920x1080.
    - **RB-2 (P3), a bucket at an address where nothing answers waits 8 s
      and asks "is there internet?"**: a refused connection on the venue's
      own network is not the internet, and is known at once.
    - **RB-3 (P3), after a restore the dashboard says "no printer is
      failing" with a ticket held on the till's queue**; "Needs attention"
      does not count held jobs. The till's header does.
    - **RO-3 (P3), the orders list logs a read the till cancelled at
      ERROR**, once an open order, in the words meant for a damaged stream
      ("could not be read and is left off the list ... context canceled",
      `OpenTickets`).
    - **Not walked by 41c1:** backup to S3 against a server (none on this
      PC; MinIO no longer publishes a Windows server; rclone v1.76.0, its
      checksum held to the release, is in `I:\tmp\41c\s3bin` and was not
      permitted to run in the session: the owner's word); the whole copy
      taken at the day's turn by a server left running across it (litestream
      takes it at each midnight UTC on the PC's clock, which a lab cannot
      move: walked by setting its file's time back and starting again); a
      held job let go with Cancel; a real USB stick pulled (the owner's);
      the backup's times in a lab read the PC's date beside the venue's
      moved one, as nothing in the backup runs on the moved clock.
  - **From 41c2, the command line, walked (ADR-711): no P0, P1 or P2, so
    no task; the P3s the owner's.** Walked on the release build in
    `I:\tmp\41c2` (its `bin\mez.exe`, the scripts and their logs).
    - **RS-1, seen wider**: a refusal is a raw log line in `pair` (no
      venue; a kind not known), `unlock` (not locked; an id not known),
      `go-back` (no copy, said as "restore:") and `--test-print` (a printer
      not there, in the OS's words; a mistyped port told to check the
      printer is on), as in `restore` over a venue; and the commands that
      open the venue write two or three INFO lines before their answer.
    - **RS-2 (P3), `setup -currency` takes any three letters** (`XYZ` made
      a venue), and no screen changes a venue's currency after.
    - **RS-3 (P3), the owner's PIN is refused with two ranges**: 4 to 8
      for `123`, then 6 to 8 for `1234`.
    - **RS-4 (P3), `setup-link` for a folder with nothing in it** prints
      `http://localhost:7777` with no word that nothing is there.
    - **RS-5 (P3), `mirror -h` says `-generation mez restore -list`**,
      the backquoted words in its text taken as the value's name.
    - **RS-6 (P3), a relative `data_dir` is from the folder mez is run in**,
      not `config.toml`'s: under a service, System32 (not walked: the
      service installs); `running.md` does not say to write it in full.
    - **RS-7 (P3), the first run in a terminal does not print the
      wizard's address**: 89 migration lines, then a hint to run
      `mez setup-link`.
    - **RS-8 (P3), a wrong value in `config.toml` is refused without its
      file and line**, as a startup log line.
    - **Left by 41c2:** `service install`, `uninstall`, `start`, `stop` (they
      install), `open` (a window), `mirror` served (41h), a bucket's
      `restore` and `mirror` (no S3 server), the relay and the back office
      from away (the internet), a gateway beyond its settings. **For 41d**:
      a hard-locked person's right PIN is answered as a wrong one by design
      (ADR-260); whether the till's sign-in shows the lock is to see.
  - **From 41d, the till's sale, walked (ADR-712): two P2s on the till,
    each a task before 41i; the P3s the owner's.** Walked by three walkers
    in `I:\tmp\41d\lab-a3`, `lab-b` and `lab-c`, each finding checked
    against the lab's database or the code.
    - **RT-1 (P2), mended by Task 62 (ADR-713): the Bills screen's
      "collected" counted an old open order's payments** (`OrdersOfDay`
      lists orders not closed whatever their day, and each one's whole
      `NetPaid` was added). It is the day's own payments, voids and
      refunds now, each by when it was made, on any order.
    - **RT-2 (P2), mended by Task 63 (ADR-714): a dish taken off before
      it was sent folded only until the send** (the send sets
      `course_fired` on it, and `removedBeforeSent` folded only
      `!course_fired`): ET-7 again. The fold reads `sent` alone now.
    - **RT-3 (P3)**: the third lockout says "Try again in 14:54" of a lock
      that stays; no count of tries left; a lock's countdown lost on a
      reload. The tile's going is ADR-260's.
    - **RT-4 (P3)**: the print queue's Cancel drops a kitchen ticket with
      no word that the kitchen will not get it; the order still "Sent";
      the rows name no dish or time and keep printed ones.
    - **RT-5 (P3 gap)**: no sold out at the till or the tablet (ADR-109: a
      menu edit in the back office); a sold-out tile's tap says nothing.
    - **RT-6 (P3)**: two tills on one table: the tablet's send preview
      goes stale, then live on the other's line; its waiter's name is not
      the ticket's.
    - **RT-7 (P3)**: the tablet's sign-in pages seven people.
    - **RT-8 (P3)**: the tap that meets the session's end is dropped.
    - **RT-9 (P3)**: a split's cash share is asked to the paisa, the
      settling one too (ADR-377: "a split share is paid as it is").
    - **RT-10 (P3)**: the till at 1920x1080 stretches into empty space.
    - **RT-11 (P3)**: a split opens at two guests whatever the covers.
    - **RT-12 (P3)**: a held course is fired from Tables only.
    - **RT-13 (P3)**: a move is one tap with no confirmation; the join's
      "let it go" beside "This cannot be undone".
    - **RT-14 (P3)**: the bill of a joined table names one table; a MOVED
      slip names no dish; "Table 3" on paper, T3 on the till.
    - **RT-15 (P3)**: with the server stopped, "Not sent" for a read and
      "Couldn't send: Not sent"; the floor's timers run on.
    - **RT-16 (P3)**: the tip approval's PIN pad shows four dots for six.
    - **RT-17 (P3)**: on a shared tablet the next order opens as the last
      left it (Course view, empty); a cashier lands on an empty takeaway.
    - **RC-3 (P3)**: "Place of supply: 29", the state's code alone.
    - **Not walked by 41d:** the queue past its tenth try; a split of four
      or more on the tablet; letting a joined table go; a sold-out dish
      already on an open order; a card or UPI machine; the bar's display.
  - **From 41e, the till's corrections and the close, walked (ADR-715):
    four P2s, three tasks before 41i; the P3s the owner's.** Walked by
    three walkers in `I:\tmp\41e\lab-a`, `lab-b` and `lab-c`, each finding
    checked against the lab's database or the code; every Z-report held
    to the books (`I:\tmp\41e\books.mjs`) and every credit note even.
    - **Mended by Task 64 (ADR-716): RC-4 (P2), a credit note did not give
      its invoice's date**, which CGST Rule 53 (1A)(g) asks for. The note
      keeps its invoice's time and says "Against invoice SLC/26-27/000054
      of 16/11/2026" on paper, at the till, and in the sales and ledger
      files ("Against date", "Reference date", last). Read with it, for
      the accountant: Rule 53 (1A)(f) asks a note to an unregistered
      recipient for their name, address and State with no threshold, as
      Rule 46 has for the invoice, and (1A)(i) a signature; a mez note has
      neither for a walk-in guest, as its invoice has neither (ADR-633, 12
      (e) and (h)).
    - **Mended by Task 65b (ADR-718): RC-5 (P2), money that moved apart
      from its invoice was in no voucher of the ledger entries file**
      (Card 414.76 debited for a bill paid in cash; the cash and the void
      in no voucher). Each move row of the day's sales is a voucher of its
      own (Receipt, Payment, Contra or Journal, "Z2-1 #0042 open"), against
      Customer advances, Round off and Customer credit, so the payment
      ledgers come to the Z-report's payments and Round off to its cash
      rounding, which now counts the round-off of a payment taken again
      (it was Other). Left: a file written before has no voucher for an
      advance it took, so a later "earlier" voucher debits Customer
      advances that nothing credited; for the accountant, the two ledgers,
      the four types and whether a deposit before an invoice wants a GST
      receipt voucher (Rule 50), which mez does not issue (ADR-718, 8).
    - **Mended by Task 65a (ADR-717): RT-18 (P2), a bill paid again after
      its payment was voided opened no drawer and printed nothing**, and
      the paid step said the old card receipt "printed". Cash taken after
      the invoice opens the drawer; a guest who held the receipt gets a
      copy (DUPLICATE, the same number) with the payments as they stand,
      "Paid again" and the cash rounding the payment added; the paid step
      reads the newest receipt. Left, P3: at a venue that prints only on
      asking, a receipt asked for after a bill was paid again in rounded
      cash prints without "Round off on this payment", so its payments do
      not add up to its TOTAL on paper (the slip on the screen does).
    - **Mended by Task 66 (ADR-719): RT-19 (P2), what a cash in or out
      was for, and who allowed it, was on no screen or paper.** The
      Z-report keeps each movement and lists it under "Cash in and out" on
      the till, in the back office and on paper: "Out at 9:55 AM", the
      amount, what it was for, "By Meera Iyer, allowed by Arjun Mehta". A
      report stored before says its two sums alone, as it did; its
      correction lists them. RT-27, the drawer for a cash move, stays a
      P3, the owner's.
    - **RC-6 (P3)**: "Refunded to UPI UPI 7781"; a second note lists the
      line's whole quantity beside the rest's amount.
    - **RC-7 (P3)**: a card bill credited in full keeps its tip, and
      nothing says so (ADR-162 keeps it).
    - **RC-8 (P3)**: the Z-report's paper has no "Voided" under a method;
      a correction's paper does not say what moved.
    - **RT-20 (P3, the walker's P2)**: a dish rung after a table's first
      send has no stepper and no bin before it is sent (ADR-073's "its
      course not fired"), so a mistap on a second round is a manager's
      void. ADR-073's reason does not reach a line not sent.
    - **RT-21 (P3, the walker's P2)**: a line's discount cannot be taken
      off at the till (ADR-373: "not yet from a screen").
    - **RT-22 (P3 gap)**: a comp or a void takes the whole line.
    - **RT-23 (P3)**: a comped line's price unstruck; the comp's approval
      without its reason; the guest's paper silent on it.
    - **RT-24 (P3)**: a dish rung after the send and not sent is caught
      only after the payment.
    - **RT-25 (P3)**: after Give back the bill is open with no next step
      said; REFUNDED for a part credit; a full refund of a bill paid two
      ways refused on the sheet (ADR-084).
    - **RT-26 (P3)**: "Close the day" grey until the stock count, with no
      word why; the orders carried named without age or money.
    - **RT-27 (P3 gap)**: the drawer opens for no cash in or out and no
      Give back in cash: "nothing opens the drawer without a sale", ADR-282's
      recorded gap.
    - **Not walked by 41e:** the void and discount sheets at 1920x1080; an
      order discount taken off at the till; a credit note against a closed
      shift's bill and its correction; a tip's bill credited in parts; a
      correction's files; a cash move by a manager alone; the bar's display.
  - **From 41f, the kitchen and the guest, walked (ADR-720): no task;
    one P2 in the guest app, the owner's to bring forward, and twelve
    P3s.** Walked by three walkers in `I:\tmp\41f\lab-a` (the kitchen
    over time), `lab-b` (the expo, the bar and the paper) and `lab-c` (the
    guest on two phones), each finding checked against the lab's database,
    its paper, a screenshot or the code. The recall window, 04:00 and the
    display after the close held; the guest paid the right money, the
    phone, the UPI link, the till and the invoice alike.
    - **RG-1 (P2), mended by Task 70 (ADR-727, 70a to 70c, done
      2026-12-02): a new party joined a bill left open on an earlier day,
      and saw it.** Staff are now told every bill open at the table and
      choose one or a new bill, a new bill first where every bill is an
      earlier day's; each phone reads, orders and pays onto its own.
      What it was: A phone's first order at a table with an unclosed
      order asks staff "Asks to join the table's open bill. Accept if it
      is with the party there.", naming neither the bill nor its day; the
      table's ticket is its unclosed order whatever the day
      (`writeRound`, `UnclosedOrderAtTable`; ADR-214, ADR-262), and a
      close carries open orders. Accepted, the new party's dish joins the
      old bill (one invoice for two parties), and their phone lists the
      other party's dishes, what they paid, and "Pay Rs 1,394.00 by UPI"
      for their balance. Seen at T8 on Monday's #0060. The cashier's way
      out is Decline, if they know the bill is old. **Since 70a (ADR-727)
      the request names the bill**, an earlier day's in warning ink with
      its day and what is owed, and every other bill open there. **Since 70b the
      server takes the answer** (the bill named, or a new one of its
      own), and each phone reads, orders and pays onto its own bill; a
      round paid first at a table holding only an earlier day's bill
      opens its own. The till sends that answer from 70c; until then
      Accept joins the oldest.
    - **RK-1 (P3)**: a board left on across 04:00 sets the two trading days
      side by side, unmarked: two "#0001"s, timers in hours, no day on a
      card.
    - **RK-2 (P3)**: a ticket held by a printer that was off prints a dish
      voided meanwhile as a plain line, its VOIDED slip after it (the
      job's bytes are fixed when queued, ADR-080; the send already adds
      LATE, ADR-591).
    - **RK-3 (P3)**: a device clock stepped backward holds every tap on a
      board until it catches up (`tapHeld`, no lower bound); the keys
      still work. It is also why a lab's walk step can swallow a tap.
    - **RK-4 (P3)**: at 1024 the All day line can name one dish, then "+N
      more". Since ADR-758 a tap on it opens the whole list.
    - **RK-5 (P3)**: on the Pass at 1366, "Served · Kitchen + Bar" wraps.
    - **RT-28 (P3)**: the kitchen ticket reprint sheet does not say which
      row is a course's ticket or an add-on.
    - **RG-2 (P3)**: a sold-out refusal's red box stays at the cart's foot
      naming the dish already taken out.
    - **RG-3 (P3)**: "Your order: Not accepted" stays over the cart after
      "Put these back in my cart" (the first audit's EG-8, in part).
    - **RG-4 (P3 gap)**: a declined guest is not told why; Decline takes no
      reason.
    - **RG-5 (P3)**: a phone's order on the kitchen paper names the cashier
      who accepted it, not that it came from a phone.
    - **RG-6 (P3)**: at 360x640 Place order is below the fold of a cart of
      three lines.
    - **RG-7 (P3)**: the receipt page leaves out the HSN or SAC codes and
      the place of supply the printed invoice has.
    - **RG-8 (P3), found by Task 70b's review (ADR-727)**: a phone's poll
      of a gateway charge and its "let go" (`guestCharge`,
      `guestLetGoCharge`) check the phone's session and the table, not
      that the charge is on the session's bill. With two bills at a
      table, a phone of one party that held a charge id of the other's
      could read it or let it go. The id is unguessable and only the
      phone that started the charge is told it.
    - **Not walked by 41f:** the page's own clock left running across the
      hours (a lab moves a page's clock at a walk's step); the sound; a
      venue made with no expo station; the kitchen at 1024 worked by hand;
      a staff void of a phone's dish, a second phone declined, ordering
      closed on the phone; paying online; the receipt page at 360x640.
  - **From 41g, the back office and setup, walked (ADR-721): one P2 a
    task before 41i (Task 67), two P2s the owner's to bring forward, and
    twenty-one P3s.** Walked by four walkers in `I:\tmp\41g` (the wizard
    in `lab-a1` and `lab-a2`, the owner in `lab-b`, the manager and the
    records in `lab-c`, the probes in `lab-d` and `lab-d0-2`), each
    finding checked against the lab's database, a screenshot, the log or
    the code. The first audit's setup and back office findings are nearly
    all mended, and every probe it held holds again.
    - **Mended by Task 67 (ADR-722): RS-9 (P2), a GSTIN whose state is
      none passed setup, and the venue could not sell.** Setup, the wizard
      and the tax card hold a venue's GSTIN to a state the tax engine takes
      (01 to 38, 97), before its check digit and whatever is kept; a venue
      that cannot price a sale is a 409 `venue_not_configured`, the till
      saying "This venue's settings can't price a sale yet. The owner puts
      them right in the back office, under Settings." **Left**: a venue made
      before with such a number still cannot sell until the owner puts it
      right (now told where); a composition venue holding one trades on,
      and its card asks for a right one when next saved.
    - **RO-4 (P2), brought forward by the owner on 2026-12-01 as Task
      68 and mended by it the same day (ADR-725; its entry below 41i's):
      the live stream reads the venue's whole
      history to a paired till or back office with nobody signed in.**
      `GET /api/v1/stream` asks for a device token alone, where reading
      an order anywhere else asks for a person too; with `from_start`
      the till's token brought 1,573 events back to the first day, every
      payment with its tip and who took it. Only a kitchen display is
      kept from the history (and still hears each payment as it is made).
      A lent, lost or unattended tablet reads the takings with no PIN.
    - **RB-11 (P2), mended by Task 71 (ADR-728, done 2026-12-02): the
      Z-report's tax card cut its amounts at a phone's width.** Every
      figure of the report now reads whole at 360, 390 and 412, with a
      crore's takings: a tax's row goes to two lines on a narrow card, a
      total's figure under its label, the cards 16px inside their edge
      below 640, and an export file's size is never cut (in the day panel
      it was, at every width). What it was: "₹296.8" for 296.86 at
      360x640, across the card's edge at 390x844; the walk found
      Payments, Cash drawer and Exports cutting at 360 too. The paper
      and the wider screens were whole, and are as they were.
    - **RC-9 (P3)**: the Z-report's tips are one figure, not by how they
      were paid, so the card machine's batch is found by arithmetic (with
      BO-58, the files carrying no tips).
    - **RS-10 (P3)**: the venue's name cut at 60 without a word, and one
      character taken as a name. **RS-11 (P3)**: a printer at a closed
      port holds the wizard's printer step with no words. **RS-12 (P3)**:
      "Taxes and invoices" wraps in the step row at 1920.
    - **RB-4 (P3 gap)**: a manager's PIN allows 100% off a bill; no
      ceiling for a discount. **RB-5 (P3)**: a correction lists the
      shift's files, named for the report it corrects. **RB-6 (P3)**:
      Audit names a refund by the bill's day number, never the credit note
      or its invoice. **RB-7 (P3)**: a refused range said twice. **RB-8
      (P3)**: a test page to a printer that does not answer is "queued",
      the failure only on its row. **RB-9 (P3)**: the test page's sample
      barcode INV/26-27/000001, not the venue's prefix. **RB-10 (P3)**: a
      dish's price has no ceiling and 0 asks nothing.
    - **RB-12 (P3)**: the Z-report's tables at 360 hide Discounts and
      Total. **RB-13 (P3)**: the tip ceiling saves 150%. **RB-14 (P3)**: a
      price file refused when applied says so in a toast alone, with no
      word that nothing changed. **RB-15 (P3)**: Inventory counts its
      seven below zero twice. **RB-16 (P3)**: the hard lock's chip is the
      timed lock's. **RB-17 (P3)**: the Tips page's Z-report link reads
      as text at 390.
    - **RO-5 (P3)**: an idempotency key is the venue's, not the caller's.
      **RO-6 (P3)**: the API refuses a bad body in Go's words. **RO-7
      (P3)**: the built files carry no `nosniff`. **RO-8 (P3)**: a lock
      says "a few minutes" of fifteen.
    - **Not walked by 41g:** a real Tally import (no Tally on this PC; the
      owner's or their accountant's); the wizard's "I had mez before",
      Create failing part way, a backup written by it, and the wizard
      under 1366; QR codes at a venue listening on the network; the
      relay's gate; a cashier inside the back office's screens; a
      correction that changes a figure, and its files; pooling tips.
  - **From 41h, what the first audit could not test and this PC can
    (ADR-723): the tablet app, Linux and the mirror walked, no task,
    eleven P3s.** Three walkers in `I:\tmp\41h`: the Android app in a
    scratch emulator beside a lab (two sales each invoiced once, the
    network and the server lost and back with nothing doubled), the Linux
    build in WSL (the simulation through the days after with nothing found,
    twelve kills sound, a venue by hand to a restore), and `mez mirror`
    beside a lab (the venue's figures to the paisa, every write refused,
    new sales followed within a minute).
    - **RT-29 (P3)**: the tablet reads how late a table is by its own
      clock; a tablet whose clock drifts says lateness wrong (seen with the
      lab's clock moved back, the emulator's not).
    - **RO-9 (P3)**: SIGHUP ends mez with no shutdown and no last backup
      copy (a terminal closed or SSH dropped under mez run by hand; systemd
      stops it with SIGTERM). **RO-10 (P3)**: `mez-backup.txt` is CRLF on
      Linux.
    - **RS-13 (P3)**: the help on Linux is written for Windows (`D:` paths,
      "Windows service"), and `mez service status` there names
      `docs/deploy.md`, which the binary does not carry. **RS-14 (P3)**: a
      data folder its own owner made unwritable is called another
      account's. **RS-15 (P3)**: a mirror that cannot start says so in a raw
      log line in the system's words (RS-1 wider). **RS-16 (P3)**: a second
      mirror calls the running one's live copy a leftover.
    - **RB-18 (P3)**: the mirror's root answers raw JSON. **RB-19 (P3)**:
      its pairing page says to make a code in Devices, which a mirror
      cannot. **RB-20 (P3)**: its dashboard ends "Could not read the backup
      and the kitchen. Try again", reads a mirror refuses. **RB-21 (P3)**: a
      person locked on a mirror is told only that the PIN is wrong, for a
      day (against ADR-327).
    - **Still not tested, with the reason** (the audit's "Not tested at
      all"): the installer and the service (they really install on the PC
      they run on: the owner's, with the beta); Docker (its engine off, C:
      nearly full; Linux walked in WSL instead); systemd and a Raspberry Pi
      (none here); anything over the internet (a lab has no outside
      address; the server halves are Go tests; the owner's, with mez Cloud);
      online payment (no gateway keys); a real printer, drawer and card
      machine, and a power cut (the stand-ins keep the bytes, the kills
      stand in for the process; the owner's at the venue); a screen reader
      (a person's, with NVDA or Narrator). The tablet's way out, reboot,
      new address and QR scan were walked by Phase 18 and not again.
  - **From 41i, the verdict and the close (ADR-724): Phase 20's "Done
    when" holds, and what stays open is the owner's.** The machine's run
    again on `dfb7a189` (all as known) and each task's finding walked
    again (RT-1, RT-2, RT-18, RT-19, RC-4, RC-5, RS-9, holding; RO-1, RO-2
    and Tasks 60 and 61's reads flat by day in the soak). Nothing new:
    two walkers in `I:\tmp\41i` (labs stopped) saw only what
    was decided or known. **Not walked again**: RT-18 on a bill whose
    receipt never printed (the drawer alone; Task 65a's tests hold it), a
    Z-report stored before Task 66 (none in a lab of this build), a credit
    note against a bill of the same day, and two separate lines taken off
    before a send (the till merged the two Cold Brews into one line).
    **Still open after the audit, each the owner's to bring forward:**
    - **Three P2s outside the three groups "Done when" names**: RG-1 (a
      new party at a table whose bill was left open on an earlier day
      joins it and is shown it; 41f's; brought forward as Task 70 on
      2026-12-01 and mended by it), RO-4 (the live stream reads
      every payment to a paired till or office with nobody signed in;
      41g's; brought forward by the owner on 2026-12-01 as Task 68 and
      mended by it, below) and RB-11 (the Z-report's tax amounts cut at
      a phone's width; 41g's; brought forward as Task 71 on 2026-12-01
      and mended by it, above).
    - **Eighty-five P3s**, each in its part's entry above.
    - **Walks no part could make on this PC**: a Tally import of the
      ledger entries file, S3 against a server (rclone's on loopback waits
      on the owner's word, 41c1), the installer and the service, a real
      printer, drawer and card machine, a power cut, anything over the
      internet, online payment, a screen reader (41h's entry says why
      each); the "Still not walked" lists in the audit, by part.
    - **Not the audit's**: 35c (a blank tip line on the bill before
      payment) waits on the owner's word (ADR-625, 8); the accountant's
      questions in `STATE.md`; the `v1.0.0` bar of ADR-380, a month's
      selling at a venue with its Z-reports and invoices agreed.
  - **From Task 68, after the close: RO-4 mended (ADR-725, 2026-12-01).**
    A till or back office hears no order event, live or replayed, without
    a live staff session on it, named on the open socket (the hello's
    `staff_token`, a `session` message) and asked for again before every
    batch; a session that ends hears nothing more and the till locks.
    Walked on `I:\tmp\68\lab` (stopped): 41g's probe again, and the till,
    the tablet by touch and the back office each locked, sold to and
    signed in again on their own sockets, and a session run out on the
    venue's clock. **Found, brought forward and mended:**
    - **RO-11 (P2), mended by Task 69 (ADR-726, 2026-12-01): a kitchen
      display's token replayed the venue's history by an old position.**
      A kitchen display is now given only the events its screens read,
      a dish without its money, no order status, and no replay further
      back than 500 positions (see "From Task 69"). It was kept from `from_start`, not from
      `last_event_id`: 1 with the venue topic brought 651 events and 59
      payments on the lab, with their tips and who took them, and a
      kitchen display asks for no PIN at all. The same harm as RO-4 by
      the one kind of device ADR-725 leaves hearing alone. The cure
      changes what a kitchen is given (only its tickets' events, or no
      replay past a short gap), so the expo's board and a display
      reconnecting after a drop want walking with it. Found by Task 68's
      review, seen on the lab.
    **Not walked**: the tablet app in its emulator (no AVD left from 41h;
    a new one is 6.3 GB and wanted more memory than was free), so the
    tablet was walked as its page at 1024x768 by touch; a person let go
    while signed in (the same check as an expiry, which was walked); two
    tills signed in as each other in a race (a test holds the rule).
    **Seen, not traced, not this task's (P3)**: the browser logs the
    lock's `DELETE /api/v1/sessions/current` as `net::ERR_ABORTED` on
    the till, the tablet and the office, though the server answered it
    204 and ended the session.
  - **From Task 69, after the close: RO-11 mended (ADR-726, 2026-12-01).**
    A kitchen display or expo is given the events its screens read and
    none of the bill's (`internal/hub/kitchen.go`), a dish without its
    price, tax or packing, no order status, and a reconnect's gap of at
    most 500 positions; further back, or ahead of the stream, it starts
    from now and its boards read themselves again. Walked on `I:\tmp\69`
    (stopped): the reviewer's probe hearing no history and none of a
    sale's money; the Kitchen, the Bar and an expo through a rush to a
    bill paid and closed, each moving as before; the Kitchen's network
    cut and back, replayed its gap from its own place. **Seen as before,
    by design (ADR-589):** a station's display shows a table joined or
    parted, or a party's new size, at its next board read (within 20 s);
    the expo at once. **Not walked**: the tablet app in its emulator (a
    kitchen display is a browser, and nothing on the client changed);
    the soak (its device on the stream is a signed-in till).
- **staticcheck** (Phase 20 Task 58, ADR-704; the Makefile). EO-13 is
  mended: clean, and `make check` runs it. **Left**: it checks the
  system it runs on, so CI checks the Linux files and a Windows machine
  the Windows ones; the Mac's two files were checked once by hand, on
  2026-11-29, clean, and are not checked by `make check`; the tablet
  app's own file (`tabletapp`) compiles only with an app built beside it,
  and has not been checked.
- **What the server says to anyone** (Phase 20 Task 57, ADR-703;
  `running.md`, "Checking that it works"). EO-21 is mended: health says
  `status` and its checks to anyone, and on the venue's network its venue
  and since when; which build this is is a paired device's to read
  (`GET /api/v1/version`), and `mez version`'s. Every API answer says
  `no-store` but the menu, its photos and the tablet app, which say how
  they may be kept. A path is logged cut to 512 bytes. Walked in
  `D:\tmp\lab-57`: health, the version route with and without a device,
  the headers, a 100 KB path in the log, the till's foot, Settings, and a
  newer release (routed in, there being no relay). **Left**: the tablet
  app's own route (`/api/v1/app`) tells its version, which is mez's, to
  the venue's network, as ADR-421 decided for a tablet that has never
  paired; a page left open across an upgrade says "mez" without its
  version until it is loaded again; behind a venue's own HTTPS proxy every
  request arrives as the network's, so what health tells the network goes
  to the internet (`deploy.md` says what such a proxy may refuse); the
  relay's own log, and the tunnel's report of a panic, write a path uncut
  (the relay's held to its 32 KB of headers). **Not seen:** health through a real
  relay (the tests only: the network's listener drops a claim to have
  come that way).
- **Health's disk and printer** (Phase 20 Task 56, ADR-702; `running.md`,
  "Checking that it works"). EO-11 is mended: `checks.disk` is the room on
  the disk under the data folder, read every 15 seconds aside from the
  database's probe, and `checks.printer` the print queue's last word of
  each printer since mez started. Walked on the real binary in
  `D:\tmp\lab-56`: the printer unknown, ok on a test page, failing with
  its stand-in off, ok once back on and the page printed, unknown once
  the failing one was retired; the disk ok. **Not seen:** a disk short of
  room or that hangs (the tests only), and a Linux or Mac disk (vetted
  for them, not run). **Left**: after a restart the printer is unknown
  until something prints; "ok" is a printer that took its job, as a
  ticket's done is, so one out of paper is ok; a send out when its
  printer is retired can leave it failing for one backoff; no screen
  shows either check, which a watchdog or mez Cloud reads.
- **A second phone's first order** (Phase 20 Task 55, ADR-701; the
  guest's order, `guest-order.md`). EC-13 is mended: a phone that landed
  while the first phone's order waited holds a session from before the
  ticket, and its first order is taken as one with none, a request to
  join, at once, with no 401 and no second reading of the landing. The
  bill, its QR and the quote still refuse that session. **Not seen** in a
  browser: the guest app is unchanged, and its first answer is now the
  one its retry used to get (`make sim`'s S13 and the API's tests saw it).
  **Left**: the phone keeps that session until staff accept its order and
  hand it another; it reads nothing with it, and it ends with the ticket.
- **After a restore** (Phase 20 Task 42, ADR-688 to ADR-690; the back
  office's Needs attention and Tax and numbering). Bills and credit notes
  printed in the seconds the backup was behind are lost with the failure
  and are not in mez: they keep their own numbers, which no new sale is
  given, and they are the accountant's, from their paper copies, for the
  return; mez's reports and tax files do not hold them. **Left out:**
  entering them back into mez under their own numbers, after 1.0. The
  back office says from which number they may exist until someone reads
  it; the record stays after, and the Z-report of the shift says it.
  Walked in a lab on 2026-11-27 with a real `mez restore` from a folder
  backup two bills behind, at 1920 wide (the notice, the card's refusal,
  the Z-report on screen, on paper and corrected). **Not seen:** a restore
  through mez Cloud (its tests only); a backup across 31 March; the
  notice at a phone's width.
- **"A newer mez is out"** (Phase 20 Task 39, ADR-659; the back office's
  Needs attention and Settings). Walked in a lab on 2026-11-26 as the
  owner at 1366, 1024 and 390 wide, health answered with a `newer` in its
  real shape (`page.route`), since the lab has no relay; the server's
  half is held by Go tests from a real relay to the API. **Not seen:** a
  real mez Cloud naming a release, which is `mez-cloud`'s and not built,
  so nothing shows at a venue yet; a venue hearing it within the hour on
  a live line. **Left:** the row stands until the venue runs the
  release; a dev build is named whole by git describe.
- **The venue's UPI code on the till and the waiter's bill** (Phase 20
  Task 38, ADR-656 to ADR-658; `terminal-tender.md`, "Waiting, with the
  venue's UPI code"; `waiter-bill.md`, the amount's card). Walked in a lab
  on 2026-11-26: the till at 1366x768, 1024x768, 1280x800, 1920x1080 and
  upright at 800x1280, at three text sizes and on night; the tablet at
  1024x768 by touch, and its sheet at 768x1024, 800x1280 and 1280x800. A
  decoder read the sums back off screenshots of both. **Not seen by eye:**
  a phone's camera reading the code off a real till's glass at a counter's
  distance, or off a tablet held out at a table; a real payment made from
  it, so whether a guest's app takes the venue's address with a sum filled
  in (the paper bill's question since Phase 19 Task 15c); a cashier's own
  reading of "The till is not told"; on the tablet, the sheet's "Drawing
  the code" and its refusals, which are the till's and were seen there.
  **Left:** the till keeps what it read of the venue, so an address given
  mid-shift shows a code on a till only once it is reloaded; no display
  for the guest's side of the counter; on the waiter's bill a tip over
  the venue's limit gets no code, since the approval there is asked with
  the payment and not before.
- **A screen holding an order that joined another bill** (Phase 20 Task
  37f3, ADR-654; `terminal-floor.md`, "A screen that holds the order that
  went"). Walked twice in a lab on 2026-11-26, the till at 1366 with the
  order in front while the waiter's tablet joined it: the till turned to
  the bill ("Table P1 + P2 + P3", #0008) with the toast "Order #0009 is on
  bill #0008 now. This is that bill."; on Bills the order that went listed
  "2 × Idli Sambar", "Masala Chai" with no totals; the question read "Join
  P2 + P3's order to P1's bill?". **Not seen by eye:** dishes rung up and
  refused carried to the bill, and the toast's words for them: it needs a
  till cut off from the server while it rings up, which the lab's walk did
  not make. Their rule and words are tested. **Left:** the pay screen on
  the order that went is brought to the bill's order screen, not to its
  pay screen; where the bill it turns to is itself closed by then, the
  toast has said "This is that bill" and the till then starts a new
  order; the toast names orders by number, not tables by name.
- **Joining a table with guests, on the till's floor** (Phase 20 Task 37f1,
  ADR-652; `terminal-floor.md`, "Joining a table with guests"). Walked in a
  lab on 2026-11-26 at 1366 (the banner, the question with a bill printed,
  the join, the panel as "Table T4 + T7", a table put aside and one part
  paid each refused in words, a third table joined on the rebuilt sheet)
  and the banner at 1024. **Not seen by eye:**
  the sheet where the order cannot be read (Try again) and a refusal that
  shuts the button. The question at 1024 was seen in 37f2's walk, as a
  sheet from the foot of the screen.
- **Joining a table with guests, from the waiter's table** (Phase 20 Task
  37f2, ADR-653; `waiter-table.md`, Move and Join). Walked on the lab's
  tablet on 2026-11-26 at 1024, by touch events: the Join tiles (parties
  raised, tables joined elsewhere sunk, free ones green), a table put aside
  refused in words with the sheet open, the question, the join, the title
  then "Table T1 + T2". Not on a tablet in a hand. **Not seen by eye**,
  changed after that walk for the review: the modal staying open when free
  tables are picked and a question is agreed to; the tiles read again when
  an order is gone; a party's tile in Move, which is sunk again there.
  **Left:** a tile that cannot be taken says how it stands ("Ordered") and
  not why ("joined to T9", "two orders"), where the till's floor says both.
- **A ticket that came with another table's order, in the kitchen**
  (Phase 20 Task 37e, ADR-651; `kitchen-display.md`, CHANGED). Seen in
  37f1's lab on 2026-11-26: both cards under "T4 + T7 · #0001 · 5 guests"
  with the time each was really sent, each CHANGED, and on paper one
  CHANGED slip ("ORDER NOTE: nut allergy") and one MOVED slip ("FROM T7 TO
  T4 + T7", under #0001, by who joined them). The board's words were read
  off the page, not looked at as a picture. **Left:** the carried card is
  marked ADD-ON, being the bill's second send to that station; the board
  chimes for it as for a new ticket, where a move knocks as a change; the
  kitchen's paper ticket for those dishes carries the old order's number,
  and the slip the bill's (ADR-644, Cost).
- **A joined order on the orders screen** (Phase 20 Task 37d2b, ADR-650;
  `bills/orders-logic.ts`, `OrdersScreen.tsx`, `OrderPanel.tsx`). Seen in
  37f1's lab on 2026-11-26 at 1366: the "Joined" chip, "Joined to #0001"
  in the row, and the panel's "Its dishes are on #0001 now." and "On
  #0001" beside Payment; since 37f3, what went listed under it and no
  totals. **Left:** a joined order has no tab of its own and is under All.
- **Guests counted again** (Phase 20 Task 37b, ADR-644 to ADR-646;
  `terminal-floor.md`, Guests; `waiter-table.md`). **Left:** a bill paid in
  full and kept at its table takes no count (the Z-report read its guests
  with the invoice); the order screen and the pay screen show the count and
  do not change it; the kitchen's board shows the old count until its next
  read, and no ticket is flagged; the till's row says "Change guests" and
  the waiter's button "Guests"; the sheet's stepper stops at 99, the server
  at 9,999; the sheet opens with the cursor on Close, three Tabs from the
  stepper, as every sheet does; it cannot be closed while its Save is on
  its way. **Not seen:** the sheet on a tablet in a hand (tapped by touch
  events in a lab at 1024x768); a joined party's title; a table with two
  orders (the sheet counts the order picked, the tile sums both); the
  sheet at 1920. `make sim` counts a table again on Monday since 37g
  (S25), and its Z-report's guests agree.

- **Two tests that fail now and then** (seen 2026-11-25, Task 35b2a, one
  full `make check`; each passes alone, and neither was that task's).
  `TestResetPINListsWhoThereIs` (`cmd/mez`): it checks the list prints
  nothing like a PIN, and a staff id drawn at random held four digits in
  a row ("stf_C7921X5N"). The backup's `TestStatus`, "a destination that
  goes away while nothing is being sold": failing where ok was wanted,
  after 11 seconds; three runs alone passed in one. No task.
- **A buyer on a bill** (ADR-633 to ADR-637, Phase 20 Task 36, in
  parts; 2026-11-25). Built so far: the fold, the server, the paper and
  the screens that show a bill, and since 36d1 (ADR-638) the till's
  "Bill to" sheet, from the order's "..." and the pay screen's summary,
  and since 36d2 (ADR-639) from the waiter's bill and a table's own
  screen, and since 36e1 (ADR-640) the tax register and the sales file
  say who each invoice and credit note was to. Since 36e2 (ADR-641)
  `make sim` rings a bill to a registered buyer on Monday, credits part
  of it and reads its three papers and both files, and the back
  office's tax card and `deploy.md` say that mez issues no e-invoices.
  **Only words stop a business under e-invoicing typing a buyer's
  GSTIN** (no switch, ADR-633, 10), and the words name a limit, 5 crore
  rupees, that was read from secondary sources in November 2026 and
  will date. **The till remembers a registered buyer since 36f1** (ADR-642,
  the owner's word, 2026-11-25): the table, the write with the invoice
  and the two routes, tested and in `make sim`. Since 36f2 (ADR-643) "Bill to" offers them as
  a name or a number is typed, and whoever keeps the venue's settings
  forgets one from the list. A cashier who may ring a bill can find any
  buyer whose name or number they can guess the start of. A forgotten
  buyer is offered again after the next invoice to that number. A shift's files are headed by
  the venue's profile as it is at the close: a GSTIN on a ticket opened
  under GST and invoiced after the venue moved to VAT is under "Buyer
  VAT No.", and after a move to no tax under "Buyer registration", a
  column only that shift's files have. A US register, kept by authority,
  names no buyer; the sales file does. On the waiter's bill a name past two lines is cut there (whole
  in the sheet). **The sheet was typed in with a PC's keyboard in a
  lab (on the waiter's tablet too, tapped by touch events), never on a
  tablet's own**: there its boxes raise the device's
  keyboard over the lower part of the screen, as the note's box does,
  and whether Save stays in reach under it is unseen. A wrong number is
  refused only after Save (nothing is checked on the screen), and every
  paid bill's summary carries Add buyer details, which there can only
  say why not. The till's invoice, the Orders
  screen's panel and the guest's e-bill show who a bill is to (36c2,
  walked in a lab at 1366, 1024 and a 390 phone, not on a real tablet
  or phone); **the back office shows no single order, so it shows no
  buyer** (ADR-637, 2), and **a credit note's buyer is on its paper and
  in the API and on no screen**. **Not seen on a real printer**: the
  receipt, the bill before payment, the credit note and the duplicate
  are read back from the bytes queued for it, at 32, 42 and 48 columns.
  **A buyer's name in a script the receipt printer has no letters for**
  (Devanagari, Kannada, any but Latin) prints as "?" marks after
  "Billed to", as a dish's name does, and so does a Latin letter beyond
  western Europe's accents (the "Ş" of Şahin, the "ễ" of Nguyễn); the
  GSTIN under it prints whole and the screens will show the name as
  typed. No task: it is `escpos.Printable`'s, for every name on paper. An order left open since
  before 2026-11-02 has no `buyer_registration_label`, so a till's
  sheet would ask it for no number (ADR-635, Cost), and the Orders
  panel shows a number it was given over the API with no word before
  it, where its invoice and e-bill say "GSTIN" (ADR-637, Cost). The accountant has
  yet to confirm ADR-633, 12's eight questions.
- **The accountant's files carry no tips** (BO-58, P2; ADR-626, 4; found
  2026-11-25 by the research for Task 35, not walked). A card or UPI tip
  reaches the venue's bank with the bill, and the Tally voucher debits
  Card for the bill alone: the bank shows 550 where the file says 500,
  and nothing in the file says the 50 is held for staff. The Z-report
  counts tips apart; the sales file and the Tally file do not carry
  them. Proposed, for the accountant with ADR-625, 7 (f): a "Tips held
  for staff" ledger credited for card and UPI tips, and a Tips column
  last in the sales file. No task yet.
- **The cash handed over and the change on the receipt** (ADR-624, Phase
  20 Task 34; 2026-11-25). Seen in a lab at 1366 (₹500 keyed for ₹273.00:
  the foot, the request, the slip, the panel and the receipt printer's
  paper) and on `make sim`'s paper; the waiter's bill sends the same, by
  the same tested sum, and was not walked; not on a real printer. Left
  out: the e-bill does not show the notes (the ADR's Rejected). A screen
  open across the upgrade sends none until it is loaded again.
  **Broken, waiting:** TILL-54 (P3) adding a line or paying on the till
  aborts reads of the order list, the order and the print queue
  (`failed GET /api/v1/orders net::ERR_ABORTED` and the like in the
  browser's log): the command's answer and the stream's notice each
  invalidate `openTicketsKey` (`use-ticket.ts`, lines 200 and 251), and
  one read cancels the other; the order's own read and the print queue's
  abort alike, not traced. Nothing on screen shows it, and it was there
  before Task 34 (it shows on adding lines). BO-57's pattern; ADR-620's
  `cancelRefetch: false` is the likely cure for both.

- **Egg, a fourth mark** (ADR-623, Phase 20 Task 33; 2026-11-25). Seen
  in a lab at 1366 and 1024 (the till's tiles, Veg only, Diet with Egg),
  on a phone at 390 (the menu, the Veg chip, the dish's sheet) and in the
  back office at 1920 (the form, a save reaching the till); not on a real
  tablet or phone. What it leaves is under the audit's "Left out, and asked for".
  **Broken, waiting:** BO-57 (P3) saving a menu item aborts a read of the
  editor (`failed GET /api/v1/menu/editor net::ERR_ABORTED` in the
  browser's log; seen on a veg save as on an egg one): the save's read and
  the stream's notice each invalidate `menuEditorKey`
  (`use-menu-editor.ts`), and one cancels the other; nothing on screen
  shows it. ADR-620 cured the same in the stock page with `cancelRefetch:
  false`.

- **The end-to-end audit of 2026-11-16** (ADR-537,
  `docs/e2e-audit-2026-11-16.md`; fixes are Phase 20). **Broken, not
  mended**, each with its evidence and cause in the audit under its ID:
  - **Tax documents.** EC-1 (P1) is mended: a part credit on a bill
    rounded in cash (Phase 20 Task 2a, ADR-544), and the whole of one, its
    round-off booked back on the credit note (Task 2b, ADR-695, the
    accountant's word to confirm; the entry further down). EC-2 (P1), an amount credit note's CGST
    not its SGST, is mended (Task 3, ADR-545); a line a note before it
    credited unevenly stays a paisa out until the note that finishes it.
    EC-16 (P3), "Taxable value" on an invoice including an exempt line's
    value, is mended on the recommended option, the accountant's word to
    confirm (Task 7b, ADR-696): the exempt lines' value is "Exempt value",
    a line of its own above the taxable value, on the paper, the bill
    printed before payment, the till's preview, the e-bill and the credit
    note; a nil-rated line (0%, not exempt) stays in the taxable value. The
    title and the register's exempt column are as they were, the
    accountant's to answer (ADR-551, 4 (b) and (c)). **Left (P3):** the
    till's order rail and the guest's bill before payment say "Taxable
    value" only where a line's price holds its tax (an MRP line), and there
    it still holds an exempt line's value, unlike the paper. EC-14 (P3), staff by number in
    the day's sales and a tax register out of number order, is mended
    (Task 7a, ADR-551).
  - **The menu.** EC-3 (P1), a choice priced below zero that could not be
    sold, is mended (Task 4a, ADR-546): it sells, and a line it would take
    below zero is refused with words on both sheets. EB-5 (P2), a choice
    that takes a dish below nothing saved by the back office, is mended
    (Task 4b, ADR-547); a dish saved that way before stays on the menu,
    unsellable with the sheet's reason, until its choice or price is
    changed.
  - **The data.** EO-1 (P1), an older binary starting on a newer
    database, is mended for every release from Task 8 on (ADR-552): it
    refuses, naming the release to run. v0.2.0-beta.4 and older do not
    check, serve on a newer database and misread an order with a choice
    below zero or a cash rule; `deploy.md` and `running.md` say never to
    run one on data a newer mez has opened.
    EO-2 (P1), no copy before a migration, is mended (Task 9, ADR-553
    and ADR-554): a copy before every upgrade, and `mez go-back`. Going
    back leaves the invoice numbers issued since to be issued again from
    the copy, said and not mended (ADR-342, Task 42). EO-4 (P1), 13
    reachable advisories at go1.26.8 and x/net v0.55.0, is mended (Task 10,
    ADR-555): go1.26.11 and x/net v0.62.0 (go1.26.12 and v0.64.0 since
    2026-12-21), `make vuln` clean, run by CI
    every push and week and before a release. EO-5, two servers on one data
    directory, is mended (Task 11, ADR-556): one holds it, a second is
    refused naming the first, and `running.md`'s advice for a port in use
    no longer leads there. EO-10, the last commits lost to a power cut, is
    mended on paper (Task 13, ADR-562): `synchronous=FULL` on the write
    connection, measured (about 1 ms a commit on an SSD, 55 on a hard
    disk); no power has been pulled under it, and a disk that answers a
    flush before its data is down is not mez's to mend. EO-9, range
    reports slowing with history, is mended (Task 14, ADR-563 to
    ADR-567): each day is summed and stored behind the close, and a range
    reads its stored days plus the rest live; a year at the soak's size
    reads in 1.1 s on the developer's PC (13.5 s before). Until the first
    close after an upgrade, the reports are read live, as before.
  - **The shift and the Z-report.** EC-4 and EC-5 are mended (Task 17,
    ADR-571): a sale after the drawer count is refused as `drawer_counted`
    in the closing screen's words, and a counter sale paid again after a
    payment void closes by that payment. EC-19 (P3, found in Task 17's
    review, ADR-571): on a venue that rounds cash, a bill with cash on it
    off the step (₹10.20 of ₹43.29) is refused whole when the rest is paid
    in cash at the cash due shown (₹33.00: "balance due is not zero: 9
    outstanding"), the till's figure being the balance's rounding and not
    the bill's; the exact balance goes through, and cash kept in whole
    notes (on the step) is not affected. No task yet. EC-6, cash rounding and money taken on
    open bills as one line, "Paid for other shifts", is mended on the
    report, the paper and the screen (Task 6a, ADR-549, with TBS-36) and
    in the day's sales file, which adds up to the report's payments
    (Task 6b, ADR-550). EC-7, cash on an
    exact 50 paise rounding to the even rupee, is mended (Task 5,
    ADR-548): half up unless the venue chooses. EC-9 is mended (Task 32d,
    ADR-621): a cash-out over what the drawer should hold asks twice,
    naming no figure; until Task 45 the till has no screen that asks it.
    **Left:** a refusal is a line in the server's log (ADR-622), not on
    the audit trail, so a run of them is seen only by whoever reads it.
  - **The till.** ET-1 and ET-8 are mended (Task 16, ADR-570): an
    approval is checked at Approve, before a card is keyed with its tip,
    and the sheet lists only those who may give it, nobody chosen, its
    pad in sight at 1366x768 (with TBS-21 and TILL-26). ET-2, 200 keyed for a 200 rupee note being 2.00, and
    ET-9, Enter not completing, are mended (Task 15, ADR-568, ADR-569):
    money is keyed as it is said, the point for paise, on the pay screen,
    the waiter's bill, the refund, the discount and the drawer's total;
    so are ET-20 and TILL-25, the percentage keyed from the right and an
    approval that did not say it (10 is 10%, and the button reads "Apply
    10% discount"). ET-3 and ET-4 are mended (Task 18a, ADR-572): with no
    shift open Bills and Tables are read, and when the shift opens a
    waiter's tablet goes to its tables. ET-11 is mended (Task 18b,
    ADR-573): after a lock the person who left the order in front has it
    back, and anyone else starts blank and is told whose was left, with
    Open it. ET-24 (P2, found walking 18b): a dish keyed while the server
    cannot be reached waits on the rail ("Not sent: the server can't be
    reached"), and Lock drops it without a word: the outbox is the till's
    memory alone, and Lock asks nothing while a line is on its way. No task
    yet. ET-5 and ET-6 are mended (Task 19a, ADR-574): the same dish tapped
    again raises its unsent line, and the rail follows the line just rung;
    ET-7 and ET-10 are mended (Task 19b, ADR-575): a line taken off before
    the kitchen had it folds to one row with Undo, and a tile shows its
    choices behind a hold. ET-12 is mended (Task 20a, ADR-576): the
    waiter's pay button holds at the foot in a split; so is ET-16's
    rounding, said before payment in cash. The words of ET-14 to ET-16
    are mended (Task 20b, ADR-577): Remove fits, the toasts clear the
    search, an open order shows its balance and its day, Join is one word,
    and a course fired says so. ET-15 is mended (Task 53, ADR-699): the
    audit's "OPTIONAL · ANY" was over "Swap the side" while the till left
    out its "No fries" (EC-3, mended by Task 3), and a single choice now
    says "Optional" alone; the Join sheet was mended by 20b; and a dish the
    boards have let go after their 30 minutes reads Served on the till's
    table, its order screen and the waiter's, from the server's mark on its
    ticket. Left from those lines: a takeaway's dessert held back from
    Send. **Left by 53:** a screen left open says what it read: in a venue
    where nothing happens at any table, a dish let go keeps its word until
    something does or the table is opened again, as the waiter's pass card
    did before; the order screen's rail follows its own order's events
    alone.
  - **The floor.** EC-10 is mended (Task 21a, ADR-578): an order at a
    table where a party sits is refused as `table_taken` unless asked for
    as `another_party`, and at a joined table either way; the till's floor
    and the waiter's sheet say so when another till seated it first.
    **Left out**: no screen seats a second party at a table on purpose
    (the API's `another_party` alone); the waiter's sheet stays open on
    the refusal. EC-11 is mended (Task 21b, ADR-579): accepting a
    request that opens a table asks "How many are sitting down?", and the
    ticket opens with that count. **Left**: a round paid first at an empty
    table opens it with no count, nobody being there to ask, and no event
    changes covers after an order opens. EC-18 is mended (Task 54,
    ADR-700): the live floor, and the list of open orders, are each one
    read, so a bill closing as a table is cleared no longer answers the
    clear with an error naming another table. **Left**: other answers that
    read several rows apart were not changed; the kitchen board's courses
    coming read so, and a bill read closed there drops off, as it would
    read after its close.
  - **The kitchen, the guest, the back office.** EK-1 is mended (Task
    22, ADR-580): where the venue has no expo station, a station's pass has
    Served beside Recall, and the pass lists the oldest first. **Left**: a
    venue with an expo station and no screen on it has Recall alone; no
    key serves on a station's own pass. EK-6 in part (Task 25d1, ADR-592):
    the expo's board takes a station's keys (1 to 9, the arrows, Enter
    serves, Backspace the last Served's Undo while offered, Escape) and
    its cards say a later course (DESSERT) or ADD-ON beside the station;
    walked by key at 1366 and 1024. EK-6 is mended (Task 25d2, ADR-593):
    the expo's foot opens Done today, the orders served today, each
    Served's time, stations and dishes, and what is still on the board.
    **Left**: past a hundred orders a day it keeps those whose food went
    on the pass last; a ticket that left the pass unserved is in its
    station's drawer alone. Done today closed after a tap gives the focus
    to the page, so a bump bar's Enter is the board's, and a station's
    reads the day afresh when opened again (Task 25f4, ADR-598). EK-8 is mended (Task 25e, ADR-594): a
    ticket new to a station's board lands, a mustard frame that fades in
    3 s, where motion is reduced too, once; an empty board says no shift
    is open, or that the day is being closed. **Left**: one that lands
    on a page out of view lands unseen (the pager says "1 new"); the
    empty board's words lag a shift opened or counted by up to 20 s (no
    stream event says so); the expo's new orders do not land. EK-9 in
    part (Task 25f1, ADR-595): the pick is the card's edge in the ink and
    a ring inside it, clear of its name and timer; the key caps are solid
    at 20px; 0 picks the tenth. Task 25f2 (ADR-596): a waiting chip keeps
    its stage, a table's card says its number, the chips 17px at 1920,
    the foot 17px, the pass's dish line 20px, the strip with no scrollbar
    (1024 holds two a column with plates on the pass). **Left**: the
    chips stay 15px at 1366 and 1024 (no width); a keyed card's stage
    gives way to its cap at 1366; a long source is cut short. Task 25f3
    (ADR-597): a ticket recalled is made again, its dishes to make; a
    Ready's Undo keeps them. **Left**: a ticket bumped by mistake and
    recalled after its Undo has gone loses its dishes' marks, to tap
    again. EK-9 is mended (Task 25f4, ADR-598): Task 25 is done. EK-3 is mended (Task 24a, ADR-584; Task
    24b1, ADR-585; Task 24b2, ADR-586): from a rush's third page Back
    steps one page; the card's chrome is trimmed (its button the
    kitchen's 48px tap), so a three-line ticket with two choices is 289px
    and two share a column at 1366 (318 with a name on two lines) and at
    1024, where Coming next folds to a count in the head while the board
    pages. **Left**: on a PC (not a tablet) the pass strip's classic
    scrollbar takes 15px while the pass holds tickets, so at 1024 there two
    such tickets do not share a column (582 of 590). EK-4 is mended (Task
    24c, ADR-587): a move's Undo is on its ticket, where it went, for five
    seconds: on the pass in Recall's place after Ready, beside the card's
    Start after a recall; the toast only for Served and for a recall to a
    page not in view. EK-2 is mended (Task 23a, ADR-581): an
    allergy is a box of solid red on the board's cards and the expo's,
    and is kept on the pass, its strip and Done today. ET-13 is mended
    (Task 23b, ADR-582): on the till's dialog, the rail's line and Send's
    list an allergy is a red chip in capitals and a removal red with a stop
    sign. **Left**: the till's other places that print a line's choices (a
    past bill in Bills, the floor's table, the waiter's table list, Pay's
    summary, the invoice preview, a split's parts) show them as quiet text
    still, the waiter's list the likeliest to be read aloud; the dialog's
    Add to order always makes a new line (ADR-574). EG-5's allergy is
    mended (Task 23c, ADR-583): the guest's dish sheet marks an allergy
    with the warning glyph in red, and the cart's line puts it in a red
    chip under the choices. **Left**: once placed, the guest's order, bill
    and receipt show it among the choices' grey words, the server sending
    them names alone; the rest of EG-5 (a cart line's choices cannot be
    changed, a line taken out has no undo, the words before the cafe
    opens) has no task yet.
    EG-1 and EG-3 are mended (Task 26, ADR-599): a guest's search looks
    at the whole menu, and where the bill adds tax the cart shows it and
    what will be owed, priced by the venue on the table's bill. **Left**:
    once placed, the order's screen still says the dishes "before tax"
    (the round's answer carries no tax), so a cart that said ₹294.00
    with tax is followed by ₹280.00 before tax; the menu's View cart bar
    is the dishes too; a phone not yet let onto the bill is priced as a
    bill of its own, so its cart can be a discount or a paisa off; the
    cart's tax is one row where the bill names CGST and SGST.
    EG-2 is mended (Task 27, ADR-600): a guest writes a note on a dish and
    one on the order, read by the till before it accepts and printed and
    shown with the ticket. **Left**: held to what the kitchen's printer
    prints, so a guest who writes in Hindi, or an emoji, is asked to use
    letters it has; a later round's note on the order prints CHANGED for
    the table's earlier tickets, served ones too, as a waiter's does
    (ADR-446); a dish's note in the cart cannot be changed but by taking
    the dish out and adding it again (as its choices, EG-5); an accepted
    request's notes stand in the order's history as the accepting member
    of staff's, as its lines do. EB-1: the
    browser's Back drops a
    draft (mended, Task 29a, ADR-604: Back asks; a jump of several pages
    back is not held, and Forward after a Save lands once on the same
    page). EB-3 (a long category name) and EB-8's cut HSN are mended there
    too; EB-8's dashboard words, search by shortcode or HSN and stacked
    toasts are not. EB-7 and EB-9 are mended (Task 29b, ADR-605): a new
    item's category, tax class and station are chosen where there is more
    than one, and the list says each item's station and class. **Left**:
    with every category, class or station retired, the select says "None
    set up yet" while the refusal still says to choose.
    EB-4 is mended (Task 29c, ADR-606 and ADR-607): a category, an item
    or an active person given a name another in use has is asked about
    and kept only at the owner's word. **Left**: Bring back of a retired
    category or item, or of a deactivated person, whose name another has
    taken since is not asked (Bring back carries no answer), nor is the
    menu import; the hint that appears as the name is typed is heard with
    the field, not announced as it appears.
    EB-10 is mended (Task 30a, ADR-608): a PIN of one digit repeated or
    a run is refused where a PIN is set, and said under the PIN as it is
    typed. **Left**: a PIN set before the rule is not judged again, and
    nothing tells the owner whose PIN is weak (a hash cannot say); 2580
    (a keypad's column), 1212 and a year such as 1990 are taken; two
    people may share one PIN (EB-18), by design since Task 49c (ADR-676):
    every sign-in and approval names the person first, so one can sign
    in as the other only by choosing the other's name, and refusing it
    would tell whoever sets a PIN that someone has it; the wizard's error
    sits above its hint, while the back office's error now takes the
    hint's place (Task 49c).
    EO-6 and EB-15 are mended (Task 30b, ADR-609): Staff shows the
    fifteen-minute lock with its minutes left and Unlock clears it, and
    `mez unlock` clears either lock and says which. **Left**: a lock that
    falls while Staff is open shows when the list is next fetched (it
    does not refetch on focus); whether it shows is judged by the
    browser's clock, as every "ago" on the back office is, so a laptop
    minutes fast hides a lock that holds (`mez unlock` still clears it);
    the till's own refusal says "locked for a few minutes", not how many.
    EO-8 is mended (Task 30c, ADR-610): Devices shows a device locked by
    twenty wrong PINs, with its minutes left, and Unlock clears it at the
    venue; `mez unlock -device` at the machine, and `mez unlock` alone
    lists what is locked. **Left**: any paired till can still lock a
    named person, the owner included, on every device by five wrong PINs
    (by design, ADR-260; Unlock and `mez unlock` clear it); the device's
    Unlock is not offered from away, by design, as a person's is not;
    whether it shows is judged by the browser's clock, as on Staff
    (Devices does read the list again on its own, so a new lock shows
    within its refresh).
    EB-2 is mended (Task 30d, ADR-611): the back office's lock screen
    lists only those whose role opens a section of it, and a cashier who
    follows the till's link in, signed in, is told the till is theirs.
    **Left**: sign-in is not refused there (each section's route checks
    its own permission, and the tile is not offered).
    EB-6 is mended (Task 30e, ADR-612): the dashboard says under its
    title whether a shift is open, who opened it and when, or that none
    is, and how the last one closed as its Z-report has it, with the way
    to that report. **Left**: nothing of yesterday's figures beside the
    close (the Z-report is a link away); the open shift's cash is never
    shown there, by design (the count is blind, ADR-095). The rest by ID
    in the audit.
  - **Setup.** ES-1 is mended (Task 28b, ADR-602): a new venue starts with
    its profile's usual class (GST 5%, VAT 20%, Sales tax, No tax), named
    on the wizard's taxes step and by `mez setup`. **Left**: a cafe that
    charges another rate sells at that one until its owner changes it; a
    venue made before has none, as before; under US sales tax the class
    card's and item editor's "at the venue's rates" not walked (tested),
    and the class form still asks a rate there, which is not charged; a
    US venue moved to GST or VAT would charge its Sales tax class at 0%,
    not exempt (the profile's warning does not say so; a venue in USD is
    unlikely to move, its currency being fixed).
    ES-2 is mended (Task 28c, ADR-603): a new GSTIN is held to its check
    digit in the wizard, `mez setup` and the tax card, and kept past it
    only by the owner's box. **Left**: a number kept so is not marked as
    kept; a VAT number's own check (mod 97) is not made. ES-5 is mended
    (Task 31a, ADR-613): `mez version`, `mez help`, every command and
    flag's default in `-h`, a mistyped flag or word said in two lines.
    **Left**: a command's own failure is still a log line, `time=...
    level=ERROR`, but for `mez setup`'s (31c) and the data directory's
    and "no database" (31d): `go-back`'s "no copy", `restore`'s "a venue
    there", a code that cannot be made; `mez --test-print -h` takes `-h` for the printer's
    address (`mez help test-print` is its help); a subcommand's string
    default is quoted, as Go prints it (`(default "terminal")`). ES-6 is
    mended (Task 31b, ADR-614): a Windows path in `config.toml` is read
    as typed, single quotes taken, a BOM or UTF-16 read, and a refusal
    said in one plain line with its line and what to write. **Left**: a
    network path in double quotes is refused, not read (single quotes
    are its way); `\u` escapes and the TAB of TOML's `\t` are not read
    (no setting holds one), so a file another TOML tool wrote with them
    reads differently; UTF-16 with no byte order mark is refused, not
    guessed. ES-7 is mended (Task 31c, ADR-615): `mez setup` judges every
    flag before it makes the data directory or the database, says a
    refusal in two lines (or one, for a venue there already) and prints
    nothing above its summary but a warning; `-demo-menu` in another
    currency is refused first, in words; the demo PINs are called drawn
    and printed once; `mez setup-link` prints the port the server serves
    on, as its lock says. **Left**: on a machine set up already, a flag
    missing is said before the venue being there; `pair`, `unlock`,
    `reset-pin` and `table-codes` still print two info lines above their
    answer; a server killed outright and started by hand on another port
    is named at its old one until it has bound; the summary's "Pairing
    code" runs one column past the others. ES-8 is mended (Task 31d,
    ADR-616): a drive not there, a file at the path or above it, a
    folder this account may not make or write in, a write-protected
    disk, a `mez.db` that is a folder or read-only, and a folder with no
    database, each said in one line by the server and every command
    that opens the venue, before anything is touched. **Left**: a
    `mez.db` that is not a database ("file is not a database (26)") and
    a full disk are still SQLite's words; a refused start now makes and
    removes a check file in the directory; the advice names `-data-dir`
    and `config.toml`, not where this directory was set. ES-3 and ES-4
    are mended (Task 31e, ADR-617): the test page from a browser says
    the drawer is left shut and when it opens, `mez --test-print` keeps
    "add -drawer", and its barcode is `INV/26-27/000001`; every screen
    and the command line write a time on the twelve-hour clock in the
    venue's zone, and paper keeps the 24-hour one, the till's invoice
    slip with it. **Left**: whether a 58mm printer prints a 16-character
    barcode at two dots a module (422 dots on a 384-dot line) was not
    seen on paper, for the test page or a receipt; the till's Time
    column wraps "16 Nov, 8:05 AM" at 1366, as it wrapped before.
  - **Left out, and asked for** (the audit's "gaps"): the venue's address
    and phone as fields (on the Venue card and every document since Task
    28a, ADR-601; the wizard and `mez setup` ask for them since 28b,
    ADR-602. **Left**: an invoice issued
    before they were saved prints none, even reprinted; a venue that typed
    its address into the receipt's header lines prints it twice until it
    takes it out, as the sim venue does; one phone number; an address in
    Hindi is asked for in letters the printer has; not walked on a real
    printer or on an iPad, whose Safari does not grow the address box);
    stock that warns or sells out at zero (EC-8: the server knows since
    Task 32a, ADR-618, every dish and choice on the till's menu naming the
    stock of its recipe that has none left, and one the owner sets to sell
    out refused at the ring and shown sold out on the guest's phone; the
    till says it since Task 32b, ADR-619, "None left: Bread slices" under a
    dish's name and on a choice, and a dish or a choice sold out by its
    stock hatched as one sold out by hand, on the guest's sheet struck;
    the owner sets it in the stock item's form since Task 32c, ADR-620,
    told what it does, and the stock page names what each ingredient
    with none left holds up and whether it still sells. **Left:** a venue
    that never received stock sees every dish with a recipe named as run
    out, which is what its ledger says); an
    egg mark (since Task 33, ADR-623; **left**, a venue's dishes keep the
    mark they had, an egg cake marked veg or non-veg, until the owner sets
    it; a screen left open across the upgrade draws an egg dish as the old
    release did, a green dot, until it is loaded again, since no screen
    loads itself again on a new release: `deploy.md`'s Upgrading says to);
    cash handed over and change on the receipt (since Task 34,
    ADR-624); a service charge (**never in India**, ADR-625, 1: none may
    be added by default; the tip is the voluntary one) and a packing
    charge (since Task 35b, ADR-627 to ADR-632: a takeaway price, set by
    the dish in its form or the menu's sheet, on the till, the receipt,
    an order to collect, the Z-report and the sales file. **Left**: an
    order to collect was not walked on a phone, a lab having no payment
    gateway; a choice that takes off more than the dish and less than
    the dish with its packing is offered by the sheet to collect and
    refused by the server; the order's history lists a takeaway's line
    at the dish's unit price, the rail and the bill at the charge; the
    till's sheet for a line being changed was not walked with packing;
    the import's preview does not show a row's packing; Change prices
    does not change one; the demo menu has none, ADR-632, 8; the
    close-of-day summary sent to mez Cloud does not carry it; the
    accountant has yet to confirm it, ADR-626, 5); a buyer's GSTIN (since Task 36, ADR-633 to ADR-643; **left**, the
    accountant's eight questions, ADR-633, 12, and ADR-641, 6); a guest's note (since Task 27,
    ADR-600); joining two occupied
    tables; a word when a new version is out.
  - **Not tested by the audit**: the Android app, the installer and the
    service, Docker and Linux, anything over the internet, online payment,
    a real printer, drawer or card machine, a power cut, a screen reader,
    the mirror. **Since 41h** (ADR-723) the Android app, Linux (in WSL) and
    the mirror are walked; the rest is written with its reason under the
    second audit's 41h. **Not walked by either round**: the audit's "Still not
    walked after both rounds".
  - **From the second round.** EO-14 (P1): after a restore the invoice
    numbers of the sales lost since the last send are issued again
    (ADR-342, decided and not built). EO-15 to EO-18: a restored venue is
    not backing up; a restore prints again what had printed; one damaged
    file fails a restore; a failing backup shows on one screen and health
    says ok. EO-20: twenty wrong table codes shut one address out. ET-18:
    Close the day has no last question. ET-19: no till screen for cash in
    or out. ET-21: the "says paid" pill outlives its bill. EG-6: two tabs place
    one cart twice. EG-7: a paid guest reads "Nothing is on this table's
    bill yet". EB-12 to EB-19 are mended (Tasks 30b, 48 and 49, ADR-609,
    ADR-670 to ADR-679), what each leaves in its ADR: a corrected Z-report
    marked and issued from the screen; the 04:00 rule said where a day
    crosses it; a range over a year refused in words; the timed PIN lock
    shown and cleared; the accountant's files (a Row value, a month's
    register, Ledger entries; **left**, a Tally XML file waits for a real
    TallyPrime); stock below zero, one count, a list to reorder, a cost on
    Receive; People, Settings, Devices, Printers and the reports' words
    (**left** of EB-18, the weak PINs the rule does not catch and the
    owner not told whose PIN is weak, as EB-10's note above says).
    **Left out**: table codes
    printed without mez Cloud; a price that includes tax by item.
    **Withdrawn or eased by it**: EG-4 and EB-11 are not faults (EG-4
    walked by Task 26: a phone loaded while closed asked again 30 s later
    and offered Add, no reload); EC-4 and
    EC-5 were the API's only (P3), the till handling both; both mended by
    ADR-571.
  - **The audit's P3s no task had** became Tasks 51 to 58 (2026-11-28).
    EC-12 is mended (Task 51, ADR-697): an order's or the print queue's
    refusal answers what was wrong as a sentence ("Tender is in "USD", the
    order is in "INR"."), never the chain of where it happened, which goes
    to the log at Info with the code. **Left**: amounts in a refusal's
    detail are in paise as the domain writes them ("tendered 44000"); the
    till's own words cover the codes it expects. EC-15 is mended (Task 52,
    ADR-698): a role at 0 takes no share of a pool by role weight, and is
    not suggested for it (a role left out of the list weighs 1, so the
    audit's "leave it out of the list" never left it out). `make sim`'s
    known list is empty. **Left**: an older mez refuses the Tips page of a
    venue with a role at 0 (it reads the weight as a fault, not as money);
    by hours, someone with no hours still refuses the pool, as before.
- **The tablet app's window** (ADR-535, out of phase; 2026-11-12): the
  canvas and night grounds behind the screens, the bars following the page.
  **Not seen:** built and unit-tested only, never on a tablet or the
  emulator (its tablet holds the release build as device owner). A kitchen
  switched to Night while its page stays loaded keeps a light window until
  the next load: only the bars a swipe brings in show it.
- **An order with nothing to pay** (ADR-532, out of phase; 2026-11-11):
  the counter's emptied or comped sale now ends (Remove order, Close
  order), the waiter has Guests left, and a table is not retired under an
  order. **Fixed since, by ADR-533:** TILL-52 (a table's close asks about a
  course nobody fired), KDS-43 (a voided ticket is calm and cleared, never
  on the pass), BO-56 (a station with a ticket to make is not retired; lines
  rung up for it and not yet sent still go to it when sent after a retire).
  Fixed since, by ADR-534: TILL-53 (Give back on Bills), TILL-50 (the note
  under Pay on one line), the dishes waiting to go to a station a retire
  would strand, and Clear for a ticket voided on the pass. Left: a board
  station retired on its first day, before it has put any ticket on the
  pass, is not held by its tickets. TILL-51 (the write-off) waits on the
  owner's CA.
  **Broken, waiting** (the owner's to bring forward): TILL-51 (P2)
  a bill reopened by voiding its payment ("UPI reversed") can only be
  closed by paying it again: a reopen keeps it invoiced, so no line can be
  voided, and a credit note must refund a live payment
  (`credit.go` `checkRefunds`); it stays open and its balance is carried.
  TILL-52 (P2) a table paid in full before its held course is fired closes
  with that course never sent, and nothing says so (`closeOnce` sends
  nothing for a table; `Held` reads open orders only). TILL-53 (P3) Pay
  says "A manager settles that on the Orders screen" of a guest owed money
  back on a bill not yet invoiced, where Orders offers Refund only on an
  invoiced bill (`POST /orders/{id}/refunds` exists; no screen calls it).
  BO-56 (P3) retiring a station strands its sent tickets: its display
  falls back to the choice of station, which no longer lists it
  (`KitchenApp.tsx`), so the record below that says it "still shows its
  board" is out of date. KDS-43 (P3) a ticket whose every line was voided
  stays on the board, Late in time, until a cook taps Ready. The open
  orders list counts a comped line as no item ("0 items" on a staff meal).
- **The phase's "Done when" read** (ADR-531, Phase 19 Task 23d;
  2026-11-11): every line met, measured or by the record. **Broken,
  waiting:** TILL-50 (P3) the counter sale's note under Pay wraps to two
  lines when it names a later course ("..., Dessert included."), and the
  rail then holds 6 collapsed lines at 1366, not 7 (ADR-509's note; 7 with
  the note on one line). **Not seen:** the kitchen's 8 tickets a screen
  and the keys were not walked again here (ADR-506 measured them, and
  nothing since moved the card); a tablet held upright.
- **The technical audit again, 18** (ADR-529, Phase 19 Task 23b8c;
  2026-11-11): **18/20**, above its 2026-11-01 17, so it no longer holds
  the phase open; ten earlier findings mended, TECH-32 partly. **Broken,
  waiting** (none a P1; the owner's to bring forward, TECH-39 first):
  TECH-39 (P2) the guest's dish sheet gives the focus to the page on every
  close, Escape, Close or Add: preact/compat runs `useDialog`'s cleanup
  before it takes the dialog away, while the focus is still inside it, so
  the focus is not taken as fallen and nothing is given back (ADR-527's
  fix works on React, the till's and the back office's); TECH-40 (P3)
  Enter on the kitchen's Ready sends the focus to the page as the card
  goes to the pass, the Undo toast reached from the top; TECH-41 (P3) the
  kitchen's "Sound is blocked" band 38 to 42px tall where service asks
  48. **Known, not filed:** the till's segmented controls and four buttons
  still pills (ADR-428); the owner's phone's 40px `md` buttons under a
  finger; a "terracotta" comment (ticket-time.ts:2); the direction
  contracts' motion (a 150 ms crossfade, a 200 ms sheet) and the pass's
  green head band, not built (ADR-530). **Not seen:** a
  screen reader, 200% zoom, forced colours, the floor's drag under touch,
  a real tablet's parse time, the guest's bill, receipt and decline, the
  till fully offline, Compact and Large text.
- **What the kit is spelled in** (ADR-528, Phase 19 Task 23b8b;
  2026-11-10): TECH-33 to TECH-37 mended. Seen at 1366x768 and 390x844:
  every field's edge #8F877A, the boxes ticked in ink, the till's and the
  kitchen's headings as they were (650, -0.01em, by `font-title
  tracking-title`). **Left as it is:** ten focus rings
  written by hand on purpose (an inset ring where a row sits flush in its
  card, the till's Orders rows, Tables' list, the guest's dish rows; a
  label ringed when the file input in it has the focus; the guest bill's
  `has-focus-visible`; the active amount field drawn with the ring while
  the keypad types into it); a secondary button and the stepper keep
  `line-strong`, which is not a field; the boxes are 20px where two were
  24, their labels the tap target. **Not seen:** a field at night (the
  kitchen has none), the guest's fields, a screen reader.
- **What the kit does** (ADR-527, Phase 19 Task 23b8a; 2026-11-10):
  TECH-32, TECH-38, TECH-11, TECH-27, TECH-31 and BO-46 mended. Seen by
  keyboard at 1366x768 on the back office, the till and the kitchen.
  **Left as it is:** a dialog's focus goes back only where it fell to the
  page: one closed by a choice that moved it on (a toast's Undo, a new
  screen) keeps the new place; the waiter's order views are a panel only
  where they are views, so the counter's rail draws as before; a tab list
  drawn afresh with its panel loses the focus, so the floor's tabs stand
  outside the area's view. **Broken since seen:** the guest's dish sheet
  taken away open gives nothing back (TECH-39, ADR-529: preact's cleanup
  runs before the dialog goes). **Not seen:** a screen reader on any of it, a Sheet on a tablet's touch, the
  waiter's order views by keyboard, the connection's word while
  reconnecting.
- **The back office walked again, 30** (ADR-526, Phase 19 Task 23b7b;
  2026-11-10): **30/40**, at its 2026-11-01 30, so it no longer holds the
  phase open; of the earlier findings 26 mended, BO-42 partly. **Broken,
  waiting** (none a P1; the owner's to bring forward, BO-45 first): BO-45
  (P2) a role's switches look live and wait for Save role at the foot of
  a 1,575px panel, with no "Unsaved changes" in view (`RolePanel.tsx`);
  BO-46 (mended in 23b8a) a form dialog opened with the focus on its X;
  BO-47 Add a category, a
  stock item, a printer, Receive and Pair a device draw a refusal without
  focusing it, and the item editor names one problem per Save; BO-48 a
  missing name said four ways, "Add ingredient" opening "Add a stock
  item", the tab and its page named apart; BO-49 Printers counts retired
  printers as printers; BO-50 Tips does not say whose shift, and its pool
  lists roles as stored; BO-51 a printer's last print PRINTING over "Could
  not reach the printer", and a test page at the printer as it is retired
  dying with the server's raw words; BO-52 Settings' receipt preview cut
  with no cue; BO-53 `md` targets 40px and three 13px links under a
  finger; BO-54 Add an area not choosing it; BO-55 words written for
  another screen. **Still open:** BO-4 (not drawn), BO-19 (known), BO-26.
  **Not seen:** a costed margin, a real printer, a backup, mez Cloud,
  imports past their first step, a count, waste or receipt recorded, a
  role or an item saved, the hours and role-weight tip rules, night,
  loading and read failures, Arjun's Needs attention with no checked line,
  a real phone, a screen reader.
- **The owner's phone** (ADR-525, Phase 19 Task 23b7a; 2026-11-10):
  BO-32 to BO-36, BO-40, BO-43 and BO-44 mended. Seen by this session at
  390x844 with a coarse pointer, 1366x768, 1280x800 and 1024x768 on the
  23b6 venue. **Left as it is:** on a phone a table is moved by Move, then
  tap, since a finger on one pans the plan; `md` buttons
  (40px, the heads' Download and range) are not grown under a coarse
  pointer, as the audit did not ask; at 390 Add new item still opens the
  editor below the list (BO-19). **Not seen:** a table that sorts with its
  15px heads (Sales' What sold needs sales), the Corrections links, the
  sign-in on the till at 1366 after a pick (nothing should move), an
  upright tablet, a real phone, a screen reader.
- **The back office's words and guards** (ADR-524, Phase 19 Task 23b6;
  2026-11-09): BO-17, BO-20, BO-22, BO-24, BO-25, BO-28, BO-29, BO-31,
  BO-37, BO-38, BO-39 and BO-41 mended. A dish's margin was against its
  price with the tax in it at a venue whose prices include tax, so too
  high by the tax (BO-29): now against its sales before tax. Seen by this
  session at 1366x768 and 390x844 on a fresh GST venue. **Left as it is:**
  the items report's API field is `taxable`, not `net`; export files
  stored before keep their `shf_` names; a shift of no tips offers no
  pool, where the spec allowed pooling nothing; at 390 Add new item opens
  the editor below the list, so a refusal is seen once the owner has
  scrolled to it (BO-19, 23b7). **Not seen:** the items table's words and
  margins with real sales (tested), the Z panel and its files, the slip
  of a close after midnight (tested), Tips with tips and with none, the
  pairing's words where mez knows no address (tested), a screen reader.
- **The wizard's backup step** (ADR-559, Phase 20 Task 12b2;
  2026-11-18): seen in labs on this PC at 1366x768, 1024x768, 800x600 and
  390x844, through a folder kept and copied, refusals, the two presses of
  Skip, a first copy that did not go (faked) and a refused prefix (faked).
  SET-45 mended with it: Almost there's Continue goes on to the printer and
  the backup, not to the till. **Broken, waiting** (P3): SET-47 the
  printer step's Enter its address, reached by the arrows, takes the focus
  out of the list (the backup's Type a folder no longer does); SET-48 an
  answer revealed above the row (the backup's first copy not gone) was
  seen once with its lower edge a few pixels under the row at 1366x768,
  not measured. **Not seen:** a real USB stick, a network drive, a folder
  holding a backup already, a copy failing for real, `restart_needed`,
  Linux and macOS, a screen reader.
- **The wizard walked again, 35** (ADR-523, Phase 19 Task 23b5e;
  2026-11-09): **35/40**, above its 2026-11-01 34, so it no longer holds
  the phase open; SET-36 to SET-39 fixed, SET-40 but SET-43. **Broken,
  waiting** (none a P1; the owner's to bring forward, SET-41 first):
  SET-41 (P2; brought forward by the owner on 2026-12-04 as Phase 20
  Task 72 and mended by it, ADR-729: the tab is answered after mez
  restarts, until a device pairs or a day, 72a; after a reboot or a
  reload the shortcut pairs this computer with Windows' leave, and the
  pair screen there says so, 72b. What it was:) a lost answer to Create and then a restart of mez ends at
  Already set up, whose Pair this device needs a code nobody can get
  without `mez pair` in a terminal, the printer, mez Cloud and Another
  device steps lost and the owner never told the venue was made from
  their answers (the answer again is kept in memory alone,
  `setup_again.go`); SET-42 the lost answer's heading says "That did not
  work" above "does not know whether the venue was made"; SET-43 Already
  set up reached by Create leaves the focus on the page and is not
  announced (SET-42 and SET-43 brought forward by the owner on
  2026-12-04 as Phase 20 Task 73 and mended by it, ADR-730: headed "No
  answer from mez"; Already set up focused and said, every way to it); SET-44 a server fault reads "The server refused: internal
  error"; SET-46 at 390 on You only the first refused
  field is brought clear of the row. **Seen and not counted:** offline,
  mez Cloud says "the code is still good" of a made-up code; a dead
  printer's words have a capital after a colon; Try again while mez is
  still down shows the same notice with no sign it tried. **Not seen:** a
  printer found by the search, Connected to mez Cloud, I had mez before
  past its first step, a lost answer after ten minutes, `setup_no_code`,
  Create's later stages failing for real, the last step on a real
  network, the refusals at 844x390, open native lists, a real phone, a
  screen reader, night, 200% zoom.
- **What held the wizard at 33** (ADR-522, Phase 19 Task 23b5d;
  2026-11-09): SET-36 to SET-40 fixed, the "Broken, for 23b5d" below. Seen
  by this session on fresh venues offline at 1366x768 by keyboard and
  390x844 by touch. **Left as it is:** a test page let go for a newer one
  is not printed, listed cancelled on the queue screen, "a newer test page
  was sent"; a refusal of a field the server answered still leaves the
  questions open (the venue was not made). **Not seen:** the back office's
  Printers screen sending a second test page (the same server path,
  tested). The five at the seven sizes, scored: 23b5e (ADR-523).
- **The wizard walked again** (ADR-521, Phase 19 Task 23b5c;
  2026-11-09): **33/40**, one below its 2026-11-01 34; SET-10 to SET-35
  fixed but SET-32 at 390. **Broken, for 23b5d:** SET-36 (P2) after a lost
  answer to Create, Back to the questions lets the owner change answers
  that the answer again then drops without a word (the venue made with the
  first; a changed PIN ends at "The server refused: that staff member or
  PIN is not right" with only a Try again that repeats it); SET-37 at 390
  on a venue network the addresses beside their codes break inside words
  (a 100px column, `min-w-0 flex-1` never wrapping under the code); SET-38
  a second test page at a dead address says "No answer yet" where the
  first said "Not printed" (the first page's backoff holds the second);
  SET-39 Enter in the printer's address does nothing (the step is no
  form); SET-40 Create's stages and failures leave the focus on the page.
  **Left as it is:** at 390, on You, only the first refused field is
  brought clear of the row (the PIN again's words can sit under it); at
  390 the last step's row is 189px, its sentence in it. **Not seen:** a
  printer found by the search (discovery skips this computer's own
  addresses), Connected to mez Cloud, I had mez before past its first step,
  a lost answer after ten minutes or a restart, the last step on a real
  network, Almost there and `setup_no_code`, open native lists, a real
  phone, a screen reader, night, 200% zoom.
- **What held the wizard at 31** (ADR-520, Phase 19 Task 23b5b;
  2026-11-09): SET-26 to SET-35 fixed, the "Broken, for 23b5b" below. Seen
  by this session on fresh venues offline at 1366x768 by keyboard, 390x844
  and 844x390 by touch, and 1920x1080 and 1280x800 by keyboard. **Left as
  it is:** the venue's first answer is held in the server's memory ten
  minutes with the token that made it, and a restart forgets it (a lost
  answer then ends at Pair and `mez pair`, as before); a field read on to
  comes to the top and what is above it leaves the page; at 844x390 a
  step's title scrolls away when its own field is brought into view on
  arrival; the row's words are the one word of why a read-on moved the
  page; a reload after a lost answer makes a new attempt, and the tab goes
  to Pair as before. **Not seen:** the wizard scored again (23b5c); Enter
  on a list in Firefox and Safari; a lost answer after its ten minutes
  (tested, not walked); a real phone, a screen reader on the row's words,
  night.
- **The wizard's words and its second tab** (ADR-519, Phase 19 Task
  23b5a; 2026-11-09): SET-11, SET-15, SET-16, SET-24 and SET-25 fixed;
  SET-12, SET-19 and SET-21 partly. Scored **31/40** by a reviewer of its
  own at the five sizes, 390x844 and 844x390, offline. **Broken, for
  23b5b:** SET-26 (P2) a refused field's words land under the sticky row
  (at 390x844 "Give the venue a name." at 737-756, the row from 747; the
  printer's refusals and "Pick the printer to test" too); SET-27 (P2) a
  lost reply to Create, tried again, is told Already set up and sent to a
  Pair nothing can satisfy, `mez pair` the only way on, the printer, mez
  Cloud and device steps lost; SET-28 read-on a field a press, Enter
  doing nothing on a list it stops at, and paid again on a revisit (9
  presses at 1366, 12 at 390); SET-29 a GSTIN kept as the VAT number
  when GST is changed to VAT; SET-30 Show a pairing code drops the focus,
  its expiry line under the row at 1024 and up, "For one another till.";
  SET-31 the computer-alone last step still speaks to a tablet ("do these
  three things on it", "Enter this code there"); SET-32 the address
  breaks mid-word from 1280 wide (`break-all`); SET-33 I had mez before
  keeps "Check this device is on the venue's network" and drops the focus
  on a refusal; SET-34 at 844x390 the head takes 210 of 390px and a
  focused field can be out of view on arrival; SET-35 a bad port is told
  to enter an IP address. **Left as it is:** a prefix stored in small
  letters before the rule stays so until changed; the GST limit is the
  default pattern's; a server listening alone still announces its name.
  **Not seen:** a printer found by the search (the stand-in was not on
  9100), Connected to mez Cloud, I had mez before past its first step, the
  refusals the wizard now forestalls (Almost there, `setup_no_code`, a
  field the server refuses), a real phone and its keyboard, a screen
  reader, night.
- **The wizard at every size** (ADR-518, Phase 19 Task 23b4; 2026-11-09):
  SET-10, SET-13, SET-17, SET-18, SET-20 and SET-22 fixed. Seen on empty
  venues at 390x844, 844x390 and 1366x768: no line over the wizard at 390,
  the line back over the till; the row's edge while it covers the card;
  Enter reading on through each field not yet shown, then going on; the
  test page's "Sent" above the row, focused; the cloud code refused,
  focused; the locked notice its own height. **Left as it is:** at 844x390
  the head leaves about 85px of a step's card above the row on arrival
  (it scrolls away); read-on is the three questions' alone, not I had mez
  before's steps nor the printer's; it moves the focus and says no more (a
  screen reader hears the field, not why); an error's lines can push a
  field seen below what was seen, one Continue more. **Not seen:** I had mez before's
  steps under the new edge and room, a real printer or one found by the
  search, a screen reader through read-on, a real phone and its keyboard
  covering the row, 800x1280 and 1024x768 (23b5 walks the five sizes).
- **A tap carried onto Place order** (ADR-517, Phase 19 Task 23b3f;
  2026-11-09): GST-44 to GST-47 fixed. Seen offline on a fresh demo venue
  at 390x844 and 360x740 with touch: double taps 120 ms and 300 ms apart
  and a mouse double click on Put these back, View cart (one dish and six)
  and Order this again sent no order, two runs of 24, the second over
  Place order in 6, 115 to 311 ms after the cart came up; one tap after
  placed. One untimed try, before the tap's own time was used, did send
  one; not again in 76 timed tries, with the processor slowed six times in
  12 (ADR-517). The strip's View at three orders opened at the
  declined card, focused, then quiet; the empty cart at a closed table;
  I have paid offline and online. **Left as it is:** a tap on Place order
  within half a second of the cart is held without a word; the next
  places. The phone's Back and Forward open a screen at its top, as they
  did on 23b3e's build (measured on both: a menu scrolled to 900, the
  cart, Back, the menu at 0); where the guest was on the menu is not kept.
  **Not seen:** Safari and its double-tap zoom, a real phone, a slow phone
  whose cart draws late (the half second counts from the drawing), a
  screen reader landing on the card the strip's View opened at.
- **The guest walked again: 31 of 40** (ADR-516, Phase 19 Task 23b3e;
  2026-11-09). The record is `docs/design/ui-audit-2026-10-31.md`, "The
  guest again, Task 23b3e": the guest's 2026-11-01 score, so it holds the
  phase open no more. Seen working by a reviewer of its own: all seven of
  23b3d's fixes (GST-37 to GST-43). **Broken:** GST-44 (P1), a tap that
  brings up the cart (Put these back, View cart, Order this again) leaves
  the same finger's next tap on Place order, which places at once; on the
  sitting's phone the order goes to the kitchen and the bill unread
  (23b3f). GST-45 to GST-47 (P3): the strip's View opens the order screen
  at its top, not at the card it names; the empty cart at a table that
  takes no orders invites dishes; I have paid offline stays "Telling
  staff" about 2.6 s after its failure (23b3f). **Open from earlier
  runs:** GST-20, GST-22, GST-24, GST-32 to GST-34. **Not seen:** paying
  online, a pay-first venue, an e-bill's receipt, a real shift closed
  while a cart is built, a bill with a discount or a credit note, a real
  phone, 3G, Safari (whose double-tap zoom may take GST-44's second tap),
  a screen reader, a keyboard alone. GST-44 to GST-47 fixed by 23b3f
  (ADR-517).
- **An order dealt with goes quiet** (ADR-515, Phase 19 Task 23b3d;
  2026-11-08). Seen offline on a fresh demo venue at 390x844 and 360x740:
  a coffee declined and an Upma accepted while the phone was on the menu,
  the strip in two bands, "Ready" green over the red line; the order
  screen, the red line gone; Put these back tapped twice, one coffee; the
  card then quiet and Order more the primary; the bill paid, a second
  phone's landing and bill at the paid table; a new bill under "Earlier
  bill · Paid"; the bill offline, its note after 20 s; the empty cart with
  no bill; a refusal let go once the table closed and not back when it
  opened; a card below the fold not seen until scrolled to; a lone
  declined order seen, the strip quiet. **Left as it is:** a card counts
  as seen once on screen, read or not (the card stays, with its offer); a
  newest order not made stays on the strip, quiet, for its three hours;
  numbers shift down when the oldest order is let go, hours on. **Not
  seen:** a screen reader on the strip's one live region and the bill's
  heading; a lost or cancelled order put back (tested); a phone whose
  browser has no IntersectionObserver (counted seen when shown); a real
  phone.
- **The guest walked again: 30 of 40** (ADR-514, Phase 19 Task 23b3c;
  2026-11-08). The record is `docs/design/ui-audit-2026-10-31.md`, "The
  guest again, Task 23b3c": one below its 2026-11-01 score, so the guest
  holds the phase open until 23b3e scores it 31. **Mended in 23b3d**
  (ADR-515): GST-37 (P2), a declined order's card and the strip stayed
  loud for three hours after its dishes were put back, and a second Put
  these back added them again; GST-38 to GST-43 (P3), an earlier bill's
  orders said the table's bill was paid while the new one owed, the bill
  read offline kept its figures without a word, a settling table's
  landing promised a first order checked, the empty cart offered a bill
  there was not, a stale refusal over the closed note, two cards of one
  minute named alike. **Open
  from earlier runs:** GST-20, GST-22, GST-24, GST-32 to GST-34. **Not
  seen:** paying online, a pay-first venue, an e-bill's receipt, a real
  shift closed while a cart is built, a bill with a discount or a credit
  note, a real phone, 3G, Safari, a screen reader.
- **The guest told whether it can order, and its bill from the menu**
  (ADR-513, Phase 19 Task 23b3b; 2026-11-08). Seen offline on a fresh demo
  venue at 390x844 and 360x740: with no shift open the landing ("See the
  menu"), the menu (no Add) and a dish's sheet said "Ordering is closed
  right now"; the till opened the shift and the menu opened by itself
  within 30 seconds; "Veg dishes" and "Coffee · Veg"; a dish looked at
  closed on a tap above it, one with a choice made did not; an order
  accepted, "Bill" in the menu's bar and "See the table's bill" on the
  landing, Back on the order screen; "Can't reach the venue" on the bill
  and the landing; at the paid bill the sitting's phone ordering and a
  second phone told "This table's bill is being settled"; a cart whose
  venue closed meanwhile (the table's answer stood in for by the walk)
  saying so with Place off. **Left as it is:** the Bill link also shows
  from an order of the visit sent, so a phone back after its bill closed
  is offered it, and reaches the receipts; the table's answer is read on
  each return to the page and every 30 seconds while closed. **Not seen:**
  a real shift closed while a cart is built (the walk stood in for the
  answer); "settling" for a bill owing after a refund; a refusal from
  Place order reading the table again (tested as logic); a screen reader.
- **The apps gzipped, and the guest's tax invoice** (ADR-512, Phase 19
  Task 23b3a; 2026-11-08). Seen on a fresh build at a GST venue: with
  `curl`, the guest's page, script and CSS 55,221 bytes on the wire with
  gzip asked for, 188,928 without, each saying `Content-Encoding: gzip`
  and `Vary: Accept-Encoding`, `--compressed` unpacking to the file; the
  till's script 77 KB of 238, the back office's 83 of 261; the phone's
  own fetches gzipped, its font as it is; a paid bill's receipt at
  390x844 and 360x740, "Tax invoice", "Taxable value ₹142.86" and the two
  taxes coming to ₹150.00. **Left as it is:** each gzipped copy is kept for
  the life of the process (about 540 KB were every file of the three
  asked for); no Brotli. **Not seen:** a phone through mez Cloud's relay (the
  tunnel passes the phone's `Accept-Encoding` and the answer's headers as
  they are; whether the relay does is `mez-cloud`'s); a receipt at an
  exclusive-priced venue by eye (tested); a VAT venue's "VAT receipt".
- **"I have paid" for the amount told, a paid table, the visit's bills**
  (ADR-511, Phase 19 Task 23b2b; 2026-11-08). Seen offline on a fresh demo
  venue at 390x844 and 360x740, the till driven through its API as the
  owner: I have paid; a later order letting told go; part paid at the
  till; told again, the till's notice the same one at the new figure; the
  bill paid, two cards saying the bill paid under the kitchen's words and
  the strip "Sent to the kitchen · Paid"; the
  bill closed, a new order on a new bill, and the paid bill's receipt
  opened from it, a reload keeping it. **Left as it is:** the till's
  notice shows the guest's latest figure, not the first; the till
  compares what was said with what is owed alone, so the same figure on a
  bigger bill shows no "The table owes now" there; a paid order the kitchen
  never bumped reads "with the kitchen · Paid" after the meal; a phone may
  offer a receipt from an earlier visit, for 45 days, by its date; two tabs
  at one table each keep the bills, the last writing winning. **Not
  seen:** a pay-first venue with several paid bills in one visit (each
  its own receipt, and its orders keeping the kitchen's words); "Receipt
  from" with three receipts on screen; the till's notices sheet by eye
  (read through its API); a screen reader; a real phone.
- **The guest follows every order of the visit** (ADR-510, Phase 19
  Task 23b2a; 2026-11-08). Seen offline on a fresh demo venue at 390x844
  and 360x740: two orders from one phone at T2, the cart shut while the
  second was placed, the till declining the first; the order screen's two
  cards, "Your order is with the kitchen" over "This order was not
  accepted"; the strip in red, "1 earlier order not accepted"; Put these
  back; a reload; an older page's one order; a 404 at T3 (faked in the
  browser) reading "The venue no longer has this order". **Left as it
  is:** the hook that asks is walked, not tested (the guest has no
  component tests); two tabs at one table each write the whole list, the
  last winning; a phone with three orders asks about up to three times as
  often as it did with one; the paid bill's receipt and "I have paid"
  were 23b2b's (ADR-511). **Not seen:** two orders held for
  payment at a pay-first venue, each paid (each order's charge now has its
  own key); orders to collect, several from one phone; past twelve orders;
  a screen reader on the cards and the two-line strip; a real phone on 3G.
- **A counter sale's dessert goes with its payment** (ADR-509, Phase 19
  Task 23a1; 2026-11-08). Seen on the demo venue at 1366x768: Filter
  coffee and a Lemon tart, the words under Pay and on the payment screen,
  paid in cash, the order closed, the tart on the Kitchen station as
  DESSERT. **Left as it is:** the dessert reaches the kitchen at the
  payment, before the guest has had the coffee; the cook holds it by its
  chip. "2 items" counts lines, not dishes (TILL-39). **Not seen:** a
  printed KOT for the later course (it says DESSERT since ADR-588), a split or part
  payment that settles last, a counter sale with three courses, the till
  upright.
- **A print job let go: cancelled** (ADR-508, Phase 19 Task 23b1;
  2026-11-08). Seen offline on an empty server: the wizard's two test
  pages at addresses that did not answer, one "Receipt printer" moved
  between them, both Cancelled once Continue without it retired it, the
  till quiet; a Z-report with no printer lit "Not printed 1" and Cancel
  cleared it; the queue's test pages offer no Retry. **Left as it is:** a
  cancelled job leaves the list two hours after it was let go, so a cancel
  by mistake must be seen within them; a test page being sent at the very
  moment its printer is moved is not let go (it is at the printer): it
  finishes, and if it failed it is tried at the new address ahead of the
  next test page; one being sent as its printer is retired ends dead, not
  cancelled (the till counts no test page, so it lights nothing). TILL-47 (every sale with no receipt
  printer adds a red receipt) stands: each can be cancelled now. **Not
  seen:** a real printer moved or retired mid-service with receipts
  waiting, the back office's Printers row after a retire, the credit
  note's and the close's "no receipt printer" words in a browser
  (tested), the migration on a venue's own database.
- **The audit again: the back office, the guest, setup and the code**
  (ADR-507, Phase 19 Task 23b; 2026-11-08). The record is
  `docs/design/ui-audit-2026-10-31.md`, "The rest, Task 23b". All four
  score below their 2026-11-01 scores; their fixes are 23b1 to 23b8.
  **Mended:** SET-14 (P1), a test page the setup wizard could not print
  left a dead job the till counted as "Not printed" for good (23b1,
  ADR-508), and GST-25 (P1), a second order from one phone hid the
  first, so a dish the till declined was never told (23b2a, ADR-510),
  with GST-26 and GST-30; GST-17, GST-18 and GST-35 (23b2b, ADR-511);
  GST-28, the files sent uncompressed, and GST-27 (23b3a, ADR-512);
  GST-16, GST-19, GST-21, GST-23, GST-31 and GST-36 (23b3b, ADR-513).
  **Broken:** SET-17, the wizard cannot be used under 640px wide, behind
  the till's one line (23b4). BO-29, the items report called tax-inclusive
  figures "before tax", mended in 23b6 (ADR-524). TECH-32, focus falls to the page when about
  45 dialogs close (23b8). **Open from earlier runs:** BO-4, BO-26 (BO-17,
  BO-20, BO-22, BO-24 and BO-25 mended in 23b6), GST-20, GST-22, GST-24, SET-10 to SET-13, TECH-11,
  TECH-27, TECH-31. **Not seen:** paying online at the guest, an e-bill's
  receipt, a found printer, mez Cloud connected, Tips with money in them,
  the back office at night, a real phone, 3G, screen readers.
- **The kitchen at 768, and its keys** (ADR-506, Phase 19 Task 23a2;
  2026-11-08). Seen: 8 tickets at 1366x768 calm, Waiting and Late, a
  counter ticket past ten minutes too; Enter with nothing picked, and a
  pick readied on a second display, on two wall displays. **Broken:**
  KDS-39, any band over the board (the sound band until the first tap,
  a failed tap's line for 8 s, the stale band) takes 1366 from 8 to 4;
  a counter ticket past an hour wraps its timer (KDS-26). **Left as it
  is:** on cards under 20rem, who sent a ticket and when are gone, and a
  Waiting or Late chip says the time alone (KDS-40); the expo's board
  takes no keys (KDS-41 says so now). **Not seen:** a real bump bar,
  "Ready when every dish is done" readying a picked ticket, a ticket
  voided whole while picked, the expo on the till.
- **The audit again: the till, the tables and the kitchen** (ADR-505,
  Phase 19 Task 23a; 2026-11-08). The record is
  `docs/design/ui-audit-2026-10-31.md`, "Re-run, 2026-11-07". **Mended:**
  TILL-35 (P0), a counter sale with a dish of a later course (every demo
  cake) was paid and closed with that dish never sent: fixed in 23a1
  (ADR-509), **still in v0.2.0-beta.2** until a release carries it.
  KDS-27 (P1), at 768 tall the kitchen held one
  ticket a column, 4 at 1366; 8 since 23a2 (ADR-506, the entry above). **Open from earlier
  runs:** TILL-31 (TILL-25, the discount keyed from the right, mended by
  ADR-569; TILL-26 and TBS-21, the approval sheet, by ADR-570), TILL-33, TILL-34, TBS-25 to TBS-27,
  TBS-29, KDS-7 (as KDS-27), KDS-23, KDS-24. 14 new P2 and 24 P3 are
  listed there and wait. **Not seen:** the till's header offline, the
  receipt choice, split equally and by amount to the end, a tip needing
  approval, a held order, a waiter's own Move and Join, the kitchen's
  "No stations", a real printer, sound, a bump bar, touch on glass.
- **The waiter's order bar and shift** (ADR-490, Phase 19 Task 19d;
  2026-11-07). Seen on the demo venue as Kabir at 1024x768, 1366x768 and
  at night, a guest's request and Not printed up throughout: an open
  order's bar on T10 ("Table T10" over "4 guests · Terrace"), Back to the
  table's screen, New order with the choice in the rail and Delivery
  renaming the bar, a free table seated for three and its name opening the
  floor; the shift card with Kabir's figures, the server refusing (faked),
  long sums and ten tables (faked), and the home's header with the mark.
  **Not seen:** a joined party's name in the bar ("Table T4 + T7"; its
  area is its first table's), the bar while offline with Try again in the
  header, the shift for someone who has done nothing (zero figures, "No
  tips yet this shift."), a real tablet. **Left as it is:** choosing
  Takeaway, the choice goes when the first dish opens the order and the
  rail's lines move up by its height; the tips list scrolls with no shade
  at its foot, its last row cut at the edge (the kit's scroll cue is for
  wide tables); `ServiceControl` and the waiter's segmented controls are
  still pills (`rounded-pill`, ADR-428's call sites left for the till's
  own task); Sales handled past ₹9,99,999.99 runs into its cell's padding
  at 1024.

- **The waiter's bill** (ADR-489, Phase 19 Task 19c; 2026-11-07). Seen
  on a fresh demo venue as Kabir at 1024x768, 1366x768 and at night: a
  bill opening on UPI with the button in view; Card with a 10% tip ("Tip,
  apart from the bill", To collect ₹649.00, the card's sum with the
  tip's sentence), a custom tip keyed, Card went through · mark paid, Paid
  in full with the invoice and the tips, Close table to the tables with
  T12 To clear; Split at two guests, Guest 1 in cash at the exact quick
  amount, Guest 2 by UPI, Paid in full as Cash + UPI; on T10 a card the
  server refused (faked in the browser), then Split opening at two guests
  and closing again. **Not seen:** a lost
  answer (Check again; the logic is the payment screen's, tested), a tip
  over the ceiling and its approval, By item and Custom from the tile,
  three or more shares scrolling at 768 tall, change owed back on Paid in
  full, Print receipt's approval, a real card machine, a real tablet.
  **Left as it is (so it was before):** a held payment whose answer is
  still out once the order reads paid has no Check again (it is drawn
  only while money is owed); a share's payment taken up after a reload
  comes back on a whole bill, so the share being collected can go
  missing until Split is tapped, which lets go and divides what is left.

- **Seating and a table's screen** (ADR-488, Phase 19 Task 19b;
  2026-11-06). Seen on a fresh demo venue as Kabir at 1024x768, 1366x768
  and at night: a table with a note, a coffee served and dosas on the pass
  ("1 · First, Ready at the pass") and a tart held ("2 · Dessert, Held",
  Fire dessert, then With the kitchen); a late table with two items to
  send and one Send opening the confirm sheet; Print bill saying no
  printer is set up; Move opening on Move and Join; the seat sheet's keys,
  10+ and its stepper, Seat only, and as a side panel with a mouse at 1366;
  a course whose dishes the boards had let go saying Served with no card,
  and one just up saying Ready at the pass beside its card. **Not seen:** a long order scrolling at
  768 tall, a paid order still open (Take payment's words), a joined party
  ("Table T4 + T7"), an order held and resumed by Add to the order, a
  printer printing the bill, a real tablet.

- **The waiter's home** (ADR-487, Phase 19 Task 19a; 2026-11-06). Seen
  on a fresh demo venue (`mez setup -demo-menu`) as Kabir, the waiter, at
  1024x768, 1366x768, 1920x1080 and at night: the floor set up through
  the API (seated, two ordered, two dosas bumped to the pass, paid and
  gone, half paid, a guest's phone order), all twelve tables in view at
  every size, the three cards in their order, the phone's card opening
  the requests sheet on that order, the clear card asking, a filter, the
  search folding back. **Not seen:** a real tablet, more than three needs
  at once on screen (the logic is tested), a table joined to a party with
  food on the pass, and the card going once the food is served from the
  till (tested at the service, not watched). **Left as it is:** the frame
  (`WaiterNav`, Home, Orders, Menu, More) is not W1's Tables, Bills,
  More; the tile's small print says "0m" for a party just seated, as the
  till's does.

- **The back office in parts** (ADR-486, Phase 19 Task 18c4c;
  2026-11-06). Seen in Chromium on the scratch copy of the demo venue at
  390 and 1366: the boot is two files, the warm fetches the other 36
  after sign-in, Menu opened after it draws with no fetch, Floor with its
  file held 9s shows nothing at 100ms and "Loading the screen" at 600ms
  and then the plan, Stock with its file refused says "This screen did
  not load" and Try again draws it once the line is back, and a page
  loaded afresh on `/printers` fetches Printers' file first, and one on a
  Z-report its report and exports together. **Not
  seen:** a real phone from away through mez Cloud, Safari and Firefox's
  failed import (their words are matched, not seen), a screen opened
  after mez is updated under an open page (Try again cannot help; Reload
  does), the till's boundaries saying the new words. **Left as it is:** a
  link to a screen opened on a locked back office comes to the dashboard
  after sign-in, not to the screen (`shared/auth/route.ts` sends the lock
  screen home); so it was before.

- **Rows you act on, at 390** (ADR-485, Phase 19 Task 18c4b;
  2026-11-06). Seen on the scratch copy of the demo venue at 390 (by day
  and at night), 768, 1024 and 1366: Stock levels, Staff with a person
  chosen, Table codes, Printers and Devices, each table its card's width
  with nothing past it and no sideways scroll, the narrow layout at 390
  and 768 and the wide one at 1024 and 1366, and the last row's "..."
  opened whole at every size (Stock's five actions at 1024 were cut
  before). A printer's address forced to an unbroken 140 characters
  made the wide table 1318px at 1024, and its box clipped with the cue
  and the menu's height; at 390 it wrapped and fitted, as a 51-character
  name did in each of the five at 390 and 768. **Not seen:** a
  retired ingredient or printer on a narrow card, a printer whose last
  job failed (its error under the name), a locked person, an ingredient
  below zero, a revoked device, and a real phone.

- **The scroll cue** (ADR-484, Phase 19 Task 18c4a; 2026-11-06). Seen
  at 390x844 on the scratch copy of the demo venue: every table on every
  back office screen measured (the 20 wider than their card carry the
  cue, the ones that fit none), and by eye Devices, Staff with a person
  chosen, Staff performance (two columns held), the heatmap, the
  Z-report's By item and Sales by category, at rest, part way and at the
  end, by day and at night; Tab reaching Devices' box with the ring and
  the arrows moving it; the cards' corners round, scrolled and not. At
  1366 the same tables fit, with no region, no tab stop and clear rows;
  a Z-report row's ring whole. At 390 Devices and Staff held a name
  column most of the box wide; 18c4b gave them a narrow layout instead
  (ADR-485). **Not seen:** the two tables in a modal (Prices to change,
  Problems in the file) at 390 and scrolled down, Tips' two tables (the
  demo has no tips), the till's Z-report, and a real phone: Safari's
  sticky table cells and a thumb's sideways scroll.

- **Sales reports at the new density** (ADR-483, Phase 19 Task 18c3;
  2026-11-06). Seen at 1024, 1366 and 1920 on the scratch copy of the
  demo venue over 30 days: the three tabs and Audit's head, every table,
  the range panel, the export menu. **Not seen:** a range whose days
  before had sales (the demo's start inside the 30 days, so every
  comparison read "Nothing before to compare"), a dish with a cost and a
  margin, closing stock counts, corrections by more than one person, and
  a CSV downloaded from the new buttons. The phone: the scroll cue's
  entry (ADR-484).

- **The whole of a bill rounded in cash, credited** (found 2026-11-06
  with ADR-482; the audit's EC-1; ADR-544). **Mended 2026-11-28 (Phase 20
  Task 2b, ADR-695), on the recommended option, the accountant's word to
  confirm:** the credit note that takes the bill to nothing books the
  round-off back and gives back all the guest paid, rounded down or up: a
  "Round off" line on its paper above the CREDIT as refunded, Round off
  on the other side of its Tally voucher from its invoice's, the tax
  register's value as printed, and the Z-report's rounding undone with
  it. A part credit past what a bill rounded down was paid is still
  refused (`credit_over_paid`), in new words. Seen at the till in a lab at
  1366 and 1024 wide, its paper, and its shift's Z-report, Tally file,
  register and day's sales. `make sim`'s CN-ROUNDED-FULL is out.
  **Left:** a credit note that gives nothing back (the rest of a bill
  given back by amount before this task) prints "CREDIT Rs.0.00" and is
  valued 0.00 in the register, its paise of sales and tax booked back.
  **Seen and not this task's (P3):** after a credit note is issued, the
  Refund sheet asks the server for its preview again before it closes,
  and the server answers 409 `over_credit` when nothing is left: nothing
  is shown, but the browser's console says it (the preview's query key
  holds the order's last event).

- **Cash rounding in the exports** (ADR-482, 2026-11-06). **Mended:** a
  shift holding a bill settled in rounded cash failed to close, its Tally
  voucher refused; now the voucher books the rounding to "Round off", the
  day's sales say it in a last column, and the tax register values the
  invoice as printed. Seen on the scratch copy of the demo venue that
  failed on 18c1's walk, closed through its API. **Not seen:** the close
  from the till's own screens, a bill paid part by card and part in
  rounded cash closed through the till (a domain path the projection
  covers), and TallyPrime's import of the file with the ledger made.

- **Tips kept by whoever took them** (ADR-481, Phase 19 Task 18c2;
  2026-11-06). Seen at 1366x768 on a fresh scratch venue: the setting,
  the line beside a Z-report before and after, Tips with one taker,
  recorded. **Not seen:** several takers, one giving back a voided tip,
  a day with no tips recorded by nobody, the rule changed after tips
  were recorded under another, the migration on a venue's own database
  with pools recorded (its test copies pools, on a test database), and
  the waiter's shift summary under the rule.

- **Z-reports and Tips at the new density** (ADR-480, Phase 19 Task 18c1;
  2026-11-06). Seen at 1366x768, 1024x768, 1920x1080 and 390x844 on a
  fresh scratch venue with two shifts closed through its API (the demo
  venue's shift cannot close: the entry above). **Not seen:** a
  correction in the list and the panel, Older reports (two reports), a
  pooled day ("pooled at"), the tips by hours or role weight, a mirror's
  Z-reports, a download's failure, the report on the till after a close
  (its titles and slip changed with this, in the shared parts).

- **Floor and Audit at the new density** (ADR-479, Phase 19 Task 18b3;
  2026-11-06). Seen at 1366x768, 1024x768 and 1920x1080 on a scratch copy
  of the demo venue: the plan, the table codes before and after they were
  made, Audit's trail. **Left as it is:** Audit's range is Sales reports'
  pill until 18c. **Not seen:** the printed sheet (printed), the door's
  code made, a table chosen on the plan, the forms, a mirror's Floor and
  Audit.

- **Devices and Printers at the new density** (ADR-478, Phase 19 Task
  18b2; 2026-11-06). Seen at 1366x768, 1024x768 and 1920x1080 on a scratch
  copy of the demo venue: both tables, a pairing code made. **Left as it
  is:** Printers' Last print is the newest job, so a printer nothing
  answers shows a job Waiting while the dashboard calls it not answering
  (ADR-472); the demo listens on 127.0.0.1, so the pairing dialog's
  address band and its QR codes were not drawn. **Not seen:** the address
  band and the tablet app's QR, a revoked device, the remote card with an
  address, mez Cloud's pairing dialog, the printer form at 42 columns, a
  USB printer's row, a mirror's Devices and Printers.

- **Staff at the new density** (ADR-477, Phase 19 Task 18a3;
  2026-11-06). Seen at 1366x768, 1024x768 and 1920x1080 on a scratch copy
  of the demo venue with five people, all active. **Left as it is:** the
  role panel's twenty-one switches at 48px, 1,008px of it on their own.
  **Not seen:** a locked person (the chip and its line under it, in a
  row taller than 44), the deactivated shown, a role not yours to change,
  the cloud person, the add, edit, PIN and role forms past the first, a
  mirror's Staff.

- **Inventory at the new density** (ADR-476, Phase 19 Task 18a2;
  2026-11-06). Seen at 1366x768, 1024x768 and 1920x1080 on a scratch copy
  of the demo venue: the stock table with each state's bar, the wastage
  card with one write-off, Recipes, a row's history, a count's sentence.
  **Left as it is:** the wastage card's View report wraps under its title at
  the side column's width; Devices' cells (64px, "the height of a row's
  menu") and the table codes' (56px) are sized for the old 40px "...",
  for 18b2 and 18b3. **Not seen:** a retired ingredient shown, the
  card with five or more written off, a costed write-off, the recipe
  form, the two import dialogs past their first step, a mirror's
  Inventory, a role without `reports.view`.

- **Settings at the new density** (ADR-475, Phase 19 Task 18b1;
  2026-11-06). Seen at 1366x768, 1024x768 and 1920x1080 on a scratch copy
  of the demo venue: every section's head and first cards, "Saved" in
  green, a tax class added here in the item editor, an HSN code given in
  Menu leaving the list. A tax class added in Settings no longer waits
  for a reload to reach the item editor (ADR-474's entry below). **Left
  as it is:** Open on's seven rows of 48px time fields; each card's Save
  is ink, shut until there is something to save, so a section of three
  cards has three. **Not seen:** a mirror's Settings, the backup failing
  or starting (its chip in danger and info), Back up now, a logo chosen
  or removed ("Kept" in green), payments arriving through a gateway, the
  VAT and US sales tax profiles, and the receipt preview past its first
  screen, and an item's name too long for its button. An HSN code given on
  another back office reaches this one's list on a reload.

- **Menu at the new density** (ADR-474, Phase 19 Task 18a1; 2026-11-06).
  Seen at 1366x768, 1024x768 and 1920x1080 on a scratch copy of the demo
  venue: the items view, Choices, Stations and courses, the prices
  dialog's first step, the photo line both ways and its link with and
  without a draft, a sold-out row at 44px. **Left as it is:** at 1024 wide the editor begins under the two lists, below a 768-tall
  screen (TECH-17); the editor's Choices offered rows keep 48px buttons;
  the till's sold-out chip on a tile still sets its padding beside the
  chip's own (ItemGrid), where the chip now has a `row` size; Sales
  reports' head pill is still a pill until 18c. **Not seen:** a mirror's
  Menu, a retired category chosen (the "Retired" word on ink), an item
  whose photo is shown in the list beside one without, the import and
  choices dialogs past their first step, the problems table, and a
  person without `settings.edit` reading the photo line.

- **Needs attention and the sidebar's counts** (ADR-472, Phase 19 Task
  17c1; 2026-11-05). Seen at 1366x768, 1440x900, 1024x768 and 390x844 by
  day on a scratch copy of the demo venue, every kind of problem at once.
  **Not seen:** "no printer is failing" with a printer that has printed
  (the demo's never has), a time with its date (a problem from another
  day), Right now through the relay (absent there by design), the backup failing rather than off, a stock
  problem alone at "2 out", "Could not read the printers." and its Try
  again, a role holding only some of `settings.edit`, `stock.manage` and
  `menu.edit`, and a printer that recovers (its row should go on the next
  read).

- **A table waiting too long** (ADR-473, Phase 19 Task 17c2; 2026-11-06).
  Seen at 1366x768 on a scratch copy of the demo venue with the kitchen's
  late time cut to 2 minutes and one dish sent. **Not seen:** a line with
  a ticket on the pass or a held course (every demo drink needs a choice the
  seed did not make), more than three orders waiting and the summary row,
  a wait past an hour, an order with no table ("#0142"), and a real
  print-only kitchen (by design never timed).

- **The dashboard's shift** (ADR-612, Phase 20 Task 30e; 2026-11-24).
  Seen at 1920x1080, 1366x768 and 1024x768 by day, on the sim venue the
  morning after its Monday: none open beside Monday night's close, short
  ₹30.00 with the cashier's reason; Meera's shift open; its drawer counted
  and waiting; closed balanced, said as "at 3:43 PM" and Z-report 2; the
  link opened that report. **Not seen:** a phone, a shift left open from
  an earlier day, "Over", a correction's "Z-report 16, correcting 14", a
  reason ending in its own full stop (all tests only), the read through
  the relay and on mez Cloud's mirror (the same route and service).

- **The dashboard's figures** (ADR-471, Phase 19 Task 17b; 2026-11-05).
  Seen at 1366x768, 1440x900, 1024x768 and 390x844 by day, on a scratch
  copy of the demo venue whose two Thursdays were bills copied and moved in
  time, not a week of real trade, and charging no tax, so net and total
  were the same there. **Not seen:** a down arrow and "fewer" on screen
  (tests only), "This hour so far" in the key and the stale figures' line, a role with `stock.manage` and not
  `reports.view` (Low stock alone) or with neither, the read through the
  relay, a day start other than 04:00, a bar after midnight widening the
  chart, a week across a change of the clocks (tests only), and four or
  more ways of paying in the stacked bar.

- **The back office frame** (ADR-470, Phase 19 Task 17a; 2026-11-05).
  Seen at 1366x768, 1024x768 and 390x844 by day. **Not seen:** the backup
  note's danger and info tints and a long folder path in the note (it
  truncates), a staff member without `settings.edit` (no note, the "?"
  alone at the foot), and a screen between 821 and 900px tall, where the
  entries are 48px again.

- **The logo on paper** (ADR-468, Phase 19 Task 16b1; 2026-11-04). Seen
  as a printer reads it (`Replay` of the demo's queued bill) and as the
  PNG the API answers, not on real paper: `GS v 0` at normal density is
  untested on a real 58mm or 80mm printer by eye. A colour logo prints only
  what is darker than half: the mez mark's mustard bar drops out. The
  back office's Logo card and preview (16b2, ADR-469) seen at 1366 and
  1024 by day; **not seen** on the night theme, where the logo is drawn
  in the text colour by a CSS mask, nor in Safari, which takes the mask
  through `-webkit-mask-image`.

- **The KOT's face** (ADR-465, Phase 19 Task 16a1; 2026-11-04). Seen as a
  printer reads it (`Replay` of the demo venue's queued bytes), not on a
  real printer's paper: the 2x2 head and the 1x2 dishes are the
  printer's own sizes, untested on a 58mm or 42-column roll by eye. No
  screen previews a kitchen ticket (the receipt preview has no KOT).
  Delta tickets (16a2, ADR-466) seen the same way: VOIDED and CHANGED
  replayed from the demo's queue, not on paper; REPRINT (16a3, ADR-467)
  the same, its sheet on the till seen at 1366 and 1024. The reprint sheet
  lists a display-only station's tickets, which the server refuses in
  words: the till does not know which stations print. **Left out:** a
  receipt and a
  bill still print "Table 4" by the table's id, where the KOT prints its
  name; an order to collect's pickup code is on the board, not the KOT.
  EK-5 is mended (Phase 20 Task 25a, ADR-588): under its head the KOT
  says what the board's chip says, a later course by its name (DESSERT),
  ADD-ON for a later send of the same course, nothing for the first; it
  printed COURSE 1 and COURSE 2. Seen on the lab's stand-in printer.
  EC-17 is mended (Phase 20 Task 25b, ADR-589): a party moved after its
  tickets were sent reaches each station's board at once (a note too),
  every ticket not yet served is flagged CHANGED until seen, and each such
  station's printer prints MOVED, "FROM T4 TO T6", of the ticket sent at
  its time, no dishes. Walked in a lab with the till, the kitchen's and
  the bar's boards and their stand-in printers. **Left:** a ticket already
  on the pass shows the new table at once but no CHANGED: the pass marks
  no change of any kind (a void's or a note's neither); its station's
  slip says it. A move flags every ticket still to go, also one whose
  runner already knows the way; at a station that prints and has no
  screen nobody serves, so each move prints a slip there for every ticket
  of the order, eaten or not.
  EK-7 is mended (Phase 20 Task 25c1, ADR-590; Task 25c2, ADR-591): a
  printer switched back on prints its waiting tickets within seconds,
  asked every 3 s whether it answers (the sim's S18: 3.1 s, its next try
  127 s away), not at the end of a backoff that reaches five minutes; a
  kitchen ticket printed 2 minutes or more after it was sent says "LATE:
  SENT 15:15, PRINTED 15:21" under its head (S18's paper); a job put back
  after the server stopped mid-send, or a stuck send swept, prints again
  headed REPEAT ("MAY HAVE PRINTED ALREADY", a ticket "MAKE IT ONCE").
  **Left:** a USB printer (the spooler) is not asked, its jobs keep their
  backoff; after a restart a printer is asked only once a send has failed
  at its door again; a receipt or a Z-report printed late says nothing of
  it (its own time is on it); REPEAT is seen in the queue's tests and the
  layout's, not on a lab's paper (a send cut by a hard stop is a matter
  of milliseconds); a job queued before this build has no head's end and
  prints late unmarked.

- **The e-bill and the Bills list** (ADR-461 to ADR-463, Phase 19 Task
  15d; decided with the human 2026-11-04). **Left out, by choice:** the
  barcode beside the e-bill's QR. A refund at a venue with a public
  address types the invoice number printed above the QR into the Bills
  search. If a venue that scans asks, the search can learn to read the
  e-bill's address a 2D scanner types (`.../order/r/<link>`) and open
  that bill, rather than the barcode coming back. **Kept at 80 bits:**
  the e-bill link (ADR-460, ADR-463). **Fixed in Task 15e (ADR-464):** a
  rounded bill's row and panel in the Bills list show what was paid, as
  its receipt does; seen today's, not a row from before today (tested).
  The register's rail still says "Cash rounding" where the receipt and
  the Bills panel say "Round off".

- **The done drawer** (ADR-455, Phase 19 Task 14b3; 2026-11-04). Seen on
  the demo venue at 1366 and 1024 on a touch screen: Done today in the
  foot, the drawer's 39 tickets with their times, Recall from it with its
  Undo, the drawer closing for it; the foot at 1024 with Change station
  armed, Lock cut to its icon. **Not seen:** the drawer with a mouse (a
  side panel), past a hundred tickets (`more`, tested in neither the
  service nor the screen), the wall display at `/kitchen`, a bump bar's
  keys under the open drawer (they sleep: read in the code, not pressed). **Not done:** the expo's board has no
  drawer; a served ticket cannot be recalled from it (by design).

- **The Expo board** (ADR-454, Phase 19 Task 14b2b2; 2026-11-04). Seen on
  the demo venue at 1366 and 1024, on `/pass` set to the Pass: orders by
  station and state, "Served · Bar", "Served", Undo, an order served off
  the board, the kind kept on the device. **Not seen:** the wall display
  at `/kitchen` listening to the venue's stream (the topic is tested, the
  stream not walked), the chime on something reaching the pass (the
  station's chime, tested there), a page of orders past the first, the
  late reminder on an order. **Not done:** a ticket served from an order
  still being made leaves the card with no sign it went; the keys
  (ADR-450) do not move the Expo board.

- **The expo station** (ADR-453, Phase 19 Task 14b2b1; 2026-11-04). Seen
  on the demo venue at 1366: an expo made on the stations card ("Pass"),
  its row and edit form, the item form and Retire not offering it, the
  till's menu naming its kind, the expo's board read by the API. **Not
  done:** a course held back is not on the expo's board until it is
  fired. **Not seen:** the setup wizard (it
  makes prep stations only, through the seed), the menu import naming an
  expo by code (refused as no such station: tested in the service).

- **Served** (ADR-452, Phase 19 Task 14b2a; 2026-11-04). Seen on the demo
  venue at 1366, through the API: a coffee served off the bar's pass while
  the dosa was made, the dosa served off the kitchen's, the waiter's five
  steps and Served chips, the floor's panel, the history, Unserve.
  **Not done:** nothing on a screen taps Served until the Expo's board
  (14b2b); a ticket served by mistake is back only by the API until then.
  **Not seen:** the till's rail and the course view saying Served (they
  read `servedLines`, tested), the waiter's phone, the guest's order page
  (it reads the domain's progress, where served was already ready).

- **A station's flow** (ADR-451, Phase 19 Task 14b1; 2026-11-04). Seen on
  the demo venue at 1366: the stations card's rows and both switches, a
  new station's following its code, the foot without Skip preparing, a
  ticket readied by its last dish with its Undo, the bar's Ready alone.
  **Not done:** a void that leaves only done dishes does not ready the
  ticket (the cook taps Ready); the keys still cannot reach a dish.
  **Changed for a venue:** a bar screen that had Skip preparing off has it
  on now, and a kitchen screen that had it on has Preparing, as does a
  drinks station coded other than `bar`, until the owner sets the
  station; a Skip preparing kept on a device is left unread. A ticket
  left with every dish done and no dish to tap (its last voided, the
  setting turned on after, a dish on two tickets) waits for Ready. **Not seen:** two screens tapping a ticket's last two dishes at
  once (one transaction each, so one readies it; tested in the domain,
  not on two screens), the setting on the wall display at `/kitchen`.

- **Undo and the keys** (ADR-450, Phase 19 Task 14a2; 2026-11-04). Seen
  on the demo venue at 1366 with a keyboard: the slots, a pick, Start and
  Ready by Enter and Space, Undo back to Preparing, Backspace's recall, one
  tap on the rail's Recall, the slots after a reload. **Not seen:** a real
  bump bar (its keys are a keyboard's; a bar that sends other codes would
  need them mapped), the keys on the wall display at `/kitchen`, a rush of
  toasts stacking (three at most, over the first cards' heads). **Not
  done:** the keys cannot reach a dish (ADR-449's dishes are a tap); a
  recall or an Undo that brings a ticket back New can chime and say New
  for a minute, as a recall did before.

- **A dish done** (ADR-449, Phase 19 Task 14a1; 2026-11-04). Seen on the
  demo venue at 1366: a dish tapped done and back on the board, the
  order's lines and history, the floor's panel reading Ready for it alone.
  **Not done:** the keys and a bump bar cannot reach a dish yet (14a2).
  The ticket readying itself with its last dish is a station's setting
  since ADR-451. **Not seen:** the waiter's phone and the till's rail
  with a dish done (both read `readyLines`, tested), a second display
  taking the tap from the stream, a dish done on the wall display at
  `/kitchen`. **The fit:** a plain dish's row is 48px now; with its row's
  padding trimmed a three-dish ticket stays 319px at 768 (341 at 1080).

- **The board's sounds** (ADR-448, Phase 19 Task 13c2; 2026-11-04). Heard
  through a stand-in `AudioContext` that keeps each note's pitch, since
  headless Chrome has no speaker: the four sounds, one a read, the late
  reminder at once and a minute on, silent with it off. **Not heard:** on
  a speaker, at a pass, over a fan: the knock (740 Hz) and the late notes
  (392 Hz) are a guess at what carries, for the human check. **After the
  upgrade** a display's Late reminder is on: a kitchen running late all
  evening hears it every minute until it turns it off.

- **Each station's minutes** (ADR-447, Phase 19 Task 13c1; 2026-11-04).
  Seen on the demo venue migrated from 61 to 62: the stations card and its
  forms, a refusal, the kitchen set to 1 and 2 minutes and a ticket turning
  Waiting and Late on time, the bar's board at 3 and 6. **After the
  upgrade** the kitchen board times every station at a kitchen's 8 and 15
  (the `bar` at 3 and 6), whatever the venue's late time was: a venue that
  set it for its kitchen sets each station's on the stations card. **Not
  seen:** the wall display at `/kitchen` (it reads the same board), a
  station added with empty minutes coded `bar` (the domain's test has it).

- **A ticket's changes** (ADR-446, Phase 19 Task 13b2; 2026-11-03). Seen
  on the demo venue at 1366 and 1920: a ticket noted after sending and one
  voided after sending, both framed with CHANGED pulsing and the sender in
  their source; a tap quietened one, a reload kept it so. **Not done:** the
  pass rail does not mark a ready ticket that changed; the KOT does not
  print a changed ticket again; a display whose storage is blocked asks
  again after a reload; no chime for a change (Task 13c's). **Not seen:**
  the part of a changed ticket that continues on the next page (its first
  part is framed and closed at the break, at 1024), a guest's phone order
  (no sender), the wall display at
  `/kitchen`. **Shadows:** tokens that were `none` are now `0 0 #0000`; a
  ring beside one of them, invisible before, now shows (the floor's picked
  tile on hover at night, `selectedRing` on an element with `shadow-rest`).

- **A modifier's kind** (ADR-445, Phase 19 Task 13b1; 2026-11-03). Seen
  on the demo venue migrated from schema 60 to 61: a "Leave out" group made
  with kinds, a dosa rung with a removal and an allergy, its line keeping
  them, the board at 1366 and 1920 on night and paper, a voided line's
  alerts gone grey, and the back office's Choices table and group form.
  **After the upgrade** every existing choice is a plain one: "No onion"
  and "Nut allergy" draw red only once the owner marks them in the
  group's form, and a line rung before that stays plain (a line keeps
  what it was rung with). **Not done:** a CSV of choices has no kind column, so an import makes plain choices, to be marked in the form after (the export lists items, not choices, so nothing is lost by it); the till's
  and the guest's choice sheets, the order's rail and the receipt show no
  kind. **Not seen:** a KOT on a printer (its tests replay the bytes: bold,
  capitals, double height), the waiter's and the guest's orders carrying a
  kind (both go through `menu.Ring`, as the till's does).

- **The kitchen card** (ADR-444, Phase 19 Task 13a; 2026-11-03). Seen
  at `/pass` on the demo venue at 1024x768, 1366x768 and 1920x1080, night
  and paper: New, Preparing with its bar, Waiting and Late (late time set
  to 4 minutes), notes, a void, an add-on, a phone order, a nine-line
  ticket continued, Skip preparing's Ready. **The fit still misses the
  plan's numbers**, now by the type, not the chrome: 316px at 768 and 344
  at 1080. 1366 holds 8 while every dish's name holds one line (about
  183px at 24px; "Chocolate brownie" does not, and 12b's walk, with one on
  every other ticket, shows 4); 1024 with the pass and Coming next strips
  holds 3 (6 with neither); 1920 holds 8, not 12. **At 1366** a joined
  table's band ("T4 + T7") and an hour's timer ("1:02:09") wrap the timer
  under the name; the clock it was placed at is hidden there. **Not
  seen:** New's solid mustard in its first minute (the board was opened
  after the tickets came), a ticket from a kiosk, and the card on the wall
  display at `/kitchen`.

- **The kitchen's head, foot and fit** (ADR-443, Phase 19 Task 12b;
  2026-11-03). Seen at `/pass` on the demo venue at 1024x768, 1366x768
  and 1920x1080: the head one row (48, 56) with All day in it, the foot
  one row with the word switches, the pager in the rail and on the strip,
  no stats. **The fit fails**, measured with twelve three-line tickets
  (two lines with a choice): 3 whole at 1024 (target 6), 4 at 1366 (8), 4
  at 1920 (12). The board has 566, 654 and 944px; the card is 423, about
  530 and about 500px. Task 13's card is to bring it to about 280 to
  320px; if it cannot, the numbers drop (tokens.md), not the type. **Not
  seen:** the stale band with Retry now (the server never went away in the
  walk), "Sound off" and "Sound is blocked" in the head and the band, the
  wall display at `/kitchen`, paper, a long station name in the head.

- **The kitchen board** (ADR-442, Phase 19 Task 12a; 2026-11-03). Seen
  as the owner at `/pass` on the demo venue with nineteen tickets (two
  tables of eight lines hours old, a counter order of fourteen lines),
  four started and two on the pass, at 1366x768, 1024x768 and 1920x1080:
  the flow oldest first, T12 continuing into the next column under its
  mark, pages and Oldest, the rail at 300 and 380, the pass strip and
  Coming next's strip at 1024. **Not seen:** a Recall from the rail or the
  strip (two-tap, as before; not tapped in the walk), Start and Mark ready
  moving a card in place, a new ticket past the screen ("4 more · 1 new"),
  Group by table in the flow, the wall display at `/kitchen` (the walk was
  a cook's `/pass`), paper (Night off), a screen reader on the pager, an
  old Android WebView without `box-decoration-break: clone`. **Left out:**
  the fit numbers (Task 12b: at 1024 the board is 392px tall); the done
  drawer (14b). A tab key moving focus to a button in a column past the
  screen scrolls the box without turning the page: a keyboard board is
  14a's.

- **The table's panel** (ADR-441, Phase 19 Task 11b; 2026-11-03). Seen
  on the demo venue at 1366x768 and 1024x768: an ordered table (Preparing
  and Waits for Dessert lines, a line's note, Fire Dessert, Seated in
  red), a paying one (Pay ₹770.00 the primary), one paid and open (Close
  order), one seated with nothing (Send shut, Kitchen None yet), a free
  one and one to clear; More actions open; at 1024 everything in view at
  the foot. **Not seen:** Ready and Served lines (no ticket was bumped in
  the walk; tested), the order's own notes box, Bill printing from here
  (the demo's printer answers nothing; the command is the order screen's),
  Fire tapped, Part tables and Guests left from the new menu, a joined
  party's head, a table with several orders and its chooser by number,
  1920, night, a screen reader on the figures. **Left out:** the tax rows
  (on the payment screen).

- **The floor** (ADR-440, Phase 19 Task 11a; 2026-11-03). Seen on the
  demo venue with every state (one free, five seated, two ordered, one
  paying, two paid, one to clear) at 1024x768, 1366x768 and 1920x1080:
  Inside's eight tables with nothing to scroll; tiles by seats; the
  Terrace's held to their ceilings; Late on every late party; Paid solid
  beside Free on tiles, chips, swatches and bars; the list's six columns
  with Balance at 1024; the waiter's home with Ordered in ink. **Not
  seen:** Wants to order on a tile (no guest phone in the walk; the badge
  is the one the list and the waiter use); Move, Join and Part with the
  new head; a joined party's tiles; a floor of seven columns at 1024;
  night; a screen reader on the two segmented controls. **Left out:** the
  waiter's Paid card is still the green of Free, and its Ordered card,
  now in the `ink` tone, has a white square where the rose one was: an
  outline that reads, not a fill (both Task 19's); All areas scrolls at
  768 when two areas hold five rows between them. Late waits for the open
  orders' `late_after_minutes`: until they are read the floor takes 20,
  as the panel always has.

- **Split: guests as columns** (ADR-439, Phase 19 Task 10; 2026-11-03).
  Seen on the demo venue at 1366x768, 1024x768 and 1920x1080: a ₹610.00
  counter sale split by item three ways with the chai shared (₹23.34,
  ₹23.33, ₹23.33 on the three columns), the Unassigned column emptying,
  Complete split, Guest 1 collected in cash, then Paid · Cash and
  Collected, Next in ink, Waiting, the bar at 36% and the head's "1 of 3
  paid · ₹386.66 still owed"; Change the split opening on Equally; By
  amount with ₹150.00 keyed. Nothing scrolls in any mode at 768 and the
  foot is always in view. The waiter's split on T9 at 1024 and 1366, and
  its arrow back to the bill. **Not seen:** four or more guests at 1024,
  which wrap to a second row with the columns scrolling above the foot; a
  stale split's alert over the columns (tested, not walked); a share taken
  by card or UPI ("Paid · Card"); the strip on the payment tab at 768; a
  split made by guest; night; a screen reader on the bar and the arrow
  keys along the mode. **Left out:** the waiter's own control still says
  "Custom" where the panel it opens says "By amount"; the payment tabs
  keep their pill corners (9a), where tokens.md asks 10px of a button.
  **Known (the review of Task 10):** the arrow on a split in use goes back
  to the order, as the rail's Back always did, and a split lives on this
  screen only, so who has paid is forgotten (the balance is right, and the
  split is made again on Equally). The old foot's Back, to the payment
  tab, is gone: the tabs do that.

- **Tender on one screen** (ADR-437, Phase 19 Task 9a; 2026-11-03).
  Seen on the demo venue, a six-dish counter sale at 1366x768, 1024x768
  and 1920x1080: nothing scrolls, the tabs, amount, quick amounts, tip
  row, pad, change and pay button all in view; "Exact ₹610.00" first;
  ₹700.00 giving "Change ₹90.00" in green; 10% then Custom clearing it;
  Card, UPI, Split and back to Cash; a cash payment completed. **Not
  seen:** a split share in use with its strip (its fit at 768), the unsent
  warning on a table's order with Send now (its fit), a tip that needs a
  manager (its note under the row, the fit at 768), the waiting, refused,
  uncertain and received cards under the tabs, the waiter's bill
  (unchanged), the arrow keys along the tabs, and a screen reader.
  **Left out:** the order column's lines are still "×1" in the old style,
  not the rail's collapsed rows. The split card's own redesign was Task 10's
  (ADR-439).

- **After payment** (ADR-438, Phase 19 Task 9b; 2026-11-03). Seen on the
  demo venue (a receipt printer at an address nothing answers): Fast Cash
  on, receipt none, 8 s: "Pay exact ₹200.00" paying in one tap; the panel
  (Paid · Cash, ₹200.00, Call #0028, Cash, Invoice, No receipt and Print,
  "Next order in 7 s" then 5 s); a "Drawer INV/26-27/000003" job and no
  receipt; Stay stopping the countdown; Print queuing the original and the
  panel then offering Print a copy; at 1024 nothing to scroll. Then Fast
  Cash off, print, 3 s: Change ₹10.00, Print a copy, and the till back on
  the menu by itself. **Not seen:** paper (the receipt, and the drawer
  opening on a real printer: the kick bytes are tested, not heard), a
  table order's countdown and its Next order closing the ticket, a split
  bill's last share with Fast Cash, a card payment with receipt none (no
  drawer job: tested, not walked), the back office card by eye, a screen
  reader on the countdown. Send the e-bill came with Task 15d2b
  (ADR-462); **not walked:** it under No receipt and Print (the demo venue
  prints every receipt), and the sheet's `no_ebill` words in a browser
  (tested in Go and by `failureOf`'s words).
  **Known, from before this task (the review of 9b):** the drawer opens
  with the invoice, when the bill settles, if any cash was taken on the
  order: a split bill's cash share paid before a card share opens the
  drawer only when the card settles it, and its change comes from a shut
  drawer until then. Kicking on each cash payment is its own change.
  An original printed on asking, like a reprint, lists the payments as
  they stand when it prints: a payment voided in between is not on it.

- **Find** (ADR-436, Phase 19 Task 8; 2026-11-03). Seen on the demo
  venue after migration 00060, as the owner at 1366 and 1024: codes set
  through the item API and a taken one refused by name, the tile tags, the
  `/` in the empty field and `/` going to the search, "2 fc" with its hint,
  Enter adding two and keeping the cursor, "3 at" opening the dialog at 3,
  the typed quantity's pill (12, Backspace, Escape), 3 then a tap ringing
  up three, and no price row overflowing at 1024. **Not seen:** the back
  office's Shortcode field by eye and its errors on screen, a retired item
  brought back over a taken code on screen, the waiter's screen with a
  keyboard, a hardware barcode scanner typing into the search (it types
  fast and ends with Enter), key repeat, a screen reader on the pill, and
  1920. **Left out:** the code in the CSV import and export; the code on a
  tile that says "Pick bread".

- **The item dialog** (ADR-435, Phase 19 Task 7; 2026-11-03). Seen on
  the demo venue: Cappuccino and Cold coffee (three groups each) at
  1366x768, 1024x768 and 1920x1080 with nothing to scroll, every option
  48px, the chips' words, the four default quick notes and the course.
  **Not seen:** the waiter's dialog; a required group of several picks; a
  group of more than six options (it would scroll at 768); a venue with no
  courses or one; a line being changed (Save changes); a venue's own quick
  notes edited in the back office and reaching an open till; the back
  office card by eye; a screen reader. **Left out:** the photo and Popular
  in the dialog, by design (the tile has them).

- **The bill before payment** (ADR-434, Phase 19 Task 6c; 2026-11-03).
  Seen on the demo venue: Print shut on an empty order with its reason,
  the toast, Bill printed in the history, the foot at 1366 and 1024 as the
  owner, the waiter's Print bill on a table, the refusal with no receipt
  printer (nothing queued), and a double tap queuing one bill. **Not
  seen:** the paper (the walk's printer is not real): 80mm and 58mm, a
  part-paid table's tenders and "Balance due" (tested in `escpos` and the
  service, not printed), a venue with no tax; Print shut on a held order
  and on a paid one, and the till's foot at 1920. **Left out:** the UPI QR
  with the amount on the bill (Task 15). **Flaky:** `internal/backup`
  failed once in a full `go test ./...` during this task with no test
  named, and passed alone and in two `make check` runs since.

- **The rail's lines** (ADR-433, Phase 19 Task 6b; 2026-11-03). Seen on a
  table's order of eight lines at 1366, 1024 and 1920, a line opened at
  1366 and 1024, Note opening the line's sheet. **Not seen:** a voided or
  comped line in the new row, a line with a discount, Ready on a line, an
  Adding or Not added row, the waiter's rail with a course in the details
  line and "Waits for" beside it, and a screen reader on the open line.

- **The rail's head and foot** (ADR-432, Phase 19 Task 6a; 2026-11-03).
  Seen on the demo venue at 1024, 1366 and 1920 as the owner and at 1024
  and 1366 as a waiter. **Not seen:** a held order's head and foot (the
  Resume band, Save for later shut), an order with an order discount (its
  row and remove button above the summary), a paid order ("Balance",
  "Invoice and close" beside Send), a venue with no tax ("5 items" alone)
  and one with a single tax rate, and a joined party's title on two lines.
  **Left out:** the lines (6b), whose empty state still says "No items
  yet" in the old way. Print is built (6c).

- **The daily order number** (ADR-431, Phase 19 Task 5; 2026-11-03).
  Seen on the demo venue at 1366 and 1024 (the rail head, the open-orders
  sheet, the history title, the bills page and its search) and the kitchen
  at 1920 and 1024, after migration 00059 ran over orders from before it.
  **Not seen:** the waiter's table panel with its number, the audit's Bill
  column, a refund sheet's "Refund #0142?", the number past midnight (the
  trading day is tested in the service, not walked), and two tills opening
  orders at once (tested with twenty racing opens in `internal/db`). **Left
  out:** the number at double size on the KOT (Task 16a; it prints at the
  ticket's normal size now, and on the receipt and the credit note, none of
  them printed on paper yet), the paid panel (Task 9b) and the rail head's
  lead (Task 6); the audit's CSV keeps the `ord_` id. **Flaky,
  not this task's:** `internal/relay`'s
  `TestASlowSinkGetsTheNewestSummaryNotTheMiddleOne` fails about one run in
  five on this machine, at the commit before this task too.

- **The register's tiles** (ADR-430, Phase 19 Task 4; 2026-11-03). Seen
  on a demo venue at 1024, 1366 and 1920 as the owner (mouse, keyboard and
  touch through Chromium's touch events) and at 1024 and 1366 as the
  waiter; the back office's "On the till" card seen saving. **Not seen:**
  the hold on a real tablet's finger (Android's own long press is 400 to
  500 ms: if the browser's menu or a vibration comes first there, the hold
  moves to 350 ms), the tiles with real photos (the walk used three
  generated gradients), a menu of 30 at 1920 (the demo has 18; six columns
  were seen), a screen reader reading a tile, and the category strip
  scrolled by a finger. **Left out:** the item editor's photo field saying
  the till's setting decides whether the till shows it (Task 18a); the
  search's `/` and shortcodes (Task 8); the dialog itself (Task 7).

- **The terminal's header** (ADR-429, Phase 19 Task 3; 2026-11-03). Seen
  on a demo venue at 1024, 1366 and 1920 as a cashier and at 1024 and 1366
  as the owner, with no request, no failed print and the server live.
  **Not seen:** the guest-request pill in mustard and the Not printed pill
  in the new header (no guest request or failed print on the demo venue),
  an offline header (its words and Retry now beside the clock at 1024),
  "Trading day" on the clock after midnight (tested in `headClock`, not
  seen), and the back office's profile box, which changed with the till's.

- **Every screen between two languages** (ADR-427, Phase 19 Task 2a;
  2026-11-03). The values are the second language's (Geist, ink, the
  stone canvas, 12px corners) and the layouts are the first's until each
  screen's task redraws it. What that leaves, by design and for a while:
  every former green primary is ink (the register's 18 round add buttons
  went with Task 4, ADR-430); the old
  roles `attention`, `font-serif`, `font-mono` and `font-script` still
  have about 400 call sites, each rendering in the new values, and about
  100 screen elements still draw their own `rounded-pill` though the kit
  (buttons, toggles, chips, keypad, fields) has the new shapes since Task
  2b (ADR-428); the back office's Menu showed two ink primaries at once
  ("Add new item" in the head, the open item editor's Save) until Task
  18a1 (ADR-474) made Add new item a secondary; the
  dashboard keeps its leaf watermark and icon circles until Task 17; the
  login keeps its poster until Task 21. Seen in Chromium on a demo venue:
  the register and tender at 1366, the register at 1024, the kitchen on
  night at 1024 and 1920, the back office dashboard at 1366; no missing
  face, no blank colour. **Not seen:** the sales charts' six series
  (tested, but the demo venue had no sales to draw), the guest app (its build and
  budget checked, 18 KB of fonts), the waiter screens, the setup wizard,
  a Noto face rendering a real menu in an Indic script, `mez-cloud`'s
  screens (built and checked, not looked at), and the Android app's own
  start page on a tablet (`make android` builds, tests and lints it; the
  page was seen only as a file in Chromium, without the choices the app
  fills in, so the chosen option's ink ring is unseen).

- **The PC's own certificate** (ADR-424, Phase 18 Task 11; 2026-11-03).
  A spike, and nothing built: the LAN is still plain HTTP (ADR-257), for
  the app as for browsers. Seen on the emulator through a throwaway TLS
  front, with a spike build of the app: one pinned answer carries the page,
  `fetch` and the WebSocket; a reboot comes back over HTTPS; a new
  certificate is refused everywhere. **Not seen:** mez serving TLS itself;
  a real tablet; Android other than 13; the proof for a new certificate,
  which is designed and not made. Two of the front's handshakes were
  refused each time the page connected, beside those that went through,
  with nothing failing: speculative connections, it seems, not looked into.

- **The till and the kitchen display as home-screen apps** (ADR-423,
  Phase 18 Task 9; 2026-11-03). Seen in Chromium on a demo venue: both
  manifests read without error, installable at `127.0.0.1`, the kitchen
  display's swapped in at boot. **Not seen:** an iPad (the human's: Add to
  Home Screen over plain HTTP opening full screen, whether Safari takes
  the kitchen's manifest as swapped at boot or only the page's, Guided
  Access and Auto-Lock at Never keeping it there); Android's Chrome over
  plain HTTP, which gives a shortcut rather than an app (not a secure
  context; Android tablets have the app). **Left as is:** a kitchen
  display on paper opens from its icon on the manifest's night before its
  page paints paper; the icons are drawn by hand from the SVGs, again
  when the mark changes.

- **The tablet app updated from the PC** (ADR-422, Phase 18 Task 8b;
  2026-11-02). Seen on the Android 13 emulator, not the device owner,
  with walk builds: two updates taken, the pairing kept; another key's
  package refused; no offer over an order in front. **Not seen:** a real
  tablet; Android 10 to 12, or 14 and on; Play Protect's question with
  no internet; a pinned tablet confirming without the pinning lifted.
  **Left as is:** on an ordinary tablet Android leaves the home screen
  after the update and the person opens mez again (the page says so);
  Google Play Protect asks to scan each new package on a Play tablet
  (More details, Install without scanning); a package that failed to
  fetch is asked for again at the next half hour; an offer nobody
  answers goes back to mez after two minutes untouched and comes again
  four hours later. 8c (2026-11-02): a kiosk updates itself after ten
  quiet minutes and starts itself again, locked, seen twice on the
  emulator. **Not seen there:** a real kiosk; Android 14 and on, where
  a device owner's starting itself from the receiver is not tried (if it
  is refused, mez as the tablet's home should still come back: unseen);
  a kitchen display's kiosk between services (its board empty 30 minutes,
  then ten quiet).

- **The tablet app's quiet moment** (ADR-422, Phase 18 Task 8a;
  2026-11-02). Seen in Chromium against a demo venue, the page's clock
  moved on by Playwright: the lock screen, a blank ticket and an empty
  kitchen board quiet after two minutes untouched; an order in front, the
  pay screen, the paid panel, the drawer count and a board with tickets
  (made or on the pass) never. **Not seen:** a payment whose answer was
  lost holding it (in the tests only: a lost answer is not easily made on
  a LAN); the waiter's frame (the same pay page and ticket book); a real
  tablet asking it, which is 8b's. **Left as is:** a float typed on the
  open-shift screen and left two minutes is not held; a kitchen display
  is quiet only 30 minutes after its last dish (the pass keeps it for
  recall); a screen added later that holds what a restart would lose must
  hold the page itself (`useQuietHold`).

- **The tablet app served by the PC** (ADR-421, Phase 18 Task 7a;
  2026-11-02). Seen with the app's debug build put in place by hand: the
  package, its version and a till's pairing code carrying its QR, and the
  same server built without it saying so. 7b (2026-11-02): the release
  build signed with a throwaway key, carried by `make dist` and served,
  installed on the emulator and paired. 7c (2026-11-02): the Devices
  page offering it, seen at both sizes with and without the app; the
  emulator, its name lookups sent nowhere, downloading it from the PC,
  installing and pairing. **Not yet:** the release workflow run (no key,
  no tag since); a real tablet, its own camera turning code 1 into the
  address (the emulator's cannot), and Android 10 to 12 or 14 and on;
  Chrome's words on another version. **Left as is:** a tablet that ever had a
  debug build (a developer's) must uninstall it, and pair again, to take a
  release: Android refuses the other key's package; a release made before
  the human's key exists carries no app, and says so in its notes. **Left as is:** a
  slow download keeps its connection as long as it takes, as any page
  does on the venue's network.

- **The tablet locked to mez** (ADR-420, Phase 18 Task 6b; 2026-11-02).
  Seen on an Android 13 tablet emulator: pinned when not the device owner;
  as the device owner, Home, Recents and the shade staying in mez, a reboot
  and a reinstall landing in the till locked, the Wi-Fi panel inside the
  lock, "Leave mez" to the tablet's launcher and Home back to the till
  locked, "Release it" undoing the kiosk. **Not seen:** a real tablet;
  Android 10 to 12, or 14 and on; a pinned tablet's reboot; the Wi-Fi panel
  joining another network; the kitchen display locked; "Leave mez" on a
  pinned tablet, or on one with no home app but mez; Android 17's local
  network grant. **Left as is:** while the PC does not answer, "Pair again"
  needs no PIN, and Android's Wi-Fi panel has its own way into Settings
  (less a factory reset, safe mode and a new user), let run in the lock
  while the panel is open (ADR-420's Cost); a kiosk takes a
  computer once (`adb shell dpm set-device-owner`), and its steps are in
  `hardware.md`, "Keeping it in mez" (Task 10). **Since ADR-744
  (2026-12-22)** a tablet that is not a kiosk is not asked to pin; one
  pinned by hand stays unpinned after the way out. A kiosk locks again as
  it should.

- **The tablet app's way out** (ADR-419, Phase 18 Task 6a; 2026-11-02).
  Seen on an Android 13 tablet emulator, two fingers through its gRPC
  controller: the owner alone listed, a wrong PIN refused, her PIN opening
  Android's settings and Back returning to the till, the PC down saying
  so. **Not seen:** a real tablet's two fingers; Android 17; the kitchen
  display; the lockout's words. **Left as is:** as made, only the owner
  may let a tablet out (a manager's role is given "Pair and remove
  devices" in the back office); the way out needs the PC.

- **The tablet app finding its PC by itself** (ADR-418, Phase 18 Task 5c;
  2026-11-02). Seen on an Android 13 tablet emulator, its question passed
  to the real announcer by a relay on the PC: the till followed the PC to
  a new address with nobody touching it; an impostor answering `mez.local`
  refused with the screen untouched and left alone after; from "Can't
  reach the mez PC" at start to the till at the PC's new address; after a
  review, the till followed the PC 38 s after it moved (two missed ticks).
  The query itself run on the PC against the real announcer. **Not seen:**
  a real tablet on a venue's wifi (an access point that filters multicast,
  or isolates clients, would stop it: then "Pair again"); Android 17; the
  kitchen display; a renderer lost mid-carry. **Left as is:** a health
  request every 15 s per tablet while the till shows; a tablet whose PC
  never named its venue does not look; a tablet that loses power while
  WebView's storage is unwritten can lose its pairing (seen with the
  emulator killed hard: LevelDB drops the rest of a damaged block); a
  device on the venue's subnet flooding `mez.local` answers can keep the
  real PC out of the four asked, so the tablet does not follow by itself
  ("Pair again" still does): the fix, when wanted, is to set aside
  addresses whose health fails too, so later ticks reach further.

- **The tablet app's proof before a carry** (ADR-417, Phase 18 Task 5b;
  2026-11-02). Seen on an Android 13 tablet emulator: an impostor
  answering health with the venue's id given nothing; the real PC at a
  new LAN address proven and carried to; a proof across the emulator's
  NAT refused. **Not seen:** a real tablet; the kitchen display; a carry
  given up at its ten seconds. **Left as is:** a NAT or port forward
  between tablet and PC defeats the proof (no carry, pair again); an
  address typed as `mez.local` is not carried to; an impostor asked
  learns the device's public id; whoever holds a copy of the database (a
  backup, the mez Cloud mirror's) holds the proof's keys (ADR-417's Cost).

- **The tablet app's pairing carried to a new address** (ADR-416, Phase 18
  Task 5a; 2026-11-02). Seen on an Android 13 tablet emulator: a till
  paired and signed in, its PC moved to another address, "Pair again",
  the new address typed: the till at its sign-in screen as the same
  device, no code (twice, the second time to a port never opened, after
  the venue was learned from the till's page opening); another venue's
  mez given nothing. **Not seen:** the kitchen display's carry (its
  station and board settings with it); a scanned link carried (the same
  path as typed); a renderer lost mid-carry; the five-second give-up; a
  real tablet; Android 17. **Left as is:** a move signs the staff out; "Pair again"'s question still
  says to pair again from the Devices page, where the same venue's PC now
  needs no code (Task 10's words); a venue made by `mez setup` while the
  server runs is named by health only from its next start; the venue's id
  is no proof of the venue (ADR-417 adds the proof, 5b).

- **The tablet app's scanner** (ADR-415, Phase 18 Task 4b; 2026-11-02).
  Seen on an Android 13 tablet emulator whose back camera was fed a QR
  picture drawn by mez's own encoder: a kitchen display and a till paired
  by scanning, the camera refused (the words, Open Settings), a QR that is
  not mez's refused with the network words. **Not seen:** a real tablet's
  camera (focus, glare off the PC's screen, a front camera on a stand); the
  Devices page's own QR on a screen (the emulator cannot reach the PC's LAN
  address here, so the picture carried `10.0.2.2`); Android 17 since 4a;
  the tablet turned while it scans; a camera that stops drawing (the
  8-second check did not fire on the emulator, whose frames flowed).
  **Left as is:** the emulator's picture camera shows part of the
  picture, stretched, and stalls with a second stream: the code is placed
  in the picture by trial (`poster.sh` in the session's scratch, ADR-415).

- **The tablet app's address** (ADR-414, Phase 18 Task 4a; 2026-11-02).
  Seen on an Android 13 tablet emulator: "Pair this tablet" on first run,
  every refusal's words, an address refused while mez was stopped and at a
  port where something else answered, a till paired by typing its address
  then the code, a kitchen display by typing its address with the code,
  the kept address opened on the next start, "Pair again" asking first.
  Seen on Android 17 before the health check was added: the address first,
  then the local network page, the code held across Android's prompt.
  **Not seen:** Android 17 since the health check; `mez.local` (the
  emulator cannot resolve it); a real tablet; a debug build seeded with
  `-PmezUrl` after "Pair again". **Left as is:** typing is the only way in
  until 4b brings the camera; a code is lost if the app is closed while
  Android 17's prompt is up (typed again on mez's pairing screen); an
  address is refused while the PC is off.

- **The tablet that stays a till** (ADR-413, Phase 18 Task 3; 2026-11-02).
  Seen on an Android 13 tablet emulator: full screen, the bars back by a
  swipe and gone again, `KEEP_SCREEN_ON`, Back between the PC's pages and
  never out of the app, the till's layout unmoved at 130% font size, "Can't
  reach the mez PC" and the till back by itself, a renderer crashed once
  (back at the till's PIN screen) and twice ("The screen stopped", Try
  again), the kitchen chime after a reload with no tap (one ring, the app's
  audio stream started), `confirm()` as Android's dialog, a link to the
  internet refused. **Not seen:** any real tablet, its speaker, and a
  maker's Android that may keep its bars or word Back otherwise; Android 17
  since these changes (the permission's pages are as Task 2 left them);
  Android taking the renderer for memory rather than a crash (the same
  path, `didCrash` false); a pinch (zoom is off in the settings, not
  tried). **Left as is:** a renderer death signs the person out, as a
  reload of a browser tab does not; any WebView error but the four "no
  answer" ones keeps WebView's own error page; the back office in the app
  opens no file chooser (CSV import, an item's photo) and follows no link
  off the PC.

- **The tablet app's shell** (ADR-412, Phase 18 Task 2; 2026-11-02). Seen on
  an Android 13 tablet emulator: paired, signed in, a shift opened, an order
  sent. Seen on an Android 17 emulator: the local network page, Android's
  prompt, both refusals, Open Settings, and Allow opening the till. Not seen:
  any real tablet; Android 10 to 12 and 14 to 16; Settings walked to Allow
  (Android's Settings app crashes on that emulator, ADR-412); a maker's
  Settings, which may not say "Permissions" and "Nearby devices". What it left
  for Task 3 is done (ADR-413). A release build shows "No mez
  PC yet" until Task 4. Seen in passing on the till, not the app's: with
  the keyboard up (about 420 tall), Open the shift's action bar sits over
  its denominations, as in any tablet browser.

- **The audit re-run** (Phase 17 Task 33; 2026-11-01). Broken, found by it:
  a refund's approval opened scrolled with the cashier chosen (TBS-21,
  TILL-26, mended by ADR-570); a percentage discount was keyed from the right and its approval
  did not restate it (TILL-25, mended by ADR-569). 55 more, and what each screen still owes
  of the first audit, are in `docs/design/ui-audit-2026-10-31.md`,
  "Re-run, 2026-11-01", with what the re-run did not see. TBS-20, every
  waiter payment ending on "Maximum call stack size exceeded", is fixed
  (2026-11-01, `unsettledHold`); it is in the v0.2.0-beta.1 installer and
  the untagged one of 2026-10-31, not in those built after the fix.

- **The terminal in parts** (ADR-408, Phase 17 Task 32; 2026-11-01). Seen in
  a scripted Chromium on a demo venue at 1366 and 1024: the till's boot (its
  own files, then the warm about 100 ms later); with every script fetch
  blocked after the warm, opening the shift, the pay screen, the day's close
  and the Z-report route, with no fetch tried; the kitchen display, its
  station picker and its board, fetching only its four files across a
  reload; a waiter's home whose file was blocked before the warm and on
  opening, showing the region's error inside the shell, no loop, and both
  Try again (a second on, a fresh fetch) and Reload bringing it back, the
  session kept. **Not seen:** a waiter's table and
  shift summary, and the cook's board on a till, drawn (their files were
  fetched by the warm); the 300 ms fallback where a browser has no idle
  callback (older Safari); a real upgrade under an open till (the blocked
  fetches stand in for it); Try again in a browser that keeps a failed
  module fetch (Chromium does not). **Left as is:** the back office is still
  one 652 KB file.

- **One casing** (ADR-407, Phase 17 Task 31d; 2026-11-01). Seen in a
  scripted Chromium on a demo venue at 1366 and 1024: the sign-in screen's
  "Staff login", the register's "All items" and "Send to kitchen", the pay
  screen's "Split bill", "Back to order" and "Add discount", the floor's
  "Floor plan", "Table list" and "All areas", the back office's "Add new
  item" and "Sales reports". **Not seen:** the waiter's screens ("Active
  orders", "New order", "Order status", "Group by course", "Add item"), the
  kitchen's "New orders" and the item reports' head. **Left as is:** the
  brand's script lines in Title Case, as display art; a label in a string
  that is not drawn as JSX text (an aria-label, a toast) is not judged by
  the test.

- **One keypad, one input, one switch, one pill** (ADR-406, Phase 17 Task
  31c; 2026-11-01). Seen in a scripted Chromium on a demo venue at 1366 and
  1024: the sign-in keypad on the kit's NumPad, keys 54px at 768 tall with
  32px digits, a tap and a typed key counting two digits not three, delete,
  six digits and Login signing in; the till's areas at 48px, the chosen one
  terracotta; a role's 22 permission switches as rows. **Not seen:** the
  kitchen board's switches; the till's fields (a line's note, the day's
  close, closing stock, a payment's reference, the float count, a waiter's
  collect) in their kit look; the action pills now Buttons (the kitchen's
  Back and Lock, Retry now, Pick a table, the waiter's Back and Active
  Orders, More). **Left as is:** a role's name field shows the name as
  stored, "cashier", while everywhere else reads "Cashier".

- **No class that renders nothing, and the kit's strokes** (ADR-405, Phase 17
  Task 31b; 2026-11-01). Seen in a scripted Chromium on a demo venue: the
  lock screen's tagline at 11px, 700, `.16em`; the till drawing only 1.75
  and 2.25 strokes. The class check passes on every build with 1009 classes
  in the built CSS, and named the seven it was written for before they were
  mended. **Not seen:** the setup wizard's tagline, the pay screen's, the
  kitchen board's icons and the QR codes without `bg-white` (the SVG paints
  its own white). **Left as is:** a class built from a template
  (`text-${tone}`) is not judged by the check.

- **The back office's rows, heads and drawer** (ADR-404, Phase 17 Task 31a;
  2026-11-01). Seen in a scripted Chromium on a demo venue at 1366 and 1024:
  the staff rows named as the person and described by the hint, the shown
  one `aria-current`, a chevron on each; Add staff on "Choose a role",
  refused without one; the menu list's 18 rows with no tile and no Active;
  "Menu" and "Staff" as heads; Add a table terracotta; at 600 wide, the
  drawer's Close taking focus and Close and Escape giving it back to the
  menu button. **Not seen:** a menu where some items have photos (the room
  kept for the rest); the dashboard's head for a role that opens nothing;
  "That is not yours to open".

- **One focus rule, one field rule, arrows in every group** (ADR-403, Phase 17
  Task 30; 2026-11-01). Seen in a scripted Chromium at 1024x768 and
  1366x768 on a demo venue: a till button's focus, a 3px terracotta
  outline; a field's, the green halo; a picked table's green ring inside
  its edge beside a focused table's outline; the venue form's fields
  described by their hints, and a refused one by its error with
  `aria-invalid`; Right on the item window's Size, the pay screen's
  payment method and Left on Settings' tax profile, each moving the choice
  and the one tab stop with it; the floor editor's grid, one tab stop of 96,
  Right, Down and End moving between cells; "Online" alone the live region.
  **Not seen:** the pairing window's "By name" and "Also at" sentences
  (the walk's server listened on loopback, so it had no addresses to list;
  the change is their class, `text-sm`); the kitchen's On/Off label; focus
  at night (the token is mustard there); a read-only floor grid passing
  over its empty cells (tested by `gridStep`); the guest's choice groups
  with arrows (the same helper).

- **Error boundaries, told to the server's log** (ADR-402, Phase 17 Task 29;
  2026-10-31). Seen in a scripted Chromium at 1024x768 and 1366x768 on the
  composition venue of Task 28, each part made to throw by bending the
  server's answers in flight (a list sent as a number): the till's rail in
  its own column with the menu still ringing up, and mended by Try again
  once the answers were right; the pay screen's fallback under the till's
  header; a back office route inside the shell, mended by Try again; the
  import window's fallback, closed by its Close. Each reached `logs/mez.log`
  once, as "a screen failed to draw". **Not seen:** the page-size fallback
  behind the gate (lock, pair, the kitchen's pass) and at the root; a Sheet's
  fallback (the same component as Modal's); the kitchen display reporting as
  `kitchen`. **Left out:** the guest's app does not report (no device token;
  ADR-402); a stack is the production bundle's minified names.

- **The GST composition scheme** (ADR-401, Phase 17 Task 28; 2026-10-31).
  Seen in a scripted Chromium at 1024x768 and 1366x768 on a venue set up by
  the wizard under it: the wizard's five tax cards, no "Menu prices"; the
  tax card's line and GSTIN; its "No tax" class; a file with Tax class,
  Station and Course blank imported whole; a cash sale whose slip reads
  GSTIN, BILL OF SUPPLY, the rule's line, no tax lines. **Not seen:** the
  printed bill, its duplicate and the bill before payment (tested as laid
  out, at 80mm and 58mm); a credit note (tested); the guest's receipt
  (tested by its words). **Left as is:** the till's own order panel shows
  "Tax ₹0.00" under the composition scheme, as under No tax; moving from
  the composition scheme to GST leaves items on "No tax", exempt, so they
  sell without GST until moved, and Settings lists items without an HSN
  then but not items on an exempt class.

- **A new venue's station and course, and the import's word for their lack**
  (ADR-400; 2026-10-31, out of phase). Tested in Go: first run, the wizard's
  POST /api/v1/setup and `mez setup` each make a Kitchen and course 1, Main;
  the demo does not; the import says a missing tax class, station or course
  once, as "The file". Seen in a scripted Chromium at 1366x768 on a venue
  from `mez setup`: Stations and courses lists Kitchen and Main, and a file
  with Station and Course blank is told only "The file | Tax class | This
  venue has no tax class yet..." beside its one row's own price. **Not
  seen:** the wizard's venue by eye (tested over HTTP). Venues set up before
  it are not given one: their owner adds them under Menu, Stations and
  courses.

- **The back office for a venue with nothing in it yet** (ADR-399, Phase 17
  Task 27; 2026-10-31). Seen in a scripted Chromium at 1366x768 on the
  empty venue from Task 26's walk, paired as a till: the dashboard's backup
  band ("Nothing is being backed up..." and Set up the backup) and "No
  ingredients tracked. Add what you keep, in Inventory."; Inventory's empty
  card with Add ingredient; Z-reports' empty card with Open the till; Add a
  printer's "What it prints" on Receipts, and the new printer printing
  them; Devices' and the floor's mez Cloud lines; Settings' Off chip in the
  warning tone. On a demo venue (`mez setup -demo-menu`): 36 recipes, each
  "No ingredients tracked". **Not seen:** Printers' empty card and its
  button (the walk's venue had a retired printer, so its list was not
  empty); the danger band for a failing backup (tested); a printer set to a
  station's tickets, and a failure to set one (tested by their logic only);
  the reworded Devices and Z-reports lines after their last change (tested
  as words).

- **Setup says what happened, offers the name, ends on the menu** (ADR-398,
  Phase 17 Task 26; 2026-10-31). Seen in a scripted Chromium on two fresh
  venues at 1366x768, the device step at 1024 too: the time zone chosen as
  "Kolkata · India Standard Time (GMT+5:30)" of 419; the tax cards with
  their dots; "Searched this network and this computer's own printers."; a
  test page sent to a stand-in printer (a socket on port 9100), then
  "Nothing came out, skip" to the Cloud step with Printer marked Skipped;
  Cloud skipped and marked so; `mez.local:7792` first, "Or by number" and
  192.168.29.211 under it; "Add your menu" landing on the back office's
  Menu, signed in as the owner. **Not seen:** a tablet opening
  `mez.local` (ADR-379's own walk); the name with no numbered address; the
  zone list in a browser that cannot list zones (the typed field, tested
  by type only); mez-cloud's PaymentLink with the dot (its build reads
  `fields.tsx`; not built here).

- **The venue's menu, light on 3G** (ADR-397, Phase 17 Task 25;
  2026-10-31). Seen in a scripted Chromium: at 360 and 390, the landing's
  "Welcome to Corner Cafe", the bar's "Corner Cafe" and a made-up long
  name cut short beside the table's pill, "Ordering by mez" under the
  button and the dishes, the tab titled "Corner Cafe"; the phone fetching
  only `fraunces-600` and `dm-sans-14` for the landing and the menu, and
  Archivo once the sheet opened; the landing at 1366; the till at 1366
  still fetching the variable Fraunces and DM Sans. **Not seen:** the
  landing to collect (the same code, its own words); the preload's gain on
  a throttled 3G link (not measured); a venue with no name (setup requires
  one). Left: a venue cannot yet put its own line on the landing.

- **The guest's phone: edges, thumb, and words** (ADR-396, Phase 17 Task
  24; 2026-10-31). Seen in a scripted Chromium: at 360 and 390, "2 in cart"
  beside a card's price, + Add in the tint, "Gluten free" muted; the sheet's
  "Add · ₹2,280.00" beside the count at twelve, and a made-up long "Choose
  ..." ending in an ellipsis with the count in place; the cart's 48px Clear
  and "Tap again to clear" with the count stepped aside; "Place order",
  "Start ordering". With a 34px home bar faked through the DevTools
  protocol, View cart 34px clear and the sheet's Add 51px. The landing at
  768, 1366 and 1920 with its button 32px under the card. **Not seen:** a
  real iPhone (the insets were Chromium's override); a phone on its side,
  where the sheet pads by the notch's inset; the terminal's and back
  office's sheets since (no insets there, so no change by construction).

- **The guest's order tells the truth** (ADR-395, Phase 17 Task 23;
  2026-10-31). Seen in a scripted Chromium at 390x844: "Placed at 6:24 PM ·
  just now"; the strip at the top of the menu after scrolling; a request
  declined at the till read "This order was not accepted" on the phone, and
  Put these back in my cart brought the Upma back; "We can't reach the venue
  right now..." after thirty seconds of checks refused, and "The venue no
  longer has this order..." on a made-up not found. **Not seen:** the
  five-minute nudge (tested); a cancelled order's way back (the same
  button). Left: the nudge's five minutes is fixed, not the venue's.

- **One set of table words; follow-ups that say what happened** (ADR-394,
  Phase 17 Task 22b; 2026-10-31). Seen in a scripted Chromium at 1024x768:
  the Tables screen's line and bars agreeing (8 tables, 5 free, 1 ordered,
  1 paid, 1 to clear in Inside); Seat and order the free table's primary;
  a guest's request accepted, the sheet closed and "Table T8: sent to the
  kitchen."; the paid step's "No receipt printed: this venue has no
  receipt printer..." on the demo venue; the waiter's home in the till's
  words, T5 Paid, T8 "No guest count". **Not seen:** a receipt that printed
  (the demo venue has no receipt printer; tested); a request declined in the
  browser (tested by its words).

- **The till's words** (ADR-393, Phase 17 Task 22a; 2026-10-31). Seen in a
  scripted Chromium at 1366x768: "Tap your name first." from a key before a
  name; the pill **Till**; a dish card's name read first; "More actions, 12
  open orders" and the menu's **Open orders**, **This order's history**,
  **Today's orders**; the open orders sheet's "Opened 8:48 AM"; the tender's
  head "5:48 PM · Masala dosa"; "Guest pays by UPI"; "Paid for
  INV/26-27/000005"; Today's orders' title; **Close the day** in the profile
  menu. **Not seen:** "Send to Kitchen" on an empty table order (tested); the
  waiter's tablet, which keeps its own **Orders** tile (its place is its own
  orders). Left: a short daily order number, which the server does not have.

- **The kitchen display says what changed** (ADR-392, Phase 17 Task 21;
  2026-10-31). Seen in a scripted Chromium at 1366x768: a second send of a
  counter order marked Add-on; a line voided on the till (reason, Arjun's
  PIN) on the kitchen's board 248 ms later, struck with a Void chip; the
  foot's Sound and Skip preparing switches, and Skip preparing's one tap to
  the pass; the station picker on /pass staying on ink; timers ticking.
  **Not seen:** a later course's chip (the demo menu sends no course 2;
  tested in vitest); the void chime, heard. Left: a void of a line never sent,
  and a note on a sent line, name no station and reach the board at its
  20-second read; a ticket whose only line is voided stays in New Orders with
  Start preparing.

- **The kitchen display, heard and trusted** (ADR-391, Phase 17 Task 20;
  2026-10-31). Seen in a scripted Chromium at 1366x768: a ticket sent from
  the till arriving as new, with "1 new below" in a full New Orders; Recall
  and Change station asking for a second tap, and Recall's resetting after
  4 s; the brick band 13 s after the demo server was stopped; the 2px edges
  on night. The sound band seen only with Chrome's rule emulated in the page
  (headless Chromium plays sound without a tap), and gone at a tap on the
  board. **Not heard:** the chime itself, louder and twice, on a real
  kitchen screen; **not seen:** a double tap held by the 700 ms rule (tested
  in vitest), the failure words on screen (tested). Left: "1 new below"
  covers the foot of the column's last card while it shows.

- **Sold out without a fade; the warning toast as a chip** (ADR-390, Phase
  17 Task 19; 2026-10-31). Seen in a scripted Chromium with two demo dishes
  sold out: the till's cards at 1024 (opacity 1, the well's fill, the chip,
  no "+"), the guest's cards at 390, and a warning toast at 1366 in the
  chip's fill with a 1px border (the menu's refusal made up by the walk).
  **Not seen:** the item modal and search results on the till with a
  sold-out dish (the same card); the guest's item sheet for one.

- **Diet marks by shape** (ADR-389, Phase 17 Task 18; 2026-10-31). Seen in a
  scripted Chromium with two demo dishes marked non-veg: the till's cards at
  1024 (triangles and dots, "GF" beside the wheat) and the guest's menu at
  390. **Not seen:** the till's line rail and item modal, the guest's cart
  and the back office's item sales, which draw the same component.

- **The quiet inks and terracotta text** (ADR-388, Phase 17 Task 17;
  2026-10-31). Seen in a scripted Chromium: muted and faint rendering as
  `#6E6359` on the dashboard at 1920x1080 and the till's pay screen at
  1024x768; the key line at the sidebar's foot at 1920x1080 and not at
  1366x768, where each letter's hover says it; the deeper terracotta on the
  dashboard's links. **Not seen:** mez-cloud's account area with the new
  inks (it is built from this checkout's tokens.css; build it there); the
  night surface, which is unchanged and unchecked against AA. Left: muted
  and faint are one colour on paper, so the small-caps metadata is no
  lighter than a note.

- **No silent loss of work** (ADR-387, Phase 17 Task 16; 2026-10-31). Seen
  in a scripted Chromium at 1366: an item's unsaved name asked about on
  another item (Keep editing kept it), on the sidebar (Escape stayed) and on
  `g d` (Leave went to the dashboard); a group's Retire asked "3 items stop
  offering it"; an item retired from its editor and brought back by the
  toast's Undo; Settings' "Save venue details" and "Save phone payments",
  and the sidebar asking on a venue draft; an area with tables in service
  told so, with Close; a table's Retire asked with its QR code. At 1024 on
  the till, a typed order note kept after a tap on the scrim, and closed by
  Escape. **Not seen:** Sign out asking; the approval and line sheets (the
  same prop); the drawer under 768px; the browser's prompt on closing the
  tab, now the shell's. Left: forms outside Settings and the item editor (a
  stock count, a recipe, a role's permissions) do not hold drafts with the
  guard yet; the Undo toast covers the foot of the screen for 8 seconds.

- **Tax words that match the venue** (ADR-386, Phase 17 Task 15;
  2026-10-31). Seen in a scripted Chromium on the demo venue (GST): with
  prices that hold the tax, the cart and the order placed at 390 say
  "Prices include any taxes." and the till's requests at 1024 and 1366 "1
  dish"; with `tax.pricing` exclusive, "Before tax, which is added on the
  bill." and "1 dish, before tax"; a paid table's receipt at 390 says
  "GSTIN 29ABCDE1234F1Z5". **Not seen:** the words to collect ("added
  before you pay", "which was in what you paid", "To pay, with tax"),
  which need a payment gateway (tested in vitest and the API's tests); a
  VAT venue's "VAT number" (tested); the landing where the venue's taxes
  cannot be read (tested in Go: it opens and says "before tax"). Left: the
  menu's prices themselves say nothing of tax.

- **One venue clock** (ADR-385, Phase 17 Task 14; 2026-10-31). Seen in a
  scripted Chromium: the back office's bar at 1366 ("Sat, 31 Oct 2026 ·
  12:24 PM"), at a faked 1:05 AM ("Trading day 31 Oct · 1:05 AM") and on a
  390 phone ("31 Oct"); Sales, Audit, Staff, Devices, Printers, Z-reports
  and a report with no ISO date left on screen but the exports' file
  names; close of day's rail at 1024 and 1366 with the trading day and
  "Opened 12:25 PM" and no shift id. **Not seen:** a venue with a day
  start other than 04:00 (tested: the ranges, the heatmap's order and the
  notes follow it); a laptop set to another zone (tested in the clock's
  own tests). Left: the mirror note, the kitchen board's clock and the
  sales heatmap's hour labels keep 24-hour times; a back office opened
  straight onto Sales before the venue is read takes its first range on
  the device's clock.

- **Close of day says what is open; the Z-report what it carried**
  (ADR-384, Phase 17 Task 13; 2026-10-31). Seen in a scripted Chromium at
  1024x768 and 1366x768: the note over the counter with a saved counter
  order and an unpaid T3 open (a paid T5 rightly left out), See open orders
  landing on Orders' Open tab with both, the confirm's line, and Z-report 1
  saying "Open orders carried 2 · ₹250.00 to pay" in the report and its
  slip. **Not seen:** the printed slip on paper (tested in Go: "Open orders
  carried (2)" at the foot of SALES on 80 and 58 mm); the back office's
  Z-report, which is the same view; the line when the day's list cannot be
  read. Left out: the owner's WhatsApp close-of-day message, the CSV
  exports and the X-report do not carry the figure.

- **A counter sale sent and closed by its settling payment; a paid table
  reads Paid** (ADR-383, Phase 17 Tasks 2 and 3; 2026-10-31). Seen in a
  scripted Chromium: a takeaway paid in cash without Send reached the
  kitchen board, the paid panel stayed until Next order, Order History
  said Paid, a table paid at the till read Paid on the floor and on the
  waiter's home, and a table's unsent lines showed the warning and Send
  now. **Not seen:** a counter sale split in shares (the last share is the
  one that sends and closes); card and UPI waits ending in Mark as paid;
  a till still on the old bundle pressing New Order after the payment
  (tested in Go: the close is answered as done); the paid panel left by
  Back to Order or a nav pill (the order is let go, and the register
  starts afresh). Left over: the waiter's bill (T05) does not warn of
  unsent lines yet; a table's ticket paid in full still waits for Next
  order or Close order to become To clear, by design (ADR-372).

- **Phase 17's device-fit pass** (Tasks 4 to 12, ADR-381, ADR-382;
  2026-10-31). Seen in a scripted Chromium at 1024x768, 1366x768 and
  1920x1080: the lock, open shift, register and its rail, the item modal,
  tender (cash and change in the foot), split by item, the paid step,
  Orders and the order panel, refund, Tables, the waiter's home and order,
  close of day, the kitchen board, the back office's menu, item editor
  (sticky save), floor (chosen table beside the grid) and the setup
  wizard. **Not seen:** the kitchen board with many tickets, a late one,
  notes (the new "Note:" box), courses, a void and the "+N more" All day
  strip; the waiter's Confirm and send through to the bill; a guest's
  table request with the new top toasts; the lock's session-ended notice
  at 1024 (it adds about 50px and pushes the footer below the fold, the pad
  stays); paging of profiles (needs 6 staff at 1366, 9 at 1024); touch on
  a real tablet; a real kitchen screen at two metres. Left over:
  - The waiter's order bar at 1024 can overflow by about 70px when a
    table-requests pill also shows in the header; the guests pill could
    become an icon below xl.
  - `sales/SalesScreen.tsx` keeps a `minmax(0,29rem)` column: no width
    token holds the category ring's legend at 1366. Needs a token or a
    decision.
  - The order panel's title breaks an invoice number across two lines at
    1024 ("INV/26-" / "27/000001"); Orders' search placeholder is cut.
  - ~~The register's sidebar still truncates "Tea and co..." at 1024.~~ Seen
    whole in the category strip at 1024 (Phase 19 Task 4, ADR-430).
  - The kitchen board's ink is now the default; `index.html` still says
    `data-surface="paper"`, so a parchment frame can show for an instant
    before the script runs.

- **The 2026-10-24 stability audit and the venue PC's three complaints**
  (ADR-366 to ADR-370). Built, tested in Go and vitest, **not yet seen on a
  venue PC or in a browser**: the human walks, on the installed PC, a
  restart and the shortcut (the till opens by itself within a minute;
  `mez service status` says running), the shortcut with the service
  stopped (`mez service stop` as administrator, then the shortcut, with no
  prompt), `mez.exe` double-clicked (the till, not a console), Pair a
  device (the address and QR code beside the code; a phone scanning it
  lands paired), and a tablet on a wifi Windows calls Public reaching the
  till. **Done on 2026-10-25 at the human's word** (ADR-372 to ADR-375,
  none seen in a browser or on a venue PC): a paid, invoiced ticket rolls
  when the party orders again; `discount.removed`, with a cross on the
  till's order discounts; an order carries the taxes it opened under; the
  shift close projects the day once; the Windows service reports
  checkpoints while it stops and has a minute at shutdown; idempotency keys
  pruned daily, the rate limiter capped, the event log quieter. To walk: a
  prepaid table ordering twice (the second round's ticket is new, the
  first closed); a 200 discount on a 440 bill, void one line (refused),
  remove the discount with a PIN, void it (allowed); flip prices to
  inclusive with a ticket open and see its total unchanged while a new
  ticket's differs; `shutdown /s` on the venue PC with the event log's
  "mez stopped." after it. **Done on 2026-10-26 at the human's word**
  (ADR-376 to ADR-379, none seen in a browser or on a venue PC): a stuck
  print job requeues itself; a waiter's new ticket at a paid table rolls
  it; the waiter's bill keeps a lost payment across a reload; retries
  replay under the same key on the till and the kitchen; the orders sheet
  says when its read failed; cash rounds once, at the end, to the venue's
  step; a shift's cash sales are kept as they happen; the server answers
  for `mez.local`; a body is read under a deadline; an open's replay is
  answered before the shift is asked; the sign-in screen has Back; Tips'
  Back stays in the app; the station picker leads back to its board. To
  walk: set cash rounding to 50 under Settings, ring up 101.25 and see the
  cash tile ask 101.00 or 101.50 and the invoice say the rounding; open
  `http://mez.local:7777` on a phone on the venue wifi; let a kitchen
  printer go off, print, and see the job come back after two minutes;
  ADR-371's eleven fixes as well (a count of the drawer with a cashier on
  another till, Enter after a tile, the Till pill). Still owed:
  - `pair` sends no idempotency key, so a code consumed with its answer
    lost needs a new code (one `ErrorBoundary` at the root no longer takes
    the whole till down: ADR-402); the lock screen's "Add staff in the back
    office" has no link, since nobody is signed in to carry one; the
    open-shift sold-out card and a few screens still not seen by eye.
  - Android before 12 does not resolve `mez.local`; those tablets use the
    address and the QR code (ADR-379).

- **Nothing finds a server for a till** (ADR-338, found walking "The PC
  died"; 2026-10-13). Phase 12's discovery is of printers and of this
  server's own addresses for the pairing card
  (`internal/device/discover`). A pairing is kept by the browser for one
  address (`localStorage`), so a new computer at another address means
  every tablet is paired again. Open question 14 in `STATE.md`. What the
  same walk found of a till left on, which forgot its pairing at a
  computer with no venue, is cured (ADR-339): **not seen** there, the
  waiting screen on the back office and on a kitchen display, and at
  400px; and its pill says "Server unreachable" for the seconds between
  the venue coming back and the stream's next try.

- **Two mirrors of one venue share a state file loosely** (ADR-327, found
  in ADR-331's review; 2026-10-12). `internal/mirror/keeper.go`: `refresh`
  passes over a file it cannot read just then, and `save` marks the file
  as seen after renaming it, so in the same few milliseconds one mirror
  can write over a browser the other has just paired or a lock it has
  just set, and may then not look again until the file next changes. A
  lock lost this way is one more guess at a PIN, of three a day. The
  cloud's spent assertions are not kept in that file and are not affected.
  Not fixed: nobody runs two mirrors of one venue yet (`mez-cloud`'s 8e
  will), and the cure is a lock on the file or a file to each thing.

- **The audit between phases** (ADR-287; 2026-10-07). Four reviews and
  one walk against the demo venue; what they changed is in the ADR.
  **Found and left**, for the owner: any paired terminal or back office
  device may read the venue's whole event stream over the WebSocket with
  no staff session (`internal/api/stream.go`), so a stolen till's device
  token reads every payment until it is revoked under Devices; a leaked
  relay key (`mzr_`) is believed until the relay restarts with it gone;
  a person with `staff.manage` may reset their own PIN without the old
  one; `-relay-key`, `-gateway-key-secret` and `-gateway-webhook-secret`
  may still be given as flags, which a process list shows; the Windows
  spooler send ignores its deadline, so a hung USB port holds that
  printer's queue until the spooler answers; a guest's checkout started
  twice in the same instant leaves one at the gateway to lapse unpaid,
  logged; the venue's rate limits key on the client address, so behind a
  reverse proxy every client is one address. **Walked and seen**: all
  eleven back office screens open without a console error; the till's
  sale, kitchen, guest, UPI and close flows above. **Not walked this
  time**: card, split, void, refund, credit note, reprint, the Menu
  editor's edits, Inventory, Printers with a device, the setup wizard
  (`/setup`), the relay. The demo server logged four ERRORs in the
  walk, all a cancelled read, which `internalError` now keeps out.

- **The README** (ADR-286; phase 12 Task 7f). The screenshot
  (`docs/img/till.png`) is the register at 1366 by 900 with the demo
  menu, taken from `bin/mez` on 2026-10-07: it will go stale as the
  screen changes, and nothing retakes it. The demo menu has no photos, so
  it shows placeholders where a venue's would be. The guest app has no
  licence file of its own and is under the AGPL; whether it becomes MIT
  is the owner's to decide. **Phase 12's "done when" has not been
  tried**: a clean Windows machine, from the downloaded installer to a
  first printed invoice in under ten minutes. It needs a release, a
  spare machine and a printer.

- **The relay's guides** (ADR-284; phase 12 Task 7d; `deploy.md`,
  "Guests ordering from their phones"; `build/relay/README.md`). Checked
  against the code, the relay's binary and two answers from
  `relay.jskin.in` (retired since, ADR-411). **Not done for it**: a venue set up by following the
  new section from nothing; the three settings through the compose file
  or `/etc/mez/mez.env`. On an installed Windows venue the key sits in
  `C:\Program Files\mez\config.toml`, which every account on the PC can
  read. The relay's `/v/<venue>/` addresses (no venue domain) are left
  undescribed: not run with the guest app as it is.

- **Troubleshooting** (ADR-283; phase 12 Task 7c; `troubleshooting.md`).
  The screens' words are quoted from the code. **None of the five has
  been followed at a venue**: no printer, no drawer, no second device
  held back by a real firewall, no relay taken down on purpose. What it
  says of Smart App Control, client isolation and a drawer's lock is how
  those things generally behave, not something seen here. The back
  office cannot search for a printer; only the setup wizard can.

- **Hardware** (ADR-282; phase 12 Task 7b; `hardware.md`). Written from
  the print code. **No printer and no drawer has been tried**, so no
  model is named. Left as they are and now written down: nothing opens
  the drawer without a cash sale or a cash refund (no button, and not
  cash in, cash out or the count); the pulse is `DLE DC4`, pin 2, 200 ms,
  with no setting, so a printer that acts only on `ESC p` will not open
  it; paper is 48 or 32 columns, with no setting for a 42-column printer;
  text on paper is ASCII, and any other script prints as `?`.

- **Releases** (ADR-280; phase 12 Task 6; `releasing.md`). Every
  piece run by hand on 2026-10-07: the four binaries, the installer, the
  checksums, the notes, the image for both architectures. **Not run: the
  workflow.** No tag has been pushed, so Inno Setup on the Windows
  runner, the push to `ghcr.io` and the draft release are as written.
  Nothing is signed. The image's package will start private. The notes
  are commit subjects and want editing in the draft. **Mended by Phase
  21 Task 8 (ADR-740)**: the `docker-compose.yml` a release carries
  built from source; from the next release it names the release's image
  and runs as downloaded. The `docker run` lines for the release's image
  have not been run against `ghcr.io`, whose package is still private
  (an anonymous pull of `0.2.0-beta.5` said `unauthorized` on
  2026-12-06).

- **Linux and Docker** (ADR-279; phase 12 Task 5; `deploy.md`). Run on
  2026-10-07 in containers on Docker Desktop: `build/mez.service` under
  systemd 252 on Debian 12, and the image through setup, a backup to a
  mounted folder, stop, restore and start. **Not run**: arm64 (it
  compiles); a real Linux machine; the compose file's own `up`; a host
  folder with the wrong owner; a relay through compose. The setup wizard
  does not work in a container (every browser is elsewhere to it): use
  `setup`. No healthcheck in the image. A backup to a folder under
  systemd needs `ReadWritePaths`. If a destination answers and is gone a
  moment later, or the database is held for over ten seconds just then,
  Litestream can still close its handle on the database as it starts,
  which on Linux drops the server's locks: once for each look at the
  destination, where it was once a second. Narrow now, not shut.

- **Restoring a venue** (ADR-278; phase 12 Task 4f; `deploy.md`,
  "Getting a venue back"). Done on 2026-10-07 on Windows with the built
  binary: three sales, the server killed, `mez restore` from the folder
  into an empty directory, mez started on it, the paired till signed in,
  the next sale invoice four. **Not done**: a restore from a bucket by
  the command; on Linux by hand (its tests ran in a container); on
  another computer; of a venue with months of
  sales; of a photo a menu item points at (a file was put in the folder
  by hand). `backup.json` and `config.toml` are not in the backup. A
  generation whose data directory was lost is never tidied away. The
  tidying counts a week by this machine's clock: one set far ahead on
  the day it looks removes last week's generation early. The
  restored copy's printers are whatever the old one had; jobs the backup
  held as not printed are held for a person to print again or let go
  (Phase 20 Task 42b, ADR-692). **Left:** a backup written while a printer
  was off for hours holds many jobs that never printed, and each takes its
  own Retry or Cancel on the till: there is no "print all".
  A backup with a damaged file is refused whole, nothing restored, the
  others at the destination listed with the command for the newest; a
  folder not there or one level off is said in words with the command
  that restores from the backup near it (Phase 20 Task 42c1, ADR-693).
  An older backup than another at its destination passes over a series
  for each begun after it, which may be a later restore's. **Left:** the
  mez Cloud restore takes the newest whole and offers no older one when
  it is damaged; a prefix passed over can be chosen back on the numbering
  card before the first sale; a folder's name mistyped by a letter is not
  suggested; a damaged backup is found by the restore, not by `-list`.
  Walked on 2026-11-27 with two real generations of one venue in one
  folder, the newer cut short by hand.
  The destination a restore came from is kept to be offered, not turned
  on, and the Backup page backs up there again in one press, a bucket's
  key kept by the restore (Phase 20 Task 42c2, ADR-694); Needs attention
  says "Backups are off since the restore" until a destination is saved,
  and the days at risk are counted from when the backup was last written.
  Walked on 2026-11-28 in `D:\tmp\lab-42a2` with two real restores from a
  folder, at 1920, 1366 and 1024 wide; a bucket's offer seen at 1366 by
  `page.route` on the settings' answer. **Not seen:** a bucket's offer
  pressed (Go tests over HTTP, no bucket in a lab); the offer from away. **Found by the walk, not this task's:** a
  third restore's new prefix was S2 and C2, not SL4 and CN4: the picker
  shortens the letters before it tries the next number when the longer
  stem is an earlier restore's closed series (`restored.picker.prefix`,
  ADR-688). Rule 46 holds and the card can change it before the first
  sale; whether to try the next number first is the owner's to bring
  forward.

- **The Backups section** (ADR-277; phase 12 Task 4e;
  `backoffice-settings.md`). Seen on 2026-10-07 in a browser against the
  built binary, at 1366 and 1024: every state of a folder backup, the
  refusals under their fields and at the foot, the bucket's form and a
  bucket that does not answer, a drive replaced by an empty one refilled
  by itself, off. **Not seen**: a real bucket saved from the screen;
  `restart_needed` (never shown on Windows); a screen reader; night. The
  status is up to 15 seconds behind. A reason is shown as the system
  gave it, which on Windows is English and a long path. There is no
  restore on the screen, by design.

- **Setting the backup from the back office** (ADR-276; phase 12 Task
  4d). The API; the screen is the entry above. Seen on 2026-10-07 in tests on
  Windows: a destination saved, tried and backing up at once; swapped
  while selling; refused when it cannot be written to; over HTTP as an
  owner and a cashier. Seen on Linux in a container later that day:
  the backup's, database's, server's, settings' and API's tests, a real
  MinIO, and the race detector for the first time (clean in mez; one
  race inside Litestream as it closes, which costs a whole copy in
  flight at shutdown and nothing else). **Not seen**: `mez pair` beside
  a Linux server whose backup was just changed; a bucket saved through
  the API. A
  save can take twenty seconds. The destination left behind is not
  cleaned up. Old generations under `db/` are removed a week after they
  were replaced, by the data directory that began them (ADR-278), and
  `mez restore -list` shows them. Generations sort by
  this machine's clock. A drive swapped for an empty one is refilled by
  itself on Windows, after the next look at it (15 seconds for a folder,
  a minute for a bucket, and reading ok until then), and at the next
  restart elsewhere. Until this task a stop could leave the last sales
  out of the backup (about one stop in ten on a busy machine) and a
  reused destination could restore short; both were in 4a to 4c as
  committed. The Linux file-lock hole this recorded is ADR-279's,
  and mostly closed there.

- **The photos in the backup** (ADR-275; phase 12 Task 4c). Seen on
  2026-10-07 in tests: to a folder, a stand-in S3 and a real MinIO and
  back, each photo held to the hash in its name both ways; the whole
  server leaving its photo behind as it stops. **Not seen**: hundreds of
  photos; the menu screen adding one with the backup running; Amazon's
  S3 or R2. A photo removed from the menu stays at the destination for
  ever; one deleted from the destination by hand is sent again within ten
  minutes. A long first copy of many photos delays the probe's next look
  at the destination, so the status can lag by as long as the copy takes. Unreferenced photos are still never swept
  on the venue's side (ADR-110), so they are backed up too.

- **Backups to a bucket** (ADR-274; phase 12 Task 4b). Seen on
  2026-10-07 in tests: against a stand-in S3, and against a real MinIO in
  Docker, where a 12 MB database went up in parts and came back whole, a
  wrong secret was refused, and the whole server ran, stopped and was
  restored. **Not seen**: Amazon's S3; R2; HTTPS; a slow line; a month's
  bill. A server started with no internet captures nothing
  for the bucket until it first answers, and what was sold meanwhile
  goes as one whole copy then: a disk that dies before that takes those
  sales. A line that drops after the start loses nothing. (A folder has
  no such gap, and a venue can only have one destination.) The status says
  "starting" for up to a minute before it says failing. The secret is in
  `backup.json` in the clear. The binary is 34 MB, from 19.5 MB before
  backups. No encryption options, storage class or session tokens.
  `AWS_*` variables in the server's environment are still read by the SDK
  and can redirect it. The race detector has not run (it needs cgo).

- **Backups to a folder** (ADR-273; phase 12 Task 4a). Seen on
  2026-10-07, in tests on Windows against real files: a restore from the
  folder alone holds every row, while the server runs and after it stops,
  across three starts; the whole server stopped at once leaves a backup
  that restores and migrates clean. **Not seen**: Linux at run time; a
  day of service (the nightly whole copy, the pruning after seven days,
  the log being folded in under a busy till); a drive pulled out and put
  back, on real hardware (a folder moved away and back was); a network
  share, and one that hangs rather than fails; a restore to an earlier
  time; the race detector, which needs cgo. After a destination comes
  back the status can say failing for up to five minutes, until
  Litestream tries again or someone backs up now. A destination given
  with a `\\?\` prefix or an 8.3 short name is not recognised as inside
  the data directory. The screen is ADR-277's and `mez restore` ADR-278's. Litestream
  is held at v0.5.15 because 0.5.16 and 0.5.17 do not work on Windows;
  this has not been reported to its authors. Its lines in the log are
  its own words, and a restore logs through Go's default logger.

- **The installer's shortcut opened a kiosk nobody could close** (ADR-272,
  fixed on 2026-10-07). The owner installed on the developer's PC and the
  till filled the screen with no title bar: the installer started Edge
  with `--kiosk`, as ADR-265 chose. It now opens a maximised app window
  with the usual buttons; full screen is a box in the installer, not
  ticked. Seen: Edge started with the new arguments has a title bar and
  its three buttons and opens maximised; with the old ones it has no
  title bar. **Not seen**: the new installer run, so neither the shortcut
  it writes nor the box by eye; Chrome; a machine with neither browser. A shortcut made
  by the installer before this keeps its kiosk arguments until the new
  installer is run over it.

- **The address as a QR code, and addresses by adapter** (ADR-271; phase
  12 Task 3f). Seen on 2026-10-07 in a browser against the built binary,
  at 1366 and 1024 wide, on a PC with one real adapter and two of
  Hyper-V's: the code drawn beside the address and changing with the kind
  of device; the two virtual adapters named small under it; the printer
  search saying it searched the one real network, where before it
  searched three. **Not seen**: a camera reading the code (it is the
  encoder the table codes use, and the test holds it to the address); a
  computer with two real adapters and its two bands; a machine with only
  virtual-looking adapters; Linux adapter names in the flesh. Left out:
  virtual is judged by the adapter's name and can be wrong either way (a
  wrong guess moves an address to small type or searches a network late,
  never hides one); a tablet's camera opens the address in its browser,
  not in a kiosk; the Devices screen in the back office does not show the
  address or the code, only the wizard does.

- **The setup token** (ADR-270; phase 12 Task 3e). Seen on 2026-10-07
  against the built binary: with curl, status locked without the token and
  unlocked with it, never unlocked from the LAN address, a post refused
  with none and with a wrong one; in a browser, `/` showing "Open mez from
  the installer to set up", the setup link opening the questions in a
  fresh window and in a tab already on the locked page, the token gone
  from the address and from no request's URL, the venue made, the token
  file deleted and the tab's copy forgotten. The installer compiles.
  **Not seen**: the installer run, so not "Open mez now" opening the link,
  not `mez setup-link` run by it as administrator, and not the link
  through Edge's kiosk arguments or through Windows with neither browser;
  the link printed to a real console; the file's ACL under the service.
  Left out: the desktop shortcut cannot carry the token, so an owner who
  unticks Open mez now must run the installer again or use an
  administrator's terminal; a program running as the same Windows user as
  the browser, or as an administrator, is not kept out and cannot be;
  Docker and a headless server still use `mez setup`.

- **The wizard's last step, and where the server is** (ADR-269; phase 12
  Task 3d). Seen on 2026-10-07 in a browser against the built binary, at
  1366 and 1024 wide: the step after the printer; this PC's LAN address
  first and its two virtual adapters' under it; the address changing with
  the kind of device; a back office code made, and a second origin opened
  at the address on screen pairing with it and reaching Staff Login;
  Another code giving a new one; Start selling landing on Open the shift.
  **Not seen**: a real second device; a server with no address to show; a
  code that could not be made; the address with the internet down; under
  the Windows service, where the port is 7777. Left out: the address is
  plain HTTP (ADR-257); nothing checks the firewall, the screen only
  says what to look at; `mez setup` in a terminal is still the way for
  Docker and a headless server.

- **Printer discovery, and the wizard's printer step** (ADR-268; phase 12
  Task 3c). Seen on 2026-10-07 in a browser against the built binary: the
  step after Create; a real search of the developer's three networks
  finding nothing and saying which it searched; a typed address refused
  for its shape and by the server for not being on a LAN; a test page of
  932 bytes arriving at a stand-in printer on 127.0.0.1:9100 and "Sent.
  Did a page come out?"; a second address that refused, "Not printed" with
  the queue's reason, and the first printer retired for it. The spooler's
  list was read for real by a test (five printers, all virtual, all left
  out). **Not seen**: a real printer found on a LAN or through Windows,
  or printed on; a found printer's row on screen; the search under the
  service's account; Continue without it retiring the printer (tested as
  logic). Left out: the search walks a /24 around each card and at most
  four cards, so a printer elsewhere on a larger network is typed in;
  IPv6; mDNS and vendor
  discovery; anything that tells a printer from another device with port
  9100 open; the back office's Printers screen has no search button;
  Linux and Docker list no installed printers.

- **The setup wizard** (ADR-267; phase 12 Task 3b; `setup-wizard.md`).
  Seen on 2026-10-07 in a browser against the built binary and an empty
  data directory, at 1366 and 1024 wide: `/` going to the wizard; each
  step's own refusals; the tax profile moving the currency and the year;
  Create landing the owner on Open the shift with the prefix set; the
  back office then open on the same pairing; a device by the LAN address
  told to go to the computer, and offered Pair once the venue exists.
  **Not seen**: any failed stage of Create (the server refusing an answer
  the step let through, a lost reply, an expired code, a refused prefix),
  which are tested as logic only; a screen under 1024 wide; a touch
  screen with no keyboard; the installer's shortcut opening it. Left out:
  what is typed is lost on a reload; a reload after Create needs `mez
  pair`; no preview of the first invoice number; ten currencies in the
  list; D24's tables and menu import; a US venue leaves with no rates set
  and cannot sell until Settings has them.

- **First run over HTTP** (ADR-266; phase 12 Task 3a). Seen on 2026-10-07
  with curl against the built binary: the status, the refusals by LAN
  address, foreign `Host`, foreign `Origin` and text/plain, a venue made,
  the second attempt refused, the code pairing a device and the owner
  signing in. **Not seen**: from a browser (no screen until 3b); under the
  service's account; a real DNS rebinding or cross-site page. Left out:
  (any user or program on the server's computer, or a forwarder on it,
  could make the venue until the owner had: closed by the setup token,
  ADR-270); Docker, a headless server and one behind a proxy cannot
  use it and keep `mez setup`; a reply lost after the venue is written
  leaves no code on screen (`mez pair`); no idempotency key; a US venue
  still cannot finish.

- **The Windows service and installer** (ADR-263 to ADR-265; phase 12
  Tasks 1, 1b and 2). Seen on 2026-10-07 by silent install on the
  developer's PC: the service running as `NT SERVICE\mez` with its database
  open, the event log's "mez is starting.", the three restart delays, the
  firewall rule, both shortcuts, an upgrade in place, a silent uninstall
  that kept the data. **Not seen by eye**, on a clean machine, from the
  downloaded installer: the SmartScreen box and the installer's pages; the
  shortcut opening the till full screen; a test print on the venue's
  printer, LAN and USB, as the service's account; `mez.exe` ended in Task
  Manager coming back within ten seconds; a second copy holding the port
  and "stopped on its own" at 5 seconds, 30, then 5 minutes; the PC
  restarted and mez up before sign-in; `mez pair` in an administrator's
  terminal still reading the database; Uninstall asking about the data
  twice, keeping it on No and deleting it on Yes, Yes. Not built: a check
  that a `-user` account can write the data directory or log on as a
  service; signing (no certificate). Built since by ADR-366 and owed a
  walk: the firewall rule for every profile, the shortcut that starts the
  service and follows `listen_addr` from `config.toml`. **Seen by the human
  on 2026-10-24 on a venue PC**: after a restart the shortcut opened a
  browser on an error page, and `mez.exe` double-clicked ran in a console
  that stopped mez when closed, which ADR-366 answers.

- **Security, left for the owner** (ADR-257, the first review): five things
  the review found that change what the product does, and so were not changed
  by it. **The LAN is plain HTTP**: device tokens, staff tokens and PINs
  travel in clear on the cafe's wifi until phase 12's TLS story; the till's
  network must not be the guests'. (A table's code as a lasting credential,
  also left here, is fixed by ADR-262: ordering to the kitchen and the bill
  need the phone's session for the sitting, which ends with the ticket;
  what remains: every phone's first order of a sitting is a request staff
  accept, staff can still accept a stranger's, and a round's charge and a
  receipt are read by the code and that round's or bill's id.) (The PIN
  lockout, also left here, is
  fixed by ADR-260: a third lockout in a day locks until a manager clears
  it, and powerful roles have six digits; what remains: a colleague can be
  locked out on purpose with seven wrong PINs, and a guesser pacing four
  tries a quarter hour never trips a lockout, which the six digits answer.)
  (Tips, also left here, are fixed by ADR-261: a tip over the venue's
  ceiling, 50% of the payment unless set, needs a manager holding
  tip.approve, and is listed in the audit trail; what remains: the ceiling
  is per payment, not per bill, and the printed Z-report does not show
  approved tips.) (The printer address and the Windows data directory, also left
  here by ADR-257, are fixed by ADR-259; what remains: a printer saved with
  a hostname or public address before ADR-259 keeps it until next edited,
  the send does not re-check the address, and the binary's own folder, such
  as `C:\mez`, is not restricted until phase 12's installer.)
- **Quality, noted and not changed** (ADR-257): the menu allowing a
  negative modifier price the projection refused is mended (ADR-546, Phase
  20 Task 4a); the cash rounding step is validated and stored and never
  applied; releasing a table closes each order in its own transaction, so a
  failure part way leaves some closed and the tables not cleared; one event
  whose payload the running binary cannot decode (after a downgrade) ends
  every stream of the venue on every reconnect; the relay's reset of an
  overrun stream is sent from the reading goroutine; a public id collision
  in `db/orders.go` is told from other unique violations by the driver's
  message text. In the web apps: the back office's "today" and quick ranges
  take the trading day to start at 04:00 in the browser's zone while the
  server honours the venue's `day_start`; `cmd/mez/main.go`'s `run` is some
  260 lines of wiring; the tender flow is written twice (`PayScreen.tsx` and
  `WaiterBill.tsx`); channel, payment-method and service labels and the rate
  formatter each exist in three to five copies that have drifted; the guest
  app repeats its header and line list in three screens. Ten eslint
  warnings (ADR-258) stand, each a deliberate pattern: `npm run lint` in
  `web` lists them.
- **Orders to collect at the counter** (ADR-253, `terminal-past-bills.md`):
  **not seen in a browser at all**: the To collect tab, the code and the
  kitchen's word on a row, the Call out card in the panel, Handed over and
  its toast. The real binary cannot make a paid order to collect without a
  gateway's keys. Checked by the type checker and the tests of its logic and
  of the server. Handed over has no undo. The panel shows no code for an
  order opened by its address before the day's list has loaded. The kitchen
  display shows the ticket as any takeaway, with no code. Nothing warns that
  codes are running out at a counter that never presses Handed over.
- **The pickup code in the back office** (ADR-252, `backoffice-floor.md`):
  **not seen in a browser at all**, at any width: the section under the
  tables, its three buttons, the warning, both confirms, the QR modal and
  the print modal's new lines. Checked by the type checker and the tests of
  its words and of the server. Nothing was printed, so the door's card on
  paper is unseen. The door's card is the size of a table's and is cut from
  the same sheet: put on a table by mistake it takes orders with no table.
  There is no poster size. At a venue with no gateway the code can still be
  shown as a QR and photographed; only the warning says not to.
- **Ordering to collect on the phone** (ADR-251, `guest-collect.md`): seen at
  390 wide in a headless browser with the API mocked: the landing, the menu,
  the cart, the order unpaid, paying, sent with its code, the strip, "not
  taking orders" and a wrong code. **Not seen:** against the real binary, a
  real gateway's page and the way back from it, through the relay (whether
  it carries `/p/<code>` is not checked), on a real phone, the ready and
  cancelled states, or with a screen reader. The phone remembers one order:
  ordering something else before collecting forgets the first one's code.
  The cart still says "Please tell a member of staff" about an allergy, to
  someone who may not be in the venue yet; a note on the dish reaches the
  kitchen (ADR-600).
- **Ordering to collect over the guest API** (ADR-250): asked by tests and a
  mocked browser only, never in the real binary, through the relay, or with
  a real gateway. A guest who paid has no receipt on the phone: a
  receipt is asked by a table's code. An order's id is all that guards its
  pickup code. The limits are by address and then by venue, reckoned and not
  measured: five addresses can read the venue's count away and three can
  fill the thirty that may wait unpaid; phones behind one carrier's shared
  address share its five orders in ten minutes. A wrong order id is not
  counted as a guess. An address that changes (one IPv6 network has many)
  is held only by the venue's counts, and can fill the thirty in minutes:
  guests are then told to wait for up to half an hour. While a paid order
  waits for a free pickup code (ADR-249) its payment still reads as open,
  with the gateway's page: a guest could pay twice, and nobody is at a
  table to notice.
- **An order to collect** (ADR-248, ADR-249): placed, paid for and sent, with
  a pickup code. A sent one is a ticket with no table on the `web` channel:
  it is on the terminal's Orders screen under To collect (ADR-253), and the
  reports show it as a counter ticket would. A paid ticket stays open,
  holding its code, until staff press Handed over: a counter that never
  closes them runs out of codes after a few thousand, and a paid order then
  waits, said in the log as an error. If no code is free a ticket is opened
  and left empty until one is. The code is three consonants or digits with a
  short list refused; no list in the venue's language. Migrations 00049 and
  00050 build `guest_rounds` and `gateway_charges` again: tested on seeded
  databases, never run on the deployed one. Back the database up first.
- **The venue's pickup code** (ADR-247): in the services and the staff API
  and, since ADR-252, the Floor plan's codes card.
- **Limits on guests** (ADR-246): tested through the handlers with the
  limits lowered; never against a room of real phones. **The relay limits a
  whole venue to 1200 requests a minute (`relay.DefaultLimit`), which about
  46 phones asking at their fastest reach: a full room through the relay
  is told to wait by the relay before any limit here.** Raise
  `RELAY_VENUE_RPM` on the relay, or make the screens ask
  less often. The figures are reckoned from what the screens ask, not
  measured. The counts are in memory: a restart forgets them. A table at
  its limit is in the log and nowhere an owner looks. The phone has its own
  words for an order refused this way and says nothing when a poll is: it
  asks again. A table's staff-seated rounds can still reach the kitchen 20
  times in ten minutes from one photographed code, until it is renewed.
- **The sheet of codes** (ADR-245): seen in the real binary as the page
  under its print styles at A4's width, eleven cards for a floor of twelve
  with one code turned off. **Nothing was printed, and no card was scanned
  by a phone.** Not seen: the browser's own print preview and where its
  pages break, a venue with a long name, a table with a long name, a printer
  that is not A4. The sheet is A4 only. A card says the venue, the table and
  the venue's host: not the code in letters, so a card that will not scan
  cannot be typed in. Reprinting one table means printing the sheet.
- **Table codes for the owner** (ADR-243, ADR-244): seen at 1366 and 1920
  in the real binary with `public_url` set: the list, Make the missing
  codes, the QR, Renew and Turn off with their confirms, a table with no
  code and Give it a code. A renewed code was asked for as a guest and led
  nowhere. Not seen: the card with no `public_url`, a refusal, a role
  without `settings.edit`, a keyboard or a screen reader, a floor of fifty
  tables. The QR was drawn and not scanned by a phone. Renewing or turning
  off a code ends, for that table, every order and receipt a phone could
  ask about through the old one, and the guest is told only that the code
  leads nowhere. Who renewed a code is in the log and not in the audit
  trail. Nothing prints yet (6c), and guests' requests have no limit (6d).
- **Ordering the same again** (ADR-242): seen at 390 wide in the real
  binary, one dish added onto a cart that had one of it. Not seen: a dish
  gone from the menu since, or its choices changed, being named in the
  cart; the cart at its most; a keyboard or a screen reader. Only the
  phone's latest order can be ordered again: there is no list of past
  orders (M10). If the cart is both full and missing a dish, only the
  missing dish is said.
- **A guest's receipt** (ADR-240, ADR-241): seen at 390 wide in the real
  binary, a bill paid by UPI through the staff API, with its real invoice
  number and the time in the venue's zone. Not seen: a discount, tax not in
  the prices, two payments, a credit note or a refund, a legal name that
  differs, the states with no receipt, a long invoice number wrapping, a
  screen reader. A phone that neither opened the bill nor tracked an order
  while the bill was open has nothing to ask by. The phone remembers one
  bill for a table, the last it saw. 45 days is a figure nobody chose but
  Task 5d. A renewed table code ends every receipt asked for by the old
  one. A credit note shows only as an amount. A tip is not on it. Keeping
  it is a screenshot: nothing prints, saves or sends it.
- **Tracking an order** (ADR-236, ADR-238, ADR-239): seen at 390 wide in
  the real binary, one order at a seated table moved by the kitchen's own
  API: with the kitchen, being made, ready. Not seen: accepted (a dish made
  at no station), cancelled, a recall, an order to two stations, the strip
  over the menu at each step, an order that paid first, a screen reader.
  A round sent before migration 00047 says "with the kitchen" and no more.
  A round whose every dish is made at no station stays "accepted" for good.
  Nothing says an order was taken to the table: no event records it, so
  "ready" is the last step, and "A member of staff will bring it to your
  table" is said whatever the venue does. The phone remembers one order,
  the latest: an earlier round at the same table is not followed. How often
  phones ask has not been measured against a full room or through the relay.
- **Splitting the bill** (ADR-232 to ADR-235): seen at 390 wide in the real
  binary with a made-up Razorpay key: the three choices, the stepper, a typed
  figure and each refusal of one, a waiting payment with "I am not paying
  this", giving it up, and the rest with another guest's share (written
  into the database by hand) taken off. **No share has been paid at a real
  gateway, and two real phones have not split a bill.** Not seen: a paid or
  failed share's line, `bill_claimed` and `bill_moved` on screen, a phone
  with storage refused, a keyboard or a screen reader. A page given up can
  still be paid; if the bill no longer owes it, that is an unapplied charge
  for staff. A share under the gateway's smallest charge is refused by the
  gateway, and says only that paying online is not working. A phone that
  cleared its storage has a new name, and its old open shares count against
  it until they expire. Paying by UPI is always for the whole of what is
  left: a share is online only. The split is not by item.
- **Paying online on the payments card** (ADR-231): seen at 1366 with no
  gateway, with one never paid through, and with a paid charge written into
  the database by hand; never at 1920. The time is in the browser's zone.
  Keys revoked since the last payment still show that payment.
- **Stripe** (ADR-230): no charge has been made and no webhook received. It
  was tested against a stand-in written from Stripe's documentation, and the
  real API only as far as it refusing a made-up key. Currencies without two
  decimals are refused. No API version is pinned. Cashfree is not built, and will not be while
  it needs a guest's phone number (ADR-254).
- **Paying first** (ADR-225 to ADR-227): in effect where a gateway is set
  and the owner chose "Before the order is sent" on the payments card
  (ADR-229; seen at 1366 with and without a gateway, saved once, never at
  1920 or by keyboard). The phone pays on the order's screen (ADR-228): seen at 390 wide, the
  open, failed, taken and paid states with charges written into the database
  by hand, and Pay itself as far as a gateway refusing made-up keys. **No
  round has been paid for at a real gateway, and no real phone has gone to a
  gateway's page and come back.** A phone that cleared its storage cannot pay
  for the order it placed. The cart does not say, before Place Order, that
  the order will have to be paid for. Nothing
  ends an unpaid round. A round's charge that can never be applied (its table
  out of service) stays open and is retried by every sweep, with only the log
  to say so. A paid ticket no staff opened waits for someone to close it. No
  real gateway has been paid for a round.
- **The gateway's webhook** (ADR-224): no call from the real Razorpay has been
  received, and the path was not run through the relay. Set wrong, it fails
  quietly: a 401 and a warning each time, and payments land by the sweep.
- **Paying through a gateway** (ADR-220 to ADR-223): "I refunded it" is a
  person's word: mez makes no refund and checks none. Resolved charges are in
  no report. **No real charge has been made.** The real Razorpay was reached once, with made-up keys, and
  refused them as it should. Not seen by eye: the gateway's page, coming
  back, and the waiting, paid, failed and taken-not-on-the-bill lines. The
  keys and `public_url` are set in the configuration or environment only. An unapplied charge is
  logged and listed by `charges.Unapplied`; no screen shows it until 4f4.
- **Paying by UPI** (ADR-215, ADR-216): the back office card was not seen at
  400 wide, for a venue not in rupees, or with its read failing. **No phone
  has scanned the QR (ADR-217) or opened the link**: it agrees with another
  encoder and a decoder reads it back. "I have paid" (ADR-218, ADR-219) was not
  seen with the amount differing from what is owed, with a refusal, in the
  waiter's frame, or clearing by a payment recorded on the tender screen. Two guests can each pay the whole balance.
  Not seen: a UPI app opening on the link, on any phone.
- **The bill on the phone** (ADR-214): a phone of the table's sitting reads
  that table's bill from anywhere (ADR-262). A table with two tickets shows the older.
  Nothing is shown once a bill closes, until Task 5's receipt. Not seen by
  eye: tax rows, a discount, On the house, Paid and Left to pay, nothing
  open, the failures.
- **Place Order on the phone** (ADR-213): no special instructions. A waiting
  order is asked about by sending it again every 8 seconds; Task 5 should
  replace that. A second order placed while the first waits loses word of the
  first. Not seen by eye: a declined order, any refusal, a slow or dropped
  connection, a reload while waiting, a real phone, the relay.
- **Table requests** (ADR-212): the chime cannot be turned off, and a terminal
  reloaded and not touched since is silent. Not seen by eye: the waiter's card
  and frame, the Table List's row, the sheet on touch, a refusal's words, the
  30 second repeat, two requests from one table, 1536px and wider, and the
  sound itself (counted, not heard).
- **A guest's order** (ADR-210, ADR-211): a request staff ignore stays listed
  until the shift closes. Rounds onto an open ticket are
  limited only by 300 requests a minute an address, until Task 6; the limiter has
  one bucket an address for every limit, so a tighter limit on ordering needs its
  own. The guest app does not call the endpoint yet. Not run through the relay or
  from a phone. A table with two tickets open gives a guest's round to the older.
- **What the walk found and left, for the owner to decide** (ADR-199).
  **All five were decided on 2026-10-13 (ADR-342) and built (ADR-343),
  unseen in a browser.** As they were found:
  - The manager role a venue starts with has no `menu.edit`, `settings.edit` or
    `device.manage`: Arjun has no Menu pill and the back office refuses him Menu. The
    flow map says a manager has Menu and Reports. Give the default manager
    `menu.edit`, or change the flow map.
  - "Not printed N" counts every kitchen ticket at a station with no printer. A venue
    that runs on kitchen displays alone sees the pill on every screen, growing all
    day. Should a station with no printer queue a job at all?
  - The Z-report's slip (`ZPaper`, and the printout) has Net and Total before credit
    notes and the taxes after them, with no credit-note line between. The report
    beside it now says so on its Tax card; the slip does not.
  - On tax-inclusive prices the totals read Subtotal ₹200.00, CGST ₹4.76, SGST
    ₹4.76, Total ₹200.00, as if the rows added up. The invoice says "Taxable value".
  - The desktop's cash quick amounts show four of five, so the ₹500 step is never
    offered: a ₹200.00 bill offers ₹210.00 and not ₹500.00. The waiter's shows it.
- **Small things the walk saw**: a build with no version number whose commit starts
  with a digit reads "mez v8bfad97-dirty" (`versionText`); the connection is "Live" on
  Staff Login and the kitchen board and "Online" everywhere else; the Orders sheet
  names a takeaway order "Counter" where the rail says "Takeaway"; an approval lists
  everyone, also those who cannot approve (the server refuses them); the kitchen
  board has its script line twice at 1920 wide; refunds made before ADR-199 read
  "Not recorded" in Audit for good.
- **Not walked**: a card payment (the waiting card) on the desktop, a split by item
  or by amounts, a void, comp or discount, transfer and merge, delivery, a reprint,
  the tips pool, the Menu, Inventory, Staff and Settings screens (Arjun may not open
  two of them; nobody signed in as Priya), any width but 1920x1080 and 1366x1024.
- Left from 17h1 (ADR-197, ADR-198): `/shift/close` typed by hand still lets someone
  with `payment.take` count; the printed Z-report labels its device "Till"
  (`escpos/zreport.go`); the kitchen board's clock and a ticket's sent time are read in
  the device's zone, not the venue's.
- To walk again: the browser the earlier sessions used (Playwright's) was held by
  another process, so this walk used the Chrome DevTools one. `make check` cannot
  rebuild `bin/mez` while a server is running from it (Windows locks the file).
- Printers, Devices and Audit (ADR-195): the dev venue now has three printers that
  go nowhere (127.0.0.1:9197 to 9199), one retired and one set for receipts, so a
  receipt there queues and retries. Not seen by eye: a revoked or a quiet device,
  a refusal over the printers table, and Devices and Audit under 1280px.
- The Z-report and the close (ADR-194): the dev venue's first shift is now closed
  (Z-report 1, ₹282.00 over, counted by hand to try it) and a second is open with a
  ₹10,000.00 float. Not seen by eye: a width under 1920 (the slip under the report),
  a balanced drawer and one within its limit, a closing stock count on step two, a correction, a report from before the new figures, and Print a copy carried through.
- Settings (ADR-193): Floor plan, linked from its rail, is still its old layout (ADR-195). Not seen by eye: a width
  under 1920, a save, Leave carried through, the rail for someone without
  `device.manage`, and the Tax and Shift sections' cards beyond their headings.
- Staff and roles (ADR-192): no roster, shift column, phone or PIN column. An unsaved
  change to a role is dropped when another role or person is picked. After changing
  your own role the switches follow your old permissions until you sign in again.
  Not seen by eye: a width
  under 1920, a deactivated person shown and brought back, a person added, a new PIN,
  a role added, renamed and deleted, a refusal, and a manager's view (switches they
  cannot move).
- Inventory (ADR-191): no purchase orders or suppliers. A full bar is three times the
  low level, our own rule. After a count or a write-off started from the buttons
  beside the title, focus does not return to that button. Not seen by eye: a width under 1920, a retired ingredient
  shown, a count and a write-off carried through from the new buttons, History and
  Edit from a row's menu, the week's change against the week before (the dev venue
  has one week), the screen without `reports.view`, and the Recipes view after the
  change.
- Menu management (ADR-190): opening another item or leaving the screen drops an
  unsaved edit without asking, and an item changed on another screen while it is open
  is saved over. The list no longer shows each item's tax class, station, course or
  HSN (they are in the editor). No cost price, combos or drag to reorder. The dev
  venue has a retired "Test biscotti" in Cakes from the browser check. Not seen by
  eye: a photo chosen and saved, choices added to an item, Move up and down, a
  category added, renamed and retired, the Kitchen and tax tab's refusal, the
  Choices and Stations views after the change, and a link to `/menu?item=N`.
- An item's cost and margin (ADR-189): sales from before migration 00035 are never
  costed by dish; a dish with no recipe reads "Not costed". No CSV has cost. The dev
  venue now has recipes for Espresso, Cappuccino, Americano and Lemon tart and two
  orders rung up through the API on 2026-10-05; its Espresso and Cappuccino read "0
  of 2 costed" because one sale fell between the two migrations. Not seen by eye: a
  margin below zero, a range reaching before costs were kept (the note), a dish whose
  line was voided after a reopen, a failed read.
- Staff reports (ADR-188): no ratings, no customers. Tips are those taken, not the
  pool's shares. A tipped payment from before the days, voided in them, shows as a
  row below zero (it keeps the rows equal to the total). Not seen by eye: a guest's row, someone who only took payments, someone no longer
  on record, a range with nobody, a failed read, a width under 1920.
- Items and inventory (ADR-187): no purchase orders, no CSV for wastage. The dev venue now has four stock items and four write-offs keyed
  on 2026-10-05 to show the cards. Not seen by eye: a trend arrow (every item was new
  in its days), more than five write-offs, a day with none, the screen without
  `stock.manage` (no stock health card), a failed read, a width under 1920.
- Sales reports (ADR-185): no outlet or order type filter, no CSV for service types.
  "Total guests" counts only parties someone counted. Not seen by eye: a range of
  more than seven periods (the named bars), delivery on the trend, more than six
  categories ("Others"), a method that refunded more than it took, a failed read, a
  download carried through, From and To typed by hand, and "View all" scrolling to
  the items table. The range is not in the URL: a reload returns to seven days.
  In Safari and Firefox on a Mac a click on a pill may not focus it, and the shared
  disclosure can close a menu before the click lands; tried in Chromium only.
- The dashboard (ADR-183): bars are one colour (the report's hours are not cut by
  service type); "Total orders" is paid bills, not open orders; today so far is
  compared with the whole of yesterday; a table to clear counts as active. Not seen by eye: a low
  or out-of-stock row, more than five rows in a list, a day with nothing sold, a failed
  read, a cashier's dashboard (cards by permission), a bill after 10 PM,
  and a width under 1280px.
- The back office's frame (ADR-182): no search, no bell. Not seen by eye: the bar
  with the server down, Sign out carried through, a `g` chord, a width under 768px
  (the sidebar as a row), and a screen 900px tall or more at 1366 wide.
- The board's foot (ADR-177): no Auto advance, no Mark all complete, no Settings
  screen. The chime was not heard (the check was by eye): try it on a real display,
  and after the tab has been idle. The dev server missed a file change once (Vite on
  the I: drive): touch the file if a screen looks stale. Not seen by eye: grouping
  with two tables' tickets interleaved, and night at 1366 wide.
- Moving tickets (ADR-180): a role the owner made that both sells and sees the
  kitchen is not given `kitchen.work` by the migration; the owner ticks it on People.
- A cook's board (ADR-179): nothing leads from `/pass`
  to the rest of the terminal, or back for a manager who opens it by its path. Not
  seen by eye: a role made by the owner landing there, a wall display and a signed-in
  cook at one station at once, and a manager at `/pass`.
- Coming next (ADR-181): every open order is projected on each board read; not
  timed with many open. Not seen by eye: more than five (the "more behind these"
  line), an order with no table, two courses held on one order, and the list going
  when a course is fired.
- Today's stats (ADR-178). The day is read whole on each board
  read; a busy station has not been timed. Not seen by eye: the one-line version
  under 1536px (the browser would not resize), and a slowest ticket with several dishes.
- The kitchen's board (ADR-176): a new ticket has no Mark ready of its own. The clock is the device's
  zone, not the venue's. Not seen by eye: the delivery icon, a voided line, a line's choices, a Waiting timer, a failed action, a column long enough to scroll at
  1080p, and two displays at one station.
- Start preparing (ADR-175): the ticket index cannot say what is in progress without
  the orders. Nobody is named as the one who started a ticket.
- The shift summary (ADR-174): no ratings, no Print summary, no area. Not seen by
  eye: several tables' bars, "No table", a table gone from the floor, a failed read,
  and someone who has done nothing.
- One person's shift (ADR-173): read whole from the shift's
  orders on each ask; a busy shift has not been timed. A refund is not taken off
  "sales". A table the cashier opened counts for the cashier, not the waiter who
  served it.
- The waiter's bill (ADR-172): no Print bill before payment, no QR, no Wallet, no
  keyed tip. A toast sits over the foot's buttons for its few seconds. Not seen by eye:
  By item and Custom carried through from here, Change the split, a stale split,
  the keypad for cash, a refusal, Print receipt, an order with
  no table ("Close order"), and three or more shares (the column scrolls).
- Transfer and merge (ADR-170): a merge of several tables is one request each, in
  turn; if one is refused the ones before it stand. No note about QR sessions, no
  "Notify the kitchen". Not seen by eye: a refusal, several tables joined at once, join
  and let go in one go, a floor of more than sixteen other tables (the tiles scroll).
- The table's screen (ADR-169): a table with several orders is the floor's; a free
  one is seated and one to clear is cleared from the waiter's home (ADR-171). Notes carry no time or name (a note keeps neither). Every course wears the same
  icon. The order
  screen's back arrow returns here for an order at a table (ADR-171). Not seen by eye: a
  joined table ("Merged"), a saved order, a refusal, and a table gone from the floor.
- Course View (ADR-167): the design draws the tab's name and nothing under it, so its
  layout is ours. A waiter fires only from here (ADR-168). Not seen by eye: a line
  with no course, a course "To send", a Ready line, three courses, a saved order.
- Confirm and send (ADR-166): no ticket number (the server gives it on sending), no
  choice of printer or screen, no "Notify me", no Undo. The ticket's face is Archivo,
  not a monospace. Not seen by eye: an order note, a line's
  note and choices on the ticket, a refusal, and a ticket longer than the modal.
- The waiter's order screen (ADR-165): no Add More (the menu is beside the rail). The item modal is D04's, not
  T02's sheet with a photo on top. The card's "+" is terracotta, as on D03. A cleared
  line stays on the rail struck through, as a removed one does. Save leaves a table
  order open and returns to the tables; only an order with no table is parked (ADR-168).
  Items added and not sent stay unsent after Save, and the table's card does not say so. Not seen by
  eye: a new order with no table ("Pick a table"), takeaway and delivery chosen in the
  bar, a joined table's title, a failed Clear, a menu with nothing popular, the bar
  with the server down, and "Bill and pay" carried through.
- The waiter's home (ADR-163): every table is listed, not the waiter's own (no table
  is assigned to anyone), so the line reads "the tables", not "your tables". No bell,
  Table Requests, QR Orders (phase 11) or Reserved (out of scope). Active Orders counts
  every open order at the venue and opens the day's orders. A waiter has no status
  bar: no clock, venue or version on screen; the top bar says Online or what is wrong
  (ADR-164), without the retry countdown; seen by eye Online and with the server
  stopped. Not seen by eye: a joined table's card, a floor of more
  than twelve tables (the cards scroll), a failed read, a width under 1280px (three
  columns, then two), and Print queue opened from More.
- The refund modal (ADR-162): not seen by eye are a refund by amount, a wrong PIN, and a bill with nothing left.
  At 768px high the modal scrolls to reach Continue. As a refund is issued the modal
  asks for one more preview, which the server refuses (409) as it closes: nothing shows,
  but it is a wasted request. A refund larger than any one payment is made in parts
  (ADR-084); the modal says so and does not split it itself.
- The Orders screen (ADR-161): not seen by eye are a voided row, a bill
  from before today found by its number, a reopened bill and Take the balance, a void
  or a reprint carried through, a held order opened from here, a day with no orders,
  and a failed read. A bill paid and invoiced but not yet closed (New Order not tapped)
  reads "Open". No cashier or waiter names, no Filters, no Export, no Email (left out).
  An order from before 04:00 shows its date and wraps in the Time column. The list
  asks again on every order event from any till.
- The day's orders (ADR-160): the list projects every order it names on each ask, as
  the open tickets list does; a day of several hundred orders has not been timed. It has
  no cashier or waiter names and no payment method (the panel reads the order itself).
  An order closed with every line voided reads "voided"; no command voids an order as
  such. The day start is read as it stands when asked.
- Split and the payment states (ADR-159): not seen by eye are a stale split, a guest
  with nothing to pay, taking a guest away, a tip on a card payment's waiting card, and
  a server's own refusal (the one seen was a dropped connection). At 768px high the
  unassigned items sit below the fold of the mode column, which scrolls. Two lines of
  the same item have the same spoken name on their "Give" buttons. A split made and its
  shares paid are lost on a reload, as before. No QR and no card machine (left out).
- The payment screen (ADR-156): not seen by eye are a tip keyed on the keypad, a cash
  refusal, a discount given from here, a table order's title with a joined table, and "Issue the
  invoice first". At 1366x768 the payment step scrolls to reach the keypad.
  After the review: the quick amounts count the tip ("exact" is the bill and the tip),
  a tip is cleared when a split is taken or another share picked, and an amount field
  is named with its amount; typechecked and unit-tested, not tried in a browser. Left:
  on a tiny bill two tip percentages can round to the same amount and the lower one
  shows pressed; the last change shown stays until the next cash is keyed; tapping the
  method already chosen clears what was keyed (as before).
- Audit (2026-10-03): `FormModal` was typechecked and tested, not tried in a
  browser; look at one save, one refusal and Enter in a two-field modal. `mez
  setup` pairs a till by default, so a venue set up with defaults reaches the
  back office with `mez pair -device-kind back_office` (ADR-144); phase 12's
  wizard should pair it. Setup's closing line and expiry now follow the
  device kind and the venue's zone.

- Redesign (ADR-128): screens are restyled through the primitives only.
  The specs' layouts were not re-read against the mez screen files,
  only their vocabulary and rules. Not seen by eye: card and
  UPI tender, split, a menu card with a photo, the
  discount, note, approval and tickets sheets, a past bill and its
  refund sheet, the print queue, closing stock, floor states other than free and ordered, move and
  join, the kitchen's waiting tone, order and line notes, a voided
  line and Recall. In the back office: menu choices, recipes, roles, tips, printers, and the
  sales screen after the charts turned green. Charts are one colour;
  the design's green, terracotta, mustard order waits for a chart with
  more than one series. The
  drawer count's face values sit right-aligned in their column, as
  before the redesign. NumPad keys use `sunken`, a stand-in on night that matches
  the canvas: no night screen has a keypad yet. Menu table cells wrap at
  1366px (Task 7).

- The back office from away, and the relay's limit for one address (seen
  2026-10-08): thirteen page loads in half a minute passed 120 requests a
  minute and the relay answered 429 with the guests' sentence, "A lot of
  people are ordering at once". A person is slower than that, but coming
  back to a tab reads every query again (ADR-309), and a venue's owner and
  its guests on one office Wi-Fi share an address. Watch for it on the
  real-phone walk; the relay could count a paired back office apart.
- Devices (ADR-140): revoking a device does not close its open live stream; it
  is refused at its next connect, and every request it makes is refused at once.
  A revoked till's name in the hub is the one it connected with. Rename and
  revoke carry no `Idempotency-Key`. A device is "last seen" at most once a
  minute. The pairing code is shown once and cannot be shown again from the
  list (only its hash is kept).
- Stations and courses view (ADR-139): it cannot show whether a station has a
  printer (that is `settings.edit` data), so a retire says the printer follows
  and the toast says whether it did. A kitchen display set to a retired station
  still shows its board and is set to another by hand (ADR-134). Ordering is by
  arrows, not drag.
- Shift, tips and receipt screen, **Open on** (ADR-360, ADR-361; phase 15
  Task 4b): built 2026-10-22 and **not seen in a browser**: the seven rows,
  a tick starting a day at 09:00 to 23:00, "next morning" on 17:00 to
  02:00, the refusal naming the day, a save and a reload. The rows wrap at
  a narrow width and were not checked at 1024.
- Shift, tips and receipt screen (ADR-138): the receipt preview is of a made-up
  bill and shows no credit note; it was checked against the layout, not a
  printer. A tip weight for a removed role (one nobody held) is not shown and
  drops at the next save; a renamed role takes its weight with it since Task
  52 (ADR-698). The preview asks the server on every pause in typing.
- Tax and numbering screen (ADR-137): the live preview of the next numbers
  needs a second ask per pause in typing; the rounding step is saved but nothing
  applies it (ADR-132). The profile card's "leaves N items without an HSN" shows
  only after a save, not as a draft. A tax class's retire refusal names eight
  items. The shell's navigation still drops a dirty draft.
- Venue settings screen (ADR-136): the "Leave without saving?" prompt is not
  seen by eye (only a second section can raise it, from the rail), and the
  shell's navigation drops a draft without asking. Timezone suggestions come
  from the browser's list.
- Receipt template (ADR-135): no screen yet (6i). The till's on-screen invoice
  preview does not show the header and footer, and no logo (ADR-079). A
  duplicate of an old receipt prints with today's template. Not tried on a
  printer: tested through the layout decoder at both paper widths.
- Stations and courses (ADR-134): no screen yet (6j). A retired station's
  kitchen display keeps its board and must be set to another by hand. Retiring
  a course leaves a gap in the numbers until the next ordering. Server and
  item form only, not tried in a browser.
- Rules (ADR-133): no screen yet (6i). A renamed role orphans its tip
  weight, and nothing checks. A day start change re-buckets past days in
  the reports, audit trail and CSV (events are placed by time); only
  shifts keep the day they opened under. Not tried in a browser: server
  only, Go tests and the HTTP round trip.
- Numbering (ADR-132): the cash rounding step is saved but no sale or
  payment applies it yet (a payment path owes that). The financial year
  start cannot move once a number is issued. A tax profile change does
  not start a new invoice series; one series spans it (ADR-131).
- Audit (ADR-117): discounts and refunds recorded before Task 4c show
  "Not recorded" for who authorised them. The Person filter lists active
  staff only (it reads `GET /api/v1/staff`); a deactivated person's rows
  show by name but cannot be filtered on. The audit screen has no CSV
  button yet (the route exists, ADR-119). The analysis (ADR-122) sums
  what each correction was worth to its bill, not money out of the drawer.
- CSV (ADR-119): each sheet reads the range again. The Tally files skip
  the formula guard and the byte order mark the report files have.
- Sales screen (ADR-120, ADR-121): tried with one day of sales and no
  credit notes, refunds or discounts, so the heatmap was seen with one
  cell only (its layout over many hours is tested in vitest, not by eye).
  A CSV is in the server's order, not the table's sort.
- Corrections (ADR-123): the browser run had one person, so a row for a
  guest, "not recorded" or someone removed was not seen by eye. Back from
  the trail returns `/sales` to seven days. A deactivated person's link
  shows "Someone no longer active" in the Person box (not seen by eye).
  A sales download and a corrections download can run at once. The range is not in the URL, so a reload returns to
  seven days. A CSV has not been opened in Excel itself. Left open past
  04:00, the range stays yesterday's and no quick range shows pressed.
- Reports (ADR-118): the screen lacks 5d to 5f. A range projects every order
  it touches from its first event; a year at a busy venue may take seconds.
  Items and categories are named as the menu stands now. The day start is
  the venue's setting as it stands when asked (ADR-133).
- Stock cost (ADR-124): movements from before migration 00028 have no
  cost. Nothing shows a cost's history; a new cost is for stock moved
  from then on.
- Closing stock (ADR-125, ADR-126): a shift with no closing count is not
  listed. Items are named as they are now. The browser run had one close
  on one day; several shifts and a partly costed item were tested in Go
  and vitest, not by eye. No subtotal per shift on screen.
- Stock (ADR-111 to ADR-114): The
  closing count cannot be skipped while items are marked. A close uses today's
  recipes, not the ones when the line was rung up. A sold movement needs a
  real staff id: the guest channel (phase 11) must supply one. A movement
  entered by hand after the closing drawer count records no shift (the
  closing count names its own, ADR-114).
- Photos (ADR-110): `<data dir>/photos/` is backed up beside the
  database since ADR-275; unreferenced photo files are never swept; the
  guest app does not show photos yet.
- Sold out (ADR-109): only the back office can mark it, not the till; the
  server does not refuse a sold-out item rung up (AddLine is unchecked);
  a till with a wrong clock ends it at the wrong time.
- Menu editor (ADR-106, ADR-107): no `Idempotency-Key` on
  its routes, as with printers. Duplicate item names are allowed.
  Stations, courses and tax classes have a write path (ADR-134). An item's
  groups save in a second request after the item (ADR-108). A negative
  choice price is not checked against the items offering it. A venue
  whose tax profile changes to one needing
  HSN keeps items without one until each is edited; the tax settings list
  them (ADR-131). The table scrolls sideways below about 1100px of content width.
  Retiring an item shows no "open tickets keep it" note. Form controls
  use the shared `inputClass`, which does not set the 16px control size
  tokens.md asks for (the printers form has the same gap).

- Shell (ADR-105): tried as owner and manager (Task 4b); a cashier sees
  the dashboard alone (vitest). Printers, floor and Z-reports still carry
  their own "Back office" link above the title, now redundant with the
  navigation. Permissions changed mid-session reach the shell at the next
  sign-in or reload.

- Carried from phase 04, owned by no task yet:
  - The done-when script against the real binary. The same loop now runs
    in process on the real stack (ADR-092); the binary itself is left for
    phase 12's installer smoke test.
  - A `float64` lint rule for `internal/domain` (`docs/02-domain.md`).
  - A guard that fails the build when `order.State` changes without a bump
    to `order.ProjectionVersion`; today a forgotten bump serves stale
    snapshots.
- Exports (ADR-103, ADR-104): not yet imported into a real TallyPrime;
  its ledgers are mapped by name once in Tally. Shifts closed before
  migration 00020 have no files. A shift whose files cannot be written
  does not close, as with its Z-report.
- Z-report (ADR-097 to ADR-100): categories are the menu's when the
  report is built, not when the item was sold. The printout has no
  by-item lines; the screen does. The till shows only the report its own
  close issued, until reload; the back office list was typechecked and
  API-tested, not tried in a browser. No screen issues a correction yet
  (the API does). A report that cannot be built blocks the close; there is no
  way round that short of fixing the data.
- Tips (ADR-101, ADR-102): hours are typed in at pooling (no timesheets
  until phase 10); a pool is once per shift with no correction; the rule
  and weights are set through the rules route (ADR-133), with no screen yet (6i). The browser run had
  one staff member, so a multi-person or by-hours pool was tested in Go
  and vitest, not by hand; staff can now be added (Task 4a).
- Shifts (ADR-093 to ADR-096): terminals learn of a shift opening,
  counted or closed by polling every 30 seconds, not the stream. Opening
  needs shift.open (ADR-152) and closing shift.manage: a cashier who cannot
  close is told to ask a manager, with no override sheet. No till screen for cash in or out yet (the API has
  it). The day start is a venue setting (ADR-133). A payout larger than the drawer is
  not refused. Closing leaves open tickets to carry into the next shift.
  A counted drawer cannot be recounted. The variance threshold is set
  through the rules route (ADR-133), with no screen yet (6i). Denomination
  tables exist for INR, USD, EUR and GBP only; others count one total.
- `AddLine` is not checked against the menu (price, tax, modifier min/max);
  the menu is now written over HTTP (ADR-106), so this matters more. GST place of supply is always
  the venue's state, so no IGST. `mez setup` cannot finish a US venue.
- `orders.table_id` has no foreign key (ADR-085). Guests left closes and
  clears in two steps, not one transaction; a retry repairs it (ADR-087).
- Nothing stops seating a dirty table over the API; the floor only offers
  Seat on a free one. The plan and the list share `/tables`: a reload returns to the plan.
- A table with two tickets cannot be moved from the floor; the timeline
  names tables by number (ADR-088).
- Never swept: idempotency keys, expired staff sessions, sign-in attempts.
  The pairing rate limiter is per process.
- A bill printed before payment has no number: numbers come with the
  settling payment (ADR-046, ADR-078). Task 4's pre-payment bill layout
  must say it is not a tax invoice.
- A split lives only on the tender screen (ADR-077); by guest picks seats
  there until lines carry them (phase 08).
- The server does not cap a tender's `reference`; the till caps it at 40.
- Printing is ASCII only (ADR-079): non-Latin item names print as "?".
  No physical printer has run the driver yet.
- The Windows spooler's write path is untested on a real printer (ADR-080).
- The cash drawer opens only with the settling receipt, not on a cash part
  payment (ADR-081).
- The ticket rail marks a line Ready but not sent or held by course. No
  `collected` step (ADR-090). A display's station is per device; a void
  on a sent line reaches it within 20 seconds, not at once (ADR-091).
- The till refunds to one payment per credit note (ADR-084); past bills
  search only exact numbers and invoice sequences.
- `make build` does not build under cmd or PowerShell; for the browser,
  `CGO_ENABLED=0 go build -tags frontend -o bin/mez ./cmd/mez`.
- A data dir path containing `%` cannot be opened: `internal/db/open.go`
  does not escape the path in its `file:` DSN.
- To try the apps: `make dev` (ADR-144) prints a pairing code for each; pair
  in the browser, sign in as the owner or a demo person and count a float to
  open the till. A code for the wrong app is refused but its device stays
  (ADR-068).
- The tables screen (ADR-155): not seen by eye are clearing a table, Guests left, join
  and part, a table with two orders, the paying and to-clear states, a held order, the
  Notes tab with notes, a refusal, and the Terrace.
  A floor of seven or more columns scrolls sideways at 1366px.
  After the review: Seat waits for the floor, the order is read again each time its
  table is picked, and Send waits while this till still has items going to that order;
  those three and the tabs' arrow keys were typechecked, not tried in a browser. A move
  or join keeps the party's table as it was when the mode began. A tile's spoken name
  leaves out what it owes.
- The item modal (ADR-153, ADR-154): a note refused after its line was added is lost
  with a toast. A tap meant for a card's "+" that lands on the card opens the modal. Not seen by eye: a photo, the Popular pill, a refusal, a screen under 1024px.
- The order screen (ADR-151): not seen by eye are a photo card, a sold-out card, a
  held order's banner, a delivery order, a discounted order's totals and a line the
  kitchen has seen (its bin and plain quantity). The diet filters reset on a reload.
- The open-shift screen's sold-out card was not seen by eye, and its float panel and
  buttons sit below the fold at 768px high (ADR-150).
- `go test -race` needs cgo, which is banned; `make check` runs without it.
- The domain import test checks direct imports only (ADR-016).
- Tooling: `make` needs `sh` (Git Bash; GnuWin32 make 3.81 works, at
  `C:/Program Files (x86)/GnuWin32/bin/make.exe`). `make check` does not
  rebuild the web bundles: run `make build-web` before trying the browser. `make
  generate` needs sqlc v1.31.1 and can dirty `go.sum` with goose's test
  modules: restore it with `git checkout go.sum`. `bin/mez` has no
  `.exe`, so kill a stray server with `taskkill /F /IM mez`.
