// What the print queue sheet says about each job (ADR-081). The jobs and
// their states are the server's; this only words them and says which of
// a person's actions apply.

import type { PrintJobResponse } from "../../../shared/api-types";

/**
 * Jobs that need a person: a receipt, a ticket or a Z-report failing or
 * given up on. A test page is the back office's and the setup wizard's, which
 * show its outcome where it was asked for; on the till it would light "Not
 * printed" for a page nobody needs (SET-14, ADR-508). A job let go asks for
 * nothing.
 */
export function trouble(jobs: readonly PrintJobResponse[]): number {
  return jobs.filter((j) => j.kind !== "test" && (j.state === "failed" || j.state === "dead")).length;
}

/**
 * Retry for a job that has not printed and is not being tried now, or was
 * let go; Cancel for one that has not printed and is not at the printer,
 * which for one given up on is how a person clears it (ADR-508). A test page
 * is never retried from the till: it is tried again on the Printers screen
 * or in the setup wizard, and one whose printer was retired would be refused.
 */
export function actionsFor(job: PrintJobResponse): { retry: boolean; cancel: boolean } {
  return {
    retry: job.kind !== "test" && (job.state === "failed" || job.state === "dead" || job.state === "cancelled"),
    cancel: job.state === "queued" || job.state === "failed" || job.state === "dead",
  };
}

/** The line under a job's label: where it is going, and what went wrong. */
export function detailOf(job: PrintJobResponse, now: Date): string {
  const printer = job.printer || "no printer";
  switch (job.state) {
    case "queued":
      return `Waiting for ${printer}.`;
    case "printing":
      return `Sending to ${printer}.`;
    case "done":
      return `Printed on ${printer}.`;
    case "failed":
      return `${printer}: ${job.last_error ?? "it failed"}. Try ${job.attempts} of ${job.max_attempts}; ${nextTry(job, now)}`;
    case "dead":
      if (job.held_by_restore) return heldWords;
      if (noPrinter(job)) return noPrinterWords;
      if (retired(job)) return `${sentence(job.last_error ?? "")} Retry prints it on the printer set up for it now.`;
      return job.last_error ? sentence(job.last_error) : "Gave up. Retry when the printer is ready.";
    case "cancelled":
      return job.last_error ? sentence(job.last_error) : "Cancelled.";
  }
}

/** The server's words for a job whose printer was retired (printq.RetiredReason): a retry takes the one set up now. */
function retired(job: PrintJobResponse): boolean {
  return /has been retired$/.test(job.last_error ?? "");
}

/** The server's words for a job with nowhere to go (printq.NoPrinter), which are for its log, not a cashier. */
function noPrinter(job: PrintJobResponse): boolean {
  return !job.printer && (job.last_error ?? "").startsWith("no printer is set up");
}

/**
 * A job held when the venue was restored from its backup (EO-16, ADR-692):
 * the server that died may have printed it, and a ticket printed twice is a
 * dish cooked twice. Whoever is at the till decides.
 */
const heldWords = "Held after the venue was restored: it may already have printed. Retry prints it again, headed REPEAT; Cancel lets it go.";

/** What a cashier is told of it: who sets a printer up, and where (TILL-19, ADR-394). */
const noPrinterWords = "There is no printer for this. A manager adds one in the back office, under Printers; then Retry.";

/** What became of the receipt the payment printed, for the paid step, or null while the queue has not shown it (TILL-19). */
export interface ReceiptState {
  readonly text: string;
  /** It did not print, and will not by itself. */
  readonly failed: boolean;
}

/**
 * The paid step's line about its receipt, from the print queue: printed,
 * printing, trying again, or not printed and why. It said the receipt "went
 * to the print queue" even when it could not print (TILL-19, ADR-394).
 */
export function receiptState(jobs: readonly PrintJobResponse[], invoiceNo: string): ReceiptState | null {
  const job = newestReceipt(jobs, invoiceNo);
  if (!job) return null;
  const printer = job.printer || "the printer";
  // A bill paid again prints a copy for its new payment (Phase 20 Task 65a): said as that payment's.
  const what = job.label === paidAgainLabel(invoiceNo) ? "The receipt for this payment" : "The receipt";
  switch (job.state) {
    case "done":
      return { text: `${what} printed on ${printer}.`, failed: false };
    case "queued":
    case "printing":
      return { text: `${what} is printing on ${printer}.`, failed: false };
    case "failed":
      return { text: `${what} has not printed yet: ${printer} did not answer. It tries again by itself.`, failed: false };
    case "dead":
      return noPrinter(job)
        ? { text: "No receipt printed: this venue has no receipt printer. A manager adds one in the back office.", failed: true }
        : { text: `${what} did not print. Retry it from the print queue.`, failed: true };
    case "cancelled":
      return { text: `${what} was cancelled on the print queue. Retry it there to print it.`, failed: false };
  }
}

/** The queue's label for the copy a bill paid again prints (printing.PaidAgainLabel). */
function paidAgainLabel(invoiceNo: string): string {
  return `Receipt ${invoiceNo}, paid again`;
}

/**
 * The newest of an invoice's receipts, by the queue's id, whatever order the
 * jobs are listed in (the server's is newest first): the copy a bill paid
 * again printed, not the receipt of the payment voided before it, which the
 * paid step named "printed" (RT-18).
 */
function newestReceipt(jobs: readonly PrintJobResponse[], invoiceNo: string): PrintJobResponse | undefined {
  const labels = [`Receipt ${invoiceNo}`, paidAgainLabel(invoiceNo)];
  let newest: PrintJobResponse | undefined;
  for (const j of jobs) {
    if (j.kind === "receipt" && labels.includes(j.label) && (!newest || j.id > newest.id)) newest = j;
  }
  return newest;
}

/**
 * What a till says of a credit note or a Z-report it has just issued, which
 * print on the receipt printer: that it is printing, or that there is no
 * printer to print it on. It said "It is printing" with none (TBS-28,
 * ADR-508). Unknown while the queue has not been read: said as printing, as
 * before.
 */
export function printingWords(receiptPrinter: boolean | undefined): string {
  return receiptPrinter === false ? "There is no receipt printer to print it on." : "It is printing.";
}

function nextTry(job: PrintJobResponse, now: Date): string {
  if (!job.next_attempt_at) return "trying again soon.";
  const seconds = Math.max(0, Math.ceil((Date.parse(job.next_attempt_at) - now.getTime()) / 1000));
  if (seconds === 0) return "trying again now.";
  if (seconds < 60) return `next try in ${seconds}s.`;
  return `next try in ${Math.ceil(seconds / 60)}m.`;
}

function sentence(s: string): string {
  const t = s.trim();
  const cap = t.charAt(0).toUpperCase() + t.slice(1);
  return /[.!?]$/.test(cap) ? cap : `${cap}.`;
}
