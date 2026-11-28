# Terminal: Tables

The dining room at a glance: every table in service, where it is in its turn,
how many sit at it, how long, and what they owe; and beside it the table
picked, with its order. Built in phase 08 (ADR-087, ADR-088), rebuilt from
D05 in the rebuild's Task 7 (ADR-155, ADR-158), and redrawn from T12 in
Phase 19 Task 11 (the floor, ADR-440; the panel, ADR-441).
`web/terminal/src/floor/`: `TablesScreen.tsx`, `FloorPlan.tsx`,
`TableList.tsx`, `TablePanel.tsx`, `PanelHead.tsx`, `TableOrderView.tsx`,
`TableActions.tsx`, `floor-logic.ts`, `panel-logic.ts`, `tones.ts`. At
`/tables`; `/tables?table=7` opens with that table picked.

Laying the floor out is the back office's (`backoffice-floor.md`).

## Purpose

Seat the next party at the right table in two taps, and see which tables need
something now: an order to send, a bill to take, a table to clear.

## Layout

The floor and the panel inside the frame (`terminal-shell.md`) from 1280px
wide (xl). Below that, the floor alone: the panel is not beside it but over
its right edge, and only once a table is picked (ADR-381, TBS-4). There is
no sidebar (ADR-440): the plan or the list is chosen in the floor's head,
and the day's bills are the top bar's **Bills**.

- **At 1366x768:** floor and panel side by side, the panel's empty state
  while nothing is picked. A floor of up to seven columns fits beside the
  panel without scrolling.
- **At 1024x768:** the floor across the whole width, so a floor of up to
  seven columns fits and every table is in view.
  A tap on a tile lays the panel over the floor's right edge, with a shadow
  and a round close button (X, 48px, "Show the whole floor" to a screen
  reader) at the right of its head; the tiles
  left of it can still be tapped, and the close button gives the floor back.
  While Move, Join or Part is on, the panel is not drawn, so every tile can
  be tapped; Done brings it back. Under 820px tall (`short:`) the section's
  padding and gaps and the panel's head and foot step down.
