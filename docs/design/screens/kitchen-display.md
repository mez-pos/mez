# Kitchen: the board

The pass: every ticket a station has to make, in one flow, oldest first, with
the tickets that are ready beside it, read from two or three metres with wet
hands. Built in phase 08 (ADR-090, ADR-091), rebuilt from D10 and D11 in the
rebuild's Task 15 (ADR-175 to ADR-181), fitted to the venue's screens in
Phase 17 Task 10 (ADR-381), made one board with a pass rail from K1 and
K2 in Phase 19 Task 12a (ADR-442: ADR-091's three columns retire), and its
head and foot made one row each in Task 12b (ADR-443).
`web/terminal/src/kitchen/`: `KitchenApp.tsx`, `CookBoard.tsx`,
`KitchenBoard.tsx`, `BoardHead.tsx`, `TicketFlow.tsx`, `TicketCard.tsx`,
`PassRail.tsx`, `ComingNext.tsx`, `BoardFoot.tsx`, `kitchen-logic.ts`,
`board-prefs.ts`, `use-chime.ts`, `use-kitchen-board.ts`.

## Purpose

Start the next ticket, mark it ready when it is on the pass, and see at a
glance which are late and how many of each dish are still to go.

## Where it lives

One board, two ways in:

- **The wall display, `/kitchen`.** Another app of the terminal's bundle. It
  pairs as a **kitchen** device and never asks for a PIN: a screen on a wall
  has nobody to type one. A code for a terminal is refused here, as anywhere
  (ADR-068). Unpaired, it shows Pair (`terminal-lock.md`).
- **A cook signed in on a terminal, `/pass`** (ADR-179). The kitchen role
  lands here. It is the same board with the person's own session, outside
  the terminal's frame and its shift gate, so the kitchen works before a
  shift is open. Their moves carry their name.

Both keep the station on the device (`mez.kitchen.station`).

## Layout

Full screen, on espresso night to start, with a header, the board and a foot
(ADR-381, over ADR-177's paper: tokens.md names ink for the
kitchen; paper stays a choice in the foot). Only the columns scroll, each on
its own. On a screen 820px tall or less (`short:`) the header, the strips, the
bands and the foot give up their padding so the tickets keep the height; no
type gets smaller.

- **Which station is this?** (first run, or Change station): the venue's
  stations as buttons at least 96px tall, in the serif.
- **Head, chrome, one row 56px (48px under `short:`)** (K1, K2, ADR-443):
  the mark; the **station's name** with a chef's hat at `text-total` (28px
  at 768); **All day**, how many of each dish are still to make, new and in
  preparation together, most first, "6 Masala dosa 5 Idli vada", the counts
  in mustard, tabular, on the one line that is left, a dish that does not
  fit hidden whole and the line ending "+3 more"; **Sound on** or **Sound
  off**, a state, not a button (the foot switches it); the connection
  indicator (**Live**, or what is wrong with Retry now); and the time,
  "9:24 PM". The station is what a cook checks from across the pass, so it
  is the title. No stats on the board: prep times are the owner's.
- **Coming next**, a strip under the head, under 1280px wide (from 1280 it
  is in the pass rail), only when a
  later course is held back for this station (ADR-381): where, the course as
  a chip, and the dishes, "T2 Dessert 1 × Lemon tart". One line; its "+N
  more" counts what does not fit and what the server holds past its list.
- A line for someone who may only look: "You can see the board. Starting and
  finishing tickets is the kitchen's."
- **The board** (`TicketFlow`, ADR-442): the tickets to make, New and
  Preparing together, **oldest first, down a column and on into the next**,
  as many columns as the width holds on the `--ticket` floor (240 to 360px,
  tokens.md, ADR-426), each card as tall as what it holds. A card stays
  whole in its column; one taller than any column fills from where it
  starts and goes on into the next, where it picks up under "T6 ·
  continued" in mustard (a line, a note or its button is never split, and
  its button stays with its last line). **Past the screen the board pages,
  it does not scroll**: in the pass rail (from 1280px) or at the end of the
  pass strip (below), never under the tickets, "Page 1 of 3" and **4 more** (in mustard,
  "4 more · 1 new", when any of them came in the last minute, KDS-1), or
  **Next page** when only the rest of a long ticket is there; on a later
  page **Oldest** goes back. The oldest are always on the first page, and a
  board left on a later page goes back to it after a minute untouched. A
  tap is held for 700 ms whenever a card moves, not only on a move (KDS-3).
  With Group by table, an order's tickets sit together at the place of its
  first. With nothing to make: "Nothing to make."
