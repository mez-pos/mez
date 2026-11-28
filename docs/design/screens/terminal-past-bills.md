# Terminal: Orders, and refunds

The trading day's orders in one table, open and settled together, with the one
picked down the right: where a bill is found again, to give money back, fix a
payment, or print another copy. Built in phase 07 (ADR-083, ADR-084) and
rebuilt from D09 in the rebuild's Task 10 (ADR-160 to ADR-162).
`web/terminal/src/bills/`: `OrdersScreen.tsx`, `OrderPanel.tsx`,
`RefundSheet.tsx`, `BillSheets.tsx`, `orders-logic.ts`, `bills-logic.ts`,
`use-bills.ts`. At `/orders`, and `/orders/:id` with one picked.

## Purpose

A guest back at the counter with a receipt, a cold dish or a card charged
twice gets the right answer in under a minute, with a second person's PIN,
and leaves with a printed credit note.

## Layout

Inside the frame (`terminal-shell.md`). Reached from **Today's orders** on
Tables, under the order screen's "..." and in the open orders sheet, and a
waiter's **Orders** tile (one name for one place, TILL-9, ADR-393).

- **The list, the rest of the width:**
  - **Today's orders** in the serif, and under it "86 orders today · ₹24,580.00
    collected". At the right, **Print queue**, in danger with "(2 not
    printed)" while anything has failed, and **New order** (terracotta).
  - **The tabs**, as pills with their counts: **All**, **To collect**,
    **Open**, **Paid**, **Refunded**, **Voided**. At the right, the search,
    "Search order #, table or pickup code". A counter sale is closed by the
    payment that settles it, and a table's ticket paid in full and kept open
    for the party's next round is listed **Paid**, not Open (ADR-383); an
    order to collect stays Open until it is handed over, under To collect.
  - **The table**, in a card that scrolls: Order #, Time, Table, Type, Items,
    Amount (what was paid, after any cash rounding, as the receipt's TOTAL;
    an open ticket's total, ADR-464), Status, and **View**, from 1280px wide. Below that (TBS-6,
    ADR-381) the time sits under the order's number and the type under the
    table, so six columns are left and Items keeps a real width: at 1024x768,
    beside the panel, Items is about 130px and View is whole. A row is one
    button, 56px; the picked one has the green tint. The number is the
    order's daily number, "#0142" (ADR-431); for an order from before
    numbers, the invoice's once there is one, and "–" before (its time and
    items are columns; its `ord_` id is not a name, TILL-8). The search
    finds "#0142", "0142" or "142" (the number exactly, so "1" is not every
    order with a 1 in it), an invoice's digits, a table and a pickup code;
    not an `ord_` id, which no screen shows. The panel's title is the
    invoice once there is one, with "Order #0142" among its facts, and the
    number before; "Refund INV/26-27/000041?" or "Refund #0142?". A bill from
    an earlier day, found by a search, keeps its invoice number in the
    column: daily numbers repeat day to day.
  - **Before today**, under the day's rows, when a search finds settled
    bills from earlier.
  - **An order to collect** (ADR-253), paid for on a guest's phone: its
    pickup code where a table's name would be, "To collect" as its type,
    and while it has not been handed over, what the kitchen has done with
    it where its status would be: **With the kitchen** or **Being made**
    (mustard), **Ready to call** (green), also once the pass has served it
    to the counter (ADR-667), **Paid** for one made at no station,
    **Cancelled**. Handed over, it is a paid order like any other,
    and keeps its code in the Table column.
  - **To collect**, the tab: those still out, what is ready to call first
    and then the longest waiting. Empty: "No orders waiting to be
    collected."
