# Kitchen: the board

The pass: every ticket a station has to make, in one flow, oldest first, with
the tickets that are ready in the dock under it, read from two or three metres with wet
hands. Built in phase 08 (ADR-090, ADR-091), rebuilt from D10 and D11 in the
rebuild's Task 15 (ADR-175 to ADR-181), fitted to the venue's screens in
Phase 17 Task 10 (ADR-381), made one board with a pass rail from K1 and
K2 in Phase 19 Task 12a (ADR-442: ADR-091's three columns retire), its
head and foot made one row each in Task 12b (ADR-443), and its card redrawn
in Task 13a (ADR-444) and again in Phase 21 Task 19 (ADR-752,
ADR-755), and a line of the order made one row in Task 19b (ADR-753,
ADR-756), its pass rail and foot made one dock in Task 20 (ADR-757), and
its load said in the head, All day a panel, in Task 21 (ADR-758), and made
the one board again in Task 22 (ADR-759: ADR-743's Lanes and Cards
retire). The display chooses its tickets' size (ADR-752; Phase 21 Task
18). Walked and measured whole in Task 23 (ADR-760).
`web/terminal/src/kitchen/`: `KitchenApp.tsx`, `CookBoard.tsx`,
`KitchenBoard.tsx`, `BoardHead.tsx`, `TicketFlow.tsx`, `TicketCard.tsx`,
`Dock.tsx`, `DockPass.tsx`, `AllDayPanel.tsx`, `ComingNext.tsx`,
`DisplaySheet.tsx`, `PassList.tsx`, `use-pass-fit.ts`,
`kitchen-logic.ts`, `dock-logic.ts`,
`board-prefs.ts`, `use-chime.ts`, `use-kitchen-board.ts`,
`use-timer-tone.ts`.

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
  shift is open. Their moves carry their name. It keeps the kitchen's
  night and Regular size over the till's own (`terminal-shell.md`, Text
  size and night), which come back when it is left (Task 22a, ADR-499).

Both keep the station on the device (`mez.kitchen.station`).

## Layout

Full screen, on espresso night to start, with a header, the board and a dock
(ADR-381, over ADR-177's paper: tokens.md names ink for the
kitchen; paper stays a choice under Display). The board pages and does not
scroll; the pass in the dock scrolls sideways. On a screen 820px tall or
less (`short:`) the header gives up its padding so the tickets keep the
height.

- **Which station is this?** (first run, or Change station): the venue's
  stations as buttons at least 96px tall, in the serif.
- **Head, chrome, one row 56px (48px under `short:`)** (K1, K2, ADR-443,
  ADR-758): the mark; the **station's name** with a chef's hat at
  `text-total` (28px at 768), since it is what a cook checks from across the
  pass; **the load**, "13 to make", then "2 late" on the red tint and "3
  waiting" on the mustard when there are any, at 20 from 1280px wide and 15
  under it (ADR-767), by the cards' own tones (a
  ticket with every dish voided is none of them; nothing is said with
  nothing to make); **All day** (below); **the sound's state**, a glyph and
  not a button (Display switches it), mustard when it is off, "Sound on" or
  "Sound off" to a screen reader; the connection indicator (**Online**, as
  every bar says it, or what is wrong with Retry now; under 1280px without
  the countdown to the next try, whose room is the station's name's, ADR-760); the time, "9:24 PM";
  and on a terminal **Lock · Ravi**, a long name cut short (ADR-448,
  ADR-757). No stats on the board: prep times are the owner's. **It gives
  way** under 1280px by the hat and the title's size (24px); upright by the
  mark, the title again (20) and Lock's words (its padlock, 48px); under
  704px by "to make" and All day's words. Late, waiting and the connection
  keep their words at every width.
- **All day**, a button in the head (ADR-752, 9; ADR-758): how many of each
  dish are still to make, new and in preparation together, most first, "10
  Veg Biryani 4 Chicken Club Sandwich", the counts in bold ink, on the one
  line that is left; a dish that does not fit is hidden whole and the line
  ends "+7 more", and with no room for the first it says how many in all,
  "ALL DAY 34". A tap opens **its panel** (`AllDayPanel.tsx`), a column
  beside the board and never over it, as wide as a ticket's floor and in the
  ticket size's type: every dish, then **Coming next** (below), each
  scrolling by itself, and a close, 48px. The board flows again in the room
  that is left, and its keys stay awake. While it is open the head's line is
  empty and the dock has no Coming next. Open or shut is kept on the display
  (`mez.kitchen.allday`); until someone has said, it is open from 1600px
  wide. On a 1024 screen it costs a column. The expo's head has its own load
  and no All day (below).
- A line for someone who may only look: "You can see the board. Starting and
  finishing tickets is the kitchen's."
