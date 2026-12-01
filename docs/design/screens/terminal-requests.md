# Terminal: From the tables

What guests have asked for from their phones and nobody has answered, which
tables say they have paid and nobody has looked (ADR-218), and money a
payment gateway took that is on no bill (ADR-223). Built
in phase 11 Task 4b2 (ADR-209, ADR-211, ADR-212).
`web/terminal/src/requests/`: `RequestsSheet.tsx`, `request-logic.ts`,
`use-guest-requests.ts`, `use-request-chime.ts`. The pill is in
`shell/TerminalShell.tsx`; the mark on a table is `WantsToOrder` in
`floor/FloorPlan.tsx`.

## Purpose

A guest at a table nobody has seated places an order from their phone. It
is a request until a member of staff says someone is really there. So is an
order from a phone at a table that has a ticket open, when that phone is
not yet part of the party there (ADR-262): a table's code never expires, and
whoever photographed it once must not order onto the next party's bill.
This is where staff hear of it, see what it asks for, and accept or decline
it.

## Layout

- **Where it opens from:** a terracotta-tint pill in the top bar, a bell, a
  count and words, on every screen of both frames, only while something is
  waiting: "1 table request" or "3 table requests"; "1 table says paid" or
  "2 tables say paid"; "1 payment to sort out"; and "3 from tables" when
  there is some of more than one. A "says paid" goes as soon as its bill is
  paid or closed on any till: the list is read again when an order with
  such a notice changes (ET-21, Phase 20 Task 47c, ADR-669). **With a payment to sort out the pill is
  in the danger tint**, whatever else it counts.
- **The sheet** (`Sheet`: bottom on touch, a side panel with a mouse), titled
  "From the tables".
- **Paid online, and on no bill,** first, in a card with the danger border
  and tint, at a venue with a gateway when there is one: "A guest's money
  was taken and the bill could not take it. Refund it at the payment
  provider, or record it on a bill by hand. Then say which, here." Each:
  - "Table T5" in the serif, and at the right how long ago
  - "Paid by UPI" (or card, or online) and the amount
  - why the bill could not take it, in a sentence: "The bill no longer owes
    this much: part or all of it was paid another way."
  - "Razorpay payment pay_QwErTy12345678", small, the id in the monospace:
    what to look for at the provider, and what a refund there names
  - **I refunded it** and **I recorded it on a bill**
  - an error line when the server refused
- **Say they have paid,** next, when any table does. Under the heading:
  "Nothing is paid until you record it. Check the venue's phone for the
  payment first." Each:
  - "Table T5" in the serif, and at the right "Said 4 min ago"
  - "Says paid by UPI" and the amount: what the table owed when the guest
    said so, which is the figure to look for
  - "The table owes now" and that figure, in terracotta, only when it
    differs: a round was added since, or part has been recorded
  - **Take payment**, the primary, and **No payment found**
  - an error line when the server refused