- **The order, 384px, 440px from 1536px, chrome.** With none picked: "Pick an
  order to see it."
  - **The head:** the invoice number, or before one the time it was opened and
    its first dish ("12:40 PM · Masala dosa", TBS-7), in the serif; where
    and when; and its status chip. Under them, in a tinted band, where the
    money stands: **Amount due ₹500.00** (mustard) while anything is due, else
    **Paid ₹860.00** (green) while anything stands paid; no band for an
    order with neither. So an order paid and still open says Paid in view at
    1024x768 and 1366x768, without scrolling to its totals (TBS-16).
  - For an order to collect, under the head: "To collect · B7K" where the
    table and service are, and while it is out a card, tinted green once
    it is ready: "Call out", the code at the display size in the numeral
    face, and what the kitchen has done.
  - Order (its id, once there is an invoice), Guests, and **Payment**, the ways it
    was paid ("Cash + Card"), or "Not paid yet".
  - **Billed to**, where the order names a buyer (Phase 20 Task 36c2,
    ADR-637): the name in bold, whole, never cut short, and small under
    it the buyer's number after the word the order sends for it ("GSTIN
    27AAACB1234C1ZF"). Beside the label where both fit on one line
    (1366); under it, still at the right, where they do not (the 272px
    panel at 1024, or a long name), so the word is never parted from its
    number. The address is on the invoice, under More. Shown before the
    invoice too: it is who the bill will be to.
  - **Items:** each with its quantity, name, choices, "Voided" or "On the
    house", "1 refunded" in danger, and what it comes to.
  - Subtotal, a row for each tax, Total, **Round off** where cash was
    rounded (ADR-464), Credited and Refunded in danger, Tip, then **Paid** or
    **Amount due** as the one total.
  - **Payments:** each with its method, reference, a chip when it is not
    plainly taken, its amount, and what has gone back on it.
  - **Credit notes:** each with its number, reason and amount.
  - **The foot**, drawing only the buttons that do something (TBS-16,
    ADR-381; it drew seven, some shut, and at 768 tall pushed Paid out of
    sight): for an order to collect still out, **Handed over**, the
    primary, at the charge button's height, above the rest; Open order is
    then secondary. For an order still open, **Open order**, and **Pay**
    beside it while it owes and is not saved; for a reopened bill that owes,
    **Take the balance**. Then, as many to a row as the width holds,
    **Reprint receipt** once there is an invoice, **Refund** (danger) while
    something can be credited and nothing is owed, and **More**, which opens
    upward: **Invoice** once there is one, **Order history**, **Reprint a
    kitchen ticket** while a sent ticket has a line still to make (ADR-467),
    and **Void a payment** while one can be voided. At 1024 that is two rows: Reprint
    receipt, then Refund and More.

**The four statuses**, a colour and a word each:

| Status | Tone | Word |
|---|---|---|
| open | warning (mustard) | Open |
| paid | success (green) | Paid |
| refunded | danger | Refunded |
| voided | neutral, struck | Voided |

## The refund modal (D09)

A modal, "Refund INV/26-27/000042?", in two steps like every approval.

- **What goes back**, three choices, each a radio row with the server's
  figure at its right:
  - **Partial refund, selected items:** each line with anything left, on a
    stepper from 0 to what is left on it.
  - **Full refund:** "Everything on this bill not yet credited".
  - **An amount:** "A part of the bill, not tied to an item", keyed on the
    pad as the pay screen keys money (ADR-569): 1, 5, 0 is ₹150, the point
    starts the paise ("₹150.5" as keyed), and a PC's keyboard keys it from
    anywhere on the sheet.
- **The credit note's figures**, from the server's preview: each line, each
  tax, and the total. On the credit that takes a bill rounded in cash to
  nothing, a **Round off** row above the total, as the invoice printed it
  ("−₹0.28"), and the total is what goes back: all the guest paid
  (ADR-695). Each choice's figure is what goes back, too.
- **Back to:** the payments with anything left, one to choose and what each
  has left; with one payment it is named, not asked. Where the credit gives
  nothing back (the rest of a bill whose payments are all back, its last
  paise and its round off), no payment is asked: "Nothing goes back: the
  guest has had back all they paid. The credit note books the rest of the
  bill and its round off.", and the approval's button is **Issue the credit
  note**.