- **The board** (`TicketFlow`, ADR-442): the tickets to make, New and
  Preparing together, **oldest first, down a column and on into the next**,
  as many columns as the width holds on the `--ticket` floor (190, 236 or
  300px by the display's ticket size, tokens.md, ADR-752), 8px apart, each
  card as tall as what it holds. A card stays
  whole in its column; one taller than any column fills from where it
  starts and goes on into the next, where it picks up under "T6 ·
  continued" in mustard, with the allergy's sign beside it when any dish of
  the ticket carries one (a line, a note or its button is never split, and
  its button stays with its last line). **Where the end of a page cuts it,
  its last part there says so at its foot**, in the same mustard: "3 more
  dishes, page 2", counted as "2 of 4 made" counts them, or "Goes on, page
  2" when all that is left was voided (KDS-44, ADR-761). Where the rest is
  in the next column of the page in view, the foot says "Goes on" with an
  arrow, quietly. The words have a strip of their own, 32px, never over a
  dish. **Past the screen the board pages,
  it does not scroll**: in the dock (below), "Page 1 of 3" and **4 more** (in mustard,
  "4 more · 1 new", when any of them came in the last minute, KDS-1), or
  **Rest of T6 · 4 more** when the page cuts a ticket, "Rest of T6" when
  nothing else is there (ADR-761): the 4 are other tickets, and upright it
  is "T6 · 4 more"; on a later
  page **Oldest** goes back to the first, and from the third **Back** goes
  one page back (EK-3, ADR-584), left to right as the board runs: Oldest,
  Back, then 4 more; a page turned from the keyboard keeps the focus on
  the pager, and after a tap it falls away, so Enter moves the picked
  ticket. The oldest are always on the first page, and a
  board left on a later page goes back to it after a minute untouched. A
  tap is held for 700 ms whenever a card moves, not only on a move (KDS-3).
  With Group by table, an order's tickets sit together at the place of its
  first. With nothing to make: "Nothing to make."
- **The dock** (`Dock.tsx`, ADR-752, 7, and ADR-757), chrome, **one row 56px
  at every width and height**, its buttons 48px: the pass, Coming next, the
  board's pages, **Done today**, **Display**. Words give way before
  controls: under 1280px Recall, Oldest, Back, Done today and Display have
  their word under the glyph, at 12px (KDS-58, ADR-771), and upright (under 900) "On the pass", "Next" and "Page" are
  the glyph or the number alone, each still said to a screen reader. Then
  only the pass gives way: its tickets turn small (ADR-767).
- **The pass** (`DockPass.tsx`), first in it: the tickets marked ready,
  oldest first (Task 22, ADR-580: the plate waiting longest is the one in
  view), for thirty minutes (the server's `recall_minutes`), then off the
  board (Done today keeps them). "On the pass" and the count in green. Each
  ticket is its name at 20px (a counter order by its daily number alone), a
  red **ALLERGY** mark when a dish carries one (ADR-581), "Ready 2m", and its
  buttons. **The name is not a button.** **"Ready 7m" is green, mustard from 5
  minutes and filled red from 10** (KDS-49, ADR-767): two fixed times.
  **When they do not all fit, they turn small** (KDS-50, ADR-767, ADR-769):
  the name at 17px over the minutes, 48px tall, oldest first, as many whole as
  fit, then **+7 more**. Nothing scrolls. An allergy keeps its red sign, a
  voided one its word. A tap on one, or on "+7 more", moves nothing: it opens
  the list below. One with its Undo on offer, or whose tap failed, stays wide
  and in view in its place; of more of those than fit, the newest, and the
  others' Undo is in the list. A ticket that changes its size, or turns red,
  slides the rest, so a tap just after is held (KDS-3).
  **Served**, the screen's primary, where the venue has no expo station in
  service (Task 22, ADR-580): it takes the ticket off every pass to the
  table, "Counter · #0010 served" with Undo for five seconds. With an expo
  the expo serves (ADR-452) and the pass has Recall alone; it follows the
  stations as they change, without a reload. **Recall**, one tap, with Undo
  after (ADR-450). A ticket every dish of which was voided has **Clear**
  alone. **A ticket just marked ready has Undo in their place** for five
  seconds (EK-4, ADR-587, ADR-757), mustard with ink words, in view; a
  keyboard's focus passes from it to Recall, or to the small ticket or
  "+7 more" that takes its place. "The pass is clear."
  when empty.
- **The pass as a list** (`PassList.tsx`, ADR-767, ADR-769), a sheet as Done
  today is, opened from a small ticket or "+7 more": every ticket, oldest
  first, its minutes, its dishes, an allergy boxed with its dish, and its
  Served and Recall, or Undo, or Clear. Opened from a ticket it is in view
  with an ink ring. It closes before a move, so the move's Undo is in view.
  The board's keys sleep under it.
- **Coming next** in the dock, only when a later course is held back for this
  station (ADR-381) and All day's panel, which lists them, is shut: how
  many, what the server holds past its list counted in, and where the dock
  has room the first of them, "T2 Dessert 1 × Lemon tart", cut short. A tap
  opens the panel (ADR-758).
- **Display** (`DisplaySheet`, ADR-743), a sheet: **Ticket size** (ADR-752),
  for the whole card: **Compact**,
  "The most tickets, for a tablet at the station"; **Regular**, to start,
  "For a screen about an arm's length away"; **Far**, "The largest, for a
  screen read from across the kitchen". Then **This display** (ADR-757), the
  switches the foot had: **Sound**, **Late reminder** (off and dimmed with
  sound off; Task 13c2, ADR-448), **Group by table**, **Night**, each
  with a line on what it does. Then **Change station**, which asks for
  a second tap. Then, to be read, **Keys** and **Signs on a ticket** (the bag
  and the allergy's), a station's words or the expo's (`display-help.ts`,
  KDS-58, ADR-771); someone who may only look has no Enter and no Backspace
  there. Every choice is 48px at least; the board behind changes as
  each is tapped, and its keys sleep while the sheet is open. The expo's has
  no Group by table. The size is kept on the
  display (`mez.kitchen.font`); a dish size kept there before it, a per
  cent, is read as Regular.

**At the venue's sizes** (Phase 21 Task 23, ADR-760; the build walked is
the one described here), how many tickets are whole on the first page, by
the display's size, with All day's panel as it starts: open at 1920, shut
under it. The rush of thirteen is ADR-752's mock's (a lab on the night
surface, two on the pass, the expo in service, sound allowed); the rush of
twenty-three is those and ten more. Before is the build of 2026-12-22, its
one size. The phase's "Done when", 13 at 1366 and 10 at 1024 on Regular, is
met.

| Screen, of thirteen | Before | Compact | Regular | Far |
|---|---|---|---|---|
| 1024x768 | 3, in 3 columns | 13, in 5 of 195px | 10, in 4 of 246 | 5, in 3 of 331 |
| 1366x768 | 5, in 4 | 13, of 218 | 13, in 5 of 264 | 7, in 4 of 332 |
| 1920x1080 | 8, in 4 | 13, of 206 | 13, of 270 | 13, of 313 |
| 800x1280 | 4, in 2 | 13, of 190 | 13, in 3 of 256 | 7, in 2 of 388 |

| Screen, of twenty-three | Compact | Regular | Far |
|---|---|---|---|
| 1024x768 | 13 | 10, in 3 pages | 5, in 4 pages |
| 1366x768 | 16, in 6 columns | 13 | 7, in 3 pages |
| 1920x1080 | 23 | 23, in 6 columns | 14 |
| 800x1280 | 20 | 13 | 7, in 3 pages |

On Regular at 1366 a ticket measures, with before after it: T4 (a note,
four portions, a removal) 312px (486), #0002 237 (356, a name on two
lines), T7 (four portions, an allergy) 291 (557), T2 242 (349), #0005 (six
on one row) 169 (276). At no size is a word cut by its card's edge, a
dish's row under its height (40, 48 and 52), or anything in the head or the
dock under 48px. A name of twenty-one letters ("Chicken Club Sandwich")
takes two lines at 1024 and 1366 on Regular. The numbers before ADR-752,
and why the type was held then, are in ADR-444, ADR-506 and ADR-585.

