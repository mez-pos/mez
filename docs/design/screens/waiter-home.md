# Waiter: Home

Where a waiter lands: what needs a waiter now, then every table. Built from
T01 in the rebuild's Task 11 (ADR-163, ADR-164) with seating and clearing
added (ADR-171), and redrawn from W1 in Phase 19 Task 19a (ADR-487).
`web/terminal/src/waiter/WaiterHome.tsx`, `SeatTable.tsx`,
`waiter-logic.ts`, `table-logic.ts`; the tiles are the till's
(`floor/FloorPlan.tsx`, `TableTile`) and so is the filter
(`floor/segment.ts`). At `/waiter`, inside the waiter's frame
(`terminal-shell.md`).

## Purpose

See at a glance which table needs something, and be at it in one tap.

## Layout

A working screen (W1): no greeting, script line, promo card or leaf. The
tables scroll; the foot does not.

- **The filter**, the till's segmented control (`floor/segment.ts`): **All**,
  then **Free**, **Seated**, **Ordered**, **Paying** and **To clear**, a
  table's turn in the till's own words (TBS-11, ADR-381, ADR-394), each
  with its count; the chosen one in ink. At the right, the search behind an
  icon, 48px; opened, "Search table number", folding back to its icon when
  it is left empty.
- **Needs you**, three cards at most, each one tap from its table (ADR-487):
  - **T3 · At the pass**, "Ready 1 min ago · 2 dishes": food of its
    orders bumped to the kitchen's pass and not yet served, within the
    boards' 30 minutes (`at_pass` on the live floor). A concierge bell in
    the success ink. Opens the table.
  - **T4 · A phone wants to order**, "Asked 3 min ago": a guest's request
    nobody has answered, dated from the table's first. A phone in the
    mustard ink. Opens the frame's requests sheet, where every request is
    answered.
  - **T5 · Ready to clear**, "Guests left 4 min ago". Sparkles in the quiet
    ink. Asks to clear it.
  Food first, since it goes cold, then a phone, then a table to clear; the
  longest waiting first within each, and each kind a card before any has a
  second, so food left on the pass never hides a guest asking to order. Every table counts, whatever the
  filter shows. Each icon stands bare, in no tinted circle or square
  (tokens.md).
- **The tables**, each the till's own tile (T12, ADR-440): its name on its
  head with Request and Late as badges, its state's word with its icon, who
  is there since when, what is owed; Free, Seated, Paying and To clear in
  their tints, Ordered an ink outline with an ink head, Paid solid green.
  The grid is `auto-fill` on the register tile's floor (`--tile`): five
  across at 1024, six at 1366, nine at 1920; every tile 112px tall on a
  screen 820px tall or less (`short:`), 124px above it.
- **The foot, chrome:** **Open orders** with their count, and **New order**,
  the primary, 56px.

**At 1024x768 and 1366x768** all twelve of the demo venue's tables are in
view under the filter and the three cards, in three rows and two.

| Group | Table states | Tone | Word |
|---|---|---|---|
| free | free | success | Free |
| seated | seated | info | Seated |
| ordered | ordered; settling with nothing owed, whose tile says **Paid** in solid green (ADR-383) | ink | Ordered |
| paying | settling, something owed | warning | Paying |
| clear | dirty | neutral | To clear |

## Data

- The live floor, `GET /api/v1/floor/live`, held above the routes and read
  again on the stream's floor and order events (a bump and a serve are
  order events). Each table's `at_pass`, `{since, dishes}`, is its food on
  the pass (ADR-487).
- `GET /api/v1/orders`: the open orders, for the count.
- `GET /api/v1/guest-requests`: the phones asking to order, held above the
  routes with the frame's pill.
- Seat: `POST /api/v1/orders` `{table_id, covers}`. Clear:
  `POST /api/v1/floor/tables/{id}/clear`.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| A segment of the filter | Shows that group | | |
| The search's icon | Opens the search, its field focused | | Left empty, it folds back |
| **At the pass** | Opens the table's screen | | `waiter-table.md` |
| **A phone wants to order** | Opens the frame's requests sheet | | `terminal-requests.md` |
| **Ready to clear** | Asks "Clear Table T5?" | | Confirmed, the card goes and the tile turns Free |
| Search | Finds tables by name; "t 10" finds "T10" | | |
| A tile with one order | Opens the table's screen | | `waiter-table.md` |
| A free table's tile | Opens **Seat Table T7**, a sheet from the thumb's edge (W2, ADR-488): "Seats 6. How many are sitting down?", ten keys (1 to 9, and **10+** with a stepper from ten), **Seat only** and **Seat 4 and take the order** (the primary) | `order.opened` | Seat and take the order goes to the order screen; Seat only stays here. Seated at another till first, the sheet says "That table isn't free any more. Look at the floor again." (EC-10, ADR-578) |
| A tile to clear | Asks "Clear Table T4?" | | Confirmed, the tile turns Free |
| A joined table's tile | Stands for the party's own table | | |
| A table with several orders | Opens Tables with it picked | | Its panel asks which |
| Open orders | Opens the day's orders | | `terminal-past-bills.md` |
| New order | Starts a fresh order and opens the order screen | | Its bar asks for a table and how it is served |

## States

- **Loading:** "Loading the tables".
- **No tables:** "No tables yet. Lay out the floor in the back office."
- **Nothing in a group:** "No tables here right now." A search with no match:
  "No table matches "9"."
- **Error:** the server's words, with **Try again**.
- **A clear refused:** a toast, "Couldn't clear T4: ...".
- **Offline:** the cards stay as last read; the top bar says "Server
  unreachable" with Retry now.

## Constraints

- Colour and a word on every card, tile and segment, never colour alone.
- Every target is 48px or more; the tiles and cards are far past it, for a
  hand that is not looking.
- One primary: New order.
- Every table at the venue is listed, not this waiter's own: no table is
  assigned to anyone. So the line reads "the tables", not "your tables".

## Reference

W1 in `new-claude-design/mez Waiter Tablet.dc.html` (not in the
repository), before it T01 in `mez Tablet Waiter.dc.html`. Taken from W1 and
changed, and why (ADR-487):

- **The needs' icons stand bare**, not in tinted squares: no icon in a
  circle or a square on a working screen (tokens.md).
- **"At the pass", not "Mains at the pass":** a table's food on the pass is
  from any station and any course.
- **Five tiles across at 1024, not four:** the grid takes the register
  tile's floor (`--tile`), and all twelve fit either way.
- **No line of kitchen progress on a tile** ("Mains ready", "2 of 5
  ready"): the tile is the till's, and the card above says what is on the
  pass.
- **New order, not "Takeaway order":** the order it starts asks how it is
  served; it is not always a takeaway.
- **The frame** (Tables, Bills, More in W1) is the waiter's own
  (`terminal-shell.md`), drawn before this task.
- **Reserved:** not a state a table has (D06 is out of scope).

Kept, though not drawn (rule 4): seating a free table and clearing one from
here (ADR-171), so the commonest two things need no trip to the floor.
