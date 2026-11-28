# Back office: Tips

A closed shift's tips, pooled and split among the people who worked it. Built
in phase 09 (ADR-101, ADR-102). The rebuild left its layout as it was
(ADR-195). `web/backoffice/src/tips/TipsScreen.tsx`. At `/shifts/:id/tips`,
`reports.view` to read and `shift.manage` to pool; it belongs to the
**Z-reports** section.

## Purpose

After close, a manager decides who shares the night's tips, types in the hours
when the venue splits by hours, sees each share to the paisa before
committing, and pools them once.

## Layout

Inside the frame (`backoffice-shell.md`).

- **Opening it:** **Tips** beside Print a copy on a Z-report in the back
  office. A ghost button at the right leads back to the report.
- **The head:** "Tips" at 24px in Geist; under it the trading day the
  shift was for, "Shift of 20 Nov 2026", from the server's own answer (EB-19,
  Phase 20 Task 49e2, ADR-679), then the rule in words ("Split evenly",
  "Split by hours worked", "Split by role weight", "Kept by whoever took
  them"). Then the pool as the one total, with "In tips" beside it.
- **Not yet pooled**, "Who shares the tips": a table of people, first those
  the server suggests (everyone who took a tip or rang up an order, but by
  role weight not someone whose role is at 0, who takes no share: one who
  took a tip is listed Out, ADR-698), then the rest of the staff:
  - **Name**
  - **In the pool:** a box per row, ticked for In, with the word, "In" or
    "Out", in a 44px label; not an ink fill a row beside the screen's one
    ink primary (BO-41).
  - **Hours worked**, only when the rule is by hours: hours and minutes.
  - **Took:** tips on their own payments.
  - **Share:** the server's preview for the people in, redrawn after each
    change; a dash for someone out.
  - Under the table, why there is no preview when there is none ("Enter
    hours for everyone in the pool."). **Pool the tips** (the one primary)
    asks first: "Pool ₹70.00 among 3 people? A pool can't be changed once
    it's made."
- **Kept by whoever took them** (ADR-481), "Who keeps the tips": the same
  table without **In the pool**, its rows only the people whose payments
  carried a tip, each keeping what they took (Took and Share the same);
  nobody is added or left out, and a shift with no tips has nobody.
  **Record the tips** (the one primary) asks first: "Each keeps the tips on
  their own payments: ₹70.00 among 3 people. Once recorded it can't be
  changed."; then "The tips are recorded." and "Recorded at 1:52 AM. It
  can't be changed."
- **Pooled**, "The pool": the table read-only: Name, Role, Hours or Weight,
  Took, Share; and under it "Pooled at 01:52. It can't be changed." Someone
  who took a tip and was left out is listed with a share of nothing.

## Data

- `GET /api/v1/shift/{id}/tips`, key `["tips", id]`: the pool, or a preview
  with the suggested members.
- `GET /api/v1/staff`: everyone who can be added.
- `POST /api/v1/shift/{id}/tips/preview` `{members}`: the shares for the
  people in.
- `POST /api/v1/shift/{id}/tips` `{members}`: pools; needs `shift.manage`.
- Members are `{staff_id, minutes}`.
- The rule and each role's weight are set under Settings, Shift, tips and
  receipt (`backoffice-settings.md`).

## Interactions

| Action | Does | Then |
|---|---|---|
| In, Out | Adds a person or takes them out | The shares redraw |
| Hours, minutes | Sets their time | The shares redraw |
| Pool the tips, confirm | Records the pool | A toast, "The tips are pooled."; the read-only table |

## States

- **Loading:** "Loading the tips".
- **No tips:** "No tips were taken in this shift." and nothing more: no
  table and no Pool the tips, since there is nothing to share or record
  (BO-41); the Z-reports list, as before, offers no way in. A pool of
  nothing made before stays shown as it was made.
- **Refused:** the server's reason in words: "You don't have permission to
  do that. Ask a manager.", "Enter hours for everyone in the pool.", "This
  shift's tips are already pooled.", and by role weight, a pool of only
  roles at 0: "Everyone in the pool has a role at 0, which takes no share.
  Put in someone whose role weighs more." Someone at 0 put In shows a share
  of ₹0.00.
- **Offline:** "Can't reach the mez server to load the tips." with **Try
  again**.

## Constraints

- No arithmetic: every share is the server's; the screen only turns hours
  and minutes into minutes.
- Every number tabular and right-aligned; the back office's table (44px
  rows, 13px cells), a toggle of 32px and an hours field of 40px in a row
  (ADR-480).
- One primary: Pool the tips.
- A pool is made once per shift and cannot be corrected.
- Hours are typed at pooling: there are no timesheets in v1.

## Reference

The design draws no tips screen. D17's "Tips are paid out weekly" and D20's
roles are the nearest it comes; how a venue shares tips is its own rule, so
the rule is a setting and this screen applies it. Ours, kept under rule 4.
What each person took is also on Staff reports and on the waiter's shift
summary (`backoffice-reports.md`, `waiter-shift.md`).