**A ticket card** (K1, K2; Task 13a, ADR-444; redrawn in Phase 21 Task 19,
ADR-752, 4 to 6, and ADR-755) has a 1px edge, and no rule along its top.
**Every size on it is the display's own** (Compact, Regular or Far; the
table in tokens.md, "A kitchen card's three sizes"); in px at Regular:

- **The head band says one word, and its ground is that word's**: **NEW**
  on the card's own ground, **PREPARING** on blue, **WAITING** on mustard,
  **LATE** on red, a hairline under it. New's chip is outlined in no colour, and
  solid in the ink for a minute after it arrived (KDS-1, ADR-768); the other
  three are outlined in their own, on the card's own ground. A ticket with every dish voided says **VOIDED** on
  the card's own ground (KDS-43).
- **Its first row**: **its name** at 28, bold: the table, "T4", "T4 + T7",
  or a counter order's daily number alone, "#0142" (ADR-431); and **its
  timer** at the right, at 20, tabular, "7:42". On a display with keys, the
  card's key before the name, a solid cap.
- **Its second row**, its chips at 14 and its source at 12 (ADR-770): the word; **CHANGED** when the ticket was
  changed after it was sent (below); a chip, outlined, for a later send of
  the order to this station (its course when a later one, "MAINS", or
  **ADD-ON**; KDS-12, ADR-392); then **its source**, cut short and never
  wrapped. The source starts with **how far the ticket is**: "2/4 made"
  once a cook has started it or ticked a dish, or "Not started" on a
  Waiting or Late one nobody has (at a station that skips Preparing, which
  has no Start, "0/2 made"); nothing while it is New, which says it. Then
  who sent it by first name, with an initial where two on the board share
  it; where it came from or how it leaves, when that is a word; a table's
  daily order number, as its paper has it; and its guests ("Kabir · #0017 ·
  2 guests", "Priya · Counter", "From a phone · #0017 · 3 guests"; nobody for
  a guest's phone; KDS-53, ADR-770). What is cut first is the guests.
  **Takeaway is a bag** beside the name, or after the chips when the
  allergy's sign is beside it. When it was placed
  is not said: the timer says how long. An outlined chip draws its line
  inside its box, so the row is one height whatever it holds (ADR-585).
- **Time changes the whole card** against the station's own two times
  (Task 13c1, ADR-447; a kitchen's 8 and 15 minutes, a bar's 3 and 6, set
  on the back office's stations card): from its Waiting time the band and
  the timer's digits turn mustard. **Late alone is loud**: from its Late
  time the band turns red, the timer is a **filled lozenge**, its digits
  dark on the light red (white on red on paper), and the card takes a 3px
  red edge (ADR-767), drawn over its own 1px, so nothing inside it moves. Which is
  worse is said by the fill, not by the hue alone: it holds in a
  photograph with no colour. A card is drawn again when its tone
  changes, not every second (`use-timer-tone.ts`): its tone is read just
  past the next change, at least every 15 seconds, and when the screen is
  shown again, so a tablet that slept never shows a calm card under late
  digits.
- The order's notes in a neutral box with an edge that starts with
  **Note:**, at 14, semibold (ADR-767).
- **The lines**, a row each, whatever the number (ADR-753). **How many is
  in a gutter at the left of every row**, bold at the dish's size, so the
  names start on one line down the card: "1×" in the second ink, two or
  more in the full one (ADR-767). A hairline in the
  line's colour between the rows, there to be seen, each row at a
  label's 1.2: the name at 17, semibold; its choices under it on one
  line at 14, the plain ones in the second ink, "Extra chutney · Ghee",
  then each **removal** on that line in bold ink after a stop sign in red,
  "No onion", said to a screen reader as "Removal:" (Task 13b1, ADR-445;
  ADR-752, 5); a dish with nothing under its name sits in the **middle** of
  its row, its box with it; and each **allergy** in
  a **box of solid red** (Task 23a, ADR-581): white words in bold capitals
  at the choices' size, never smaller (ADR-752), with a warning triangle,
  a band under its dish from where the name starts (a longer name takes
  two lines, never smaller type); a name that does not say
  allergy shows "ALLERGY: PEANUTS". Both by the modifier's kind and never
  its words. **The head says it too, before a dish is read**: the same red and
  sign beside the ticket's name, no word, no taller than the name (KDS-55,
  ADR-765); on the expo's card, an allergy on any of the order's tickets.
  The card's name to a screen reader ends ", allergy". Each of a line's notes in
  a **Note:** box, so a note differs from a choice by more than its colour.
  A line voided after it was sent is its name, struck through, and a chip
  that is not, and nothing else, no choice, note or allergy (ADR-752, 5): **VOID** and why in a cook's words, "VOID ·
  changed their mind", "VOID · wrong item" (the till's reasons; any other
  as its words; ADR-446); the void reaches the board as it happens, and
  chimes two falling notes (KDS-13, ADR-392).
