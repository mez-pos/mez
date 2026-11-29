-- The print queue: printers and the jobs waiting for them (ADR-080).

-- name: CreatePrinter :one
INSERT INTO printers (venue_id, name, transport, address, paper_mm, line_columns, active, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
RETURNING id;

-- name: PrinterByID :one
SELECT id, venue_id, name, transport, address, paper_mm, line_columns, active, created_at, updated_at
FROM printers
WHERE id = ?;

-- name: CreatePrintJob :one
INSERT INTO print_jobs (venue_id, printer_id, kind, label, payload, state, attempts, next_attempt_at,
                        last_error, order_id, event_seq, station, created_at, updated_at, head_end)
VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: PrintJobByID :one
SELECT id, venue_id, printer_id, kind, label, payload, state, attempts, next_attempt_at, last_error,
       order_id, event_seq, station, created_at, updated_at, done_at, head_end, maybe_printed
FROM print_jobs
WHERE id = ?;

-- name: DuePrintJobs :many
-- The next job for each printer, if it is due: the oldest job not yet done
-- or dead. A printer's jobs print one at a time and in order, because a job
-- still printing, or failed and waiting out its backoff, holds back every
-- later one for that printer. Jobs with no printer are never picked. With
-- it, what the queue adds to its bytes as it sends (ADR-591): when it was
-- queued and where a kitchen ticket's head ends, read in the venue's zone,
-- and whether it may have printed already.
SELECT j.id, j.venue_id, j.printer_id, j.kind, j.label, j.payload, j.state, j.attempts,
       j.created_at, j.head_end, j.maybe_printed,
       p.name AS printer_name, p.transport, p.address, p.active AS printer_active, p.line_columns,
       v.timezone
FROM print_jobs j
JOIN printers p ON p.id = j.printer_id
JOIN venues v ON v.id = j.venue_id
WHERE j.state IN ('queued', 'failed')
  AND j.next_attempt_at <= sqlc.arg(now)
  AND j.id = (
      SELECT min(k.id) FROM print_jobs k
      WHERE k.printer_id = j.printer_id AND k.state IN ('queued', 'printing', 'failed')
  )
ORDER BY j.id;

-- name: ClaimPrintJob :execrows
-- Moves a job the worker picked to printing, and counts the attempt. It
-- matches only from the state the worker saw, so two claims of one job
-- cannot both succeed.
UPDATE print_jobs
SET state = 'printing', attempts = attempts + 1, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND state = sqlc.arg(from_state);

-- name: FinishPrintJob :execrows
-- Records how a send went. Only a job still printing can finish.
UPDATE print_jobs
SET state = sqlc.arg(state), next_attempt_at = sqlc.arg(next_attempt_at), last_error = sqlc.arg(last_error),
    done_at = sqlc.narg(done_at), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND state = 'printing';

-- name: BringForwardPrintJobs :execrows
-- A printer that did not answer a send answers again (EK-7, ADR-590): its
-- jobs waiting out a backoff are due now, not a minute or five later. Their
-- tries are left as they are.
UPDATE print_jobs
SET next_attempt_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE printer_id = sqlc.arg(printer_id) AND state = 'failed' AND next_attempt_at > sqlc.arg(now);

-- name: FailedPrintJobsFor :one
-- How many of a printer's jobs wait out a backoff: a printer with none left
-- is asked no more whether it answers (ADR-590).
SELECT count(*) FROM print_jobs WHERE printer_id = sqlc.arg(printer_id) AND state = 'failed';

-- name: UnprintedPrintJobsFor :one
-- How many of a printer's jobs are neither printed nor let go: waiting,
-- being sent, failing or given up on. Once a person lets the last of them
-- go, a word that the printer failed stands for nothing (ADR-702).
SELECT count(*) FROM print_jobs WHERE printer_id = sqlc.arg(printer_id) AND state IN ('queued', 'printing', 'failed', 'dead');

-- name: RequeueStalePrintJobs :execrows
-- On start, jobs a crash left printing go back to queued. Whether their
-- bytes reached the printer is unknown; printing twice beats never, and the
-- second is headed REPEAT (ADR-591).
UPDATE print_jobs
SET state = 'queued', next_attempt_at = sqlc.arg(now), updated_at = sqlc.arg(now),
    last_error = 'the server stopped while this was printing', maybe_printed = 1
WHERE state = 'printing';

-- name: ReceiptPrinter :one
-- The venue's receipt printer, if it has one in service, and its line.
SELECT id, paper_mm, line_columns
FROM printers
WHERE venue_id = ? AND is_receipt = 1 AND active = 1;

-- name: StationPrinter :one
-- The printer a station's tickets go to, if it has one in service, and its
-- line.
SELECT p.id, p.paper_mm, p.line_columns
FROM stations s
JOIN printers p ON p.id = s.printer_id
WHERE s.venue_id = ? AND s.code = ? AND p.active = 1;

-- name: BumpPrintVersion :exec
-- Moves the venue's print version on, in the transaction that changed a job.
INSERT INTO print_versions (venue_id, version)
VALUES (?, 1)
ON CONFLICT (venue_id) DO UPDATE SET version = print_versions.version + 1;

-- name: BumpAllPrintVersions :exec
-- For a change that touches every venue at once: the requeue on start.
UPDATE print_versions SET version = version + 1;

-- name: PrintVersion :one
SELECT CAST(coalesce((SELECT version FROM print_versions WHERE venue_id = ?), 0) AS INTEGER) AS version;

-- name: PrintJobsForVenue :many
-- The queue as staff see it: every job not yet printed or let go, and what
-- printed or was let go since the given time, newest first. Payloads stay
-- behind.
SELECT j.id, j.printer_id, coalesce(p.name, '') AS printer_name, j.kind, j.label, j.state, j.attempts,
       j.next_attempt_at, j.last_error, j.order_id, j.station, j.created_at, j.updated_at, j.done_at
FROM print_jobs j
LEFT JOIN printers p ON p.id = j.printer_id
WHERE j.venue_id = sqlc.arg(venue_id) AND (j.state NOT IN ('done', 'cancelled') OR j.updated_at >= sqlc.arg(since))
ORDER BY j.id DESC
LIMIT sqlc.arg(max_jobs);

-- name: RetryPrintJob :execrows
-- A person's retry: a failed, dead or cancelled job back to the queue with
-- its tries restored, on the printer given (the one it had, or the one set
-- up for it now).
UPDATE print_jobs
SET state = 'queued', attempts = 0, printer_id = sqlc.arg(printer_id), next_attempt_at = sqlc.arg(now),
    last_error = '', updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id) AND state IN ('failed', 'dead', 'cancelled');

