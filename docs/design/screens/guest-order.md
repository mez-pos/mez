# Guest: the orders placed

How each order a guest placed at the table this visit stands. Built in
phase 11 Task 4c (ADR-213). `web/guest/src/`: `Order.tsx` (the screen and
the strip), `order-logic.ts` (one order), `visit-logic.ts` (every order of
the visit), `use-order.ts`. The hash `#order` on a table's path. Paying
first was added in Task 4e5c (ADR-228): `use-charge.ts` and
`charge-logic.ts`, shared with the bill. Following the kitchen was added in
Task 5c (ADR-239). Every order of the visit, where the phone had kept the
last, in Phase 19 Task 23b2a (ADR-510, GST-25).

## Purpose

Tell a guest who pressed Place order the truth about it: the venue has not
answered yet, the kitchen has it, or it was not accepted; and once the
kitchen has it, each thing the kitchen does with it. Never a timer, never a
guess at how long, and never "being made" before a cook has started it. A
second order does not hide the first: a dish the till declined while the
next order went through is told (GST-25).

## Layout

- **The bar,** stuck to the top: back to the menu (GST-23, ADR-513, as the
  bill and the cart have it), "Your order", or "Your orders" with more than
  one, at 20px in the title's weight, and the table at the right in a
  sunken tag.
- **Can't reach the venue,** once, over every order (below).
- **Each order, a card,** newest first (ADR-510): how it stands, its code
  to be called by, what was in it and the total on hairlines, paying for
  it, and its dishes again, in one raised card with the card's shadow, so
  two orders are two things. The time on each tells them apart.
- **How it stands,** the card's head, announced when it
  changes (G5, G6; Phase 19 Task 20b, ADR-492). Its first line is when it
  was placed (below), with a dot, both in the state's colour
  (`orderTone`, tested): mustard while it waits on someone (staff to
  accept it, the guest to pay), blue while the kitchen has it, green once
  it is ready or accepted at no station, red when it was turned down,
  cancelled, or its payment is stuck. Then the words below as a title at
  24px and a line in the second ink:
  - waiting, in mustard: "Waiting for Demo Cafe to accept your
    order. A member of staff will confirm it in a moment. Nothing is being
    made yet."
  - sent, by what the kitchen has done (ADR-236), in blue, then green once ready:
    - "Your order is with the kitchen. Nobody has started on it yet."
    - "Your order is being made. The kitchen has started on it."
    - "Your order is ready. A member of staff will bring it to your table."
    - "Your order is at your table. Enjoy it.", once every ticket of it is
      taken from the pass (Phase 20 Task 47a, ADR-667), the row under it
      with its three steps done and none current. To collect, served is
      still ready: the pass takes it to the counter, not to the guest.
    - "Your order is accepted. It is on your table's bill.", for dishes
      made at no station.
    - in red: "This order was cancelled. Nothing in it is being
      made. Please ask a member of staff.", when every dish in it was voided.
    - "Your order is with the kitchen" alone, for an order the venue says
      nothing more of.
    - once its table's bill is paid (GST-18, ADR-511), the same, with "This
      order's bill is paid." after the line ("Your order is ready. A member
      of staff will bring it to your table. This order's bill is paid."), in
      place of "It is on your table's bill" for accepted, and "Paid, and with
      the kitchen" until a cook starts it. The kitchen's words and steps
      stay: a table that paid early is still waiting for its food. A
      cancelled order is not on the bill and says so as before. Not for an
      order paid first, nor one to collect: each of those was paid before it
      went, and where guests pay first each order's bill is paid while it
      cooks.
  - **The steps,** in the card under the words, while it is on one of
    them: With the kitchen, Being made, Ready, three across, each a word
    under a bar. The bars up to where the order is are in the state's
    colour, and the word of the one it is at bold; the rest are muted. The one it is at is marked for a screen
    reader.
  - Over the foot's buttons, small and muted, once any order is sent: "You
    can order more from the menu at any time. You pay when you are ready to
    leave." Once the newest order's bill is paid (GST-18): "You can order
    more from the menu at any time. It goes on a new bill.", since this
    phone's next order rolls the paid bill (ADR-372, ADR-513).
  - declined, in red: "This order was not accepted. Nothing was
    sent to the kitchen. Please ask a member of staff."
  - under each, small: "Placed at 6:42 PM · 3 minutes ago", by the phone's
    clock, and with more than one order its number in the visit first,
    "Order 2 · Placed at 6:42 PM · just now", the first placed being 1, so
    two placed in one minute are told apart, by eye and by name (GST-43,
    ADR-515); and after five minutes still waiting, "No answer yet? Please ask
    a member of staff: they may not have seen it." (GST-3, ADR-395)
