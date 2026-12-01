# Z-report: on the terminal and in the back office

A closed shift's Z-report on screen: one view of the one stored document,
shown on the terminal right after a close and in the back office's list of
reports. Built in phase 09 (ADR-097 to ADR-100, ADR-104) and laid out again
from D23 in the rebuild's Task 16j (ADR-194). `web/shared/zreport/`:
`ZReportScreen.tsx`, `ZReportView.tsx`, `ZPaper.tsx`, `ZTables.tsx`; in the
back office `reports/ZReportsScreen.tsx` and `ExportsPanel.tsx`.

| Where | Path | Needs |
|---|---|---|
| Terminal, after a close | `/shift/z/:n` | the close itself |
| Back office, the list | `/backoffice/reports`, keys `g r` | `reports.view` |
| Back office, one report | `/backoffice/reports/:n` | `reports.view` |

Counting the drawer and closing is `terminal-close.md`.

## Purpose

The owner reads last night's figures without the paper, finds any past day's
report in seconds, prints a copy, and sees what a correction changed and why.
Every figure is the stored report's: the screen adds nothing up.

## Layout

**The report** (`ZReportView`, shared by both apps): the report in full on the
left, and from 1280px a slip of paper beside it at the back office's side
width (`w-aside`: 307px at 1280, 328px at 1366, 380px from 1584; TECH-17),
that stays in sight as the report scrolls. Under 1280px the slip sits under
the report.

**On a phone** (RB-11, Phase 20 Task 71, ADR-728), every figure reads whole
at 360, 390 and 412 wide, with a crore's takings. Below 640 the chrome gives
way first: the report keeps no side padding of its own over the back
office's 16px, and its cards (each section, the slip, the exports) are 16px
inside their edge, not 24. A total's row (a payment method, **Total**, **Net
sales**, **Expected**) puts its figure under its label, at the right, where
the two do not fit on one line; a plain row's label wraps beside its figure.
The tables scroll sideways in their box, the name column held (ADR-484).
The till is not read below 640: it shows its one line, and the back office
is the way to a report on a phone. At 640 and wider the screen is as it was.

- **The head:** "Z-report 12" at 24px in Geist; under it the trading day, "5 Oct
  2026", "Opened 6:02 PM, closed 1:47 AM" on the venue's clock (ADR-385), and
  "Closed by Priya". At the
  right, the way back, **Print a copy**, and in the back office **Tips**
  and, for someone with `shift.manage` on a shift's newest report, at the
  venue (a correction prints, and none is taken from away, ADR-672),
  **Correct this report** (EB-12, Phase 20 Task 48a, ADR-670): "Correct
  Z-report 12", what a correction is ("The shift's report is worked out
  again from its bills as they stand now, and issued as a new report that
  names this one. Z-report 12 is kept as it was, and says what replaced
  it."), **Why**, up to 500 characters, and **Issue the correction**; then
  the new report, and "Z-report 14 issued, correcting Z-report 12, and
  queued for the report printer." The toast names the report the server
  corrected, the shift's newest, which another device may have issued.
- A shift that ran past the trading day's start says so under the head, in
  a quiet band (EB-13, Phase 20 Task 48b, ADR-671): "This shift ran past
  4:00 AM into 19 Nov 2026, when a new trading day starts. This report
  counts all of the shift; the Sales report counts a bill on the trading
  day it was invoiced, so bills invoiced after 4:00 AM are on 19 Nov there,
  not 18 Nov." The hour is the venue's day start.
- A shift the venue was restored from its backup in says so, in a warning
  band for each restore (Phase 20 Task 42a2c, ADR-691): "**Restored from
  the backup.** At 27 Nov 2026, 3:52 PM. Sales after the backup was last
  written, at 27 Nov 2026, 3:52 PM, are not in this report, nor their cash
  in Expected. Bills from
  SLC/26-27/000065 and credit notes from CN/26-27/000006 may be on paper
  only: give them to the accountant." The paper beside it, and the printed
  slip under its head ("RESTORED FROM THE BACKUP"), say the same. A
  correction says it too: it is read from the restores' record.