- A part credit past what a bill rounded down was paid is refused in words:
  "That is more than the guest paid: the bill's cash was rounded down.
  Refund less, or choose Full refund." (ADR-544, ADR-695).
- **Reason (required):** Dish was wrong, Cold or late, Guest changed their
  mind, Overcharged, Goodwill.
- "Refunds appear on the Z-report and in the manager's audit trail."
- Then who approves, their PIN, and **Refund ₹169.00**.

## Sheets

- **Reprint a kitchen ticket** (ADR-467): the order's sent tickets, newest
  first, each its station and time ("Kitchen · 6:49 pm") over what is still
  on it ("2 × Masala dosa"), and **Print again**. A tap prints that one at
  its station headed REPRINT: "The Kitchen ticket is printing again, headed
  REPRINT." A station that works from its display is refused in the sheet:
  "There is no printer set up for this...".
- **Void a payment:** "Void the card payment", "The money was never taken",
  a reason (Card declined after, Charged twice, UPI reversed, Wrong method
  recorded), then the approval. On a closed bill: "The bill reopens so the
  balance can be paid again. Its invoice keeps its number." A counter sale
  paid again closes by that payment, as it did the first time (ADR-571); a
  table's bill stays open at its table (TILL-51). With several payments,
  **Void which payment?** asks first.
- **Reprint receipt:** a reason (Guest asked for a copy, Printer jammed,
  Receipt lost, For the accounts), then the approval.
- **Invoice:** the invoice as issued (`terminal-tender.md`).
- **History:** the order's events (`terminal-register.md`).
- **Print queue:** `terminal-print-queue.md`.

## Data

- `GET /api/v1/orders/today`, fresh for 15 seconds and read again on any
  order event: the trading day's orders (id, number, opened, table, service,
  items, total and its cash rounding, status) and `collected`. The tabs are counted and the rows
  filtered here.
- `GET /api/v1/orders/closed?q=`, only while something is searched: settled
  bills whose invoice or credit note number is `q`, or whose invoice's
  number is the digits in `q` ("42" finds INV/26-27/000042 in any year). A
  barcode scanner types into the search: the receipt's barcode is the
  invoice number.
- An order to collect has `pickup_code` and `progress` on the day's list,
  and nowhere else: the panel is given them from the row. The list is read
  again on any order's event, so a cook's bump moves the row.
- `POST /api/v1/orders/{id}/close` for Handed over, with an
  `Idempotency-Key`: the ticket is closed, and its code is free for another
  order (ADR-249).
- `GET /api/v1/orders/{id}` for the panel, kept current by the stream. Each
  line carries `credited_qty` and `due` from the server, so the steppers
  never count.
- `POST .../credit-notes/preview`, on every change of what goes back;
  `POST .../credit-notes` with the approval, the chosen payment and the
  preview's total. One `Idempotency-Key` per attempt.
- `POST .../tickets/{seq}/reprint`, no body, order.edit (ADR-467).
- `POST .../payments/{id}/void` with the approval; a reprint with its
  approval; `GET .../invoices/{seq}`.
- The credit note prints on the receipt printer through the print queue;
  when any of it goes back in cash, the drawer opens first.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| A tab | Narrows the rows by status | | |
