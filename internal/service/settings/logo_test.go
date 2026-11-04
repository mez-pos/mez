package settings

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// encoded is a w by h picture as a PNG: a dark square in the middle of a
// transparent field, or all white when blank.
func encoded(t *testing.T, w, h int, blank bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case blank:
				img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
			case x >= w/4 && x < 3*w/4 && y >= h/4 && y < 3*h/4:
				img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestTheLogo: a PNG or a JPEG becomes the venue's 1-bit logo, scaled to
// the narrowest paper and read back with the receipt and in its preview,
// above the name; a file that is not a picture, one too large and a blank
// one are refused on "logo"; Clear takes it off (Phase 19 Task 16b1).
func TestTheLogo(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()

	got, err := s.SetLogo(ctx, 1, encoded(t, 800, 200, false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 384 || got.Height != 96 || len(got.PNG) == 0 {
		t.Errorf("a 800x200 picture made a %dx%d logo, want 384x96", got.Width, got.Height)
	}
	r, err := s.Receipt(ctx, 1)
	if err != nil || r.Logo == nil || r.Logo.Width != 384 {
		t.Fatalf("the receipt's logo = %+v, %v", r.Logo, err)
	}
	if img, err := png.Decode(bytes.NewReader(r.Logo.PNG)); err != nil || img.Bounds().Dx() != 384 {
		t.Errorf("the logo's PNG: %v", err)
	}

	preview, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: 80})
	if err != nil {
		t.Fatal(err)
	}
	first := preview.Lines[0]
	if first.Image == "" || first.ImageDots != preview.Dots || first.ImageRows != 96 || first.Text != "" {
		t.Errorf("the preview's first line = %+v, want the logo %d dots wide", first, preview.Dots)
	}

	// A JPEG is a picture too, with no transparency: a black square on
	// white, trimmed to the square.
	var jpg bytes.Buffer
	opaque := image.NewGray(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			opaque.SetGray(x, y, color.Gray{255})
			if x >= 10 && x < 30 && y >= 10 && y < 30 {
				opaque.SetGray(x, y, color.Gray{0})
			}
		}
	}
	if err := jpeg.Encode(&jpg, opaque, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SetLogo(ctx, 1, jpg.Bytes()); err != nil || got.Width != 20 || got.Height != 20 {
		t.Errorf("a JPEG: %dx%d, %v; want the 20x20 square", got.Width, got.Height, err)
	}

	for _, tt := range []struct {
		name string
		data []byte
	}{
		{"not a picture", []byte("GIF89a, or rather, not one at all")},
		{"too large a picture", encoded(t, 4001, 1, false)},
		{"nothing dark enough", encoded(t, 40, 40, true)},
	} {
		var invalid *Invalid
		if _, err := s.SetLogo(ctx, 1, tt.data); !errors.As(err, &invalid) || invalid.Field != "logo" || invalid.Message == "" {
			t.Errorf("%s: err = %v, want Invalid on logo", tt.name, err)
		}
	}
	if r, _ := s.Receipt(ctx, 1); r.Logo == nil || r.Logo.Width != 20 {
		t.Errorf("a refused upload changed the logo: %+v", r.Logo)
	}

	if err := s.ClearLogo(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Receipt(ctx, 1); r.Logo != nil {
		t.Errorf("the logo is still there: %+v", r.Logo)
	}
	if preview, _ := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: 58}); preview.Lines[0].Image != "" {
		t.Error("the preview still draws a logo")
	}
	if _, err := s.SetLogo(ctx, 99, encoded(t, 40, 40, false)); !errors.Is(err, ErrNoVenue) {
		t.Errorf("another venue: err = %v", err)
	}
}