- A correction carries a warning band: "Corrects Z-report 11." and its
  reason, **Open Z-report 11**, and under it what it changed against that
  report, figure by figure, "Coffee, by category ₹651.00 to ₹500.00"
  (the sales figures; each category, channel, way of serving, staff member
  and item; each method's payments; the tips), or "No sales, category,
  channel, staff, item, payment or tip figure changed."
- A report corrected since carries one too: "Replaced by Z-report 14. A
  correction: the shift's figures stand there now." with **Open Z-report
  14**.
- **Sales:** Bills, Guests (where any were counted), Gross, under it "Of which packing" with the count of
  bills that had any, quiet, only where a bill did (ADR-632: it is inside
  Gross, and added to nothing), Discounts (with their count), Net, Taxable value,
  Tax, then **Total**; with credit notes, "Less credit notes" and **Net
  sales**. Invoices issued, and "First to last" with the two numbers: the
  first and the last issued, by when, so a shift with two series (a
  restore, or a prefix changed) reads "SLC/26-27/000059 to
  SL2/26-27/000001" (ADR-691).
  Then **Open orders carried** (ADR-384): the orders still open when the
  shift closed, which went on into the next one, and what was still to pay
  on them, "2 · ₹250.00 to pay", or "None". A report issued before it was
  counted has no such line.
- **Tax:** a row per component and rate ("CGST 2.5%"): taxable value and
  tax, one line of four ("CGST 2.5% on ₹11,874.40 ₹296.86"). On a card
  narrower than 24rem inside (a phone; measured on the card, since the back
  office's side nav takes width the viewport does not show), two lines: the
  tax and its rate with the tax beside them, and "on ₹11,874.40" under them,
  quiet (ADR-728). These rows are the tax invoiced less the tax credited, so with a
  credit note in the shift they come to less than the Sales card's Tax, and
  a line under them says so: "After 1 credit note: the tax invoiced, less
  the tax credited."
- **By category**, **By channel**, **By how it was served**, **By staff**: a
  table each: Name, Units or Bills, Gross, Discounts, Total. **By item** is
  the same, folded after ten rows.
- **Payments:** each method with its count and net, and what was voided and
  refunded on it; **Tips, apart from sales**, and under it "Tips on payments
  taken by Kabir" for each person; when payments and sales differ, where
  from, a line for each part not zero (ADR-549): "Cash rounding", "Taken on
  bills still open", "Taken earlier, on bills invoiced now" (taken off) and
  "Other difference"; a report from before the parts says "Payments less
  sales".
- **Exceptions:** Comps, Voids, "Removed in error by Kabir" for each person,
  Credit notes, Refunds, each a count and an amount; Reprints.
- **Cash drawer:** Float, Cash in, Cash out, Cash taken, Cash voided and
  refunded, **Expected**, "Counted by Priya", and the difference as a word
  and a colour ("Short ₹9.50", "Over ₹282.00", "Balanced"), with the reason
  quoted under it.
- **Cash in and out** (RT-19, Phase 20 Task 66), where there was any: each
  movement the drawer's two sums make, in order, as the paper's CASH IN
  AND OUT says it: "Out at 2:40 PM" and its amount (out below zero, as
  Cash out), what it was for as typed at the till, and "By Meera Iyer,
  allowed by Arjun Mehta" ("By and allowed by Arjun Mehta" where a manager
  did both on their own PIN). A report issued before the movements were
  kept has no such section, its two sums alone; its correction has it.

**The slip** (`ZPaper`, D23), "Z-report 12, in brief", in the report's
words and the printed report's (ET-22, Phase 20 Task 45c): the venue, its
tax number as the report was issued ("GSTIN 29ABCDE1234F1ZW"; none on a
report from before it was kept), and the trading day with the close, "5 Oct 2026 · closed 11:38 PM"; a close after
midnight says its own date, "7 Nov 2026 · closed 8 Nov, 12:15 AM" (BO-38),
then four blocks between dashed rules, in Geist with tabular figures:

- Gross, "Of which packing (n)" where a bill had any, Discounts, Net, each tax, **Total**, Tips, apart from sales.
- Each payment method and what it took.
- Bills, Guests (where any were counted), Average bill, Refunds and Voids
  as "2 · ₹556.00", and Open orders carried as "2 · ₹250.00 to pay".
- Expected, "Counted by Priya", and **Short** or **Over** with the amount, or **Balanced**.

**The printed report** says the same in the same words: SALES with Bills,
Guests, Gross, Discounts, Net, Taxable value, each tax and Total; BY
CATEGORY, BY CHANNEL, BY HOW IT WAS SERVED, BY STAFF and BY ITEM, every item
(paper does not fold); PAYMENTS with "Tips, apart from sales", "Tips on
payments taken by Kabir" and those approved over the ceiling; the CASH
DRAWER with Cash taken, Cash voided and Cash refunded, "Counted by Priya"
and "Short 9.50". The venue's tax number is under its name, as a bill has
it.

**On the terminal:** after **Close the day**, Open the shift shows a card:
"Z-report 12 issued. It is printing." with **View the report**. The report
takes the screen with **Back** and **Print a copy**. Only the device that
closed shows the card; the back office has every report.

**In the back office:**

- **Z-reports**, the list, as R2 draws it (ADR-480): the title, "One is
  issued each time a shift closes. Newest first.", then the back office's
  table (44px rows): a row per report, "Z-report 12" over its trading day
  as the row's button, the sales total, and **Correction** as a warning
  chip on one, beside it "Corrects 11", or on a report corrected since
  "Replaced by 14" (ADR-670). **Older reports** loads the next fifty. A row chooses the
  report, on the selected ground with its chevron in ink; the newest is
  chosen to start.
- **The day chosen**, beside the list from 1024px at the back office's side
  width, above it on a narrower screen (and brought back into view when
  another is chosen): "Z-report 12" and its day, never the shift's `shf_`
  id (BO-22), the correction
  and its reason where it is one, **Total**, **Open the report** (to the
  report, with **All reports** back to the list), **Tips** in a line ("No
  tips were taken in this shift.", "₹70.00 in tips, not pooled yet.",
  "₹70.00 in tips, pooled on 6 Oct 2026, 1:52 AM.") with **Pool the tips** or **See the
  pool** (**See the tips** from away, where tips are not pooled); kept by
  whoever took them, "₹70.00 in tips, each keeping their own, not recorded
  yet." with **Record the tips**, then **See the tips** (ADR-481); and
  **Exports**, a row per file: its name, the file and its size, **Download**.
  The panel is narrow at every width: a file's name is shortened, never its
  size (ADR-728).
- **A month's tax files**, a card under the day chosen (EB-16, Phase 20
  Task 48c, ADR-672; Task 40a, ADR-680): "Every invoice and credit note
  issued in the month, on the venue's calendar, from every shift: what a
  month's return is filed from. Each shift's own register is under its
  report.", **Month** (this month and the twelve before, "November
  2026"), and a row per file, each with **Download**, built when asked:
  **Tax register** ("Each invoice and credit note, by its rates.",
  `2026-11-tax-register.csv`, `GET /api/v1/exports/tax-register/{month}`),
  and, for a venue that files GSTR-1 (regular GST, the venue's `gstr1`),
  **HSN summary** ("The month added up by HSN or SAC and rate, sales to
  registered buyers apart, as GSTR-1's Table 12 asks: for your
  accountant to enter.", `2026-11-hsn-summary.csv`,
  `GET /api/v1/exports/hsn-summary/{month}`): Supplies to (B2B, B2C),
  HSN/SAC, Description (left for the portal), UQC (NA for a service, a
  SAC 99..., with no quantity; NOS for goods, counted), Total quantity,
  Total value, Rate, Taxable value, Integrated tax, Central tax,
  State/UT tax, Cess, net of credit notes; an exempt line with no code
  reads "Not set", and a credit note in a later month than its sale is
  that month's, a negative row where nothing else of its code sold; and
  **B2C summary** ("Sales to buyers with no GSTIN, net of their credit
  notes, by place of supply and rate, as GSTR-1's Table 7 asks: for your
  accountant to enter.", `2026-11-b2c-summary.csv`,
  `GET /api/v1/exports/b2c-summary/{month}`, ADR-681): Type ("OE"),
  Place of supply ("29-Karnataka"), Rate, Taxable value, Integrated tax,
  Central tax, State/UT tax, Cess, E-commerce GSTIN (empty); a bill to a
  registered buyer, a line at 0% or exempt (nil-rated, Table 8), and an
  order through a delivery app (taxed in its operator's hands) are not in
  it; a bill's place is its state as it opened, and a credit note in a
  later month than its sale may leave a negative row, as on the HSN
  summary. A bill invoiced at 1:30 AM on
  the 1st is the new month's, as its invoice date says.
- **Exports**, under a report, in a card: a row per file the close wrote:
  **Tax register** ("Every invoice, then every credit note, in number
  order, by the columns your tax regime reports."; under GST an invoice at
  two rates has its value on each of its rows, as GST's returns repeat it,
  and **Row value** beside it, the row's taxable value and tax, which sums,
  before the bill's rounding, ADR-672), **Ledger entries** ("Each invoice
  and credit note as its debit and credit lines by ledger: what was
  received, sales by rate, each tax, the round-off. Money taken apart from
  an invoice, a deposit on a bill still open or a payment voided and taken
  again, is a voucher of its own. A spreadsheet your accountant maps into
  Tally's import, not a file Tally opens itself.",
  named `...-ledger-entries.csv`, ADR-673; it was **Tally vouchers**, a
  name the file did not live up to),
  **Day's sales**, each with what it
  holds, its file name and size, and **Download**; on a card narrower than
  24rem inside, **Download** goes under the words, and a name that does not
  fit a line wraps, its size whole after it (ADR-728). A file is named by the
  trading day and the report, `2026-10-05-z-report-12-tax-register.csv`
  (BO-22); a file stored before keeps its name. An invoice settled in
  rounded cash is booked as paid: its ledger entries put the rounding on
  a "Round off" ledger, the day's sales say it in a last column, and the
  register's invoice value is the invoice as printed (ADR-482). The day's
  sales add up to the report's payments: after an order's invoice and
  credit note rows, a row for its money in the shift they do not say,
  "Taken on an open bill", "Taken earlier" (taken off) or "Other", its
  sales columns blank (ADR-550), its round-off what a payment taken again
  rounded anew (ADR-718). The ledger entries book each such row as a
  voucher after the documents': a Receipt, Payment, Contra or Journal
  numbered by its Z-report and the bill ("Z2-1 #0042 open"), the money against Customer advances
  (before an invoice), Round off and Customer credit (the guest's account
  once invoiced), so its payment ledgers come to the report's payments
  (ADR-718). The register and the ledger entries list the invoices, then
  the credit notes, each in number order; the day's sales list them by
  bill, and name who opened each by name (ADR-551).

## Data

- `GET /api/v1/z-reports?before=`: a page of 50, key `["z-reports",
  before]`; `next_before` for the next page.
- `GET /api/v1/z-reports/{number}`, key `["z-report", number]`, read again
  after half a minute: its figures never change, but what replaced it can
  (ADR-670).
- `POST /api/v1/z-reports/{number}/print`: the copy goes on the print queue.
- The close's answer carries `z_report`, the number the terminal shows.
- The shift's export files, listed and downloaded as CSV (ADR-104).
- `GET /api/v1/venue`, for the name on the slip.
- `carried`, on the report, is read at the close in its transaction and kept
  as the close counted it by any correction (ADR-384). The printed slip says
  it at the foot of SALES, "Open orders carried (2)".

## Interactions

| Action | Does | Then |
|---|---|---|
| View the report (terminal) | Opens the report | Back returns to Open the shift |
| Print a copy | Queues a COPY | A toast, "Printing a copy of Z-report 12." |
| A row (back office) | Opens that report | |
| Older reports | Loads the next page | More rows under |
| Tips | Opens the shift's tips | `tips.md` |
| Download | Saves that file | A failure is a toast; the screen stays |

## States

- **Loading:** "Loading the report", "Loading the reports", "Loading the
  files".
- **No reports yet:** "No Z-reports yet. Close the day on the till, from
  its profile menu, to issue the first." and, on a device that is a till,
  **Open the till** (BO-15).
- **No payments:** "No payments in this shift."
- **No exports:** "This shift has no export files. Shifts closed before
  exports existed have none."
- **Not allowed:** "You don't have permission to see reports. Ask a
  manager."
- **Not found:** "There is no Z-report 99."
- **Offline:** "Can't reach the mez server to load the report." with **Try
  again**.
- **A report from before the newer figures** (service types, tips by person,
  covers): those rows are left out, not shown as zero.

## Constraints

- No arithmetic: every figure, total and count is the document's. The one
  sum on screen is the slip's average bill, its total over its bills.
- Every number tabular and right-aligned; every target 48px on the till,
  the back office's 32 to 40px inside its rows.
- No primary: nothing on a report moves money.
- A difference is a word and a colour, never colour alone.
- A report is issued once and never edited; a mistake is a correction, a new
  report that names the one it corrects, issued from the back office's
  report (ADR-670).
- Categories are the menu's when the report is built, not when the item was
  sold. The printout lists every item; the screen folds them after ten.

## Reference

`mez Desktop Management.dc.html`, D23 Z Report (line 707). The design is the
close and the slip side by side on one screen. They are two screens here
(ADR-194): there is no report until the shift is closed, so the count and
the reconciliation are `terminal-close.md`, and the slip is beside the
report it summarises. Left out, and why:

- **Wallet** among the payments: there is none.
- **"Counter 1" under the venue on the slip:** a report is the venue's
  shift, not one device's.
- **"Close day & lock terminal":** the close is the step before; Lock is
  under the profile.
- **The slip in a monospace face:** Geist Mono is the receipt's preview
  alone. Figures are Geist, tabular from the root, which lines them up
  (tokens.md).

Changed: the slip's "Net sales" row is **Net**, then the taxes and a
**Total**, since the design's slip has no total.

Kept, though not drawn (rule 4): the report in full beside the slip, with
its tables by category, channel, service, staff and item; the Z-reports
list; Exports; corrections; Print a copy.
