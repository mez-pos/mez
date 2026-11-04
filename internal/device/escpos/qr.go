package escpos

// How big a QR prints (Phase 19 Task 15c). A printer chooses a QR's version
// from its data, so a long link (a payee's name in Devanagari is nine bytes
// a letter in a URL) makes a QR many modules wide, and at a fixed module
// size it would run past a 58mm roll's edge. The layouts size the module to
// the data and the paper instead, and print no QR where none would fit.

// qrBytesM is how many bytes a QR of each version, 1 to 40, holds in byte
// mode at level M, the level the layouts print at. A link's lowercase and
// "%" put it in byte mode, so this is the most a printer would need.
var qrBytesM = [...]int{
	14, 26, 42, 62, 84, 106, 122, 152, 180, 213,
	251, 287, 331, 362, 412, 450, 504, 560, 624, 666,
	711, 779, 857, 911, 997, 1059, 1125, 1190, 1264, 1370,
	1452, 1538, 1628, 1722, 1809, 1911, 1989, 2099, 2213, 2331,
}

// The quiet zone a reader needs round a QR, in modules each side, and the
// smallest module a phone's camera reads from a slip held in a hand.
const (
	qrQuietModules = 4
	minQRModule    = 3
)

// qrModules is how many modules across a QR of n bytes is at level M:
// seventeen and four a version. False past version 40.
func qrModules(n int) (int, bool) {
	for i, capacity := range qrBytesM {
		if n <= capacity {
			return 17 + 4*(i+1), true
		}
	}
	return 0, false
}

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