- **The pass** (`PassRail`): the tickets marked ready, newest on top, for
  thirty minutes (the server's `recall_minutes`), then off the board (Task
  14b keeps them in a done drawer). **From 1280px a rail** at the `w-pass`
  width (300px at 1366, 380 at 1920) beside the board: "On the pass" and the
  count in green, then a card for each: where it goes (the daily number
  large, "Counter ·" small), "Ready 2m" in green, what it holds on one line
  ("2× Cappuccino · 1× Masala chai"), and **Recall**, 48px, which asks for a
  second tap ("Tap again to recall", 4 s, KDS-15). "The pass is clear." when
  empty. Under it **Coming next**, then the board's pages. **Under 1280px a
  strip** above the foot, drawn when something is on the pass or the board
  has pages: "On the pass", then each ticket a 48px button, "#0036 Ready
  2m", that recalls it on a second tap, scrolling sideways rather than hide
  one; the pages at its right end.
- **Foot, chrome, one row 56px (48px under `short:`, its buttons 48px)**
  (K2, ADR-443), at 1024 as at 1920: **Change station**; then the kit's
  switches in their `word` layout, each its name and its state as a word,
  On in green or Off quiet: **Sound On**, **Group by table Off**, **Skip
  preparing Off** (KDS-17), **Night On**; and on a terminal, at the right,
  **Lock · Ravi**. No script line (ADR-381).

**At the venue's sizes** (Task 12b, ADR-443), the board's height once the
head, the foot and the strips are paid, and what a three-line ticket with
two modifiers measures today (tokens.md's budget is about 300px; Task 13's
card is to meet it):

| Screen | Board | Pass | Board height | A three-line ticket | Whole on page 1 (target) |
|---|---|---|---|---|---|
| 1024x768 | three columns of about 320px | a strip above the foot | 566px with the pass and Coming next strips | 423px | 3 (6) |
| 1366x768 | four columns of 240px | the rail, 300px | 654px | about 530px | 4 (8) |
| 1920x1080 | four columns of about 360px | the rail, 380px | 944px | about 500px | 4 (12) |

**A ticket card** has a rule down its left and a border in its state's
colour, and 16px of padding (12px under `short:`):

- **Where it goes**, in the serif at `text-display`: "T4", "T4 + T7", or for
  a counter order its daily number, "#0142", with "Counter ·" before it at
  `text-kitchen` (ADR-431). The number is what tells two counter orders apart
  and what the counter calls, and the pair then holds one line in a 1024
  column. A counter order from before numbers reads "Counter" alone, never
  its `ord_` id. "Coming next" names its orders the same way.
- **The timer** beside it as a pill, the digits at `text-display`, tabular:
  "7:42". When the column has no room for both, it wraps under where it goes.
  The timer has its own tone and word against the venue's late time: plain
  under half of it, mustard and **WAITING** from half, the danger tint and
  **LATE** from the late time. The word is `text-xl`, on the digits' line,
  or over them when the card is too narrow for both.
- Under them, one line: its state, **New** (mustard; solid for a minute
  after it arrived, KDS-1) or **Preparing** (blue), since no column says it
  (ADR-442), a chip for a
  later send of the order to this station (its course when a later one,
  "Mains", or **Add-on**; KDS-12, ADR-392), a small icon for how it leaves
  the pass, then who, how and when it was placed: "4 guests · Dine-in ·
  12:20 AM". D10's icon
  tile is gone (ADR-381): on a 300px column it pushed where it goes onto two
  lines.
- The order's notes in a mustard box (`chip-warning`) that starts with
  **Note:**, at `text-kitchen`.
