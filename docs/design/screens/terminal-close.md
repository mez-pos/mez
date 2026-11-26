# Terminal: Close the day

The end of a shift: the drawer is counted blind, checked against what was
expected, explained when it is out, and closed. The Z-report follows. Built in
phase 09 (ADR-093 to ADR-095) and laid out again from D23 in the rebuild's
Task 16j (ADR-194). `web/terminal/src/shift/CloseDayScreen.tsx`,
`DrawerCounter.tsx`, `ClosingStock.tsx`, `BackupCloseNote.tsx`,
`shift-logic.ts`, `backup-close-logic.ts`, `use-shift.ts`;
carried at `/shift/close` by `shell/pages.tsx`.

Opening the shift is `terminal-open-shift.md`.

## Purpose

Nobody at the drawer learns what it should hold until they have said what it
does hold. A closing takes a manager under three minutes with a full drawer.

## Layout

Reached from **Close the day** under the profile, for someone with
`shift.manage` while a shift is open. Inside the frame, in two steps. A rail
on the right from 1024px; under that the rail's facts are one line under the
title.

**The head, both steps** (T16, T17; Phase 19 Task 21c, ADR-498): the three
steps named, **Count**, **Check**, **Z-report** (`CloseSteps`): a step done
green with a tick, the one in hand ink, the next sunken, each saying so in
words as well. Then the step's title at the title's size, **Count the
drawer** or **Check and close**, and a line: "What the drawer should hold
stays hidden until the count is in, so the count is honest." on the first,
"Check the drawer against what was expected, then close. The Z-report
follows." on the second. The second step comes in at the top of the screen,
its title whole under the bar and the focus on it, however far down the
count was scrolled to Submit count (ET-22, Phase 20 Task 45c).

**Step 1, count the drawer:**

- **What is still open** (TBS-2, ADR-384), above the counter, in the
  warning tint with a warning sign: "2 orders are still open: T3 and 1 at the
  counter." (three tables or pickup codes named, the rest counted), "Once
  the count is in, every till waits for the close. Settle them first, or
  they carry into the next shift.", and **See open orders**, to Orders on its
  Open tab. It counts what that tab shows: a table paid in full and kept for
  its next round is paid, not open (ADR-383). With none open, or while the
  day's orders are read, it is not shown; when they cannot be read, a quiet
  line says so, with **Orders**.
- **The counter** (`DrawerCounter`), named "Count the drawer" for a screen
  reader (the page's title says it to the eye): over the rows, their labels
  in small caps, **Note or coin**, **How many**, **Amount**, as opening the
  shift has them; then a
  row for each note and coin of the venue's currency, largest first: the
  face as staff name it ("₹500", not "₹500.00"; a coin under the unit keeps
  its fraction, "$0.25"), the count, and the row's amount. The picked row has
  the ink ring inside its edge, as a chosen option has (tokens.md). Beside the rows the pad (`NumPad`, amount
  layout, large: a count is keyed digit by digit, with 00) and **Next**. Under them, "Counted so far" and the total, below
  1024px only: from 1024px the rail says it, so the screen has one total.
- **A row picked is always in sight** (TBS-15). At 768 tall the last coins
  start under the sticky foot; a row picked by a tap or by Next scrolls into
  view, and the screen keeps the foot's height clear when it scrolls, so the
  row lands above Submit count, never under it. Under 820px tall the
  paddings and gaps step down.
- Nothing on this step says, hints or rounds towards what is expected.
- **The foot, kept in sight:** the error line, **Back to the order screen**,
  and **Submit count** (the primary, 56px).

**Step 2, reconcile and close**, which is also what a counted shift opens on
after a reload or on another device:

- **The backup, named once** (ADR-557 point 4, ADR-561), under the title,
  while it is off or failing: in the warning tint with the backup's sign, as
  the open orders are on step 1, and nothing to press. "Nothing is backed
  up" over "6 days of sales and their 126 invoices are on this computer
  alone. Tell the owner: a backup is set in the back office, under
  Settings."; failing, "The backup is not working" over "... are not in it."
  and what whoever closes can do by the backup's `cause` (Phase 20 Task
  43a, ADR-660): "Its drive is not there: if it is a stick or a disk that
  was unplugged, plug it back in. Tell the owner either way." for `gone`,
  "Its drive is full. Tell the owner." for `full`, "Its destination is not
  answering: if this computer's internet is down, it carries on when that
  is back. Tell the owner." for `unreached`, and otherwise "Tell the owner:
  the back office says why." Never where the backup goes: `/backup/risk`
  carries the cause's word and nothing of the folder. Where nothing was counted,
  the same titles over the sentence without the counts. A cashier cannot
  set a backup and may not read its settings: what they can do is tell the
  owner. It is said on this step alone, never at the register and never as
  a dialog, and it stops nothing: Close the day does not wait on it.

