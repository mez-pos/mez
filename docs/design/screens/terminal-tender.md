# Terminal: Payment

Where an order becomes money: a method, the amount, a tip kept apart, a split
when the guests pay separately, and the invoice at the end. Built in phase 07
and rebuilt from D07, D08a and D08b in the rebuild's Tasks 8 and 9 (ADR-156,
ADR-159). `web/terminal/src/tender/`: `PayScreen.tsx`, `PaySummary.tsx`,
`PayTabs.tsx`, `AmountCard.tsx`, `TipCard.tsx`, `PayStates.tsx`,
`SplitPanel.tsx`, `SplitShares.tsx`, `SplitParts.tsx`, `InvoicePanel.tsx`,
`InvoicePreview.tsx`, `PaidPanel.tsx`, `tender-logic.ts`, `split-logic.ts`,
`upi-code-logic.ts`, `use-upi-code.ts`.
At `/pay/:id`.

A waiter's `/pay/:id` is the bill at the table (T05): `waiter-bill.md`.

## Purpose

Take what the guest is paying, by the means they are paying it, and show at a
glance what is still owed and what change to hand back.

## Layout

Inside the frame (`terminal-shell.md`), from **Pay** on the order screen or
**Settle bill** on Tables. The order is down the left, the work in the
middle, and once the bill is paid a panel on the right. On the Split tab
the order steps aside and the guests take the width (ADR-439).