-- name: CancelPrintJob :execrows
-- A person's cancel: a job that has not printed, waiting, failing or given
-- up on, is let go, with who let it go (ADR-508). It can still be retried
-- while it is listed.
UPDATE print_jobs
SET state = 'cancelled', last_error = sqlc.arg(reason), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id) AND state IN ('queued', 'failed', 'dead');

-- name: LetGoPrinterTests :execrows
-- A printer retired or moved: its test pages not printed are let go. A test
-- page is for that printer, where it was; on another it tests nothing.
UPDATE print_jobs
SET state = 'cancelled', last_error = sqlc.arg(reason), updated_at = sqlc.arg(now)
WHERE printer_id = sqlc.arg(printer_id) AND venue_id = sqlc.arg(venue_id) AND kind = 'test'
  AND state IN ('queued', 'failed', 'dead');

-- name: LetGoSupersededTest :execrows
-- A test page whose send has just failed, with a newer test page for its
-- printer waiting: let go, so its retries do not hold the newer one back
-- (SET-38). A receipt or a ticket is no test page, and is never let go so.
UPDATE print_jobs
SET state = 'cancelled', last_error = sqlc.arg(reason), updated_at = sqlc.arg(now)
WHERE print_jobs.id = sqlc.arg(id) AND print_jobs.kind = 'test' AND print_jobs.state = 'failed'
  AND EXISTS (
      SELECT 1 FROM print_jobs k
      WHERE k.printer_id = print_jobs.printer_id AND k.kind = 'test' AND k.id > print_jobs.id
        AND k.state IN ('queued', 'printing', 'failed')
  );

-- name: StopRetiredPrinterJobs :execrows
-- A printer retired: what still waits for it goes dead at once, in plain
-- view, where the worker would have put it at its next try. A person's
-- retry prints it on the printer set up for it now.
UPDATE print_jobs
SET state = 'dead', last_error = sqlc.arg(reason), updated_at = sqlc.arg(now)
WHERE printer_id = sqlc.arg(printer_id) AND venue_id = sqlc.arg(venue_id) AND state IN ('queued', 'failed');