- **Cash reconciliation**, a card: how the expected figure was reached
  (Phase 20 Task 45a, ADR-662), from the server's `parts`: **Opening
  float**, then each that moved the drawer, signed, "Cash in + ₹500.00",
  "Cash out − ₹120.50", "Cash taken for bills and tips + ₹116.00",
  "Handed back: voids and refunds − ₹50.00"; the float alone where the
  server gave no parts (a shift from before them, or one whose parts no
  longer make its figure). Then **Expected in drawer**, ruled off over
  them; Counted; then how it came out as a word in its own tint, never a colour
  alone: "Balanced" (green), "Short ₹9.50" (danger), "Over ₹282.00"
  (mustard), with a line under it saying whether that is within what the
  venue allows.
- **The note**, in the same card. Past the venue's limit it is owed: "₹282.00
  is more than the ₹100.00 allowed. Say why before closing.", a field
  labelled "Why?" (up to 500 characters) and **Save note**. Within the limit
  the field is "A note on the count, if there is one". A saved note shows as
  a quote: "Saved with the count. It can't be changed."
- **Closing stock**, when the back office has items marked Count at close
  (below).
- **The foot:** the error line and **Close the day** with a padlock (the
  primary), waiting while a note or a stock count is owed.
- **The last question** (ADR-662, ET-18), on Close the day: **Close the
  day?** with what carries over, in semibold, "Still open: T4 + T3, T8 and
  1 at the counter. They carry into the next shift." (a party named with
  the tables joined to it, from the floor; places past four counted) and
  "Paid and not yet closed: T5. It carries over too: close it on Tables
  when the guests leave."; then always "The Z-report is issued now, and
  nothing more goes through the till until a shift is opened." Asked where
  nothing is open too. **Cancel** and **Close the day**. Where the day's
  orders could not be read, "The open orders could not be read: look at
  Tables before closing."

