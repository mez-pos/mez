# Back office: Dashboard

Today so far against the same weekday last week at this time: what has sold,
how it stands against last week, when the day was busy and how guests paid.
Built from D12 in the rebuild's Task 16b (ADR-183); redrawn as B1 in Phase
19 Tasks 17b and 17c1 (ADR-471, ADR-472). `web/backoffice/src/dashboard/`:
`Dashboard.tsx`, `Figure.tsx`, `HourBars.tsx`, `TodayLists.tsx`,
`NeedsAttention.tsx`, `Panel.tsx`, `today-logic.ts`, `needs-logic.ts`,
`dashboard-logic.ts`, `use-dashboard.ts`, `use-needs.ts`. At
`/backoffice/`, keys `g d`.

## Purpose

Open the laptop in the office and know how the day is going without opening a
report, against a fair comparison: a quiet morning is set beside last week's
morning, not beside a whole day.

## Layout

Inside the frame (`backoffice-shell.md`). Each card is for whoever may read
what is in it, and a card nobody could fill is not drawn.

- **The title, "Today"**, 24px, and under it the date and what it is set
  beside: "Thu 5 Nov · compared with last Thursday at this time", or, where
  the venue was not yet trading on that day, "Thu 5 Nov · nothing to compare
  with until next Thursday" (ADR-471).
- **The shift**, under the date (`reports.view`, it comes with the
  figures; Phase 20 Task 30e, ADR-612), where B1 drew "trading since
  8:02 AM": in ink, "Shift open since 9:02 AM, opened by Meera Iyer.", or
  "No shift is open."; one whose drawer is counted adds ": its drawer is
  counted, and it waits to be closed.", so an empty hour is not read as a
  quiet one. Nothing of its cash: the count is blind (ADR-095). Under it,
  once a shift has closed, the last close as its Z-report has it: "The
  last shift closed at 11:38 PM yesterday, by Arjun Rao: ₹6,473.74
  counted against ₹6,503.74 expected. Short ₹30.00, “a 30 rupee note
  given as change by mistake”. Z-report 14", the difference in its
  tone's ink (short danger, over warning, balanced success), the reason
  where one was given, and the report's number a link to it. A time on
  the venue's today is the time alone, yesterday's says "yesterday", an
  earlier one its date ("9:02 AM on 21 Nov 2026"), so a shift left open
  since Saturday does not read as since this morning.
- **Four figures** (`reports.view`), four across from 1280px, two from 640px,
  each a card with what it is, the figure at the total's size, and a line
  under it. No icon circles.
  - **Net sales so far:** after discounts and before tax; "21% up on last
    Thursday, ₹16,890.00" with an arrow; "Under 1% up" for a difference
    short of a whole percent; "Same as" only for the same amount.
  - **Bills:** "4 more than last Thursday", "1 fewer", "Same as".
  - **Average bill:** net sales over the bills; "₹12.00 down on last
    Thursday"; "No bills yet" before the first.
  - **Guests:** with "Busiest hour: 1 to 2 PM" under it.
  Where there is no day to compare with, the figures have no comparison
  line; the subtitle says why, once.