-- name: PrintOutcomesForVenue :many
-- Each printer's newest job printed whole, and its newest that failed or
-- died, for the venue's health summary (ADR-361): at most two rows a
-- printer. A job still queued or printing says nothing yet, nor does one
-- held by a restore (held_reason, ADR-692): it was given up on by the
-- restore, not by the printer, which may answer well.
SELECT j.printer_id, j.state, j.last_error, j.updated_at, j.done_at
FROM print_jobs j
WHERE j.id IN (
    SELECT max(k.id) FROM print_jobs k
    WHERE k.venue_id = sqlc.arg(venue_id) AND k.printer_id IS NOT NULL AND k.state = 'done'
    GROUP BY k.printer_id
    UNION
    SELECT max(k.id) FROM print_jobs k
    WHERE k.venue_id = sqlc.arg(venue_id) AND k.printer_id IS NOT NULL AND k.state IN ('failed', 'dead')
      AND NOT (k.state = 'dead' AND k.last_error = CAST(sqlc.arg(held_reason) AS TEXT))
    GROUP BY k.printer_id
)
ORDER BY j.id;

-- name: PrintersForVenue :many
-- The venue's printers with each one's newest job, for the back office.
SELECT p.id, p.name, p.transport, p.address, p.paper_mm, p.line_columns, p.active, p.is_receipt,
       CAST(coalesce(j.id, 0) AS INTEGER) AS last_job_id, coalesce(j.state, '') AS last_job_state,
       coalesce(j.label, '') AS last_job_label, coalesce(j.last_error, '') AS last_job_error,
       j.updated_at AS last_job_at
FROM printers p
LEFT JOIN print_jobs j ON j.id = (SELECT max(k.id) FROM print_jobs k WHERE k.printer_id = p.id)
WHERE p.venue_id = ?
ORDER BY p.id;

-- name: StationsWithPrinters :many
-- The stations a printer may print for: those in service that make items.
-- Nothing is sent to an expo, so a printer of its would print nothing
-- (ADR-453).
SELECT code, name, printer_id
FROM stations
WHERE venue_id = ? AND active = 1 AND kind = 'prep'
ORDER BY sort_order, id;

-- name: UpdatePrinter :execrows
UPDATE printers
SET name = sqlc.arg(name), transport = sqlc.arg(transport), address = sqlc.arg(address),
    paper_mm = sqlc.arg(paper_mm), line_columns = sqlc.arg(line_columns), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id);

-- name: SetPrinterActive :execrows
-- Retiring also stops it printing receipts; its stations keep pointing at
-- it, and print nowhere until given another (StationPrinter needs active).
UPDATE printers
SET active = sqlc.arg(active), is_receipt = CASE WHEN sqlc.arg(active) THEN is_receipt ELSE 0 END,
    updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id);

-- name: ClearReceiptPrinter :exec
UPDATE printers SET is_receipt = 0, updated_at = sqlc.arg(now)
WHERE venue_id = sqlc.arg(venue_id) AND is_receipt = 1;

-- name: MarkReceiptPrinter :execrows
UPDATE printers SET is_receipt = 1, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id) AND active = 1;

-- name: SetStationPrinter :execrows
-- A station in service that makes items: an expo is no station to print for.
UPDATE stations SET printer_id = sqlc.narg(printer_id), updated_at = sqlc.arg(now)
WHERE venue_id = sqlc.arg(venue_id) AND code = sqlc.arg(code) AND active = 1 AND kind = 'prep';

-- name: StuckPrintingJobs :many
-- Jobs marked printing for longer than any send takes (ADR-376). One this
-- process is still sending is not stuck; the queue knows which those are
-- and leaves them.
SELECT id, venue_id
FROM print_jobs
WHERE state = 'printing' AND updated_at < sqlc.arg(before);

-- name: RequeueStuckPrintJob :execrows
-- One stuck job back to queued, if it is still printing. Its bytes may have
-- gone, so it prints again headed REPEAT (ADR-591).
UPDATE print_jobs
SET state = 'queued', next_attempt_at = sqlc.arg(now), updated_at = sqlc.arg(now),
    last_error = 'the send did not finish and nothing recorded it; tried again', maybe_printed = 1
WHERE id = sqlc.arg(id) AND state = 'printing';

-- name: HoldPrintJobsFromBefore :execrows
-- A restore (Phase 20 Task 42b, EO-16, ADR-692): a job the backup holds as
-- not printed, waiting, being sent or failing, may have printed on the
-- server that died. It is held, given up on with the restore's reason and
-- marked as one that may have printed, for a person to print again, headed
-- REPEAT, or let go. One printed, given up on or let go is left as it is,
-- and so is a test page: printed twice it costs a slip of paper, and the
-- till offers no Retry of one.
UPDATE print_jobs
SET state = 'dead', last_error = sqlc.arg(reason), maybe_printed = 1, updated_at = sqlc.arg(now)
WHERE venue_id = sqlc.arg(venue_id) AND state IN ('queued', 'printing', 'failed') AND kind <> 'test';