**The rail, 22rem:** "The shift" in small caps; Trading day ("31 Oct
2026"), Opened ("12:25 PM", the venue's clock) and Opening float, and no
shift id (TBS-17, ADR-385); under 1024px "31 Oct 2026 · Opened 12:25 PM"
under the title. On step 1, "Counted so far" with the counter's
total as the one total on the screen.

## Closing stock (ADR-114)

- Listed once the drawer is counted: **Count the stock**, "How much of each
  is there now? The record is shown once the count is in.", and a field for
  each item in its unit, tabular, right-aligned. **Blind**, as the drawer is.
- **Save the stock count** sends every item together. An item left empty, or
  typed in words, is named under its own field before anything is sent. It is
  taken once per shift.
- Once it is in: **Closing stock**, each item's count and what it moved
  against the record, a loss in the danger colour, and "The change is the
  count against what the stock record said."
- With nothing marked, the section is not shown.

## Data

- `GET /api/v1/orders/today`, key `["orders", "today"]`, the Orders screen's
  own list and cache: on step 1, the orders whose status is `open`.
- `GET /api/v1/backup/risk` (any signed-in device), key `["backup", "risk",
  "close"]`: once, as step 2 arrives, for the note. Not read again while it
  is open, and a read that fails says nothing.
- `GET /api/v1/shift`, key `["shift"]`: the open shift, with `counted`,
  `reconciliation` and `reason` once they exist. Read on start, every 30
  seconds, and from every command's answer.
- `POST /api/v1/shift/{id}/count` `{total, denominations}`: its answer is the
  first place `reconciliation` appears.
- `POST /api/v1/shift/{id}/reason` `{reason}`.
- `POST /api/v1/shift/{id}/close`: needs `shift.manage`. Its answer carries
  `z_report`, the number of the report it issued.
- `GET` and `POST /api/v1/shift/{id}/stock-count`: needs `shift.manage`.
- One `Idempotency-Key` per attempt, reused on a retry of the same body.
- Denominations are sent as counted, rows with nothing in them left out; the
  server adds them up again and refuses a total that does not match.

## Interactions

| Action | Does | Then |
|---|---|---|
| Tap a row | Picks it | The pad types its count |
| Pad keys | Set the picked row's count | The row's value and the total redraw |
| Next | Picks the row below | At the last row, stays |
| Back to the order screen | Leaves, nothing recorded | Selling goes on |
| See open orders | Leaves for `/orders?tab=open`, nothing recorded | The open orders, to settle; Close the day brings the manager back |
| Submit count | Asks first: "2 orders are still open. They carry into the next shift." when any are, then "The count can't be changed once it's in. Submit ₹9,520.00?" | On yes, `shift.counted`; step 2. The gate now holds every path here |
| Save note | Records the reason | The quote; Close the day no longer waits for it |
| Save the stock count | Records the counts as stock movements | What each moved |
| Close the day | Asks the last question: what is open, what is paid and not closed, and that the Z-report follows (ADR-662) | On yes, closes the shift, issues the Z-report and its exports: a toast, "Shift closed."; Open the shift, with "Z-report 4 issued" and View the report |

## States

- **Loading:** "Checking the shift", from the gate.
- **Offline:** nothing is counted or closed offline. The refusal is a line in
  the foot and what was keyed stays.
- **Counted elsewhere:** a device that submits after another did gets "The
  drawer has already been counted." and, on the next read, step 2.
- **A currency with no table of notes:** "Type the total counted on the
  pad.", and the pad types one total, keyed as the pay screen keys money
  (ADR-569): the point where 00 was for a currency with minor digits, so
  1, 5, 0, the point, 2, 5 is 150.25; 00 kept for one with none.
- **A report that cannot be built:** the close is refused and says why; the
  shift stays open (ADR-097).
- **The backup well, or starting, or its count not read:** no note.
- **Permission denied:** Close the day is not in the profile menu without
  `shift.manage`; the server refuses the close as well.

## Constraints

- **Blind:** the expected figure exists on this screen only in step 2, and
  only from the server's answer to the count.
- **The count is final.** A counted drawer cannot be recounted, and a saved
  note cannot be changed.
- The only arithmetic in the UI is adding up the counter for display; the
  server's total is the one recorded.
- One primary per step: Submit count, then Close the day. Both stay at the
  foot under a long closing stock list.
- Every number is tabular and right-aligned; every target 48px, the pad's
  keys 64px.
- Open orders are not closed with the shift; they carry into the next one.
  Step 1 says how many before the count, and the Z-report how many the close
  carried and what was still to pay on them (ADR-384).

## Reference

`mez Desktop Management.dc.html`, D23 Z Report (line 707). The design is the
close and the report side by side on one screen; they are two here (ADR-194):
there is no report until the shift is closed, so its slip is not drawn beside
the steps, and the Z-report with its slip is the screen after
(`zreport.md`). The design shows the expected figure above the count; the
count here is blind, so step 1 has no figure to copy.

Not in the design and kept: closing stock, and the note's limit in words.

**The second language** (`new-claude-design/mez Terminal Floor and Shift.dc.html`,
T16 to T18; Phase 19 Task 21c, ADR-498). Taken: the three steps named, each
step titled by what it does, T16's line on why the count is blind, the
counter's columns in the open's words, the picked row in ink, "Counted so
far", the variance's word in its tint (Balanced green again). Kept against
them: the steps' structure (the check and close as one step, the Z-report
the screen after, `zreport.md`, drawn in Phase 19 Task 18c1); the pad and
Next beside the rows; Submit count, where T16 says "Done counting" (the
count is final, and the button says so). Not taken: T17's preset reasons
(the note is the manager's own words), its cash sales, refunds and paid-out
lines (the reconciliation carries the expected figure, not its parts), its
"Closing will" list (the Z-report's number is not known until the close,
and its other lines are the report's), and "The drawer is ₹20.00 short" as
the title (the word is the reconciliation card's, in its tint).