- **Under them**, from 1280px a wide column (two thirds) and a narrow one;
  under 1280px, one column.
  - **Sales by hour** (`reports.view`), its key beside the title (Today in
    ink, last Thursday in the light series), under it on a phone: for each
    hour of the trading day from 8 AM to 10 PM (from the day's start where
    that is later), wider where either day sold outside it, today's net
    sales beside last week's against a round axis, every other hour named
    (every fourth on a phone). Net, as the headline is, so the bars add up
    to it. Last week's whole day is drawn; the hour still running is a
    lighter ink, its name bold, and "This hour so far" in the key while it
    has a bar. No scale while neither day has a bar.
  - **Top dishes**, with **View all** to Sales reports, and **How guests
    paid**, side by side from 768px:
    - Top dishes: the five with the most net sales, each with a mustard bar
      under its name against the best, "14 sold" and its net sales.
    - How guests paid: one stacked bar, then each method with its swatch, its
      share and its amount, the most first: money taken, tax included. At
      its foot, for whoever also holds `order.open`, "Right now: 6 open
      orders worth ₹4,980.00 on 5 tables." ("none at a table", "4 of them on
      3 tables").
  - **Needs attention** in the narrow column, the wide one's height from
    1280px, and under 1280px straight after the figures, before the chart;
    its count beside the title (ADR-472): problems before praise,
    each a row with an icon in its tone's ink, on no tile (BO-40), what is wrong, what it means
    and a chevron, opening where it is fixed, each for whoever may fix it:
    - a printer not answering (`settings.edit`): "Kitchen printer is not
      answering" over "Kitchen tickets have not printed since 1:20 PM. Last
      try at 1:44 PM: Could not reach the printer."; to Printers;
    - a table waiting too long (`order.open`, ADR-473): a ticket late in the
      kitchen by its station's own minutes, "Table 3 has waited 37 minutes"
      over "Still with Kitchen; on the pass from Bar; a later course is
      held."; it opens nothing, the kitchen's board being where it is put
      right; past three, the two waiting longest and "3 more are waiting
      too long" (counted as three in the title's count; "At least 1 more"
      where the server read sixty and left more);
    - a restore nobody has read (`settings.edit`, ADR-690): "The venue was
      restored from its backup" over "Restored at 5:30 PM. Bills from
      SLC/26-27/000061 and credit notes from CN/26-27/000004 may exist on
      paper only: give them to your accountant. Tax and numbering says
      more."; to Tax and numbering, where it is read in full; one row for
      each, until it is marked read there;
    - the backup off or failing (`settings.edit`); to Settings, Backup.
      Where the server counted what no backup holds (ADR-557, ADR-560),
      the title says the days of sales and the line their invoices: "6 days
      of sales are not backed up" over "Those sales and their 126 invoices
      are on this computer alone: if its disk fails, they go with it. Set
      it up in Settings."; failing, "The backup is failing: 6 days of sales
      are not in it" over when it last had everything by the count's own
      time ("Nothing it holds now has everything." for a destination that
      lost what it had, whatever its status last said), the invoices, and
      the cause in a sentence where mez can name it, "Its folder is not
      there: is its drive plugged in? Settings says what to do." (Phase 20
      Task 43a, ADR-660), or "See why in Settings." where it cannot; with
      nothing counted yet, or none traded,
      "Nothing is being backed up" and "The backup is failing" as before.
      Off after a restore, while Settings offers the destination it came
      from (Phase 20 Task 42c2, ADR-694): "Backups are off since the
      restore" (with the days, "Backups are off since the restore: 2 days
      of sales are not backed up") over "It was restored from
      D:\mez-backup at 12:25 AM: Settings backs up there again in one
      press, if the computer it came from is not selling on it.", the
      invoices first where counted, which are counted from when the backup
      was last written, not from never.
      It cannot be put away: it stands until the backup is well;
    - ingredients low or out (`stock.manage`), one row, "Oat milk and Idli
      batter are low or out" over what is left ("Oat milk: none left",
      "Idli batter: 1,500 g left", and for one below zero "Milk: sold more
      than was received", ADR-674); to Inventory;
    - dishes sold out (`menu.edit`), one row, "Latte is sold out" over "Back
      on sale at 4:00 AM, or sooner from Menu."; one dish opens in Menu.
    At its foot, "Checked and fine:" and what was read and found well
    ("no printer is failing, nothing is low or sold out and the last
    backup was at 10:30 PM"), never "Everything else is fine", which called
    fine what is not checked, as orders still open from a closed shift
    (BO-39); "Nothing needs attention." where nothing is
    wrong; "Could not read the printers." with **Try again** where a part's
    last read failed, and then nothing is called fine. A time on another day
    than today carries its date.

## Data

Read every minute: the dashboard is left open, and nothing here is worth a
stream of its own.

- `GET /api/v1/reports/today` (`reports.view`, ADR-471): today's trading day
  up to the server's now (sales, payments by method, items, and each hour's
  bills, net sales and total), and `before`, the same weekday last week: its sales up to the same
  time of day by the venue's clock, its hours for the whole day, and
  `traded`, whether the venue's first shift was on or before it. And
  `shift` (ADR-612): `open`, the shift open now (its trading day, who
  opened it, by the name they have now, when, and `counted`), and `last`,
  the shift closed last as its Z-report now stands, the latest correction
  or the original (its number, who closed it as the report names them,
  when, `expected`, `counted`, `variance` and `reason`); each null where
  there is none. `GET /api/v1/shift` is not read: it is the till's
  (`order.open`) and stays at the venue.