- **Upright, below 900px** (800x1280; Phase 19 Task 22b4, ADR-503): the
  tables open on the **list**, until a person picks the plan, which is still
  a choice. A table picked opens its panel **under** the floor across the
  width, 55% of the screen's height, over none of it: at 800x1280 the list
  keeps five rows in view above the panel and scrolls the rest, the table
  picked brought into view (a waiter's link may name one far down). Close gives
  the floor back its height. Move, Join and Part take the panel away as
  sideways.

- **The floor's head:** the **areas** as a segmented control when the
  venue has more than one, each with how many tables it has ("Inside 8"),
  the chosen one in ink, **All areas** last; the **plan or the list**, two
  icons in a segmented control at the right ("Floor plan", "Table list" to
  a screen reader). Under them (beside them from 1536px), the tables shown
  by state, which is the legend too: "12 tables", then a swatch drawn as
  the tile is and a count with its word for each state there is, "1 free ·
  5 seated · 2 ordered · 1 paying · 2 paid · 1 to clear", a table paid in
  full as Paid (TBS-14, TBS-24, ADR-394).
- **The banner**, while moving or joining: what to tap next, and **Done**.
- The error line.
- **Floor plan:** the area as the back office drew it, on the sunken ground
  in a card. Empty rows and columns are taken out, so the tiles share the
  room. **A tile takes the room its seats ask for** (T12): each column's
  share of the width is its largest table's, a tile spans the part of its
  column its own seats ask for, and none is wider than its seats allow
  (11rem for a two-top to 19.25rem for eight and more) or narrower than
  92px. A floor too big scrolls. **Each tile, in its state's look**
  (tokens.md, "Tables' six states"): Free the green tint, Seated the blue,
  Ordered an ink outline with its name on an ink head band, Paying the
  mustard, To clear the grey, Paid a solid green with light text. Its name
  at the top left; at the top right **Wants to order** in mustard (or
  "Request" on a narrow tile) while a guest's phone has asked to order
  there, and **Late** in red once the party has run past the venue's
  limit (`late_after_minutes`; never a free table, one to clear, one paid
  in full, or one joined to the party's own, which is Late for it); at the foot its state, an icon and a word, and who is at
  it and for how long ("4 guests · 37m", "2 seats", "No guest count" (never
  "Seated" beside an Ordered chip, TBS-9), "With T4", "Needs clearing")
  with what is owed at the right. The picked tile has an ink ring outside
  its edge. Under "All areas" each area has its name over its grid.
- **Table list:** a card, **Table availability**, with a count and a bar
  for each state and for Paid, apart from Paying, each bar drawn as its
  tiles are; then a table of rows: Table, Area, Guests, Status (with Late,
  and Wants to order, beside the chip), Time, Balance, from 1024px wide.
  Below that (a tablet held upright, TBS-5): Table, Guests with the time
  under it ("Guests · Time"), Status, Balance; Area is left out, and
  Balance never leaves. Area by area, and within one by name the way
  people count ("T2" before "T10"). The picked row is the selected ground
  with an ink ring inside.
- **The panel, `w-rail`, chrome** (T12, ADR-441): the table picked. With
  none, from 1280px: "Pick a table to see its order."; below that it is not
  drawn.
  - **The head:** "Table T4", or "Table T4 + T7" for a joined party, at the
    title's size; for an order, **More actions** (an icon, "⋯") beside it;
    below 1280px the round X. Under the name the state's chip and one line:
    "6 guests · seated 1:32 PM" in the venue's time, "No guest count" for a
    party with none, a free table's seats, "4 seats · left 7:31 PM" for a
    table to clear.
  - **Three figures, for an order:** **Seated** and how long ("17m"), which
    reads **Late**, in red, once the party is late; **Bill** and what it comes to (**Still owed**
    once some is paid, **Paid** in green once it all is); and the kitchen,
    whichever most needs saying: **Not sent** and how many (mustard, the
    count Send takes), **Preparing** (blue), **Ready** (green), **Held
    back**, or **Kitchen** with "None yet", "None" (nothing a station
    makes) or "Served". The bill's figure is the widest of the three.
  - **A free table:** "This table is free.", **Guests** on a stepper (it
    starts at the table's seats, 12 at most; 1 to 99), **Seat and order**
    (the primary, 56px, as on the waiter's tablet, TBS-19) and **Seat 4
    guests**.
  - **A table to clear:** "The guests have paid and gone. Clear it once it is
    laid again, and it is free." and **Clear table**.
  - **A table with one order:** its lines, each with its quantity ("2×"),
    name, choices, its notes ("Note: Extra chutney, no onion") and where it
    stands with the kitchen as a chip: **Ready** on the pass, or the dish
    itself done by the kitchen while the rest of its ticket is made (Phase
    19 Task 14a1, ADR-449), **Preparing** once sent, **Not sent**, **Waits for Dessert** for a course held back,
    **Served** once taken from the pass, or let go by the kitchen's boards
    after their 30 minutes, as the waiter's table says it (the ticket's
    `off_pass`, the server's mark, Phase 20 Task 53); a voided line its Void chip alone; a
    comped one both, Comped under its kitchen word, as it is still made; a
    line no station makes none. No prices: the bill is the
    figure. The order's own notes in a mustard box after the lines. A
    saved order says "Saved. Add to this order brings it back."
  - **The foot of an order:** one primary, 56px, the one the order's state
    calls for: **Add to this order** while the party eats (and for a saved
    order), **Pay ₹770.00** once the order is being paid, **Invoice and
    close** or **Close order** for an order paid and still open. Under it, three across at 48px: **Send 2**
    (or "Sent", or "Send" shut for an order with nothing on it, TBS-10),
    **Bill** (prints the bill, ADR-434, shut as the order screen's is),
    **Pay** (or **Add** when Pay is the primary), **Move**, **Join**, and
    **Fire Dessert** while a course is held back; their icons from 1536px,
    a long word on two lines. Under them, why Pay is shut when it is.
  - **A table with several orders:** "2 orders are open at this table. Pick
    one.", each with its daily number ("#0027"; its id before numbers), item
    count, total and age; once one is picked, "All 2 orders at this table"
    leads back.

**More actions** (beside the name) opens downward: **Order history**,
**Change guests** while the order takes a count, **Part tables** for a
joined party, and **Guests left** for a table seated with nothing ordered.
Move, Join and Fire are the foot's.

## Guests (ADR-644, ADR-646)

**Change guests** opens a sheet, "Guests at Table T4" ("Guests at Table T4
+ T7" for a joined party): one line saying what the order has ("2 guests on
the order now.", or "No guest count yet."), **Guests** on the stepper Seat
uses (1 to 99, opening on the order's count, or on the table's seats within
1 to 12 for an order nobody counted), and **Save**, the sheet's primary,
shut until the number differs from the order's. Saved, the sheet closes and
the tile, the panel and the waiter's screens read the new count. The
waiter's table has the same sheet (`waiter-table.md`).
`floor/GuestsSheet.tsx`, `guests-logic.ts`.

- **Offered where the server takes it**: an order open or part paid. Not
  one saved for later, invoiced (the Z-report read its guests with the
  invoice) or closed: the row is not drawn.
- **Counted on another screen while the sheet is open**: the sheet takes
  the new count, starts its stepper from it and says, in mustard, "The
  guests were counted on another screen: 6 now. Look at the number again."
  Nobody saves over a count they did not see.
- **Refused**, in red at the sheet's foot, the sheet staying open: "The
  guests were counted on another screen. Look at the number again."
  (`covers_mismatch`), "This bill is invoiced: its guests are counted.",
  the till's words for the rest. The order is read again when it is no
  longer as the sheet saw it. A failure that is not about the count
  ("Not sent: the server can't be reached.") is kept if the count then
  moves, with the count after it: "... 6 guests on the order now. Look
  at the number again."
- **A tap on the stepper clears the foot**: the number was looked at.
- **While Save is on its way** the button says "Saving" and the sheet
  stays: Escape, Close and a tap outside wait for the answer.
- **The order saved, invoiced or closed under the open sheet**: the
  stepper and Save shut, and the foot says why in plain ink ("This order
  is saved. Resume it to count its guests.").
- The row says **Change guests**, not "Guests": "Guests left", beside it
  on a table with nothing ordered, lets the party go.

## States and their words

| State | Tone | Tile | Word |
|---|---|---|---|
| free | success | the green tint | Free |
| seated | info | the blue tint | Seated |
| ordered | ink | an ink outline, the name on an ink head band | Ordered |
| settling | warning | the mustard tint | Paying |
| settling, nothing owed | success, solid | a solid green, light text | Paid |
| dirty | neutral | the grey tint | To clear |

Six looks, five turns (tokens.md, ADR-440), always the colour and the word,
and an icon beside the word on a tile. A settling table with nothing owed,
paid in full and kept open for the party's next round (ADR-372), says
**Paid**, not Paying: a word, not a sixth state of the turn (ADR-383), and
solid, so it never reads as Free (TBS-24). The counts name it. Red is Late
and nothing else: Ordered was the rose before ADR-440.

## Move, Join and Part (ADR-088)

Started from More actions on the table in the panel, so the party's table is
already chosen. A banner says what to tap next; taps on tiles then do the
mode's work until **Done**.

- **Move:** "Tap a free table for T4's party". One tap moves the order; the
  mode ends and the panel follows the party.
- **Join:** "Tap a table to join to T4: a free one, or one whose guests go
  on its bill. Tap a joined one to let it go." One tap each, until Done. A
  free table is joined at the tap; a table with guests of its own is asked
  about first (below).
- **Part:** "Part: tap a joined table to let it go".

A joined table shows the party's state and "With T4"; its guests and balance
show only at the party's own table, and tapping it picks that table.
Refusals are a line of words: "T5 has nobody at it. Tap a table with
guests.", "T7 is joined to T4. Tap that one.", and a table with two orders
cannot be moved from here.

### Joining a table with guests (ADR-644, 14; ADR-652)

In Join, a tap on a table that has one order of its own opens a sheet and
sends nothing: two parties made one bill are never made two again.

- **Title:** "Join T7's order to T4's bill?"
- **What goes**, read from T7's order, not from the tile: "3 dishes, ₹241.50
  and 3 guests go onto #0001." With nothing ordered: "Nothing is ordered at
  T7 yet. Its 3 guests and its table go onto #0001." With no guests
  counted: "1 dish, ₹63.00 in all, goes onto #0001." While the order is
  being read, "Reading T7's order", and the button waits; where it cannot
  be read, "T7's order could not be read. Try again, or look at the floor
  again.", and the button is **Try again**.
- "T7's order #0002 ends."
- **"A bill was printed for T7. Take it back."**, in mustard, when one was.
- "This cannot be undone: to pay apart, split the bill when it is paid.", in
  the second ink.
- **Join to T4's bill**, the sheet's one primary, "Joining" while it is sent.
  The sheet stays while it is on its way, and closes when it is done: the
  panel is then "Table T4 + T7" with both parties' dishes, and T7's tile
  "With T4".

A refusal is a line in red above the button, with the table's name and what
to do: "T5's order is put aside. Bring it back first."; "Something is paid on
T6's bill. Finish it on its own, or take the payment back first."; a
discount, a named buyer, a guest paying online, a guest who says they have
paid, an invoiced bill, different tax settings. Where one of the two orders
is no longer there, "T7's order is not there to join any more. Look at the
floor again.", the floor is read again, and the button is shut: the
question was of an order that is gone.

The party that goes is named by every table it holds: "Join T7 + T8's order
to T4's bill?", "T7 + T8's order #0002 ends." They all go.

**A screen that holds the order that went** (ADR-654) is brought to the
bill. The till or a waiter's tablet with that order in front (on the order
screen, mid-order) turns to the bill it joined and says so once, in a
warning toast: "Order #0009 is on bill #0008 now. This is that bill." It
does not start a new order, as it does for one closed elsewhere. A dish
rung up on the order that went and refused, the order being over by then,
is rung up on the bill, and the toast says so ("2 dishes not yet sent were
rung up on it."); one whose answer was lost is left, and counted ("1 dish
may not have gone: check the bill."). The
floor's panel and the waiter's table screen are by table, and follow the
party as they follow any joined table. On Bills, the order that went lists
what went under "Its dishes are on #0008 now.", named and counted with no
price, and has no totals.

Refused at the tap, in the banner's line, with no sheet: a table waiting to
be cleared ("T3 is waiting to be cleared. Clear it, then join it."), one
joined to another party ("T10 is joined to T9. Tap that one."), and one with
two orders ("T5 has 2 orders: the floor can't tell which one to join.").

## Data

- `GET /api/v1/floor/live` (`order.open`), key `["floor", "live"]`: `grid`,
  `areas[]`, `tables[]` (id, area_id, name, seats, shape, x, y, status,
  covers, since, balance, orders[], joined_to, and `at_pass` `{since,
  dishes}`, its food on the kitchen's pass, ADR-487). Read again on the stream's
  `floor_changed`, on any order event, and on a resync. Held above the
  routes, so the order screen names tables from the same read.
- `GET /api/v1/orders/{id}` for the order in the panel, read afresh each
  time its table is picked.
- `GET /api/v1/orders`: the open orders, to describe a table with several,
  and `late_after_minutes`.
- Seat: `POST /api/v1/orders` `{table_id, covers}`, through the order queue,
  so the new order is the one in front.
- `POST /api/v1/floor/tables/{id}/clear`, and `.../release` (Guests left).
  Both answer with the live floor.
- Move: `POST /api/v1/orders/{id}/table` `{from, to}`. Join and Part:
  `POST /api/v1/orders/{id}/tables/join` and `.../part` `{tables}`.
  A table with guests: `POST /api/v1/orders/{id}/join` `{order}`, on the
  bill that stays, naming the order that goes; the question reads both
  orders (`bills_printed` among what it reads).
- Guests: `POST /api/v1/orders/{id}/covers` `{from, to}`, `from` the count
  the sheet showed.
- Send and Fire: the order's `.../send` and its course's fire.
- The clock ticks every 30 seconds for the ages.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| Tap a tile or a row | Picks the table, or the party's own table if it is joined | | The panel shows it; below 1280px it lays itself over the floor |
| The panel's X, below 1280px | Lets go of the table | | The panel goes; the whole floor is in view |
| Seat 4 guests | Opens an order at the table | `order.opened` | Stays on Tables; the button waits until the tile reads Seated, so a second tap cannot open a second order. Seated at another till since the floor was read, it is refused (`table_taken`): the floor is read again, the panel shows that party, a toast says "Table T5 was seated at another till. Look at its order before seating anyone there.", and the ticket that was in front stays (EC-10, ADR-578) |
| Seat and order | The same, then the order screen | `order.opened` | The order screen, on the new order |
| Add to this order, or Add | Brings the order to the front, off hold if it was saved | `order.resumed` if saved | The order screen |
| Send 2 | Sends what waits | `ticket.sent`, `course.fired` | "Sent". Shut while this device still has items on their way to that order |
| Bill | Prints the bill before payment (ADR-434) | `bill.printed` | "The bill is on its way to the printer." |
| Pay, or Pay ₹770.00 | Opens `/pay/:id` | | `terminal-tender.md` |
| Fire Dessert | Fires the course held back | `course.fired` | The lines read Preparing |
| Guests left | Closes the empty order and frees the table | `order.closed` | The tile turns Free |
| Clear table | | | The tile turns Free |
| Move, then a free table | | `order.table_changed` | The panel follows |
| Join, then free tables | | `order.tables_joined` | "Table T4 + T7" |
| Join, then a table with guests | Opens "Join T7's order to T4's bill?" | | The sheet says what goes and that it cannot be undone |
| Join to T4's bill | | `order.joined_into` on T7's order; `order.took_in` and what follows on T4's | "Table T4 + T7", both parties' dishes; the kitchen's MOVED slip |
| A joined table, in Join or Part | Lets it go | `order.tables_parted` | |
| Order history | Opens the order's history sheet | | |
| Change guests, the stepper, Save | Counts the order's guests again | `order.covers_changed` | The sheet closes; the tile and the panel read "5 guests" |
| An area, or the plan or the list | Shows it | | |

The lines are read here and changed on the order screen, where Add
goes.

## States

- **Loading:** "Loading the floor".
- **No tables:** "No tables yet. Lay out the floor in the back office."
- **Error:** the server's words where the floor goes, with **Try again**. A
  floor already read stays on screen while the server is away.
- **An area with no tables:** "No tables in this area."
- **The order will not open:** "Opening the order", then why, with Try
  again.
- **Refused:** the server's words in the panel, over its buttons
  ("Something is on this table's order: void it or take the payment
  first.").
- **Pay is shut:** the same words as Pay on the order screen.
- **Permission denied:** the floor needs `order.open`, which everyone who
  reaches this screen holds.

## Constraints

- Colour and a word on every tile and row, never colour alone.
- Every button is 48px; Seat and order and the order's primary are 56px;
  numbers are tabular.
- No drag and no long press: every action is a tap.
- At 1024 and at 1366 wide a floor of up to seven columns fits with no
  table off screen; a bigger one scrolls sideways (ADR-381). Nothing on a
  tile runs past its edge.
- A move or a join works on one party at a time, and the server decides: the
  mode only chooses what to ask.

## Reference

`mez Desktop POS.dc.html`, D05 Floor Plan (line 363), and for Table List the
"Table availability" card of D06 (line 478). Left out, and why:

- **Reservations, Waitlist, Customers** in the sidebar, and a Reserved
  state: out of v1's scope. **Settings** there: it is the back office's.
- **Edit Layout, Add Table and the zoom:** the floor is drawn in the back
  office, and the plan fits the room it is given.
- **The walls, ENTRANCE and BAR:** the back office's grid has tables only.
- **The waiter's name** in the panel: no table is assigned to anyone.
- **The Guests tab:** an order keeps a count of guests, not who they are.
  Notes are drawn, under their lines, because notes are kept.

Changed: the design's states are Free, Occupied, Needs Bill, Reserved and
Cleaning; a table here goes Free, Seated, Ordered, Paying, To clear, the
five the server knows. The counts sit beside the areas, not in the status
bar.

Kept, though not drawn (rule 4): Seat and Seat and order on a free table
(ADR-158); Clear table; Move, Join, Part, Fire course, Order history,
Change guests and Guests left under More actions; the choice between several orders at one
table.
