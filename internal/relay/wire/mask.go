package wire

import "strings"

// What a credential is written as in a log: a guest's code, and an
// invoice's e-bill link.
const (
	masked     = "[code]"
	maskedLink = "[link]"
)

// MaskCodes is a guest's path as a log may carry it. The segment after t,
// c or p is a table's, a counter's or a pickup code, and a code is the
// guest's only credential (ADR-205); the segment after r is an invoice's
// e-bill link, which opens the receipt by itself (ADR-460). Whoever reads
// the log must come away holding neither (ADR-463). It reads the path by
// its shape alone, so it is the same rule for a venue at its own hostname
// (/order/api/t/<code>/...) and for one under a prefix
// (/v/<venue>/t/<code>/...), for the app's page as for its API, and for a
// mistyped path with a real code in it. Under the prefix, the segment
// after v is the venue's name and never a marker, though a venue may be
// called t or r. A path with no such segment comes back unchanged.
func MaskCodes(path string) string {
	segs := strings.Split(path, "/")
	start := 0
	if len(segs) > 2 && segs[0] == "" && segs[1] == "v" {
		start = 3
	}
	changed := false
	for i := start; i+1 < len(segs); i++ {
		if segs[i+1] == "" {
			continue
		}
		switch segs[i] {
		case "t", "c", "p":
			segs[i+1] = masked
		case "r":
			segs[i+1] = maskedLink
		default:
			continue
		}
		changed = true
		i++ // what was masked is never read as a marker
	}
	if !changed {
		return path
	}
	return strings.Join(segs, "/")
}