- **The lines:** the quantity and the name at `text-kitchen`, semibold;
  choices under them at `text-kitchen`, normal weight; each of a line's notes
  in a **Note:** box, so a note differs from a choice by more than its colour.
  A line voided after it was sent has its quantity and name struck through
  and a danger chip, **Void**, that is not; the void reaches the board as it
  happens, and chimes two falling notes (KDS-13, ADR-392).
- In Preparing, a bar towards late, mustard, then red once late.
- Its button, full width, 64px: **Start preparing** while New (**Mark
  ready** with Skip preparing on), **Mark ready** while Preparing.

**Coming next (N)** (ADR-181): what this station will be sent when a later
course is fired. Each: where ("T2"), the course as a chip ("Dessert"), and the
dishes ("1 × Lemon tart"). Drawn only when it has rows (ADR-381): in the
pass rail from 1280px, under the pass, with "And 3 more behind these." past
the list; as a strip under All day below that.

**Espresso night** (D11) is the same board on the ink surface: every token
under it turns (tokens.md). Paper is the same board again. Nothing else
differs.

## Data

- `GET /api/v1/menu` for the stations and the courses' names.
- `GET /api/v1/kitchen/{station}/tickets`, key `["kitchen", station]`:
  `tickets[]` (status, sent_at, started_at, ready_at, table, covers,
  service, notes, lines), `stats`, `coming`, `coming_more`,
  `recall_minutes`, `late_after_minutes`. A kitchen device may read it, and
  so may a person with `kitchen.view` on any device.
- The moves, each answering with the board: `POST
  /api/v1/kitchen/orders/{id}/tickets/{seq}/start`, `.../bump`,
  `.../recall`. A kitchen device may make them; a person needs
  `kitchen.work` (ADR-180).
- The wall display's stream is subscribed to `station:{code}` alone; any
  event there reads the board again, and so does a resync. A line voided or
  noted elsewhere carries no station, so the board is also read every 20
  seconds.
