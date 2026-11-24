-- +goose Up
-- What has run out, on the menu (Phase 20 Task 32a, EC-8, ADR-618).
--
-- on_hand is the sum of an item's ledger, kept as each movement is
-- written: the trigger below adds every delta to it, and the ledger stays
-- the history and stays append-only. It amends ADR-111, which summed every
-- movement on each read: the menu is read on every ring, and after a year
-- that sum is a few hundred thousand rows. The UPDATE sets it from the
-- ledger once, for every item there is.
--
-- sold_out_at_zero is the owner's choice for an item: when none of it is
-- left, the dishes and choices whose recipes use it are sold out. Off for
-- every item until the owner turns it on.
--
-- menu_versions.stock counts the changes to what has run out: a movement
-- that takes an item to none left or brings it back, an edit to a stock
-- item or a recipe. The menu the tills sell from is at version + stock; the
-- menu as edited, which a price import checks between its preview and its
-- apply, stays at version alone.

ALTER TABLE stock_items ADD COLUMN on_hand INTEGER NOT NULL DEFAULT 0
    CHECK (typeof(on_hand) = 'integer');

ALTER TABLE stock_items ADD COLUMN sold_out_at_zero BOOLEAN NOT NULL DEFAULT 0
    CHECK (sold_out_at_zero IN (0, 1));

ALTER TABLE menu_versions ADD COLUMN stock INTEGER NOT NULL DEFAULT 0
    CHECK (typeof(stock) = 'integer' AND stock >= 0);

UPDATE stock_items
SET on_hand = (
    SELECT COALESCE(SUM(m.delta), 0)
    FROM stock_movements m
    WHERE m.venue_id = stock_items.venue_id AND m.stock_item_id = stock_items.id
);

-- +goose StatementBegin
CREATE TRIGGER stock_movements_on_hand AFTER INSERT ON stock_movements
BEGIN
    UPDATE stock_items SET on_hand = on_hand + NEW.delta
    WHERE venue_id = NEW.venue_id AND id = NEW.stock_item_id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER stock_movements_on_hand;
ALTER TABLE menu_versions DROP COLUMN stock;
ALTER TABLE stock_items DROP COLUMN sold_out_at_zero;
ALTER TABLE stock_items DROP COLUMN on_hand;