- For Needs attention, each for whoever may read it and under the key its
  own screen reads: `GET /api/v1/printers` with each printer's
  `last_printed_at`, `last_failed_at`, `failure` and `given_up`
  (`settings.edit`), `GET /api/v1/settings/backup` (`settings.edit`),
  and while it is off or failing `GET /api/v1/backup/risk` under
  `["backup", "risk"]`, the key the sidebar's note reads (ADR-560),
  `GET /api/v1/stock` (`stock.manage`), `GET /api/v1/menu/editor`
  (`menu.edit`, read again on a menu change), `GET /api/v1/restores`
  (`settings.edit`) under `["settings", "restores"]`, the key Tax and
  numbering's notice reads.
- `GET /api/v1/orders/today` (`order.open`), for Right now.
- `GET /api/v1/orders/waiting` (`order.open`), for a table waiting too long:
  each order with a ticket late in the kitchen, at a station worked from a
  board, sent since the trading day began (ADR-473).

## Interactions

| Action | Does |
|---|---|
| View all (dishes) | Opens Sales reports |
| Z-report 14 (the last close) | Opens that Z-report |
| A row of Needs attention | Opens where it is fixed: Printers, Settings, Backup, Inventory, or the dish in Menu; a table waiting opens nothing |

Nothing here changes anything.

## States

- **Reading:** "Reading" in a figure's place; "Reading today's sales" in a
  card.
- **Not read:** "Not read" in a figure's place; the card says so with **Try
  again**.
- **Not read again:** where a read fails after one that worked, the figures
  stay, and under the title "These are the figures at 10:34 PM: the latest
  could not be read." with **Try again**.
- **Nothing yet:** "No bill has been paid yet today." under the bars;
  "Nothing has sold yet today."; "Nothing has been paid yet today."; "Nothing
  sold by this time last Thursday"; "No bill by this time last Thursday".
- **No such day yet:** the subtitle's "nothing to compare with until next
  Thursday", no comparison lines, no second series or key.
- **A role that reads neither the figures nor the stock:** one card, "Today's
  figures are for whoever may read the reports. Your sections are in the
  sidebar.", or, for a role that opens nothing, "Your role opens no back
  office sections. Ask the owner if you need one."
- **Offline:** the last figures stay; the bar says the server is
  unreachable.

## Constraints

- No primary: nothing here moves money.
- Every figure is the server's; the only sums here are a difference, a
  percentage, an average, a share and a bar's height.
- A change is an arrow and words that say the direction ("up on", "more
  than"), never a colour alone.
- Today is cut at the server's now and last week at the same time of day by
  the venue's clock, so the two windows are the same length of trade.
- Holds together down to 1024 wide, and stacks on a phone.

## Reference

`mez Back Office.dc.html`, B1 Dashboard. Left out, and why:

- **The Today, This week and This month switch:** Sales reports has ranges.
- **"6 devices online":** a device's last seen is written on its requests,
  not while it sits connected (ADR-472).
- **"Both run out tomorrow at this rate" and who marked a dish sold out:**
  neither is kept.
- **"Mains are at the pass; dessert is held."** said by course: a ticket is
  a station's, so the line names stations ("on the pass from Bar").
- **The venue switcher and the profile in the sidebar:** ADR-470.
