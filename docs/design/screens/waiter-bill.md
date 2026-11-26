# Waiter: the bill

Settling a table at the table: how they are paying, a guest at a time if
they split it, then close the table. Built from T05 in the rebuild's Task
14a (ADR-172); redrawn as W5 in Phase 19 Task 19c (ADR-489).
`web/terminal/src/waiter/WaiterBill.tsx`, `BillLines.tsx`, `BillCollect.tsx`,
`BillShares.tsx`, `bill-logic.ts`; the split panel, the tip row and the
payment rules are the payment screen's (`terminal-tender.md`). At
`/pay/:id` for whoever works from the waiter's frame. The top bar there has
no navigation: the bill carries its own way back.

## Purpose

Take the money for a table in one place, a guest at a time, and leave the
table ready to clear.

## Layout

A head over two columns. At 1024x768 everything down to the button is in
view for a bill nobody shares.

- **The head:** the way back, a secondary button named for the table ("T12",
  or "Tables" for an order with none); **The bill** at the title's size; at
  the right **Print the bill** before there is an invoice ("BILL - NOT A TAX
  INVOICE", no number, ADR-434; shut by the till's rules, `billBlock`), and
  **Print receipt** in its place once there is one.
- **The left, the rail's width** (`BillLines.tsx`): what was had, a line
  each (the count, the name, its amount), scrolling; under it, ruled off,
  **who the bill is to** (Phase 20 Task 36d2, ADR-639; `BuyerRow`): **Add
  buyer details**, or "Billed to" over the name in semibold and the number
  after the order's word for it, with **Change** until the invoice (a
  name past two lines is cut at two here, so the dishes keep their
  room; the sheet has it whole); it
  opens **Bill to** (`terminal-register.md`, Sheets) and stays, with no
  Change, on a paid bill, where the sheet says why the bill takes no
  buyer. Under that the till's
  folded totals (the bill with the tax in it, what is paid, what is still
  owed). Only where it is not the balance already, with a tip or for one
  guest's share: **Tip, apart from the bill** and **To collect** at the
  total's size, "from Guest 2" on a line under it.
- **The right:**
  - **How are they paying?** Four tiles in a row: **Card**, **UPI**,
    **Cash** as one choice, the chosen one in ink, and **Split**, a toggle
    in the same ink when on, which opens the shares. A bill opens on UPI.
  - **The shares** (`BillShares.tsx`), while Split is on: **Split
    equally**, **By item**, **Custom** as the till's segmented control. For
    an equal split, "Split between" a stepper "guests" (Split starts it at
    2; 1 to 20), and "₹230.00 each" at the right. A row for each share: its
    number, its name ("Whole bill" for one, else "Guest 2", or "The rest"),
    a word under it (**Awaiting payment**, **Collecting now**, **Paid ·
    UPI**), its amount, and **Collect** on one still waiting. A paid row is
    the success tint with a tick. **Change the split**, once the shares are
    settled.
  - **Collecting ₹230.00 from Guest 1**, on a split bill.
  - **The tip:** the payment screen's tip row (`TipCard`): 5%, 10%, 15%,
    each with what it comes to, and **Custom**, which opens the keypad for
    it; a second tap on the chosen tip takes it off. A tip over the venue's
    ceiling says "Over 50%: needs a manager", and the button opens the
    approval first (ADR-261).
  - **The amount, in a card.** For card and UPI: "Key this on the card
    machine" or "Show the venue's UPI code to Guest 2"; the sum at the
    total's size, the tip in it, the largest figure on the screen; "The tip
    of ₹59.00 is in it, and is kept apart from the bill on the invoice."
    when there is one; and **Slip reference** or **UPI transaction ID**,
    optional. For UPI at a venue that has given a UPI address (`upi_code`
    on the venue), under the sum, **Show the code** (secondary, a QR icon,
    48px; Phase 20 Task 38c, ADR-658): a sheet, **Pay by UPI**, with the
    venue's code for this share and its tip at 288px (256px on a screen
    820px tall or less), the sum, "To Saffron Lane Cafe ·
    saffronlane@okhdfcbank", and "Turn the screen to Guest 2: they scan
    and pay. This tablet is not told when they have: check their phone,
    then mark it paid."; **Close** closes it (not Done: nothing is done
    until the button on the bill is pressed). The code and what stands in
    for it are the payment screen's (`terminal-tender.md`, "Waiting, with
    the venue's UPI code"): "Drawing the code" (while the bill is being read
    again, too), or why there is none, with **Try the code again** or
    "Close this, and look at the bill again.". It is at a tap and not drawn in the column:
    the bill opens on UPI with the tip still to choose, and a code that
    changed as the tip was keyed would be scanned too soon. A tip over
    the venue's ceiling gets no button, and one line in its place: "A tip
    over the venue's limit gets no code here: Guest 2 scans the venue's
    own." (the approval is asked with the payment, ADR-261, and no code
    is shown for a sum nobody may record yet). For cash: **Cash received**, a field with "Tap an amount, or
    here to key one"; four quick amounts, exact first (the share and the
    tip); the keypad once the field is tapped, keying money as it is said
    (200 is ₹200, the point for paise; ADR-568); **Change to return**.
  - **The button**, full width, 56px, the one primary, saying what the
    waiter has just seen: **Card went through · mark paid**, **UPI came
    through · mark paid**, **Cash received**. It holds at the foot of the
    column as it scrolls, so in a split of three on the tablet it is in view
    for every guest (ET-12, ADR-576).
