# Terminal: the frame

What is around every signed-in screen of the terminal: the header, the
navigation, where a person lands, and the shift gate. Built in the rebuild's
Tasks 1 to 3 (ADR-148) and Task 11 for a waiter (ADR-163, ADR-164); the
desktop frame redrawn in Phase 19 Task 3 to T04 (ADR-429).
`web/terminal/src/App.tsx` and `shell/`: `TerminalShell.tsx`, `NavPills.tsx`,
`HeaderClock.tsx`, `WaiterNav.tsx`, `ShiftGate.tsx`, `landing.ts`,
`nav-logic.ts`, `routes.ts`, `terminal-context.tsx`; the register's
`TillFoot.tsx` under its categories.

## Purpose

A person signs in and is on their own work, with the two or three places they
go from it one tap away, and can always see whether the server is there.

## Where a person lands

`/` sends a person on by their role (`landingFor`):

| Role | Lands on | Frame |
|---|---|---|
| Owner | `/pos`, the order screen | Desktop, with Menu and Reports in the navigation |
| Manager | `/pos`, the order screen | Desktop, with Reports. The manager role a venue starts with has no `menu.edit`, so no Menu, until the owner adds it |
| Cashier | `/pos`, the order screen | Desktop |
| Waiter | `/waiter`, the tables as cards | Waiter |
| Kitchen | `/pass`, the board | None: the board has its own header and foot |

The role's name decides for the five roles a venue starts with, because a
waiter and a cashier hold the same permissions (ADR-145). A role the owner
made or renamed is landed by what it can do: `order.open` on the order screen,
else `kitchen.view` on the board. Whoever lands on `/waiter` has the waiter's
frame on every screen they reach (`useWaiterFrame`).

## Layout

The frame is the height of the screen and never scrolls; each screen fills the
middle and scrolls inside itself, so an order's total never leaves the screen.

**Desktop frame:**

