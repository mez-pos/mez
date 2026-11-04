-- +goose Up
-- How many characters a printer's line holds (Phase 19 Task 15b2, ADR-458):
-- 48 or 42 on 80mm paper, as the printer prints 576 dots across or, as many
-- 80mm printers do by default, 512; 32 on 58mm. A receipt, a kitchen
-- ticket, a Z-report and the test page are laid out at it. Every printer
-- from before keeps the width it printed at: 48 on 80mm, 32 on 58mm.
--
-- Which widths go with which paper is the printers service's to check
-- (escpos.PaperOf): a CHECK naming paper_mm here would be tested against
-- every 58mm printer before the UPDATE below could give it its 32.
ALTER TABLE printers ADD COLUMN line_columns INTEGER NOT NULL DEFAULT 48
    CHECK (line_columns IN (48, 42, 32));

UPDATE printers SET line_columns = 32 WHERE paper_mm = 58;

-- +goose Down
ALTER TABLE printers DROP COLUMN line_columns;
