package tax

import (
	"errors"
	"fmt"
	"strings"
)

// A buyer's tax registration on a bill (ADR-633, 3). What one is called and
// whether one agrees is said here, by the code of the profile the bill is
// made under, so no order and no screen tells a GSTIN from a VAT number.

var (
	// ErrBuyerRegistration means a buyer's registration is not one the
	// profile takes: a GSTIN whose check digit does not agree, a VAT number
	// that is not letters and digits.
	ErrBuyerRegistration = errors.New("the buyer's registration is not a valid one")

	// ErrNoBuyerRegistration means a registration was given under a profile
	// that has none for a buyer: there a buyer is a name and an address.
	ErrNoBuyerRegistration = errors.New("a buyer has no tax registration under this tax profile")

	// ErrBuyerIsSeller means the buyer's registration is the venue's own: a
	// venue does not bill itself.
	ErrBuyerIsSeller = errors.New("the buyer's registration is the venue's own")
)

// MaxBuyerRegistrationChars is the longest registration any profile takes
// of a buyer: a GSTIN's fifteen, which is also the longest VAT number with
// its country's letters.
const MaxBuyerRegistrationChars = gstinLength

// A VAT number is not checked against a country's rule, only for its
// length: the shortest a country writes, and the longest with its prefix.
const (
	minVATNumberChars = 4
	maxVATNumberChars = MaxBuyerRegistrationChars
)

// BuyerRegistrationLabel is what a buyer's registration is called on a
// document and a screen under a profile code: "GSTIN" under GST and its
// composition scheme, "VAT No." under VAT, and empty where a buyer has
// none (US sales tax, no tax, a code this build does not know).
func BuyerRegistrationLabel(code string) string {
	switch {
	case UnderGST(code):
		return "GSTIN"
	case code == CodeVAT:
		return "VAT No."
	}
	return ""
}

// SellerRegistrationLabel is what a venue's own tax number is called under
// its profile code, as its bills print it: the buyer's word, or "Reg."
// where the profile has none.
func SellerRegistrationLabel(code string) string {
	if l := BuyerRegistrationLabel(code); l != "" {
		return l
	}
	return "Reg."
}

// CleanBuyerRegistration is a registration as it is kept: a to z made
// capitals, the spaces people group it by taken out. Only a to z: a letter
// of another alphabet is left as typed for the check to refuse, where
// Unicode's own capitals would turn a dotless i into an I nobody keyed. It
// checks nothing.
func CleanBuyerRegistration(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 'a' + 'A'
		}
		return r
	}, strings.Join(strings.Fields(s), ""))
}

// CheckBuyerRegistration holds a buyer's registration, already clean, to the
// profile the bill is made under. None is always fine: a buyer may be named
// with no registration. sellers is the venue's own registration, as the
// venue keeps it, which a buyer's may not be.
//
// A GSTIN must agree with its check digit and start with a State's code,
// and there is no way past: the owner may keep their own number past the
// check (ADR-603), but a buyer's wrong number prints on one invoice and
// files a sale against a stranger (ADR-633, 2). It cannot say whether the
// number is live, or whose it is.
func CheckBuyerRegistration(code, registration, sellers string) error {
	if registration == "" {
		return nil
	}
	switch {
	case UnderGST(code):
		if !GSTINAgrees(registration) {
			return fmt.Errorf("%w: %q is not a GSTIN whose check digit agrees", ErrBuyerRegistration, registration)
		}
		if !validStateCode(registration[:2]) {
			return fmt.Errorf("%w: %q starts with %s, which is no State's code", ErrBuyerRegistration, registration, registration[:2])
		}
	case code == CodeVAT:
		if !validVATNumber(registration) {
			return fmt.Errorf("%w: %q is not a VAT number of %d to %d capital letters and digits",
				ErrBuyerRegistration, registration, minVATNumberChars, maxVATNumberChars)
		}
	default:
		return fmt.Errorf("%w: %q", ErrNoBuyerRegistration, code)
	}
	if registration == CleanBuyerRegistration(sellers) {
		return fmt.Errorf("%w: %s", ErrBuyerIsSeller, registration)
	}
	return nil
}

// validVATNumber reads a VAT number's shape: capital letters and digits,
// within the lengths countries write them at.
func validVATNumber(s string) bool {
	if len(s) < minVATNumberChars || len(s) > maxVATNumberChars {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(c >= '0' && c <= '9') && !(c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}