- **A dish tapped done** (Task 14a1, ADR-449; a portion at a time since
  ADR-742): a cook taps the row when one is made, ahead of its ticket. The row is a button at least 48px tall
  (52 on Far, and 40 on Compact, dense on purpose: ADR-752, 3),
  for someone who may work, on a New ticket as on a Preparing one, never on
  a voided line, with a box at its right end. Done, the box is green with a
  tick in it and the words dim, its choices with them, and an allergy's box
  stays as it was;
  it is never struck through, which is a void's. A card that
  may only be looked at has the tick and the number in the same place, and
  no empty box, only its room (ADR-759).
  The head's "2 of 5 made" follows. A second tap takes it
  back.
  **Two or more of a dish count** (ADR-753, ADR-756): each tap is one more
  made, and the box holds how many, empty at none, the number inside a
  green edge, then the tick with the last, when the row dims and takes no
  more taps. While any is made a **minus** is under the quantity and takes
  the last back: what is tapped is the row's left end over its whole
  height, 44px wide (41 on Compact, 60 on Far), as far from the box as the
  row allows. Its room is kept from the start, so no row moves as it comes
  and goes, and what has just come under a finger there, the minus or the
  row, takes no tap for 700 ms (48px on Regular with a choice or with none). Heard as "3
  Masala Dosa, 1 of 3 made" and "Take one back: Masala Dosa, Medium". On
  the pass and on a voided line the row says how many and nothing of what
  is made. The line is done with its last portion. It is the order's
  (`ticket.line_done`, its `unit` the portion), so a second display shows
  it, the till's rail, the floor's panel and the waiter say the dish is
  **Ready** while the rest of its ticket is made, and All day stops
  counting each portion. A tap on a dish is not a tap that sees CHANGED (it is a
  button). Kept and sent in its turn, and held 700 ms after the board moves, as a
  ticket's (ADR-763); a tap that did not take says so, naming the dish: "Masala
  dosa on T4 changed on another screen."
