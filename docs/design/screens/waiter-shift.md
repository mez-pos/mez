# Waiter: Your shift

What the person signed in has done in the open shift, and the way to sign out
at the end of it. Built from T08 in the rebuild's Tasks 14b and 14c (ADR-173,
ADR-174), redrawn as W6 in Phase 19 Task 19d (ADR-490).
`web/terminal/src/waiter/ShiftSummary.tsx`, `shift-summary-logic.ts`; the
figures are `shift.MineOf` in `internal/domain/shift/mine.go`. At
`/waiter/shift`, under **More** in the waiter's navigation.

## Purpose

See your own tables, orders, sales and tips for the shift before you go.

## Layout

One card, 680px, in the middle of the screen under the waiter's frame (the
mark alone, then the navigation). Its head and foot stay; the middle
scrolls.

- **The head:** the initials in an ink round mark, as the header's profile
  draws them; "Kabir’s shift" at the title's size; under it the shift's
  opening and "to now" ("Fri, 6 Nov 2026 · 9:47 PM to now"); and at the
  right a success chip, "On shift · 7h 26m".
- **Four figures in a row**, divided by hairlines, each a label over a
  figure at the title's size: **Tables served**, **Orders taken**, **Sales
  handled**, **Tips collected**. The two sums take the wider columns, so
  "₹1,24,800.00" fits.
- **Tips by table**, under a meta-caps label: a row for each table, its
  name, a mustard bar against the largest on a sunken track, and the tips.
  Orders with no table are "No table".
- A line under them: "Tables and orders are the ones you opened; sales and
  tips are on the payments you took. Tips are shared out after the day
  closes."
- **The foot:** "End shift signs you out. A manager counts the drawer and
  closes the day.", and **End shift** (the primary, ink, 56px).

## Data

- `GET /api/v1/shift/mine`, key `["shift", "mine"]`: for whoever asks, in
  the open shift: `opened_at`, `first_at` (when they first touched an
  order), `tables`, `orders`, `sales`, `tips`, and the tips by table.
- The live floor, for table names. `GET /api/v1/venue` for the zone.
- `DELETE /api/v1/sessions/current`: End shift.

## Interactions

| Action | Does | Then |
|---|---|---|
| End shift | Signs the person out | Staff login. The shift itself stays open |

## States

- **Loading:** "Adding up your shift" under the head.
- **Error:** the server's words, with **Try again**.
- **No tips:** "No tips yet this shift."
- **Someone who has done nothing:** the figures are zero, and "On shift"
  counts from the shift's opening.
- **Offline:** the figures stay as last read; End shift still signs out
  here.

## Constraints

- Every figure is the server's: nothing is added up on the tablet.
- "On shift" runs from the person's first order, since nobody clocks in (no
  timesheets in v1).
- A refund is not taken off Sales handled. A table the cashier opened counts
  for the cashier, not the waiter who served it.
- Tips are those taken, not this person's share of the pool: the pool is
  worked out after the close (`tips.md`).
- One button: End shift, the screen's one primary in ink (W6). It takes no
  money and ends nothing but the person's session.

## Reference

W6 in `mez Waiter Tablet.dc.html` (Phase 19). Before it, `mez Tablet
Waiter.dc.html`, T08 Shift Summary (line 552). Left out, and why:

- **Guest ratings** ("4.9 average from 11 guest ratings"): nothing collects
  them before phase 11.
- **The area beside the role** ("Main Dining"), and the role: nobody is
  assigned an area, and the person knows their role.
- **Print summary:** nothing prints one.

Changed: W6's "Tips" is **Tips collected**, because what a person takes
and what they are paid from the pool are two figures. **End shift** signs
the person out and no more: closing the day is a manager's, with the drawer
count (`terminal-close.md`).