- **Header, 56px at every height:** the mark; the navigation as a
  segmented control, each segment 48px at the button's 10px corners with a
  20px icon (the icons give way below 1280px, the words stay), the one you
  are on filled in ink: **Till** (the order screen and paying; "Orders" also
  named the open orders and today's list, TILL-9, ADR-393), **Tables**,
  **Bills** (the day's orders, `/orders`), and for those who may open them
  **Menu** (`menu.edit`) and **Reports** (`reports.view`). At the right:
  **Retry now** while the server is down; **N table requests** in mustard
  while a guest's request waits, in red while money a gateway took is on no
  bill (`terminal-requests.md`); **Not printed N** in red while a print job
  has failed; the connection ("Online", or what is wrong and when the next
  try is; below 1280px "Online" is its icon alone); the venue's clock, the
  time over the date ("12:43 PM" over "Tue 3 Nov"; between midnight and the
  day start, "Trading day 31 Oct", ADR-385) after a hairline; the profile in
  a bordered box (the initial on an ink avatar, name, role, a chevron).
- **The screen.** No status bar (Phase 19 Task 3): the 40px it took are the
  screen's. The venue's name, the version ("mez v1.0.0") and when the shift
  opened stand at the foot of the register's categories.

**Waiter's frame** (T01), for a tablet in one hand:

- **Top bar, 88px:** the logo, then what the screen needs:
  - On most screens the navigation as tall tiles, an icon over a word:
    **Home**, **Orders**, **Menu**, **More**. More opens Floor plan, Your
    shift and Print queue.
  - On the order screen, the order's own bar: the way back, the table, the
    guests, how it is served (`waiter-order.md`).
  - On a table's screen, **Back** alone.
  - On the bill, nothing: the bill carries its own way back.
- At the right: the connection as a word ("Online", "Server unreachable"),
  Retry now, table requests, Not printed, the profile.

**The right-hand cluster gives way below 1280px** (TBS-3), so the screen's
own bar beside it (the waiter's order bar on a 1024 tablet) never runs under
it: its gaps close from 20px to 12px, and a waiter's connection, while it is
"Online", is its Wi-Fi icon alone, in green, the word still read out to a
screen reader. Any other state ("Reconnecting", "Server unreachable") keeps
its word while there is room.
- **No status bar.** The top bar says whether the server is there.

**Either bar gives way when it is full** (Phase 19 Task 22b1, ADR-500,
`shared/shell/bar-fit.ts`). A guest asking, a print that failed, the server
gone and Large text each widen it, and at 1024 with the server gone it ran
178px past the edge, taking the profile and Lock. It is measured, not set by
width: when what it holds is wider than the screen it takes these steps, in
order, until it fits, and gives each back once there is room again with 16px
to spare:

1. The wordmark gives way to the mark.
2. The navigation's icons (already gone below 1280px).
3. The connection's "retrying in 4s".
4. The parts close up: the segments to 12px a side, the gaps at the right
   to 8px.
5. The profile is its initials; its menu names who it is.
6. Each pill is its icon and count ("Not printed" and the table requests
   keep their words for a screen reader).
7. The clock.
8. The connection is its icon, in the word's colour.
9. Retry now is its icon.

Online with a print failed, a till at 1024 takes none, a tablet held upright
(800) takes five and keeps "Not printed 2" and the clock; with the server
gone too, 1024 takes six and 800 eight. The waiter's frame takes the same
steps: at 800 its profile is the initials (its mark is counted at its full
width; ADR-490 let it shrink first).

**Below 640px wide** (a phone, a small tablet held upright) no frame and no
screen: one line, "Turn the tablet sideways, or open the back office", the
back office a link (`TooNarrow.tsx`, tokens.md Orientation). The same goes for
the sign-in, the pairing, `/pass` and the wall display. The screens wait
under the line, hidden, so the lines of an order still being added and an
open sheet are there when the tablet is turned back. The line is a modal of
its own and holds the focus itself; no key reaches the screens under it (a
typed dish code, a bump bar's Enter).

**The profile menu** opens under the name: **Lock**; **Cash in or out** (Phase 20 Task 45b, ADR-663),
for someone with `payment.take` while a shift is open and its drawer not counted; **Close the day** (the
name of what it opens, TBS-18), for someone with `shift.manage` while a shift is open; **Print queue**;
**Text size and night** (below, Task 22a). To someone without `shift.manage` while a shift is open, the
menu's foot says who closes it, quiet under a rule: "A manager closes the day: ask one to sign in on this
till." (ET-22, Phase 20 Task 45c; `shell/profile-logic.ts`).

**Cash in or out** is the approval sheet (`shift/CashMoveSheet.tsx`). First step: **Take cash out** and
**Put cash in**, one chosen in ink (out first: milk bought from the drawer is the common case); **Amount**
on the money pad, keyed as said (200 is ₹200, ADR-568); **What it is for**, up to 120 characters, "It goes
on the Z-report, with who allowed it."; under the sheet what is missing ("Key the amount.", "Say what it is
for: it goes on the Z-report."), and **Continue to approval**. Second step: who allows it (those holding
`cash.move`, nobody chosen for them) and their PIN; the last button **Take it out** or **Put it in**. A
cash-out over what the drawer should hold is refused once in the server's words, "That is more than the
drawer should hold. Check the amount, and confirm it if it is meant.", the PIN cleared, and the button
reads **Confirm and take it out**: the PIN again sends it with `over_drawer` (ADR-621). Changing the
amount, the reason or in-or-out after that refusal asks afresh. Done: a toast, "₹120.50 taken out of the
drawer." Nothing on the sheet says what the drawer holds: the count at close is blind (ADR-095).

## Paths

| Path | Screen |
|---|---|
| `/pair`, `/lock` | Pairing and Staff login (`terminal-lock.md`) |
| `/pos` | The order screen. Not `/order`: the server gives that to the guest app |
| `/tables` | Tables; `?table=N` with one picked |
| `/orders`, `/orders/:id` | The day's orders, and one picked |
| `/pay/:id` | Payment; for a waiter, the bill at the table |
| `/shift` | Open the shift (`terminal-open-shift.md`) |
| `/shift/close` | Close the day (`terminal-close.md`) |
| `/shift/z/:n` | The Z-report a close just issued (`zreport.md`) |
| `/waiter`, `/waiter/table/:id`, `/waiter/shift` | The waiter's home, a table, their shift |
| `/pass` | The kitchen's board for a cook signed in here, outside the frame and the shift gate |
| `/kitchen` | The wall display: another app of this bundle, with a pairing of its own |

Anywhere else is landed again by role.

## Data

- The signed-in person, their role and permissions, and the device, from the
  auth store.
- `GET /api/v1/venue` (name, zone) and `GET /api/v1/version` (version), once.
- `GET /api/v1/shift`, key `["shift"]`, on start and every 30 seconds: the
  stream carries no shifts.
- `GET /api/v1/print-jobs`, for the Not printed pill.
- `GET /api/v1/guest-requests`, for the table requests pill and its chime.
- Held above the routes (`TerminalProvider`), so moving between screens never
  starts a fresh order: the order in front, the live floor, the shift, table
  names by id, and the number of the Z-report this device's close last issued.
- WebSocket: the app's one stream. The connection word and Retry now read its
  state.

## Interactions

| Action | Does | Then |
|---|---|---|
| Till | Opens `/pos` | Pressed on the order screen and payment |
| Tables | Opens `/tables` | Pressed there |
| Bills | Opens `/orders` | Pressed on the day's orders and one picked |
| Menu, Reports | Leave for `/backoffice/menu`, `/backoffice/sales` | The back office is another app: it has its own pairing and sign-in |
| The profile | Opens its menu | Focus moves to the first choice; Escape, a tap elsewhere or Tab leaving closes it |
| Lock | Ends the session, locally even if the server cannot be told; the order in front kept for the person who left it (ADR-573) | Staff login |
| Close the day | Opens `/shift/close` | Close the day |
| Print queue, Not printed | Opens the print queue sheet | `terminal-print-queue.md` |
| Text size and night | Opens its sheet | The sheet; a choice is drawn and kept at once |
| Retry now | Tries the stream at once | The connection word follows |
| More (waiter) | Opens Floor plan, Your shift, Print queue | Pressed on the floor plan and the shift summary |

## The shift gate

Every screen inside the frame waits on the shift (`shiftGate`, ADR-094):

- **Not yet known:** "Checking the shift", and no screen behind it.
- **No shift open:** a path that would ring up or take money goes to
  `/shift`, the waiter's screens with it. Bills (`/orders`, a bill at
  `/orders/:id`) and Tables (`/tables`) are read (ET-4, ADR-572): yesterday's
  invoice looked up, the table left open overnight; what they would change
  is refused by the server in the till's words. A Z-report just issued can
  still be read at `/shift/z/:n`.
- **The drawer has been counted:** every path goes to `/shift/close`. The
  close is the only way on.
- **A shift open:** the screen asked for stands; `/shift` itself goes to the
  person's own first screen (`landingFor`): a waiter's tables, the order
  screen for the rest (ET-3, ADR-572).

## Text size and night

The device's, not the person's (Phase 19 Task 22a, ADR-499): kept on the
till (`mez.terminal.prefs`, beside the kitchen's `mez.kitchen.prefs`) for
everyone who signs in on it, and drawn before anything else, the sign-in
included. A till starts at Regular, on paper.

- **The sheet**, from the profile's menu on both frames: "Kept on this
  device, for everyone who signs in on it." Then **Text size**, a segmented
  control (Compact, Regular, Large) with "Compact makes titles, rows and
  totals smaller; Large makes every word larger. Buttons keep their size."
  Then **Night**, a switch, "Light words on a dark ground, for a dim room."
  A choice is drawn and kept at once: the screen behind the sheet is the
  preview, so there is no Save.
- **The kitchen's board on a till** (`/pass`) keeps the kitchen's night
  and Regular size; the till's come back when it is left
  (`kitchen-display.md`).

## States

- **Loading:** "Checking the shift" in the middle of the frame.
- **Error:** "Can't reach the mez server to check the shift." with **Try
  again**.
- **Offline:** the frame stays. The header says "Reconnecting", "Server
  unreachable" or "No network" in its colour and its word, at every width,
  with "retrying in 4s" beside it on a desktop, and Retry now beside it. Nothing here needs the internet: the word is about the mez server.
- **Permission denied:** a pill is shown only to someone who can do something
  behind it, so none leads to a refusal. Permissions changed while someone is
  signed in reach the frame at their next sign-in.

## Constraints

- Everything tapped in the frame is 48px or taller. The segments are 48px
  in a 56px header, and a waiter's tile label is 15px, not 12.5 (ADR-014).
- The connection is a colour and a word, never a colour alone. The one
  exception is "Online" below 1280px, on both frames, which is the icon alone:
  only the calm state gives up its word, and its icon is not the crossed-out
  one an offline state shows.
- The clock is the venue's, not the device's, so a tablet set wrong still
  shows the trading day right.
- Nothing in the frame is drawn that does nothing.

## Reference

`mez Desktop POS.dc.html`, D03 POS Order (line 175) and D05 Floor Plan (line
363) for the desktop frame; `mez Tablet Waiter.dc.html`, T01 Waiter Home (line
36) for the waiter's. Left out, and why:

- **Keyboard Shortcuts and Open Cash Drawer** in the status bar: neither
  exists. The drawer opens with a settling receipt (ADR-081).
- **The bell and Table Requests** are built, as a pill that is there only
  while a request waits (`terminal-requests.md`, ADR-212).
- **Search in the top bar:** each screen that searches has its own.

Kept, though the design does not draw it (rule 4): Lock, Close the day,
Print queue and Text size and night under the profile; Floor plan, Your shift and Print queue under a
waiter's More; the Not printed pill, because a receipt that did not print must
not wait for someone to look for it.

Phase 19 Task 3 (ADR-429) takes the T04 frame of `new-claude-design/mez
Terminal Selling.dc.html` for the desktop: the 56px header, the segmented
navigation with Bills, the clock and connection folded in, the venue under
the categories. The waiter's frame waits for Task 19.