- **Changed since it was sent** (Task 13b2, ADR-446): a line voided or
  noted (a note on a voided line is history, and asks nothing), or the order noted, after the ticket went out; or the party moved to another table before the ticket was served, its head then naming the new one (EC-17, ADR-589: the board hears of it at once, and the station's printer prints a MOVED slip, from where to where); or the ticket came with another table's order when two parties became one bill (ADR-644, ADR-651): it is the same ticket, sent when it was sent, with its dishes made still made, under the bill's number and tables, and its station's printer prints one MOVED slip, "FROM TABLE 7 TO TABLE 4 + 7", unless it was served already. Until a cook has
  seen it the card is framed in 2px of mustard inside its edge, lighter than Late's red, and **CHANGED**
  pulses in solid mustard in the second row, never fainter than its word can
  be read (ADR-765; still, where the device asks for less motion); a tap on the card, or on the chip (a button, for a keyboard), is seeing it, and then CHANGED stays as a quiet outlined chip of the same size. A tap on Start or Ready is not: a cook may start a dish before reading what changed. Past the screen the pager counts them, "4 more · 1 changed", in mustard.
  A later change asks again. What was seen is kept on the device
  (`mez.kitchen.seen`, the newest 200), so a reload does not ask twice; another display
  at the station asks its own cook.
- **Its button** is a quiet bar across the card's whole foot (ADR-752, 6),
  a raised ground with a hairline over it and its word in the ink, 48px
  tall (52 on Far, 44 on Compact), 8px under the dishes (6 on Compact):
  **Start** while New (**Ready** at a station that skips Preparing,
  ADR-451), **Ready** while Preparing, **Clear** with every dish voided.
  **Ready is blue once a cook has begun the ticket** (ADR-767): it was
  started, or, where there is no Start, a dish of it is made. So a Late or
  Waiting ticket says it is in hand from across the room; with no colour the
  tick and the word say it.
  Thirteen solid buttons were the brightest things on the board: **only the
  ticket picked by the keys has the screen's primary** (ink on paper, light
  on night). For five seconds after a recall brought the ticket back,
  **Undo** before it in the same bar, mustard, the two sharing the width,
  so the card is no taller (EK-4, ADR-587). Its focus is drawn inside it.

**Coming next** (ADR-181): what this station will be sent when a later
course is fired. Each: where ("T2", or a counter order by its daily number
alone, "#0024", as its card has it: with "Counter" before it the panel cut
the number off, ADR-760), the course as a chip ("Dessert"), and the
dishes ("1 × Lemon tart"). Drawn only when it has rows (ADR-381): the list
under All day in its panel (ADR-758), with how many at its head and "And 3
more behind these." past the list, and its count in the dock while that is
shut.

**Espresso night** (D11) is the same board on the ink surface: every token
under it turns (tokens.md). Paper is the same board again. Nothing else
differs.