- Kept on the device (`mez.kitchen.prefs`): night, sound, group by table. A
  display starts on espresso night (ADR-381, over ADR-177's paper), with
  sound on (ADR-391), in the order tickets were sent. A display that kept its
  choices before ADR-391 takes sound on once, and keeps the rest. A display that kept any of its switches
  before ADR-381 keeps the surface it had until Night mode is turned on.
  Night is set before anything is drawn, so a dark pass is never lit by a
  flash.
- The timers tick every second, on the device's clock.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| Choose a station | Keeps it on the device | | The board. The wall display reloads, to listen to that station alone; a terminal does not need to |
| Start preparing | `.../start` | `ticket.started` | The card says Preparing, in blue, in its place |
| Mark ready | `.../bump` | `ticket.bumped` | The ticket leaves the board for the pass; the order's lines read Ready on the order screen |
| Recall (the rail, or a ticket on the strip) | Asks for a second tap: "Tap again to recall", for 4 s (KDS-15); then `.../recall` | `ticket.recalled` | The ticket is back on the board, New, in its place by age |
| 4 more, Oldest | Pages the board | | The next page, or the first |
| Sound | Toggles the chime | | Two rising notes, twice, half a second apart, when a new ticket arrives (ADR-391) |
| Group by table | Toggles | | In each column an order's tickets sit together, at the place of its first |
| Skip preparing | Toggles, off to start | | A new ticket's button is **Mark ready**: one tap puts it on the pass, for a bar (KDS-17, ADR-392) |
| Night mode | Toggles the surface, on to start | | Off is paper, for a bright kitchen. Kept across a reload |
| Change station | Asks for a second tap: "Tap again to change station", for 4 s (KDS-15); then back to the choice | | |
| Lock (a terminal) | Signs the cook out | | Staff login, on paper |

One move at a time: while one is on its way every button waits, and its own
says "Starting", "Marking" or "Recalling". A tap within 700 ms of the board
moving is not taken: it is a double tap landing on the card that slid into
place (KDS-3, ADR-391). On night every action button has a 2px edge in the
muted ink, 5:1 on the card (KDS-9).

A ticket that arrived in the last minute says **New** in solid mustard;
when one is past the screen, the pager says so in mustard, "4 more · 1 new"
(KDS-1).

## States

- **No stations:** "This venue has no stations yet. Add them with the menu."
- **Loading:** "Loading the stations", then "Loading the tickets".
- **Nothing to make:** "Nothing to make." **Nothing on the pass:** "The
  pass is clear." in the rail; the strip is not drawn.
- **Nothing held back:** Coming next is not drawn (ADR-381).
- **Error:** over the columns, in the kitchen's words, naming the ticket:
  "T4 has already moved on another screen.", "T4 did not move: no answer
  from the server. Tap again." The card stays where it was, and the line goes
  after 8 seconds or at the next move (KDS-14, ADR-391). A board that cannot
  be read says "The tickets could not be read. Trying again."
- **Offline:** the board last read stays; the connection indicator says what
  is wrong, with Retry now, and after 10 seconds without the live stream a
  mustard band under the head (K2's stale band; red is Late) says "Not up to
  date: no word from the server for 12 seconds. New tickets may be missing."
  with **Retry now**, until it is back (KDS-2, ADR-443); the head's
  indicator steps aside meanwhile, so there is one Retry.
- **Sound held back:** sound is on and the browser has not let the page play
  it (after a reload, before anyone has touched it): a mustard band says
  "Sound is blocked by the browser. Tap here to turn it on, so new tickets
  chime." The first tap anywhere on the board turns it on (KDS-1).
- **Permission denied:** a person with `kitchen.view` and not `kitchen.work`
  sees the board with no buttons and the line saying so.
- **Storage blocked:** the station and the switches last until the page is
  reloaded.

## Constraints

- **Type for two metres and more** (ADR-381, over ADR-176's 32px and 20px):
  `text-display` for where a ticket goes and its timer, `text-kitchen` for
  its lines, choices and notes. Both grow with the screen's shorter side (44
  to 56px and 26 to 36px), so a large screen at the pass reads from further
  off. Not the design's 20 and 16. `short:` trims chrome, never these.
- A ticket's button is 64px tall; nothing in the foot is under 48px.
- The card's state gives it its colour (New mustard, Preparing blue); the
  timer keeps its own tone **and its word**. The danger tint here means Late,
  only.
- A card is never removed under a finger: it leaves on its own move, and the
  others close up.
- The chime is made by the browser's own oscillator: no sound file, so it
  works with no internet. A browser lets a page make sound only after a
  touch; the band says so until one comes. A display turned on to a full
  board stays quiet.
- A ready ticket stays for `recall_minutes`, then leaves the board. Nothing
  marks it collected (ADR-090).
- The counts are of tickets, which is what a station is sent: an order sent
  to twice is two.

## Reference

`mez Desktop KDS and Dashboard.dc.html`, D10 KDS Parchment (line 36) and D11
KDS Night (line 158). Left out, and why:

- **"Called Rohan" on a ready ticket:** nothing calls anyone, and the display
  knows no waiter. **Recall** stands there.
- **Settings:** a display has one setting besides the switches, its station,
  so the button says that.
- **Auto advance:** nothing moves a ticket on its own; one that left the
  board unmade would be a lost dish.
- **Mark all complete:** no ticket is "complete" here, and one tap that
  clears a pass has no undo.
- **"Upcoming (next 5)" with minutes to go:** nothing knows when an order
  will be sent. Coming next lists what is known, a later course held back,
  with the course where the design has minutes.
- **"Kitchen Display", the tagline and the script lines** (ADR-381): the
  station's name is the title, and a working screen carries no decoration.
- **The icon tile on a card** (ADR-381): a small icon in the line under where
  it goes stands for it, so where it goes and the timer can share a row.
- **The spot art.**

Changed: the header's "Kitchen Online" is the connection indicator, which
says more when it is not. D10's and D11's stats left the board in Phase 19
Task 12b (ADR-443): prep times are the owner's, and a cook reads tickets.

Kept, though not drawn (rule 4): the station's name as the title, the
all-day strip, Recall on each ready card, the timer's Waiting and Late, the
bar towards late, and Lock for a cook on a terminal.
