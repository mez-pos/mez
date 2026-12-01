# Domain

This is the most important document in the repository. Read it before touching
anything that involves money, orders, invoices or tax.

## Money

```go
type Amount struct {
    Minor    int64  // paise, cents — never fractional
    Currency string // ISO 4217, "INR"
}
```

Rules:

- Floats are banned. Not for totals, not for tax, not for percentages applied to
  money. A lint rule should fail the build on `float64` in `internal/domain`.
- Percentages are stored as basis points (`int32`, 1850 = 18.50%).
- Addition and subtraction require matching currency or they return an error.
- Rounding happens **once**, at the last possible moment, using banker's
  rounding (half-to-even). The rounding rule is a venue setting because tax
  regimes differ. **Cash is the exception** (ADR-548): the venue's cash
  rounding settles an exact half step up by default (136.50 asks for 137),
  or half to even if the venue chooses, and an order keeps the rule it
  opened under, as it keeps the step.
- Every rounding operation that loses money records a `rounding_adjustment` on
  the order so the Z-report still balances to zero. Cash rounding is the
  bill's `Rounding` (ADR-377): total and rounding make what was paid, and
  the accounting export books it to a "Round off" ledger (ADR-482). Once a
  credit note is issued the rounding stands (ADR-544): a part credit gives
  back its own total, and the credit note that takes the bill to nothing
  books the rounding back (`round_off`, ADR-695), so it gives back all the
  guest paid, prints a "Round off" line above its TOTAL as refunded, and
  books Round off on the other side from its invoice. A payment voided
  after its invoice and taken again in cash rounds anew: what that adds
  beyond the invoice's round-off (`RoundingPaidAgain`, ADR-717) is the
  Z-report's cash rounding in the shift that took it, and the export books
  it to Round off with the money it came with (ADR-718).

### The tip ceiling

A tip is never part of the bill, a card or UPI tip is never counted against
the drawer, and every tip is paid out through the pool. So a tip over the
venue's ceiling, `tips.max_percent` of the payment's amount (50 unless set,
0 to 1000, 0 meaning every tip), rounded up to the next minor unit, is
refused with `ErrTipNeedsApproval` unless a manager holding `tip.approve`
let it through (ADR-261). The service enforces it, since the projection does
not know the venue's rules; the approver is `authorised_by` on the event.

### No service charge in India

Under India's profiles mez adds nothing to a bill for service, under that
name or another, and has no setting that would (ADR-625, 1): the CCPA's
guidelines of 4 July 2022 bar a service charge added by default, and the
Delhi High Court upheld them on 28 March 2025. The voluntary payment is the
tip, above.

### Packing is a takeaway price

A dish may carry what its packing costs, for one, and a line keeps it as
the menu had it (ADR-627). While the order is takeaway or delivery the
line is priced with it, as one price: discounts, tax (the dish's own rate
and code, CGST Act s.15(2)(c)), a void's worth and a credit all read it.
Dine-in never has it, and no line is added under the dishes for it.
`Totals.Packing` says how much of the gross it is, a memo added to
nothing. Seating a takeaway takes it out of the prices, so that seating
is refused once the bill is invoiced.

### The split-payment invariant

The sum of all tenders must equal the order total exactly. When a three-way
split of ₹1,000.00 produces ₹333.34 / ₹333.33 / ₹333.33, the largest-remainder
method decides who carries the extra paisa, deterministically, and the result is
asserted in tests. No division that can silently lose a unit.

## Orders as events

An order is an append-only stream. The current state is a projection. Nothing
mutates an emitted event, ever.

```
orders          (id, venue_id, channel, opened_at, closed_at, table_id, ...)
order_events    (id, order_id, seq, type, payload_json, actor_id, at, device_id)
order_snapshots (order_id, seq, state_json)   -- optimisation only, rebuildable
```

`(order_id, seq)` is unique. `seq` is dense and starts at 1.

### Event types