- **What the screen cannot know:** eight seconds after a check first
  failed, while checks still fail, or at once where the phone says it has
  no connection (EG-8, Phase 20 Task 47b, ADR-668), over the cards, once, in
  the warning tone, "Can't reach the venue right now, so this may be out of
  date. Trying again." (GST-3). While checks fail, every order is asked
  about every eight seconds, and all at once when the phone is back online. An order
  the venue answers "not found" for is lost: its card says, in red, "The
  venue no longer has this order. Please ask a member of staff whether it
  is coming.", with no "Waiting", no nudge and no steps, since what the
  phone last knew is no longer the venue's word, and offers **Put these
  back in my cart** (GST-30, ADR-510).
  - unpaid, where guests pay first, in mustard: "Pay to send your
    order. Nothing is sent to the kitchen until this order is paid for."
  - sent after paying first: "Paid, and with the kitchen" until a cook
    starts it, then as any other. The line under the card is "You can order
    more from the menu at any time." and never says "you pay when you are
    ready to leave".
  - the payment taken and not usable, in red: "There is a
    problem with your payment. Your order has not been sent to the kitchen.
    Please show this to a member of staff."
- **What was ordered,** in the card under a hairline: each line's count
  and dish, its choices in small print, the guest's note on it ("Note: No
  onions"), and what it comes to; under the lines, "Note for the order:"
  and the order's note, where there is one (ADR-600). The notes are as the
  venue took them to the kitchen.
