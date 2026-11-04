package printing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
)

// LogoOf is the venue's logo as its paper prints it (Phase 19 Task 16b1,
// ADR-468), above its name on a receipt, a bill and a credit note: nil
// where it has none. It is the venue's now, not the invoice's then, as a
// duplicate's foot is (ADR-461): a logo is how the venue looks, not what
// was billed. The settings preview reads it the same way.
func LogoOf(ctx context.Context, q *gen.Queries, venueID int64) (*escpos.Bitmap, error) {
	row, err := q.VenueLogo(ctx, venueID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("printing: the logo of venue %d: %w", venueID, err)
	}
	m := escpos.Bitmap{Width: int(row.Width), Height: int(row.Height), Bits: row.Bits}
	if err := m.Check(); err != nil {
		return nil, fmt.Errorf("printing: the logo of venue %d: %w", venueID, err)
	}
	return &m, nil
}