| Type | Payload |
|---|---|
| `order.opened` | channel, service (dine_in, takeaway, delivery), table, covers, opened_by, taxes: how the venue was taxed as it opened, which the order is projected under for good (ADR-374); number and trading_day: its daily number (ADR-431) |
| `line.added` | item_id, qty, unit_price, modifiers[] (each modifier_id, name, price, and kind for a removal or an allergy, ADR-445), course, station; packing: the dish's packing for one as the menu had it, in the line's price only while the order is takeaway or delivery (ADR-627); none on a dish with none or a line from before |
| `line.qty_changed` | line_id, from, to: only before the line reaches the kitchen |
| `line.modified` | line_id, from[], to[]: modifiers, only before the line reaches the kitchen |
| `line.voided` | line_id, reason_code, authorised_by, station (the line's, when it had been sent; ADR-392) |
| `line.comped` | line_id, reason_code, authorised_by |
| `discount.applied` | scope (line/order), kind (pct/amount), value, reason |
| `discount.removed` | seq of the discount, reason, authorised_by: the discount stays in the stream and takes nothing off from here on (ADR-373) |
| `note.added` | scope, text |
| `course.fired` | course number |
| `ticket.sent` | station, line_ids[] |
| `payment.tendered` | method, amount, tip, reference, tendered_by, authorised_by: who let through a tip over the venue's ceiling (ADR-261); received: the cash handed over, whole, cash only and at least amount and tip, the change being what it leaves, never stored (ADR-624); none on a card or UPI payment or one from before, which prints as it always did |
| `payment.voided` | payment_id, reason, authorised_by |
| `invoice.issued` | invoice_no, series, tax_snapshot, prices (seller, lines, totals at issue, and buyer: who it is to, the order's as it was issued, ADR-633), no_receipt: the venue prints a receipt only when asked, so none printed with the payment (Phase 19 Task 9b) |
| `bill.printed` | prices (the seller, each active line, the totals, the buyer: an invoice's snapshot), tax_snapshot: the bill handed to the guest before payment, "BILL - NOT A TAX INVOICE", with no number (ADR-434, ADR-078); not once invoiced, on hold or after close |
| `invoice.reprinted` | invoice_no, reason, authorised_by: a copy, never a new number; allowed after a close |
| `receipt.printed` | invoice_no: the original receipt of an invoice issued with no_receipt, printed when the cashier asks on the paid panel (Phase 19 Task 9b); once, and only on such an invoice (a second is a reprint); no drawer kick; allowed after a close and with no shift open |
| `credit_note.issued` | credit_no, series, against_invoice_no, reason, authorised_by, lines (units or a share, with tax by component), totals, buyer: who its invoice was issued to, and no other (ADR-633): money back on an invoiced bill, never a second invoice; allowed after a close |
| `buyer.set` | name, registration, address[]: who the bill is to, or a new buyer in place of the one named, whole (ADR-633); the name always, the registration one the order's tax profile takes (a GSTIN held to its check digit, never the venue's own), the address up to three lines; moves no money and no tax; not on hold, after a close or once invoiced, a reopen included |
| `buyer.cleared` | none: the buyer taken off the bill again; only where one is named, and where `buyer.set` is allowed |
| `refund.issued` | amount, against_payment_id, reason |
| `order.closed` | closed_by |
| `order.reopened` | reason, authorised_by |
| `order.held` | none: parks an open order, which then takes only notes and a resume |
| `order.resumed` | (none) |
| `order.table_changed` | from, to: the ticket moves to another table; from is where the till saw it |
| `order.tables_joined` | tables[]: one party spread over more tables, still one order and one bill |
| `order.tables_parted` | tables[]: joined tables let go again |
| `order.covers_changed` | from, to: the guests counted again after the order opened; from is the count the till saw, to from one to 9,999; not on hold, after a close or once invoiced, a reopen included (ADR-644) |
| `order.joined_into` | order, number: the bill this order's dishes went to (its public id and daily number). Every line not voided leaves the order, with the tickets it is on, and the order is closed by this event, owing nothing, with no bill; only at a table, not on hold, not invoiced, with no payment standing and no discount in force (ADR-644, ADR-647) |
| `order.took_in` | order, number: the order this bill takes in; at a table, each order once, not once invoiced |
| `line.carried` | what `line.added` holds, as the dish was rung up, and from_order, from_line; comp (reason_code, authorised_by) for a dish comped where it came from; done_at for one its station marked made; course_fired for one whose course was fired there. Only from an order taken in, each line once, not once invoiced |
| `ticket.carried` | station, line_ids (the bill's carried lines from from_order, none yet on a ticket), from_order, from_seq, sent_at, sent_by, status (fired, in_progress, ready, collected), started_at, ready_at, served_at: a ticket where it stood, nothing sent or printed. Its times are those its state has and no others (fired: none; in_progress: started; ready: ready, and started if it was; collected: ready and served); their order is not judged. One not yet served is marked changed |
| `ticket.bumped` | ticket_seq, station: on the pass, ready; allowed after a close and on hold |
| `ticket.recalled` | ticket_seq, station, remake: back in the kitchen as new; with remake (a recall from the pass, Phase 20 Task 25f3, ADR-597) its dishes are to make again, without it (a Ready undone, and every recall before remake) as they were |
| `ticket.served` | ticket_seq, station, served: taken from the pass to the guest (collected), or back on the pass (served false, an event of its own); only from the pass, and back only to it; allowed after a close and on hold (ADR-452) |
| `ticket.started` | ticket_seq, station: a cook has picked it up, in progress; allowed after a close and on hold |
| `ticket.reprinted` | ticket_seq, station: a sent ticket printed again on asking, headed REPRINT so it is not made twice; who asked is the actor; changes nothing to make; refused where the station has no printer; allowed after a close and on hold (ADR-467) |
| `ticket.line_done` | ticket_seq, station, line_id, done: one dish on a ticket made ahead of it, or not after all (done false, an event of its own); only while the ticket is new or in progress, never a voided line, never as it already is; allowed after a close and on hold (ADR-449) |

Two consequences worth naming: the **order timeline** screen in the design is
just this list rendered, and **voids are visible forever**, which is exactly what
a tax audit and an owner checking on staff both need.

### Projection

`internal/domain/order` exposes a pure `Project(events []Event) State`. It takes
no database and no clock — the clock is an event field. This is the function
that gets the heaviest test coverage in the repo.

## Prices and the snapshot rule

A line stores the price **at the time it was added**, not a reference to the
current menu price. If the owner changes a price at 7pm, tickets opened at 6pm
settle at the old price. Never join to `items` to compute a historical total.

The same applies to tax rates, modifiers and item names. An issued invoice
carries a full snapshot of everything used to compute it: `tax_snapshot` (the
tax result) and `prices` (the seller, each active line as billed, and the
totals). A preview or a reprint renders from those, never from today's menu,
venue settings or projection (ADR-078). The seller is the venue as the
document names it: its names, where it is and how it is reached (its address,
a line to a printed line, its phone and its email, ADR-601), its tax
registration and place of supply, and its FSSAI food licence number
(ADR-456). The address and the licence are not tax's: they are carried
under any profile.

**A bill may name its buyer** (ADR-633): a name, a tax registration where
the order's profile has one for a buyer, an address. The tax package says,
by the profile's code, what the registration is called and whether one
agrees (`tax.CheckBuyerRegistration`); the order only carries it. The
snapshot keeps the buyer the order named as the document was issued, and
the projection refuses a snapshot that names any other. A credit note
names who its invoice named. **The tax and the place of supply are the
venue's whoever the buyer is**: a buyer registered in another State
changes nothing in what is charged. A closed shift's files say who each
document was to, from its own event (ADR-640): the tax register in two
columns, last, on every row of the invoice and of a credit note against
it, where the register is kept by invoice; the day's sales in two, after
Packing. The registration's column is headed by the tax package's word
for the venue's profile ("Buyer GSTIN"). Under a profile with no word for
one it is not there, unless a document in the shift carries a number all
the same, when it is "Buyer registration": a number an invoice carries is
never left out of the files. The Tally file names no party.

**The till remembers a registered buyer** (ADR-642): the number, with the
name and address it was last invoiced with, written in the transaction
that issues the invoice and by nothing else, one row to a number at a
venue. It is an index over what the invoices say, never a source and never
a customers list: no phone, no visits, no totals. A buyer with no number
is not remembered. Forgetting one takes the row away and leaves every
invoice as it was issued.

**A refund on an invoiced bill is a credit note** (ADR-083): its own gapless
series, naming the invoice, with the refunds that pay it out after it; the
balance is `Total - Credited - NetPaid`. A reopen corrects payments only: it
never allows a second invoice.

**An invoiced bill is frozen.** The payment that brings the balance to zero
issues the invoice in its own transaction. From then until a reopen, no event
may change what was sold (`line.*`, `discount.applied`): the projection
refuses it with `ErrOrderInvoiced`. Nor may one change who it was sold to
(`buyer.set`, `buyer.cleared`), a reopen or not: a buyer asked for after
the invoice is a credit note and a new bill (ADR-633). Notes, kitchen
events, refunds, the close and `invoice.reprinted` still may.

## Invoice series

- Monotonic, **gapless**, per venue, per financial year, per series.
- Allocated inside the same transaction that issues the invoice, via a row lock
  on a `invoice_series` counter row. Never `MAX(n)+1`.
- Format is a template: `{prefix}/{fy}/{seq:06d}`.
- A number is never reused, never reassigned, and never issued for an order that
  fails to commit. If the print fails, the invoice still exists — reprint is a
  separate, logged action.
- Financial year boundary is a venue setting (India: 1 April).

Gaps in an invoice series are a compliance problem in most jurisdictions. Treat
an off-by-one here as a production incident, not a bug.

## Daily order numbers

What staff and guests call an order is its **daily number**, "#0142"
(ADR-431), never its `ord_` id.

- Per venue, per **trading day** (ADR-385): an order at 1 AM carries on the
  night before's count, and the first after the day starts is #1 again.
- Taken in the transaction that opens the order, from a counter row
  (`order_numbers`, an upsert), never `MAX(n)+1`. An open that fails rolls
  its number back with it; the rows of `orders` hold a unique index that
  refuses a second order under a number already given out that day.
- Recorded in `order.opened` (number, trading_day), so the order carries it
  for good. Unlike an invoice number it is not a compliance document: it
  may skip, and nothing is filed by it.
- An order opened before numbers existed has none (0) and is named by its
  table, its invoice or its time instead. The events on disk are not
  touched.

## Tax profiles

Tax is pluggable from day one. A profile decides how tax is computed, displayed
and reported.

```go
type TaxProfile interface {
    Name() string
    Compute(lines []Line, ctx VenueContext) (TaxResult, error)
    InvoiceFields() []Field      // what must be printed
    RegisterColumns() []Column   // what the tax register export needs
}
```

Ship three:

- **GST (India)** — CGST/SGST split for intra-state, IGST inter-state, HSN codes
  per item, inclusive or exclusive pricing per venue, GSTIN on invoice, tax
  register export.
- **VAT (UK/EU)** — single rate per item, inclusive display, VAT number.
- **US sales tax** — exclusive, added at checkout, rate by jurisdiction.

And a fourth, which charges nothing (ADR-401):

- **GST composition scheme (India)**, `gst_in_composition`: a venue
  registered for GST that pays its tax on turnover and may not collect it.
  It computes no tax, as No tax does; its documents are bills of supply,
  with its GSTIN, the line CGST Rule 5(1)(g) asks for under the title, and
  numbers of 16 characters at most. An order carries the code it opened
  under, so a bill keeps its scheme when the venue changes it.

Do not hardcode GST anywhere outside its profile. The first non-Indian user will
otherwise force a rewrite.

## Identifiers

- Internal primary keys: `int64` autoincrement. Fast, small indexes.
- Anything that leaves the building (order codes, invoice references, device
  pairing, guest tokens): a short, unambiguous, non-sequential public ID.
  Use a Crockford base-32 alphabet with I/L/O/U removed — staff read these aloud
  across a noisy room.
- Pickup codes are three or four characters and are called out loud. Filter a
  profanity list, in English and in the venue's language.
- A secret that says who is asking is not a public ID: a device's token, a
  staff session's, and a guest phone's session for the sitting (`gst_...`,
  ADR-262) are 256 random bits, kept as their SHA-256. A table's code
  says which table and lasts until it is renewed, so it opens the menu and
  nothing that is the sitting's: ordering to the kitchen, the bill and paying
  it need the phone's session too, which ends when its ticket closes.

## Shifts and the close of day

A shift is the reporting unit, not the calendar day. A bar closing at 2am
belongs to the previous trading day.

Close sequence, in order, each step recorded:

1. **Blind drawer count** — staff enter counted cash *before* the system shows
   expected. Non-negotiable; a visible expected figure defeats the control.
   So a cash-out over what the drawer should hold is refused saying only
   that it is over, never by how much, and taken when it is sent again as
   meant (ADR-621).
2. Variance computed and stored, over/short, with a reason field.
3. Card batch reconciled against recorded tenders.
4. Wastage and closing stock posted.
5. Z-report generated, immutable, numbered. Orders still open are not closed
   with the shift: they carry into the next one, and the report records how
   many and what was still to pay on them, read at the close (ADR-384).
6. Tips pooled and split per the venue's configured rule: evenly, by
   hours worked, by role weight, or kept by whoever took them, each
   keeping the tips on their own payments and nothing shared (ADR-481).
   Under every rule the shares add up to the pool exactly. By role weight,
   a role at 0 takes no share, not even a paisa left over (ADR-698).
7. Tax register and accounting export queued.

A Z-report, once generated, is immutable. A correction is a new document
referencing the old one.

## Channels

`counter`, `qr_table`, `web`, `kiosk`, `aggregator`. Channel affects routing,
prepay requirements and reporting — **not** the shape of an order. One ticket
model, regardless of origin. This is the core product promise; do not fork it.

## Service type

How an order is served is its **service type**: `dine_in`, `takeaway` or
`delivery` (ADR-146). It is not the channel: a counter order may be any of
the three. It is a field of `order.opened`, always written by the service.

- An order opened before the field existed reads as `dine_in` when it has a
  table and `takeaway` when it has none. The events on disk are not touched.
- Takeaway and delivery have no table. A dine-in order may open with none, the
  table still to be picked.
- Seating a takeaway (`order.table_changed` from 0) makes it dine-in, so the
  service never disagrees with the table. A delivery cannot be seated
  (`ErrServiceNoTable`).
- Guests are `covers` on the same event. A table opened by accepting a
  guest's request opens with the count staff give as they accept (EC-11,
  ADR-579); one opened by a round paid first has none, nobody being there
  to ask. `order.covers_changed` counts them again (ADR-644): a friend
  who arrives, a count keyed wrong, a table opened with none. It moves no
  money and tells the kitchen nothing. The Z-report reads the guests as
  the bill is invoiced, so the count is fixed from then on.
- One party at a table (EC-10, ADR-578): an order opens at a table only
  where no order is open, its own or one it is joined to (`table_taken`).
  `another_party` opens a second at a table with its own party, on purpose;
  at a table joined to a party's bill, never: part it first.

## Two parties, one bill

Two tables that become one party become one bill (ADR-644, ADR-647): the
dishes of one order are carried onto the other's, and the order they came
from ends. Nothing is voided and nothing is rung up again.

- **The order that goes** says `order.joined_into`. Every line of it not
  voided leaves its lines, with the tickets it is on; `State.Moved` keeps
  each as it stood (what it was worth here, whether it was comped and by
  whom), and `State.LineEver` finds a line the order has or had, which is
  what a reader of its history asks. A dish voided there before stays with
  its void, and so do its notes and a discount taken off, worth nothing.
  The event closes it: it owes nothing, has no invoice and
  is no bill, and it is never reopened. It takes its kitchen's events on a
  ticket it still holds and nothing else, not even a note, which a closed
  order takes: said there, it would reach nobody. Anything else sent to it is
  refused as joined (`ErrOrderJoined`, which is also closed), with the
  bill it went to (`*JoinedError`; `State.JoinedRefusal` for a reader
  that judges the state). The guest sessions bound to it are bound to
  the bill in the same transaction, and the boards it had tickets at are
  told as it ends.
- **The bill that stays** says `order.took_in`, then `line.carried` for
  each dish, held to everything a line rung up is held to and at the price
  it was rung up at, and `ticket.carried` for each ticket, where it stood.
  A carried line is the bill's line (its id the seq of its event) and
  keeps where it came from (`Line.CarriedFrom`). A dish carried onto a bill
  prices exactly as that dish rung up on it, so the bill is taxed and
  rounded once: it can differ from the two bills apart by a paisa for
  each part of the tax (two under GST within a State).
- **What may go**: an order at a table, open, not on hold, not invoiced,
  with no payment standing and no discount in force. Money taken is
  against the bill it was taken on, and a discount was given over one
  party's dishes: each is undone first, or that bill is finished on its
  own. The taxes the two opened under and their buyers are compared by the
  service, which sees both.
- **Counted once**: the sale, its guests and its stock are the bill's that
  stays, at its invoice and its close. A void or a comp made before the
  join is counted where it was made; a comp carried is the same comp, with
  no second event.
- The tables, the guests and the notes follow by the events they always
  had (`order.tables_joined`, `order.covers_changed`, `note.added`), in
  the one transaction that writes both streams.
- **What the two must be to each other** (`order.CheckJoin`, ADR-648):
  opened under the same taxes and in the same currency (`ErrJoinTaxes`),
  and the order that goes naming no buyer the bill does not name
  (`ErrJoinBuyer`). The service adds what only the database shows: no
  payment page open on the order that goes (`ErrJoinPaying`; one the table
  let go does not count), no "I have paid" from a guest there that staff
  have not answered (`ErrJoinSaidPaid`), and that it is another order, at
  this venue.
- **The bill's events, in the order that matters** (`order.Join`):
  `order.took_in`; each `line.carried`, with that dish's notes after it on
  its new line; the order's own notes; each `ticket.carried`, one for every
  ticket holding a dish that goes, served ones too; `order.tables_joined`;
  `order.covers_changed` where the order that goes counted any. The order's
  notes come before the tickets: a note marks changed the tickets sent
  before it, which are the bill's own, and a carried ticket heard it where
  it was sent. A dish whose course was fired where it came from is fired
  on the bill (`line.carried`'s `course_fired`), whatever the bill has
  fired; the bill joins only the tables it does not sit at already (two
  parties at one long table); the guests stop at the most an order counts.

## States

**Order:** open → (held) → open → settling → closed → (reopened) → closed
(and open → closed for good by `order.joined_into`: an order that joined
another's bill)
(a counter sale with no table goes settling → closed in the one
transaction of its settling payment, which also sends every line still
unsent, every course: ADR-383, ADR-509; a later course goes as its own
ticket, not fired, its course the kitchen's word to hold it)
**Table:** free → seated → ordered → settling → dirty → free
**Ticket at a station:** queued → fired → in progress → ready → collected,
plus fired → ready (bumped straight off the display) and ready → fired
(recalled), ADR-090, and collected → ready (a Served undone), ADR-452
**Payment:** pending → captured → (voided | refunded)

Illegal transitions return typed errors, not panics, and are tested explicitly.
