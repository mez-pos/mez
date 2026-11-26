# Back office: Printers

The venue's printers, and where receipts and each station's tickets print.
Built in phase 07 (ADR-080, ADR-081) and laid out again on Task 16's patterns
in the rebuild's Task 16k (ADR-195). `web/backoffice/src/printers/`:
`PrintersScreen.tsx`, `PrinterTable.tsx`, `PrinterRouting.tsx`,
`PrinterFormModal.tsx`, `printers-logic.ts`, `use-printers.ts`. Section
**Printers**, path `/printers`, `settings.edit`, keys `g t`. Settings links
here from its rail.

## Purpose

Tell the venue which printer is where, send a test page, and know from the
last job whether each one is working.

## Layout

Inside the frame (`backoffice-shell.md`).

- **The head:** "Printers" at 24px in Geist (ADR-470), a line of counts under it ("3
  printers, 1 retired", or "None yet"), and **Add a printer** at the right.
- A line over the table for what an action was refused for, named for the
  printer.
- **The table**, in a card, in the order added, the back office's table
  (44px rows, 13px cells under 12px headers; ADR-474, ADR-478), with no
  icon beside a name:

  | Column | Shows |
  |---|---|
  | Printer | its name, and how it is reached, in Geist with tabular figures: `10.0.0.5:9100`, or `USB: EPSON TM-T82` for one this computer drives through Windows |
  | Paper | "80mm, 48 characters", "80mm, 42 characters" or "58mm, 32 characters" (ADR-458) |
  | Prints | "Receipts", and each station's tickets ("Kitchen, Bar"); "Retired" muted for a retired one |
  | Last print | the newest job's state as a chip, with when ("12 min ago"); or "Nothing printed yet" |
  | | **...**: Test page, Edit, and Retire or Bring back |

  On a card narrower than 42rem (672px, a phone or an upright tablet) the table is the phone's (ADR-485): the printer, its last print's chip and its "..." as columns; under the name its paper and what it prints ("80mm, 48 characters · Receipts", or "Prints nothing yet", or "Retired"), then the last print's words and its error, or "Nothing printed yet".

- **Where things print**, a card beside it from 1280px, at the back
  office's side width (`w-aside`, 307 to 380px; TECH-17), and under the
  table below that: **Receipts**, then a row per
  station ("Kitchen tickets"), each a select of the printers in service and
  **None**. A change saves at once and says "Saved". With no stations: "No
  stations yet. They are added in the menu, with the items made at each."
- **Add, Edit** (a modal): **Name**; **Find printers**, the setup wizard's
  search (EB-19, Phase 20 Task 49d, ADR-677): "Looking on this computer and
  its network. This can take up to 20 seconds.", then what answered, each a
  button ("Network printer at 192.168.1.77", "Answers on the printer
  port", or "Plugged into this computer", with "Already added" on one the
  venue has), and "Found 1 printer. Searched this network and this
  computer's own printers." ("Found no printer. ... Check it is on and on
  the same network, or type its address."); a pick fills How it connects
  and the address, and saves nothing; **Look again** after; **How it connects**, "Network (IP
  address)" or "USB, on this computer (Windows)"; the **IP address** ("Like
  192.168.1.50. Port 9100 unless you add another.") or **The printer's name
  in Windows**; **Paper**, "80mm, 48 characters", "80mm, 42 characters" or
  "58mm, 32 characters", under it "Most 80mm printers print 48 characters
  to a line, some 42. The test page's ruler says which." (a refusal of
  either the paper or its line shows here; ADR-458); and, when adding,
  **What it
  prints**: Receipts, each station's tickets, or Decide later, starting on
  what nothing prints yet (receipts, then the first station with no
  printer) (BO-15); **Save**. Errors under their field.

## Data

- `GET /api/v1/printers`, key `["printers"]`: `printers[]` (id, name,
  transport, address, paper_mm, columns, active, is_receipt, stations[],
  last_job, and when it last printed and last failed, the failure's words
  and whether the queue gave up: `last_printed_at`, `last_failed_at`,
  `failure`, `given_up`, which the dashboard and the sidebar's count read,
  ADR-472)
  and `stations[]`. Read again after every change and on the stream's print
  notice, so a test page or a failing receipt moves Last print live.
- `POST /api/v1/printers`, `PUT /api/v1/printers/{id}`, `POST
  .../{id}/retire`, `.../restore`.
- `PUT /api/v1/printers/receipt` `{printer_id}` and `PUT
  /api/v1/stations/{code}/printer` `{printer_id}`; null is none.
- `POST /api/v1/printers/{id}/test`: a test page through the print queue, so
  it retries and shows on the terminals' queue like any other job.

## Interactions

| Action | Does | Then |
|---|---|---|
| Add a printer, Save | Creates it, then sets it to what it prints | Its row appears, and Where things print shows it. If setting it fails, the printer is kept and the screen says so: pick it under Where things print |
| Edit, Save | Changes its name, connection or paper | Jobs already queued keep their bytes (ADR-080); given another address, its test pages not printed are let go, cancelled, since they were for where it was (ADR-508) |
| Test page | Queues one | A toast, "Test page queued. Check the printer."; Last print follows it |
| Retire | Asks first, saying what it prints (BO-31): "Retire Counter?", "It prints receipts and Kitchen tickets. Once it is retired, they print nowhere until you choose another printer under Where things print. Bringing it back does not give them back to it.", or "It prints nothing yet. You can bring it back."; **Retire Counter** in danger. Then it stops sending to it | "Counter retired." Its test pages not printed are let go, cancelled; its other queued jobs are given up on, and a retry of one prints it on the printer set up for it now (ADR-508); it stops printing receipts; its stations print nowhere until given another. A cancelled last print says why in the muted colour, not as a fault (BO-42) |
| Bring back | Puts it in service | "Counter is back in service." It does not take back the receipts or stations |
| A select under Where things print | Sets that printer | "Saved" |

## States

- **Loading:** "Loading the printers".
- **None:** "No printers yet. Add the receipt printer first, then one for
  each station that needs tickets." and **Add a printer** in the card, at
  the venue (BO-15).
- **Error:** the server's words, with **Try again**.
- **Refused:** a line over the table, or under the field in the form.
- **Not allowed:** the frame's "That is not yours to open".

## Constraints

- No green primary: nothing here moves money. The form's Save is its own.
- A printer has no chip of its own. The server cannot tell whether a printer
  is reachable; its last job is the evidence, so the row shows that job's
  chip.
- What an action answered is a toast; what it was refused for is a line over
  the table.
- Retire asks first, as Retire does on the floor and the menu (BO-31):
  Bring back is one click, but what the printer printed does not come back
  with it.
- Printing is ASCII only (ADR-079); a non-Latin name prints as "?".

## Reference

The design draws no printers screen: D22 lists "Printers & devices" as a
section of Settings and draws nothing under it. This one is ours, kept under
rule 4, on the table pattern of D19 and D20 so it reads as the same app
(ADR-195).