- **The order, `w-rail`, chrome:** **Back to order**; where it is in the
  serif ("Table T4") with how it is served as a pill; the guests and the
  order's id; then, scrolling, the lines that are not voided, each with its
  choices, "×2" and what it comes to, and **Add discount** and **Add order
  note** under them until the bill is paid or invoiced. Under those, always,
  **who the bill is to** (Phase 20 Task 36d1, ADR-638; `BuyerRow`, the waiter's too): **Add buyer
  details** while nobody is named; once someone is, a row of the button's
  shape with "Billed to" over the name in semibold, whole, and the number
  after the order's word for it ("GSTIN 27AAACB1234C1ZF"), and **Change**
  on the label's line until the invoice. Both open **Bill to**
  (`terminal-register.md`, Sheets). On a paid, invoiced bill the row stays,
  with no Change, and the sheet says why the bill takes no buyer. **Pinned at the
  foot**, as the order rail's are, so the Balance never scrolls away
  (ADR-381): the totals, tax by tax, as on the order screen, and **Payments
  taken**, a row each ("Paid · Card · 4417", and "Tip, apart from the bill"
  under it), which scroll on their own past about five rows.
- **The tabs**, across the top of the middle (T08, ADR-437): **Cash**,
  **Card**, **UPI** and **Split**, one segmented row, 48px, each with its
  icon, the chosen one in ink. They take the place of the three steps and
  the method tiles: Split is a way to pay, not a step. A paid bill shows no
  tabs: "Paid in full" heads the invoice (ADR-381), so nothing wraps beside
  the paid panel at 1024.

**The payment tab** (Cash, Card or UPI), one screen with nothing to scroll:

- **Down the left, the amount and the tip; the pad (`--panel`) beside
  them**, so an odd sum is keyed with the amount to collect in view.
  - **The amount:** "Amount to collect" (or "This share") with the figure
    at the total's size on the same line; for the whole bill in cash, when
    the venue's rounding moves it, a quiet "Cash rounding +₹0.50" under it
    (ET-16, ADR-576); under them the field the pad types
    into, "Amount received" for cash, "Amount" for card and UPI. For cash,
    the quick amounts: **Exact** named first with the sum to the rupee
    (**Exact + tip** once a tip is chosen, the bill and the tip), then
    the next round sums above it, and **Custom**, as many to a row as the
    column holds (two rows at 1024, one at 1366). With the venue's **Fast
    Cash** on (ADR-438), the first reads **Pay exact** in ink and pays the
    bill in that tap, through the same send as Complete payment; only with
    no tip and nothing in the way (with a tip it is Exact + tip and fills
    the amount). For card and UPI, one line: "Collect, take it on the card
    machine, then mark it paid."
  - **The tip row:** "Tip" and one line of words ("Out of the change, never
    part of the bill." for cash, "Charged with the bill, kept apart from
    it." for card and UPI); then 5%, 10% and 15%, each with what it comes
    to, the chosen one mustard, and **Custom**, which the pad types into:
    a ring when it is the pad's field (ADR-403), mustard with its amount
    once keyed, and a tap on it clears a preset first, so digits are never
    shifted onto 10%'s sum. A tip over the ceiling says so under the row.
    What the payment comes to with the tip is on the pay button.
  - **The pad** (`NumPad`, the decimal layout), typing into whichever field
    was last tapped. An amount is keyed as it is said (ADR-568): 2, 0, 0 is
    ₹200, the point starts the paise and the field shows "₹12." as keyed,
    two digits of paise at most.
- **On a PC (ET-9)**, the amount box has the keyboard as the payment opens,
  and again after a tab, a quick amount or a preset tip (Custom tip keeps
  it): its ring is the focus; digits, the point, Backspace and Delete key
  the field the pad types into wherever the focus is on the payment; and
  **Enter completes**, as the pay button does, when the payment is ready,
  from a key of the pad too; on a tab, a quick amount or a tip, Enter
  presses that button. A digit after a quick amount starts a new one.
- **The foot, kept in sight:** once the cash handed over covers what is
  owed, **Change ₹40.00** at the total's size, semibold, in the success ink,
  at every size (TILL-4, ADR-381); otherwise what is in the way, or "A part
  payment: ₹200.00 stays owed."; and the one primary, 56px: **Complete
  payment · ₹1,158.00** for cash, **Collect by Card · ₹1,158.00** for card
  and UPI.

**At 1024x768, 1366x768 and 1920x1080** the tabs, the amount, the quick
amounts, the tip row, the pad, the change and the pay button are all in
view with nothing to scroll (ADR-437); so is the UPI wait with its code,
there and at 1280x800 and upright at 800x1280 (ADR-657). No serif, and no three columns from
1536: the change is in the foot at every size, so the green box beside the
amount went.

**After Collect, for card and UPI** (D08b), one card in the middle:

- **Waiting:** "Card · Waiting on the card machine" and "Insert or tap card",
  or "UPI · Waiting" and "Guest pays by UPI" over a phone, not a code: the
  guest scans the venue's own code (TILL-23, ADR-393); the amount; what to do ("Key this
  amount on the card machine.", and that it has a tip in it); "Waiting for
  payment · 0:24"; a field for the slip reference or the UPI transaction ID,
  optional; **Cancel** and **Mark as paid**.
- **Waiting, with the venue's UPI code** (Phase 20 Task 38b, ADR-656 and
  ADR-657), at a venue that has given a UPI address (`upi_code` on the
  venue): "UPI · Waiting" and **"Guest scans to pay"** over the code for
  this payment's sum, the bill's part and the tip together, in a box of
  224px (192px on a screen 820px tall or less), "Drawing the code" in the
  same box until it comes; the sum; "To Saffron Lane Cafe ·
  saffronlane@okhdfcbank", whose account it pays, so the guest can check
  the name their app shows; then "The guest scans and pays. The till is
  not told: check the phone, then mark it paid." and that it has a tip in
  it; **"Not marked paid yet · 0:24"**, never "Waiting for payment", which
  a code beside it would make a promise; the transaction ID; **Cancel** and
  **Mark as paid**, which records the payment as it always did. The code
  is the server's drawing, shown as an image, and is for the sum beside it
  or it is not shown: when the sum moves (part of the bill paid on another
  device) it is asked for again and the box says Drawing meanwhile.
  At 768 tall the card gives up chrome for the code: its gaps, and the
  field's hint, which the label says instead ("UPI transaction ID
  (optional)"). No code, the card as above with why under its words:
  - the server not reached: "The code could not be drawn: the server can't
    be reached. The guest can scan the venue's own code." and **Try the
    code again**;
  - the bill owes less than was being collected: "The bill owes less than
    this now, so no code is shown. Cancel, and collect again.", and the
    card no longer says to pay the sum;
  - the tip went over the venue's ceiling while the wait was up (the bill
    part paid elsewhere, the tip as keyed): "The tip is over the venue's
    limit for this payment now, so no code is shown. Cancel, and collect
    again.", the same; collecting again asks the manager first (ADR-570);
  - a split gone stale under the wait, so the payment takes nothing: "The
    bill changed under this payment, so no code is shown. Cancel, and
    collect again.";
  - the order put aside on another device: "This order was put aside and
    takes no payment until it is brought back, so no code is shown.
    Cancel, and collect again.";
  - the venue's address taken away since the till read the venue: the
    card above, and nothing said.

  Why there is no code is one set of words for the till and the waiter's
  sheet (`upi-code-logic.ts`), naming no button; "Cancel, and collect
  again." is this card's own, as the sheet's is "Close this, and look at
  the bill again." (ADR-658). A refusal the server gives for itself takes
  a code down though one was drawn before; a server merely not reached while asking again leaves a
  code that is right in view.
