# Guest: the order placed

How the order a guest placed stands. Built in phase 11 Task 4c (ADR-213).
`web/guest/src/`: `Order.tsx` (the screen and the strip), `order-logic.ts`,
`use-order.ts`. The hash `#order` on a table's path. Paying first was
added in Task 4e5c (ADR-228): `use-charge.ts` and `charge-logic.ts`, shared
with the bill. Following the kitchen was added in Task 5c (ADR-239).

## Purpose

Tell a guest who pressed Place order the truth about it: the venue has not
answered yet, the kitchen has it, or it was not accepted; and once the
kitchen has it, each thing the kitchen does with it. Never a timer, never a
guess at how long, and never "being made" before a cook has started it.

## Layout

- **The bar,** stuck to the top: "Your order" at 20px in the title's
  weight, and the table at the right in a sunken tag.
- **How it stands,** a card on the raised ground, announced when it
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
    - "Your order is accepted. It is on your table's bill.", for dishes
      made at no station.
    - in red: "This order was cancelled. Nothing in it is being
      made. Please ask a member of staff.", when every dish in it was voided.
    - "Your order is with the kitchen" alone, for an order the venue says
      nothing more of.
  - **The steps,** in the card under the words, while it is on one of
    them: With the kitchen, Being made, Ready, three across, each a word
    under a bar. The bars up to where the order is are in the state's
    colour, and the word of the one it is at bold; the rest are muted. The one it is at is marked for a screen
    reader.
  - Under the card, small and muted, for a sent order: "You can order more
    from the menu at any time. You pay when you are ready to leave."
  - declined, in red: "This order was not accepted. Nothing was
    sent to the kitchen. Please ask a member of staff."
  - under each, small: "Placed at 6:42 PM · 3 minutes ago", by the phone's
    clock; and after five minutes still waiting, "No answer yet? Please ask
    a member of staff: they may not have seen it." (GST-3, ADR-395)
- **What the screen cannot know,** under the card: after twenty seconds
  of failed checks, in the warning tone, "We can't reach the venue right
  now, so this may be out of date. Trying again."; once the venue answers
  that it no longer has the order, in the danger tint, "The venue no longer
  has this order. Please ask a member of staff." (GST-3)
  - unpaid, where guests pay first, in mustard: "Pay to send your
    order. Nothing is sent to the kitchen until this order is paid for."
  - sent after paying first: "Paid, and with the kitchen" until a cook
    starts it, then as any other. The line under the card is "You can order
    more from the menu at any time." and never says "you pay when you are
    ready to leave".
  - the payment taken and not usable, in red: "There is a
    problem with your payment. Your order has not been sent to the kitchen.
    Please show this to a member of staff."
- **What was ordered,** a card: each line's count and dish, its choices in
  small print, and what it comes to.
- **The total,** a card: "Total (3 items)", the figure, and "Before tax,
  which is added on the bill." where the venue adds tax, or "Prices include
  any taxes." (GST-2, ADR-386).
- **To pay,** on an unpaid order: under the total, "To pay, with tax" ("To
  pay" where no tax is added) and the server's figure. Then a card with **Pay ₹360.00**, the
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
- **At the foot:** **Order more**, the primary, once sent; under it
  **Order this again** (ADR-242), secondary, unless the order was
  cancelled; and **See the table's bill** (`guest-bill.md`). **Back to the
  menu**, secondary, while waiting or declined. A declined or cancelled order
  has **Put these back in my cart**, the primary: its dishes go back in the
  cart it emptied, to change and place again (GST-5, ADR-395).
- **The strip,** over the menu and the cart while the phone remembers an
  order: "Your order: Waiting to be accepted", "Sent to the kitchen",
  "Being made", "Ready", "Accepted", "Cancelled" or "Not accepted", a band
  in the state's tint with its ink on it, and **View**. The whole strip is
  the button, named in full for a screen reader, the words in the order
  they are seen ("Your order: Being made. View"): its words are a live
  region, which a button's name leaves out, so it was "View" alone until
  ADR-492. Its tone is the order's: a stuck payment turns the order's card
  red, not the strip, which is not told of the charge. It sits with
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
  as for a table's first order. A session the venue refuses (401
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
- **The order placed** is kept under `mez.placed.<code>`: the key, what was
  sent, and the answer. It is forgotten after three hours, and what is read
  back is not trusted. The phone remembers one order, the latest.
- **How it stands** is asked at `GET /order/api/t/{code}/orders/{round}`
  (ADR-238), which answers the order and, once sent, `progress`. Not while
  the page is hidden, and at once when the phone comes back from a locked
  screen:
  - waiting or unpaid: every 8 seconds
  - just sent, and not asked about yet: at once
  - with the kitchen or being made: every 10 seconds
  - ready: every 30 seconds, since only a recall moves it
  - cancelled, declined, or sent with nothing said of the kitchen: no more
- Whether an order has been asked about since it was sent is kept with it
  (`tracked`), so "nothing said of the kitchen" is the venue's answer and
  not a question still to ask.
- The cart is emptied when the venue has the order, and not before.
- **Paying,** `POST /order/api/t/{code}/orders/{round}/charge` (ADR-227): the
  phone goes to the address it answers, if it is https. The charge it
  started is kept under `mez.round-charge.<code>` with the order's id, for
  45 minutes, and is asked about every 4 seconds while it is open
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
  Clear is hidden. A second tap sends nothing.
- **Not placed:** the cart stays as it was, with why above the button:
  - a dish or its choices moved: the server's own sentence ("Chocolate
    brownie is no longer available. Take it out of your cart to order the
    rest."), and the menu is read again, so the cart takes the dish out and
    says so
  - the venue is shut: "Ordering is closed right now. Ask a member of
    staff."
  - the table's bill is being settled, or it has too many orders waiting:
    the server's sentence, which names a member of staff
  - not reached: "Can't reach the kitchen, so your order was not placed.
    Check your connection and try again."
  - anything else: "Something went wrong and your order was not placed. Try
    again, or order at the counter."
- **Paying could not be started:** under the button. The gateway refusing
  or unreachable: the server's sentence. The order already paid, gone, or
  from a closed shift: said, and the order is asked about again.
- **Ordered again, and a dish has gone from the menu or its choices have
  changed:** the cart says so, by name, as it does for any cart: "Chocolate
  brownie is no longer available and was taken out of your cart."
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
- The guest's bundle is 51.9 KB gzipped of 60 (Phase 19 Task 20b).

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
- A list of past orders to order again from (M10): the phone remembers
  one order, the latest.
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
screen says so only when checking has failed for twenty seconds, GST-3).
