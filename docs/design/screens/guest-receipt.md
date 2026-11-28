# Guest: the receipt

A settled bill, for a guest to keep. Built in phase 11 Task 5e1 (ADR-240,
ADR-241). `web/guest/src/`: `Receipt.tsx`, `receipt-logic.ts`,
`use-receipt.ts`. The hash `#receipt` on a table's path; or, opened by an
invoice's **e-bill link** (Phase 19 Task 15d1, ADR-460), the path
`/order/r/<link>` alone: the same receipt with no table, no Back and
nothing else of the app (`LinkedReceipt`), the tab named "<venue>: your
receipt".

## Purpose

Give a guest the invoice the venue issued for their table: the same number
the counter would print, the venue's name and tax registration, what was
had, the tax, and how it was paid. It is the venue's document, shown, and
not a second working-out of the bill.

## Layout

- **The bar,** stuck to the top: back to the bill, "Your receipt" at 20px in
  the title's weight, and the table at the right in a sunken tag.
- **The invoice,** a card, centred: the venue's name at 20px in the title's weight; its legal
  name under it, small, when it is another name; where the venue is and
  how it is reached, small, as the invoice carried them: its address a line
  to a line, "Phone" and the number, and the email (Phase 20 Task 28a,
  ADR-601), none for an invoice issued without them; "GSTIN" ("VAT number";
  "Tax registration" under a profile with no name for it, as the invoice's
  profile names it, GST-15) and the number; "FSSAI" and the
  venue's licence number under it when the invoice carried one (Phase 19
  Task 15a, ADR-456). Under the
  GST composition scheme, under the number, "Composition taxable person,
  not eligible to collect tax on supplies", and the card, its first row
  and the line at the foot call it a "Bill of supply" (ADR-401). Then, under a hairline, two rows: the
  document's name and its number, whole; "Issued" and when, as "Tue, 6 Oct
  2026 · 1:17 PM". The document is named as the paper and the till's
  preview name it (`invoiceTitle`, GST-27, ADR-512): "Tax invoice" at a
  GST venue, "Bill of supply" under the composition scheme, "VAT receipt"
  under VAT, "Invoice" under no tax profile. A third row where the
  invoice names its buyer (Phase 20 Task 36c2, ADR-633, ADR-637):
  "Billed to" and, at the right, the name, then small under it the
  buyer's number after the venue's word for it ("GSTIN
  27AAACB1234C1ZF", whole on a line of its own) and the address a line
  to a line. No row for an invoice to nobody.
- **The lines,** a card: each line's count and dish, its choices in small
  print, and what it comes to. Only what was charged: a dish given away or
  voided is on no invoice.
- **The summary,** a card:
  - "Items (8)" and what the dishes come to
  - "Discount" with a minus, only when something was taken off
  - "Exempt value" and what the bill's exempt lines were worth, above the
    taxable value, only where there were any (ADR-696), as the paper says it
  - "Taxable value" and what the tax was worked out on, only where there is
    tax, as a tax invoice says it (GST-27, ADR-512): the exempt lines left
    out since ADR-696; smaller and muted, as the taxes are, when the prices
    already hold them, and the exempt value with it
  - each tax by name and rate, or "Includes CGST (2.5%)", smaller and
    muted, when the prices already hold it
  - "Round off" and the cash rounding the bill was settled with, with a
    minus when it came off, only when there was one (ADR-459)
  - a hairline, then "Total" and the figure at the title's size: the total as
    paid, the printed receipt's TOTAL
  - how it was paid, a row for each payment: "Paid by cash", "Paid by
    card", "Paid by UPI", "Paid another way", and the amount
  - "Taken off since, by credit note" and "Refunded", each with a minus,
    only when the venue has since done either
- **At the foot,** small and muted, the document by its own name: "This is
  the tax invoice Dev Cafe issued for your table. To keep it, take a screenshot: this page is here for a few
  weeks." Opened by its e-bill link, "...issued for your bill." (ADR-460).

## Data

- `GET /order/api/t/{code}/receipts/{bill}`, key
  `["guest", "receipt", code, bill]`: by the table's code and the bill's own
  id together. Read when the screen opens and when the phone comes back.
  Never shown from an earlier look: a credit note can change it.
- `GET /order/api/r/{link}`, key `["guest", "receipt-link", link]`: by
  the invoice's e-bill link alone, twenty hex digits drawn when it was
  issued, a counter sale's as a table's; read as the table's is.
- **Which bills** the phone remembers under `mez.bill.<code>`, a list,
  newest first, twelve at most (GST-35, ADR-511): each id the open bill
  named (`bill` on `GET .../bill`), and each one an order it placed was on
  (`bill` on `GET .../orders/{round}`), with when it first saw it. So a
  bill paid before the table opened another is still there. Each is
  forgotten 45 days after it was first seen, which is as long as the venue
  gives a receipt. What is read back is not trusted: an entry that is not a
  bill's is left out, without the rest, and the one bill an older page
  kept is read as a list of one. Where storage refused a write, the bills
  the page itself kept are listed with what storage holds.
- **Which bill this screen shows** is the one the bill's screen opened,
  kept for the tab under `mez.receipt-shown.<code>` in session storage, so a
  reload stays on it; with none, the newest the phone kept. It is never in
  the address: with the table's code there, a link would give the receipt
  to whoever it was sent to.
- The time is the invoice's, said in the venue's own zone (`time_zone`) and
  not the phone's.
- Every figure is the invoice's own, from its snapshot. The phone chooses
  rows and words. `taxable` is the snapshot's taxable value (GST-27,
  ADR-512); a receipt from a server before it has none, and the row is
  not drawn.