- **Not recorded:** in the danger tint, the server's reason and "Trying again
  sends the same payment, so it cannot be recorded twice."; **Try another
  method** and **Try again**.
- **Received**, when the payment leaves some owed: "Cash · Confirmed",
  "₹500.00 received", whose share it was and its reference, the tip, the
  change to return, "₹553.00 is still owed on this bill.", and **Next
  payment** or **Next share**.

**The Split tab** (T09, ADR-439): the guests are the layout, each a column
with their lines and what they owe, so the split reads as the table sees
it. The order's rail steps aside on this tab: its lines are in the
columns, and the bill's figure is in the head.

- **The head, one row:** a back arrow (**Back to order**, as the rail's,
  held while a payment's answer is out); "Split Table T4" with one line
  under it, "₹610.00 · 3 guests" while the split is made ("₹386.66 still
  owed · 3 guests" once anything is paid) and "₹610.00 · 1 of 3 paid ·
  ₹386.66 still owed" once it is in use; **Guests** on a stepper (2 to
  19 by item, 2 to 20 equally); and the mode, a segmented control: **By
  item**, **Equally**, **By amount**, the chosen one in ink, their icons
  from 1280px. Once anything is paid By item is shut and the split opens
  on Equally, keeping the guests.
- **The guests, as columns** (`auto-fill` on a 14rem floor: four at 1024,
  five at 1366, seven at 1920). One row stretches to the foot, so the
  buttons at the foot of each column sit on one line. A column: the
  guest's number in a round avatar and their name; their lines, each its
  name ("2 × Filter coffee" only above one), "Shared by 3" and its choices
  under it, and what this guest pays of it, the server's part (the earlier
  guests carry an odd paisa: ₹70.00 three ways is ₹23.34, ₹23.33, ₹23.33);
  then **Due** and the figure.
- **By item**, the items nobody has yet are a dashed column of their own,
  first: "Unassigned · 6", "Tap one to give it to Guest 2.", each item its
  name over its price, a button that gives it to the guest picked, and
  **Share**, which gives it to every guest. A guest's column head is tapped
  to pick them (their avatar in ink, the column ringed in ink); each of
  their lines has × to take them off it, back to Unassigned when nobody is
  left on it. A column with nothing says "Nothing yet. Pick them, then tap
  an item."
- **Equally**, each column says "An equal share of what is owed."
- **By amount**, the last column is the next guest's: "Guest 2 pays", the
  amount, the pad and **Add guest**; each guest keyed has **Remove**, and
  what is left is one more column, "The rest".