- **Want to order,** the requests, oldest first, under that heading when
  both lists show. Each:
  - "Table T4" in the serif, and at the right "Waiting 4 min"; with two
    phones' requests waiting at one table, "Table T4, 1 of 2" and "Table
    T4, 2 of 2", in the order listed (ET-23, ADR-669)
  - **from a phone asking to join** (ADR-262: the table has a ticket open and
    the phone holds no session for it), "New phone at Table T4" instead, and
    under it the bills open there, named (ADR-727): today's as "Asks to
    join #0061, ₹840.00 so far. Join it if it is with that party."; one
    left open on an earlier day, which a close carries, in the request's
    `warning` ink and semibold, "Asks to join #0060, left open since 16
    Nov: ₹2,394.00, ₹1,394.00 still owed. It is not today's bill: give a
    new bill unless it is that party's." (one paid and never closed, "paid
    in full" in place of what is owed); with more than one, "Bills open
    here: #0060, ...; #0062, nothing on it yet. Choose the party's bill, or
    a new one."
  - **which bill**, a row of choices above the buttons (a radio group, the
    reason picker's look): "Join #0060" for each bill open there, the
    oldest first, and "New bill", a bill of the new party's own as a
    second party at the table (ADR-578). Chosen first: the oldest of
    today's bills, or "New bill" where every bill is an earlier day's. A
    table joined to a party's bill offers no new bill. With "New bill"
    chosen, "How many are sitting down?" is asked as for a table's first
    request (ADR-579). Accepting puts the lines on the bill chosen and
    lets the phone order straight through onto it from then on; declining
    leaves it out. A bill that has closed or moved meanwhile is refused,
    "That bill is not open at the table any more. The request shows the
    bills open now: choose again.", and the request is read again. A server
    that names no bill gets the words from before, "Asks to join the
    table's open bill. Accept if it is with the party there.", and no
    choice.
  - each line: the count, the dish, its choices in small print under it,
    the guest's note on it ("Note: No onions"), and what the line comes to
  - the guest's note on the order, where there is one, in the note box the
    table's view has (ADR-600): read before it is accepted, since accepting
    sends it to the kitchen with the lines
  - "3 dishes, before tax" and the subtotal where the venue adds tax to its
    prices; "3 dishes" where they hold it or it charges none (TILL-18,
    ADR-386)
  - for a request that will open its table, "How many are sitting down?"
    and a stepper, starting at the table's seats within 1 to 12, as Seat
    does; the ticket opens with that count (EC-11, ADR-579). A phone
    asking to join is not asked: its party is counted
  - **Accept and send**, the primary, and **Decline**
  - an error line when the server refused
- **On the floor:** a table with a request waiting shows a terracotta mark,
  a bell and a word, where its state chip is: "Request" on a tile under
  1536px wide and "Wants to order" from there, in the Table list's state
  column, and on the waiter's card under the group's word. The tile's
  spoken label ends ", wants to order".

## Data

- `GET /api/v1/guest-requests`, key `["guest-requests"]`, read once and
  again on the stream's `floor_changed` and on a resync. Read only by
  someone with `order.open`.
- The same answer carries `paid`, the tables that say they have paid, and
  `unapplied`, the payments to sort out.
- `joins_open_ticket` on a request: the table has a ticket open now, so the
  request is a phone not yet of that party (ADR-262). It is read when the
  list is, so a request made at an empty table that staff seated since
  reads as joining too, which is what accepting it now does.
- `POST /api/v1/charges/{id}/resolve` with `how`, `refunded` or `recorded`.
- `POST /api/v1/guest-requests/{id}/accept` and `.../decline`, and
  `POST /api/v1/paid-notices/{id}/seen` for No payment found. After any of
  them, whatever the answer, the requests, the live floor and the open
  tickets are read again.
- Held above the routes (`TerminalProvider`: `guests`, `wanting`), so the
  pill, the sheet and the floor read one list.
- Nothing here is worked out on the terminal: the lines, their prices and
  the subtotal are the server's, as priced when the guest asked.

## Interactions

| Action | Does | Then |
|---|---|---|
| The pill | Opens the sheet | |
| Accept and send | Puts the lines on the table's ticket, opening one if it has none with the guests counted, and sends them to their stations | The request leaves the list; the table reads Ordered |
| Decline | Arms: the button reads "Tap again to decline" for eight seconds (four went before a finger did, ET-23); "No payment found" and the charges' two-tap answers the same | A second tap declines; the request leaves the list |

Each answer is said in a toast: "Table T8: sent to the kitchen.", "Table T8:
declined." Once the last request or notice in the sheet is answered, the sheet
closes: an empty sheet over the till said nothing of what was done (TILL-17,
ADR-394). One opened with nothing in it stays, and says so.
| Take payment | Closes the sheet and opens `/pay/{order}` | The table's payment screen, where the UPI payment is recorded as any other. Recording what settles the bill takes the notice off the list |
| No payment found | Arms: "Tap again: no payment" for eight seconds | A second tap puts the notice away. Nothing on the bill changes, and the guest may say so again |
| I refunded it, I recorded it on a bill | Arms: "Tap again: refunded" for eight seconds | A second tap says so, with who and when. It leaves every terminal. Nothing is refunded or recorded by the tap: that is done at the provider, or on a bill |
| Close | Closes the sheet | The pill stays while anything waits |

Each request is answered on its own, also when two are from one table.

## The sound

- The kitchen's chime, two rising notes, when a request, a table saying it
  has paid or a payment to sort out arrives, and again every 30 seconds
  while any of them waits.
- A terminal opened onto requests already waiting chimes for them.
- A browser plays nothing until the page has been touched. The first tap or
  key anywhere is taken as that touch, and signing in is one. A page nobody
  has touched since it loaded is silent, and the pill is what says so.
- There is no switch to turn it off.

## States

- **Nothing waiting:** no pill. The sheet, if open: "No table is waiting to
  order from a phone, and none says it has paid."
- **Loading:** "Loading the requests".
- **Error reading:** the terminal's words for it, in danger.
- **Refused:** the row says why, and the list is read again:
  "Someone has already answered this request.", "This request is from an
  earlier shift. Decline it.", "This table's ticket is on hold or already
  invoiced. Resume it, or decline the request."
- **Offline:** the list stays as last read; an answer fails with "Not sent:
  the server can't be reached." Nothing is queued: an accept sent late could
  send food for a guest who has gone.
- **Permission:** someone without `order.open` has no pill and no mark.

## Constraints

- Everything tapped is 48px or taller.
- Attention is terracotta and a word, never the colour alone.
- A request never opens the sheet by itself: it would land on top of a
  payment being taken.
- Decline is asked twice, on the button. It tells a guest no.
- **A payment to sort out is never put away by anything but a person
  saying what they did.** It is a guest's money on no bill. It outlasts the
  shift, the bill and the table.
- **The two buttons move no money.** The sheet says where the refund is
  made and where a payment is recorded; mez does neither for this.
- Saying which needs `payment.take`.
- **A table saying it has paid changes nothing on its bill**, and the sheet
  says so above the list. Take payment records nothing: it goes to where a
  payment is recorded.
- No payment found needs `payment.take`. Someone without it is refused in
  words, and can still tell a colleague.
- Accept is not asked twice: it is the common answer, and a ticket opened by
  mistake is one staff can void.

## Reference

`mez Desktop POS.dc.html`, D03's top bar: the bell and "Table Requests".
D13, the notifications screen, was not read.

**Left out:**
- A list of notifications of other kinds: only requests exist.
- Opening the table's ticket after Accept: staff are usually mid something
  else. The table on the floor leads to it.

**Changed:**
- The bell is a pill with a count and words, and is absent with nothing
  waiting, as Not printed is.

**Kept that the design does not draw:** how long each has waited; Decline
asked twice; the repeat of the chime; the mark on the table.
