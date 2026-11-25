-- +goose Up
-- The buyers the till remembers (Phase 20 Task 36f1, ADR-633, 11;
-- ADR-642): the registration an invoice was issued to (a GSTIN, a VAT
-- number), with the name and the address it was last invoiced with, and
-- when. Written in the transaction that issues an invoice to a registered
-- buyer, never by a sheet that was only filled in, so a regular's fifteen
-- characters are typed once. Read by "Bill to", which offers the buyers
-- whose number or name starts with what is typed.
--
-- It is what the invoices already say, kept where it can be found, and
-- never a source: the invoice's own event is the record of who it was to.
-- A row can be deleted (a buyer forgotten) and the next invoice to that
-- number writes it again. One row to a number at a venue. No phone, no
-- email, no visits, no totals: this is not a customers list.
--
-- address is the address's lines, a JSON array of text, [] for none. A
-- venue's rows go with the venue: an index holds nothing back, where an
-- invoice does.
CREATE TABLE buyers (
    venue_id     INTEGER   NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    registration TEXT      NOT NULL,
    name         TEXT      NOT NULL,
    address      TEXT      NOT NULL DEFAULT '[]',
    invoiced_at  TIMESTAMP NOT NULL,

    PRIMARY KEY (venue_id, registration),
    CHECK (length(registration) > 0),
    CHECK (length(name) > 0),
    CHECK (json_valid(address) AND json_type(address) = 'array'),
    CHECK (invoiced_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

-- +goose Down
DROP TABLE buyers;
