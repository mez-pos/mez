# Waiter: a table, and Move and Join

One table's own screen: who is at it, what they ordered and where each
course stands in the kitchen, and what to do next. Built from T03 and T06 in
the rebuild's Task 13 (ADR-169 to ADR-171), redrawn from W3 in Phase 19 Task
19b (ADR-488). `web/terminal/src/waiter/TableDetail.tsx`,
`TableDetailOrder.tsx`, `TableItems.tsx`, `MoveTable.tsx`, `table-logic.ts`,
`move-logic.ts`. At `/waiter/table/:id`. The top bar there is **Back**
alone (`terminal-shell.md`).

## Purpose

Standing at a table, know what has reached the kitchen and what is waiting
at the pass, and fire, send, bill or move the party without leaving it.

## Layout

A head, then two columns; the items scroll.

- **The head:** "Table T4" (or "Table T4 + T7" for a joined party) at the
  title's size; the table's state as the till's chip (**Ordered**,
  **Seated**, **Paying**, **Paid**), or **Saved** for an order put aside;
  **Late · 1h 07m** in red past the venue's minutes; the order's daily
  number small ("#0142", ADR-431); at the right "4 guests · seated 7:14 PM"
  (and how it is served, for an order not eaten in), **Note**, **Guests**
  while the order takes a count (open or part paid; not saved, not
  invoiced), and **History**. Guests opens the till's sheet, "Guests at
  Table T4" (`terminal-floor.md`, Guests; ADR-646), which rises from the
  foot on the tablet: the stepper on the order's count, and **Save**.
- **The items, a card, the rest of the width:**
  - The order's notes first, each a mustard box.
  - "2 items still to send" with **Send to kitchen**, while any wait, held at
    the top as the items scroll: a Send sends everything waiting, so it is the
    order's, not a course's. Shut, it says why ("Put aside: Add to the order
    brings it back to send it.", or items rung up here still on their way).
  - Course by course: "1 · First" in the small capitals ("Items" for an
    order with no courses, "No course" for the lines without one beside
    courses), and a chip for where the course stands (ADR-488): **Served**
    (quiet), **Ready at the pass** (green, every dish of it a station makes
    up or served, up being on the pass as the server says it), **With the
    kitchen**, **To send** (mustard), **Held** (blue)
    with **Fire Dessert** beside it on the next course held back; no chip for
    a course nothing of which a station makes. A dish the boards have let go
    is served: the server marks its ticket `off_pass`, by its own clock, and
    the till's table and order screen read the same mark (Phase 20 Task 53,
    ET-15). The order is read again whenever the floor's `at_pass` for the
    table changes, so its lines turn Served as the pass card leaves. Each line: "2×", its name, its choices under it, what it comes
    to; a line marked **Ready** or **Served** where it is ahead of its
    course.