- **The foot**, where the payment's is: "Assigned ₹470.00 of ₹610.00" (by
  item) or "3 shares", what is in the way ("Assign every item before
  completing the split.", "Guest 2 has nothing to pay. Give them an item or
  take a guest off."), "By item is for a bill with nothing paid yet." when
  that is so, and **Complete split** in ink.
- **A split in use:** the mode named in the head, not chosen; the same
  columns, each with a chip, **Paid**, **Next** (mustard) or **Waiting**.
  The next is ringed in ink, its avatar in ink, and its **Collect ₹173.33**
  is the one ink button; a waiting one's Collect is plain and can still be
  taken first. A paid column says "Paid · Cash" (how that share was paid)
  over its figure and **Collected**, in the success tint, where Collect
  was. The foot: one green bar and "₹223.34 of ₹610.00 paid", and **Change
  the split**. Collect goes to the payment tab for that share alone, which
  carries a strip saying whose share it is and **All shares**.

**At 1024x768 and 1366x768** nothing on the Split tab scrolls in any mode:
three guests and the Unassigned column side by side at 1024, the foot in
view. More guests than the width holds wrap to a second row, and the
columns scroll above the foot.

**Paid** (ADR-438):

- **Middle:** the invoice as issued (`InvoicePreview`), a paper slip the
  shape of the 80mm receipt: the seller, its address, phone and email as
  the invoice carried them (ADR-601), and registration, "Tax invoice" and
  its number ("Bill of supply" under the GST composition scheme, with the
  rule's line, "Composition taxable person, not eligible to collect tax on
  supplies", under it: ADR-401), when and where; where the invoice names
  its buyer, between the heading and the lines and ruled off from both,
  "Billed to" as a label, the name in semibold, the buyer's
  number after the word the server sent for it ("GSTIN 27AAACB1234C1ZF")
  and the address a line to a line, set left as the paper prints them
  (Phase 20 Task 36c2, ADR-637); each line with its choices and HSN; the taxable
  value, each tax, "Round off" when the bill was settled with cash rounding
  (ADR-459), the total as paid; the payments and tips, and under a cash
  payment that gave change "Cash received" and "Change", as the paper
  prints them (ADR-624); how many times it has been reprinted. Under it, what became of the receipt, from the print
  queue: "The receipt printed on Counter.", "...is printing on Counter.",
  "...has not printed yet: Counter did not answer. It tries again by
  itself.", or, in danger, "No receipt printed: this venue has no receipt
  printer. A manager adds one in the back office." (TILL-19, ADR-394); and,
  once the original is on paper, "Print a copy prints one marked DUPLICATE
  and keeps the number." Over the slip, **Paid in full** in Geist.
- **Right, `w-rail`, on the sunken ground:** **Paid · Cash** (how it was
  paid) in the success ink with a tick; the amount paid at display size;
  **Call #0028**, the daily number at `text-number`, the largest thing
  after the amount, the number the guest is called by (none for an order
  from before numbers); then rows: **Cash** (what cash paid of the bill,
  not the notes handed over, which the receipt prints with their change),
  **Change** in green when cash is owed back from the payment made on this
  screen (not one taken elsewhere, whose change was given there), **Tips, apart from the bill**, and **Invoice**
  with its number. A table's lines the kitchen has not seen, as a warning
  with **Send now** (TILL-1). **The receipt:** when the venue prints only
  on asking and the original has not printed, **No receipt** shown chosen
  and **Print**, which prints the original, once; otherwise **Print a
  copy**, a reprint (DUPLICATE, a manager's call). Under it, where the
  venue's e-bills reach a guest's phone (a public address) and the bill is
  invoiced, **Send the e-bill** (secondary, a QR icon): a sheet with the
  e-bill's QR and its address, to turn to the guest, closed by Done or by
  itself after a minute (ADR-462). **Next order** (ink,
  56px); under it, when the venue's countdown is on, "Next order in 8 s"
  and **Stay**. The countdown stops on any tap or key on the paid screen,
  with an error, while closing, and over a table's unsent warning; Stay
  stops it. No serif, no script, no slogan: a working screen carries no
  decoration (ADR-425). Its gaps step down on a short screen; at 1024 it
  has nothing to scroll and Next order is in view.
- **Lines the kitchen has not seen** (TILL-1, ADR-383), over Select payment
  method: on a counter sale with no table a quiet line, "2 items go to the
  kitchen with the payment", counting every line still to go, every course,
  and naming a later one, "Dessert included" (TILL-35, ADR-509); on a
  table's ticket a warning in the warning tint, "2 items have not gone to
  the kitchen", with **Send now** (48px).

### Upright, below 900px

A 10-inch tablet held upright (800x1280; tokens.md, Orientation; Phase 19
Task 22b3, ADR-502). The order's column would leave the payment 448px
beside it (its tips 33px wide at 800), so it folds:

- **The order is a strip above the payment** (`PaySummary` folded): **Back
  to order**; where it is ("Takeaway", or "Table T4") over one line, how it
  is served when the title does not say it, the guests and the ticket's
  name; and a button, "2 items · ₹200.00" with a chevron, which opens the
  lines, **Add discount**, **Add order note** and who the bill is to, and the totals and the
  payments taken under the strip (it scrolls on its own past 40% of the
  screen). The Split tab hides it, as it hides the column.
- **The payment tab stacks:** the amount, its quick amounts and the tip row
  across the width (the tips 186px each at 800), and the pad under them,
  no wider than its widest beside them (27.5rem). The foot is where it is.
  Nothing scrolls at 800x1280 on Cash, Card, UPI or a share of a split.
- **Paid:** the strip on top, and the invoice and the paid panel side by
  side under it.

At 900px and wider nothing changes.

## Data

- The order is the one in front (`useTicket()`), key `["order", id]`, redrawn
  from every command's answer and from the stream. What is owed is
  `totals.balance_due`; payments are `tenders` not voided.
- `POST /api/v1/orders/{id}/payments` `{method, amount, tip, reference?,
  received?}`, through the order's queue.
  - **amount** settles the bill and is never more than the balance. For cash
    it is the lesser of the balance and what was handed over less the tip;
    the rest is change.
  - **tip** is its own field and never part of the amount.
  - **received**, for cash only, is what was handed over, whole: at least
    the amount and the tip (ADR-624). The server keeps it on the payment,
    and answers each tender with `received` and `change`; the receipt and
    the slip print both under a payment that gave change. Card and UPI send
    none, nor did a till from before, and such a payment prints as ever.
  - **Idempotency-Key:** one per payment. A retry of the one that failed
    sends the same key; changing the method, an amount, the tip or the
    reference makes a new payment with a new key (`attemptKey`); the cash
    handed over does not, here or in the server's fingerprint, so a retry
    with the notes keyed again is never a second payment (ADR-624).
- `GET /api/v1/orders/{id}/upi-code?amount=&tip=` (ADR-656), asked while a
  UPI payment is waited on where the venue's `upi_code` is true, with this
  payment's part of the bill and its tip in minor units: `svg`, the code
  drawn, shown as an image's `data:` address so nothing in it runs;
  `address` and `payee`; `amount`, the two together, which the till holds
  to the sum on its screen before it shows the code. It records nothing.
  Keyed by the sums and kept nowhere (`staleTime` and `gcTime` 0), so an
  earlier sum's code is never on the screen while the next is on its way.
  404 `no_upi_code`, 409 `over_tender`.
- `POST /api/v1/orders/{id}/split` `{kind, ways, amounts, items}` answers the
  total and one share per payer, each with `lines`: the lines it covers and
  what it pays of each (`{line_id, amount}`, summing to the share; empty
  for Equally and By amount; ADR-439). It records nothing. Asked again on
  every change and whenever the order moves; the last answer stays up,
  dimmed, while the next is on its way. Equally and By amount divide the
  balance; By item divides the lines, so it is refused once money is taken
  and the mode is shut then.
- **A share is paid whole, in one payment.** Card and UPI take exactly it;
  cash takes at least it, with change.
- The settling payment issues the invoice in the same transaction and queues
  the receipt, with the drawer kick for cash (ADR-081). On a counter sale
  with no table it also sends what is waiting, before the money, and closes
  the order after the invoice (ADR-383). The till keeps that closed order in
  front, with this panel, until Next order or until the screen is left.
  `GET /api/v1/orders/{id}/invoices/{seq}` for the preview: its "Exempt
  value" is `prices.exempt` and its "Taxable value" the answer's
  `taxable_value`, the exempt lines left out, as the paper prints them
  (ADR-696).
- `POST .../invoice` for a bill paid with no invoice; `POST .../close`; a
  reprint with its approval.
- The sums done here, and tested in `tender-logic.ts`: the change, the bill's
  part of a cash payment, a tip as a percentage, to the nearest whole unit
  ("nobody tips in paise"), and the tip ceiling. Every other figure is the
  server's.
- **A tip over the venue's ceiling needs a manager** (ADR-261). The ceiling is
  `tips_max_percent` of the payment's amount, rounded up to the paisa, read
  with the venue (`GET /api/v1/venue`); 0 means every tip. Over it, the tip
  card says "Over 50%: needs a manager" (a warning chip, the colour and the
  words), and the paying button opens the approval sheet ("Approve the tip",
  someone holding `tip.approve` and their PIN) before anything is sent. Cash
  goes with the approval at once. A card or UPI payment has its approval
  checked at **Approve** (ADR-570, ET-1): a wrong PIN, or someone who may
  not, is said then, before the machine is keyed with the tip. The approval
  is carried to **Mark as paid**, where the server checks it again, and a
  refusal there is asked for again. The body
  gains `authorised_by` and `pin`. When the server answers
  `tip_needs_approval` (403), because the till had not read the ceiling or
  it changed, the sheet opens then. The waiter's bill does the same.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| Tap Cash, Card or UPI | Chooses it; clears the tip and the reference | | Cash starts at nothing; card and UPI at the balance |
| Tap a field | The pad types into it | | |
| Pad keys | An amount as it is said: 200 is ₹200; the point, then up to two digits of paise (ADR-568) | | Card and UPI cannot type past the balance; the first digit starts a following amount afresh |
| A key on a PC's keyboard | Digits, the point, Backspace and Delete key the field the pad types into | | Anywhere on the payment but a box of its own and a sheet (ET-9) |
| Enter | Completes, as the pay button does, when the payment is ready | As the pay button | On a quick amount or a tip, presses that button |
| A quick amount | Cash received becomes it | | The change shows at once, in the foot. With a tip, the exact sum is the bill and the tip |
| Pay exact (Fast Cash on, no tip) | Sends the exact cash at once, as Complete payment would | `payment.tendered`, `invoice.issued` | The paid screen |
| A tip percentage | Sets the tip; a second tap takes it off | | The pay button's sum moves |
| Custom tip | The pad types into it; a preset tip is cleared first | | A ring while it is the pad's field |
| Complete payment (cash) | Sends the payment | `payment.tendered` | Paid in full: the paid screen. Otherwise the Received card |
| Collect by Card or UPI | Starts the wait; nothing is sent | | The Waiting card; for UPI at a venue with an address, the code for this payment is read and shown |
| Try the code again | Reads the code again | | The code, or why not |
| Mark as paid | Sends the payment, with the reference | `payment.tendered` | As above. Refused: the Not recorded card |
| Cancel (waiting) | Nothing recorded | | Back to the amount |
| Split (the tab) | Opens the split, By item, 2 guests (Equally once anything is paid) | | The order's rail steps aside; the figures come from the server |
| A guest's column head (by item) | Picks the guest the next item goes to | | Ringed in ink |
| An unassigned item | Gives it to the guest picked | | Their column gains it; Assigned moves |
| Share | Gives the item to every guest | | "Shared by 3" and each one's part on every column |
| × on a guest's line | Takes that guest off the line | | Back to Unassigned when nobody is left on it |
| Complete split | Fixes the shares | | Collect on each column; Guest 1's is next |
| Collect on a column | The payment tab for that share | | Paid: the column says how, Collected, and the next is in ink; the bar moves |
| Change the split | Drops the split | | The whole balance again, on Equally once anything is paid |
| The balance reaches zero | The settling payment issues the invoice; on a counter sale it also sends every line still unsent, every course, and closes it (ADR-383, ADR-509) | `invoice.issued`; on a counter sale `ticket.sent` (a later course's with no `course.fired`), `order.closed` too | The paid screen |
| Print (the receipt, venue prints on asking) | Prints the original receipt, once | `receipt.printed` | Print a copy takes its place. No receipt printer: "There is no printer set up for this..." and nothing recorded |
| Print a copy | A reason, then an approver and their PIN | `invoice.reprinted` | A DUPLICATE prints; "Reprinted 1 time" |
| Send the e-bill | Shows the e-bill's QR and address in a sheet, drawn by the server; stops the countdown | | The guest's phone opens the receipt (ADR-460). Done, or a minute, closes it. None to show: "There is no e-bill to show for this bill. Print the receipt instead." and no Try again |
| Next order, or the countdown reaching nothing | Closes a table's ticket; a counter sale is closed already, so it only moves on | `order.closed` for a table's | The order screen, on a new order; a table's, where the kitchen has a dish of it still to make, with a warning toast, "Order #0007 closed. The kitchen has not made Masala Dosa yet." (ET-23, ADR-669) |
| Stay, or any tap or key on the paid screen | Stops the countdown | | Next order waits for a tap |
| Send now | Sends a table's waiting lines to their stations | `ticket.sent` | The warning goes |
| Add discount, Add order note | The order screen's sheets | `discount.applied`, `note.added` | The totals redraw |
| Add buyer details, or the Billed to row | Opens **Bill to** | `buyer.set`, `buyer.cleared` | The row names the buyer, or is Add buyer details again; the totals do not move |
| Back to order | Returns to the order screen | | The order shows its payments and balance |

## States

- **Partly paid:** Payments taken lists what came in; Amount to collect is
  what is left.
- **A payment not ready:** the foot says why and the button is shut: "Enter
  the cash handed over.", "The tip is more than the cash handed over.", "A
  share is paid in one go: take at least the share.", "Enter the amount."
- **Sending:** the button says "Sending" and every control waits, so a
  second tap cannot send a second payment.
- **Offline or refused:** cash shows the reason in the foot; card and UPI
  show the Not recorded card. Nothing is recorded, and Try again reuses the
  key.
- **The split went stale** (an item added, a payment taken elsewhere): "The
  bill changed after it was split. Change the split and make it again." and
  no share can be collected.
- **Paid with no invoice:** the paid screen offers **Issue the invoice**, and New
  Order waits with "Issue the invoice first." No countdown runs.
- **Paid, receipt on asking:** No receipt shown chosen and Print; with cash
  the drawer still opens (a drawer-only job, no paper).
- **Moved on another device:** the balance redraws from the stream; a card
  amount above the new balance is lowered to it.
- **Permission denied:** a payment needs `payment.take`; a reprint needs an
  approver who may, and so does a tip over the ceiling (`tip.approve`).

## Constraints

- The paying button is 56px. Every other target is 48px or more.
- Every number is tabular and right-aligned, but the large figures: Amount to
  collect, Change to return (in the foot and the cards), and the amount
  paid.
- No fixed-width column: the order and paid panels take `w-rail`, the pad
  `--panel` (or `--side` from 1536px), the tip `--rail` from 1536px; the
  quick amounts and the guests' columns are `auto-fill` grids (tokens.md,
  ADR-381, ADR-439).
- One primary in ink per view: the paying button, Mark as paid, Complete
  split, or the next share's Collect; on the paid panel, Next order.
- A tip is never added into the amount the server records. The button names
  the sum the guest hands over, because that is what a card machine is keyed
  with, and the payment row shows the two apart.
- **Nothing here needs the internet.** The card machine and the UPI address
  are the venue's own; the screen waits to be told the money came. The
  code the UPI wait shows is made on the venue's PC from that address, and
  the till hears nothing of the payment: no word on the card may say or
  suggest it will (ADR-656, 2).
- **A code is for the sum beside it, or it is not shown**: never an earlier
  sum's, and never one for a payment that needs a manager nobody has asked.
- At 1024x768 and 1366x768 the amount to collect, the pad, the change due
  and the paying button are in view together, and the order's Balance is
  pinned in the summary. ADR-381 reverses what this spec accepted before
  (the payment step scrolling to reach the pad at 1366, the change in the
  card alone): the change is in the foot at every size.
- A split and which shares are paid live on this screen only: a reload loses
  them, and the balance is still right.

## Reference

`mez Desktop POS.dc.html`, D07 Payment (line 574), D08a Split Bill (line 700)
and D08b UPI Card States (line 751). Left out, and why:

- **Wallet:** no wallet is a payment method.
- **A QR that answers, "mez@upi", the terminal's name, "Retry terminal",
  and the bank's decline code:** the design draws a payment gateway, and a
  sale must finish with none. Mark as paid is what records a card or UPI
  payment, and a refusal is the server's, not a bank's. The code the UPI
  wait shows since Task 38b is the venue's own address with the sum, and
  answers nothing (ADR-656, 1).
- **Send the receipt by SMS or email:** neither exists; Send the e-bill
  shows its QR for the guest's phone instead (ADR-462).
- **"100% of tips go to the floor and kitchen team":** who shares a tip is
  the venue's rule, not this screen's to promise.
- **"Share of tax" on a guest's card:** a line's figure already has its tax
  in it, as the bill's does.
- **"Table 6 is now marked for cleaning":** the table turns To clear when its
  order closes, and Tables shows it.

Changed: "Payment Successful!" in script is **Paid · Cash** with a tick in
the success ink (ADR-438); the script thank-you and the slogan are gone, as
a working screen carries no decoration (ADR-425). What the payment comes to with the tip is on the pay button (ADR-437), not "Charge".

Kept, though not drawn (rule 4): the pad, which the design leaves to a
keyboard; a part payment and its Received card; the reference field; the
invoice as issued on the paid screen; the approval behind Print receipt.
