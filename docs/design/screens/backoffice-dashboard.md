# Back office: Dashboard

Today so far against the same weekday last week at this time: what has sold,
how it stands against last week, when the day was busy and how guests paid.
Built from D12 in the rebuild's Task 16b (ADR-183); redrawn as B1 in Phase
19 Task 17b (ADR-471). `web/backoffice/src/dashboard/`: `Dashboard.tsx`,
`Figure.tsx`, `HourBars.tsx`, `TodayLists.tsx`, `DashLists.tsx`, `Panel.tsx`,
`today-logic.ts`, `dashboard-logic.ts`, `use-dashboard.ts`. At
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
      share and its amount, the most first: money taken, tax included.
  - **Low stock alerts** (`stock.manage`), in the narrow column, with **View
    all**: up to five items at or under their level, each with what is left
    in the warning or danger ink and a **Low** or **Out** chip; "2 more items
    are low". With no ingredient tracked it says "No ingredients tracked." and
    **Add what you keep, in Inventory.**, never "Nothing is low." (BO-10).
    Task 17c folds it into Needs attention.

## Data

Read every minute: the dashboard is left open, and nothing here is worth a
stream of its own.

- `GET /api/v1/reports/today` (`reports.view`, ADR-471): today's trading day
  up to the server's now (sales, payments by method, items, and each hour's
  bills, net sales and total), and `before`, the same weekday last week: its sales up to the same
  time of day by the venue's clock, its hours for the whole day, and
  `traded`, whether the venue's first shift was on or before it.
- The stock items, `GET /api/v1/stock` (`stock.manage`).

## Interactions

| Action | Does |
|---|---|
| View all (dishes) | Opens Sales reports |
| View all (stock) | Opens Inventory |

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
- **"trading since 8:02 AM":** the shift's opening is not in this read; the
  chart shows when trade began.
- **Needs attention, "Right now" and "Everything else is fine":** Task 17c.
- **The venue switcher and the profile in the sidebar:** ADR-470.
