package escpos

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
)

// The venue's logo on paper (Phase 19 Task 16b1, ADR-468): a 1-bit image
// printed as a raster above the venue's name, revisiting ADR-079's ASCII
// only for the one picture a venue is known by.

// MaxLogoWidth and MaxLogoHeight are the largest a logo is kept: as wide as
// the narrowest paper prints (58mm, 384 dots), so one logo fits every
// printer, and 192 rows, 24mm, so it heads a receipt without eating it.
const (
	MaxLogoWidth  = 384
	MaxLogoHeight = 192
)

// ErrBlankLogo means an image has nothing dark enough to print: thresholded
// to black and white, every dot is white.
var ErrBlankLogo = errors.New("escpos: the image has nothing dark enough to print")

// Bitmap is a 1-bit image as GS v 0 prints it: Width dots across, Height
// rows, each row RowBytes long, the most significant bit leftmost, a set
// bit black.
type Bitmap struct {
	Width, Height int
	Bits          []byte
}

// RowBytes is how many bytes one row takes.
func (m Bitmap) RowBytes() int { return (m.Width + 7) / 8 }

// Check reports whether the bitmap's bits fit its size.
func (m Bitmap) Check() error {
	if m.Width < 1 || m.Height < 1 || m.Width > 65535 || m.Height > 65535 {
		return fmt.Errorf("%w: a %dx%d bitmap", ErrInvalid, m.Width, m.Height)
	}
	if len(m.Bits) != m.RowBytes()*m.Height {
		return fmt.Errorf("%w: a %dx%d bitmap of %d bytes", ErrInvalid, m.Width, m.Height, len(m.Bits))
	}
	return nil
}

// Black reports whether the dot at x, y is black.
func (m Bitmap) Black(x, y int) bool {
	return m.Bits[y*m.RowBytes()+x/8]&(0x80>>(x%8)) != 0
}

func (m Bitmap) set(x, y int) { m.Bits[y*m.RowBytes()+x/8] |= 0x80 >> (x % 8) }

// BitmapOf makes a logo from an image: its transparency over white paper,
// trimmed to what it draws (a margin of white is paper wasted at the head
// of every receipt), scaled down by the average of the dots it covers to
// fit maxW by maxH and keep its shape (never scaled up), and a dot black
// where it is darker than half. ErrBlankLogo where nothing is.
func BitmapOf(img image.Image, maxW, maxH int) (Bitmap, error) {
	if b := img.Bounds(); b.Dx() < 1 || b.Dy() < 1 || maxW < 1 || maxH < 1 {
		return Bitmap{}, fmt.Errorf("%w: a %dx%d image", ErrInvalid, b.Dx(), b.Dy())
	}
	b, ok := inked(img)
	if !ok {
		return Bitmap{}, ErrBlankLogo
	}
	w, h := b.Dx(), b.Dy()
	scale := math.Min(1, math.Min(float64(maxW)/float64(w), float64(maxH)/float64(h)))
	tw := min(maxW, max(1, int(math.Round(float64(w)*scale))))
	th := min(maxH, max(1, int(math.Round(float64(h)*scale))))
	sum := make([]float64, tw*th)
	count := make([]int, tw*th)
	for y := 0; y < h; y++ {
		ty := y * th / h
		for x := 0; x < w; x++ {
			cell := ty*tw + x*tw/w
			sum[cell] += lightness(img.At(b.Min.X+x, b.Min.Y+y))
			count[cell]++
		}
	}
	out := Bitmap{Width: tw, Height: th, Bits: make([]byte, ((tw+7)/8)*th)}
	drawn := false
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			if cell := y*tw + x; sum[cell]/float64(count[cell]) < 0.5 {
				out.set(x, y)
				drawn = true
			}
		}
	}
	if !drawn {
		return Bitmap{}, ErrBlankLogo
	}
	return out, nil
}

// inked is the smallest rectangle holding every dot of img darker than
// half, and false where there is none.
func inked(img image.Image) (image.Rectangle, bool) {
	b := img.Bounds()
	out, any := image.Rectangle{}, false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if lightness(img.At(x, y)) >= 0.5 {
				continue
			}
			dot := image.Rect(x, y, x+1, y+1)
			if !any {
				out, any = dot, true
				continue
			}
			out = out.Union(dot)
		}
	}
	return out, any
}

// lightness is a colour laid over white paper, 0 black to 1 white, by the
// eye's weights for red, green and blue.
func lightness(c color.Color) float64 {
	r, g, bl, a := c.RGBA() // alpha-premultiplied, 0 to 0xffff
	paper := 0xffff - a
	return (0.299*float64(r+paper) + 0.587*float64(g+paper) + 0.114*float64(bl+paper)) / 0xffff
}

// Centred is the bitmap in the middle of a line dots wide, white either
// side: a raster prints from the left edge, and padding it is surer than a
// printer honouring centring for an image. A bitmap wider than the line is
// returned as it is.
func (m Bitmap) Centred(dots int) Bitmap {
	if dots <= m.Width {
		return m
	}
	out := Bitmap{Width: dots, Height: m.Height}
	out.Bits = make([]byte, out.RowBytes()*m.Height)
	left := (dots - m.Width) / 2
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			if m.Black(x, y) {
				out.set(left+x, y)
			}
		}
	}
	return out
}

// PNG is the bitmap as a PNG for a screen to show it as it prints: its
// black dots on a transparent ground, so the screen can lay them on its
// own paper, or paint them in its own ink (Phase 19 Task 16b2).
func (m Bitmap) PNG() ([]byte, error) {
	if err := m.Check(); err != nil {
		return nil, err
	}
	img := image.NewPaletted(image.Rect(0, 0, m.Width, m.Height), color.Palette{color.Transparent, color.Black})
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			if m.Black(x, y) {
				img.SetColorIndex(x, y, 1)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("escpos: encoding the bitmap: %w", err)
	}
	return buf.Bytes(), nil
}

// Raster prints a bitmap as it is (GS v 0, normal density), from the left
// edge: Centred places it on the line first.
func (b *Builder) Raster(m Bitmap) *Builder {
	if err := m.Check(); err != nil {
		return b.fail("raster: %v", err)
	}
	row := m.RowBytes()
	b.raw(gs, 'v', '0', 0, byte(row), byte(row>>8), byte(m.Height), byte(m.Height>>8))
	return b.raw(m.Bits...)
}