- **The right column, the rail's width (`w-rail`):**
  - **At the pass**, a green card while food of the order waits there:
    "Ready since 7:48 PM · 2 dishes" (the live floor's `at_pass`, ADR-487).
    It is the kitchen's to clear (ADR-180); the card says it.
  - The totals, folded: "7 items · incl. GST ₹59.05" and the total.
  - **Who the bill is to** (Phase 20 Task 36d2, ADR-639; `BuyerRow`),
    once anything is on the order: **Add buyer details**, or a row of the
    button's shape, "Billed to" over the name in semibold and the number
    after the order's word for it, **Change** on the label's line. It
    opens **Bill to** (`terminal-register.md`, Sheets), which rises from
    the foot on the tablet. These three scroll if they must; what follows
    never does.
  - Why Print or Take payment is shut, when one is ("Resume this order to
    print its bill.", "Wait for every item to be added."); then four equals:
    **Print bill** (the till's rules, ADR-434), **Take payment** (or **Close
    order**, **Invoice and close**, for an order paid and still open),
    **Move**, **Join**; and **Add to the order**, the one primary, 56px.

## Move and Join (T06)

A modal titled by what it does, "Move Table T4" or "Join Table T4"
(ADR-577), with "8 items · ₹2,445.00 · 6 guests" under the title; its
button says "Join" before a table is chosen, as its tab does.

- **Move** and **Join** as the till's segmented control (`floor/segment.ts`,
  the till's words for them, ADR-488); it opens on whichever button was
  tapped.
- A line saying what to pick: "Choose the destination table", or "Choose free
  tables to join to this party, or a table with guests to put on this bill.
  Tap a joined one to let it go."
- **Every other table as a tile**, area by area: its name and a word. A free
  one is green, "Available · 4" (its seats), and can be taken. One joined to
  this party is blue, "Joined", and can be let go in Merge. In Join, another
  party's own table with its one order is a raised tile with how it stands
  ("Ordered", "Paying"), and a tap on it asks (below). The rest are dimmed
  and say why not: a table to clear, one joined to another party, one with
  two orders; and in Move, every table with guests.
- **Cancel**, and a button that says what it will do: **Move to T5**, **Join
  T5 and T8**, **Let go T7**, **Join T5 and let go T7**.
- **A table with guests, in Join** (ADR-644, 14; ADR-653): the till's
  question, "Join T2's order to T1's bill?", as a sheet over the modal
  (`floor/JoinOrderSheet.tsx`, `terminal-floor.md`, "Joining a table with
  guests"): what goes, that T2's order ends, a printed bill to take back,
  that it cannot be undone, and **Join to T1's bill**. A refusal is said in
  the sheet, with the table's name. Agreed, the sheet and the modal close
  and the title reads "Table T1 + T2". It is its own request: where free
  tables are picked and not yet joined, the sheet closes and the modal
  stays, with them, for its own button. Where the other order turns out to
  be gone, the tiles are read again.

## Data

- The live floor, held above the routes, for the table and its party.
- `GET /api/v1/orders/{id}`, read afresh on opening and kept current by the
  stream.
- `GET /api/v1/menu` for the courses' names; `GET /api/v1/venue` for the
  zone; the venue's late minutes from the open ticket.
- The order's `.../send`, its course's fire, `.../notes` and `.../bill`,
  and `.../buyer` and `.../buyer/remove` for who the bill is to;
  `.../covers` `{from, to}` for its guests.
- Move: `POST /api/v1/orders/{id}/table` `{from, to}`. Join and let go:
  `.../tables/join` and `.../tables/part`, one request for each table, in
  turn.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| Back | The tables | | |
| Note | The order's note sheet | `note.added` | A box at the head of the items |
| History | The order's history sheet | | |
| Guests, the stepper, Save | Counts the order's guests again | `order.covers_changed` | The head reads "5 guests · seated 7:14 PM" |
| Add buyer details, or the Billed to row | Opens **Bill to** | `buyer.set`, `buyer.cleared` | The row names the buyer, or is Add buyer details again |
| Fire dessert | Fires that course | `course.fired` | The course says With the kitchen |
| Send to kitchen | Opens Confirm and send | `ticket.sent` on sending | The courses say With the kitchen |
| Print bill | Prints the bill | `bill.printed` | "The bill is on its way to the printer.", or why not |
| Take payment | Opens the bill | | `waiter-bill.md`. Reads **Close order** or **Invoice and close** for an order paid and still open |
| Move, a free table, Move to T5 | Moves the party | `order.table_changed` | This screen follows it to T5 |
| Join, tiles, Join | Joins or lets go, a table at a time | `order.tables_joined`, `order.tables_parted` | The title reads "Table T4 + T5" |
| Join, a table with guests, Join to T1's bill | Asks, then `POST /api/v1/orders/{id}/join` `{order}` | `order.joined_into` on the other order; `order.took_in` and what follows on this one | The title reads "Table T1 + T2", with both parties' dishes |
| Add to the order | Brings the order to the order screen, off hold if it was saved | `order.resumed` if saved | `waiter-order.md`; its back arrow returns here |

## States

- **Loading:** "Opening the table", then "Opening the order".
- **A table with no one order** (free, to clear, or with several): this
  screen is not for it and sends on to Tables with the table picked. A
  waiter's card for a free table or one to clear never leads here
  (`waiter-home.md`).
- **The table is gone from the floor:** "This table is not on the floor any
  more." with **Back to the tables**.
- **Error:** the server's words, with **Try again**.
- **Refused:** the server's words over Send, or in the modal.
- **A merge part done:** if one table is refused, the ones before it stand,
  and the modal says what was refused.
- **Items still on their way** from this tablet to this order: Send is shut
  until they land, so it cannot overtake them.

## Constraints

- Colour and a word on every chip.
- Add to the order is 56px; everything else 48px or more.
- One primary: Add to the order. Print bill, Take payment, Move and Join are
  equals.
- Lines are read here and changed on the order screen.
- A note keeps neither a time nor a name, so none is shown.

## Reference

W3 in `new-claude-design/mez Waiter Tablet.dc.html` (not in the
repository); before it T03 Table Detail (line 247) and T06 Transfer Merge
(line 489) in `mez Tablet Waiter.dc.html`. From W3, changed, and why
(ADR-488):

- **"At the pass", not "Mains are at the pass":** a table's food on the pass
  is any station's and any course's.
- **Fire is a secondary button**, not W3's dark one: one primary on a
  screen.
- **Send to kitchen** stays, though W3 draws no order still to send: a line
  rung up and not sent has to go from somewhere.
- **Note and History** in the head: W3 has neither, and both were here.
- **The old Order status steps** (Placed, Sent, In preparation, Ready,
  Served) are gone: each course says where it stands.

From T03, left out, and why:

- **Guest QR orders, the "Rohan" and "QR Order" tabs, the QR chip on a line,
  and "(5 waiter, 3 QR)":** nothing feeds them before the guest channel
  (phase 11), and a line does not say who rang it up.
- **Preferences, Split bill, Print KOT, and the pencil on the name:** nothing
  does them from here. A split is made on the bill.
- **Mark as Served:** the pass is the kitchen's to clear (ADR-180); the
  expo or the kitchen serves it (ADR-452).
- **"~6 min" on In preparation:** nothing estimates it.
- **A note's time and author.**
- **"Guest QR sessions follow the table"** in the modal: phase 11. **Notify
  the kitchen of the new table number:** the kitchen's board reads the table
  from the order, so it follows untold.

Changed then: "Request Bill" became **Take payment**, since the waiter
takes the payment, and **Print bill** prints one for the guests to read
first.
