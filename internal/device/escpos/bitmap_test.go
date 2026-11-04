package escpos

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// picture is a w by h image, black where dark says.
func picture(w, h int, dark func(x, y int) bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{255, 255, 255, 255}
			if dark(x, y) {
				c = color.NRGBA{20, 20, 20, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// TestBitmapOf: an image becomes 1-bit by a threshold at half, its
// transparency read as the white of the paper, trimmed to what it draws,
// scaled down to fit and never up, its shape kept; a blank one is refused
// (Task 16b1).
func TestBitmapOf(t *testing.T) {
	// A white margin is trimmed: a 10x4 picture drawing a 3x2 block is a
	// 3x2 logo, not scaled.
	m, err := BitmapOf(picture(10, 4, func(x, y int) bool { return x >= 2 && x < 5 && y >= 1 && y < 3 }), MaxLogoWidth, MaxLogoHeight)
	if err != nil || m.Width != 3 || m.Height != 2 || m.RowBytes() != 1 || !m.Black(0, 0) || !m.Black(2, 1) {
		t.Fatalf("a small image with a margin = %+v, %v; want trimmed to 3x2", m, err)
	}

	// Twice as wide as the paper, edge to edge: scaled to 384 wide and half
	// as tall, its black left half, white middle and black right edge kept.
	m, err = BitmapOf(picture(768, 200, func(x, _ int) bool { return x < 384 || x >= 764 }), MaxLogoWidth, MaxLogoHeight)
	if err != nil || m.Width != 384 || m.Height != 100 {
		t.Fatalf("a wide image = %dx%d, %v; want 384x100", m.Width, m.Height, err)
	}
	if !m.Black(10, 50) || m.Black(300, 50) || !m.Black(383, 50) {
		t.Error("the scaled image lost its shape")
	}
	// Too tall: the height decides.
	if m, _ = BitmapOf(picture(100, 960, func(_, _ int) bool { return true }), MaxLogoWidth, MaxLogoHeight); m.Width != 20 || m.Height != 192 {
		t.Errorf("a tall image = %dx%d, want 20x192", m.Width, m.Height)
	}

	// Transparent is paper, not black.
	clear := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	clear.SetNRGBA(1, 1, color.NRGBA{0, 0, 0, 255})
	if m, err = BitmapOf(clear, MaxLogoWidth, MaxLogoHeight); err != nil || m.Width != 1 || m.Height != 1 || !m.Black(0, 0) {
		t.Errorf("a transparent image with one black dot = %+v, %v; want that dot alone", m, err)
	}
	if _, err := BitmapOf(picture(8, 8, func(_, _ int) bool { return false }), MaxLogoWidth, MaxLogoHeight); !errors.Is(err, ErrBlankLogo) {
		t.Errorf("a blank image: err = %v, want ErrBlankLogo", err)
	}
}

// TestBitmapCentredAndPNG: a bitmap sits in the middle of the line, and its
// PNG shows the same dots.
func TestBitmapCentredAndPNG(t *testing.T) {
	m, _ := BitmapOf(picture(3, 1, func(_, _ int) bool { return true }), MaxLogoWidth, MaxLogoHeight)
	c := m.Centred(16)
	if c.Width != 16 || c.RowBytes() != 2 || c.Check() != nil {
		t.Fatalf("centred = %+v", c)
	}
	for x := 0; x < 16; x++ {
		if c.Black(x, 0) != (x >= 6 && x < 9) {
			t.Errorf("centred dot %d black = %v", x, c.Black(x, 0))
		}
	}
	if same := m.Centred(2); same.Width != 3 {
		t.Errorf("a bitmap wider than the line was changed: %+v", same)
	}

	data, err := c.PNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for x := 0; x < 16; x++ {
		_, _, _, alpha := img.At(x, 0).RGBA()
		if dark := lightness(img.At(x, 0)) < 0.5; dark != c.Black(x, 0) || (alpha == 0) == c.Black(x, 0) {
			t.Errorf("the PNG's dot %d dark = %v, opaque = %v: black dots on a transparent ground", x, dark, alpha != 0)
		}
	}
}

// TestRasterReplays: GS v 0 carries the bitmap's rows, and Replay reads it
// back as a line of its own; a bitmap whose bits do not fit refuses the
// whole stream.
func TestRasterReplays(t *testing.T) {
	m, _ := BitmapOf(picture(12, 3, func(x, y int) bool { return x == 4*y }), MaxLogoWidth, MaxLogoHeight)
	data, err := New().Raster(m).Line("Corner Cafe").Bytes()
	if err != nil {
		t.Fatal(err)
	}
	page, err := Replay(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Lines) != 2 || page.Lines[0].Image == nil || page.Lines[1].Text != "Corner Cafe" {
		t.Fatalf("lines = %+v", page.Lines)
	}
	got := page.Lines[0].Image
	if got.Width != 16 || got.Height != 3 || !bytes.Equal(got.Bits, m.Bits) || page.Codes[0] != "raster:16x3" {
		t.Errorf("replayed %+v, codes %v", got, page.Codes)
	}
	if _, err := New().Raster(Bitmap{Width: 8, Height: 2, Bits: []byte{1}}).Bytes(); !errors.Is(err, ErrInvalid) {
		t.Errorf("a short bitmap: err = %v", err)
	}
}

// TestLogoHeadsTheReceipt: the logo prints first, as wide as the paper with
// the picture in its middle, above the venue's name, on a receipt and a
// credit note; with none, nothing (Task 16b1, ADR-468).
func TestLogoHeadsTheReceipt(t *testing.T) {
	m, _ := BitmapOf(picture(200, 60, func(x, y int) bool { return (x+y)%3 == 0 }), MaxLogoWidth, MaxLogoHeight)
	r := receipt()
	r.Logo = &m
	c := creditNote()
	c.Logo = &m
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for name, lay := range map[string]func(Paper) ([]byte, error){"receipt": r.Layout, "credit note": c.Layout} {
			page, err := Replay(must(lay(paper)))
			if err != nil {
				t.Fatal(err)
			}
			img := page.Lines[0].Image
			if img == nil || img.Width != paper.Dots || img.Height != 60 {
				t.Fatalf("%s at %d dots: the first line is %+v", name, paper.Dots, page.Lines[0])
			}
			left := (paper.Dots - 200) / 2
			if !img.Black(left, 0) || img.Black(left-1, 0) {
				t.Errorf("%s at %d dots: the logo is not centred", name, paper.Dots)
			}
			name0 := ""
			for _, l := range page.Lines[1:] {
				if l.Text != "" {
					name0 = l.Text
					break
				}
			}
			if s := r.Prices.Seller; name0 != s.Name && name0 != s.LegalName {
				t.Errorf("%s: the first words under the logo are %q", name, name0)
			}
		}
	}
	plain := receipt()
	page, err := Replay(must(plain.Layout(Paper80)))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range page.Lines {
		if l.Image != nil {
			t.Error("a receipt with no logo prints one")
		}
	}
}