- **Paid in full**, in place of the right column once nothing is owed: a
  tick in the success green, standing bare; the heading at the title's
  size; how it was paid and "Invoice INV/26-27/000042"; "Tips, apart from
  the bill ₹59.00" when there were any; **Change to return** at the total's
  size in the success tint when cash is owed back; "The receipt went to the
  print queue with the payment."; and **Close table** (the primary, 56px;
  **Close order** for one with no table), with why it is shut under it.

## Data

- The order in front, as on the payment screen.
- `POST /api/v1/orders/{id}/split`: an equal split is the server's live
  answer, asked again as the guests are counted, until a payment begins.
  From then its shares are settled: what is left would divide differently.
- `POST /api/v1/orders/{id}/payments`, with the same amount, tip, reference,
  cash received (ADR-624) and `Idempotency-Key` rules as the payment screen.
  A share is paid whole, in one payment.
- `GET /api/v1/orders/{id}/upi-code?amount=&tip=` (ADR-656), while the
  sheet is open, for the share being collected and its tip, as the
  payment screen reads it (`use-upi-code.ts`): the code is for the sum
  beside it or it is not shown.
- `POST .../close`; a reprint with its approval.
- `POST .../buyer` and `.../buyer/remove`, the order in front's own
  commands (`use-ticket.ts`), as on the payment screen.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| A method tile | Chooses it | | Nothing keyed for the last one carries over; the keypad is put away |
| Split | Opens the shares at two guests; off again, the whole bill | | Shut once a payment has begun on the shares |
| The stepper | Counts the guests | | The rows and "each" redraw from the server |
| By item, Custom | Opens the payment screen's split panel over this screen, the guests as columns (ADR-439); its arrow is **Back to the bill**, and there the mode reads By amount | | **Complete split** brings its shares back as rows |
| Collect on a row | Makes it the share being collected | | Nothing keyed for the last one carries over |
| A tip | Sets the tip; a second tap takes it off | | The sum to key and To collect move |
| Custom | Opens the keypad for the tip | | Keys typed onto an offered tip start afresh |
| Show the code | Opens **Pay by UPI**, the venue's code for this share and its tip | | The guest scans; **Close** closes it. Nothing is recorded: the button below still is what records the payment |
| Card went through, UPI came through, Cash received | Sends the payment | `payment.tendered` | A toast, "UPI payment recorded · Guest 2"; the row reads Paid; the next waiting share is collected |
| The last share | The settling payment issues the invoice | `invoice.issued` | Paid in full |
| Print the bill | Queues the bill on the receipt printer, another copy each tap; shut while one is out | `bill.printed` | A toast, "The bill is on its way to the printer."; with no receipt printer, why not, and nothing recorded |
| Print receipt | A reason, then an approver and their PIN | `invoice.reprinted` | A DUPLICATE prints |
| Add buyer details, or the Billed to row | Opens **Bill to**; shut while a payment is on its way or its answer is out | `buyer.set`, `buyer.cleared` | The row names the buyer; the totals and the shares do not move |
| Close table | Closes the order | `order.closed` | A toast, "Table T4 closed"; the tables, where T4 is To Clear |
| Change the split | Lets go of the settled shares | | Split equally over what is left |
| The way back | The table's screen, or the tables | | |

## States

- **Working it out:** under the tiles while the server's answer is on its
  way.
- **Part paid:** By item is shut, "By item is for a bill with nothing paid
  yet."
- **The split went stale:** "The bill changed after it was split, or money
  was taken elsewhere. Split what is left again.", and **Split it again**.
- **A payment's answer lost:** "The payment may have been recorded.", then
  "Checking..." or "The server could not be reached to check. Take nothing
  else for this share until it answers."; the button reads **Check again**,
  and the way back, the tiles and the tip are shut until the order says.
- **A payment not recorded:** the reason, and "Trying again sends the same
  payment, so it cannot be recorded twice."; the button reads **Try again**.
- **Cash not enough:** the payment screen's words, under the change.
- **Close table is shut:** "Collect the whole bill to close the table.", or
  "The guest is owed money back. A manager settles that on the Orders
  screen."
- **A bill already paid:** opens on Paid in full.
- **Offline:** nothing is recorded; what was keyed stays.

## Constraints

- One primary at a time: the method's button while money is owed, then
  Close table.
- A share's state is a word under its name, never a colour alone.
- Every figure is the server's but the change and the tip being keyed, as on
  the payment screen.
- The tip is said once, in the amount card's sentence and on the left;
  never as part of the bill.
- **Nothing here needs the internet.** The UPI address and the card machine
  are the venue's own; the waiter says when the money has come. The code
  the sheet shows is made on the venue's PC, and the tablet hears nothing
  of the payment: no word on it may say or suggest it will (ADR-656, 2).
- With three or more shares the right column scrolls to reach the button.

## Reference

W5 in `mez Waiter Tablet.dc.html` (`new-claude-design/`, not in the
repository; serve the folder and open `#W5`), at 1024x768. Before it,
`mez Tablet Waiter.dc.html`, T05 Bill Split Payment. Left out, and why:

- **The tip as a segmented control (No tip, 5%, 10%, Other):** the payment
  screen's tip row is used, so the till and the tablet offer the same tips
  and the same custom amount; a second tap is No tip.
- **Wallet:** no wallet is a payment method.
- **A QR that answers, "mez@upi", and "Waiting for confirmation":** a
  sale must finish with no gateway (`terminal-tender.md`). The button is
  what records it, in the words of what the waiter saw. The code Show the
  code opens since Task 38c is the venue's own address with the share's
  sum, and answers nothing (ADR-656, 1).
- **A time on a paid share:** the row says how it was paid.
- **The foot's "Collected so far":** the left's folded totals say what is
  paid and still owed.

Changed: the design has no "Complete split" step, so an equal split is made
here by counting guests and tapping Collect. By item and Custom borrow the
desktop's panel, which does have that step.
