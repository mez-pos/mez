package escpos

import (
	"fmt"
	"strings"
	"time"
)

// TestDrawer is what a test page does with the cash drawer, and says of it,
// by who asked for the page (ES-3).
type TestDrawer int

const (
	// DrawerLeftShut is a test page from the back office or the setup
	// wizard: it leaves the drawer shut and says when it opens. An owner in
	// a browser was told to "add -drawer", a flag they have no way to pass.
	DrawerLeftShut TestDrawer = iota
	// DrawerOnFlag is `mez --test-print` without -drawer: the flag is the
	// way to open it, and the person has a terminal to type it in.
	DrawerOnFlag
	// DrawerKicked is `mez --test-print -drawer`: the page opens it.
	DrawerKicked
)

// testBarcode is the sample barcode: a first invoice's number as a new
// venue's numbering writes it (series INV, "{prefix}/{fy:short}/{seq:06d}"),
// which is what a receipt prints at its foot. It was "NF/...", the prefix of
// the product mez was before (ES-3).
const testBarcode = "INV/26-27/000001"

// TestPage is what `mez --test-print` prints: everything a receipt
// uses, so an owner can see before service that their printer does all of
// it. A line that comes out wrong names the command that failed.
func TestPage(p Paper, at time.Time, version string, drawer TestDrawer) ([]byte, error) {
	w := p.Columns
	b := New().Align(Center).Bold(true).Size(2, 2).Line("MEZ").Size(1, 1).Line("Printer test").Bold(false)
	b.Line(at.Format("02/01/2006 15:04:05"))
	if version != "" {
		b.Line("mez " + version)
	}
	b.Align(Left).Line(rule('=', w))

	para(b, fmt.Sprintf("Paper: %d columns. The ruler below should fill one line exactly:", w), w)
	b.Line(ruler(w))
	// An 80mm printer prints 48 or 42 (Phase 19 Task 15b2): the ruler says
	// which, and this says where to choose it.
	switch w {
	case Paper80.Columns:
		para(b, "If it runs onto a second line, this printer prints 42: choose 80mm at 42 characters on the Printers page.", w)
	case Paper80x42.Columns:
		para(b, "If it stops short of the edge, this printer prints 48: choose 80mm at 48 characters on the Printers page.", w)
	}

	b.Line(rule('-', w))
	para(b, "Small type (Font B), for a dish's choices: one line exactly:", w)
	b.Font(FontB).Line(ruler(p.FontBColumns)).Font(FontA)

	b.Line(rule('-', w)).Line("Alignment")
	b.Align(Left).Line("left")
	b.Align(Center).Line("centre")
	b.Align(Right).Line("right")
	b.Align(Left)

	b.Line(rule('-', w)).Line("Emphasis")
	b.Bold(true).Line("bold").Bold(false)
	b.Underline(true).Line("underline").Underline(false)

	b.Line(rule('-', w)).Line("Sizes")
	b.Size(1, 2).Line("double height").Size(2, 1).Line("double width")
	b.Size(2, 2).Line("double both").Size(1, 1)

	b.Line(rule('-', w)).Line("Columns")
	for _, s := range columns("2 x Filter coffee with oat milk and extra hot", "1,20,000.00", w) {
		b.Line(s)
	}

	b.Line(rule('-', w))
	para(b, "Barcode (Code 128): should scan as "+testBarcode, w)
	b.Align(Center).Barcode(testBarcode, 60).Align(Left)

	b.Line(rule('-', w))
	para(b, "QR code: should read the words "+testQR, w)
	b.Align(Center).QR(testQR, 6, QRMedium).Feed(1).Align(Left)

	b.Line(rule('-', w))
	switch drawer {
	case DrawerKicked:
		para(b, "Cash drawer: kicked. It should be open.", w)
		b.KickDrawer(DrawerPin2, 2)
	case DrawerOnFlag:
		para(b, "Cash drawer: not kicked (add -drawer).", w)
	default:
		para(b, "Cash drawer: a test page leaves it shut. It opens when a sale is paid in cash.", w)
	}
	para(b, "Cut: this slip should be cut below.", w)
	b.Feed(3)
	return b.Cut(true).Bytes()
}

// para writes text wrapped to the paper.
func para(b *Builder, text string, w int) {
	for _, l := range wrap(text, w) {
		b.Line(l)
	}
}

// ruler is w characters with a digit every ten, so a wrong column count is
// read off the paper: "1234567890" repeated, cut to the width.
func ruler(w int) string {
	return strings.Repeat("1234567890", w/10+1)[:w]
}

// testQR is plain words, not a link: a phone shows them, and there is no
// address to go stale.
const testQR = "mez printer test OK"
