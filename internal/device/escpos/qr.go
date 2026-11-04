package escpos

import "github.com/mez-pos/mez/internal/domain/qr"

// How big a QR prints (Phase 19 Task 15c). A printer chooses a QR's version
// from its data, so a long link (a payee's name in Devanagari is nine bytes
// a letter in a URL) makes a QR many modules wide, and at a fixed module
// size it would run past a 58mm roll's edge. The layouts size the module to
// the data and the paper instead, and print no QR where none would fit.
// How many modules a side a QR of so many bytes is, the domain's encoder
// says (qr.SizeFor): the level M a printer chooses, from one table.

// The quiet zone a reader needs round a QR, in modules each side, and the
// smallest module a phone's camera reads from a slip held in a hand.
const (
	qrQuietModules = 4
	minQRModule    = 3
)

// qrModules is how many modules across a QR of n bytes is at level M. False
// past version 40.
func qrModules(n int) (int, bool) { return qr.SizeFor(n) }

// qrModule is the module size, in dots, for data as a QR on p: the paper's
// own (six dots on 80mm, about 31mm for a pay link; five on 58mm) where the
// code and its quiet zone fit, smaller, down to three, where they do not,
// and false where not even that fits, so a layout prints no QR rather than
// one past the paper's edge.
func qrModule(p Paper, data string) (int, bool) {
	modules, ok := qrModules(len(data))
	if !ok {
		return 0, false
	}
	start := 6
	if p.Dots < Paper80x42.Dots {
		start = 5
	}
	for m := start; m >= minQRModule; m-- {
		if (modules+2*qrQuietModules)*m <= p.Dots {
			return m, true
		}
	}
	return 0, false
}
