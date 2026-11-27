# Terminal: Print queue

What the printers are doing, and what did not print. Built in phase 07
(ADR-080, ADR-081); where it opens from moved with the rebuild (ADR-148,
ADR-161). `web/terminal/src/print/`: `PrintQueueSheet.tsx`, `print-queue.ts`,
`use-print-jobs.ts`.

## Purpose

A receipt that never printed is an invoice the guest never got. The queue
makes every job that has not printed visible, says why in words, and lets the
person at the terminal retry it or stop it.

## Layout

- **Where it opens from:**
  - **Not printed 2**, a danger pill in the top bar on every screen, there
    only while a receipt, a kitchen ticket or a Z-report is failing or has
    been given up on. A test page never counts: it is the Printers screen's
    and the setup wizard's, which show how it went (SET-14, ADR-508).
  - **Print queue** under the profile menu; for a waiter, under **More**.
  - **Print queue** beside the title on Orders, in danger with "(2 not
    printed)" while anything has failed.
- **The sheet** (`Sheet`: bottom on touch, a side panel with a mouse), titled
  "Print queue": the jobs, newest first. Each row:
  - the job's label, as the server names it: "Receipt INV/26-27/000042",
    "Duplicate ...", "Kitchen ticket, table 4"
  - its state as a chip
  - under the label, what is happening: "Waiting for Counter.", "Sending to
    Counter.", "Printed on Counter.", "Counter: connection refused. Try 3 of
    10; next try in 8s." counting down, or why it was given up on ("There is
    no printer for this. A manager adds one in the back office, under
    Printers; then Retry.", in a cashier's words where the server's are for
    its log, TILL-19; "Printer "Kitchen" has been retired. Retry prints it
    on the printer set up for it now."; "Cancelled by Asha."; "The printer
    was retired."; and one held by a restore, `held_by_restore` (EO-16,
    ADR-692): the chip "Held", and "Held after the venue was restored: it
    may already have printed. Retry prints it again, headed REPEAT; Cancel
    lets it go.", which lights "Not printed" until someone does one or the
    other)
  - **Retry**, for a job failing, given up on or cancelled, and **Cancel**,
    for one waiting, failing or given up on: Cancel is how a person clears
    a "Not printed" that need not print (ADR-508). A test page has Cancel
    and never Retry here. 48px. A refusal shows under them in words.

| State | Tone | Word |
|---|---|---|
| queued | neutral | Waiting |
| printing | info | Printing |
| done | success | Printed |
| failed | warning | Retrying |
| dead | danger | Not printed |
| cancelled | neutral | Cancelled |

## Data

- `GET /api/v1/print-jobs`, key `["print-jobs"]`: every job not printed or
  cancelled, and those printed or cancelled in the last two hours; and
  `receipt_printer`, whether the venue has one in service, so the till says
  a credit note or a Z-report "is printing" only when it is (TBS-28).
- The stream's print notice, and a resync, read it again: a job printing on
  another device's receipt printer shows here as it moves.
- `POST /api/v1/print-jobs/{id}/retry`: a failed, given-up or cancelled job
  back to the queue with ten fresh tries. One that had no printer, or whose
  printer has been retired since, takes the one set up for it now; if there
  is still none, "There is still no printer set up for this." A test page
  whose printer is retired is refused (`printer_retired`).
- `POST /api/v1/print-jobs/{id}/cancel` (`order.edit`): a job waiting,
  failing or given up on is let go, Cancelled, with who let it go. It no
  longer counts as Not printed, leaves the list after two hours like a
  printed one, and can be retried until then (ADR-508).

## Interactions

| Action | Does | Then |
|---|---|---|
| Not printed, or Print queue | Opens the sheet | |
| Retry | Queues it again | Waiting, then Printed when the printer takes it |
| Cancel | Lets it go | Cancelled, "Cancelled by ..."; the pill counts it no more |

## States

- **Nothing:** "Nothing to print, and nothing printed in the last two
  hours."
- **Error:** the words, in the sheet.
- **Offline:** the list stays as last read; Retry fails in words.

## Constraints

- State is a chip with a word, never colour alone.
- Nothing here is green: the queue is not money. Not printed is danger.
- Every target 48px.
- The pill is drawn only when something is wrong: a quiet top bar means every
  receipt came out.

## Reference

The design draws no print queue; this screen is ours, kept under rule 4. It
is where the design has no place for it: under the profile, as the flow map
says, and on Orders, beside the bills it prints.
