-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version the credit note that takes a bill rounded in cash to nothing
-- books the round-off back and gives back all the guest paid (Phase 20
-- Task 2b, ADR-695), its `credit_note.issued` carrying `round_off`. An
-- older mez does not know the field. It would read such a bill as owing
-- the guest its round-off, or the guest owing it, though everything paid
-- is back; its Z-report would put the round-off in Other; and its Tally
-- file would balance the note's voucher against "Customer credit". It
-- refuses this database rather than do any of them. Nothing is stored
-- outside the events, so no table changes.
SELECT 1;

-- +goose Down
SELECT 1;