**The Expo board** (Task 14b2b2, ADR-454): a display chosen for an expo
station (ADR-453). The same head, flow, pages and dock (without the pass,
Coming next, Group by table or All day: the expo makes nothing), and in
the flow an order a card, oldest first. **Its head says its load in
orders** (ADR-759): "24 to serve", then "3 all up" in green, "5 late" and
"12 waiting", each order once, in its card's colour; "60+ to serve" when
the server holds more than it sends. **Its pager says an order all up that
is out of view** (KDS-45, ADR-762), on the button that leads to it, which
is then mustard: "3 more · 1 all up", "Oldest · 1 all up" for one on the
first page, "Back · 1 all up" for one between (under 1280px the arrow and
"1 all up"). One any part of which is in view is not counted. The board's
order stays by age. **The card** is the station's turned
to the expo's question: the head band has the table or number, the time
since its first ticket, and **one word**, **ALL UP** whatever the time, or
LATE, WAITING, MAKING, or NEW until a station starts any of it (ADR-765);
then how far it is, "1/2 up", or "Late" on one
that is all up and late, before its source. All up is a green band, and
the timer keeps its time's colour and fill. Under it each ticket, its
station and where it is (**Kitchen** PREPARING, **Bar** READY), its dishes
read-only, a row a line, what is made marked as on the station's card
until its ticket is up. One **Served**, the same quiet bar at the foot of
the card, 48px: "Served", or "Served · Bar" when only some stations'
tickets are on the pass; with nothing up there is no button, and the card
ends with its last dish. Then "#0033 served · Undo" (or "#0033: Bar
served · Undo") for 5 s. It chimes when something reaches the pass, and keeps the
late reminder by the expo's minutes. It listens to the whole venue. A
ticket of a later course says it beside its station as the station's card
does (DESSERT), a later send to the station ADD-ON (EK-6, ADR-592). **Its
keys** (Task 25d1, ADR-592) are a station's turned to the expo: 1 to 9,
and 0 for the tenth, pick an order on the page in view, a key cap before
its name, and its edge and its Served in the ink when picked (ADR-595); the arrows step; Enter or Space serves the picked order,
and with none picked the first in view with something on the pass, so a
bump bar's Bump runs the oldest food up; Backspace is the last Served's
Undo while it is offered, and nothing after (a served order went to the
table, ADR-455); Escape lets go. **Done today** (Task 25d2, ADR-593), in
the dock as at a station, opens a sheet of the orders served today, the
one served last first: each order's table or number, then each Served
that took some of it, "Served 7:40 PM · Bar" and its dishes, an allergy
boxed as on the pass (ADR-581), and "Still on the board: Kitchen" in
mustard while the rest of the order is on the board. Read-only: nothing
in it moves, and the board's keys sleep while it is open.

## Data

- `GET /api/v1/menu` for the stations and the courses' names.
- `GET /api/v1/kitchen/{station}/tickets`, key `["kitchen", station]`:
  `tickets[]` (status, sent_at, started_at, ready_at, table, covers,
  service, notes, lines; a line's `modifiers` are `{name, kind}`, the kind
  only for a removal or an allergy, and a voided line's `void_reason`;
  `sent_by`, a name; `changed_seq`, the event that last changed it since it
  was sent; a line's `done`, ADR-449, and `done_units`, its portions made,
  ADR-742), `stats`, `coming`, `coming_more`,
  `recall_minutes`, `warn_after_minutes` and `late_after_minutes` (the
  station's, ADR-447; the order screen keeps the venue's late time), and
  `skip_preparing` and `ready_when_done` (the station's flow, ADR-451),
  and `shift`, whether the venue is taking orders: `open`, `counted` (the
  drawer is counted, the day being closed) or `none` (EK-8, ADR-594; the
  expo's board has it too). A kitchen device may read it, and
  so may a person with `kitchen.view` on any device.
- The moves, each answering with the board: `POST
  /api/v1/kitchen/orders/{id}/tickets/{seq}/start`, `.../bump`,
  `.../recall`. A kitchen device may make them; a person needs
  `kitchen.work` (ADR-180). **Served** (ADR-452) is a table's, across
  stations: `POST /api/v1/kitchen/orders/{id}/served` (the tickets named in
  `ticket_seqs`, from every station's pass at once) and `.../unserved`
  (those named, back on the pass), answering with the order. A served
  ticket leaves every station's pass; the Expo's board taps it (14b2b), and
  a station's own pass where the venue has no expo (Task 22, ADR-580).
- **The done drawer** (Task 14b3, ADR-455): `GET
  /api/v1/kitchen/{station}/done`, the station's tickets put on the pass
  today and off it now (served, or past the recall window), the newest on
  the pass first, each with `served_at` when served, and `more` past the
  newest hundred. Read while the drawer is open.
- **The expo's Done today** (Task 25d2, ADR-593): `GET
  /api/v1/kitchen/{station}/expo/done`, `orders[]` as the expo's board
  has them, each order with a ticket served today, with its tickets
  served today (`served_at`) and those still on the board (none), the
  order served last first, and `more` past a hundred orders. A station
  that is not an expo is a 404. Read while the sheet is open, again on
  `ticket.served`, `ticket.sent`, `line.voided`, a table changed, joined
  or parted, or a resync (the expo hears the whole venue), and every
  20 s.
- **The expo's board** (Task 14b2b1, ADR-453): `GET
  /api/v1/kitchen/{station}/expo`, every order with a ticket in the
  kitchen or on the pass, the oldest first, each ticket as above with its
  `station`, the stations' names by code, the expo station's own minutes,
  and `more` when more than sixty orders wait (the newest are left off
  whole). A station that is not an expo is a 404. Its screen is 14b2b2; the till's menu names each station's
  `kind`, prep or expo.
- The wall display's stream is subscribed to `station:{code}` alone; any
  event there reads the board again, and so does a resync. A line voided or
  noted elsewhere carries no station, so the board is also read every 20
  seconds.
- Kept on the device (`mez.kitchen.prefs`): night, sound, group by table,
  the late reminder; and, beside them, the ticket size (`mez.kitchen.font`)
  and All day's panel, open or shut (`mez.kitchen.allday`). Skip preparing is the station's since ADR-451, set on
  the back office's stations card; one kept on a device before is left
  unread. A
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
| Start | `.../start` | `ticket.started` | The card says Preparing, in blue, in its place |
| Tap a dish | `.../tickets/{seq}/lines/{line}/done`, or `/undone` when it is done | `ticket.line_done`; and `ticket.bumped` for the last dish at a station that readies with it (ADR-451) | The dish says DONE in green, or not again; Ready on the till and the waiter's (ADR-449). The last dish, at such a station: the ticket goes on the pass with its Undo there (ADR-587), and Undo recalls it, takes the dish back and starts it if it was Preparing |
| Ready | `.../bump` | `ticket.bumped` | The ticket leaves the board for the pass; the order's lines read Ready on the order screen; for 5 s its Recall on the pass is Undo (ADR-450, ADR-587), and a screen reader hears "T6 marked ready" |
| Undo (on its ticket; the toast only for Served, or a recall to a page not in view) | `.../recall`, then `.../start` when it had been Preparing; or `.../bump` for a recall | `ticket.recalled`, `ticket.started`, `ticket.bumped` | The ticket is as it was before the move |
| Served (the Expo board) | `.../orders/{id}/served` naming the tickets on the pass (ADR-452, ADR-454) | `ticket.served` | They leave every pass; the card goes when nothing of it is left in the kitchen; "#0033 served · Undo" for 5 s, and Undo is `.../unserved` naming them |
| Tap a changed card, or its CHANGED | Keeps the change as seen on the device | | The frame goes and CHANGED stays, quiet (ADR-446) |
| A small ticket, or +7 more (on a full pass) | Opens the pass as a list (ADR-767), at that ticket or at the top; held for 700 ms after anything on the pass changes size | | Every ticket with its buttons; a move closes it |
| Recall (on the pass; the ticket's name is not a button, ADR-752) | One tap (ADR-450, in place of KDS-15's second): `.../recall` | `ticket.recalled` with remake | The ticket is back on the board to be made again, New, its dishes to make (EK-9, ADR-597), in its place by age, with Undo beside its Start for 5 s; a Ready's own Undo is `.../unready`, back as it was, its dishes as they were; when its place is on a page not in view, "T6 back on the board, page 1 · Undo" in the toast (ADR-587) |
| 1 to 9, and 0 | Picks the ticket in that slot on the page in view, 0 the tenth (EK-9) | | Its edge in the ink with a 3px ring inside, clear of its name and timer, and its button the solid primary (ADR-450, ADR-595, ADR-752) |
| Arrows | Pick the next or the previous ticket in the board's order, turning the page to it | | |
| Enter or Space | Moves the picked ticket as its button would: Start, or Ready | as Start or Ready | As the button's, with its Undo |
| Served (on the pass; only where the venue has no expo station, ADR-580) | One tap: `.../served`, the one ticket | `ticket.served` | Off every pass; "Counter · #0010 served · Undo" for 5 s, the Undo `.../unserved` |
| Backspace | On the ticket put on the pass last, the line's last since it lists the oldest first (ADR-580): its **Undo** while the pass offers it, five seconds after its Ready here, so its dishes stay as they were (KDS-57, ADR-765); Recall after that | as Undo or Recall | As the button's |
| Escape | Lets go of the pick | | |
| 4 more or Rest of T6, Back, Oldest (on the expo's board each also "· 1 all up") | Pages the board | | The next page; the one before, from the third (EK-3, ADR-584); or the first |
| Sound | Toggles the board's sounds | | Two rising notes, twice, half a second apart, when a new ticket arrives (ADR-391); two falling, twice, when a line to make is voided (KDS-13); two alike, twice, a knock, when a ticket is changed after it was sent and no line was voided (ADR-448) |
| Late reminder | Toggles, on to start; only with Sound on | | Three low notes when a ticket turns late, then every minute while any ticket to make is late (ADR-448) |
| Group by table | Toggles | | In each column an order's tickets sit together, at the place of its first |
| Night mode | Toggles the surface, on to start | | Off is paper, for a bright kitchen. Kept across a reload |
| All day | Opens its panel beside the board, or shuts it, and keeps that on the device (ADR-758) | | The board flows again in the room left, and a tap is held for 700 ms. Its keys stay awake. By a key, the focus stays on the button |
| Next 2 (Coming next, in the dock) | Opens the same panel | | The count goes while the panel is open; by a key, the focus is the panel's |
| Done today | Opens the done drawer (ADR-455); opened by a tap, it gives the focus to the page when it closes, so Enter is the board's (ADR-598); it reads the day each time it opens | | The station's tickets off the pass today, newest first, an allergy boxed as on the pass (ADR-581): "Ready 7:42 PM · Served 7:45 PM", or "· Not served" with **Recall**, which is the pass's (with its Undo); "· Not served" only once a ticket of the day was served, so a venue that never taps Served reads "Ready 7:42 PM" alone (`doneWhen`, 41f). On the expo's board, the orders served today, read-only (ADR-593) |
| Change station (under Display) | Asks for a second tap: "Tap again to change station", for 4 s (KDS-15); then back to the choice | | |
| Lock (a terminal) | Signs the cook out | | Staff login, on paper |

**A tap is kept, and sent in its turn** (Task 26, KDS-46, ADR-763). One move
is out at a time, since each answer is the whole board, and the rest of the
board stays awake. At once its own button says "Starting", "Marking",
"Clearing", "Serving", "Recalling" or "Undoing" and its card's rows dim,
sent or still waiting; a dish dims its own row alone. A ticket on its way
takes no other tap of its own; a second on the same button is one tap. As a
kept tap's turn comes it is looked at against the board as it then is: done
already, nothing is sent or said; gone another way, it is not sent, and the
head says so ("T6 has already moved on another screen."). A
refusal stops nothing behind it. No answer lets go of all behind it: "T6 did
not move: no answer from the server. Tap again. T7 and T9 were not sent: tap
again.", an Undo among them offered again. Leaving the board lets go of what
waits. **A tap not taken says "Not taken"** in an ink plate over the finger
for a second, over the board and moving nothing: one within 700 ms of the
board moving, one on a ticket on its way, a second on a line that counts.
For a key it is over the ticket it would have moved. **The keys** (Task 14a2,
ADR-450): a keyboard or a bump bar, which is one, moves the board without a
hand on the glass. The first of its keys shows each ticket's slot, a key cap
1 to 9, and 0 for the tenth (a bump bar's 0 key), before its state on the
page in view, solid in the ink at 20px so it reads at two metres (EK-9,
ADR-595); a ticket past the tenth is reached by the arrows. The device keeps that it
has a keyboard (`mez.kitchen.keyboard`), so a bump bar's display shows its
slots from the start. The keys move whole tickets; a dish is done by a tap
(ADR-449). Enter and Space on a ticket's own button (the focus a tap
leaves) move the pick when there is one; any other focused button keeps
them, so an Undo is reached by Tab: on the pass, on its card, or in the
  toast (ADR-587). A key move names its ticket,
so it is not held after the board moves, but a held key's repeats move
nothing and two presses inside 700 ms are one. With no pick, Enter passes
over a ticket on its way out, and Backspace is not taken while one is on its
way to the pass (ADR-763). A pick on a page not in
view is shown before Enter moves it. An Undo is for its own move: once the
ticket has moved again it says "T6 has moved since: nothing to undo." A tap within 700 ms of the board
moving is not taken, and says so: it is a double tap landing on the card that slid into
place (KDS-3, ADR-391). On night every action button has a 2px edge in the
muted ink, 5:1 on the card (KDS-9).

A ticket that arrived in the last minute says **New** in solid ink, its
landing being the mustard (ADR-768);
when one is past the screen, the pager says so in mustard, "4 more · 1 new"
(KDS-1). As it arrives it is **seen to land**, once (EK-8, ADR-594): the
4px mustard ring inside its edge, held a second and a half and faded by
the third, where motion is reduced too (a fade, not a movement). A ticket
there when the display first reads the board, after a reload, does not
land, nor one back in New from Preparing or the pass (an Undo, a
Recall), which says New again. One that lands on a page out of view
lands unseen: the pager says "1 new".

## States

- **No stations:** "This venue has no stations yet. Add them with the menu."
- **Loading:** "Loading the stations", then "Loading the tickets".
- **Nothing to make:** "Nothing to make." **Nothing on the pass:** "The
  pass is clear." in the dock.
- **No orders can come** (EK-8, ADR-594): an empty board, a station's or
  the expo's, says why. With no shift open, "No shift is open: no orders
  come until the till opens one."; with the drawer counted, "The day is
  being closed: the drawer is counted, and no more orders come." A
  board with tickets on it says nothing of the shift: they are still to
  finish. Read with the board, so it changes within the board's 20 s
  re-read (no stream event says a shift opened).
- **Nothing held back:** Coming next is not drawn (ADR-381).
- **All day with nothing to make:** the button is its words, and its panel
  says "No dishes to make." Before the board has been read both say only
  "All day", with no number.
- **Error:** in the kitchen's words, naming the ticket, on a red plate laid
  over the left part of the head (the station's name, the load, All day), so
  no card moves and no ticket is hidden (ADR-764):
  "T4 has already moved on another screen.", "T4 did not move: no answer
  from the server. Tap again." Two lines at the most (three under 44rem),
  the newest first. The card stays where it was, and what was tapped on it is
  red with a warning sign: its button or Undo, a dish's box, a button on the
  pass. Both go after 8 seconds, or when that ticket is tapped again; another
  ticket's tap leaves them (KDS-14, ADR-391, ADR-763). A board that cannot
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

- **Upright, below 900px** (800x1280; Phase 19 Task 22b4, ADR-503): as
  many columns as the ticket size leaves room for, as on any screen (at
  800, three of 251px on Compact and Regular, two of 380 on Far; never
  fewer than two; ADR-754, where ADR-503 held two), on the wall display,
  `/pass` and the expo board. The tickets still run
  down a column before the next, so a quiet board at 1280 tall has one
  column in use. The dock is one row here too, its words given way to
  glyphs (ADR-757). The choice of station is two across.
- **Not below 640px wide** (tokens.md, Orientation; Task 22b1): the wall
  display and `/pass` show one line, "Turn the tablet sideways, or open the
  back office", and no board. The board waits under the line, hidden, and
  a bump bar bumps nothing it cannot show; turned back, it is as it was.
- **Type for the display's own distance** (ADR-752, over ADR-381 and
  ADR-444, which held it for two metres while the number of tickets
  dropped): three sizes, fixed in px, chosen under Display; not a share of
  the screen, so a larger screen shows more tickets and not larger ones. By
  an estimate, on an 18.5 inch monitor of 768 lines, a dish on Regular
  reads comfortably to about 0.8 m and a ticket's name can be made out to
  about 2 m: a board read from across the kitchen is set to Far. Within a
  size the chrome gives before the type.
- On Regular and Far nothing that moves a ticket or ticks a dish is under
  48px; on Compact a dish's row is 40 and the button 44. Nothing in the
  dock is under 48px at any size.
- The head band's ground is its word's (New the card's own, Preparing blue,
  Waiting mustard, Late red), **and the word is there**. The danger tint
  here means Late, and a void, only.
- A card is never removed under a finger: it leaves on its own move, and the
  others close up.
- The sounds are made by the browser's own oscillator: no sound file, so
  they work with no internet. A browser lets a page make sound only after a
  touch; the band says so until one comes. A display turned on to a full
  board stays quiet, and one turned on to a late board waits a minute for
  its first reminder. Each sound is a shape of its own, rising, falling,
  level or low, so a cook knows which without looking; one sound for a read
  of the board, a void's before a change's (ADR-448).
- A ready ticket stays for `recall_minutes`, then leaves the board. Nothing
  marks it collected (ADR-090).
- The counts are of tickets, which is what a station is sent: an order sent
  to twice is two.

## Reference

`mez Desktop KDS and Dashboard.dc.html`, D10 KDS Parchment (line 36) and D11
KDS Night (line 158). Left out, and why:

- **"Called Rohan" on a ready ticket:** nothing calls anyone, and the display
  knows no waiter. **Recall** stands there.
- **Settings:** what a display keeps for itself is under **Display** (ADR-743,
  ADR-757).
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
all-day strip, Recall on each ready card, the timer's Waiting and Late, and
Lock for a cook on a terminal.
