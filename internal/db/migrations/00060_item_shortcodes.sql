-- +goose Up
-- An item's shortcode (Phase 19 Task 8): "fc" for Filter coffee, so a cashier
-- at a keyboard types "2 fc" in the till's search and rings up two. '' is
-- none, which is what every existing item has. It is kept lowercase, 1 to 8
-- of a-z and 0-9, and never only digits: in the search a run of digits is a
-- quantity, so "2 12" must not also name a dish.
--
-- One item per code at a venue, among items not retired. A retired item keeps
-- its code, so bringing it back brings the code back, but it does not hold the
-- code against a new dish meanwhile; the editor refuses to bring it back over
-- a code another item has since taken, as it refuses a save that would.

ALTER TABLE items ADD COLUMN shortcode TEXT NOT NULL DEFAULT ''
    CHECK (shortcode = '' OR (
        length(shortcode) <= 8
        AND shortcode NOT GLOB '*[^a-z0-9]*'
        AND shortcode GLOB '*[a-z]*'
    ));

CREATE UNIQUE INDEX items_shortcode ON items (venue_id, shortcode)
    WHERE shortcode <> '' AND active = 1;

-- +goose Down
DROP INDEX items_shortcode;
ALTER TABLE items DROP COLUMN shortcode;
