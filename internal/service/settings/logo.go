package settings

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // a logo may be uploaded as a JPEG
	_ "image/png"  // or as a PNG

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/service/printing"
)

// The venue's logo on paper (Phase 19 Task 16b1, ADR-468): made from an
// upload, kept 1-bit as the printer takes it, printed above the venue's
// name on every receipt, bill and credit note.

// MaxLogoBytes is the largest file a logo is made from.
const MaxLogoBytes = 2 << 20

// maxLogoSide is the widest or tallest picture a logo is made from. Its
// size is read before it is decoded, so a small file cannot unpack into an
// image that takes the server's memory.
const maxLogoSide = 4000

// Logo is the venue's logo as it prints: Width by Height dots, and a black
// and white PNG of it for a screen to show.
type Logo struct {
	Width, Height int
	PNG           []byte
}

// SetLogo makes the venue's logo from a PNG or a JPEG and keeps it: its
// transparency over white, scaled down to fit the narrowest paper, 1-bit
// (escpos.BitmapOf). A file it cannot read, a picture too large, or one
// with nothing dark enough to print is refused as Invalid on "logo".
func (s *Service) SetLogo(ctx context.Context, venueID int64, data []byte) (Logo, error) {
	if _, _, err := rawVenue(ctx, s.db.Queries(), venueID); err != nil {
		return Logo{}, err
	}
	m, err := logoFrom(data)
	if err != nil {
		return Logo{}, err
	}
	err = s.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetVenueLogo(ctx, gen.SetVenueLogoParams{
			VenueID: venueID, Width: int64(m.Width), Height: int64(m.Height), Bits: m.Bits, UpdatedAt: s.clock.Now().UTC(),
		})
	})
	if err != nil {
		return Logo{}, fmt.Errorf("keeping the logo of venue %d: %w", venueID, err)
	}
	return logoOf(m)
}

// ClearLogo takes the venue's logo off its paper. With none, nothing changes.
func (s *Service) ClearLogo(ctx context.Context, venueID int64) error {
	if _, _, err := rawVenue(ctx, s.db.Queries(), venueID); err != nil {
		return err
	}
	if err := s.db.WriteTx(ctx, func(q *gen.Queries) error { return q.ClearVenueLogo(ctx, venueID) }); err != nil {
		return fmt.Errorf("clearing the logo of venue %d: %w", venueID, err)
	}
	return nil
}

// ReceiptLogo is the venue's logo as it prints, nil where it has none.
func (s *Service) ReceiptLogo(ctx context.Context, venueID int64) (*Logo, error) {
	m, err := printing.LogoOf(ctx, s.db.Queries(), venueID)
	if err != nil || m == nil {
		return nil, err
	}
	out, err := logoOf(*m)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// logoFrom reads an upload into a logo, or says what is wrong with it.
func logoFrom(data []byte) (escpos.Bitmap, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return escpos.Bitmap{}, &Invalid{Field: "logo", Message: "That file is not a PNG or a JPEG picture."}
	}
	if cfg.Width > maxLogoSide || cfg.Height > maxLogoSide {
		return escpos.Bitmap{}, &Invalid{Field: "logo", Message: fmt.Sprintf(
			"That picture is %d by %d. Make it no more than %d on a side and try again.", cfg.Width, cfg.Height, maxLogoSide)}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return escpos.Bitmap{}, &Invalid{Field: "logo", Message: "That picture could not be read. Save it again as a PNG and try again."}
	}
	m, err := escpos.BitmapOf(img, escpos.MaxLogoWidth, escpos.MaxLogoHeight)
	if errors.Is(err, escpos.ErrBlankLogo) {
		return escpos.Bitmap{}, &Invalid{Field: "logo", Message: "That picture has nothing dark enough to print. A logo prints black on white paper."}
	}
	return m, err
}

func logoOf(m escpos.Bitmap) (Logo, error) {
	data, err := m.PNG()
	if err != nil {
		return Logo{}, err
	}
	return Logo{Width: m.Width, Height: m.Height, PNG: data}, nil
}