- **The total,** under the next: "Total (3 items)", the figure, and
  "Before tax, which is added on the bill." where the venue adds tax ("Before
  tax, which was in what you paid." once its bill is paid), or "Prices
  include any taxes." (GST-2, ADR-386).
- **To pay,** on an unpaid order: under the total, "To pay, with tax" ("To
  pay" where no tax is added) and the server's figure. Then, in the card, **Pay ₹360.00**, the
  primary, and "Card, UPI and more, on the payment provider's own page. Your
  order is sent as soon as it is paid." Above the button, once this phone
  has started a payment, how it stands, with its amount:
  - open, warning: "Waiting for your payment", and **Open the payment page
    again**. No Pay button: a second payment is money to refund.
  - failed, danger: "That payment did not go through. Nothing was taken, and
    nothing was sent to the kitchen. You can try again." Pay is back.
  - taken and not usable, danger: "Your payment was taken, and something
    went wrong. Please show this to a member of staff. They will put it
    right. Do not pay again." No Pay button.
- **At the foot of each card:** **Order this again** (ADR-242), secondary,
  on a sent order unless it was cancelled; a declined, cancelled or lost
  order has **Put these back in my cart**, the primary: its dishes go back
  in the cart it emptied, to change and place again (GST-5, ADR-395). They
  go back once (GST-37, ADR-515): the card then says "Its dishes went back
  to your cart." under its title, in place of what to do, and offers
  nothing, so a second tap adds nothing, and Order more is the primary
  again. The phone keeps that it was done, with the order.
- **Bills:** once the visit's orders are on more than one bill (a paid bill
  rolled into a new one, ADR-372), a line over the first order of each
  earlier bill says so: "Earlier bill · Paid", or "Earlier bill" (GST-38,
  ADR-515). An order on no bill (waiting, declined, lost) starts none.
- **At the foot of the screen:** **Order more** once any order is sent,
  the primary unless a card offers its dishes back (one primary on a
  screen), and **See the table's bill** (`guest-bill.md`). **Back to the
  menu**, secondary, while none is sent.
- **The strip,** over the menu and the cart while the phone remembers an
  order: "Your order: Waiting to be accepted", "Sent to the kitchen",
  "Being made", "Ready", "Accepted", "Cancelled", "Not accepted" or "Not
  found", with " · Paid" after it once its table's bill is paid ("Sent to
  the kitchen · Paid", GST-18), a band in the state's tint with its ink on it, and **View**. With
  more than one order it names the newest ("Latest order: Being made") and,
  on a second line, what an earlier one needs the guest to see: "1 earlier
  order not accepted", "2 earlier orders cancelled", "1 earlier order not
  found", "1 earlier order to pay for", or with more than one kind
  "Earlier orders: 1 not accepted, 1 to pay for". An earlier order waiting,
  with the kitchen or ready is not repeated, nor one dealt with: a
  declined, cancelled or lost order is said until its dishes are put back
  or its card has been on screen while the page was showing (at least 60%
  of its words, or of the screen where they are taller, so a card below
  the fold, or a sliver of one, is not taken as seen); one to pay for until
  it is paid (GST-37, ADR-515). Each line is a band in its own tone: the
  newest in its state's ("Latest order: Ready" green), the earlier line red
  once an earlier order was not made, mustard for one to pay for, so good
  news is never drawn red (GST-37; it was the loudest of the two, ADR-510).
  A newest order not made that the guest has dealt with keeps its words
  and View in the sunken band, quiet, for the rest of that visit; the page
  loaded again leaves out every order dealt with before it loaded, and says
  the newest of the rest, or has no strip (EG-8, Phase 20 Task 47b,
  ADR-668: "Your order: Not accepted" came back on every visit). The
  first line is at least 44px tall. The whole strip is the button, named in full
  for a screen reader, the words in the order they are seen ("Latest
  order: Sent to the kitchen. 1 earlier order not accepted. View"): its
  words are a live region, which a button's name leaves out, so it was
  "View" alone until ADR-492. A stuck payment turns its order's card red,
  not the strip, which is not told of the charge. It sits with
  the screen's head in one sticky block, so it is in sight wherever the page
  is scrolled: a decline is never scrolled out of view (GST-4, ADR-395).

## Data

- `POST /order/api/t/{code}/orders` with the cart as dish ids, choice ids
  and counts, and an `Idempotency-Key`. Everything shown here is from its
  answer: the names, the prices and the subtotal are the server's.
- **The phone's session** (ADR-262) goes with it as `X-Guest-Session`. Only
  an order from a phone whose session is bound to the table's open ticket
  goes straight to the kitchen. With no session, at a table that has a
  ticket, it is a request staff accept, and this screen is the waiting one
  as for a table's first order. So too with a session the landing handed
  out before the table's ticket opened, as a second phone that landed while
  the first one's order waited holds: the venue takes it as none, and the
  order asks to join at once (EC-13, ADR-701). A session the venue refuses (401
  `guest_session_required`: from an earlier sitting, another table, or none
  at an empty table) is dropped, the landing read again, and the order sent
  once more with what it gave, or with none. Once staff accept an order
  from a phone that had no session, its own address answers `session` with
  the one made for it, until the phone first sends it; the phone keeps it,
  and its next order goes straight through.
- **The key** is drawn the first time a cart is sent and kept with what was
  sent, in `localStorage` under `mez.order-key.<code>`. The same cart sent
  again goes with the same key and is the same order; a cart that changed
  gets another. It is forgotten once the venue has the order.
- **The orders placed** are kept under `mez.placed.<code>`, a list,
  newest first, and a second tab of the phone on the table takes up the
  list as the first leaves it, so both list the order (ADR-666): for each the key, what was sent, and the answer. Each is
  forgotten three hours after it was placed, and the list keeps twelve at
  most, the oldest let go first. What is read back is not trusted: each
  entry is checked as one order, and one that is not is left out without
  the rest. A page from before ADR-510 kept one order there, not a list: it
  is read as a list of one.
- **How each stands** is asked at `GET /order/api/t/{code}/orders/{round}`
  (ADR-238), which answers the order and, once sent, `progress`. Each order
  at its own pace, one question at a time for each, looked at every two
  seconds; every order at once when the page opens and when the phone comes
  back from a locked screen; not while the page is hidden. An answer that
  lands after its order was let go changes nothing:
  - waiting or unpaid: every 8 seconds
  - just sent, and not asked about yet: at once
  - with the kitchen or being made: every 10 seconds
  - ready: every 30 seconds, since only a recall moves it. A paid bill
    changes none of these: the food is still followed
  - cancelled, declined, or sent with nothing said of the kitchen: no more
  - answered "not found" (404): no more, and the order is lost (above)
- `bill_paid` on that answer: the order's bill has something on it and
  nothing left to pay (GST-18, ADR-511). It stays once the bill is closed.
- Whether an order has been asked about since it was sent is kept with it
  (`tracked`), so "nothing said of the kitchen" is the venue's answer and
  not a question still to ask.
- What the order took leaves the cart when the venue has it, and not
  before; anything added meanwhile stays (GST-26, ADR-510).
- **Paying,** `POST /order/api/t/{code}/orders/{round}/charge` (ADR-227): the
  phone goes to the address it answers, if it is https. The charge it
  started is kept under `mez.round-charge.<code>.<round>`, each order's
  apart (ADR-510; one under `mez.round-charge.<code>` from an older page is
  still read), for 45 minutes, and is asked about every 4 seconds while it is open
  (`GET .../bill/charge/{id}`). When it has an answer the order is asked
  about again at once, and reads sent.
- **Back from the gateway** the address is the table's alone: a phone that
  started a payment for the order it remembers opens on this screen.
- An unpaid order asks every 8 seconds, as a waiting one does, so a
  payment the venue found out about another way still shows.

## Interactions

| Action | Does | Then |
|---|---|---|
| Place order, on the cart | Sends the cart | This screen, as the venue answered |
| Order more, Back to the menu | The menu | The strip stays over it |
| Order this again | Adds this order's dishes to the cart | The cart, with them in it and anything it had before. Nothing is placed |
| View, on the strip | This screen | |
| The phone's Back | The cart, now empty, or the menu | |
| Pay | Starts the order's charge | The gateway's page; then this screen |
| Open the payment page again | The gateway's page | |

## States

- **Placing:** the cart's button reads "Placing your order" and is off;
  Clear is hidden, and the steppers, **Add more dishes** and Back are shut,
  so what is shown is what goes (GST-26). A second tap sends nothing. A
  dish added from the menu meanwhile, by the phone's own Back, stays in the
  cart when the order is placed.
- **Not placed:** the cart stays as it was, with why above the button:
  - a dish or its choices moved: the server's own sentence ("Chocolate
    brownie is no longer available. Take it out of your cart to order the
    rest."), and the menu is read again, so the cart takes the dish out and
    says so
  - the venue is shut: "Ordering is closed right now. Ask a member of
    staff."
  - the table's bill is being settled, or it has too many orders waiting:
    the server's sentence, which names a member of staff
  - not reached: "Can't reach the venue, so your order was not placed.
    Check your connection and try again." It goes once the venue answers
    again: the table is asked every eight seconds, and at once back online
    (ADR-668).
  - anything else: "Something went wrong and your order was not placed. Try
    again, or order at the counter."
- **Paying could not be started:** under the button. The gateway refusing
  or unreachable: the server's sentence. The order already paid, gone, or
  from a closed shift: said, and the order is asked about again.
- **Ordered again, and a dish has gone from the menu or its choices have
  changed:** the cart says so, by name, as it does for any cart: "Chocolate
  brownie is no longer available and was taken out of your cart." Said on
  the screen it came up on, the menu or the cart, and gone once the guest
  moves on from it (ADR-668).
- **Ordered again, and the cart cannot take it all:** the cart says "Your
  cart could not take all of that order: it holds 20 of one dish at most."
- **No order remembered:** `#order` shows the menu.
- **Storage refused:** the order is remembered as long as the page.

## Constraints

- A guest is never told an order is being made before the venue accepted it,
  nor before someone in the kitchen started it.
- No step is timed or guessed, and no sentence says how long. Each is an
  event on the order, read from the venue.
- The steps are words as well as bars: never colour alone.
- No price on this screen is worked out on the phone.
- Money is integer minor units, never a float.
- The same order is never sent as two: one key for one cart, and a second
  tap while placing does nothing.
- Ordering again places nothing. It fills the cart from the ids and counts
  the phone sent, never from a name or a price, and the guest places it
  from the cart at today's prices.
- Whether an order was paid for is the venue's server's to say. Nothing in
  the address a gateway sends a guest back with is read.
- Pay is never offered while a payment may yet land, or has.
- The guest's bundle is 53.0 KB gzipped of 60 (Phase 19 Task 23b2a).

## Reference

`mez Mobile Customer.dc.html`, M04's Place Order (line 245). M05, Order
Tracking, was not read: the steps here are the ones the kitchen records.

**Left out:**
- "Your order is secure".
- The tip, and the taxes by name: the bill has them (4d).
- **Special instructions.** The kitchen has nowhere to read one yet; the
  cart says "Allergies or a special request? Please tell a member of staff."
- A time until the order is ready: nothing in the venue knows one.
- "Served", "on its way": no event says an order left the pass.
- Each dish's own step: an order is one thing to wait for, ready when all
  of it is.
- A list of past orders to order again from (M10): the phone shows this
  visit's orders, and no earlier visit's.
- The receipt is `guest-receipt.md`. An order to collect, with its pickup
  code, is `guest-collect.md`.

**Kept that the design does not draw:** the waiting and declined states
(ADR-209), the strip, and every refusal.

**The second language** (`new-claude-design/mez Guest Ordering.dc.html`,
G5 and G6; Phase 19 Task 20b, ADR-492). Taken: a plain card with when it
was placed, in the state's colour with a dot, over the title; the steps in
the state's colour; the lines and the total on hairlines in Geist's own
figures. Kept against it: the venue's own words for each state ("Waiting
for Corner Cafe to accept your order", where G5 says "Waiting for the
staff"; G5's "It usually takes under a minute" is a guess, which this
screen never makes) and three steps from the kitchen, where G5 and G6
draw four with Accepted (an order with the kitchen has been accepted, so
the step says nothing the title does not). Not taken, the server carrying
none of it: G6's progress per dish and "Accepted by Meera at 1:48 PM";
G5's "Connected to Corner Cafe · checked 3 s ago" on every check (the
screen says so only when checking has failed twice, GST-3, ADR-668).
