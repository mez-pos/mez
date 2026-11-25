-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version an order may name who its bill is to (Phase 20 Task 36b2,
-- ADR-633 to ADR-635). Two new events, `buyer.set` and `buyer.cleared`,
-- put a buyer on an order and take them off; the prices of `bill.printed`
-- and `invoice.issued`, and a `credit_note.issued`, carry the buyer the
-- document was issued to. An older mez does not know the two events and
-- cannot open an order that has one, and would reprint an invoice to a
-- registered buyer without the buyer's name and GSTIN a tax invoice
-- carries (CGST Rule 46 (d)), so it refuses this database rather than do
-- either. Nothing is stored outside the events, so no table changes.
SELECT 1;

-- +goose Down
SELECT 1;
