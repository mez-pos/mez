package tax

import "strings"

// The codes a venue's tax profile is stored under (venues.tax_profile), and
// what each is. They are the settings' words and the order's (ADR-374): an
// order opened under one carries the code, and is projected under that
// profile for the rest of its life.
const (
	CodeNone  = "none"
	CodeGST   = "gst_in"
	CodeVAT   = "vat_uk"
	CodeSales = "sales_tax_us"
	// CodeGSTComposition is a venue under the GST composition scheme
	// (ADR-401): registered for GST, it charges no tax and issues a bill of
	// supply that says why.
	CodeGSTComposition = "gst_in_composition"
)

// CompositionDeclaration is what CGST Rule 5(1)(g) has a composition
// taxable person print at the top of every bill of supply (ADR-401).
const CompositionDeclaration = "Composition taxable person, not eligible to collect tax on supplies"

// ProfileByCode is the regime for a stored profile code: nil and true for
// a code that charges no tax (none, and the composition scheme), false for
// a code this build does not know.
func ProfileByCode(code string) (TaxProfile, bool) {
	switch code {
	case CodeNone, CodeGSTComposition:
		return nil, true
	case CodeGST:
		return GST{}, true
	case CodeVAT:
		return VAT{}, true
	case CodeSales:
		return USSalesTax{}, true
	}
	return nil, false
}

// RatesByPlace reports whether a profile charges the rates of where the sale
// is, not a tax class's own (US sales tax, which ignores a line's rate): a
// class there says only whether a dish is taxed, so a screen shows "at the
// venue's rates" for it, never its unused rate (ADR-602).
func RatesByPlace(code string) bool { return code == CodeSales }

// UnderGST reports whether a profile's documents are held to GST's rules:
// they show a GSTIN, called that, and their numbers are 16 characters at
// most. Regular GST and the composition scheme both are.
func UnderGST(code string) bool { return code == CodeGST || code == CodeGSTComposition }

// ValidGSTIN reports whether s has a GSTIN's shape: 15 capital letters and
// digits, the first two the state's digits. It does not read the check
// digit: a stored number is read with it on every sale, and one the owner
// kept past the check (GSTINAgrees, ADR-603) must not stop the venue
// selling.
func ValidGSTIN(s string) bool { return validGSTIN(s) }

// GSTINStateKnown reports whether a GSTIN begins with a code the tax engine
// takes as a State's, 01 to 38 or 97 (RS-9, ADR-722): a venue's whose does
// not can price no sale. Held where a venue's number is typed, setup and the
// tax card, whether or not its check digit was kept past (ADR-603): no
// certificate prints a State that is none. Not on the sale path, which
// reads the number stored by shape alone.
func GSTINStateKnown(s string) bool { return len(s) >= 2 && validStateCode(s[:2]) }

// gstinAlphabet is the 36 characters a GSTIN is written in, in the order
// its check digit counts them.
const gstinAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// gstinLength is how long a GSTIN is.
const gstinLength = 15

// GSTINCheckChar is the character that ends a GSTIN whose first fourteen are
// first14: GST's mod-36 check. Each character's place in gstinAlphabet is
// multiplied by 1 or 2 by turns, from the left; each product is summed as
// its quotient and remainder by 36; the check is what brings the sum to a
// multiple of 36. False when first14 is not fourteen of those characters.
func GSTINCheckChar(first14 string) (byte, bool) {
	if len(first14) != gstinLength-1 {
		return 0, false
	}
	sum := 0
	for i := 0; i < len(first14); i++ {
		v := strings.IndexByte(gstinAlphabet, first14[i])
		if v < 0 {
			return 0, false
		}
		p := v * (1 + i%2)
		sum += p/36 + p%36
	}
	return gstinAlphabet[(36-sum%36)%36], true
}

// GSTINAgrees reports whether s has a GSTIN's shape and its last character
// is the check of the fourteen before it (ES-2, ADR-603). One that does not
// is almost always a typo, which would print on every invoice; the owner
// may still keep it, the check being refused by a box they tick.
func GSTINAgrees(s string) bool {
	if !validGSTIN(s) {
		return false
	}
	c, ok := GSTINCheckChar(s[:gstinLength-1])
	return ok && c == s[gstinLength-1]
}