- `buyer` (a name, a registration, an address) is the invoice's own, from
  its snapshot, and `buyer_registration_label` what the number is called
  on it, sent only with a number: the phone draws the word it is sent
  and works none out (ADR-637). The phone never asks for a buyer
  (ADR-633, Rejected).

## Interactions

| Action | Does | Then |
|---|---|---|
| See your receipt, or a receipt by its time, on the bill | Opens this screen | On that bill's receipt |
| Back, the phone's Back | The bill | |
| Try again | Reads the receipt again | |

## States

- **Reading:** "Reading your receipt".
- **None to give** (the bill is not settled, is not this table's, is older
  than the venue gives, or the phone remembers none): "There is no receipt
  for this bill here. A bill has one once it is paid in full. Ask a member
  of staff for a copy." No Try again: asking again changes nothing.
- **Gone**, opened by its link (no such receipt, or past its 45 days):
  "This receipt is not here. A receipt stays for 45 days after the bill is
  paid; ask the venue for a copy." No Try again.
- **Not reached:** "Can't reach the venue to read your receipt. Check
  your connection and try again." with **Try again**.
- **Failed:** "Your receipt could not be read. Try again, or ask a member
  of staff for a copy." with **Try again**.
- **Storage refused:** the bills, and which one was opened, are
  remembered as long as the page.

## Constraints

- No figure on this screen is worked out on the phone.
- Nothing of the till is shown, because none is sent: no payment's
  reference, no member of staff, no line or table id.
- Money is integer minor units, and a rate is words from an integer.
- The invoice number is shown whole and may wrap; it is never shortened.
- The guest's bundle is 58.0 KB gzipped of 60 (Phase 20 Task 36c2; the
  buyer's row cost 0.1), and that is what reaches a phone: the server
  sends it gzipped (GST-28, ADR-512).

## Reference

`mez Mobile Customer.dc.html`, M09 Success, Rating (lines 437 to 478). Its
"Get receipt" is this screen.

**Left out:**
- "Payment successful!" and the amount as a screen of their own: the bill
  already says a payment was received (`guest-bill.md`).
- The rating, the tags and "Submit feedback": nothing in the venue takes
  feedback.
- "Save favourites": M10, and no guest has an account.
- Sending the receipt by email or message: mez asks a guest for no address.
- Printing, or saving a file: a screenshot is what the screen says.
- The credit note's own number and lines.
- A tip.

**Kept that the design does not draw:** the invoice number and when it was
issued, the venue's tax registration, each line, the tax, how it was paid,
and every state with no receipt.

**The second language** (`new-claude-design/mez Guest Ordering.dc.html`,
G8; Phase 19 Task 20c, ADR-493). Taken: the invoice's number, seller and
registration, the lines, the tax and how it was paid, in Geist with its
own figures, and since Task 23b3a "Taxable value" (GST-27, ADR-512). Not
taken: G8's "Paid. Thank you!" over a green tick, with
the amount, the time and "Table 4 is settled" (a page opened weeks later
by its e-bill link is no moment of paying, and the bill says the payment
was received); its receipt in a monospace face (the guest loads Geist
alone, ADR-397); a tip on the receipt (no tip is taken
on the phone); and "Share the receipt" (a table's receipt is opened by
the table's code, which is not the guest's to send; the e-bill link is
the one to share, and is on the printed bill as a QR where the venue can
be reached from away, ADR-460).