| Arrive at `/orders?tab=open` | Opens on that tab, as close of day's **See open orders** does (TBS-2); any other or no `tab` opens on All | | |
| Type or scan in the search | Filters the day's rows by number or table, and asks for earlier bills by number | | "Before today" under the rows |
| To collect | The orders to collect still out, ready first | | |
| Type a pickup code, whole | Finds that order, out or handed over | | |
| Handed over | Closes the order's ticket | `order.closed` | A toast, "B7K handed over."; the row leaves To collect and reads Paid |
| Tap a row | Opens it in the panel | | The path is `/orders/:id`; picking another replaces it, so Back leaves the screen |
| New order | Opens the order screen | | |
| Open order | Brings it to the order screen, off hold if it was saved | `order.resumed` if saved | |
| Pay | Opens payment on it | | Not drawn for a saved order or one that owes nothing |
| Refund, a choice, a stepper or the pad | Asks for a preview | | The figures redraw |
| Refund, the approval | Issues the credit note | `credit_note.issued`, `refund.issued` | A toast, "Credit note CN/26-27/000001 issued. It is printing."; the panel shows it |
| More | Opens Invoice, Order history, Reprint a kitchen ticket and Void a payment, upward | | A choice closes it |
| A ticket in Reprint a kitchen ticket | Prints it again at its station, headed REPRINT | `ticket.reprinted` | The toast; the sheet closes. No printer there: the words in the sheet, nothing recorded |
| Void a payment, reason, the approval | Voids the payment, reopening a closed bill | `order.reopened`, `payment.voided` | **Take the balance** |
| Take the balance | Opens payment on the bill | | The balance is paid again; no new invoice |
| Reprint receipt | | `invoice.reprinted` | A DUPLICATE prints |

## States

- **Loading:** "Loading today's orders" under the title; "Loading the order"
  in the panel.
- **An order to collect that is not ready:** Handed over is still offered.
  The kitchen may not bump, and the guest is at the counter.
- **Empty:** "No orders yet today."; on a tab, "No orders here yet today.";
  on a search, "No order matches "42"."
- **Error:** the server's words in the table, or in the panel.
- **Nothing left to credit:** no Refund, and "Everything on this bill has been
  credited."
- **No invoice** (a bill closed at nothing): no Refund, Reprint or Invoice,
  and "This bill has no invoice."
- **A bill that owes:** no Refund until the balance is taken.
- **The refund is not ready:** "Choose what goes back.", "Choose the payment
  it goes back to.", "Choose a reason.", or "That is more than this payment
  has left. Refund it in parts, one payment each." (ADR-084).
- **Refused:** the server's reason in the modal ("That's more than is left
  to credit").
- **Offline:** the list and the panel stay as last read; nothing is issued.
- **Permission denied:** the approval lists only those who may give it,
  nobody chosen (ADR-570), and a wrong PIN is refused in it, in words; the
  person signed in needs no more than to reach the screen.

## Constraints

- No arithmetic in the UI: every figure in the refund modal is the
  preview's.
- Refund is the danger button, brick on its tint; Void a payment, under
  More, is always confirmed with an approval. The one green
  here is the way on for an order still open, Take the balance, or Handed
  over.
- A pickup code is never the only thing that says an order is ready: the
  words say it.
- Every number is tabular and right-aligned; every target 48px, a row 56px.
- A refund goes back to one payment per credit note; a larger one is made in
  parts.
- The table holds together at 1024 and 1366 wide with no column cut to
  nothing: below 1280px Time and Type fold into the cells beside them
  (ADR-381), and only a narrower screen scrolls the table sideways inside
  its card.

## Reference

`mez Desktop POS.dc.html`, D09 Orders Refund (line 790). Left out, and why:

- **Filters and Export:** the tabs are the filters there are, and the
  terminal exports nothing (the back office does). Print queue and New order
  stand in their places.
- **Cashier and Waiter** in the panel: an order names people by an id this
  screen cannot read. **"₹1,200 tendered"** on the Payment line: the row is
  the ways it was paid; the amounts are under Payments.
- **Email to guest:** it does not exist.
- **Search by guest:** an order keeps no guest's name.
- **"The kitchen and the guest are both notified":** neither is. A credit
  note is what is issued.
- **"Return everything including tip":** a tip is not on the bill, so a full
  refund is everything on the bill not yet credited.

Kept, though not drawn (rule 4): An amount, as a third way to refund; which
payment it goes back to; the invoice as issued; History; Void on a payment
with Take the balance; bills from before today, by number.
